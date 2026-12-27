
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
    "log"

	"github.com/shopivo/cart-service/src/client"
	"github.com/shopivo/cart-service/src/service"
)

type CartHandler struct {
	service    *service.CartService
	userClient *client.UserClient
}

type AddItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type AuthenticatedUser struct {
	ID string
}

func NewCartHandler(
	service *service.CartService,
	userClient *client.UserClient,
) *CartHandler {
	return &CartHandler{
		service:    service,
		userClient: userClient,
	}
}

// GET /cart

func (h *CartHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, err := h.authenticate(r)
	if err != nil {
		log.Printf("AUTHENTICATION ERROR: %v", err)

		writeErrorStatus(
			w,
			http.StatusUnauthorized,
			err.Error(),
		)
		return
	}

	log.Printf("GET CART FOR USER: %s", user.ID)

	cart, err := h.service.GetCart(r.Context(), user.ID)
	if err != nil {
		log.Printf("MONGODB GET CART ERROR: %v", err)

		writeErrorStatus(
			w,
			http.StatusInternalServerError,
			"failed to retrieve cart",
		)
		return
	}

	writeSuccess(
		w,
		http.StatusOK,
		"Cart fetched successfully",
		cart,
	)
}

// POST /cart/items
func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	user, err := h.authenticate(r)
	if err != nil {
		writeErrorStatus(w, http.StatusUnauthorized, err.Error())
		return
	}

	var request AddItemRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeErrorStatus(
			w,
			http.StatusBadRequest,
			"invalid request body",
		)
		return
	}

	if request.ProductID == "" {
		writeErrorStatus(
			w,
			http.StatusBadRequest,
			"productId is required",
		)
		return
	}

	if request.Quantity <= 0 {
		writeErrorStatus(
			w,
			http.StatusBadRequest,
			"quantity must be greater than zero",
		)
		return
	}

	cart, err := h.service.AddItem(
		r.Context(),
		user.ID,
		request.ProductID,
		request.Quantity,
	)

	if err != nil {
		writeErrorStatus(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	writeSuccess(
		w,
		http.StatusOK,
		"Product added to cart successfully",
		cart,
	)
}

// DELETE /cart/items/{productId}
func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	user, err := h.authenticate(r)
	if err != nil {
		writeErrorStatus(w, http.StatusUnauthorized, err.Error())
		return
	}

	productID := r.PathValue("productId")

	if productID == "" {
		writeErrorStatus(
			w,
			http.StatusBadRequest,
			"productId is required",
		)
		return
	}

	cart, err := h.service.RemoveItem(
		r.Context(),
		user.ID,
		productID,
	)

	if err != nil {
		writeErrorStatus(
			w,
			http.StatusInternalServerError,
			"failed to remove cart item",
		)
		return
	}

	writeSuccess(
		w,
		http.StatusOK,
		"Product removed from cart successfully",
		cart,
	)
}

// Authenticate user using User Service.
func (h *CartHandler) authenticate(
	r *http.Request,
) (*AuthenticatedUser, error) {

	authHeader := r.Header.Get("Authorization")

	if authHeader == "" {
		return nil, errors.New("missing authorization header")
	}

	parts := strings.SplitN(authHeader, " ", 2)

	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "Bearer") ||
		strings.TrimSpace(parts[1]) == "" {

		return nil, errors.New("invalid authorization header")
	}

	token := strings.TrimSpace(parts[1])

	user, err := h.userClient.GetProfile(r.Context(), token)
	if err != nil {
		return nil, errors.New("invalid or expired access token")
	}

	if user == nil || user.ID == "" {
		return nil, errors.New("unable to identify authenticated user")
	}

	return &AuthenticatedUser{
		ID: user.ID,
	}, nil
}

// DELETE /cart
func (h *CartHandler) Clear(w http.ResponseWriter, r *http.Request) {
    user, err := h.authenticate(r)
    if err != nil {
        writeErrorStatus(
            w,
            http.StatusUnauthorized,
            err.Error(),
        )
        return
    }

    err = h.service.ClearCart(r.Context(), user.ID)
    if err != nil {
        log.Printf("CLEAR CART ERROR: %v", err)

        writeErrorStatus(
            w,
            http.StatusInternalServerError,
            "failed to clear cart",
        )
        return
    }

    writeSuccess(
        w,
        http.StatusOK,
        "Cart cleared successfully",
        nil,
    )
}
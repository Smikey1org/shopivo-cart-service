package repository

import (
    "context"

    "github.com/shopivo/cart-service/src/model"
    "go.mongodb.org/mongo-driver/v2/bson"
    "go.mongodb.org/mongo-driver/v2/mongo"
)

type CartRepository struct {
    collection *mongo.Collection
}

func NewCartRepository(collection *mongo.Collection) *CartRepository {
    return &CartRepository{collection: collection}
}

func (r *CartRepository) FindByUserID(
    ctx context.Context,
    userID string,
) (*model.Cart, error) {
    var cart model.Cart

    err := r.collection.
        FindOne(ctx, bson.M{"userId": userID}).
        Decode(&cart)

    if err == mongo.ErrNoDocuments {
        return nil, nil
    }

    return &cart, err
}

func (r *CartRepository) Create(
    ctx context.Context,
    cart *model.Cart,
) error {
    _, err := r.collection.InsertOne(ctx, cart)
    return err
}

func (r *CartRepository) Replace(
    ctx context.Context,
    cart *model.Cart,
) error {
    _, err := r.collection.ReplaceOne(
        ctx,
        bson.M{"userId": cart.UserID},
        cart,
    )
    return err
}

func (r *CartRepository) Clear(
    ctx context.Context,
    userID string,
) error {
    _, err := r.collection.UpdateOne(
        ctx,
        bson.M{"userId": userID},
        bson.M{
            "$set": bson.M{
                "items": []model.CartItem{},
            },
        },
    )

    return err
}
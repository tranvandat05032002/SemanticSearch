package post

import (
	"Student-Management/consts"
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type Post struct {
	ID        primitive.ObjectID `bson:"_id" json:"id"`
	Title     string             `bson:"title" json:"title"`
	Content   string             `bson:"content" json:"content"`
	Tags      []string           `bson:"tags" json:"tags"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

func (u *Post) CollectionName() string {
	return "posts"
}

func BuildSearchText(p *Post) string {
	// bạn muốn có thể thêm tags, summary... vào
	return p.Title + "\n" + p.Content
}

type Posts []Post

// Create: thêm bài viết mới
func (p *Post) Create(DB *mongo.Database) error {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	p.ID = primitive.NewObjectID()
	p.CreatedAt = time.Now()
	p.DeletedAt = nil

	_, err := DB.Collection(p.CollectionName()).InsertOne(ctx, p)
	return err
}

// First: lấy 1 bản ghi theo filter
func (p *Post) First(DB *mongo.Database, filter bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	// auto loại những bản đã soft-delete (nếu bạn muốn)
	if filter == nil {
		filter = bson.M{}
	}
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	result := DB.Collection(p.CollectionName()).FindOne(ctx, filter)
	if result.Err() != nil {
		return result.Err()
	}
	return result.Decode(p)
}

// Find: lấy danh sách post theo filter
func (p *Post) Find(DB *mongo.Database, filter bson.M, opts ...*options.FindOptions) (Posts, error) {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	data := make(Posts, 0)

	if filter == nil {
		filter = bson.M{}
	}
	// loại bản soft-delete
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	cursor, err := DB.Collection(p.CollectionName()).Find(ctx, filter, opts...)
	if err != nil {
		return data, err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var elem Post
		if err = cursor.Decode(&elem); err != nil {
			return data, err
		}
		data = append(data, elem)
	}
	if err = cursor.Err(); err != nil {
		return data, err
	}

	return data, nil
}

func (p *Post) Count(DB *mongo.Database, filter bson.M) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	if filter == nil {
		filter = bson.M{}
	}
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	total, err := DB.Collection(p.CollectionName()).CountDocuments(ctx, filter, options.Count())
	if err != nil {
		return 0, err
	}
	return total, nil
}

// Update: cập nhật 1 bản ghi (theo filter)
func (p *Post) Update(DB *mongo.Database, filter bson.M, update bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	if filter == nil {
		filter = bson.M{}
	}
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	res := DB.Collection(p.CollectionName()).FindOneAndUpdate(
		ctx,
		filter,
		bson.M{"$set": update},
	)
	if err := res.Err(); err != nil {
		return err
	}
	return nil
}

// UpdateMany: cập nhật nhiều bản ghi
func (p *Post) UpdateMany(DB *mongo.Database, filter bson.M, update bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	if filter == nil {
		filter = bson.M{}
	}
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	_, err := DB.Collection(p.CollectionName()).UpdateMany(
		ctx,
		filter,
		bson.M{"$set": update},
	)
	return err
}

// Delete: soft delete 1 bản ghi (set deleted_at)
func (p *Post) Delete(DB *mongo.Database, filter bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	if filter == nil {
		filter = bson.M{}
	}
	// chỉ xóa những bản chưa bị xóa
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	update := bson.M{
		"$set": bson.M{
			"deleted_at": time.Now(),
		},
	}

	res := DB.Collection(p.CollectionName()).FindOneAndUpdate(ctx, filter, update)
	if err := res.Err(); err != nil {
		return err
	}
	return nil
}

// DeleteMany: soft delete nhiều bản ghi
func (p *Post) DeleteMany(DB *mongo.Database, filter bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	if filter == nil {
		filter = bson.M{}
	}
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	update := bson.M{
		"$set": bson.M{
			"deleted_at": time.Now(),
		},
	}

	_, err := DB.Collection(p.CollectionName()).UpdateMany(ctx, filter, update)
	return err
}

// IterAll: helper để loop toàn bộ Post (phục vụ reindex semantic search)
func (p *Post) IterAll(DB *mongo.Database, filter bson.M, fn func(*Post) error, opts ...*options.FindOptions) error {
	ctx, cancel := context.WithTimeout(context.Background(), consts.DB_TIME_OUT)
	defer cancel()

	if filter == nil {
		filter = bson.M{}
	}
	// nếu muốn reindex cả bản đã xóa thì bỏ đoạn này
	if _, ok := filter["deleted_at"]; !ok {
		filter["deleted_at"] = bson.M{"$exists": false}
	}

	cursor, err := DB.Collection(p.CollectionName()).Find(ctx, filter, opts...)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var elem Post
		if err := cursor.Decode(&elem); err != nil {
			return err
		}
		if err := fn(&elem); err != nil {
			return err
		}
	}
	return cursor.Err()
}

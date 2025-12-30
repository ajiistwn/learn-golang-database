package repository

import (
	"context"
	"fmt"
	learn_golang_database "learn-golang-database"
	"learn-golang-database/entity"
	"testing"
)

func TestCommentInsert(t *testing.T) {
	commentRepository := NewCommentRepository(learn_golang_database.GetConnection())

	ctx := context.Background()
	comment := entity.Comment{
		Email:   "test@example.com",
		Comment: "This is a test comment",
	}

	result, err := commentRepository.Insert(ctx, comment)
	if err != nil {
		panic(err)
	}
	fmt.Println("Success insert new comment with ID:", result)
}

func TestCommentFindById(t *testing.T) {
	commentRepository := NewCommentRepository(learn_golang_database.GetConnection())

	ctx := context.Background()
	comment, err := commentRepository.FindById(ctx, 100)
	if err != nil {
		panic(err)
	}
	fmt.Println(comment)
}

func TestCommentFindAll(t *testing.T) {
	commentRepository := NewCommentRepository(learn_golang_database.GetConnection())

	ctx := context.Background()
	comments, err := commentRepository.FindAll(ctx)
	if err != nil {
		panic(err)
	}
	for _, comment := range comments {
		fmt.Println("Comment:", comment)
	}
}
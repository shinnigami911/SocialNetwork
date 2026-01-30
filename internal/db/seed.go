package db

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/service"
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/rand"
)

var usernames = []string{
	"arjun", "rohan", "neha", "aman", "kiran", "rahul", "vikas",
	"anita", "suresh", "priya", "deepak", "pooja", "manish", "sunil",
	"nisha", "ajay", "meena", "ravi", "kavya", "mohit", "pankaj",
	"swati", "sachin", "nitin", "rekha", "alok", "varun", "shreya",
	"harsh", "isha", "ankit", "sonal", "tarun", "seema", "gaurav",
	"ritu", "yash", "payal", "amit", "kanika", "dev", "kriti",
	"aruna", "naveen", "sheetal", "raj", "tina", "karan", "maya",
}

var titles = []string{
	"The Power of Habit", "Embracing Minimalism", "Healthy Eating Tips",
	"Travel on a Budget", "Mindfulness Meditation", "Boost Your Productivity",
	"Home Office Setup", "Digital Detox", "Gardening Basics",
	"DIY Home Projects", "Yoga for Beginners", "Sustainable Living",
	"Mastering Time Management", "Exploring Nature", "Simple Cooking Recipes",
	"Fitness at Home", "Personal Finance Tips", "Creative Writing",
	"Mental Health Awareness", "Learning New Skills",
}

var contents = []string{
	"In this post, we'll explore how to develop good habits that stick and transform your life.",
	"Discover the benefits of a minimalist lifestyle and how to declutter your home and mind.",
	"Learn practical tips for eating healthy on a budget without sacrificing flavor.",
	"Traveling doesn't have to be expensive. Here are some tips for seeing the world on a budget.",
	"Mindfulness meditation can reduce stress and improve your mental well-being. Here's how to get started.",
	"Increase your productivity with these simple and effective strategies.",
	"Set up the perfect home office to boost your work-from-home efficiency and comfort.",
	"A digital detox can help you reconnect with the real world and improve your mental health.",
	"Start your gardening journey with these basic tips for beginners.",
	"Transform your home with these fun and easy DIY projects.",
	"Yoga is a great way to stay fit and flexible. Here are some beginner-friendly poses to try.",
	"Sustainable living is good for you and the planet. Learn how to make eco-friendly choices.",
	"Master time management with these tips and get more done in less time.",
	"Nature has so much to offer. Discover the benefits of spending time outdoors.",
	"Whip up delicious meals with these simple and quick cooking recipes.",
	"Stay fit without leaving home with these effective at-home workout routines.",
	"Take control of your finances with these practical personal finance tips.",
	"Unleash your creativity with these inspiring writing prompts and exercises.",
	"Mental health is just as important as physical health. Learn how to take care of your mind.",
	"Learning new skills can be fun and rewarding. Here are some ideas to get you started.",
}

var tags = []string{
	"Self Improvement", "Minimalism", "Health", "Travel", "Mindfulness",
	"Productivity", "Home Office", "Digital Detox", "Gardening", "DIY",
	"Yoga", "Sustainability", "Time Management", "Nature", "Cooking",
	"Fitness", "Personal Finance", "Writing", "Mental Health", "Learning",
}

var commentss = []string{
	"Great post! Thanks for sharing.",
	"I completely agree with your thoughts.",
	"Thanks for the tips, very helpful.",
	"Interesting perspective, I hadn't considered that.",
	"Thanks for sharing your experience.",
	"Well written, I enjoyed reading this.",
	"This is very insightful, thanks for posting.",
	"Great advice, I'll definitely try that.",
	"I love this, very inspirational.",
	"Thanks for the information, very useful.",
}

func Seed(svc *service.Service, db *sql.DB) error {
	ctx := context.Background()

	users := generateUsers(100)
	tx, _ := db.BeginTx(ctx, nil)
	for _, user := range users {
		err := svc.UserService.CreateUser(ctx, tx, user)
		if err != nil {
			_ = tx.Rollback()
			log.Printf("Error creating user %v", err)
			return err
		}
	}
	tx.Commit()

	posts := generatePosts(200, users)
	for _, post := range posts {
		err := svc.PostService.CreatePost(ctx, post)
		if err != nil {
			log.Printf("Error creating post %v", err)
			return err
		}
	}

	comments := generateComments(500, users, posts)

	for _, comment := range comments {
		err := svc.CommentService.CreateComment(ctx, comment)
		if err != nil {
			log.Printf("Error creating comment %v", err)
			return err
		}
	}
	log.Println("Data inserted successfully")
	return nil
}

func generateUsers(num int) []*domain.User {
	users := make([]*domain.User, num)

	for i := 0; i < num; i++ {
		users[i] = &domain.User{
			Username: usernames[i%len(usernames)] + fmt.Sprintf("%d", i),
			Email:    usernames[i%len(usernames)] + fmt.Sprintf("%d", i) + "@balwant.com",
		}
	}
	return users
}

func generatePosts(num int, users []*domain.User) []*domain.Post {
	posts := make([]*domain.Post, num)

	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]
		posts[i] = &domain.Post{
			UserID:  user.ID,
			Title:   titles[rand.Intn(len(titles))],
			Content: contents[rand.Intn(len(contents))],
			Tags:    []string{tags[rand.Intn(len(tags))], tags[rand.Intn(len(tags))]},
		}
	}
	return posts
}

func generateComments(num int, users []*domain.User, post []*domain.Post) []*domain.Comment {
	comments := make([]*domain.Comment, num)

	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]
		post := post[rand.Intn(len(post))]
		comments[i] = &domain.Comment{
			UserID:  user.ID,
			PostID:  post.ID,
			Content: commentss[rand.Intn(len(commentss))],
		}
	}
	return comments
}

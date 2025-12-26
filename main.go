package main

import (
	"blogAPI/database"
	"blogAPI/handlers"
	"blogAPI/middleware"
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
)

func main() {
	//OPEN THE DATABASE
	database.InitDB()

	//ROUTES
	//Initialize the Gorilla mux in the terminal to be able to use it
	r := mux.NewRouter()

	//---Public routes
	//But because we are using gorilla mux which serves same purpose as http function but more, we use the assigned value for gorilla mux instead (r)
	r.HandleFunc("/register", handlers.RegisterUser).Methods("POST") //register user
	//Note: Postman - Body ---> raw(JSON) --> {"name":"", "email": "", "password":""}
	r.HandleFunc("/login", handlers.Login).Methods("POST") //login
	//Note: Postman - Body ---> raw(JSON) --> {"email": "", "password":""}
	r.HandleFunc("/posts", handlers.GetAllPosts).Methods("GET") //get all posts
	//Note: Postman - Body ---> none

	//---Protected routes
	//--->creating the protection
	protectedRoutes := r.PathPrefix("/protectedRoutes").Subrouter()
	protectedRoutes.Use(middleware.AuthMiddleware) //passing in the middleware(generate & verify token) to ensure that anyone that wants to create a post is an authorized user
	//--->Using the protection for the createpost handler
	protectedRoutes.HandleFunc("/create", handlers.CreatePost).Methods("POST") //create post
	//Note: Postman - authorization ---> Bearer Token ---> paste the token generated when the user login ---> save ---> do the next step
	//step 2 - Body ---> raw(JSON) ---> {"title":"" , "body": ""}(you pass in the user_id as a parameter)
	var err error
	//SERVER
	fmt.Println("Server is running...")
	err = http.ListenAndServe(":8081", r) //instead of nil, you pass in r (gorilla mux)
	if err != nil {
		panic(err)
	}

}

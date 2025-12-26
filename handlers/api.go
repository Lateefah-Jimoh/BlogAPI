package handlers

import (
	"blogAPI/database"
	"blogAPI/middleware"
	"blogAPI/models"
	"blogAPI/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)


//Register user
func RegisterUser(w http.ResponseWriter, r *http.Request){
	//Collect the details of the user as request body
	var req models.User	//req - request

	err:= json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}


	//Check if the user already exists
	var user models.User	//var to hold the user that is found and fetched from the database
	
	//---Search through the email from the request anf First function to find a user with such email 
	//---If a user with such email exists, then there is an error as we want to register a new user and not an existing one with the email address
	//---So we need the catch the error; if it gets an err, it means the user was not found
	err = database.Db.Where("email = ?", req.Email).First(&user).Error	
	if err == nil {	//i.e if it doesnt get an err, it means a user with that email is found
		http.Error(w, "user already exists", http.StatusBadRequest)
		return
	}


	//Hash the password
	hashPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "unable to hash password", http.StatusBadRequest)
		return
	}
	//---as req.Password (password in the user struct) is empty, we make it equivalent to hashPassword as a return value to hold it
	req.Password = hashPassword


	//Add the user to the database
	err = database.Db.Create(&req).Error
	if err != nil {
		http.Error(w, "unable to create user", http.StatusBadRequest)
		return
	}

	//Send a response
	w.WriteHeader(http.StatusOK)
}

//Login user
func Login(w http.ResponseWriter, r *http.Request) {
	//Decode the request body
	var login models.User

	err := json.NewDecoder(r.Body).Decode(&login)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//Check if the user exists
	var user models.User

	err = database.Db.Where("email = ?", login.Email).First(&user).Error
	if err != nil {
		http.Error(w, "this user does not exists", http.StatusBadRequest)
		return
	}

	//Check if password matches with the email of a user we have in the database
	err = utils.ComparePassword(login.Password, user.Password) 
	if err != nil {
		http.Error(w, "invalid password", http.StatusBadRequest)
		return
	}

	
	//Generate a token
	//---Because the GenerateJWT accepts a string(userID) and the userID is in "uint" format
	//---we have to convert it from uint ---> int ---> string using string conversion function
	idStr := strconv.Itoa(int(user.ID))

	token, err := middleware.GenerateJWT(idStr)	//generating a token
	if err != nil {
		http.Error(w, "unable to generate token", http.StatusInternalServerError)
		return
	}

	//send a response
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(token)
}

//Create post
func CreatePost(w http.ResponseWriter, r *http.Request) {
	//decode the request body
	var post models.Post
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil{
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	/*When we do not want to make use of the user ID gotten from the token to create a post for a specific user

	//The title and body are only sent in as the request, so We need the UserID to be able to know the user that wants to create a post
	//We pass in the paramenter of the UserID using the query and converting it from string ---> int ---> uint
	idStr := r.URL.Query().Get("user_id")
	if idStr == ""{
		http.Error(w, "user ID is requred", http.StatusBadRequest)
		return
	}

	//converting the user ID from string --> int --> uint
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}

	post.UserID = uint(idInt)
	*/

	//When we want to use the the user ID to get the user that makes a post, we use the getuserID func

	userID, err := middleware.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	post.UserID = userID

	//Add the post to the database
	err = database.Db.Create(&post).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Post created successfully")
}

//Get all posts of all the users
func GetAllPosts(w http.ResponseWriter, r *http.Request) {
	var posts []models.Post	//we use a slice here to be able to get all the posts made by the user
	err := database.Db.Preload("User").Find(&posts).Error	//.Preload("User") will show the name of the user and the posts made by the user
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	json.NewEncoder(w).Encode(posts)	//To retun to the client side

}

//Add a comment to a post
func AddCommentToPost(w http.ResponseWriter, r * http.Request) {
	//decode the request body
	var req models.CommentRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//verify if the user is logged in and gets the userID
	userID, err := middleware.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//verify if the post exists
	var post models.Post
    err = database.Db.First(&post, req.PostID).Error
	if err != nil {
        http.Error(w, "Post not found", http.StatusNotFound)
        return
    }

	//connect the Comment request struct to the Comment struct
	comment := models.Comment{
		Content: req.Content,
		PostID: req.PostID,
		UserID: userID,
	}

	//Create a comment to the database
	err = database.Db.Create(&comment).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "comment added successfully")
}
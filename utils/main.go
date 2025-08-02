package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/go-playground/validator"
)

// User contains user information
type User struct {
	FirstName      string     `validate:"required"`
	LastName       string     `validate:"required"`
	Age            uint8      `validate:"gte=0,lte=130"`
	Email          string     `validate:"required,email"`
	FavouriteColor string     `validate:"iscolor"`                // alias for 'hexcolor|rgb|rgba|hsl|hsla'
	Addresses      []*Address `validate:"required,dive,required"` // a person can have a home and cottage...
}

type MyStruct struct {
	String string `validate:"is-awesome"`
}

// Address houses a users address information
type Address struct {
	Street string `validate:"required"`
	City   string `validate:"required"`
	Planet string `validate:"required"`
	Phone  string `validate:"required"`
}

// use a single instance of Validate, it caches struct info
var validate *validator.Validate

func main() {

	validate = validator.New()

	validateStruct()
	validateVariable()

	validate.RegisterValidation("is-awesome", ValidateMyVal)

	s := MyStruct{String: "awesome1"}
	err := validate.Struct(s)
	if err != nil {
		fmt.Printf("Err(s):\n%s: %+v\n", s.String, err)
	}

	s.String = "awesome2"
	err = validate.Struct(s)
	if err != nil {
		fmt.Printf("Err(s):\n%s: %+v\n", s.String, err)
	}

	err = validate.Var(s.String, "is-awesome")
	if err != nil {
		fmt.Println(err)
	}

	transAttrs()

	equal()
}

func ValidateMyVal(fl validator.FieldLevel) bool {
	return fl.Field().String() == "awesome"
}

func validateStruct() {

	address := &Address{
		Street: "Eavesdown Docks",
		Planet: "Persphone",
		Phone:  "none",
	}

	user := &User{
		FirstName:      "Badger",
		LastName:       "Smith",
		Age:            135,
		Email:          "Badger.Smith@gmail.com",
		FavouriteColor: "#000-",
		Addresses:      []*Address{address},
	}

	// returns nil or ValidationErrors ( []FieldError )
	err := validate.Struct(user)
	if err != nil {

		// this check is only needed when your code could produce
		// an invalid value for validation such as interface with nil
		// value most including myself do not usually have code like this.
		if _, ok := err.(*validator.InvalidValidationError); ok {
			fmt.Println(err)
			return
		}

		for _, err := range err.(validator.ValidationErrors) {

			fmt.Println(err.Namespace())
			fmt.Println(err.Field())
			fmt.Println(err.StructNamespace())
			fmt.Println(err.StructField())
			fmt.Println(err.Tag())
			fmt.Println(err.ActualTag())
			fmt.Println(err.Kind())
			fmt.Println(err.Type())
			fmt.Println(err.Value())
			fmt.Println(err.Param())
			fmt.Println()
		}

		// from here you can create your own error messages in whatever language you wish
		return
	}

	// save user to database
}

func validateVariable() {

	myEmail := "joeybloggs@gmail.com"

	errs := validate.Var(myEmail, "required,email")

	if errs != nil {
		fmt.Println(errs) // output: Key: "" Error:Field validation for "" failed on the "email" tag
		return
	}

	// email ok, move on
}

func transAttrs() {
	attrs := `[{
		"key": "name",
		"name": "机房名称",
		"type": ["string"],
		"value": {
			"type": ["string"],
			"default": "",
			"regex": ""
		},
		"unit": "",
		"unique": true,
		"required": true,
		"collection": {
			"type": "",
			"agentField": ""
		},
		"sort": 0,
		"validation": ""
	}, {
		"key": "address",
		"name": "机房名称",
		"type": ["enum"],
		"value": {
			"type": ["enum"],
			"default": "",
			"regex": ""
		},
		"unit": "",
		"unique": true,
		"required": true,
		"collection": {
			"type": "",
			"agentField": ""
		},
		"sort": 0,
		"validation": ""
	}]`

	var dat []map[string]interface{}
	if err := json.Unmarshal([]byte(attrs), &dat); err == nil {
		fmt.Println(dat)
		for _, a := range dat {
			fmt.Println(a["key"])
			fmt.Println(a["type"])
		}
	} else {
		fmt.Println(err)
	}
}

func equal() {
	json1 := `{
		"id":1,
		"name":"testjson01",
		"isadmin":true
	}`

	json2 := `{
		"isadmin": true,
		"name": "testjson01",
		"id": 1    
	}`

	var j1 map[string]interface{}
	var j2 map[string]interface{}
	_ = json.Unmarshal([]byte(json1), &j1)
	_ = json.Unmarshal([]byte(json2), &j2)
	fmt.Println(reflect.DeepEqual(j1, j2))
}

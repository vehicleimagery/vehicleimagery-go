package vehicleimagery_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/vehicleimagery/vehicleimagery-go"
)

func Example() {
	client := vehicleimagery.New(os.Getenv("VI_API_KEY"))

	image, err := client.ModelImage(context.Background(), "Volkswagen", "Golf", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("<img src=%q alt=%q>\n", image.ImageURL, image.Brand+" "+image.Model)
}

func ExampleClient_Image() {
	client := vehicleimagery.New(os.Getenv("VI_API_KEY"))
	car := vehicleimagery.Car{Brand: "Volkswagen", Model: "Golf", Year: 2024, Variant: "Hatchback", Trim: "Life"}

	image, err := client.Image(context.Background(), car, "rear_right", &vehicleimagery.ImageOptions{
		Color:  "Arctic White",
		Width:  1200,
		Format: "webp",
		Shadow: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(image.ImageURL)
}

func ExampleError() {
	client := vehicleimagery.New(os.Getenv("VI_API_KEY"))

	_, err := client.Years(context.Background(), "Volkswagen", "Gulf")
	var problem *vehicleimagery.Error
	if errors.As(err, &problem) && problem.NotFound == "model" {
		fmt.Println("Did you mean one of these?", problem.Alternatives)
	}
}

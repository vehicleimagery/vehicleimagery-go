# Vehicle Imagery for Go

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/vehicleimagery/vehicleimagery-go/main/docs/banner-dark.webp">
  <img src="https://raw.githubusercontent.com/vehicleimagery/vehicleimagery-go/main/docs/banner-light.webp" alt="A code change that replaces an empty imageURL with the image of a GMC Hummer EV" width="1000">
</picture>

[![Go Reference](https://pkg.go.dev/badge/github.com/vehicleimagery/vehicleimagery-go.svg)](https://pkg.go.dev/github.com/vehicleimagery/vehicleimagery-go)
[![Tests](https://github.com/vehicleimagery/vehicleimagery-go/actions/workflows/test.yml/badge.svg)](https://github.com/vehicleimagery/vehicleimagery-go/actions/workflows/test.yml)

A small Go module for the [Vehicle Imagery API](https://vehicleimagery.com). Your service knows a brand, a model and a year, and gets back the link to a picture of that car, in the paint color and from the side you ask for. It only uses the standard library.

```bash
go get github.com/vehicleimagery/vehicleimagery-go
```

## One call

```go
client := vehicleimagery.New(os.Getenv("VI_API_KEY"))

image, err := client.ModelImage(ctx, "Volkswagen", "Golf", nil)
if err != nil {
	return err
}
fmt.Println(image.Year, image.Trim, image.ImageURL)
```

`ModelImage` picks the newest generation. With all five parts of a car you decide yourself:

```go
car := vehicleimagery.Car{Brand: "Volkswagen", Model: "Golf", Year: 2024, Variant: "Hatchback", Trim: "Life"}

image, err := client.Image(ctx, car, "rear_right", &vehicleimagery.ImageOptions{
	Color:  "Arctic White",
	Width:  1200,
	Format: "webp",
	Shadow: true,
})
```

`Brands`, `Models`, `Years`, `Variants` and `Trims` walk through the catalog one level at a time. `Views` and `Colors` say what a car has to offer, and `Search` helps with names a person typed.

## Behind a handler

The key stays on the server and the browser only sees the image link:

```go
http.HandleFunc("GET /cars/{brand}/{model}/image", func(w http.ResponseWriter, r *http.Request) {
	options := &vehicleimagery.ImageOptions{Width: 800, Format: "webp"}
	image, err := client.ModelImage(r.Context(), r.PathValue("brand"), r.PathValue("model"), options)
	switch {
	case vehicleimagery.IsNotFound(err):
		http.NotFound(w, r)
	case err != nil:
		http.Error(w, "image service not available", http.StatusBadGateway)
	default:
		http.Redirect(w, r, image.ImageURL, http.StatusFound)
	}
})
```

Links are signed and expire. You can keep an answer for up to seven days before you ask again. (Patterns like `{brand}` need Go 1.22, the module itself runs from Go 1.21.)

## When something does not exist

```go
_, err := client.Years(ctx, "Volkswagen", "Gulf")

var problem *vehicleimagery.Error
if errors.As(err, &problem) {
	fmt.Println(problem.NotFound)     // model
	fmt.Println(problem.Alternatives) // [Amarok Arteon Atlas ...]
}
```

An unknown paint color is no error: you get the car in its original paint and the code `F04` in `image.ErrorNotes`. `client.ErrorNotes(ctx)` explains the codes.

## Settings

| Option | Default |
| --- | --- |
| `WithHTTPClient(client)` | a client with a timeout of 30 seconds |
| `WithMaxRetries(n)` | 2 repetitions after network problems, 429 and 5xx |
| `WithBaseURL(address)` | `https://api.vehicleimagery.com` |

Image options without a field go into `ImageOptions.Extra`, and `client.Do` reaches any other path. Both are described in the [documentation](https://vehicleimagery.com/documentation).

## Access

The API is a commercial service for dealer websites, marketplaces, leasing platforms and automotive software. You get a key on request: [vehicleimagery.com/contact](https://vehicleimagery.com/contact).

Other languages: [TypeScript](https://github.com/vehicleimagery/vehicleimagery-sdk), [Python](https://github.com/vehicleimagery/vehicleimagery-python), [PHP](https://github.com/vehicleimagery/vehicleimagery-php). Released under the [MIT license](./LICENSE).

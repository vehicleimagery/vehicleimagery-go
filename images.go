package vehicleimagery

import (
	"context"
	"net/url"
	"strconv"
)

// ImageOptions says how an image should look. The zero value of a field leaves
// the choice to the API.
type ImageOptions struct {
	Color        string // name of a paint color, for example "Arctic White"
	ColorID      int    // id of a paint color, takes priority over Color
	Width        int    // in pixels
	Height       int    // in pixels
	Format       string // "webp", "avif", "png", "jpeg" or "auto"
	Ratio        string // "16:9", "4:3", "1:1" and so on
	Quality      int    // 40 to 100
	Shadow       bool   // a shadow on the studio floor
	Transparency bool   // a cut-out without background

	// Extra holds options that have no field here, see
	// https://vehicleimagery.com/documentation.
	Extra url.Values
}

func (o *ImageOptions) query() url.Values {
	query := url.Values{}
	if o == nil {
		return query
	}
	for name, values := range o.Extra {
		query[name] = values
	}
	for name, value := range map[string]string{"color": o.Color, "format": o.Format, "ratio": o.Ratio} {
		if value != "" {
			query.Set(name, value)
		}
	}
	numbers := map[string]int{"color_id": o.ColorID, "width": o.Width, "height": o.Height, "quality": o.Quality}
	for name, value := range numbers {
		if value != 0 {
			query.Set(name, strconv.Itoa(value))
		}
	}
	for name, value := range map[string]bool{"shadow": o.Shadow, "transparency": o.Transparency} {
		if value {
			query.Set(name, "true")
		}
	}
	return query
}

// Image is one image of a car. ImageURL can go straight into an <img> tag.
type Image struct {
	ID       int64  `json:"id"` // id of the car, never changes
	Brand    string `json:"brand"`
	Model    string `json:"model"`
	Year     int    `json:"year"`
	Variant  string `json:"variant"`
	Trim     string `json:"trim"`
	View     string `json:"view"`
	Format   string `json:"format"`
	ImageURL string `json:"image_url"`

	// Settings are the ones that were used. They can differ from the options.
	Settings struct {
		Color        string `json:"color"`
		ColorID      *int   `json:"color_id"`
		Width        int    `json:"width"`
		Shadow       bool   `json:"shadow"`
		Transparency bool   `json:"transparency"`
	} `json:"settings"`

	// ErrorNotes says what was replaced, for example "F04" for a paint color
	// that does not exist. [Client.ErrorNotes] explains the codes.
	ErrorNotes []string `json:"errornotes"`
}

// Car returns the catalog entry this image belongs to.
func (i Image) Car() Car {
	return Car{Brand: i.Brand, Model: i.Model, Year: i.Year, Variant: i.Variant, Trim: i.Trim}
}

// ModelImage returns one image of a model without naming a year, variant or
// trim. It takes the newest year and the front left view. To narrow it down,
// put "year", "variant" or "view" into [ImageOptions.Extra].
func (c *Client) ModelImage(ctx context.Context, brand, model string, options *ImageOptions) (Image, error) {
	return c.image(ctx, options, brand, model, "image")
}

// Image returns one view of a car, for example "front_left", "left" or "rear".
func (c *Client) Image(ctx context.Context, car Car, view string, options *ImageOptions) (Image, error) {
	return c.image(ctx, options, car.path(view)...)
}

// ImageByID returns one view of the car with this id. Ids never change, so
// they are safe to store.
func (c *Client) ImageByID(ctx context.Context, id int64, view string, options *ImageOptions) (Image, error) {
	return c.image(ctx, options, "id", strconv.FormatInt(id, 10), view)
}

// ErrorNotes explains the codes in [Image.ErrorNotes].
func (c *Client) ErrorNotes(ctx context.Context) (map[string]string, error) {
	var answer struct {
		ErrorNotes map[string]string `json:"errornotes"`
	}
	err := c.get(ctx, &answer, nil, "errornotes")
	return answer.ErrorNotes, err
}

func (c *Client) image(ctx context.Context, options *ImageOptions, segments ...string) (Image, error) {
	var image Image
	err := c.get(ctx, &image, options.query(), segments...)
	return image, err
}

package models

type Unit struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	BannerUrl     *string `json:"banner_url"`
	DescriptionMD *string `json:"description_md"`
	URLSlug       string  `json:"url_slug"`
}

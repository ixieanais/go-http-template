package dto

type ExampleResponse struct {
	BaseModel
	Title string `json:"title"`
}

type ExampleRequest struct {
	Title string `json:"title"`
}

package model

type CommonResponse struct {
	ID             int64  `json:"id"`
	Group          string `json:"group"`
	Code           string `json:"code"`
	DescriptionTh  string `json:"descriptionTh"`
	DescriptionEng string `json:"descriptionEng"`
}

package types

type CreatePasteRequest struct {
	IV        string `json:"iv"         binding:"required"`
	Salt      string `json:"salt"       binding:"required"`
	Data      string `json:"data"       binding:"required"`
	Mode      string `json:"mode"       binding:"required,oneof=ephemeral password"`
	ExpiresIn int    `json:"expires_in" binding:"required,min=1"`
	MaxViews  int    `json:"max_views"  binding:"required,min=0"`
}

type PasteResponse struct {
	IV   string `json:"iv"         binding:"required"`
	Salt string `json:"salt"       binding:"required"`
	Data string `json:"data"       binding:"required"`
	Mode string `json:"mode"       binding:"required,oneof=ephemeral password"`
}

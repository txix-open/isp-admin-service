package domain

type ApplicationGroupRequest struct {
	ApplicationGroup *string `validate:"omitempty,min=1"`
}

package domain

type RecipePreview struct {
	id   uint64
	name string
}

func NewRecipePreview(id uint64, name string) *RecipePreview {
	return &RecipePreview{id, name}
}

func (r *RecipePreview) Id() uint64 {
	return r.id
}

func (r *RecipePreview) Name() string {
	return r.name
}

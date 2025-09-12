package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderOnJSONMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderOnJSONMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.OnJSON()
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderOnJSONMethod) GetName() string               { return "onJSON" }
func (h *CreateIndexBuilderOnJSONMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CreateIndexBuilderOnJSONMethod) GetIsStatic() bool             { return true }
func (h *CreateIndexBuilderOnJSONMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CreateIndexBuilderOnJSONMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CreateIndexBuilderOnJSONMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

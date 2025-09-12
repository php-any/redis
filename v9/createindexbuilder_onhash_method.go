package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderOnHashMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderOnHashMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.OnHash()
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderOnHashMethod) GetName() string               { return "onHash" }
func (h *CreateIndexBuilderOnHashMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CreateIndexBuilderOnHashMethod) GetIsStatic() bool             { return true }
func (h *CreateIndexBuilderOnHashMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CreateIndexBuilderOnHashMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CreateIndexBuilderOnHashMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

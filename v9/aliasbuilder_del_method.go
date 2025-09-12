package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AliasBuilderDelMethod struct {
	source *v9src.AliasBuilder
}

func (h *AliasBuilderDelMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Del()
	return data.NewClassValue(NewAliasBuilderClassFrom(ret0), ctx), nil
}

func (h *AliasBuilderDelMethod) GetName() string               { return "del" }
func (h *AliasBuilderDelMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AliasBuilderDelMethod) GetIsStatic() bool             { return true }
func (h *AliasBuilderDelMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AliasBuilderDelMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AliasBuilderDelMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

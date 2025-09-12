package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdValMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringStringCmdValMethod) GetName() string               { return "val" }
func (h *MapStringStringCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringStringCmdValMethod) GetIsStatic() bool             { return true }
func (h *MapStringStringCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringStringCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringStringCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

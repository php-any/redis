package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdNameMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringStringCmdNameMethod) GetName() string               { return "name" }
func (h *MapStringStringCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringStringCmdNameMethod) GetIsStatic() bool             { return true }
func (h *MapStringStringCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringStringCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringStringCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

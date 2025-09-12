package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdStringMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringStringCmdStringMethod) GetName() string               { return "string" }
func (h *MapStringStringCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringStringCmdStringMethod) GetIsStatic() bool             { return true }
func (h *MapStringStringCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringStringCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringStringCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

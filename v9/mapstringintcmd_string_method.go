package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringIntCmdStringMethod struct {
	source *v9src.MapStringIntCmd
}

func (h *MapStringIntCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringIntCmdStringMethod) GetName() string               { return "string" }
func (h *MapStringIntCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringIntCmdStringMethod) GetIsStatic() bool             { return true }
func (h *MapStringIntCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringIntCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringIntCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

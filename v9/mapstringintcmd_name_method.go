package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringIntCmdNameMethod struct {
	source *v9src.MapStringIntCmd
}

func (h *MapStringIntCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringIntCmdNameMethod) GetName() string               { return "name" }
func (h *MapStringIntCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringIntCmdNameMethod) GetIsStatic() bool             { return true }
func (h *MapStringIntCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringIntCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringIntCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

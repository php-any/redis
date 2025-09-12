package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TopKInfoCmdNameMethod struct {
	source *v9src.TopKInfoCmd
}

func (h *TopKInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *TopKInfoCmdNameMethod) GetName() string               { return "name" }
func (h *TopKInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TopKInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *TopKInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TopKInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TopKInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

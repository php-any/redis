package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TopKInfoCmdValMethod struct {
	source *v9src.TopKInfoCmd
}

func (h *TopKInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *TopKInfoCmdValMethod) GetName() string               { return "val" }
func (h *TopKInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TopKInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *TopKInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TopKInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TopKInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

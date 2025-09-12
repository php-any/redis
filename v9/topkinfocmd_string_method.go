package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TopKInfoCmdStringMethod struct {
	source *v9src.TopKInfoCmd
}

func (h *TopKInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *TopKInfoCmdStringMethod) GetName() string               { return "string" }
func (h *TopKInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TopKInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *TopKInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TopKInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TopKInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

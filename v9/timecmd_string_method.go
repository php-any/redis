package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TimeCmdStringMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *TimeCmdStringMethod) GetName() string               { return "string" }
func (h *TimeCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TimeCmdStringMethod) GetIsStatic() bool             { return true }
func (h *TimeCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TimeCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TimeCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TimeCmdNameMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *TimeCmdNameMethod) GetName() string               { return "name" }
func (h *TimeCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TimeCmdNameMethod) GetIsStatic() bool             { return true }
func (h *TimeCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TimeCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TimeCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

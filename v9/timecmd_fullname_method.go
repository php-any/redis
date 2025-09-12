package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TimeCmdFullNameMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *TimeCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *TimeCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TimeCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *TimeCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TimeCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TimeCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

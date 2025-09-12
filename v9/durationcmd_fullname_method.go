package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DurationCmdFullNameMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *DurationCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *DurationCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DurationCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *DurationCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DurationCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DurationCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DurationCmdStringMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *DurationCmdStringMethod) GetName() string               { return "string" }
func (h *DurationCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DurationCmdStringMethod) GetIsStatic() bool             { return true }
func (h *DurationCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DurationCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DurationCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

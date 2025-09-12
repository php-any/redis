package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdStringMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *StatusCmdStringMethod) GetName() string               { return "string" }
func (h *StatusCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdStringMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

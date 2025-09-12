package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdArgsMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *StatusCmdArgsMethod) GetName() string               { return "args" }
func (h *StatusCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

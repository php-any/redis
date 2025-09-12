package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdResultMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StatusCmdResultMethod) GetName() string               { return "result" }
func (h *StatusCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdResultMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

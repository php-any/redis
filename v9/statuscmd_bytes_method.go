package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdBytesMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdBytesMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Bytes()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StatusCmdBytesMethod) GetName() string               { return "bytes" }
func (h *StatusCmdBytesMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdBytesMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdBytesMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdBytesMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdBytesMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

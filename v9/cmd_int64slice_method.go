package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdInt64SliceMethod struct {
	source *v9src.Cmd
}

func (h *CmdInt64SliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Int64Slice()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdInt64SliceMethod) GetName() string               { return "int64Slice" }
func (h *CmdInt64SliceMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdInt64SliceMethod) GetIsStatic() bool             { return true }
func (h *CmdInt64SliceMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdInt64SliceMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdInt64SliceMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

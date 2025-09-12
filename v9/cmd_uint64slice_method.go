package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdUint64SliceMethod struct {
	source *v9src.Cmd
}

func (h *CmdUint64SliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Uint64Slice()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdUint64SliceMethod) GetName() string               { return "uint64Slice" }
func (h *CmdUint64SliceMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdUint64SliceMethod) GetIsStatic() bool             { return true }
func (h *CmdUint64SliceMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdUint64SliceMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdUint64SliceMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

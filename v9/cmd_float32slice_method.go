package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdFloat32SliceMethod struct {
	source *v9src.Cmd
}

func (h *CmdFloat32SliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Float32Slice()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdFloat32SliceMethod) GetName() string               { return "float32Slice" }
func (h *CmdFloat32SliceMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdFloat32SliceMethod) GetIsStatic() bool             { return true }
func (h *CmdFloat32SliceMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdFloat32SliceMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdFloat32SliceMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdFloat32Method struct {
	source *v9src.Cmd
}

func (h *CmdFloat32Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Float32()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdFloat32Method) GetName() string               { return "float32" }
func (h *CmdFloat32Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdFloat32Method) GetIsStatic() bool             { return true }
func (h *CmdFloat32Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdFloat32Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdFloat32Method) GetReturnType() data.Types     { return data.NewBaseType("void") }

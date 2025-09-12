package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdFloat32Method struct {
	source *v9src.StringCmd
}

func (h *StringCmdFloat32Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Float32()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdFloat32Method) GetName() string               { return "float32" }
func (h *StringCmdFloat32Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdFloat32Method) GetIsStatic() bool             { return true }
func (h *StringCmdFloat32Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdFloat32Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdFloat32Method) GetReturnType() data.Types     { return data.NewBaseType("void") }

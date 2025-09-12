package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdInt64Method struct {
	source *v9src.Cmd
}

func (h *CmdInt64Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Int64()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdInt64Method) GetName() string               { return "int64" }
func (h *CmdInt64Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdInt64Method) GetIsStatic() bool             { return true }
func (h *CmdInt64Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdInt64Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdInt64Method) GetReturnType() data.Types     { return data.NewBaseType("void") }

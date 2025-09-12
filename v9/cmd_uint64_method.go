package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdUint64Method struct {
	source *v9src.Cmd
}

func (h *CmdUint64Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Uint64()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdUint64Method) GetName() string               { return "uint64" }
func (h *CmdUint64Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdUint64Method) GetIsStatic() bool             { return true }
func (h *CmdUint64Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdUint64Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdUint64Method) GetReturnType() data.Types     { return data.NewBaseType("void") }

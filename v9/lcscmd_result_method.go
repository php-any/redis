package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LCSCmdResultMethod struct {
	source *v9src.LCSCmd
}

func (h *LCSCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *LCSCmdResultMethod) GetName() string               { return "result" }
func (h *LCSCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LCSCmdResultMethod) GetIsStatic() bool             { return true }
func (h *LCSCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LCSCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LCSCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

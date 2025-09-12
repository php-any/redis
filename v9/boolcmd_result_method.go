package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolCmdResultMethod struct {
	source *v9src.BoolCmd
}

func (h *BoolCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *BoolCmdResultMethod) GetName() string               { return "result" }
func (h *BoolCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolCmdResultMethod) GetIsStatic() bool             { return true }
func (h *BoolCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

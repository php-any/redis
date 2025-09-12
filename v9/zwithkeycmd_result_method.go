package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdResultMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ZWithKeyCmdResultMethod) GetName() string               { return "result" }
func (h *ZWithKeyCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZWithKeyCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ZWithKeyCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZWithKeyCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZWithKeyCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

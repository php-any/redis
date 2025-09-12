package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdResultMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTSpellCheckCmdResultMethod) GetName() string               { return "result" }
func (h *FTSpellCheckCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdResultMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTSearchCmdResultMethod) GetName() string               { return "result" }
func (h *FTSearchCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

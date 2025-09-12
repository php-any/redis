package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdResultMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTInfoCmdResultMethod) GetName() string               { return "result" }
func (h *FTInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

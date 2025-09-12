package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BFInfoCmdResultMethod struct {
	source *v9src.BFInfoCmd
}

func (h *BFInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *BFInfoCmdResultMethod) GetName() string               { return "result" }
func (h *BFInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BFInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *BFInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BFInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BFInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

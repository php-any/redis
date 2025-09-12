package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TDigestInfoCmdResultMethod struct {
	source *v9src.TDigestInfoCmd
}

func (h *TDigestInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *TDigestInfoCmdResultMethod) GetName() string               { return "result" }
func (h *TDigestInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TDigestInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *TDigestInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TDigestInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TDigestInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

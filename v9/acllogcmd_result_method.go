package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ACLLogCmdResultMethod struct {
	source *v9src.ACLLogCmd
}

func (h *ACLLogCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ACLLogCmdResultMethod) GetName() string               { return "result" }
func (h *ACLLogCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ACLLogCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ACLLogCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ACLLogCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ACLLogCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

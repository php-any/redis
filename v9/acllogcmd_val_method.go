package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ACLLogCmdValMethod struct {
	source *v9src.ACLLogCmd
}

func (h *ACLLogCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *ACLLogCmdValMethod) GetName() string               { return "val" }
func (h *ACLLogCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ACLLogCmdValMethod) GetIsStatic() bool             { return true }
func (h *ACLLogCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ACLLogCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ACLLogCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ACLLogCmdArgsMethod struct {
	source *v9src.ACLLogCmd
}

func (h *ACLLogCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ACLLogCmdArgsMethod) GetName() string               { return "args" }
func (h *ACLLogCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ACLLogCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ACLLogCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ACLLogCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ACLLogCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ACLLogCmdStringMethod struct {
	source *v9src.ACLLogCmd
}

func (h *ACLLogCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ACLLogCmdStringMethod) GetName() string               { return "string" }
func (h *ACLLogCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ACLLogCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ACLLogCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ACLLogCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ACLLogCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

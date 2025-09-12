package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ACLLogCmdFullNameMethod struct {
	source *v9src.ACLLogCmd
}

func (h *ACLLogCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ACLLogCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ACLLogCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ACLLogCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ACLLogCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ACLLogCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ACLLogCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ACLLogCmdErrMethod struct {
	source *v9src.ACLLogCmd
}

func (h *ACLLogCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ACLLogCmdErrMethod) GetName() string               { return "err" }
func (h *ACLLogCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ACLLogCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ACLLogCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ACLLogCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ACLLogCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

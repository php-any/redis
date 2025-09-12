package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyFlagsCmdNameMethod struct {
	source *v9src.KeyFlagsCmd
}

func (h *KeyFlagsCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyFlagsCmdNameMethod) GetName() string               { return "name" }
func (h *KeyFlagsCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyFlagsCmdNameMethod) GetIsStatic() bool             { return true }
func (h *KeyFlagsCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyFlagsCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyFlagsCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

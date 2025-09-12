package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyFlagsCmdArgsMethod struct {
	source *v9src.KeyFlagsCmd
}

func (h *KeyFlagsCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyFlagsCmdArgsMethod) GetName() string               { return "args" }
func (h *KeyFlagsCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyFlagsCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *KeyFlagsCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyFlagsCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyFlagsCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

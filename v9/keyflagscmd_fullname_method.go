package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyFlagsCmdFullNameMethod struct {
	source *v9src.KeyFlagsCmd
}

func (h *KeyFlagsCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyFlagsCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *KeyFlagsCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyFlagsCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *KeyFlagsCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyFlagsCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyFlagsCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

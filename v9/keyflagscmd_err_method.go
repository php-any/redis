package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyFlagsCmdErrMethod struct {
	source *v9src.KeyFlagsCmd
}

func (h *KeyFlagsCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyFlagsCmdErrMethod) GetName() string               { return "err" }
func (h *KeyFlagsCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyFlagsCmdErrMethod) GetIsStatic() bool             { return true }
func (h *KeyFlagsCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyFlagsCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyFlagsCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

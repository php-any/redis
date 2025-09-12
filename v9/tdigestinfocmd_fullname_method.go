package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TDigestInfoCmdFullNameMethod struct {
	source *v9src.TDigestInfoCmd
}

func (h *TDigestInfoCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *TDigestInfoCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *TDigestInfoCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TDigestInfoCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *TDigestInfoCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TDigestInfoCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TDigestInfoCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

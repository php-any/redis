package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TDigestInfoCmdArgsMethod struct {
	source *v9src.TDigestInfoCmd
}

func (h *TDigestInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *TDigestInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *TDigestInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TDigestInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *TDigestInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TDigestInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TDigestInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

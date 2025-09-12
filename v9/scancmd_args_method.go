package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdArgsMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanCmdArgsMethod) GetName() string               { return "args" }
func (h *ScanCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

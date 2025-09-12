package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanDumpCmdArgsMethod struct {
	source *v9src.ScanDumpCmd
}

func (h *ScanDumpCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanDumpCmdArgsMethod) GetName() string               { return "args" }
func (h *ScanDumpCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanDumpCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ScanDumpCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanDumpCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanDumpCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

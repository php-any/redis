package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanDumpCmdFullNameMethod struct {
	source *v9src.ScanDumpCmd
}

func (h *ScanDumpCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanDumpCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ScanDumpCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanDumpCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ScanDumpCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanDumpCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanDumpCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

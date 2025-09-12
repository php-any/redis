package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanDumpCmdErrMethod struct {
	source *v9src.ScanDumpCmd
}

func (h *ScanDumpCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanDumpCmdErrMethod) GetName() string               { return "err" }
func (h *ScanDumpCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanDumpCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ScanDumpCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanDumpCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanDumpCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

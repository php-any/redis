package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdIteratorMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdIteratorMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Iterator()
	return data.NewClassValue(NewScanIteratorClassFrom(ret0), ctx), nil
}

func (h *ScanCmdIteratorMethod) GetName() string               { return "iterator" }
func (h *ScanCmdIteratorMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdIteratorMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdIteratorMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdIteratorMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdIteratorMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }

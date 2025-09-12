package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderSkipInitialScanMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderSkipInitialScanMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.SkipInitialScan()
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderSkipInitialScanMethod) GetName() string { return "skipInitialScan" }
func (h *CreateIndexBuilderSkipInitialScanMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *CreateIndexBuilderSkipInitialScanMethod) GetIsStatic() bool { return true }
func (h *CreateIndexBuilderSkipInitialScanMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *CreateIndexBuilderSkipInitialScanMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *CreateIndexBuilderSkipInitialScanMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}

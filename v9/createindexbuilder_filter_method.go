package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderFilterMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderFilterMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Filter(param0)
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderFilterMethod) GetName() string            { return "filter" }
func (h *CreateIndexBuilderFilterMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CreateIndexBuilderFilterMethod) GetIsStatic() bool          { return true }
func (h *CreateIndexBuilderFilterMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CreateIndexBuilderFilterMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CreateIndexBuilderFilterMethod) GetReturnType() data.Types { return data.NewBaseType("void") }

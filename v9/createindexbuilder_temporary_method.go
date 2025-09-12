package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderTemporaryMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderTemporaryMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Temporary(param0)
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderTemporaryMethod) GetName() string            { return "temporary" }
func (h *CreateIndexBuilderTemporaryMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CreateIndexBuilderTemporaryMethod) GetIsStatic() bool          { return true }
func (h *CreateIndexBuilderTemporaryMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CreateIndexBuilderTemporaryMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CreateIndexBuilderTemporaryMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}

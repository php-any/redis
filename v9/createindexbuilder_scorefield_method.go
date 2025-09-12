package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderScoreFieldMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderScoreFieldMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ScoreField(param0)
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderScoreFieldMethod) GetName() string            { return "scoreField" }
func (h *CreateIndexBuilderScoreFieldMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CreateIndexBuilderScoreFieldMethod) GetIsStatic() bool          { return true }
func (h *CreateIndexBuilderScoreFieldMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CreateIndexBuilderScoreFieldMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CreateIndexBuilderScoreFieldMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}

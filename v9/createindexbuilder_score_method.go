package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderScoreMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderScoreMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[float64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Score(param0)
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderScoreMethod) GetName() string            { return "score" }
func (h *CreateIndexBuilderScoreMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CreateIndexBuilderScoreMethod) GetIsStatic() bool          { return true }
func (h *CreateIndexBuilderScoreMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CreateIndexBuilderScoreMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CreateIndexBuilderScoreMethod) GetReturnType() data.Types { return data.NewBaseType("void") }

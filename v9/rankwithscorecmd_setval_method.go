package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdSetValMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[v9src.RankScore](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *RankWithScoreCmdSetValMethod) GetName() string            { return "setVal" }
func (h *RankWithScoreCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *RankWithScoreCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *RankWithScoreCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *RankWithScoreCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *RankWithScoreCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }

package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdSetFirstKeyPosMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdSetFirstKeyPosMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int8](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetFirstKeyPos(param0)
	return nil, nil
}

func (h *RankWithScoreCmdSetFirstKeyPosMethod) GetName() string { return "setFirstKeyPos" }
func (h *RankWithScoreCmdSetFirstKeyPosMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *RankWithScoreCmdSetFirstKeyPosMethod) GetIsStatic() bool { return true }
func (h *RankWithScoreCmdSetFirstKeyPosMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *RankWithScoreCmdSetFirstKeyPosMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *RankWithScoreCmdSetFirstKeyPosMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}

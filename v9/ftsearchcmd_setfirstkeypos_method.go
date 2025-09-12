package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdSetFirstKeyPosMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdSetFirstKeyPosMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int8](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetFirstKeyPos(param0)
	return nil, nil
}

func (h *FTSearchCmdSetFirstKeyPosMethod) GetName() string            { return "setFirstKeyPos" }
func (h *FTSearchCmdSetFirstKeyPosMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *FTSearchCmdSetFirstKeyPosMethod) GetIsStatic() bool          { return true }
func (h *FTSearchCmdSetFirstKeyPosMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *FTSearchCmdSetFirstKeyPosMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *FTSearchCmdSetFirstKeyPosMethod) GetReturnType() data.Types { return data.NewBaseType("void") }

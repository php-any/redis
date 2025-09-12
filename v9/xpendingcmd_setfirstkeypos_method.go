package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdSetFirstKeyPosMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdSetFirstKeyPosMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int8](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetFirstKeyPos(param0)
	return nil, nil
}

func (h *XPendingCmdSetFirstKeyPosMethod) GetName() string            { return "setFirstKeyPos" }
func (h *XPendingCmdSetFirstKeyPosMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *XPendingCmdSetFirstKeyPosMethod) GetIsStatic() bool          { return true }
func (h *XPendingCmdSetFirstKeyPosMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *XPendingCmdSetFirstKeyPosMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *XPendingCmdSetFirstKeyPosMethod) GetReturnType() data.Types { return data.NewBaseType("void") }

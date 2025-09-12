package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdSetErrMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *XMessageSliceCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *XMessageSliceCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *XMessageSliceCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *XMessageSliceCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *XMessageSliceCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *XMessageSliceCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }

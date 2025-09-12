package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceWithKeyCmdSetErrMethod struct {
	source *v9src.ZSliceWithKeyCmd
}

func (h *ZSliceWithKeyCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *ZSliceWithKeyCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *ZSliceWithKeyCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ZSliceWithKeyCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *ZSliceWithKeyCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ZSliceWithKeyCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ZSliceWithKeyCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }

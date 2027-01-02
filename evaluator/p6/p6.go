package p6

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p5"
)

var _consts = [8]uintptr{1073884, 1099477, 1088066, 1088070, 1136584, 1136592, 1082696, 1082688}

func InitElemSeg_6_0(m *base.Module) {
	m.T0[152] = Fn908
}

package p1

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p0"
)

var _consts = [6]uintptr{1136472, 1136464, 1136456, 1082688, 1082696, 1086136}

func InitElemSeg_1_0(m *base.Module) {
	m.T0[80] = Fn760
	m.T0[475] = Fn1389
}

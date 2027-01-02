package p18

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p17"
	"math"
	"unsafe"
)

func Fn25(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn29(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
	} else {
		m.T0[b].(func(*base.Module, int32))(m, l0)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
	} else {
		Fn1868(m, l0)
		a = m.M
	}
	return
}
func Fn30(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[d].(func(*base.Module, int32, int32))(m, b, c)
	a = m.M
	Fn1868(m, l0)
	a = m.M
	return
}
func Fn34(m *base.Module, l0 int32, l1 int32) {
	Fn1633(m, l0, l1)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn39(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn41(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1063364, 5)
	a = m.M
	return e
}
func Fn45(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn46(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1063220, l1, l2)
	return a
}
func Fn51(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn76(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var l, c, e, n, a, f, o, p, g, h int32
	var d, i, j, k int64
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 1068820
	n = m.G0
	a = n - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	f = l0 & 255
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = o
	p = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = p
	if l3 == 0 {
		j = 32
		k = base.I64_extend_i32_u(int32(14)) << (uint(j) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = k | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = k | base.I64_extend_i32_u(a)
		h = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h)<<(uint(j)%64) | base.I64_extend_i32_u(a+h)
		Fn92(m, 1049567, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3
		d = 32
		i = base.I64_extend_i32_u(int32(14)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = i | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(15))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		g = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(g)<<(uint(d)%64) | base.I64_extend_i32_u(a+g)
		Fn92(m, 1049622, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn78(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var l, c, e, n, a, f, o, p, g, h int32
	var d, i, j, k int64
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 1068836
	n = m.G0
	a = n - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	f = l0 & 255
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = o
	p = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = p
	if l3 == 0 {
		j = 32
		k = base.I64_extend_i32_u(int32(14)) << (uint(j) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = k | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = k | base.I64_extend_i32_u(a)
		h = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h)<<(uint(j)%64) | base.I64_extend_i32_u(a+h)
		Fn92(m, 1049567, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3
		d = 32
		i = base.I64_extend_i32_u(int32(14)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = i | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(15))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		g = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(g)<<(uint(d)%64) | base.I64_extend_i32_u(a+g)
		Fn92(m, 1049622, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a int32
	c = 1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1<<(uint(c)%32) | c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn90(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l2 == -1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	if c != 0 {
		return 1
	}
a:
	if l3 == 0 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, l4)
	a = m.M
	return e
}
func Fn118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, e, o, b, f, p, c int32
	var g, i, j, h, k, l int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 1 {
		f = 0
		p = m.G0
		c = p - 32
		m.G0 = c
		if uint32(l1) < uint32(f) {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
			k = base.I64_extend_i32_u(int32(1)) << 32
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+12)
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+8)
			Fn92(m, 1049171, c+16, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if uint32(l1) < uint32(d) {
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
				l = base.I64_extend_i32_u(int32(1)) << 32
				*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
				*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
				Fn92(m, 1049228, c+16, l2)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				h = base.I64_extend_i32_u(int32(1)) << 32
				if uint32(f) <= uint32(d) {
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
					Fn92(m, 1049228, c+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
					Fn92(m, 1048753, c+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		o = m.G0
		b = o - 32
		m.G0 = b
		if uint32(l1) < uint32(d) {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
			i = base.I64_extend_i32_u(int32(1)) << 32
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
			Fn92(m, 1049171, b+16, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if uint32(l1) < uint32(e) {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
				j = base.I64_extend_i32_u(int32(1)) << 32
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
				Fn92(m, 1049228, b+16, l2)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				g = base.I64_extend_i32_u(int32(1)) << 32
				if uint32(d) <= uint32(e) {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
					Fn92(m, 1049228, b+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
					Fn92(m, 1048753, b+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func Fn125(m *base.Module, l0 int32) {
	Fn92(m, 1070412, 87, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn126(m *base.Module, l0 int32) {
	b := m.M
	var e, c, d, f, a, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = 20
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(d)<<32 | base.I64_extend_i32_u(c+15)
	f = m.G0
	a = f - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1050220
	g = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn127(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn117(m, l1, 1075066, 24)
	return a
}
func Fn128(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, a, f int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(c+15)
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1050220
	f = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn129(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn117(m, l1, 1075034, 32)
	return a
}
func Fn132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn91(m, b, c, d, e)
	a = m.M
	return f
}
func Fn135(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 51
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1070960
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn136(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 115
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1070985
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn137(m *base.Module) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 153
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1071636
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 1071712
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn142(m, l0, l1)
	return a
}
func Fn146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	return f
}
func Fn158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn91(m, b, c, d, e)
	a = m.M
	return f
}
func Fn164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b != 0 {
		d = Fn117(m, l1, 1074423, 4)
		a = m.M
		return d
	}
	c = Fn117(m, l1, 1074418, 5)
	a = m.M
	return c
}
func Fn165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn151(m, b, c+-1, l1)
	a = m.M
	return d
}
func Fn167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[3])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, d, e)
	a = m.M
	return h
}
func Fn170(m *base.Module, l0 int32) int32 {
	return 43
}
func Fn171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1069424, l1, l2)
	return a
}
func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c int32
	b = Fn1865(m, 4)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1075592
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	c = 4
	Fn1632(m, c, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	return f
}
func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e = Fn91(m, c, d, l1, l2)
	a = m.M
	return e
}
func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	return f
}
func Fn182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1075680, l1, l2)
	return a
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c int32
	b = Fn1865(m, 4)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1075592
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	c = 4
	Fn1632(m, c, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c int32
	b = Fn1865(m, 4)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1075592
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	c = 4
	Fn1632(m, c, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e = Fn117(m, l1, c, d)
	a = m.M
	return e
}
func Fn199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, b, d, f, e, l, n, o, g, p, q, r, s, t, D int32
	var E, u, h, c, v, w, x, y, F, i, j, z, G, k, A, H int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = m.G0
	b = C - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(d) < 1000 {
		h = 10
		c = d
		goto a
	}
	f = 10
	e = d
b:
	l = b + 6 + f
	n = -4
	o = 10000
	g = base.I32_div_u_s(e, o)
	p = e - g*o
	q = 65535
	r = 100
	s = base.I32_div_u_s(p&q, r)
	t = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(t)%32))+uint32(_consts[7]))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((p-s*r)&q<<(uint(t)%32))+uint32(_consts[7]))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(E)
	u = f + n
	if 9999999 < uint32(e) {
		f = u
		e = g
		goto b
	}
	h = u
	c = g
a:
	if 9 < uint32(c) {
		goto c
	}
	i = c
	j = h
d:
	if d == 0 {
		goto e
	}
	if i == 0 {
		k = j
		goto f
	}
e:
	z = j + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(b+6+z))) = uint8(G)
	k = z
f:
	A = 1
	H = Fn109(m, l1, A, A, 0, b+6+k, 10-k)
	a = m.M
	m.G0 = b + 16
	return H
c:
	v = h + -2
	w = 65535
	x = 100
	y = base.I32_div_u_s(c&w, x)
	F = int32(*(*uint16)(unsafe.Add(a, uint32((c-y*x)&w<<1)+uint32(_consts[7]))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+v))) = uint16(F)
	i = y
	j = v
	goto d
}
func Fn200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var l, c, e, n, a, f, o, p, g, h int32
	var d, i, j, k int64
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 1076644
	n = m.G0
	a = n - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	f = l0 & 255
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = o
	p = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = p
	if l3 == 0 {
		j = 32
		k = base.I64_extend_i32_u(int32(14)) << (uint(j) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = k | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = k | base.I64_extend_i32_u(a)
		h = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h)<<(uint(j)%64) | base.I64_extend_i32_u(a+h)
		Fn92(m, 1049567, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3
		d = 32
		i = base.I64_extend_i32_u(int32(14)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = i | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(15))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		g = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(g)<<(uint(d)%64) | base.I64_extend_i32_u(a+g)
		Fn92(m, 1049622, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn250(m *base.Module, l0 int32) {
	b := m.M
	var a, d, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == -1 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(a)+4))
		c = d + -1
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
		if c != 0 {
		} else {
			Fn1868(m, a)
			b = m.M
		}
	}
	return
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, d, r, e, c, s int32
	var t, u, v, w, x, f int64
	var y float64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch h {
	default:
		d = 7
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
a:
	r = m.G0
	e = 48
	c = r - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	f = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(f)%64) | base.I64_extend_i32_u(c+16)
	s = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + e
	m.G0 = b + 16
	return s
f:
	d = 11
	goto g
e:
	q = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	goto a
d:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = v
	p = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	goto a
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch k {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	goto a
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(i)
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	goto a
i:
	y = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = y
	o = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	goto a
h:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	goto a
}
func Fn318(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	return
}
func Fn321(m *base.Module, l0 int32) {
	a := m.M
	var k, l, e, f, g, c, d, n, h, o, b, i, p, q, j, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == -1 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		if l != 1 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if f == 0 {
			} else {
				g = f
				c = e + 24
				for {
					d = c + -16
					n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					h = 3
					if n&h != h {
					} else {
						*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16843009
						o = *(*int32)(unsafe.Add(a, uint32(d)))
						*(*int64)(unsafe.Add(a, uint32(d))) = 72340172838076673
						b = o ^ 3
						i = *(*int32)(unsafe.Add(a, uint32(b)+12))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + -1
						if i != 0 {
						} else {
							p = *(*int32)(unsafe.Add(a, uint32(b)))
							if p == 0 {
							} else {
								q = *(*int32)(unsafe.Add(a, uint32(b+4)))
								Fn1867(m, q)
								a = m.M
							}
							Fn1867(m, b)
							a = m.M
						}
					}
					Fn333(m, c)
					a = m.M
					j = g + -1
					if j != 0 {
						g = j
						c = c + 64
						continue
					}
					break
					break
				}
			}
			r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if r == 0 {
			} else {
				Fn1867(m, e)
				a = m.M
			}
		}
	}
	return
}
func Fn323(m *base.Module, l0 int32) {
	a := m.M
	var F, g, k, l, n, o, e, p, G, H, I, J, q, r, s, t int32
	var h, u, K, c, b, i, v, w, x, y, f, z, L, N, O, P int32
	var A, B, C, D, j, E, Q, d int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g < 0 {
		goto e
	}
	k = 21
f:
	switch k {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto g
	case 14:
		goto h
	case 17, 19:
		goto i
	case 20:
		goto j
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto k
	}
	o = n
	e = l
l:
	Fn324(m, e)
	a = m.M
	Fn324(m, e+16)
	a = m.M
	p = o + -1
	if p != 0 {
		o = p
		e = e + 32
		goto l
	}
k:
	if g == 0 {
		goto b
	}
	c = l
c:
	Fn1867(m, c)
	a = m.M
b:
	b = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i < 0 {
		goto m
	}
	v = 21
n:
	switch v {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto o
	case 14:
		goto p
	case 17, 19:
		goto q
	case 20:
		goto r
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto s
	}
	y = x
	f = w
t:
	Fn324(m, f)
	a = m.M
	Fn324(m, f+16)
	a = m.M
	z = y + -1
	if z != 0 {
		y = z
		f = f + 32
		goto t
	}
s:
	if i == 0 {
		goto a
	}
	d = w
d:
	Fn1867(m, d)
	a = m.M
a:
	return
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto u
	}
	t = s
	h = r
v:
	Fn324(m, h)
	a = m.M
	u = t + -1
	if u != 0 {
		t = u
		h = h + 16
		goto v
	}
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto b
	}
	c = r
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn324(m, q)
	a = m.M
	c = q
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = J
	goto c
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = H
	goto c
e:
	k = g ^ -2147483648
	goto f
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == 0 {
		goto w
	}
	D = C
	j = B
x:
	Fn324(m, j)
	a = m.M
	E = D + -1
	if E != 0 {
		D = E
		j = j + 16
		goto x
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == 0 {
		goto a
	}
	d = B
	goto d
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn324(m, A)
	a = m.M
	d = A
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = P
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = N
	goto d
m:
	v = i ^ -2147483648
	goto n
}
func Fn335(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn336(m *base.Module, l0 int32) {
	a := m.M
	var b, z, j, i, A, d, k, B, C, D, l, n, g, o, h, E int32
	var p, F, e, q, G, H, r, I, s, t, u, c, v, J, w, K int32
	var f, x, L, N, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	j = 3
	if z&j != j {
	} else {
		i = b + 100
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16843009
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(i))) = 72340172838076673
		d = A ^ 3
		k = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + -1
		if k != 0 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(d)))
			if B == 0 {
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(d+4)))
				Fn1867(m, C)
				a = m.M
			}
			Fn1867(m, d)
			a = m.M
		}
	}
	Fn333(m, b+40)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D != 1 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+24))
		n = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if n == 0 {
		} else {
			g = l + 24
			o = n
			for {
				h = g + -16
				E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
				p = 3
				if E&p != p {
				} else {
					*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
					F = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
					e = F ^ 3
					q = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = q + -1
					if q != 0 {
					} else {
						G = *(*int32)(unsafe.Add(a, uint32(e)))
						if G == 0 {
						} else {
							H = *(*int32)(unsafe.Add(a, uint32(e+4)))
							Fn1867(m, H)
							a = m.M
						}
						Fn1867(m, e)
						a = m.M
					}
				}
				Fn333(m, g)
				a = m.M
				r = o + -1
				if r != 0 {
					g = g + 64
					o = r
					continue
				}
				break
				break
			}
		}
		I = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if I == 0 {
		} else {
			Fn1867(m, l)
			a = m.M
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == -1 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)+92))
		u = *(*int32)(unsafe.Add(a, uint32(b)+96))
		if u == 0 {
		} else {
			c = t
			v = u
			for {
				J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				w = 3
				if J&w != w {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16843009
					K = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int64)(unsafe.Add(a, uint32(c))) = 72340172838076673
					f = K ^ 3
					x = *(*int32)(unsafe.Add(a, uint32(f)+12))
					*(*int32)(unsafe.Add(a, uint32(f)+12)) = x + -1
					if x != 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(f)))
						if L == 0 {
						} else {
							N = *(*int32)(unsafe.Add(a, uint32(f+4)))
							Fn1867(m, N)
							a = m.M
						}
						Fn1867(m, f)
						a = m.M
					}
				}
				y = v + -1
				if y != 0 {
					c = c + 12
					v = y
					continue
				}
				break
				break
			}
		}
		if s == 0 {
		} else {
			Fn1867(m, t)
			a = m.M
		}
	}
	Fn1868(m, b)
	a = m.M
	return
}
func Fn342(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, b, h, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		d = g + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			if b == -1 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+4))
				e = h + -1
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
				if e != 0 {
				} else {
					Fn1867(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn357(m *base.Module, l0 int32) {
	a := m.M
	var I, b, n, o, p, d, c, q, e, r, f, s, g, J, t, u int32
	var K, L, v, h, w, i, x, j, N, y, z, O, P, A, B, C int32
	var D, E, k, F, l, Q, G, H int32
	I = m.G0
	b = I - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -1 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if p == 0 {
		} else {
			d = 0
			for {
				c = o + d<<5
				q = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if q == e {
				} else {
					r = int32(uint32(q-e) >> 2)
					f = e
					for {
						s = *(*int32)(unsafe.Add(a, uint32(f)))
						if s&7 != 0 {
						} else {
							g = s + -8
							J = *(*int32)(unsafe.Add(a, uint32(g)))
							t = J + -1
							*(*int32)(unsafe.Add(a, uint32(g))) = t
							*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
							if t != 0 {
							} else {
								Fn244(m, b+4)
								a = m.M
							}
						}
						u = r + -1
						if u != 0 {
							r = u
							f = f + 4
							continue
						}
						break
						break
					}
				}
				K = *(*int32)(unsafe.Add(a, uint32(c)+8))
				if K == 0 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(c)))
					Fn1867(m, L)
					a = m.M
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+28))
				h = *(*int32)(unsafe.Add(a, uint32(c)+20))
				if v == h {
				} else {
					w = int32(uint32(v-h) >> 2)
					i = h
					for {
						x = *(*int32)(unsafe.Add(a, uint32(i)))
						if x&7 != 0 {
						} else {
							j = x + -8
							N = *(*int32)(unsafe.Add(a, uint32(j)))
							y = N + -1
							*(*int32)(unsafe.Add(a, uint32(j))) = y
							*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
							if y != 0 {
							} else {
								Fn244(m, b+8)
								a = m.M
							}
						}
						z = w + -1
						if z != 0 {
							w = z
							i = i + 4
							continue
						}
						break
						break
					}
				}
				O = *(*int32)(unsafe.Add(a, uint32(c)+24))
				if O == 0 {
				} else {
					P = *(*int32)(unsafe.Add(a, uint32(c)+16))
					Fn1867(m, P)
					a = m.M
				}
				A = d + 1
				if A != p {
					d = A
					continue
				}
				break
				break
			}
		}
		if n == 0 {
		} else {
			Fn1867(m, o)
			a = m.M
		}
		B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if B == -1 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if D == 0 {
			} else {
				E = D
				k = C
				for {
					F = *(*int32)(unsafe.Add(a, uint32(k)))
					if F&7 != 0 {
					} else {
						l = F + -8
						Q = *(*int32)(unsafe.Add(a, uint32(l)))
						G = Q + -1
						*(*int32)(unsafe.Add(a, uint32(l))) = G
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
						if G != 0 {
						} else {
							Fn244(m, b+12)
							a = m.M
						}
					}
					H = E + -1
					if H != 0 {
						E = H
						k = k + 4
						continue
					}
					break
					break
				}
			}
			if B == 0 {
			} else {
				Fn1867(m, C)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn363(m *base.Module, l0 int32, l1 int32) {
	var a int32
	if l1 == 0 {
	} else {
		a = l1 << 2 & -8
		if a+l1 == -17 {
		} else {
			Fn1868(m, l0-a+-8)
		}
	}
	return
}
func Fn369(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == -1 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(a)+4))
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + -1
		if c != 1 {
		} else {
			Fn1868(m, a)
			b = m.M
		}
	}
	return
}
func Fn373(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	c = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
	} else {
		Fn367(m, l0)
		a = m.M
	}
	return
}
func Fn376(m *base.Module, l0 int32) {
	a := m.M
	var f, k, g, l, d, b, n, h, e, o, i, c, p, q, r, s int32
	var t, u, v, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = k + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
	} else {
		l = m.G0
		d = l - 16
		m.G0 = d
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if n != 0 {
			c = *(*int32)(unsafe.Add(a, uint32(b)+16))
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			if p == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)+4))
				Fn1867(m, q)
				a = m.M
			}
			r = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if r == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)+16))
				Fn1867(m, s)
				a = m.M
			}
			t = *(*int32)(unsafe.Add(a, uint32(c)+24))
			if t == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)+28))
				Fn1867(m, u)
				a = m.M
			}
			Fn1867(m, c)
			a = m.M
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if h&7 != 0 {
			} else {
				e = h + -8
				o = *(*int32)(unsafe.Add(a, uint32(e)))
				i = o + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = i
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
				if i != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
		}
		if b == -1 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)+4))
			j = v + -1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
			if j != 0 {
			} else {
				Fn1867(m, b)
				a = m.M
			}
		}
		m.G0 = d + 16
	}
	return
}
func Fn391(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn401(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.T0[d].(func(*base.Module, int32))(m, b)
		a = m.M
	}
	return
}
func Fn407(m *base.Module, l0 int32) {
	Fn1656(m, l0)
	return
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, h, i, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, j, U, k, c, V, f, l int32
	var n, o, p, e, q, W, X, Y, Z, r, s, t, u, g, v, aa int32
	var d int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, w int64
	var ap float32
	var aq float64
	x = m.G0
	b = x - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < 0 {
		goto e
	}
	i = 21
f:
	switch i {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	case 16, 17:
		j = 8
		goto d
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
a:
	U = m.G0
	k = 48
	c = U - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	w = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(w)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(w)%64) | base.I64_extend_i32_u(c+16)
	V = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + k
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f < 0 {
		goto z
	}
	l = 21
A:
	switch l {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto B
	case 14:
		goto C
	case 17, 19:
		goto D
	case 20:
		goto E
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto F
	}
	p = o
	e = n
G:
	Fn324(m, e)
	a = m.M
	Fn324(m, e+16)
	a = m.M
	q = p + -1
	if q != 0 {
		p = q
		e = e + 32
		goto G
	}
F:
	if f == 0 {
		goto b
	}
	d = n
c:
	Fn1867(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return V
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	goto a
y:
	j = 11
	goto d
x:
	T = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	goto a
w:
	S = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	goto a
v:
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	goto a
u:
	am = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = am
	Q = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
	goto a
t:
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = al
	P = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	goto a
s:
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ak
	O = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
	goto a
r:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aj
	N = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	goto a
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	goto a
p:
	aq = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aq
	J = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	goto a
o:
	ap = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_promote_f32(ap)
	I = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	goto a
n:
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	goto a
m:
	ah = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	goto a
l:
	ag = int64(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
	goto a
k:
	af = int64(*(*int8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	goto a
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	goto a
i:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	goto a
h:
	ac = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	goto a
g:
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	goto a
e:
	i = h ^ -2147483648
	goto f
E:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto H
	}
	u = t
	g = s
I:
	Fn324(m, g)
	a = m.M
	v = u + -1
	if v != 0 {
		u = v
		g = g + 16
		goto I
	}
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		goto b
	}
	d = s
	goto c
D:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn324(m, r)
	a = m.M
	d = r
	goto c
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Z
	goto c
B:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = X
	goto c
z:
	l = f ^ -2147483648
	goto A
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, d, e, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, f, F, g, c, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, h int64
	var W float32
	var X float64
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < 0 {
		goto c
	}
	e = 21
d:
	switch e {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16, 17:
		f = 8
		goto b
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(j)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
a:
	F = m.G0
	g = 48
	c = F - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	h = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h)%64) | base.I64_extend_i32_u(c+16)
	G = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + g
	m.G0 = b + 16
	return G
b:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	goto a
w:
	f = 11
	goto b
v:
	E = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	goto a
u:
	D = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	goto a
t:
	C = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	goto a
s:
	T = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = T
	B = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	goto a
r:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = S
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	goto a
q:
	R = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = R
	z = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	goto a
p:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Q
	y = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	goto a
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	goto a
n:
	X = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = X
	v = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	goto a
m:
	W = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_promote_f32(W)
	u = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	goto a
l:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	goto a
k:
	O = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	goto a
j:
	N = int64(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	goto a
i:
	L = int64(*(*int8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	goto a
h:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	goto a
g:
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	goto a
f:
	I = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	goto a
e:
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	goto a
c:
	e = d ^ -2147483648
	goto d
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&7 != 0 {
		goto a
	}
	c = b + -8
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b&3 + -1 {
	default:
		c = Fn117(m, l1, l0+1, int32(uint32(b)>>2))
		a = m.M
		return c
	case 1, 2:
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = Fn117(m, l1, d, e)
		a = m.M
		return f
	}
}
func Fn707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn715(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c int32
	var e, f int64
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1656(m, b+8)
	a = m.M
	Fn408(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&7 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if c != -1 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, g, A, h, i, B, j, c, C, k, l, n, d, o, p int32
	var D, q, r, e, s, t, E, u, F, v, w, f, x, y, G int32
	var H int64
	z = m.G0
	b = z - 16
	m.G0 = b
	Fn692(m, b+8, l1, l2)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	h = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
	} else {
		Fn367(m, l1+8)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
	} else {
		Fn367(m, l1+16)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		k = C + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		if k != 0 {
		} else {
			Fn367(m, l1)
			a = m.M
		}
	}
	Fn333(m, l1+24)
	a = m.M
	Fn333(m, l1+64)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n == 0 {
	} else {
		d = l
		o = n
		for {
			Fn333(m, d)
			a = m.M
			p = o + -1
			if p != 0 {
				d = d + 40
				o = p
				continue
			}
			break
			break
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if D == 0 {
	} else {
		Fn1867(m, l)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if r == 0 {
	} else {
		e = q
		s = r
		for {
			Fn333(m, e)
			a = m.M
			t = s + -1
			if t != 0 {
				e = e + 40
				s = t
				continue
			}
			break
			break
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if E == 0 {
	} else {
		Fn1867(m, q)
		a = m.M
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if u == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		Fn1867(m, F+(u^-1)<<2&-8)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if w == 0 {
	} else {
		f = v
		x = w
		for {
			Fn282(m, f)
			a = m.M
			y = x + -1
			if y != 0 {
				f = f + 136
				x = y
				continue
			}
			break
			break
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if G == 0 {
	} else {
		Fn1867(m, v)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 16
	return
}
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, e, o, f, g, p, h, i, q, j, r, k, d, s, b int32
	var l, t, u int32
	var v int64
	n = m.G0
	c = n - 16
	m.G0 = c
	Fn705(m, c+8, l1, l2)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
	} else {
		Fn367(m, l1)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
	} else {
		Fn380(m, l1+8)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
	} else {
		Fn367(m, l1+12)
		a = m.M
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	k = 3
	if r&k != k {
	} else {
		d = l1 + 20
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16843009
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d))) = 72340172838076673
		b = s ^ 3
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + -1
		if l != 0 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)))
			if t == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn1867(m, u)
				a = m.M
			}
			Fn1867(m, b)
			a = m.M
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = c + 16
	return
}
func Fn744(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, f, c, d, j, a int32
	var e, g, h int64
	i = *(*int32)(unsafe.Add(b, uint32(l0)+260))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	c = i - f
	if l1 == c {
		goto a
	}
	if uint32(c) < uint32(l1) {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+260)) = f + l1
a:
	return
b:
	d = 1092504
	j = m.G0
	a = j - 32
	m.G0 = a
	if uint32(c) < uint32(l1) {
		goto c
	}
	if uint32(c) < uint32(c) {
		goto d
	}
	e = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(l1) <= uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	Fn92(m, 1048753, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	Fn92(m, 1049228, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	h = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h | base.I64_extend_i32_u(a+8)
	Fn92(m, 1049228, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	g = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g | base.I64_extend_i32_u(a+8)
	Fn92(m, 1049171, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn758(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = Fn1865(m, 272)
	b = m.M
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		base.MemoryCopy(m, a+8, l0, int32(264))
		return a
	}
	Fn1632(m, 272, 4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn795(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	var d, e int64
	b = Fn1865(m, 28)
	a = m.M
	if b != 0 {
		*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
		d = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		return b
	}
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn798(m *base.Module, l0 int32) {
	a := m.M
	var c, A, n, B, b, o, g, h, p, i, q, j, r, s, d, t int32
	var u, C, D, v, k, E, w, x, F, G, e int32
	var H, l, I, y, z, f, J int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != 0 {
		G = m.G0
		e = G - 16
		m.G0 = e
		*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(e+15)
		Fn92(m, 1050220, e, 1094844)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
		n = l0 + 112
		B = m.G0
		b = B - 32
		m.G0 = b
		o = *(*int32)(unsafe.Add(a, uint32(n)+12))
		if o == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(n)))
			H = *(*int64)(unsafe.Add(a, uint32(g)))
			h = g
			p = o
			i = g + 8
			l = (H ^ -1) & -9187201950435737472
			for {
				if l != 0 {
					d = h
					t = i
					f = l
				} else {
					q = h
					j = i
					for {
						r = j + 8
						s = q + -96
						I = *(*int64)(unsafe.Add(a, uint32(j)))
						y = -9187201950435737472
						z = I & y
						if z == y {
							q = s
							j = r
							continue
						}
						break
						break
					}
					d = s
					t = r
					f = z ^ -9187201950435737472
				}
				u = 0
				Fn276(m, b+20, d+(u-int32(uint32(base.I32_wrap_i64(base.I64_ctz(f)))>>3))*12+-12)
				a = m.M
				C = *(*int32)(unsafe.Add(a, uint32(b)+28))
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
				J = *(*int64)(unsafe.Add(a, uint32(b)+20))
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
				Fn734(m, b, c+16, b+8, u, d)
				a = m.M
				D = *(*int32)(unsafe.Add(a, uint32(b)))
				switch D {
				case 0, 2:
				default:
					v = *(*int32)(unsafe.Add(a, uint32(b)+4))
					if v&7 != 0 {
					} else {
						k = v + -8
						E = *(*int32)(unsafe.Add(a, uint32(k)))
						w = E + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = w
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
						if w != 0 {
						} else {
							Fn244(m, b+20)
							a = m.M
						}
					}
				}
				x = p + -1
				if x != 0 {
					h = d
					p = x
					i = t
					l = (f + -1) & f
					continue
				}
				break
				break
			}
		}
		m.G0 = b + 32
		F = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
		return
	}
}
func Fn807(m *base.Module) int32 {
	var a int32
	a = Fn1865(m, 40)
	if a != 0 {
		return a
	}
	Fn1632(m, 40, 4)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn932(m, b, l1)
	a = m.M
	return c
}
func Fn829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = Fn91(m, c, d, e, f)
	a = m.M
	return g
}
func Fn920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, g, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(b) < uint32(f) {
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b + c
		g = Fn701(m, l1, b)
		a = m.M
		d = g
		e = c
	} else {
		d = l1
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
}
func Fn926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = c - e
	if uint32(c) < uint32(d) {
		b = 0
	} else {
		b = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn939(m, c, l1)
	a = m.M
	return d
}
func Fn943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch c&3 + -1 {
	default:
		d = Fn147(m, b+1, int32(uint32(c)>>2), l1)
		a = m.M
		return d
	case 1, 2:
		e = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = Fn147(m, e, f, l1)
		a = m.M
		return g
	}
}
func Fn944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn237(m, b, l1)
	a = m.M
	return c
}
func Fn957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn237(m, c, l1)
	a = m.M
	return d
}
func Fn958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn932(m, c, l1)
	a = m.M
	return d
}
func Fn959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098980, 14)
	a = m.M
	return e
}
func Fn962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != 0 {
		e = Fn117(m, l1, 1074423, 4)
		a = m.M
		return e
	}
	d = Fn117(m, l1, 1074418, 5)
	a = m.M
	return d
}
func Fn963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch c&3 + -1 {
	default:
		d = Fn117(m, l1, b+1, int32(uint32(c)>>2))
		a = m.M
		return d
	case 1, 2:
		e = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = Fn117(m, l1, e, f)
		a = m.M
		return g
	}
}
func Fn965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn760(m, b, l1)
	a = m.M
	return c
}
func Fn967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b&3 + -1 {
	default:
		c = Fn147(m, l0+1, int32(uint32(b)>>2), l1)
		a = m.M
		return c
	case 1, 2:
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = Fn147(m, d, e, l1)
		a = m.M
		return f
	}
}
func Fn968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[9])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, d, e)
	a = m.M
	return h
}
func Fn970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1085120, 5)
	a = m.M
	return e
}
func Fn977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099012, 8)
	a = m.M
	return e
}
func Fn978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, b, c, d)
	a = m.M
	return g
}
func Fn979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097429, 17)
	a = m.M
	return e
}
func Fn980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097489, 10)
	a = m.M
	return e
}
func Fn981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119578, 9)
	a = m.M
	return e
}
func Fn982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119574, 4)
	a = m.M
	return e
}
func Fn983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119610, 8)
	a = m.M
	return e
}
func Fn984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097356, 39)
	a = m.M
	return e
}
func Fn985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097395, 16)
	a = m.M
	return e
}
func Fn986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097660, 12)
	a = m.M
	return e
}
func Fn987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097411, 18)
	a = m.M
	return e
}
func Fn988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097836, 35)
	a = m.M
	return e
}
func Fn989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098440, 35)
	a = m.M
	return e
}
func Fn990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098144, 37)
	a = m.M
	return e
}
func Fn991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097672, 15)
	a = m.M
	return e
}
func Fn992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097687, 18)
	a = m.M
	return e
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097705, 19)
	a = m.M
	return e
}
func Fn994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097724, 17)
	a = m.M
	return e
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097871, 44)
	a = m.M
	return e
}
func Fn996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098475, 44)
	a = m.M
	return e
}
func Fn997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098181, 46)
	a = m.M
	return e
}
func Fn998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097915, 33)
	a = m.M
	return e
}
func Fn999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098519, 32)
	a = m.M
	return e
}
func Fn1000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099020, 32)
	a = m.M
	return e
}
func Fn1001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099403, 32)
	a = m.M
	return e
}
func Fn1002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099732, 35)
	a = m.M
	return e
}
func Fn1003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099800, 32)
	a = m.M
	return e
}
func Fn1004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098227, 33)
	a = m.M
	return e
}
func Fn1005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097741, 27)
	a = m.M
	return e
}
func Fn1006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097948, 38)
	a = m.M
	return e
}
func Fn1007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098551, 36)
	a = m.M
	return e
}
func Fn1008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099052, 37)
	a = m.M
	return e
}
func Fn1009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099435, 42)
	a = m.M
	return e
}
func Fn1010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099767, 33)
	a = m.M
	return e
}
func Fn1011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099832, 35)
	a = m.M
	return e
}
func Fn1012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099882, 35)
	a = m.M
	return e
}
func Fn1013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1100050, 40)
	a = m.M
	return e
}
func Fn1014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098260, 39)
	a = m.M
	return e
}
func Fn1015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1076629, 12)
	a = m.M
	return e
}
func Fn1016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119672, 3)
	a = m.M
	return e
}
func Fn1017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097446, 43)
	a = m.M
	return e
}
func Fn1018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119683, 2)
	a = m.M
	return e
}
func Fn1019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn1020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
}
func Fn1026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn1033(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn1042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1084168, l1, l2)
	return a
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1091972, l1, l2)
	return a
}
func Fn1044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1100180
	return
}
func Fn1046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d int32
	var e int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		b = Fn1864(m, 20)
		a = m.M
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
			d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			e = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b))) = e
			Fn1868(m, l0)
			a = m.M
			return b
		}
		Fn34(m, 4, 20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return l0
	}
}
func Fn1049(m *base.Module, l0 int32) {
	a := m.M
	var h, i, c, d, b, e, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(i)
	if h != 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = d + -1
			if d != 1 {
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0)))
				e = *(*int32)(unsafe.Add(a, uint32(b)+8))
				f = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = f + -1
				if f != 1 {
				} else {
					Fn1648(m, b+8)
					a = m.M
				}
				if b == -1 {
				} else {
					g = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + -1
					if g != 1 {
					} else {
						Fn1867(m, b)
						a = m.M
					}
				}
			}
		}
	}
	return
}
func Fn1058(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1060(m *base.Module, l0 int32) {
	a := m.M
	var F, g, k, l, n, o, e, p, G, H, I, J, q, r, s, t int32
	var h, u, K, c, b, i, v, w, x, y, f, z, L, N, O, P int32
	var A, B, C, D, j, E, Q, d int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g < 0 {
		goto e
	}
	k = 21
f:
	switch k {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto g
	case 14:
		goto h
	case 17, 19:
		goto i
	case 20:
		goto j
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto k
	}
	o = n
	e = l
l:
	Fn1061(m, e)
	a = m.M
	Fn1061(m, e+16)
	a = m.M
	p = o + -1
	if p != 0 {
		o = p
		e = e + 32
		goto l
	}
k:
	if g == 0 {
		goto b
	}
	c = l
c:
	Fn1867(m, c)
	a = m.M
b:
	b = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i < 0 {
		goto m
	}
	v = 21
n:
	switch v {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto o
	case 14:
		goto p
	case 17, 19:
		goto q
	case 20:
		goto r
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto s
	}
	y = x
	f = w
t:
	Fn1061(m, f)
	a = m.M
	Fn1061(m, f+16)
	a = m.M
	z = y + -1
	if z != 0 {
		y = z
		f = f + 32
		goto t
	}
s:
	if i == 0 {
		goto a
	}
	d = w
d:
	Fn1867(m, d)
	a = m.M
a:
	return
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto u
	}
	t = s
	h = r
v:
	Fn1061(m, h)
	a = m.M
	u = t + -1
	if u != 0 {
		t = u
		h = h + 16
		goto v
	}
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto b
	}
	c = r
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1061(m, q)
	a = m.M
	c = q
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = J
	goto c
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = H
	goto c
e:
	k = g ^ -2147483648
	goto f
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == 0 {
		goto w
	}
	D = C
	j = B
x:
	Fn1061(m, j)
	a = m.M
	E = D + -1
	if E != 0 {
		D = E
		j = j + 16
		goto x
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == 0 {
		goto a
	}
	d = B
	goto d
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1061(m, A)
	a = m.M
	d = A
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = P
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = N
	goto d
m:
	v = i ^ -2147483648
	goto n
}
func Fn1067(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, e, b, f, h, i, j, k, l, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == -1 {
	} else {
		Fn1075(m, l0+16)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if d == 0 {
		} else {
			e = d
			b = c
			for {
				Fn1073(m, b)
				a = m.M
				f = e + -1
				if f != 0 {
					e = f
					b = b + 160
					continue
				}
				break
				break
			}
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if h == 0 {
		} else {
			Fn1867(m, c)
			a = m.M
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if i == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			Fn1867(m, j)
			a = m.M
		}
		k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if k == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			Fn1867(m, l)
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if n == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			Fn1867(m, o)
			a = m.M
		}
	}
	return
}
func Fn1072(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1082(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.T0[c].(func(*base.Module, int32))(m, d)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		Fn1868(m, f)
		a = m.M
	}
	return
}
func Fn1085(m *base.Module, l0 int32, l1 int32) {
	if l0 <= 0 {
	} else {
		Fn1868(m, l1)
	}
	return
}
func Fn1093(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn1868(m, d)
		a = m.M
	}
	if l0 == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
		if b != 1 {
		} else {
			Fn1868(m, l0)
			a = m.M
		}
	}
	return
}
func Fn1100(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1109(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.T0[d].(func(*base.Module, int32))(m, b)
		a = m.M
	}
	return
}
func Fn1110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1100404
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 + 12
	return
}
func Fn1111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1100492
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 + 12
	return
}
func Fn1112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1100580
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 + 12
	return
}
func Fn1116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1100952
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn1117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1101012
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn1118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1101072
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn1119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d int64
	var a int32
	c = *(*int64)(unsafe.Add(b, uint32(l1)))
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if c^-7821371291198649768|(d^-2700714206577243659) == 0 {
		a = l0 + 12
	} else {
		a = 0
	}
	return a
}
func Fn1120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d int64
	var a int32
	c = *(*int64)(unsafe.Add(b, uint32(l1)))
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if c^-8013314823250896153|(d^-2929774132220510801) == 0 {
		a = l0 + 12
	} else {
		a = 0
	}
	return a
}
func Fn1121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d int64
	var a int32
	c = *(*int64)(unsafe.Add(b, uint32(l1)))
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if c^2936587438343166664|(d^4228102534824378161) == 0 {
		a = l0 + 12
	} else {
		a = 0
	}
	return a
}
func Fn1125(m *base.Module, l0 int32) int32 {
	var a int32
	a = m.T0[l0].(func(*base.Module) int32)(m)
	return a
}
func Fn1126(m *base.Module, l0 int32) {
	Fn1656(m, l0)
	return
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, d, e, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, f, F, g, c, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, h int64
	var W float32
	var X float64
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < 0 {
		goto c
	}
	e = 21
d:
	switch e {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16, 17:
		f = 8
		goto b
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(j)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
a:
	F = m.G0
	g = 48
	c = F - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	h = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h)%64) | base.I64_extend_i32_u(c+16)
	G = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + g
	m.G0 = b + 16
	return G
b:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	goto a
w:
	f = 11
	goto b
v:
	E = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	goto a
u:
	D = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	goto a
t:
	C = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	goto a
s:
	T = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = T
	B = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	goto a
r:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = S
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	goto a
q:
	R = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = R
	z = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	goto a
p:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Q
	y = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	goto a
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	goto a
n:
	X = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = X
	v = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	goto a
m:
	W = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_promote_f32(W)
	u = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	goto a
l:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	goto a
k:
	O = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	goto a
j:
	N = int64(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	goto a
i:
	L = int64(*(*int8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	goto a
h:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	goto a
g:
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	goto a
f:
	I = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	goto a
e:
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	goto a
c:
	e = d ^ -2147483648
	goto d
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, h, i, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, j, U, k, c, V, f, l int32
	var n, o, p, e, q, W, X, Y, Z, r, s, t, u, g, v, aa int32
	var d int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, w int64
	var ap float32
	var aq float64
	x = m.G0
	b = x - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < 0 {
		goto e
	}
	i = 21
f:
	switch i {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	case 16, 17:
		j = 8
		goto d
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
a:
	U = m.G0
	k = 48
	c = U - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	w = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(w)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(w)%64) | base.I64_extend_i32_u(c+16)
	V = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + k
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f < 0 {
		goto z
	}
	l = 21
A:
	switch l {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto B
	case 14:
		goto C
	case 17, 19:
		goto D
	case 20:
		goto E
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto F
	}
	p = o
	e = n
G:
	Fn1061(m, e)
	a = m.M
	Fn1061(m, e+16)
	a = m.M
	q = p + -1
	if q != 0 {
		p = q
		e = e + 32
		goto G
	}
F:
	if f == 0 {
		goto b
	}
	d = n
c:
	Fn1867(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return V
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	goto a
y:
	j = 11
	goto d
x:
	T = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	goto a
w:
	S = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	goto a
v:
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	goto a
u:
	am = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = am
	Q = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
	goto a
t:
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = al
	P = 6
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	goto a
s:
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ak
	O = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
	goto a
r:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aj
	N = 5
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	goto a
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	goto a
p:
	aq = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aq
	J = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	goto a
o:
	ap = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_promote_f32(ap)
	I = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	goto a
n:
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	goto a
m:
	ah = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	goto a
l:
	ag = int64(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
	goto a
k:
	af = int64(*(*int8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	goto a
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	goto a
i:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	goto a
h:
	ac = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	goto a
g:
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	goto a
e:
	i = h ^ -2147483648
	goto f
E:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto H
	}
	u = t
	g = s
I:
	Fn1061(m, g)
	a = m.M
	v = u + -1
	if v != 0 {
		u = v
		g = g + 16
		goto I
	}
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		goto b
	}
	d = s
	goto c
D:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1061(m, r)
	a = m.M
	d = r
	goto c
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Z
	goto c
B:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = X
	goto c
z:
	l = f ^ -2147483648
	goto A
}
func Fn1374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	Fn1412(m, l0, l3, l4)
	return
}
func Fn1390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, d, j, k, b, c, l, f, g, n, o, p, q, r, s int32
	var t, h int64
	e = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	c = b + 32
	Fn56(m, c, 1105644)
	a = m.M
	Fn56(m, c, 1105716)
	a = m.M
	Fn56(m, c, 1105780)
	a = m.M
	Fn56(m, c, 1105852)
	a = m.M
	Fn56(m, c, 1105944)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	f = b + 20
	g = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1123(m, f, n, o)
	a = m.M
	h = base.I64_extend_i32_u(int32(350)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h | base.I64_extend_i32_u(f)
	Fn38(m, l0, 1062944, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == e {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn1867(m, q)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1867(m, s)
		a = m.M
	}
	m.G0 = b + 48
	m.G0 = d + 16
	return
}
func Fn1396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn1397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn117(m, l1, c, d)
	a = m.M
	return e
}
func Fn1402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return
}
func Fn1414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn1415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn1416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn1429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1106072, 5)
	a = m.M
	return e
}
func Fn1430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1107716, 9)
	a = m.M
	return e
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1107788, 8)
	a = m.M
	return e
}
func Fn1434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, b, c, d)
	a = m.M
	return g
}
func Fn1435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1107031, 12)
	a = m.M
	return e
}
func Fn1436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1107043, 15)
	a = m.M
	return e
}
func Fn1437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1107058, 15)
	a = m.M
	return e
}
func Fn1438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1107073, 17)
	a = m.M
	return e
}
func Fn1439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1106936, 10)
	a = m.M
	return e
}
func Fn1440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1106946, 17)
	a = m.M
	return e
}
func Fn1441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1106963, 5)
	a = m.M
	return e
}
func Fn1442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119578, 9)
	a = m.M
	return e
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119574, 4)
	a = m.M
	return e
}
func Fn1444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119610, 8)
	a = m.M
	return e
}
func Fn1445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097356, 39)
	a = m.M
	return e
}
func Fn1446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1106968, 20)
	a = m.M
	return e
}
func Fn1447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1106988, 16)
	a = m.M
	return e
}
func Fn1448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1107004, 27)
	a = m.M
	return e
}
func Fn1449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1076605, 11)
	a = m.M
	return e
}
func Fn1450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097395, 16)
	a = m.M
	return e
}
func Fn1451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097660, 12)
	a = m.M
	return e
}
func Fn1452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097411, 18)
	a = m.M
	return e
}
func Fn1453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097836, 35)
	a = m.M
	return e
}
func Fn1454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098440, 35)
	a = m.M
	return e
}
func Fn1455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098144, 37)
	a = m.M
	return e
}
func Fn1456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097672, 15)
	a = m.M
	return e
}
func Fn1457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097687, 18)
	a = m.M
	return e
}
func Fn1458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097705, 19)
	a = m.M
	return e
}
func Fn1459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097724, 17)
	a = m.M
	return e
}
func Fn1460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097871, 44)
	a = m.M
	return e
}
func Fn1461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098475, 44)
	a = m.M
	return e
}
func Fn1462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098181, 46)
	a = m.M
	return e
}
func Fn1463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097915, 33)
	a = m.M
	return e
}
func Fn1464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098519, 32)
	a = m.M
	return e
}
func Fn1465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099020, 32)
	a = m.M
	return e
}
func Fn1466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099403, 32)
	a = m.M
	return e
}
func Fn1467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099732, 35)
	a = m.M
	return e
}
func Fn1468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1099800, 32)
	a = m.M
	return e
}
func Fn1469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1098227, 33)
	a = m.M
	return e
}
func Fn1470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097741, 27)
	a = m.M
	return e
}
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097768, 18)
	a = m.M
	return e
}
func Fn1472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1076589, 16)
	a = m.M
	return e
}
func Fn1473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1076616, 13)
	a = m.M
	return e
}
func Fn1474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1076629, 12)
	a = m.M
	return e
}
func Fn1475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119672, 3)
	a = m.M
	return e
}
func Fn1476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119675, 5)
	a = m.M
	return e
}
func Fn1477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1097446, 43)
	a = m.M
	return e
}
func Fn1478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119680, 3)
	a = m.M
	return e
}
func Fn1479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1119683, 2)
	a = m.M
	return e
}
func Fn1480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn1481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1108020
	return
}
func Fn1484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn1490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1107604, l1, l2)
	return a
}
func Fn1494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1497(m *base.Module, l0 int32) {
	b := m.M
	var a, d, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == -1 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(a)+4))
		c = d + -1
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
		if c != 0 {
		} else {
			Fn1868(m, a)
			b = m.M
		}
	}
	return
}
func Fn1499(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, d, b, i, e int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	if f != 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)))
			if b == -1 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b)+4))
				e = i + -1
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
				if e != 0 {
				} else {
					Fn1867(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn1502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn1503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1108448
	return
}
func Fn1504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn1506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn1527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	d = c | base.B2i32(l1 == 46)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	return h
}
func Fn1529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, b, c, d)
	a = m.M
	return g
}
func Fn1531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn117(m, l1, c, d)
	a = m.M
	return e
}
func Fn1532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1119744, l1, l2)
	return a
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	var d int64
	b = Fn1865(m, 20)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		d = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		return b
	}
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1546(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1550(m *base.Module, l0 int32) int32 {
	a := m.M
	var c int64
	var b int32
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	b = Fn1865(m, 20)
	a = m.M
	if b != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		return b
	}
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn1567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn1571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn1575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1124968, 5)
	a = m.M
	return e
}
func Fn1579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1125068
	return
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn1582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1124856, l1, l2)
	return a
}
func Fn1591(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1592(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.T0[d].(func(*base.Module, int32))(m, b)
		a = m.M
	}
	return
}
func Fn1593(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1594(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.T0[d].(func(*base.Module, int32))(m, b)
		a = m.M
	}
	return
}
func Fn1595(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1596(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1597(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, c)
		a = m.M
	}
	return
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var l, c, e, n, a, f, o, p, g, h int32
	var d, i, j, k int64
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 1125336
	n = m.G0
	a = n - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	f = l0 & 255
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = o
	p = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = p
	if l3 == 0 {
		j = 32
		k = base.I64_extend_i32_u(int32(14)) << (uint(j) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = k | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = k | base.I64_extend_i32_u(a)
		h = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h)<<(uint(j)%64) | base.I64_extend_i32_u(a+h)
		Fn92(m, 1049567, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3
		d = 32
		i = base.I64_extend_i32_u(int32(14)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = i | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(15))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		g = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(g)<<(uint(d)%64) | base.I64_extend_i32_u(a+g)
		Fn92(m, 1049622, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	Fn1604(m, a+4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1601(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	var e int64
	c = m.G0
	b = c - 16
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1618(m, b+8, 1125728, d, 1, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1604(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	var e int64
	c = m.G0
	b = c - 16
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1618(m, b+8, 1125728, d, 1, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1605(m *base.Module, l0 int32) {
	Fn1606(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1606(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	if b != 0 {
		c = b
	} else {
		c = 516
	}
	m.T0[c].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1614(m *base.Module, l0 int32) {
	a := m.M
	var f, c, d, b, g, h, e int32
	f = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = d + -1
		if d != 1 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)))
			g = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+16)))
				Fn1867(m, h)
				a = m.M
			}
			if b == -1 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + -1
				if e != 1 {
				} else {
					Fn1867(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn1620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn117(m, l1, b, c)
	a = m.M
	return d
}
func Fn1623(m *base.Module) {
	Fn1793(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1629(m *base.Module, l0 int32, l1 int32) {
	Fn1623(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1630(m *base.Module) {
	Fn1669(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1632(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	Fn1605(m, a+8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1633(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	Fn1606(m, a+8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1646(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch c {
	default:
		b = l0
	case 1:
		goto a
	case 2:
		goto b
	}
c:
	return b
b:
	b = 0
	goto c
a:
	Fn1645(m, l0, 523)
	a = m.M
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	return l0
}
func Fn1657(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, a, f int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(int32(526))<<32 | base.I64_extend_i32_u(c+15)
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1049856
	f = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1664(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 51
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1127821
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 1127848
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1667(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = int32(*(*uint8)(unsafe.Add(b, _consts[30])))
	if d == 3 {
	} else {
		e = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(e)
		Fn1588(m, a+15)
		b = m.M
	}
	m.G0 = a + 16
	Fn1820(m, l0)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1668(m *base.Module, l0 int32) {
	Fn1818(m)
	Fn1818(m)
	Fn1810(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn1686(m *base.Module) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 93
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1127525
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 1127572
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 1128392, 11)
	a = m.M
	return e
}
func Fn1691(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == 27)
}
func Fn1692(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l0 + -1
	if 74 < uint32(a) {
		b = 43
	} else {
		c = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[31]))))
		b = c
	}
	return b
}
func Fn1695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		Fn1669(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1128336
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1
		return
	}
}
func Fn1706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1128336
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn1707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn1709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn151(m, b, c, l1)
	a = m.M
	return d
}
func Fn1712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != 0 {
		e = Fn117(m, l1, 1074423, 4)
		a = m.M
		return e
	}
	d = Fn117(m, l1, 1074418, 5)
	a = m.M
	return d
}
func Fn1714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, b, c, d)
	a = m.M
	return g
}
func Fn1717(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn1718(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = 255
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return
}
func Fn1721(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn1723(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = 255
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return
}
func Fn1730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		Fn1669(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)+12))
		g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, b, d)
		a = m.M
		return g
	}
}
func Fn1738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1125352, l1, l2)
	return a
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1125480, l1, l2)
	return a
}
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1125504, l1, l2)
	return a
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1125528, l1, l2)
	return a
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1125552, l1, l2)
	return a
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn91(m, l0, 1125788, l1, l2)
	return a
}
func Fn1752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1128680
	return
}
func Fn1753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn1755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	_ = b
	b = 0
	c = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1756(m *base.Module, l0 int32, l1 int32) {
	var a int32
	a = m.G0
	m.G0 = a - 16
	Fn92(m, 1127821, 51, 1127848)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn1760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn147(m, b, c, l1)
	a = m.M
	return d
}
func Fn1762(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn1867(m, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn1867(m, f)
	a = m.M
	Fn1867(m, l0)
	a = m.M
	Fn1811(m)
	a = m.M
	b = Fn1779(m, d)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, _consts[42])) = b
		c = -1
	} else {
		c = 0
	}
	return c
}
func Fn1764(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn1868(m, c)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn1868(m, d)
	a = m.M
	Fn1868(m, l0)
	a = m.M
	return b
}
func Fn1767(m *base.Module) int32 {
	b := m.M
	var a int32
	a = Fn1792(m)
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, _consts[42])) = a
		return -1
	}
	return 0
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c int32
	if l2&4 == 0 {
		goto a
	}
	if l0 == -2 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 47 {
		goto c
	}
b:
	e = Fn1808(m, l1)
	a = m.M
	b = e
d:
	return b
a:
	if l0 == -2 {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g != 47 {
		goto f
	}
e:
	h = Fn1807(m, l1)
	a = m.M
	c = h
g:
	return c
c:
	f = Fn1797(m, l0, l1)
	a = m.M
	b = f
	goto d
f:
	i = Fn1796(m, l0, l1)
	a = m.M
	c = i
	goto g
}
func Fn1774(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0, int32(20)) + -1
	if 11 < uint32(a) {
		b = 0
	} else {
		c = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[43]))))
		b = c
	}
	return b
}
func Fn1775(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, k, l, f, d, n, o, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if i&1 != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if j&1 != 0 {
		goto a
	}
	c = 3
d:
	e = Fn1781(m, c, b+8)
	a = m.M
	if e == 0 {
		goto e
	}
	if e != 8 {
		goto b
	}
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(k)
a:
	m.G0 = b + 16
	g = Fn1779(m, l0)
	a = m.M
	if g != 0 {
		goto f
	}
	return 0
c:
	Fn1810(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1810(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn1864(m, f+1)
	a = m.M
	if d == 0 {
		goto c
	}
	n = Fn1782(m, c, d, f)
	a = m.M
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(p)
	q = Fn1812(m, c, d)
	a = m.M
	Fn1867(m, d)
	a = m.M
	if q != 0 {
		goto c
	}
g:
	c = c + 1
	goto d
f:
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	return -1
}
func Fn1776(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Environ_get(m, l0, l1)
	return a & 65535
}
func Fn1777(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Environ_sizes_get(m, l0, l1)
	return a & 65535
}
func Fn1778(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Clock_time_get(m, l0, l1, l2)
	return a & 65535
}
func Fn1779(m *base.Module, l0 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_close(m, l0)
	return a & 65535
}
func Fn1780(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_fdstat_get(m, l0, l1)
	return a & 65535
}
func Fn1781(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_get(m, l0, l1)
	return a & 65535
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, l0, l1, l2)
	return a & 65535
}
func Fn1783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_read(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_readdir(m, l0, l1, l2, l3, l4)
	return a & 65535
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_write(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn1786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, d, w, e, x, j, f, y, g, b, k, l, n, o, h, p int32
	var q, r, i, s, t, z, c, u, A int32
	if l2&3 == 0 {
		b = l2
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if v != 0 {
		goto c
	}
	u = l2 - l2
d:
	A = m.Wasi_snapshot_preview1.Path_filestat_get(m, l0, l1, l2, u, l3)
	a = m.M
	return A & 65535
b:
	u = c - l2
	goto d
a:
	k = b + -5
	l = b + -4
e:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto e
	}
	r = o
	i = h
f:
	s = 1
	t = r + s
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		r = t
		i = i + s
		goto f
	}
	c = t
	goto b
c:
	d = l2 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		c = d
		goto b
	}
	e = l2 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		c = e
		goto b
	}
	j = 3
	f = l2 + j
	if f&j == 0 {
		b = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y == 0 {
		c = f
		goto b
	}
	g = l2 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	b = g
	goto a
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	a := m.M
	var v, d, w, e, x, j, f, y, g, b, k, l, n, o, h, p int32
	var q, r, i, s, t, z, c, u, A int32
	if l2&3 == 0 {
		b = l2
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if v != 0 {
		goto c
	}
	u = l2 - l2
d:
	A = m.Wasi_snapshot_preview1.Path_open(m, l0, l1, l2, u, l3, l4, l5, l6, l7)
	a = m.M
	return A & 65535
b:
	u = c - l2
	goto d
a:
	k = b + -5
	l = b + -4
e:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto e
	}
	r = o
	i = h
f:
	s = 1
	t = r + s
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		r = t
		i = i + s
		goto f
	}
	c = t
	goto b
c:
	d = l2 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		c = d
		goto b
	}
	e = l2 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		c = e
		goto b
	}
	j = 3
	f = l2 + j
	if f&j == 0 {
		b = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y == 0 {
		c = f
		goto b
	}
	g = l2 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	b = g
	goto a
}
func Fn1788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, e, x, j, f, y, g, b, k, l, n, o, h, p int32
	var q, r, i, s, t, z, c, u, A int32
	if l1&3 == 0 {
		b = l1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v != 0 {
		goto c
	}
	u = l1 - l1
d:
	A = m.Wasi_snapshot_preview1.Path_remove_directory(m, l0, l1, u)
	a = m.M
	return A & 65535
b:
	u = c - l1
	goto d
a:
	k = b + -5
	l = b + -4
e:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto e
	}
	r = o
	i = h
f:
	s = 1
	t = r + s
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		r = t
		i = i + s
		goto f
	}
	c = t
	goto b
c:
	d = l1 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		c = d
		goto b
	}
	e = l1 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		c = e
		goto b
	}
	j = 3
	f = l1 + j
	if f&j == 0 {
		b = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y == 0 {
		c = f
		goto b
	}
	g = l1 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	b = g
	goto a
}
func Fn1789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, e, x, j, f, y, g, b, k, l, n, o, h, p int32
	var q, r, i, s, t, z, c, u, A int32
	if l1&3 == 0 {
		b = l1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v != 0 {
		goto c
	}
	u = l1 - l1
d:
	A = m.Wasi_snapshot_preview1.Path_unlink_file(m, l0, l1, u)
	a = m.M
	return A & 65535
b:
	u = c - l1
	goto d
a:
	k = b + -5
	l = b + -4
e:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto e
	}
	r = o
	i = h
f:
	s = 1
	t = r + s
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		r = t
		i = i + s
		goto f
	}
	c = t
	goto b
c:
	d = l1 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		c = d
		goto b
	}
	e = l1 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		c = e
		goto b
	}
	j = 3
	f = l1 + j
	if f&j == 0 {
		b = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y == 0 {
		c = f
		goto b
	}
	g = l1 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	b = g
	goto a
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Poll_oneoff(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn1791(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1792(m *base.Module) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Sched_yield(m)
	return a & 65535
}
func Fn1793(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = Fn1789(m, l0, l1)
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, _consts[42])) = a
		return -1
	}
	return 0
}
func Fn1797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = Fn1788(m, l0, l1)
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, _consts[42])) = a
		return -1
	}
	return 0
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, d, u, f, g, v, w, h, x, b, i, j, k, l, n int32
	var o, y, c int32
	var e, p, q, r int64
	if l0 == -2 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 47 {
		goto d
	}
c:
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	f = Fn1813(m, l1, d+12, 1136664, u)
	a = m.M
	g = -1
	if f != g {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 44
	h = g
f:
	m.G0 = d + 16
	return h
d:
	x = m.G0
	b = x - 32
	m.G0 = b
	i = int32(uint32(l2)>>25) & 15
	if 10 < uint32(i) {
		goto g
	}
	j = int32(1) << (uint(i) % 32)
	if j&1284 != 0 {
		goto h
	}
	if j&18 != 0 {
		q = -4211012
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, _consts[42])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	v = *(*int32)(unsafe.Add(a, _consts[46]))
	w = Fn1794(m, f, v, l2)
	a = m.M
	h = w
	goto f
b:
	k = Fn1780(m, l0, b+8)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = k
	c = -1
	goto a
h:
	if l2&67108864 != 0 {
		goto j
	}
	e = -4211012
k:
	if l2&268435456 != 0 {
		goto l
	}
	p = e
m:
	q = p
	goto b
j:
	e = -4194626
	goto k
l:
	p = e | 4194625
	goto m
i:
	l = -1
	n = 4095
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o = Fn1787(m, l0, int32(uint32(l2^l)>>24)&1, l1, int32(uint32(l2)>>12)&n, r&q, r, l2&n, b+4)
	a = m.M
	if o != 0 {
		*(*int32)(unsafe.Add(a, _consts[42])) = o
		c = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = y
	goto a
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, f, w, h, i, x, y, j, z, b, k, l, e, A, n int32
	var B, g int32
	var c, C, D, E, F, o, d, p, q, r, s, t, G, H, I int64
	if l0 == -2 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 47 {
		goto c
	}
b:
	v = m.G0
	f = v - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	h = Fn1813(m, l1, f+12, 1136664, w)
	a = m.M
	i = -1
	if h != i {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 44
	j = i
e:
	m.G0 = f + 16
	return j
c:
	z = m.G0
	b = z - 64
	m.G0 = b
	k = -1
	l = Fn1786(m, l0, (l3^k)&1, l1, b)
	a = m.M
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = l
	g = k
a:
	m.G0 = b + 64
	return g
d:
	x = *(*int32)(unsafe.Add(a, _consts[46]))
	y = Fn1795(m, h, x, l2, l3)
	a = m.M
	j = y
	goto e
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = e
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	p = base.I64_div_u_s(o, d)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	r = base.I64_div_u_s(q, d)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+40))
	t = base.I64_div_u_s(s, d)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = t
	G = s - t*d
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(G)
	H = q - r*d
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(H)
	I = o - p*d
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(I)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	n = (A + -2) & 255
	if 5 < uint32(n) {
		g = e
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[47]))))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = B
	g = e
	goto a
}
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, e, f, g int32
	if l0 == -2 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h != 47 {
		goto b
	}
a:
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	c = Fn1813(m, l1, b+12, 1136664, j)
	a = m.M
	d = -1
	if c != d {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 44
	e = d
d:
	m.G0 = b + 16
	return e
b:
	f = Fn1789(m, l0, l1)
	a = m.M
	if f != 0 {
		goto e
	}
	g = 0
f:
	return g
c:
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	l = Fn1796(m, c, k)
	a = m.M
	e = l
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[42])) = f
	g = -1
	goto f
}
func Fn1801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, e, f, g int32
	if l0 == -2 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h != 47 {
		goto b
	}
a:
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	c = Fn1813(m, l1, b+12, 1136664, j)
	a = m.M
	d = -1
	if c != d {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 44
	e = d
d:
	m.G0 = b + 16
	return e
b:
	f = Fn1788(m, l0, l1)
	a = m.M
	if f != 0 {
		goto e
	}
	g = 0
f:
	return g
c:
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	l = Fn1797(m, c, k)
	a = m.M
	e = l
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[42])) = f
	g = -1
	goto f
}
func Fn1810(m *base.Module, l0 int32) {
	Fn1791(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1815(m *base.Module) {
	a := m.M
	var h, i, b, j, e, f, k, c, d, l, g int32
	h = *(*int32)(unsafe.Add(a, _consts[48]))
	if h != -1 {
		goto c
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1777(m, b+12, b+8)
	a = m.M
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto d
	}
	g = 1136688
e:
	*(*int32)(unsafe.Add(a, _consts[48])) = g
	m.G0 = b + 16
c:
	return
a:
	Fn1810(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e + 1
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn1864(m, k)
	a = m.M
	if c == 0 {
		goto b
	}
	d = Fn1869(m, f, 4)
	a = m.M
	if d != 0 {
		goto f
	}
	Fn1867(m, c)
	a = m.M
b:
	Fn1810(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = Fn1776(m, d, c)
	a = m.M
	if l == 0 {
		g = d
		goto e
	}
	Fn1867(m, c)
	a = m.M
	Fn1867(m, d)
	a = m.M
	goto a
}
func Fn1819(m *base.Module) {
	return
}
func Fn1820(m *base.Module, l0 int32) {
	Fn1791(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1821(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn1823(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l1+-1073743872) < 3221225472 {
		b = 28
	} else {
		*(*int32)(unsafe.Add(c, uint32(l0))) = l1
		a = 0
		*(*int32)(unsafe.Add(c, uint32(l0)+8)) = a
		b = a
	}
	return b
}
func Fn1827(m *base.Module, l0 int32) {
	return
}
func Fn1830(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, g, h, u, v, i, w, x, j, k, l, n, b, o, p int32
	var q, y, f, c, r, s, e int32
	t = m.G0
	d = t - 16
	m.G0 = d
	g = Fn1834(m, l0)
	a = m.M
	if g != 10 {
		e = g
		goto b
	}
	h = -100
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == i {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = h + 2
	if j != 0 {
		h = j
		goto d
	}
a:
	k = Fn1834(m, l0)
	a = m.M
	if k != 10 {
		e = k
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 2147483647
	if l&n != n {
		goto c
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == b {
		goto g
	}
	o = b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	if b != b {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == l {
		goto i
	}
	q = p
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = Fn1832(m, l0, -1, 1131880, 0, y^128)
	a = m.M
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == c {
		goto l
	}
	r = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	if c != c {
		goto k
	}
	if f == 0 {
		goto c
	}
	if f != 27 {
		e = f
		goto b
	}
c:
	s = Fn1834(m, l0)
	a = m.M
	if s == 10 {
		goto e
	}
	e = s
b:
	m.G0 = d + 16
	return e
g:
	o = b + 1
	goto h
i:
	q = -1
	goto j
l:
	r = c + -1
	goto m
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn1839(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, h, i, u, v, j, w, x, k, l, f, b, n, o, p int32
	var q, y, g, c, r, s, e int32
	t = m.G0
	d = t - 16
	m.G0 = d
	h = Fn1837(m, l0)
	a = m.M
	if h != 10 {
		e = h
		goto b
	}
	i = -100
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == j {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	k = i + 2
	if k != 0 {
		i = k
		goto d
	}
a:
	l = Fn1837(m, l0)
	a = m.M
	if l != 10 {
		e = l
		goto b
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == b {
		goto g
	}
	n = b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if b != b {
		goto f
	}
	o = f | -2147483648
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == f {
		goto i
	}
	q = p
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn1832(m, l0, o, 1131880, 0, y^128)
	a = m.M
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == c {
		goto l
	}
	r = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	if c != c {
		goto k
	}
	if g == 0 {
		goto c
	}
	if g != 27 {
		e = g
		goto b
	}
c:
	s = Fn1837(m, l0)
	a = m.M
	if s == 10 {
		goto e
	}
	e = s
b:
	m.G0 = d + 16
	return e
g:
	n = b + 1
	goto h
i:
	q = o
	goto j
l:
	r = c + -1
	goto m
}
func Fn1840(m *base.Module) {
	var a int32
	_ = a
	a = Fn1833(m, 1137880, 0)
	return
}
func Fn1841(m *base.Module) {
	a := m.M
	var i, j, f, b, c, g, d, e, h, k int32
	i = 1137880
	j = *(*int32)(unsafe.Add(a, _consts[49]))
b:
	f = 0
	b = *(*int32)(unsafe.Add(a, _consts[50]))
	c = b & 2147483647
	if c == 1 {
		goto c
	}
	g = b + -1
d:
	if c == 2147483647 {
		goto e
	}
	d = g
f:
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	if e == b {
		goto g
	}
	h = e
h:
	*(*int32)(unsafe.Add(a, _consts[50])) = h
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	if e != b {
		goto b
	}
	if d != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	if -1 < b {
		goto a
	}
i:
	Fn1835(m, i, c, j^128)
	a = m.M
a:
	return
c:
	g = f
	goto d
e:
	d = f
	goto f
g:
	h = d
	goto h
}
func Fn1843(m *base.Module, l0 int32) float64 {
	var a float64
	if l0 != 0 {
		a = math.Float64frombits(uint64(0xfff0000000000000))
	} else {
		a = math.Float64frombits(uint64(0x7ff0000000000000))
	}
	return a
}
func Fn1844(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn1851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, q, r, s, h, t, u, v, i, w, j, x, k, y, z, c int32
	var b, d, A, l, B, C, D, E, n, e, F, f, o, g, p, G int32
	var H, I, J int32
	if (l1^l0)&3 == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = l0
	o = l1
	g = K
c:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	if g&255 != 0 {
		goto f
	}
d:
	return l0
a:
	goto d
e:
	if l1&3 == 0 {
		c = l0
		b = l1
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	if q != 0 {
		goto g
	}
	goto d
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	A = -2139062144
	if (16843008-d|d)&A != A {
		f = c
		o = b
		g = d
		goto c
	}
	l = c
	B = b
	C = d
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	D = 4
	E = l + D
	n = B + D
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	F = -2139062144
	if (16843008-e|e)&F == F {
		l = E
		B = n
		C = e
		goto h
	}
	f = E
	o = n
	g = e
	goto c
g:
	r = 1
	s = l0 + r
	h = l1 + r
	if h&3 == 0 {
		c = s
		b = h
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	if t == 0 {
		goto a
	}
	u = 2
	v = l0 + u
	i = l1 + u
	if i&3 == 0 {
		c = v
		b = i
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(w)
	if w == 0 {
		goto a
	}
	j = 3
	x = l0 + j
	k = l1 + j
	if k&j == 0 {
		c = x
		b = k
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	if y == 0 {
		goto a
	}
	z = 4
	c = l0 + z
	b = l1 + z
	goto b
f:
	p = o + 1
	G = f
i:
	H = 1
	I = G + H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	if J != 0 {
		p = p + H
		G = I
		goto i
	}
	goto a
	goto a
}
func Fn1852(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, d, y, e, z, l, f, A, g, b, n, o, p, q, h, r int32
	var s, t, i, u, v, B, c, w, j, k int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x != 0 {
		goto d
	}
	w = l0 - l0
e:
	j = w + 1
	k = Fn1865(m, j)
	a = m.M
	if k == 0 {
		goto c
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, k, l0, j)
c:
	return k
b:
	w = c - l0
	goto e
a:
	n = b + -5
	o = b + -4
f:
	p = 4
	q = n + p
	h = o + p
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = h
		goto f
	}
	t = q
	i = h
g:
	u = 1
	v = t + u
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if B != 0 {
		t = v
		i = i + u
		goto g
	}
	c = v
	goto b
d:
	d = l0 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z == 0 {
		c = e
		goto b
	}
	l = 3
	f = l0 + l
	if f&l == 0 {
		b = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	b = g
	goto a
}
func Fn1853(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn1854(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if 1 < uint32(l2) {
		a = -28
	} else {
		a = 0
	}
	return a
}
func Fn1861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 58
}
func Fn1862(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn1864(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn1865(m, l0)
	return a
}
func Fn1867(m *base.Module, l0 int32) {
	a := m.M
	var Q, y, B, C, d, z, c, aK, h, aL, j, D, aM, aN, r, R int32
	var S, T, U, V, k, s, E, t, W, X, Y, Z, f, aa, ab, aO int32
	var aP, aQ, aR, F, G, e, b, p, aS, aT, aU, ac, aV, ad, ae, aW int32
	var aX, A, u, l, H, aY, aZ, v, af, ag, ah, ai, aj, n, w, I int32
	var x, ak, al, g, am, an, a0, a1, a2, a3, J, K, i, L, ao, ap int32
	var aq, a4, N, ar, as, q, O, at, au, av, a5, P, o, a6, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, a7, a8, aH, aI, aJ int32
	_, _, _, _, _, _, _ = aM, aP, aT, aW, aY, a1, a7
	if l0 == 0 {
		goto b
	}
	Q = -8
	y = l0 + Q
	B = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	C = B & Q
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(c) < uint32(aK) {
		goto b
	}
	h = z + C
	aL = *(*int32)(unsafe.Add(a, _consts[53]))
	if c == aL {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto n
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aN & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto b
	}
	if p&2 != 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, _consts[55]))
	if d != aS {
		goto p
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = b
	aU = *(*int32)(unsafe.Add(a, _consts[56]))
	ac = aU + e
	*(*int32)(unsafe.Add(a, _consts[56])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aV = *(*int32)(unsafe.Add(a, _consts[53]))
	if b != aV {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = ad
	*(*int32)(unsafe.Add(a, _consts[53])) = ad
d:
	return
b:
	goto d
e:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	if c != aO {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58]))) = f
	if f != 0 {
		goto g
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = aQ & base.I32_rotl(int32(-2), aa)
	e = h
	b = c
	goto a
r:
	f = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[57])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		R = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
		f = j
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S == 0 {
		goto s
	}
	U = S
	V = c + 20
t:
	s = U
	t = V
	k = s
	E = t
h:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		s = W
		t = k + 20
		k = s
		E = t
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		s = X
		t = k + 16
		k = s
		E = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto r
	}
	U = T
	V = c + 16
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
q:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != c {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
w:
	if f == 0 {
		e = h
		b = c
		goto a
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	goto w
i:
	if 255 < uint32(i) {
		goto x
	}
	L = i & 248
	ao = L + 1137988
	ap = *(*int32)(unsafe.Add(a, _consts[54]))
	aq = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ap&aq != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = int32(int64(ap) | int64(aq))
	N = ao
z:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[60]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ae {
		i = u
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = u
	goto d
f:
	if v == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[58])))
	if d != a0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[58]))) = g
	if g != 0 {
		goto j
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = a2 & base.I32_rotl(int32(-2), am)
	goto c
B:
	g = 0
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto i
p:
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	if d == ae {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[53])) = b
		aX = *(*int32)(unsafe.Add(a, _consts[57]))
		A = aX + e
		*(*int32)(unsafe.Add(a, _consts[57])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		goto d
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(p) {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != H {
		goto D
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aZ & base.I32_rotl(int32(-2), int32(uint32(p)>>3))
	goto c
C:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	g = l
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto c
E:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto F
	}
	ai = ag
	aj = d + 20
G:
	w = ai
	x = aj
	n = w
	I = x
k:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ak != 0 {
		w = ak
		x = n + 20
		n = w
		I = x
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 0 {
		w = al
		x = n + 16
		n = w
		I = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto f
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto B
	}
	ai = ah
	aj = d + 16
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto c
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a3 != d {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
J:
	if g == 0 {
		goto c
	}
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto J
x:
	if 16777215 < uint32(i) {
		q = 31
		goto K
	}
	ar = base.I32_clz(int32(uint32(i) >> 8))
	as = 1
	q = int32(uint32(i)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	au = int32(1) << (uint(q) % 32)
	if at&au != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58]))) = b
	*(*int32)(unsafe.Add(a, _consts[59])) = int32(int64(at) | int64(au))
	ay = 8
	az = 24
	aA = O + 1138252
M:
	aC = ay
	aD = az
	aE = b
	aF = b
	aG = aA
N:
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = aE
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[61]))
	aH = -1
	aI = a8 + aH
	if aI != 0 {
		goto O
	}
	aJ = aH
P:
	*(*int32)(unsafe.Add(a, _consts[61])) = aJ
	goto b
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[60])))
	N = a4
	goto z
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aC = 24
	aD = 8
	aE = 0
	aF = o
	aG = aB
	goto N
L:
	if q == 31 {
		goto R
	}
	av = 25 - int32(uint32(q)>>1)
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	P = i << (uint(av) % 32)
	o = a5
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&-8 == i {
		goto Q
	}
	aw = o + int32(uint32(P)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		P = P << 1
		o = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 8
	az = 24
	aA = o
	goto M
R:
	av = 0
	goto S
O:
	aJ = aI
	goto P
}

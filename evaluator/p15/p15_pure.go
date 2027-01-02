package p15

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p14"
	"math"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, c, p, q, d, f, r, h, i, s, t, l, u, g, j, k int32
	var v, w, n, e, x, y, o, z, A, B, F, G, b, C, H int32
	var D, I int64
	E = m.G0
	c = E - 16
	m.G0 = c
	if l2&1 == 0 {
		goto d
	}
	e = int32(uint32(l2) >> 1)
a:
	if e != 0 {
		goto e
	}
f:
	z = 0
	A = 1
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	F = Fn91(m, c, 1063220, l1, l2)
	a = m.M
	if F == B {
		goto h
	}
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 86
	*(*int32)(unsafe.Add(a, uint32(b))) = 1063260
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1063244
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 15
	D = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(D)%64) | base.I64_extend_i32_u(b+8)
	C = 16
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(C)<<(uint(D)%64) | base.I64_extend_i32_u(b)
	Fn92(m, 1050157, b+C, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if o == 0 {
		goto i
	}
	Fn34(m, o, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = Fn1865(m, e)
	a = m.M
	if x != 0 {
		z = e
		A = x
		goto g
	}
	y = e
	o = 1
	goto b
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 0 {
		goto f
	}
	q = 0
	d = p
	f = q
	r = l1
	h = q
j:
	i = r + 1
	if -1 < base.I32_extend8_s(d) {
		goto k
	}
	if d&255 != 128 {
		goto l
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	g = f + s
	j = i + s + 2
	k = h
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v != 0 {
		d = v
		f = g
		r = j
		h = k
		goto j
	}
	if k&base.B2i32(uint32(g) < 16) != 0 {
		e = 0
		goto a
	}
	w = 0
	n = g << 1
	if n < w {
		y = n
		o = w
		goto b
	}
	e = n
	goto a
k:
	u = d & 255
	g = f + u
	j = i + u
	k = h
	goto c
l:
	t = base.I32_rotr(d&3, int32(8))
	l = 2
	g = f
	j = i + int32(uint32(t<<5&1073741824|t<<7)>>29) + int32(uint32(d)>>1)&l + int32(uint32(d)>>(uint(l)%32))&l
	k = base.B2i32(f == 0) | h
	goto c
i:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = c + 16
	return
}
func Fn60(m *base.Module, l0 int32) {
	a := m.M
	var al, b, n, am, k, an, G, H, I, ao, ap, aq, c, J, K, f int32
	var o, p, ar, g, h, i, L, as, at, N, q, O, P, Q, r, s int32
	var t, R, S, T, u, U, l, v, V, w, au, x, y, W, av, X int32
	var Y, j, Z, aw, d, aa, ax, e, ab int32
	var ac, ad, ae, ay, az, z, aA, A, B, aB, aC, af, C, ag, D, aD int64
	var ah, ai, E, aj, F, ak, aE int64
	_, _ = ao, at
	al = m.G0
	b = al - 64
	m.G0 = b
	n = b + 40
	am = m.G0
	k = am - 16
	m.G0 = k
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn1778(m, an, 1, k+8)
	a = m.M
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	I = -1
c:
	m.G0 = k + 16
	if I != -1 {
		goto d
	}
	ao = 0
	az = int64(*(*uint32)(unsafe.Add(a, _consts[1])))
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if ap == 1126152 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
e:
	z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az << (uint(z) % 64)
	aq = m.G0
	c = aq - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(z)%64) | base.I64_extend_i32_u(c+8)
	J = 16
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(J)<<(uint(z)%64) | base.I64_extend_i32_u(c)
	Fn92(m, 1050157, c+J, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 1000000000 <= uint32(K) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = b + 40
	o = b + 8
	p = b + 24
	ar = m.G0
	g = ar - 32
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i = *(*int32)(unsafe.Add(a, uint32(p)+8))
	A = *(*int64)(unsafe.Add(a, uint32(o)))
	B = *(*int64)(unsafe.Add(a, uint32(p)))
	if A == B {
		goto g
	}
	L = base.B2i32(B <= A)
h:
	if L != 0 {
		goto i
	}
	Fn1636(m, g+8, p, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	aB = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aC ^ 1
j:
	m.G0 = g + 32
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if aD == 1 {
		goto k
	}
	ah = 86400
	ai = base.I64_div_s(D, ah)
	E = D - ai*ah
	aj = E>>63 + ai
	if uint64(aj+-2146764485) < 18446744069414584320 {
		goto l
	}
	Q = base.I32_wrap_i64(aj)
	r = 0
	s = Q + 719528
	if s < Q+719163 {
		j = r
		goto a
	}
	t = 146097
	R = base.I32_div_s(s, t)
	S = s - R*t
	T = S >> 31
	u = T&t + S
	U = 365
	l = base.I32_div_u_s(u, U)
	v = u - l*U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))))
	if uint32(V) <= uint32(v) {
		goto m
	}
	w = l + -1
	if 400 < uint32(w) {
		goto n
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))))
	x = w
	y = v - au + 365
o:
	if 365 < uint32(y) {
		j = r
		goto a
	}
	W = x + (T+R)*400
	if uint32(W+-262143) < 4294443010 {
		j = r
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))))
	X = y<<4 + W<<13 + 16 | av
	if uint32(X&8184) < 5857 {
		goto p
	}
	Y = 0
q:
	j = Y
a:
	if j != 0 {
		goto r
	}
l:
	Fn80(m, 1070412, 43, 1065496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	ac = *(*int64)(unsafe.Add(a, uint32(k)+8))
	ad = 1000000000
	ae = base.I64_div_u_s(ac, ad)
	*(*int64)(unsafe.Add(a, uint32(n))) = ae
	ay = ac - ae*ad
	*(*uint32)(unsafe.Add(a, uint32(n)+8)) = uint32(ay)
	I = H
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	aE = E>>63&86400 + E
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(aE)
	m.G0 = b + 64
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	ax = m.G0
	e = ax - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 29
	*(*int32)(unsafe.Add(a, uint32(e))) = 1065528
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1065512
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 40
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(ak)%64) | base.I64_extend_i32_u(e+8)
	ab = 16
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ab)<<(uint(ak)%64) | base.I64_extend_i32_u(e)
	Fn92(m, 1050157, e+ab, 1065560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(1126344))<<(uint(F)%64) | 2
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(F)%64) | base.I64_extend_i32_u(d+8)
	aa = 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aa)<<(uint(F)%64) | base.I64_extend_i32_u(d)
	Fn92(m, 1050157, d+aa, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn130(m, 1126077, 25, 1126104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	at = base.B2i32(uint32(h) < uint32(i))
	if uint32(h) < uint32(i) {
		goto t
	}
	af = 0
u:
	C = af - B + A
	if uint32(h) < uint32(i) {
		goto v
	}
	N = h
w:
	q = N - i
	if uint32(q) < 1000000000 {
		O = q
		ag = C
		goto x
	}
	if C == -1 {
		goto s
	}
	O = q + -1000000000
	ag = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto j
g:
	L = base.B2i32(uint32(i) <= uint32(h))
	goto h
t:
	af = -1
	goto u
v:
	N = h + 1000000000
	goto w
y:
	Z = 400
	Fn105(m, Z, Z, 1064244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if 145999 < uint32(u) {
		goto y
	}
	x = l
	y = v - V
	goto o
n:
	Fn105(m, -1, 401, 1065576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Y = X
	goto q
}
func Fn73(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, d, p, c, q, r, s, C, e, f, t, D, g, u, E int32
	var F, h, i, v, G, j, w, x, H, I, k, l, y, J, n, z int32
	var A, K, o int32
	B = m.G0
	b = B - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&33554432 != 0 {
		goto b
	}
	if p&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) < 10 {
		e = 3
		f = c
		goto d
	}
	q = 1
	r = 100
	s = base.I32_div_u_s(c, r)
	C = int32(*(*uint16)(unsafe.Add(a, uint32((c-s*r)&255<<(uint(q)%32))+uint32(_consts[7]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(C)
	e = q
	f = s
d:
	if c == 0 {
		goto e
	}
	if f == 0 {
		g = e
		goto f
	}
e:
	t = e + -1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(b+11+t))) = uint8(D)
	g = t
f:
	u = 1
	E = Fn109(m, l1, u, u, 0, b+11+g, g^3)
	a = m.M
	o = E
a:
	m.G0 = b + 16
	return o
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = 0
	l = I
g:
	y = 15
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l&y)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+k+1))) = uint8(J)
	n = k + -1
	z = int32(uint32(l)>>4) & y
	if z != 0 {
		k = n
		l = z
		goto g
	}
	A = 2
	K = Fn109(m, l1, 1, 1074381, A, b+14+n+A, 0-n)
	a = m.M
	o = K
	goto a
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = 0
	i = F
h:
	v = 15
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i&v)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+h+1))) = uint8(G)
	j = h + -1
	w = int32(uint32(i)>>4) & v
	if w != 0 {
		h = j
		i = w
		goto h
	}
	x = 2
	H = Fn109(m, l1, 1, 1074381, x, b+9+j+x, 0-j)
	a = m.M
	o = H
	goto a
}
func Fn75(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, o, c, p, q, r, B, d, e, s, C, f, t, D, E int32
	var g, h, u, F, i, v, w, G, H, j, k, x, I, l, y, z int32
	var J, n int32
	A = m.G0
	b = A - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o&33554432 != 0 {
		goto b
	}
	if o&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 10 {
		d = 3
		e = c
		goto d
	}
	p = 1
	q = 100
	r = base.I32_div_u_s(c, q)
	B = int32(*(*uint16)(unsafe.Add(a, uint32((c-r*q)&255<<(uint(p)%32))+uint32(_consts[7]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(B)
	d = p
	e = r
d:
	if c == 0 {
		goto e
	}
	if e == 0 {
		f = d
		goto f
	}
e:
	s = d + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(b+11+s))) = uint8(C)
	f = s
f:
	t = 1
	D = Fn109(m, l1, t, t, 0, b+11+f, f^3)
	a = m.M
	n = D
a:
	m.G0 = b + 16
	return n
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = 0
	k = H
g:
	x = 15
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k&x)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+j+1))) = uint8(I)
	l = j + -1
	y = int32(uint32(k)>>4) & x
	if y != 0 {
		j = l
		k = y
		goto g
	}
	z = 2
	J = Fn109(m, l1, 1, 1074381, z, b+14+l+z, 0-l)
	a = m.M
	n = J
	goto a
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 0
	h = E
h:
	u = 15
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h&u)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+g+1))) = uint8(F)
	i = g + -1
	v = int32(uint32(h)>>4) & u
	if v != 0 {
		g = i
		h = v
		goto h
	}
	w = 2
	G = Fn109(m, l1, 1, 1074381, w, b+9+i+w, 0-i)
	a = m.M
	n = G
	goto a
}
func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, o, d, b, p, g, h, i, j, k, q, l, e, f, r, c int32
	if l2 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(n) <= 48 {
		goto d
	}
	if uint32(l6) <= 3 {
		goto e
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(o)
	d = base.I32_extend16_s(l3)
	if d < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = l1
	b = l3 & 65535
	if uint32(b) < uint32(l2) {
		goto g
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = b - l2
	if l4 != 0 {
		goto h
	}
	c = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	return
e:
	Fn92(m, 1068852, 69, 1071156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn92(m, 1071108, 63, 1071140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn92(m, 1071056, 67, 1071092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = f
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+36)) = uint16(r)
	c = 4
	goto a
g:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 1070666
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = b
	e = l2 - b
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = l1 + b
	if uint32(e) < uint32(l4) {
		goto i
	}
	c = 3
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = 1070666
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(q)
	f = l4
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = l1
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(g)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 1068940
	i = h - d
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = i
	j = 3
	if uint32(l4) <= uint32(l2) {
		c = j
		goto a
	}
	k = l4 - l2
	if uint32(k) <= uint32(i) {
		c = j
		goto a
	}
	f = k + d
	goto b
i:
	f = l4 - e
	goto b
}
func Fn88(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, l, n, o, p, D, q, r, s, E, h, i, F, d, G int32
	var H, I, J, t, u, v, K, L, e, N, w, j, k, O, b, P int32
	var f int32
	var Q, R, S, x, T, y, z, g, A, B, U int64
	C = m.G0
	c = C - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int64)(unsafe.Add(a, uint32(l)))
	if Q != 1 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	x = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(17))<<(uint(x)%64) | base.I64_extend_i32_u(c+8)
	n = 16
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S | base.I64_extend_i32_u(n)<<(uint(x)%64)
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = Fn91(m, o, p, 1048579, c+n)
	a = m.M
	if D == 0 {
		h = o
		i = p
		goto b
	}
	f = 1
a:
	m.G0 = c + 32
	return f
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	if d != 0 {
		goto d
	}
	B = base.I64_extend_i32_u(int32(16)) << 32
e:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | U
	P = Fn91(m, h, i, 1050220, c+16)
	a = m.M
	f = P
	goto a
c:
	q = 16
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(q)<<32 | T
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = Fn91(m, r, s, 1060438, c+q)
	a = m.M
	if E == 0 {
		h = r
		i = s
		goto b
	}
	f = 1
	goto a
d:
	if 10 <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if H&16 == 0 {
		goto g
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	u = I
h:
	y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(u) << (uint(y) % 64)
	v = 16
	z = base.I64_extend_i32_u(v) << (uint(y) % 64)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z | base.I64_extend_i32_u(c+8)
	K = Fn91(m, h, i, 1069228, c+v)
	a = m.M
	if K == 0 {
		B = z
		goto e
	}
	f = 1
	goto a
f:
	w = 0
	j = 9
	k = 1069288
	O = m.G0
	b = O - 32
	m.G0 = b
	if uint32(j) < uint32(d) {
		goto i
	}
	g = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(w) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = m.G0
	e = L - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 65
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1069238
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1069272
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if 65535 < uint32(t) {
		goto k
	}
	u = t
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	A = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn96(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, F, d, r, G, e, s, H, f, t, u, I, g, v int32
	var J, h, w, K, x, y, z, i, j, L, k, N, A, B, O, C int32
	var l, D, b, P, E, n, o int32
	p = 0
	if uint32(l0) < 111356 {
		goto b
	}
	c = 30
c:
	q = c + 15
	F = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[9])))
	if uint32(l0) < uint32(F&2097151) {
		goto d
	}
	d = q
e:
	r = d + 7
	G = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[9])))
	if uint32(l0) < uint32(G&2097151) {
		goto f
	}
	e = r
g:
	s = e + 4
	H = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[9])))
	if uint32(l0) < uint32(H&2097151) {
		goto h
	}
	f = s
i:
	t = 2
	u = f + t
	I = *(*int32)(unsafe.Add(a, uint32(u<<(uint(t)%32))+uint32(_consts[9])))
	if uint32(l0) < uint32(I&2097151) {
		goto j
	}
	g = u
k:
	v = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[9])))
	if uint32(l0) < uint32(J&2097151) {
		goto l
	}
	h = v
m:
	w = 2
	K = *(*int32)(unsafe.Add(a, uint32(h<<(uint(w)%32))+uint32(_consts[9])))
	x = 11
	y = K << (uint(x) % 32)
	z = l0 << (uint(x) % 32)
	i = base.B2i32(y == z) + base.B2i32(uint32(y) < uint32(z)) + h
	j = i << (uint(w) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	k = int32(uint32(L) >> 21)
	if 58 < uint32(i) {
		B = 1461
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	A = int32(uint32(N) >> 21)
	if i == 0 {
		C = p
		l = A
		goto o
	}
	B = A
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	C = O & 2097151
	l = B
o:
	if l+(k^-1) == 0 {
		o = k
		goto a
	}
	D = 0
	b = k
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))))
	E = D + P
	if uint32(l0-C) < uint32(E) {
		o = b
		goto a
	}
	n = b + 1
	if l+-1 != n {
		D = E
		b = n
		goto p
	}
	o = n
a:
	return o & 1
b:
	c = p
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
l:
	h = g
	goto m
}
func Fn99(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, F, d, r, G, e, s, t, H, f, u, I, g, v int32
	var J, h, w, K, x, y, z, i, j, L, k, N, A, B, O, C int32
	var l, D, b, P, E, n, o int32
	p = 0
	if uint32(l0) < 69291 {
		goto b
	}
	c = 16
c:
	q = c | 8
	F = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[13])))
	if uint32(l0) < uint32(F&2097151) {
		goto d
	}
	d = q
e:
	r = d | 4
	G = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[13])))
	if uint32(l0) < uint32(G&2097151) {
		goto f
	}
	e = r
g:
	s = 2
	t = e | s
	H = *(*int32)(unsafe.Add(a, uint32(t<<(uint(s)%32))+uint32(_consts[13])))
	if uint32(l0) < uint32(H&2097151) {
		goto h
	}
	f = t
i:
	u = f + 1
	I = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[13])))
	if uint32(l0) < uint32(I&2097151) {
		goto j
	}
	g = u
k:
	v = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[13])))
	if uint32(l0) < uint32(J&2097151) {
		goto l
	}
	h = v
m:
	w = 2
	K = *(*int32)(unsafe.Add(a, uint32(h<<(uint(w)%32))+uint32(_consts[13])))
	x = 11
	y = K << (uint(x) % 32)
	z = l0 << (uint(x) % 32)
	i = base.B2i32(y == z) + base.B2i32(uint32(y) < uint32(z)) + h
	j = i << (uint(w) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	k = int32(uint32(L) >> 21)
	if 31 < uint32(i) {
		B = 779
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	A = int32(uint32(N) >> 21)
	if i == 0 {
		C = p
		l = A
		goto o
	}
	B = A
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	C = O & 2097151
	l = B
o:
	if l+(k^-1) == 0 {
		o = k
		goto a
	}
	D = 0
	b = k
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))))
	E = D + P
	if uint32(l0-C) < uint32(E) {
		o = b
		goto a
	}
	n = b + 1
	if l+-1 != n {
		D = E
		b = n
		goto p
	}
	o = n
a:
	return o & 1
b:
	c = p
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
l:
	h = g
	goto m
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, g, c, o, e, p, h, i, j, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, k, D, E, F, G, f, H, I int32
	var J, K, L, N, O, P, d, Q int32
	var R, S int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n != 0 {
		d = 1
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if o&128 != 0 {
		goto b
	}
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g & e
	if h != 0 {
		goto c
	}
	i = 1068997
d:
	if h != 0 {
		goto e
	}
	j = 3
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, i, j)
	a = m.M
	if s != 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, l2)
	a = m.M
	if w != 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 1069002, 2)
	a = m.M
	if A != 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l3, c)
	a = m.M
	d = C
a:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	m.G0 = b + 32
	return l0
b:
	k = 1
	if g&k != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 1069004, 3)
	a = m.M
	if G != 0 {
		d = k
		goto a
	}
g:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	H = Fn103(m, b, l1, l2)
	a = m.M
	if H != 0 {
		d = f
		goto a
	}
	I = Fn103(m, b, 1069002, 2)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if K != 0 {
		d = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 1069007, 2)
	a = m.M
	d = P
	goto a
c:
	i = 1069000
	goto d
e:
	j = 2
	goto f
}
func Fn107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, i, c, d, C, j, k, l, D, n, E, o, F, p, G, q int32
	var H, r, I, s, t, e, u, v, w, x, y, h, f, g, J, z int32
	var A, b int32
	if 7 < uint32(l2) {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 0 {
		goto f
	}
	b = 0
b:
	if b+1 == l2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	return
c:
	if l2 == f {
		goto a
	}
	g = f
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if J != 0 {
		goto i
	}
	b = g
	goto b
d:
	e = s
j:
	u = 16843008
	v = l1 + e
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(v+4)))
	y = -2139062144
	if (u-w|w)&(u-x|x)&y != y {
		f = e
		goto c
	}
	h = e + 8
	if uint32(h) <= uint32(t) {
		e = h
		goto j
	}
	f = h
	goto c
k:
	s = 0
	t = l2 + -8
	goto d
f:
	l = 1
	if l2 == l {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if D == 0 {
		b = l
		goto b
	}
	n = 2
	if l2 == n {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if E == 0 {
		b = n
		goto b
	}
	o = 3
	if l2 == o {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if F == 0 {
		b = o
		goto b
	}
	p = 4
	if l2 == p {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if G == 0 {
		b = p
		goto b
	}
	q = 5
	if l2 == q {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if H == 0 {
		b = q
		goto b
	}
	r = 6
	if l2 == r {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if I != 0 {
		goto a
	}
	b = r
	goto b
e:
	i = (l1 + 3) & -4
	if i == l1 {
		goto k
	}
	c = i - l1
	d = 0
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	if C == 0 {
		b = d
		goto b
	}
	j = d + 1
	if c != j {
		d = j
		goto l
	}
	k = l2 + -8
	if uint32(k) < uint32(c) {
		f = c
		goto c
	}
	s = c
	t = k
	goto d
i:
	z = g + 1
	if l2 != z {
		g = z
		goto h
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, h, c, n, f, o, p, q, r, i, s, t, u int32
	var v, g, w, x, y, z, A, B, C, d, D, E, F, G, H, I int32
	var J, K, e int32
	var L, N int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k != 0 {
		e = 1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if l != 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if n&128 != 0 {
		goto e
	}
	f = 1
	if h&f == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 1069000, 2)
	a = m.M
	if r == 0 {
		goto c
	}
	e = f
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(e)
	m.G0 = b + 32
	return l0
b:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(K)
	e = 0
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	if F != 0 {
		e = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 1069002, 2)
	a = m.M
	if J != 0 {
		e = f
		goto a
	}
	goto b
d:
	C = m.G0
	d = C - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 141
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1069062
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1069132
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 1
	if h&i != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 1069014, 1)
	a = m.M
	if v != 0 {
		e = i
		goto a
	}
f:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, b+16)
	a = m.M
	if x != 0 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1069002, 2)
	a = m.M
	if B != 0 {
		e = g
		goto a
	}
	goto b
	goto b
}
func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, h, d, i, e, l, n, f, o, p, q, r, g, s, t int32
	var u, v, w, x, y, j, z, A, B, C, D, E, F, G, c int32
	var H int64
	k = m.G0
	b = k - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	if l != 0 {
		c = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if n&128 != 0 {
		goto d
	}
	f = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069010, f)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l3, l0)
	a = m.M
	if q == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	if l2 != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if y&128 != 0 {
		goto c
	}
	j = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 1069013, j)
	a = m.M
	if C != 0 {
		c = j
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 1069009, 1)
	a = m.M
	c = G
	goto a
d:
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069011, 2)
	a = m.M
	if r != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	s = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 1069007, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, s, e, f, t, g, J, u, v, h, K, b, w, d, x, y int32
	var L, z, N, A, B, C, i, O, D, p, E, q, r, j, k, P int32
	var c int32
	var l, F, G, n, H, I int64
	o = (l2+3)&-4 - l2
	if uint32(l3) < uint32(o) {
		f = l3
		t = l3
		goto d
	}
	s = (l3 - o) & 7
	e = l3 - s
	if uint32(l3) < uint32(s) {
		goto e
	}
	f = e
	t = o
d:
	if f == l3 {
		goto b
	}
	g = l3 + -1
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2+g))))
	if J == l1&255 {
		E = g
		goto c
	}
	u = -1
	v = g + u
	if 0-f+v == u {
		goto b
	}
	g = v
	goto f
g:
	j = 0
	k = 1070928
	P = m.G0
	c = P - 32
	m.G0 = c
	if uint32(l3) < uint32(j) {
		goto h
	}
	if uint32(l3) < uint32(d) {
		goto i
	}
	n = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(j) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	return
c:
	q = E
	r = 1
	goto a
b:
	w = l1 & 255 * 16843009
	d = f
k:
	if uint32(d) <= uint32(t) {
		goto l
	}
	x = 16843008
	y = l2 + -8 + d
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	z = L ^ w
	N = *(*int32)(unsafe.Add(a, uint32(y+4)))
	A = N ^ w
	B = -2139062144
	if (x-z|z)&(x-A|A)&B == B {
		d = d + -8
		goto k
	}
l:
	if uint32(l3) < uint32(d) {
		goto g
	}
	C = 0
	if d != 0 {
		goto m
	}
	q = d
	r = C
	goto a
e:
	h = 1070944
	K = m.G0
	b = K - 32
	m.G0 = b
	if uint32(l3) < uint32(e) {
		goto n
	}
	if uint32(l3) < uint32(l3) {
		goto o
	}
	l = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e) <= uint32(l3) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	G = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	F = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i = d + -1
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	if O == l1&255 {
		E = i
		goto c
	}
	D = -1
	p = i + D
	if p != D {
		i = p
		goto q
	}
	q = p
	r = C
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	I = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	H = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int64) {
	a := m.M
	var u, v, g, w, x, h, y, z, i, A, B int64
	var C, j, s, L, D, E, N, O, F, G, P, H, I, t, k, e int32
	var f, l, n, Q, b, o, p, R, c, q, r, S, d, J, K int32
	if uint64(l7) <= uint64(l8) {
		goto e
	}
	if uint64(l7-l8) <= uint64(l8) {
		goto f
	}
	if uint64(l7-l6) <= uint64(l6) {
		goto g
	}
	u = 1
	if uint64(l8<<(uint(u)%64)) <= uint64(l7-l6<<(uint(u)%64)) {
		goto h
	}
g:
	if uint64(l6) <= uint64(l8) {
		goto b
	}
	v = l6 - l8
	if uint64(v) < uint64(l7-v) {
		goto b
	}
	if uint32(l2) < uint32(l3) {
		goto i
	}
	C = l1 + l3
	if l3 != 0 {
		goto j
	}
	t = 49
c:
	k = base.I32_extend16_s(l4 + 1)
	if k <= base.I32_extend16_s(l5) {
		e = l3
		f = k
		goto a
	}
	if uint32(l2) <= uint32(l3) {
		e = l3
		f = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(t)
	e = l3 + 1
	f = k
a:
	if uint32(e) <= uint32(l2) {
		J = e
		K = f
		goto d
	}
	l = 0
	n = 1074080
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if uint32(l2) < uint32(l) {
		goto k
	}
	if uint32(l2) < uint32(e) {
		goto l
	}
	g = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(l) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
i:
	q = 0
	r = 1074096
	S = m.G0
	d = S - 32
	m.G0 = d
	if uint32(l2) < uint32(q) {
		goto n
	}
	if uint32(l2) < uint32(l3) {
		goto o
	}
	i = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(q) <= uint32(l3) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
h:
	if uint32(l3) <= uint32(l2) {
		J = l3
		K = l4
		goto d
	}
	o = 0
	p = 1074112
	R = m.G0
	c = R - 32
	m.G0 = c
	if uint32(l2) < uint32(o) {
		goto q
	}
	if uint32(l2) < uint32(l3) {
		goto r
	}
	h = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(o) <= uint32(l3) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
t:
	s = C + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if L != 57 {
		goto u
	}
	D = j + -1
	if l3+D == 0 {
		goto v
	}
	j = D
	goto t
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
v:
	P = 49
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(P)
	H = 48
	I = l3 + -1
	if I == 0 {
		t = H
		goto c
	}
	base.MemoryFill(m, l1+1, int32(48), I)
	t = H
	goto c
u:
	E = s + -1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	O = N + 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(O)
	F = 0
	G = F - j
	if G == F {
		e = l3
		f = l4
		goto a
	}
	base.MemoryFill(m, s, int32(48), G)
	e = l3
	f = l4
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	x = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	w = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	B = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	A = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, e, f, g, o, p, q, r, s, h, j, t, u, v, w int32
	var i, c, x, y, z, A, d int32
	var k, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = base.I64_extend_i32_u(int32(39)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k | base.I64_extend_i32_u(b+24)
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	o = Fn91(m, f, g, 1050220, b+40)
	a = m.M
	if o != 0 {
		d = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	if p&128 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.T0[s].(func(*base.Module, int32, int32))(m, b+16, q)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.T0[t].(func(*base.Module, int32, int32))(m, b+8, h)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	l = k | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	w = Fn91(m, f, g, 1050158, b+40)
	a = m.M
	if w != 0 {
		d = e
		goto a
	}
	i = u
	c = v
c:
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.T0[x].(func(*base.Module, int32, int32))(m, b, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	A = Fn91(m, f, g, 1050158, b+40)
	a = m.M
	if A == 0 {
		i = y
		c = z
		goto c
	}
	d = e
a:
	m.G0 = b + 48
	return d
b:
	d = 0
	goto a
}
func Fn197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, c, f, s, t, g, u, v, h, w int32
	var x, i, j, k, d, y, z, A, B, C, D, E, F, G, e int32
	_, _, _, _ = u, v, w, x
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 1076305, 5)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -1 < c {
		goto d
	}
	f = c & 2147483647
	if 14 < uint32(f) {
		goto b
	}
	if int32(base.Ui32(int32(31231))>>(uint(c&65535)%32))&1 == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = b + 12
	u = Fn102(m, g, 1076328, 13, b+28, 1076312)
	a = m.M
	v = Fn102(m, g, 1076360, 11, b+20, 1076344)
	a = m.M
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	k = i | j
	if i != 1 {
		e = k
		goto a
	}
	if j&1 != 0 {
		e = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if y&128 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 1069373, 2)
	a = m.M
	e = C
a:
	m.G0 = b + 32
	return e & 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	x = Fn102(m, b+12, 1076400, 8, b+20, 1076384)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = 12
	w = Fn102(m, b+h, 1076371, h, b+20, 1076312)
	a = m.M
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 1068996, 1)
	a = m.M
	e = G
	goto a
}
func Fn208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, l, n, o, g, p, e, d, q, r, s, t, u, v, w, x int32
	var y, h, z, i, j, A, B, C, D, E, F, G, H, I, f, J int32
	var K, L, N, k, P, O, Q, c, R int32
	if uint32(l1) < uint32(l3) {
		goto d
	}
	b = l3
e:
	l = b << 2
	if b == 0 {
		goto a
	}
	n = 0
	if b == 1 {
		j = n
		A = n
		goto f
	}
	o = 0
	g = o
	p = o
	e = l2
	d = l0
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = q - r
	*(*int32)(unsafe.Add(a, uint32(d))) = s - g
	t = 4
	u = d + t
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(e+t)))
	x = v - w
	y = base.B2i32(uint32(q) < uint32(r)) | base.B2i32(uint32(s) < uint32(g))
	*(*int32)(unsafe.Add(a, uint32(u))) = x - y
	h = base.B2i32(uint32(v) < uint32(w)) | base.B2i32(uint32(x) < uint32(y))
	z = 8
	i = p + 2
	if b&536870910 != i {
		g = h
		p = i
		e = e + z
		d = d + z
		goto g
	}
	if b&1 == 0 {
		G = h
		goto h
	}
	j = h
	A = i
f:
	B = A << 2
	C = l0 + B
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(l2+B)))
	F = D - E
	*(*int32)(unsafe.Add(a, uint32(C))) = F - j
	G = base.B2i32(uint32(D) < uint32(E)) | base.B2i32(uint32(F) < uint32(j))
h:
	if G == 0 {
		goto a
	}
	if uint32(l1) <= uint32(l3) {
		goto b
	}
	H = 2
	I = l1<<(uint(H)%32) - b<<(uint(H)%32)
	f = l0 + l
i:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + -1
	if J != 0 {
		goto a
	}
	K = I + -4
	if K == 0 {
		goto b
	}
	I = K
	f = f + 4
	goto i
d:
	b = l1
	goto e
c:
	return
b:
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1076812
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1076864
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(l3) <= uint32(l1) {
		goto c
	}
	L = 2
	N = l3<<(uint(L)%32) - b<<(uint(L)%32)
	k = l2 + l
j:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P != 0 {
		goto b
	}
	O = N + -4
	if O == 0 {
		goto c
	}
	N = O
	k = k + 4
	goto j
}
func Fn209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, e, o, p, q, r, i, c, s, t, u, v, w, x, y int32
	var g, z, A, P, Q, d, j, B, R, C, k, S, T, U, V, W int32
	var D, X, Y, Z, aa, ab, ac int32
	var f, E, ad, F, ae, h, G, af, H, ag, I, l, J, K, ah, L int64
	var N, n, ai, aj int64
	O = m.G0
	b = O - 16
	m.G0 = b
	switch l1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(l1) == 1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	o = (e + -1) & 1073741823
	p = o + 1
	q = 3
	r = p & q
	f = base.I64_extend_i32_u(l1)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(q) {
		y = i
		J = 0
		goto g
	}
	c = i
	s = p & 2147483644
	E = 0
h:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	F = ad*f + E
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(F)
	t = c + 4
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	h = 32
	G = ae*f + int64(uint64(F)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(G)
	u = c + 8
	af = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	H = af*f + int64(uint64(G)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(H)
	v = c + 12
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	I = ag*f + int64(uint64(H)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(I)
	l = int64(uint64(I) >> (uint(h) % 64))
	w = c + 16
	x = s + -4
	if x != 0 {
		c = w
		s = x
		E = l
		goto h
	}
	if r == 0 {
		n = l
		goto i
	}
	y = w
	J = l
g:
	g = y
	z = r
	K = J
j:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	L = ah*f + K
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(L)
	N = int64(uint64(L) >> 32)
	A = z + -1
	if A != 0 {
		g = g + 4
		z = A
		K = N
		goto j
	}
	n = N
i:
	if n == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != P {
		D = i
		goto b
	}
	Q = m.G0
	d = Q - 16
	m.G0 = d
	j = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = B << 1
	if uint32(j) < uint32(C) {
		goto k
	}
	k = j
l:
	Fn202(m, d+j, B, R, k)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == -1 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(D+e<<2))) = base.I32_wrap_i64(n)
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = W
	goto b
k:
	k = C
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	m.G0 = d + 16
	goto o
c:
	Fn210(m, b, l0, 0, base.I32_ctz(l1))
	a = m.M
	goto d
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	goto d
}
func Fn236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, g, f, b, p, q, r, s, h, t, u, v, k, D, w, x int32
	var E, c, F, l, G, n, i, H, y, j, d, o, z, A, I, e int32
	var J, B int32
	C = m.G0
	g = C - 16
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	if b != 0 {
		goto f
	}
	if b != 0 {
		goto g
	}
	p = 0
h:
	k = p
i:
	D = *(*int32)(unsafe.Add(a, uint32(g+12+k)))
	if D != 0 {
		goto a
	}
	w = 4
	x = k + w
	if x != w {
		k = x
		goto i
	}
c:
	if b != 0 {
		goto j
	}
	d = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(int32(uint32(o)>>2)) <= uint32(d) {
		goto d
	}
	if uint32(o) < uint32(d) {
		goto k
	}
	if o == 0 {
		goto d
	}
	if d != 0 {
		goto l
	}
	Fn1868(m, f)
	a = m.M
	B = 4
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
d:
	m.G0 = g + 16
	return
a:
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1076812
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1076864
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q - l1
	if uint32(l1) <= uint32(q) {
		goto c
	}
	if b == 1 {
		goto a
	}
	r = 2
	s = base.B2i32(b != 0) << (uint(r) % 32)
	h = f + s
	t = b<<(uint(r)%32) - s
n:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u + -1
	if u != 0 {
		goto c
	}
	v = t + -4
	if v == 0 {
		goto a
	}
	h = h + 4
	t = v
	goto n
g:
	p = 4
	goto h
j:
	l = b << 2
	G = *(*int32)(unsafe.Add(a, uint32(f+l+-4)))
	if G != 0 {
		d = b
		goto b
	}
	if l != 0 {
		goto o
	}
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = j
	goto b
o:
	n = l
	i = b & 1073741823
p:
	H = *(*int32)(unsafe.Add(a, uint32(f+-4+n)))
	if H != 0 {
		goto q
	}
	y = n + -4
	if y != 0 {
		n = y
		i = i + -1
		goto p
	}
	j = 0
	goto e
q:
	if uint32(b) < uint32(i) {
		d = b
		goto b
	}
	j = i
	goto e
k:
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1076713
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = d << 2
	A = Fn1870(m, f, z)
	a = m.M
	if A != 0 {
		B = A
		goto m
	}
	Fn34(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, W, aw, ax, X, r, ay, j, az, Y, Z, B, s, f, aA, aa int32
	var aB, aC, k, l, n, o, ab, ac, aD, ad, ae, C, D, E, F, G int32
	var H, I, aE, af, aF, g, aG, J, K, aH, e, b, aI, aJ, p, q int32
	var ag, ah, ai, L, N, O, aj, aK, ak, al, P, Q, aL, am, t, an int32
	var aM, ao, aN, u, ap, c, v, w, aq, ar, aO, h, R, aP, aQ, x int32
	var aR, aS, y, as, d, z, A, at, au, aT, S, T, aU, aV, i, aW int32
	var U, V, aX int32
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch av {
	default:
	case 1:
		goto l
	case 2:
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(X) <= 5 {
		J = X
		goto g
	}
m:
	r = 0
	ay = m.G0
	j = ay - 272
	m.G0 = j
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch az {
	default:
	case 1:
		goto n
	case 2:
		goto h
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+264)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+268)) = Z
	B = Z << 2
	if B == Y {
		goto o
	}
	base.MemoryCopy(m, j+8, l0+12, B)
o:
	s = Fn1864(m, 272)
	a = m.M
	if s != 0 {
		goto p
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c+V<<2))) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = aX + 1
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = U
	V = U
	goto a
q:
	aV = m.G0
	i = aV - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1092716
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = l0 + 4
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(R)+264))
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+268))
	if aQ != 64 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	aR = *(*int32)(unsafe.Add(a, uint32(x)+264))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+268))
	if aR == aS {
		goto b
	}
	y = Fn1864(m, 272)
	a = m.M
	if y == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(y)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	Fn750(m, h, 1, x)
	a = m.M
b:
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if as == -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = as + 1
	d = Fn746(m, l0+20)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+260))
	A = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if A != 0 {
		goto t
	}
	if z == 64 {
		goto u
	}
t:
	if A == z {
		goto v
	}
	if z != 64 {
		T = z
		goto j
	}
	if A != 64 {
		goto w
	}
	S = 0
x:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = S
	T = S
j:
	*(*int32)(unsafe.Add(a, uint32(d+T<<2))) = l1
	aU = *(*int32)(unsafe.Add(a, uint32(d)+260))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = aU + 1
	return
c:
	K = l0 + 4
	aH = m.G0
	e = aH - 528
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI != 1 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aJ != 1 {
		goto z
	}
	ap = b
A:
	m.G0 = e + 528
	c = ap + 8
	v = *(*int32)(unsafe.Add(a, uint32(c)+260))
	w = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if w != 0 {
		goto B
	}
	if v == 64 {
		goto q
	}
B:
	if w == v {
		goto C
	}
	if v != 64 {
		V = v
		goto a
	}
	if w == 64 {
		U = 0
		goto i
	}
	aq = w << 2
	ar = 256 - aq
	if ar == 0 {
		goto D
	}
	base.MemoryCopy(m, c, c+aq, ar)
D:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+256))
	U = 64 - aO
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0+J<<2)+12)) = l1
	return
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)+264))
	if aw != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(W)+268))
	if ax != 64 {
		goto c
	}
	goto m
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aE {
	default:
	case 1:
		goto c
	case 2:
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(af) < 6 {
		J = af
		goto g
	}
	aF = m.G0
	g = aF - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1092156
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1092196
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = j + 272
	goto E
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	goto h
J:
	ac = aC - aB
	*(*int64)(unsafe.Add(a, uint32(o)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	ae = 2
	if ad != 0 {
		C = f
		D = k
		E = ae
		F = ac
		G = l
		H = n
		I = o
		goto d
	}
	Fn245(m, l0+4)
	a = m.M
	C = f
	D = k
	E = ae
	F = ac
	G = l
	H = n
	I = o
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	ab = 8
	base.MemoryCopy(m, s+ab, j+ab, int32(264))
	C = B
	D = s
	E = 1
	F = r
	G = r
	H = r
	I = r
	goto d
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = aA + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa == 0 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+264))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+268))
	k = Fn1864(m, 272)
	a = m.M
	if k == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(k)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	l = Fn1864(m, 20)
	a = m.M
	if l == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	n = Fn1864(m, 272)
	a = m.M
	if n == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(n)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	o = Fn1864(m, 272)
	a = m.M
	if o != 0 {
		goto J
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn34(m, 4, 272)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	ap = u
	goto A
z:
	t = Fn1864(m, 272)
	a = m.M
	if t == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	an = 8
	base.MemoryCopy(m, t+an, b+an, int32(264))
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + ao
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + ao
	u = t
	goto e
y:
	p = Fn1864(m, 272)
	a = m.M
	if p == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(e)+524)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+520)) = q
	ag = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(ag) <= uint32(q) {
		goto M
	}
	ah = q << 2
	ai = q
	L = e + 264 + ah
	N = ah + b + 8
N:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O&7 != 0 {
		goto O
	}
	aj = O + -8
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aK + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak == 0 {
		goto k
	}
O:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	al = 4
	P = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e)+524)) = P
	if ag != P {
		ai = P
		L = L + al
		N = N + al
		goto N
	}
M:
	Q = 264
	base.MemoryCopy(m, e, e+Q, Q)
	base.MemoryCopy(m, p+8, e, Q)
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	am = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		u = p
		goto e
	}
	Fn245(m, K)
	a = m.M
	u = p
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	V = 0
	goto a
r:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn130(m, 1093012, 22, 1094044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = 0
	T = 0
	goto j
w:
	at = A << 2
	au = 256 - at
	if au == 0 {
		goto P
	}
	base.MemoryCopy(m, d, d+at, au)
P:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+256))
	S = 64 - aT
	goto x
u:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn261(m *base.Module) {
	a := m.M
	var V, b, W, X, w, g, Y, c, x, y, n, Z, o, p, q, aa int32
	var h, ab, z, A, ac, B, C, D, i, r, s, ad, E, ae, af, ag int32
	var d, ah, F, t, ai, G, H, aj, ak int32
	var j, I, al, f, k, J, K, L, l, N, O, u, P, am, Q, R int64
	var S, T, U, e, v int64
	_ = aj
	V = m.G0
	b = V - 32
	m.G0 = b
	W = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	switch W {
	default:
	case 2:
		goto e
	case 3:
		goto f
	}
	X = 2
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(X)
	w = 16
	g = b + w
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Fn1666(m, c+w, 1089312, 31)
	a = m.M
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y == x {
		goto g
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	n = base.I32_wrap_i64(int64(uint64(j) >> 32))
	Fn94(m, c+16, base.I32_wrap_i64(j), n)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = j
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(I)
	al = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = al
	o = 1
	p = n
	q = 12
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g+q))) = p
	m.G0 = c + 32
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch z {
	case 0:
		e = 100
		goto a
	case 1:
		goto j
	default:
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	B = ac
k:
	C = base.B2i32(B&255 == 43)
	D = h + C
	i = z - C
	if uint32(i) < 17 {
		goto l
	}
	f = 0
	r = i
	s = D
m:
	if r == 0 {
		e = f
		goto a
	}
	k = 0
	J = 10
	K = f & 4294967295
	L = J * K
	l = 32
	N = k * K
	O = int64(uint64(f) >> (uint(l) % 64))
	u = N + J*O
	P = L + u<<(uint(l)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k*O + (base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(N)))<<(uint(l)%64) | int64(uint64(u)>>(uint(l)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(L))) + (k*f + k)
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if am != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	E = ad + -48
	if 9 < uint32(E) {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	R = Q + base.I64_extend_i32_u(E)
	if uint64(Q) <= uint64(R) {
		f = R
		r = r + -1
		s = s + 1
		goto m
	}
b:
	e = 100
a:
	if ab == 0 {
		v = e
		goto d
	}
	Fn1868(m, h)
	a = m.M
	v = e
d:
	aj = 0
	ak = 3
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ak)
	*(*int64)(unsafe.Add(a, _consts[20])) = v
f:
	m.G0 = b + 32
	return
l:
	S = 0
	if i == 0 {
		e = S
		goto a
	}
	T = S
	F = i
	t = D
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = ai + -48
	if 9 < uint32(G) {
		goto b
	}
	U = T*10 + base.I64_extend_i32_u(G)
	H = F + -1
	if H != 0 {
		T = U
		F = H
		t = t + 1
		goto n
	}
	e = U
	goto a
e:
	ag = m.G0
	d = ag - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1082624
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1082608
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = I
	o = 0
	p = n
	q = 12
	goto c
g:
	o = 1
	p = x
	q = 4
	goto c
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if !(ae < 1) {
		af = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn1868(m, af)
		a = m.M
	}
	v = 100
	goto d
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch A + -43 {
	case 0, 2:
		e = 100
		goto a
	default:
		B = A
		goto k
	}
}
func Fn263(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, z, b, e, k, g, l, h, i, n, o, p, q, A, f int32
	var r, s, t, B, u, C, j, D, v int32
	var E, F, G, H, I, w, J, x, y, K int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = Fn1865(m, 28)
	a = m.M
	if d == 0 {
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	G = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = G
	H = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = H
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.I32_wrap_i64(F)
	g = e & k
	I = *(*int64)(unsafe.Add(a, uint32(b+g)))
	w = I & -9187201950435737472
	if w != 0 {
		y = w
		n = g
		goto c
	}
	l = g
	h = 8
d:
	i = (l + h) & e
	J = *(*int64)(unsafe.Add(a, uint32(b+i)))
	x = J & -9187201950435737472
	if x == 0 {
		l = i
		h = h + 8
		goto d
	}
	y = x
	n = i
c:
	o = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(y)))>>3) + n) & e
	p = int32(*(*int8)(unsafe.Add(a, uint32(b+o))))
	if p < 0 {
		f = o
		r = p
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	q = int32(uint32(base.I32_wrap_i64(base.I64_ctz(K&-9187201950435737472))) >> 3)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	f = q
	r = A
e:
	s = int32(uint32(k) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(s)
	t = -8
	*(*uint8)(unsafe.Add(a, uint32(b+(f+t)&e+8))) = uint8(s)
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B - r&u
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + u
	j = b - f<<4
	*(*int32)(unsafe.Add(a, uint32(j+t))) = d
	*(*int64)(unsafe.Add(a, uint32(j+-16))) = E
	v = j
f:
	return v + -8
b:
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = D
	goto f
}
func Fn280(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, i, l, n, o, p, f, q, g, r, s, t, u, h, j, y int32
	var b, z, c int32
	var k, v, e, A, B, w, x int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch d {
	case 0:
		j = 0
		goto a
	case 1:
		goto b
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 656542357
	n = (base.I32_rotl(base.I32_wrap_i64(l1)*l, int32(5)) ^ base.I32_wrap_i64(int64(uint64(l1)>>32))) * l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = i & n
	q = 0
c:
	k = *(*int64)(unsafe.Add(a, uint32(o+f)))
	v = k ^ base.I64_extend_i32_u(int32(uint32(n)>>25))*72340172838076673
	e = (v ^ -1) & (v + -72340172838076673) & -9187201950435737472
d:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(o-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(e)))>>3)+f)&i<<2+-4)))
	if uint32(d) <= uint32(g) {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(p+g*136)+120))
	if l1 != A {
		e = (e + -1) & e
		goto d
	}
	u = p
	h = g
g:
	if uint32(d) <= uint32(h) {
		goto h
	}
	j = u + h*136
a:
	return j
h:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	x = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1082752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	w = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+12)
	Fn92(m, 1048832, b+16, 1088548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int64)(unsafe.Add(a, uint32(t)+120))
	if l1 != B {
		j = s
		goto a
	}
	u = t
	h = s
	goto g
e:
	if k&(k<<1)&-9187201950435737472 != 0 {
		return 0
	}
	r = q + 8
	f = (f + r) & i
	q = r
	goto c
}
func Fn290(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, E, F, c, G, e, H, p, h, f, q, k, r, I, s, t int32
	var l, J, u, K, i, d, v, w, n, x, y, o, L, z, A, N int32
	var O, B, g, P, C, Q, j, D int32
	var R, S int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != 1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto f
	}
	D = b
g:
	return D + 8
h:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn34(m, 4, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	D = j
	goto g
f:
	g = Fn1865(m, 24)
	a = m.M
	if g == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	C = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + C
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + C
	j = g
	goto a
e:
	c = Fn1865(m, 24)
	a = m.M
	if c == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto l
	}
	l = 4
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	u = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		j = c
		goto a
	}
	K = m.G0
	i = K - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w == 0 {
		goto m
	}
	n = v
	x = w
n:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y&7 != 0 {
		goto c
	}
	o = y + -8
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	z = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	if z != 0 {
		goto c
	}
	Fn244(m, i+12)
	a = m.M
c:
	A = x + -1
	if A != 0 {
		n = n + 4
		x = A
		goto n
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto o
	}
	Fn1867(m, v)
	a = m.M
o:
	if d == -1 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = O + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	if B != 0 {
		goto d
	}
	Fn1867(m, d)
	a = m.M
d:
	m.G0 = i + 16
	j = c
	goto a
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = e << 2
	h = Fn1865(m, p)
	a = m.M
	if h == 0 {
		goto j
	}
	f = 0
	q = e
p:
	if e<<2 == f {
		l = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(H+f)))
	if k&7 != 0 {
		goto q
	}
	r = k + -8
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	s = I + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s == 0 {
		goto i
	}
q:
	*(*int32)(unsafe.Add(a, uint32(h+f))) = k
	t = q + -1
	if t != 0 {
		f = f + 4
		q = t
		goto p
	}
	l = h
	goto b
}
func Fn320(m *base.Module, l0 int32) {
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
					Fn1868(m, L)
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
					Fn1868(m, P)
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
			Fn1868(m, o)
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
				Fn1868(m, C)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn361(m *base.Module, l0 int32) {
	a := m.M
	var D, c, f, q, g, r, h, i, s, j, t, u, k, v, l, n int32
	var d, E, F, b, w, G, H, I, x, o, J, y, z, A, K int32
	var L, p, N, B, C, e int64
	D = m.G0
	c = D - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if q == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)))
			L = *(*int64)(unsafe.Add(a, uint32(g)))
			r = q
			h = g
			i = g + 8
			p = (L ^ -1) & -9187201950435737472
			for {
				if p != 0 {
					k = h
					v = i
					e = p
				} else {
					s = h
					j = i
					for {
						t = j + 8
						u = s + -160
						N = *(*int64)(unsafe.Add(a, uint32(j)))
						B = -9187201950435737472
						C = N & B
						if C == B {
							s = u
							j = t
							continue
						}
						break
						break
					}
					k = u
					v = t
					e = C ^ -9187201950435737472
				}
				l = 3
				n = k + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(e)))>>(uint(l)%32)))*20
				d = n + -20
				E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				if E&l != l {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16843009
					F = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int64)(unsafe.Add(a, uint32(d))) = 72340172838076673
					b = F ^ 3
					w = *(*int32)(unsafe.Add(a, uint32(b)+12))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -1
					if w != 0 {
					} else {
						G = *(*int32)(unsafe.Add(a, uint32(b)))
						if G == 0 {
						} else {
							H = *(*int32)(unsafe.Add(a, uint32(b+4)))
							Fn1868(m, H)
							a = m.M
						}
						Fn1868(m, b)
						a = m.M
					}
				}
				I = *(*int32)(unsafe.Add(a, uint32(n+-8)))
				if I == 0 {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(n+-4)))
					if x&7 != 0 {
					} else {
						o = x + -8
						J = *(*int32)(unsafe.Add(a, uint32(o)))
						y = J + -1
						*(*int32)(unsafe.Add(a, uint32(o))) = y
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
						if y != 0 {
						} else {
							Fn244(m, c+12)
							a = m.M
						}
					}
				}
				z = r + -1
				if z != 0 {
					r = z
					h = k
					i = v
					p = (e + -1) & e
					continue
				}
				break
				break
			}
		}
		A = f * 20 & -8
		if A+f == -33 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn1868(m, K-A+-24)
			a = m.M
		}
	}
	m.G0 = c + 16
	return
}
func Fn362(m *base.Module, l0 int32) {
	a := m.M
	var ad, e, h, u, i, v, j, k, w, l, x, y, n, z, b, ae int32
	var d, A, af, B, C, ag, D, E, ah, F, G, ai, H, I, aj, J int32
	var K, o, L, N, p, ak, O, P, Q, R, al, S, am, f, c, T int32
	var q, r, U, V, s, an, W, X, ao, Y, Z, aa, ap int32
	var aq, t, ar, ab, ac, g int64
	ad = m.G0
	e = ad - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if u == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			aq = *(*int64)(unsafe.Add(a, uint32(i)))
			v = u
			j = i
			k = i + 8
			t = (aq ^ -1) & -9187201950435737472
			for {
				if t != 0 {
					n = j
					z = k
					g = t
				} else {
					w = j
					l = k
					for {
						x = l + 8
						y = w + -320
						ar = *(*int64)(unsafe.Add(a, uint32(l)))
						ab = -9187201950435737472
						ac = ar & ab
						if ac == ab {
							w = y
							l = x
							continue
						}
						break
						break
					}
					n = y
					z = x
					g = ac ^ -9187201950435737472
				}
				b = n + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3))*40
				ae = *(*int32)(unsafe.Add(a, uint32(b+-40)))
				switch ae {
				case 0:
					K = *(*int32)(unsafe.Add(a, uint32(b+-32)))
					if K == 0 {
					} else {
						o = b + -28
						L = K
						for {
							N = *(*int32)(unsafe.Add(a, uint32(o)))
							if N&7 != 0 {
							} else {
								p = N + -8
								ak = *(*int32)(unsafe.Add(a, uint32(p)))
								O = ak + -1
								*(*int32)(unsafe.Add(a, uint32(p))) = O
								*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
								if O != 0 {
								} else {
									Fn244(m, e+12)
									a = m.M
								}
							}
							P = L + -1
							if P != 0 {
								o = o + 4
								L = P
								continue
							}
							break
							break
						}
					}
				case 1:
					Q = b + -36
					R = *(*int32)(unsafe.Add(a, uint32(Q)))
					al = *(*int32)(unsafe.Add(a, uint32(R)))
					S = al + -1
					*(*int32)(unsafe.Add(a, uint32(R))) = S
					if S != 0 {
					} else {
						am = m.G0
						f = am - 16
						m.G0 = f
						c = *(*int32)(unsafe.Add(a, uint32(Q)))
						T = *(*int32)(unsafe.Add(a, uint32(c)+268))
						q = *(*int32)(unsafe.Add(a, uint32(c)+264))
						if T == q {
						} else {
							r = c + q<<2 + 8
							U = T - q
							for {
								V = *(*int32)(unsafe.Add(a, uint32(r)))
								if V&7 != 0 {
								} else {
									s = V + -8
									an = *(*int32)(unsafe.Add(a, uint32(s)))
									W = an + -1
									*(*int32)(unsafe.Add(a, uint32(s))) = W
									*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
									if W != 0 {
									} else {
										Fn244(m, f+12)
										a = m.M
									}
								}
								X = U + -1
								if X != 0 {
									r = r + 4
									U = X
									continue
								}
								break
								break
							}
						}
						if c == -1 {
						} else {
							ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
							Y = ao + -1
							*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
							if Y != 0 {
							} else {
								Fn1867(m, c)
								a = m.M
							}
						}
						m.G0 = f + 16
					}
				default:
					d = b + -36
					A = *(*int32)(unsafe.Add(a, uint32(d)))
					af = *(*int32)(unsafe.Add(a, uint32(A)))
					B = af + -1
					*(*int32)(unsafe.Add(a, uint32(A))) = B
					if B != 0 {
					} else {
						Fn245(m, d)
						a = m.M
					}
					C = *(*int32)(unsafe.Add(a, uint32(d)+4))
					ag = *(*int32)(unsafe.Add(a, uint32(C)))
					D = ag + -1
					*(*int32)(unsafe.Add(a, uint32(C))) = D
					if D != 0 {
					} else {
						Fn245(m, b+-32)
						a = m.M
					}
					E = *(*int32)(unsafe.Add(a, uint32(d)+8))
					ah = *(*int32)(unsafe.Add(a, uint32(E)))
					F = ah + -1
					*(*int32)(unsafe.Add(a, uint32(E))) = F
					if F != 0 {
					} else {
						Fn338(m, b+-28)
						a = m.M
					}
					G = *(*int32)(unsafe.Add(a, uint32(d)+12))
					ai = *(*int32)(unsafe.Add(a, uint32(G)))
					H = ai + -1
					*(*int32)(unsafe.Add(a, uint32(G))) = H
					if H != 0 {
					} else {
						Fn245(m, b+-24)
						a = m.M
					}
					I = *(*int32)(unsafe.Add(a, uint32(d)+16))
					aj = *(*int32)(unsafe.Add(a, uint32(I)))
					J = aj + -1
					*(*int32)(unsafe.Add(a, uint32(I))) = J
					if J != 0 {
					} else {
						Fn245(m, b+-20)
						a = m.M
					}
				}
				Z = v + -1
				if Z != 0 {
					v = Z
					j = n
					k = z
					t = (g + -1) & g
					continue
				}
				break
				break
			}
		}
		aa = h * 40
		if aa+h == -49 {
		} else {
			ap = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn1868(m, ap-aa+-40)
			a = m.M
		}
	}
	m.G0 = e + 16
	return
}
func Fn368(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, i, j, k, l, b, n, o, p, e, q, r, C, f int32
	var s, t, u, d, v, w, x, y, D, z, E, A, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
	if h != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + -1
	if i != 1 {
		goto a
	}
	Fn1867(m, c)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	if j == k {
		goto b
	}
	l = l0 + 12
	b = j
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + -1
	if n != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b == -1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + -1
	if q == 1 {
		Fn1868(m, b)
		a = m.M
	}
e:
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if r == 0 {
		goto f
	}
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if C != 0 {
		Fn1868(m, e)
		a = m.M
	}
	if o != 0 {
		b = o
		goto d
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + -1
	if s != 1 {
		goto b
	}
	Fn1659(m, l)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto g
	}
	d = t
	v = u
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto i
	}
	m.T0[y].(func(*base.Module, int32))(m, w)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if D != 0 {
		Fn1868(m, w)
		a = m.M
	}
	z = v + -1
	if z != 0 {
		d = d + 8
		v = z
		goto h
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		Fn1868(m, t)
		a = m.M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
	if B != 1 {
		goto j
	}
	Fn370(m, l0+20)
	a = m.M
j:
	return
}
func Fn383(m *base.Module, l0 int32) {
	a := m.M
	var i, E, j, k, F, l, d, G, n, o, p, e, q, r, H, s int32
	var t, f, u, v, I, w, J, x, y, b, z, A, K, B, g, L int32
	var c, C, N, O, D, P int32
	var h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	j = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	Fn367(m, l0+8)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	l = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto d
	}
	Fn367(m, l0+16)
	a = m.M
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	n = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	Fn367(m, l0)
	a = m.M
b:
	Fn333(m, l0+24)
	a = m.M
	Fn333(m, l0+64)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if p == 0 {
		goto e
	}
	e = o
	q = p
f:
	Fn333(m, e)
	a = m.M
	r = q + -1
	if r != 0 {
		e = e + 40
		q = r
		goto f
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H != 0 {
		Fn1868(m, o)
		a = m.M
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if t == 0 {
		goto g
	}
	f = s
	u = t
h:
	Fn333(m, f)
	a = m.M
	v = u + -1
	if v != 0 {
		f = f + 40
		u = v
		goto h
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if I != 0 {
		Fn1868(m, s)
		a = m.M
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if w != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		Fn1868(m, J+(w^-1)<<2&-8)
		a = m.M
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if y == 0 {
		goto i
	}
	b = x
	z = y
j:
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	if h == -1 {
		goto k
	}
	if 1 < uint64(h) {
		goto l
	}
	A = 0
m:
	switch A {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 4:
		goto q
	}
a:
	D = z + -1
	if D != 0 {
		b = b + 136
		z = D
		goto j
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if P != 0 {
		Fn1868(m, x)
		a = m.M
	}
	return
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	B = 3
	if K&B != B {
		goto a
	}
	g = b + 16
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	c = L ^ 3
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + -1
	if C != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn1867(m, O)
	a = m.M
r:
	Fn1867(m, c)
	a = m.M
	goto a
q:
	Fn392(m, b+8)
	a = m.M
	goto a
p:
	Fn394(m, b+8)
	a = m.M
	goto a
o:
	Fn392(m, b+8)
	a = m.M
	goto a
n:
	Fn337(m, b)
	a = m.M
	goto a
l:
	A = base.I32_wrap_i64(h) + -1
	goto m
}
func Fn396(m *base.Module, l0 int32) {
	a := m.M
	var g, k, D, E, F, b, G, H, I, J, K, L, l, h, N, e int32
	var n, o, p, c, O, q, P, d, r, Q, R, s, i, S, t, u int32
	var T, v, w, f, x, U, V, y, W, X, z, A, j, B, C, Y int32
	var Z, aa int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g < 0 {
		goto e
	}
	k = 3
f:
	switch k {
	case 0, 1, 5, 6, 7, 8:
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 9:
		goto j
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1868(m, E)
		a = m.M
	}
a:
	return
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1868(m, aa)
	a = m.M
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto k
	}
	j = z
	B = A
l:
	Fn307(m, j)
	a = m.M
	C = B + -1
	if C != 0 {
		j = j + 16
		B = C
		goto l
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		goto a
	}
	Fn1868(m, z)
	a = m.M
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w == 0 {
		goto m
	}
	f = v
	x = w
n:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(f+4)))
		Fn1868(m, V)
		a = m.M
	}
	y = x + -1
	if y != 0 {
		f = f + 12
		x = y
		goto n
	}
m:
	if g != 0 {
		Fn1868(m, v)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == -1 {
		goto o
	}
	Fn307(m, l0)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == -1 {
		goto a
	}
	Fn307(m, l0+16)
	a = m.M
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == -1 {
		goto p
	}
	Fn307(m, l0)
	a = m.M
b:
	l = 16
	h = l0 + l
	N = m.G0
	e = N - l
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 0 {
		goto q
	}
	p = o
	c = n
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = 3
	if O&q != q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16843009
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = 72340172838076673
	d = P ^ 3
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + -1
	if r != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn1867(m, R)
	a = m.M
s:
	Fn1867(m, d)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if s&7 != 0 {
		goto d
	}
	i = s + -8
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	t = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	if t != 0 {
		goto d
	}
	Fn244(m, e+12)
	a = m.M
d:
	u = p + -1
	if u != 0 {
		p = u
		c = c + 16
		goto r
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T == 0 {
		goto t
	}
	Fn1867(m, n)
	a = m.M
t:
	m.G0 = e + 16
	return
e:
	k = g ^ -2147483648
	goto f
p:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn1868(m, H)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn1868(m, J)
		a = m.M
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, L)
		a = m.M
	}
	Fn1868(m, b)
	a = m.M
	goto b
	goto b
}
func Fn399(m *base.Module, l0 int32) {
	a := m.M
	var b, G, ax, H, c, q, I, r, J, ay, K, L, az, N, h, aA int32
	var O, P, aB, Q, d, s, R, t, S, aC, T, U, aD, V, i, aE int32
	var W, X, Y, j, Z, aa, aF, ab, aG, k, e, aH, ac, u, aI, ad int32
	var aJ, ae, af, l, aK, aL, n, v, ag, w, ah, x, y, ai, z, aj int32
	var ak, A, al, B, C, o, aM, aN, f, am, aO, aP, aQ, an, D, aR int32
	var ao, ap, aq, aS, ar, as, E, aT, g, at, aU, aV, aW, au int32
	var aX, F, aY, av, aw, p int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ax + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+60)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+776))
	if q == 0 {
		goto h
	}
	I = q
m:
	r = base.I32_ctz(I)
	Fn344(m, c+8+r*24)
	a = m.M
	if r == 31 {
		goto h
	}
	J = int32(-2) << (uint(r) % 32) & q
	if J != 0 {
		I = J
		goto m
	}
h:
	if c == -1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	if K != 0 {
		goto a
	}
	Fn1867(m, c)
	a = m.M
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	N = az + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if h == -1 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	if O != 0 {
		goto b
	}
	Fn1867(m, h)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+72)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+776))
	if s == 0 {
		goto i
	}
	R = s
n:
	t = base.I32_ctz(R)
	Fn344(m, d+8+t*24)
	a = m.M
	if t == 31 {
		goto i
	}
	S = int32(-2) << (uint(t) % 32) & s
	if S != 0 {
		R = S
		goto n
	}
i:
	if d == -1 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	if T != 0 {
		goto c
	}
	Fn1867(m, d)
	a = m.M
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if i == -1 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	if W != 0 {
		goto d
	}
	Fn1867(m, i)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == 0 {
		goto o
	}
	j = X
	Z = Y
p:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto q
	}
	aG = m.G0
	k = aG - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aH == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ac&7 != 0 {
		goto e
	}
	u = ac + -8
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	if ad != 0 {
		goto e
	}
	Fn244(m, k+12)
	a = m.M
e:
	if e == -1 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	if ae != 0 {
		goto j
	}
	Fn1867(m, e)
	a = m.M
j:
	m.G0 = k + 16
q:
	af = Z + -1
	if af != 0 {
		j = j + 4
		Z = af
		goto p
	}
o:
	l = b + 16
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK != 0 {
		Fn1868(m, X)
		a = m.M
	}
	aL = m.G0
	n = aL - 16
	m.G0 = n
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ag == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int64)(unsafe.Add(a, uint32(w)))
	ah = ag
	x = w
	y = w + 8
	F = (aX ^ -1) & -9187201950435737472
s:
	if F != 0 {
		A = x
		al = y
		p = F
		goto t
	}
	ai = x
	z = y
u:
	aj = z + 8
	ak = ai + -160
	aY = *(*int64)(unsafe.Add(a, uint32(z)))
	av = -9187201950435737472
	aw = aY & av
	if aw == av {
		ai = ak
		z = aj
		goto u
	}
	A = ak
	al = aj
	p = aw ^ -9187201950435737472
t:
	B = 3
	C = A + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(p)))>>(uint(B)%32)))*20
	o = C + -20
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM&B != B {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16843009
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = 72340172838076673
	f = aN ^ 3
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am + -1
	if am != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1867(m, aP)
	a = m.M
v:
	Fn1867(m, f)
	a = m.M
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(C+-8)))
	if aQ == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	if an&7 != 0 {
		goto f
	}
	D = an + -8
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	if ao != 0 {
		goto f
	}
	Fn244(m, n+12)
	a = m.M
f:
	ap = ah + -1
	if ap != 0 {
		ah = ap
		x = A
		y = al
		F = (p + -1) & p
		goto s
	}
r:
	aq = v * 20 & -8
	if aq+v == -33 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn1867(m, aS-aq+-24)
	a = m.M
k:
	m.G0 = n + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ar == 0 {
		goto g
	}
	as = 3
	if ar&as != as {
		goto g
	}
	E = b + 48
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 16843009
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = 72340172838076673
	g = aT ^ 3
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = at + -1
	if at != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
		Fn1868(m, aV)
		a = m.M
	}
	Fn1868(m, g)
	a = m.M
g:
	if b == -1 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if au == 0 {
		Fn1868(m, b)
		a = m.M
	}
w:
	return
}
func Fn429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, F, d, b, l, c, n, o, p, q, W, f, r, s, t, u int32
	var v, G, H, I, J, K, j, L, X, Y, g, w, e, Z, x, y int32
	var z, A, B, N, O, P, Q, R, k, S, C, h, D, i, E, aa int32
	var T, U int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	V = m.G0
	F = 32
	d = V - F
	m.G0 = d
	l = l0
	n = l0 + F
	p = 0
	b = l
	c = n
	o = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b+36)))
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f = *(*int32)(unsafe.Add(a, uint32(b+40)))
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(f) < uint32(r) {
		goto f
	}
	s = r
g:
	t = 0
	if s == t {
		j = t
		goto b
	}
	u = q
	v = W
	G = s
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if H != I {
		goto i
	}
	J = 1
	K = G + -1
	if K != 0 {
		u = u + J
		v = v + J
		G = K
		goto h
	}
	j = t
b:
	if j != 0 {
		goto j
	}
	L = f - r
k:
	if -1 < L {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+52))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+44))
	g = c + -32
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	if g == l0 {
		D = l0
		i = c
		goto a
	}
	w = o
l:
	e = l0 + w
	Z = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	x = *(*int32)(unsafe.Add(a, uint32(e+-24)))
	if uint32(f) < uint32(x) {
		goto m
	}
	y = x
n:
	z = 0
	if y == z {
		k = z
		goto d
	}
	A = q
	B = Z
	N = y
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if O != P {
		goto p
	}
	Q = 1
	R = N + -1
	if R != 0 {
		A = A + Q
		B = B + Q
		N = R
		goto o
	}
	k = z
d:
	if k != 0 {
		goto q
	}
	S = f - x
r:
	if 0 <= S {
		goto s
	}
	C = w + -32
	h = C + l0
	ah = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	if C == 0 {
		goto t
	}
	w = C
	goto l
u:
	m.G0 = d + 32
	return
c:
	T = 32
	U = c + T
	if U != l0+l1<<5 {
		l = c
		n = U
		p = o + T
		b = l
		c = n
		o = p
		goto e
	}
	goto u
f:
	s = f
	goto g
i:
	j = H - I
	goto b
j:
	L = j
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	*(*int32)(unsafe.Add(a, uint32(i+-24))) = f
	*(*int32)(unsafe.Add(a, uint32(i+-28))) = q
	E = i + -20
	al = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = am
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aa
	goto c
t:
	D = l0
	i = h + 32
	goto a
s:
	D = e
	i = e + 32
	goto a
m:
	y = f
	goto n
p:
	k = O - P
	goto d
q:
	S = k
	goto r
}
func Fn456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, W, b, s, t, X, u, j, Y, Z, v, w, aa, x, c, ab int32
	var ac, y, z, ad, A, d, ae, l, af, B, C, ag, D, e, ah, ai int32
	var E, F, aj, G, f, ak, g, n, H, I, J, K, k, L, al, am int32
	var an, ao, N, O, P, Q, o, R, ap, i int32
	var aq, ar, as, at, p, au, av, S, q, aw, ax, T, ay, az, U, r int64
	var aA, aB, V int64
	h = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < h {
		goto e
	}
	t = 21
f:
	switch t + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
	X = m.G0
	u = 16
	j = X - u
	m.G0 = j
	Fn628(m, j, l1)
	a = m.M
	Y = Fn1556(m, j, b+31, 1082920)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = j + u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
o:
	m.G0 = b + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < 0 {
		goto p
	}
	H = 21
q:
	switch H {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto r
	case 14:
		goto s
	case 17, 19:
		goto t
	case 20:
		goto u
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto v
	}
	K = J
	k = I
w:
	Fn324(m, k)
	a = m.M
	Fn324(m, k+16)
	a = m.M
	L = K + -1
	if L != 0 {
		K = L
		k = k + 32
		goto w
	}
v:
	if n == 0 {
		goto b
	}
	i = I
c:
	Fn1867(m, i)
	a = m.M
b:
	goto o
d:
	g = 0
	goto a
n:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < r {
		goto x
	}
	ai = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	E = 8
	F = b + E
	aj = m.G0
	G = 48
	f = aj - G
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 31
	aA = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aB
	V = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(V)%64) | base.I64_extend_i32_u(f+E)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(V)%64) | base.I64_extend_i32_u(f+16)
	ak = Fn1553(m, 1049406, f+32)
	a = m.M
	m.G0 = f + G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	g = 1
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < l {
		goto y
	}
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_s(l)
	B = 8
	C = b + B
	ag = m.G0
	D = 48
	e = ag - D
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 31
	ay = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = az
	U = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(U)%64) | base.I64_extend_i32_u(e+B)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(U)%64) | base.I64_extend_i32_u(e+16)
	ah = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	g = 1
	goto a
l:
	q = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < q {
		goto z
	}
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	y = 8
	z = b + y
	ad = m.G0
	A = 48
	d = ad - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	aw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	T = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(T)%64) | base.I64_extend_i32_u(d+y)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(T)%64) | base.I64_extend_i32_u(d+16)
	ae = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	g = 1
	goto a
k:
	p = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < p {
		goto A
	}
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	v = 8
	w = b + v
	aa = m.G0
	x = 48
	c = aa - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	au = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	S = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(S)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(S)%64) | base.I64_extend_i32_u(c+16)
	ab = Fn1553(m, 1049406, c+32)
	a = m.M
	m.G0 = c + x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	g = 1
	goto a
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	g = h
	goto a
i:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	g = h
	goto a
h:
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	g = h
	goto a
g:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	g = h
	goto a
e:
	t = s ^ -2147483648
	goto f
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(l)
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	goto d
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P == 0 {
		goto B
	}
	Q = P
	o = O
C:
	Fn324(m, o)
	a = m.M
	R = Q + -1
	if R != 0 {
		Q = R
		o = o + 16
		goto C
	}
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ap == 0 {
		goto b
	}
	i = O
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, N)
	a = m.M
	i = N
	goto c
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = ao
	goto c
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = am
	goto c
p:
	H = n ^ -2147483648
	goto q
}
func Fn463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, j, ah, k, ai, aj, F, G, e, l, ak, c, H, I int32
	var al, am, an, ao, ap, r, aq, ar, as, at, h, au, av, aw, ax, s int32
	var J, f, g, n, ay, d, K, L, az, aA, aB, aC, aD, t, aE, aF int32
	var aG, aH, i, aI, N, O, aJ, aK, u, P, v, Q, R, S, T, q int32
	var U, aL, aM, aN, aO, V, W, X, Y, w, Z, aP, o, aa, ab, ac int32
	var x, aQ, aR, aS, aT, aU, y, z, A, aV, aW, aX, aY, aZ, a0, B int64
	var C, D, ad, E, ae, p int64
	af = m.G0
	b = af - 48
	m.G0 = b
	x = 2
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		p = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == ah {
		p = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == -1 {
		p = x
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k < 0 {
		goto j
	}
	F = 21
k:
	switch F + -16 {
	case 0, 2:
		u = l1
		E = 0
		P = j
		goto h
	case 1:
		goto l
	default:
	}
	G = 32
	e = b + G
	l = 0
	ak = m.G0
	c = ak - G
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H < l {
		goto m
	}
	I = 21
n:
	switch I + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	default:
	}
	al = Fn455(m, b, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
w:
	m.G0 = c + 32
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if au != 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = aw
	ae = 1
	ac = av
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(ac)<<32 | base.I64_extend_i32_u(ab)
	p = ae
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 48
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	p = -1
	goto d
h:
	if k == -2147483631 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v < 0 {
		goto z
	}
	Q = 21
A:
	switch Q {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto F
	}
	T = S
	q = R
G:
	Fn324(m, q)
	a = m.M
	Fn324(m, q+16)
	a = m.M
	U = T + -1
	if U != 0 {
		T = U
		q = q + 32
		goto G
	}
F:
	if v == 0 {
		goto c
	}
	o = R
e:
	Fn1867(m, o)
	a = m.M
c:
	if E != 2 {
		ab = u
		ae = E
		ac = P
		goto y
	}
	aa = u
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	J = 32
	f = b + J
	g = b + 16
	n = 0
	ay = m.G0
	d = ay - J
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K < n {
		goto H
	}
	L = 21
I:
	switch L + -1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	default:
	}
	az = Fn455(m, g, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
R:
	m.G0 = d + 32
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = aI & 1
	if N != 0 {
		goto S
	}
	O = 8
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32+O)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1868(m, s)
	a = m.M
	if N != 0 {
		goto U
	}
	ad = 1
V:
	u = aJ
	E = ad
	P = aK
	goto h
j:
	F = k ^ -2147483648
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	Fn324(m, b)
	a = m.M
	goto w
f:
	h = 0
	goto a
v:
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if -1 < A {
		goto W
	}
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	at = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	h = 1
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 < r {
		goto X
	}
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(r)
	ar = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	h = 1
	goto a
t:
	z = int64(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if -1 < z {
		goto Y
	}
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	ap = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	h = 1
	goto a
s:
	y = int64(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -1 < y {
		goto Z
	}
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	an = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	h = 1
	goto a
r:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	h = l
	goto a
q:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	h = l
	goto a
p:
	aS = int64(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aS
	h = l
	goto a
o:
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	h = l
	goto a
m:
	I = H ^ -2147483648
	goto n
Z:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(r)
	goto f
W:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	goto f
x:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = ax
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	Fn324(m, g)
	a = m.M
	goto R
g:
	i = 0
	goto b
Q:
	D = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if -1 < D {
		goto aa
	}
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	aH = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	i = 1
	goto b
P:
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if -1 < t {
		goto ab
	}
	aE = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(t)
	aF = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	i = 1
	goto b
O:
	C = int64(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if -1 < C {
		goto ac
	}
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	aD = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	i = 1
	goto b
N:
	B = int64(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	if -1 < B {
		goto ad
	}
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	aB = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	i = 1
	goto b
M:
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	i = n
	goto b
L:
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aZ
	i = n
	goto b
K:
	aY = int64(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aY
	i = n
	goto b
J:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aX
	i = n
	goto b
H:
	L = K ^ -2147483648
	goto I
ad:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = B
	goto g
ac:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	goto g
ab:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(t)
	goto g
aa:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	goto g
S:
	O = 4
	goto T
U:
	ad = 2
	goto V
E:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == 0 {
		goto ae
	}
	Y = X
	w = W
af:
	Fn324(m, w)
	a = m.M
	Z = Y + -1
	if Z != 0 {
		Y = Z
		w = w + 16
		goto af
	}
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 0 {
		goto c
	}
	o = W
	goto e
D:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn324(m, V)
	a = m.M
	o = V
	goto e
C:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aN == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = aO
	goto e
B:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aL == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = aM
	goto e
z:
	Q = v ^ -2147483648
	goto A
}
func Fn468(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, ai, i, w, aj, j, e, x, ak, y, b, p, z, A, B, C int32
	var k, D, al, am, an, ao, E, F, G, H, q, I, ap, f, c, r int32
	var J, K, L, N, l, O, aq, ar, as, at, P, Q, R, S, s, T int32
	var au, g, U, V, av, W, d, aw, t, ax, u, X, Y, Z, aa, n int32
	var ab, ay, az, aA, aB, ac, ad, ae, af, v, ag, aC, h int32
	var ah int64
	_ = ak
	o = 0
	ai = m.G0
	i = ai - 16
	m.G0 = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == o {
		t = o
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = int32(uint32(j-e) >> 5)
	ak = base.B2i32(j == e)
	if j == e {
		goto h
	}
	y = x
	b = e
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < 0 {
		goto j
	}
	z = 21
k:
	switch z {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto l
	case 14:
		goto m
	case 17, 19:
		goto n
	case 20:
		goto o
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto p
	}
	C = B
	k = A
q:
	Fn324(m, k)
	a = m.M
	Fn324(m, k+16)
	a = m.M
	D = C + -1
	if D != 0 {
		C = D
		k = k + 32
		goto q
	}
p:
	if p == 0 {
		goto b
	}
	f = A
d:
	Fn1867(m, f)
	a = m.M
b:
	c = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r < 0 {
		goto r
	}
	J = 21
s:
	switch J {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto t
	case 14:
		goto u
	case 17, 19:
		goto v
	case 20:
		goto w
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto x
	}
	N = L
	l = K
y:
	Fn324(m, l)
	a = m.M
	Fn324(m, l+16)
	a = m.M
	O = N + -1
	if O != 0 {
		N = O
		l = l + 32
		goto y
	}
x:
	if r == 0 {
		goto c
	}
	g = K
e:
	Fn1867(m, g)
	a = m.M
c:
	U = y + -1
	if U != 0 {
		y = U
		b = b + 32
		goto i
	}
h:
	if aj != 0 {
		Fn1868(m, w)
		a = m.M
	}
	if j == e {
		t = o
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	av = m.G0
	W = 32
	d = av - W
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1093576
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V + x
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(ah)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ah)%64) | base.I64_extend_i32_u(d+4)
	aw = Fn629(m, 1049375, d+16)
	a = m.M
	m.G0 = d + W
	t = aw
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax == -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u < 0 {
		goto z
	}
	X = 21
A:
	switch X {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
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
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		goto F
	}
	aa = Z
	n = Y
G:
	Fn324(m, n)
	a = m.M
	Fn324(m, n+16)
	a = m.M
	ab = aa + -1
	if ab != 0 {
		aa = ab
		n = n + 32
		goto G
	}
F:
	if u == 0 {
		goto a
	}
	h = Y
f:
	Fn1867(m, h)
	a = m.M
a:
	m.G0 = i + 16
	return t
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 0 {
		goto H
	}
	H = G
	q = F
I:
	Fn324(m, q)
	a = m.M
	I = H + -1
	if I != 0 {
		H = I
		q = q + 16
		goto I
	}
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap == 0 {
		goto b
	}
	f = F
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn324(m, E)
	a = m.M
	f = E
	goto d
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = ao
	goto d
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = am
	goto d
j:
	z = p ^ -2147483648
	goto k
w:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto J
	}
	S = R
	s = Q
K:
	Fn324(m, s)
	a = m.M
	T = S + -1
	if T != 0 {
		S = T
		s = s + 16
		goto K
	}
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au == 0 {
		goto c
	}
	g = Q
	goto e
v:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn324(m, P)
	a = m.M
	g = P
	goto e
u:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = at
	goto e
t:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = ar
	goto e
r:
	J = r ^ -2147483648
	goto s
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae == 0 {
		goto L
	}
	af = ae
	v = ad
M:
	Fn324(m, v)
	a = m.M
	ag = af + -1
	if ag != 0 {
		af = ag
		v = v + 16
		goto M
	}
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aC == 0 {
		goto a
	}
	h = ad
	goto f
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn324(m, ac)
	a = m.M
	h = ac
	goto f
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = aB
	goto f
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = az
	goto f
z:
	X = u ^ -2147483648
	goto A
}
func Fn472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, l, e, v, w, n, o, x, y, z, p, A, aa, B, f int32
	var h, C, D, E, F, G, H, I, c, q, J, K, L, N, i, O int32
	var ab, ac, ad, ae, P, Q, R, S, r, T, af, g, U, ag, ah, j int32
	var k, ai, d, V, aj, W, s, ak, al, am, an, ao, t, u, X, Y int32
	var ap int32
	var aq, ar int64
	Z = m.G0
	b = Z - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(uint32(l-e) >> 4)
	w = 65536
	if uint32(v) < uint32(w) {
		goto e
	}
	n = w
f:
	if e != 0 {
		goto g
	}
	o = 0
h:
	if o != 0 {
		goto i
	}
	z = 0
	p = 8
j:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if e == A {
		goto c
	}
	if e == l {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = 0
	f = B
	h = B
	C = p
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa + 1 + f
	D = e + h
	E = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + E
	Fn473(m, b+E, D)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto m
	}
	I = f
	c = H
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 0 {
		goto o
	}
	J = 21
p:
	switch J {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto q
	case 14:
		goto r
	case 17, 19:
		goto s
	case 20:
		goto t
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto u
	}
	N = L
	i = K
v:
	Fn324(m, i)
	a = m.M
	Fn324(m, i+16)
	a = m.M
	O = N + -1
	if O != 0 {
		N = O
		i = i + 32
		goto v
	}
u:
	if q == 0 {
		goto a
	}
	g = K
b:
	Fn1867(m, g)
	a = m.M
a:
	U = I + -1
	if U != 0 {
		I = U
		c = c + 16
		goto n
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag != 0 {
		Fn1868(m, H)
		a = m.M
	}
w:
	m.G0 = b + 32
	return
x:
	Fn34(m, 8, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = o << 4
	y = Fn1865(m, x)
	a = m.M
	if y == 0 {
		goto x
	}
	z = n
	p = y
	goto j
e:
	n = v
	goto f
g:
	o = n
	goto h
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	ar = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto w
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != ah {
		t = C
		goto d
	}
	j = 4
	k = b + j
	ai = m.G0
	d = ai - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = V << 1
	if uint32(j) < uint32(W) {
		goto y
	}
	s = j
z:
	Fn433(m, d+j, V, aj, s, 8, 16)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 1 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto B
	}
	S = R
	r = Q
C:
	Fn324(m, r)
	a = m.M
	T = S + -1
	if T != 0 {
		S = T
		r = r + 16
		goto C
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto a
	}
	g = Q
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn324(m, P)
	a = m.M
	g = P
	goto b
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = ae
	goto b
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = ac
	goto b
o:
	J = q ^ -2147483648
	goto p
d:
	u = t + h
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int64)(unsafe.Add(a, uint32(u+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(u+4))) = F
	X = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = h + 16
	if e+Y != l {
		f = X
		h = Y
		C = t
		goto k
	}
	goto c
D:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = ao
	goto d
y:
	s = W
	goto z
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = an
	m.G0 = d + 16
	goto D
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b, F int32
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 8:
		goto e
	case 10:
		goto f
	}
a:
	b = 4
b:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if w != 97 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if x != 109 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if y != 101 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if z != 115 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if A != 112 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if B != 97 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if C != 99 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D != 101 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if E != 115 {
		goto a
	}
	b = 3
	goto b
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 105 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 109 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 112 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 111 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 114 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 116 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 101 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if q != 100 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 70 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s != 114 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t != 111 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if u != 109 {
		goto a
	}
	b = 2
	goto b
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 110 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if f != 97 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if g != 109 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if h != 101 {
		goto a
	}
	b = 1
	goto b
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 105 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d != 100 {
		goto a
	}
	b = 0
	goto b
}
func Fn500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, n, g, x, y, o, z, p, A, B, C, q, D, aa, E int32
	var e, h, F, i, r, G, H, I, c, s, J, K, L, N, j, O int32
	var ab, ac, ad, ae, P, Q, R, S, t, T, af, f, U, ag, ah, k int32
	var l, ai, d, V, aj, W, u, ak, al, am, an, ao, v, w, X, Y int32
	var ap int32
	var aq, ar int64
	Z = m.G0
	b = Z - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(uint32(n-g) >> 4)
	y = 65536
	if uint32(x) < uint32(y) {
		goto e
	}
	o = y
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z != 0 {
		goto g
	}
	p = 0
h:
	if p != 0 {
		goto i
	}
	C = 0
	q = 8
j:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if z == D {
		goto b
	}
	if g == n {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = 0
	e = E
	h = E
	F = q
k:
	i = g + h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + 1 + e
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if r != -2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto m
	}
	I = e
	c = H
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s < 0 {
		goto o
	}
	J = 21
p:
	switch J {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto q
	case 14:
		goto r
	case 17, 19:
		goto s
	case 20:
		goto t
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto u
	}
	N = L
	j = K
v:
	Fn324(m, j)
	a = m.M
	Fn324(m, j+16)
	a = m.M
	O = N + -1
	if O != 0 {
		N = O
		j = j + 32
		goto v
	}
u:
	if s == 0 {
		goto a
	}
	f = K
c:
	Fn1867(m, f)
	a = m.M
a:
	U = I + -1
	if U != 0 {
		I = U
		c = c + 16
		goto n
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag != 0 {
		Fn1868(m, H)
		a = m.M
	}
w:
	m.G0 = b + 16
	return
x:
	Fn34(m, 8, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = p << 4
	B = Fn1865(m, A)
	a = m.M
	if B == 0 {
		goto x
	}
	C = o
	q = B
	goto j
e:
	o = x
	goto f
g:
	p = o
	goto h
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	ar = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto w
l:
	aq = *(*int64)(unsafe.Add(a, uint32(i+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != ah {
		v = F
		goto d
	}
	k = 4
	l = b + k
	ai = m.G0
	d = ai - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = V << 1
	if uint32(k) < uint32(W) {
		goto y
	}
	u = k
z:
	Fn433(m, d+k, V, aj, u, 8, 16)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 1 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto B
	}
	S = R
	t = Q
C:
	Fn324(m, t)
	a = m.M
	T = S + -1
	if T != 0 {
		S = T
		t = t + 16
		goto C
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto a
	}
	f = Q
	goto c
s:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn324(m, P)
	a = m.M
	f = P
	goto c
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = ae
	goto c
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = ac
	goto c
o:
	J = s ^ -2147483648
	goto p
d:
	w = v + h
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int64)(unsafe.Add(a, uint32(w+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(w+4))) = G
	X = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = h + 16
	if g+Y != n {
		e = X
		h = Y
		F = v
		goto k
	}
	goto b
D:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = ao
	goto d
y:
	u = W
	goto z
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = an
	m.G0 = d + 16
	goto D
}
func Fn546(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, h, j, c, d, l, k, n, o, p, q, y, z, e, A int32
	var r, s, t, B, C, f, D, u, v, w, E, F, g, G, i int32
	var H, I, J int64
	x = m.G0
	b = x - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) <= uint32(j) {
		n = j
		goto b
	}
	d = j
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
	switch l + -9 {
	case 0, 1, 4, 23:
		goto d
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto e
	case 35:
		goto f
	default:
	}
	if l == 125 {
		goto g
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 22
	r = d + 1
	if uint32(c) < uint32(r) {
		goto h
	}
	s = r
i:
	Fn1543(m, b+8, h, c, s)
	a = m.M
	t = b + 36
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto j
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 21
	u = d + 1
	if uint32(c) < uint32(u) {
		goto k
	}
	v = u
l:
	Fn1543(m, b+24, h, c, v)
	a = m.M
	w = b + 36
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 1
	i = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	o = n + 1
	if uint32(c) < uint32(o) {
		goto n
	}
	p = o
o:
	Fn1543(m, b+16, h, c, p)
	a = m.M
	q = b + 36
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	n = c
	goto b
d:
	k = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if c != k {
		d = k
		goto c
	}
	goto q
n:
	p = c
	goto o
r:
	i = e
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	H = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = H
	goto r
h:
	s = c
	goto i
s:
	i = f
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	D = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	I = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	goto s
k:
	v = c
	goto l
t:
	i = g
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	G = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	J = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	goto t
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b, al, u, am, an, H, ao, g, ap, c, aq, ar, I, as, J int32
	var at, K, au, av, n, aw, ax, L, ay, N, az, h, aA, d, aB, aC int32
	var O, aD, P, aE, Q, aF, aG, o, R, S, aH, i, aI, e, aJ, aK int32
	var T, aL, U, aM, V, aN, W, aO, j, aP, f, aQ, aR, X, aS, Y int32
	var aT, Z, aU, aV, p, aa, ab, k, aW, l int32
	var ac, aX, q, z, v, ad, A, aY, aZ, a0, ae, a1, r, B, w, af int64
	var C, a2, a3, a4, ag, a5, s, D, x, ah, E, a6, ai, a7, t, F int64
	var y, aj, G, a8, a9, ba, bb int64
	_, _, _, _ = aq, aB, aJ, aQ
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if al != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if am == 1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	H = 16
	ao = m.G0
	g = ao - H
	m.G0 = g
	ap = *(*int32)(unsafe.Add(a, uint32(b+H)))
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	ac = *(*int64)(unsafe.Add(a, _consts[23]))
	if ac != 0 {
		A = ac
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, _consts[24]))
	q = aX
e:
	if q == -1 {
		goto f
	}
	aq = 0
	z = q + 1
	v = *(*int64)(unsafe.Add(a, _consts[24]))
	ar = base.B2i32(v == q)
	if v == q {
		goto g
	}
	ad = v
h:
	*(*int64)(unsafe.Add(a, _consts[24])) = ad
	if ar == 0 {
		q = v
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = z
	A = z
d:
	aY = *(*int64)(unsafe.Add(a, uint32(c)))
	if A == aY {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(I)
	if I != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = A
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Fn1703(m, b+8, g+8, 1088081, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = at + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	if K != 0 {
		goto l
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = g + 16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if av == 255 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	aa = b + 16
	ab = 0
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aw = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	L = Fn449(m, ax, l1, 7)
	a = m.M
	if L != 0 {
		l = L
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	N = 16
	az = m.G0
	h = az - N
	m.G0 = h
	aA = *(*int32)(unsafe.Add(a, uint32(b+N)))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	ae = *(*int64)(unsafe.Add(a, _consts[23]))
	if ae != 0 {
		C = ae
		goto o
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[24]))
	r = a1
p:
	if r == -1 {
		goto q
	}
	aB = 0
	B = r + 1
	w = *(*int64)(unsafe.Add(a, _consts[24]))
	aC = base.B2i32(w == r)
	if w == r {
		goto r
	}
	af = w
s:
	*(*int64)(unsafe.Add(a, _consts[24])) = af
	if aC == 0 {
		r = w
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = B
	C = B
o:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	if C == a2 {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(O)
	if O != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = C
v:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	Fn1703(m, b+8, h+8, 1088096, 1)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	if Q != 0 {
		goto w
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
w:
	m.G0 = h + 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aG == 255 {
		goto x
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, g+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = z
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	goto k
A:
	l = n
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto A
B:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1598(m, 0, h+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	af = B
	goto s
t:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P + 1
	goto v
x:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if l2&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	S = 16
	aH = m.G0
	i = aH - S
	m.G0 = i
	aI = *(*int32)(unsafe.Add(a, uint32(b+S)))
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	ag = *(*int64)(unsafe.Add(a, _consts[23]))
	if ag != 0 {
		E = ag
		goto D
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[24]))
	s = a5
E:
	if s == -1 {
		goto F
	}
	aJ = 0
	D = s + 1
	x = *(*int64)(unsafe.Add(a, _consts[24]))
	aK = base.B2i32(x == s)
	if x == s {
		goto G
	}
	ah = x
H:
	*(*int64)(unsafe.Add(a, _consts[24])) = ah
	if aK == 0 {
		s = x
		goto E
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = D
	E = D
D:
	a6 = *(*int64)(unsafe.Add(a, uint32(e)))
	if E == a6 {
		goto I
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(T)
	if T != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = E
K:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	Fn1703(m, b+8, i+8, 1088066, 5)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	if V != 0 {
		goto L
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
L:
	m.G0 = i + 16
M:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aV == 255 {
		goto N
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b+16)))
	p = Fn1864(m, 20)
	a = m.M
	if p != 0 {
		goto O
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	l = o
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto P
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	W = 16
	aO = m.G0
	j = aO - W
	m.G0 = j
	aP = *(*int32)(unsafe.Add(a, uint32(b+W)))
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	ai = *(*int64)(unsafe.Add(a, _consts[23]))
	if ai != 0 {
		G = ai
		goto Q
	}
	a7 = *(*int64)(unsafe.Add(a, _consts[24]))
	t = a7
R:
	if t == -1 {
		goto S
	}
	aQ = 0
	F = t + 1
	y = *(*int64)(unsafe.Add(a, _consts[24]))
	aR = base.B2i32(y == t)
	if y == t {
		goto T
	}
	aj = y
U:
	*(*int64)(unsafe.Add(a, _consts[24])) = aj
	if aR == 0 {
		t = y
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = F
	G = F
Q:
	a8 = *(*int64)(unsafe.Add(a, uint32(f)))
	if G == a8 {
		goto V
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(X)
	if X != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = G
X:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	Fn1703(m, b+8, j+8, 1088071, 4)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	if Z != 0 {
		goto Y
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
Y:
	m.G0 = j + 16
	goto M
Z:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1598(m, 0, i+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ah = D
	goto H
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == -1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U + 1
	goto K
aa:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1598(m, 0, j+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aj = F
	goto U
V:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y == -1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y + 1
	goto X
N:
	l = 0
	goto a
ab:
	l = p
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto ab
ac:
	l = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aW
	bb = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	goto ac
}
func Fn600(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var Q, b, k, s, t, u, v, w, x, y, R, S, z, l, A, B int32
	var C, D, E, T, n, F, U, G, V, o, H, W, d, X, c, Y int32
	var Z, I, aa, J, ab, K, ac, ad, e, L int32
	var g, N, p, h, i, O, ae, f, q, j, P, r, af, ag, ah int64
	_ = Y
	Q = m.G0
	b = Q - 64
	m.G0 = b
	if uint64(l0) < 10000 {
		h = l0
		l = 20
		goto b
	}
	g = l0
	k = 20
c:
	s = b + 16 + k
	t = -4
	N = 10000
	p = base.I64_div_u_s(g, N)
	u = base.I32_wrap_i64(g - p*N)
	v = 65535
	w = 100
	x = base.I32_div_u_s(u&v, w)
	y = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(y)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(s+t))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((u-x*w)&v<<(uint(y)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(s+-2))) = uint16(S)
	z = k + t
	if 99999999 < uint64(g) {
		g = p
		k = z
		goto c
	}
	h = p
	l = z
b:
	if uint64(h) <= 99 {
		i = h
		n = l
		goto d
	}
	A = l + -2
	B = base.I32_wrap_i64(h)
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((B-E*D)&C<<1)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b+16+A))) = uint16(T)
	i = base.I64_extend_i32_u(E)
	n = A
d:
	if uint64(i) < 10 {
		goto e
	}
	F = n + -2
	U = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)<<1)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b+16+F))) = uint16(U)
	o = F
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	H = 16
	W = m.G0
	d = W - H
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(b+60)))
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	O = *(*int64)(unsafe.Add(a, _consts[23]))
	if O != 0 {
		r = O
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, _consts[24]))
	f = ae
h:
	if f == -1 {
		goto i
	}
	Y = 0
	q = f + 1
	j = *(*int64)(unsafe.Add(a, _consts[24]))
	Z = base.B2i32(j == f)
	if j == f {
		goto j
	}
	P = j
k:
	*(*int64)(unsafe.Add(a, _consts[24])) = P
	if Z == 0 {
		f = j
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = q
	r = q
g:
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	if r == af {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(I)
	if I != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = r
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	Fn1703(m, b+8, d+8, b+H+o, 20-o)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	if K != 0 {
		goto o
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
o:
	m.G0 = d + 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad == 255 {
		L = 0
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b+16)))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = n + -1
	V = base.I32_wrap_i64(i) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+16+G))) = uint8(V)
	o = G
	goto f
q:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1598(m, 0, d+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	P = q
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	goto n
a:
	m.G0 = b + 64
	return L
r:
	L = e
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto r
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, Y, k, Z, aa, B, ab, g, ac, c, ad, ae, C, af, D int32
	var ag, E, ah, ai, l, aj, ak, F, al, G, am, h, an, d, ao, ap int32
	var H, aq, I, ar, J, as, at, n, au, av, aw, K, ax, i, ay, e int32
	var az, aA, L, aB, N, aC, O, aD, aE, o, P, Q, j, aF, f int32
	var R, aG, p, v, s, S, w, aH, aI, aJ, T, aK, q, x, t, U int64
	var y, aL, aM, aN, V, aO, r, z, u, W, A, aP, aQ, aR, aS int64
	_, _, _ = ad, ao, az
	X = m.G0
	b = X - 32
	m.G0 = b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if Z == 1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	B = 16
	ab = m.G0
	g = ab - B
	m.G0 = g
	ac = *(*int32)(unsafe.Add(a, uint32(b+B)))
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	R = *(*int64)(unsafe.Add(a, _consts[23]))
	if R != 0 {
		w = R
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, _consts[24]))
	p = aG
e:
	if p == -1 {
		goto f
	}
	ad = 0
	v = p + 1
	s = *(*int64)(unsafe.Add(a, _consts[24]))
	ae = base.B2i32(s == p)
	if s == p {
		goto g
	}
	S = s
h:
	*(*int64)(unsafe.Add(a, _consts[24])) = S
	if ae == 0 {
		p = s
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = v
	w = v
d:
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	if w == aH {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(C)
	if C != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = w
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Fn1703(m, b+8, g+8, 1088081, 1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	if E != 0 {
		goto l
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = g + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ai == 255 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b+16)))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	P = b + 16
	Q = 0
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	F = Fn449(m, ak, l1, 9)
	a = m.M
	if F != 0 {
		f = F
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	G = 16
	am = m.G0
	h = am - G
	m.G0 = h
	an = *(*int32)(unsafe.Add(a, uint32(b+G)))
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	T = *(*int64)(unsafe.Add(a, _consts[23]))
	if T != 0 {
		y = T
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, _consts[24]))
	q = aK
p:
	if q == -1 {
		goto q
	}
	ao = 0
	x = q + 1
	t = *(*int64)(unsafe.Add(a, _consts[24]))
	ap = base.B2i32(t == q)
	if t == q {
		goto r
	}
	U = t
s:
	*(*int64)(unsafe.Add(a, _consts[24])) = U
	if ap == 0 {
		q = t
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = x
	y = x
o:
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	if y == aL {
		goto t
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(H)
	if H != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = y
v:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	Fn1703(m, b+8, h+8, 1088096, 1)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if J != 0 {
		goto w
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
w:
	m.G0 = h + 16
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if at == 255 {
		goto x
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b+16)))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, g+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = v
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D + 1
	goto k
A:
	f = l
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto A
B:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1598(m, 0, h+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	U = x
	goto s
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I + 1
	goto v
x:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au == -1 {
		goto C
	}
	av = Fn448(m, l2, k)
	a = m.M
	f = av
	goto a
D:
	f = n
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto D
C:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	K = 16
	ax = m.G0
	i = ax - K
	m.G0 = i
	ay = *(*int32)(unsafe.Add(a, uint32(b+K)))
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	V = *(*int64)(unsafe.Add(a, _consts[23]))
	if V != 0 {
		A = V
		goto E
	}
	aO = *(*int64)(unsafe.Add(a, _consts[24]))
	r = aO
F:
	if r == -1 {
		goto G
	}
	az = 0
	z = r + 1
	u = *(*int64)(unsafe.Add(a, _consts[24]))
	aA = base.B2i32(u == r)
	if u == r {
		goto H
	}
	W = u
I:
	*(*int64)(unsafe.Add(a, _consts[24])) = W
	if aA == 0 {
		r = u
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = z
	A = z
E:
	aP = *(*int64)(unsafe.Add(a, uint32(e)))
	if A == aP {
		goto J
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(L)
	if L != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = A
L:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	Fn1703(m, b+8, i+8, 1088075, 4)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	if O != 0 {
		goto M
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
M:
	m.G0 = i + 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aE == 255 {
		f = 0
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto N
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn1598(m, 0, i+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	W = z
	goto I
J:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N == -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N + 1
	goto L
P:
	f = o
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto P
Q:
	f = j
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aF
	aS = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	goto Q
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, d, G, H, e, b, I, f int32
	var g int64
	h = m.G0
	c = h - 16
	m.G0 = c
	switch l2 + -6 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = m.G0
	e = 32
	b = H - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1085156
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	I = Fn629(m, 1049341, b+16)
	a = m.M
	m.G0 = b + e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	if !(F < f) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w != 105 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if x != 110 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if y != 115 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if z != 116 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if A != 97 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if B != 110 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if C != 99 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if D != 101 {
		goto a
	}
	E = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(E)
	goto b
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i + -101 {
	case 0:
	default:
		goto a
	case 4:
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q != 120 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if r != 112 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if s != 111 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if t != 114 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if u != 116 {
		goto a
	}
	v = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(v)
	goto b
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 109 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 112 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 111 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 114 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 116 {
		goto a
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	goto b
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, d, k, l, n, o, e, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, f, D, g, b, E, F, G, H int32
	var I, h int64
	switch l2 + -3 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	}
b:
	f = 8
	D = m.G0
	g = 32
	b = D - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1085236
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(h)%64) | base.I64_extend_i32_u(b+f)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(h)%64) | base.I64_extend_i32_u(b)
	E = Fn629(m, 1049341, b+16)
	a = m.M
	m.G0 = b + g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	return
a:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	return
h:
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if B^1869641829|(C^29810) == 0 {
		goto h
	}
	goto b
g:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	if I != 7305804385369681513 {
		goto b
	}
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(A)
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if x^1869639017|(y^29810) != 0 {
		goto i
	}
	z = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if u^1936617315|(v^116) != 0 {
		goto b
	}
	w = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if r^1701869940|(s^1717920869) != 0 {
		goto b
	}
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l1 + 4
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if o^1970500449|(p^25965) != 0 {
		goto j
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	goto a
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	c = l1 + 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if (i^25956|(j^102))&65535 == 0 {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		return
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if (k^24950|(l^114))&65535 != 0 {
		goto b
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	goto a
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, d, k, l, n, o, e, p, q, r, s, t, u, f int32
	var v, w, x, y, z, A, B, C, D, E, F, g, b, G, H, I int32
	var J int32
	var K, L, N, O, P, h int64
	switch l2 + -3 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 8:
		goto h
	}
b:
	F = m.G0
	g = 32
	b = F - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1084768
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(h)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(h)%64) | base.I64_extend_i32_u(b)
	G = Fn629(m, 1049341, b+16)
	a = m.M
	m.G0 = b + g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	return
a:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	return
i:
	I = 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
	goto a
h:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1+3)))
	if O^8386114214840984175|(P^7957695015159231077) == 0 {
		goto i
	}
	goto b
g:
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if L^7953754356895346281|(N^116) != 0 {
		goto b
	}
	E = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(E)
	goto a
f:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	if K != 7809649051790304628 {
		goto b
	}
	D = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(D)
	goto a
j:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (A^30066|(B^110))&65535 != 0 {
		goto b
	}
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l1 + 4
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if u^1684959086|(v^29797) != 0 {
		goto k
	}
	w = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	goto a
c:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = l1 + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (o^25956|(p^102))&65535 != 0 {
		goto l
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l1 + 3
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if i^1701999984|(j^1717920869) == 0 {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if k^1701999984|(l^1818326629) != 0 {
		goto b
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	goto a
l:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (r^24950|(s^108))&65535 != 0 {
		goto j
	}
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if x^1769235297|(y^28271) != 0 {
		goto b
	}
	z = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
	goto a
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var d, O, P, e, b, Q, f int32
	var g int64
	h = m.G0
	c = h - 16
	m.G0 = c
	switch l2 + -3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = m.G0
	e = 32
	b = P - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1085392
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	Q = Fn629(m, 1049341, b+16)
	a = m.M
	m.G0 = b + e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	if !(N < f) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 108 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if G != 97 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if H != 109 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if I != 98 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J != 100 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if K != 97 {
		goto a
	}
	L = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(L)
	goto b
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s + -97 {
	case 0:
		goto f
	default:
		goto a
	case 8:
		goto g
	case 11:
		goto h
	case 18:
		goto i
	}
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i + -98 {
	case 0:
	default:
		goto a
	case 12:
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if o != 111 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if p != 111 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if q != 108 {
		goto a
	}
	r = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(r)
	goto b
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 97 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 109 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 101 {
		goto a
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if C != 101 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if D != 116 {
		goto a
	}
	E = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(E)
	goto b
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z != 112 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if A != 112 {
		goto a
	}
	B = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(B)
	goto b
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if w != 116 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if x != 114 {
		goto a
	}
	y = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(y)
	goto b
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 110 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if u != 116 {
		goto a
	}
	v = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(v)
	goto b
}
func Fn625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, H, b, o, p, I, q, i, J, K, r, s, L, t, c, N int32
	var O, u, v, P, w, d, Q, j, R, x, y, S, z, e, T, U int32
	var A, B, V, C, f, W, g int32
	var X, Y, Z, aa, k, ab, ac, D, l, ad, ae, E, af, ag, F, n int64
	var ah, ai, G int64
	h = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < h {
		goto c
	}
	p = 21
d:
	switch p + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	default:
	}
	I = m.G0
	q = 16
	i = I - q
	m.G0 = i
	Fn628(m, i, l1)
	a = m.M
	J = Fn1556(m, i, b+31, 1082920)
	a = m.M
	m.G0 = i + q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	g = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 32
	return
b:
	g = 0
	goto a
l:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < n {
		goto m
	}
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	A = 8
	B = b + A
	V = m.G0
	C = 48
	f = V - C
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 31
	ah = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ai
	G = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(G)%64) | base.I64_extend_i32_u(f+A)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(G)%64) | base.I64_extend_i32_u(f+16)
	W = Fn1553(m, 1049406, f+32)
	a = m.M
	m.G0 = f + C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	g = 1
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < j {
		goto n
	}
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_s(j)
	x = 8
	y = b + x
	S = m.G0
	z = 48
	e = S - z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 31
	af = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	F = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(F)%64) | base.I64_extend_i32_u(e+x)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(F)%64) | base.I64_extend_i32_u(e+16)
	T = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	g = 1
	goto a
j:
	l = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < l {
		goto o
	}
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	u = 8
	v = b + u
	P = m.G0
	w = 48
	d = P - w
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	ad = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ae
	E = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(E)%64) | base.I64_extend_i32_u(d+u)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(E)%64) | base.I64_extend_i32_u(d+16)
	Q = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	g = 1
	goto a
i:
	k = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < k {
		goto p
	}
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	r = 8
	s = b + r
	L = m.G0
	t = 48
	c = L - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1082920
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	ab = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(D)%64) | base.I64_extend_i32_u(c+r)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(D)%64) | base.I64_extend_i32_u(c+16)
	N = Fn1553(m, 1049406, c+32)
	a = m.M
	m.G0 = c + t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	g = 1
	goto a
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	g = h
	goto a
g:
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	g = h
	goto a
f:
	Y = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	g = h
	goto a
e:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	g = h
	goto a
c:
	p = o ^ -2147483648
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(j)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	goto b
}
func Fn628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d int32
	var A, B, C, D, E, F, G, H, I, J, K, L int64
	var N float32
	var O float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < 0 {
		goto b
	}
	c = 21
c:
	switch c {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16, 17:
		d = 8
		goto a
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 21:
		goto v
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	return
v:
	d = 11
	goto a
u:
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	return
t:
	y = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	return
s:
	x = 7
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	return
r:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = L
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	return
q:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = K
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	return
p:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = J
	u = 5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	return
o:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = I
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	return
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	s = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	return
m:
	O = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = O
	q = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	return
l:
	N = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_promote_f32(N)
	p = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	return
k:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	return
j:
	G = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	return
i:
	F = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	return
h:
	E = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	return
g:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	return
f:
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	return
e:
	B = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	return
d:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	return
b:
	c = b ^ -2147483648
	goto c
}
func Fn666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, b, k, r, ah, c, ai, g, aj, l, D, ak, e, E, F, G int32
	var H, s, I, al, n, J, t, u, v, am, an, K, ao, ap, w, L int32
	var N, O, aq, h, P, o, Q, ar, R, S, as, at, au, av, T, x int32
	var aw, U, d, ax, i, ay, p, V, az, f, W, X, Y, Z, y, aa int32
	var aA, q, ab, z, A, B, aB, aC, ac, aD, aE, C, ad, ae, af, aF int32
	var j, aG, aH, aI int32
	var aJ, aK, aL, aM int64
	ag = m.G0
	b = ag - 64
	m.G0 = b
	k = Fn1865(m, 396)
	a = m.M
	if k == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	r = Fn1865(m, 8)
	a = m.M
	if r == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	c = b + 24
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = ai
j:
	if g == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == aj {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 8
	O = g
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq + -1
	h = O
a:
	if h == 0 {
		goto m
	}
	P = h
n:
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	if o&7 != 0 {
		goto o
	}
	Q = o + -8
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ar + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R == 0 {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	Fn268(m, b+56, b+60)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	at = Fn291(m, b+16)
	a = m.M
	Fn664(m, b, at, as, S, o)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if au&1 != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av + 1
b:
	d = b + 24
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = ax
r:
	if i == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i == ay {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i + 8
	af = i
t:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF + -1
	j = af
c:
	if j != 0 {
		P = j
		goto n
	}
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aG != 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, aH)
		a = m.M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	aM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	m.G0 = b + 64
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == l {
		h = l
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = D
	E = ak
f:
	F = e << 3
	G = E + F
	H = G + -4
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if s == 0 {
		goto u
	}
	I = base.I32_ctz(s)
	*(*int32)(unsafe.Add(a, uint32(H))) = s & base.I32_rotl(int32(-2), I)
	al = *(*int32)(unsafe.Add(a, uint32(G+-8)))
	n = al + I<<4
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J == 2 {
		goto v
	}
	switch J {
	default:
	case 1:
		goto w
	}
	O = n + 8
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto d
v:
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(K)+520))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != ap {
		goto x
	}
	Fn404(m, c)
	a = m.M
x:
	w = e + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = L + F
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(N))) = K + 8
	if w == 0 {
		h = l
		goto a
	}
	e = w
	E = L
	goto f
w:
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	am = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	an = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + an<<3
	g = v
	goto j
u:
	t = e + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	if t == 0 {
		h = l
		goto a
	}
	e = t
	goto f
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T&7 != 0 {
		goto b
	}
	x = T + -8
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	U = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	if U != 0 {
		goto b
	}
	Fn244(m, b+60)
	a = m.M
	goto b
e:
	p = 0
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == p {
		j = p
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = V
	W = az
g:
	X = f << 3
	Y = W + X
	Z = Y + -4
	y = *(*int32)(unsafe.Add(a, uint32(Z)))
	if y == 0 {
		goto y
	}
	aa = base.I32_ctz(y)
	*(*int32)(unsafe.Add(a, uint32(Z))) = y & base.I32_rotl(int32(-2), aa)
	aA = *(*int32)(unsafe.Add(a, uint32(Y+-8)))
	q = aA + aa<<4
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if ab == 2 {
		goto z
	}
	switch ab {
	default:
	case 1:
		goto A
	}
	af = q + 8
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto e
z:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)+520))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != aE {
		goto B
	}
	Fn404(m, d)
	a = m.M
B:
	C = f + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = ad + X
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac + 8
	if C == 0 {
		j = p
		goto c
	}
	f = C
	W = ad
	goto g
A:
	A = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	aB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B + aC<<3
	i = B
	goto r
y:
	z = f + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z == 0 {
		j = p
		goto c
	}
	f = z
	goto g
}
func Fn667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, c, d, p, q, g, h, e, i, j, r, s, t, u, k int32
	var f, v, l, n, w int32
	var x int64
	o = m.G0
	b = o - 32
	m.G0 = b
	c = Fn1865(m, 396)
	a = m.M
	if c == 0 {
		Fn1632(m, 396, 4)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+392)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
		d = Fn1865(m, 8)
		a = m.M
		if d == 0 {
			Fn1632(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
			p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			q = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			if g == h {
			} else {
				e = g
				for {
					i = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
					j = 0
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
					Fn268(m, b+24, b+28)
					a = m.M
					r = *(*int32)(unsafe.Add(a, uint32(b)+28))
					s = Fn291(m, b+16)
					a = m.M
					Fn664(m, b, s, r, j, i)
					a = m.M
					t = *(*int32)(unsafe.Add(a, uint32(b)))
					if t&1 != 0 {
						k = *(*int32)(unsafe.Add(a, uint32(b)+4))
						if k&7 != 0 {
						} else {
							f = k + -8
							v = *(*int32)(unsafe.Add(a, uint32(f)))
							l = v + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = l
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
							if l != 0 {
							} else {
								Fn244(m, b+28)
								a = m.M
							}
						}
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(b)+20))
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 1
					}
					n = e + 4
					if n != h {
						e = n
						continue
					}
					break
					break
				}
			}
			if p == 0 {
			} else {
				Fn1868(m, q)
				a = m.M
			}
			w = *(*int32)(unsafe.Add(a, uint32(b)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
			x = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(l0))) = x
			m.G0 = b + 32
			return
		}
	}
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, n, y, z, o, d, A, p, q, B, r, c, C, s int32
	var e, D, t, i, E, u, F, j, k, l, G, v, f, g, H, h int32
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, b, x+(y+-1)&-8+8, l2)
	a = m.M
	o = 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A&o == 0 {
		goto c
	}
	f = d
	g = o
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 16
	return
d:
	H = m.G0
	h = H - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(h+15)
	Fn92(m, 1050220, h, 1088616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = d & 7
	if p != 0 {
		goto f
	}
	q = d + -8
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	r = B + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	s = c + 16
	e = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == e {
		j = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&7 != 0 {
		j = 0
		goto b
	}
	i = t + -8
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	u = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if u != 0 {
		goto g
	}
	Fn244(m, b+12)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = F + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	k = 10
	if p != 0 {
		f = k
		g = e
		goto a
	}
	l = d + -8
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	v = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if v != 0 {
		f = k
		g = e
		goto a
	}
	Fn244(m, b+12)
	a = m.M
	f = k
	g = e
	goto a
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, c, h, C, K, L, i, d, au, av, N, D, aw, n, s, O int32
	var ax, ay, f, az, t, aA, u, k, P, Q, R, S, v, T, aB, U int32
	var E, V, W, X, F, aC, e, Y, Z, j, o, aa, w, x, ab, ac int32
	var G, ad, p, y, z, ae, af, H, l, ag, ah, ai, aj, ak, al, aD int32
	var aE, aF, q, am, g, I, an, A, ao, J, b, aG, aH, aI, aJ, aK int32
	var aL, ap, aq, ar, r, as, aM, aN, aO, aP, B int32
	var aQ, aR, aS int64
	at = m.G0
	c = at - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 2147483647 <= uint32(C) {
		goto k
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C + K
	L = 20
	i = c + L
	d = h + L
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch au&3 + -1 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aQ
b:
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if S != 1 {
		E = C
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if v&7 != 0 {
		E = v
		goto c
	}
	T = v + -8
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aB + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U == 0 {
		goto n
	}
	E = v
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(67))<<32 | base.I64_extend_i32_u(l1+4)
	W = c + 20
	X = 1050240
	F = c + 8
	aC = m.G0
	e = aC - 16
	m.G0 = e
	if F&1 == 0 {
		goto o
	}
	l = int32(uint32(F) >> 1)
d:
	if l != 0 {
		goto p
	}
q:
	aj = 0
	ak = 1
r:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	aD = Fn91(m, e, 1063220, X, F)
	a = m.M
	if aD == al {
		goto s
	}
	Fn131(m, 1063260, 86, e+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aP = m.G0
	B = aP - 16
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(B+15)
	Fn92(m, 1050220, B, 1088740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	goto b
a:
	k = Fn1864(m, 16)
	a = m.M
	if k != 0 {
		goto t
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	aR = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aR
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	D = N ^ 3
	aw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = aw
v:
	if 4294967293 < uint32(n) {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if s == n {
		goto x
	}
	O = s
y:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = O
	if s != n {
		n = s
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = N
	Q = ay
	R = ax
	goto e
w:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto z
	}
	u = 1
	goto a
x:
	O = n + 1
	goto y
z:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = Fn1864(m, f)
	a = m.M
	if t == 0 {
		goto u
	}
	if f == 0 {
		u = t
		goto a
	}
	base.MemoryCopy(m, t, az, f)
	u = t
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	P = k | 3
	Q = u
	R = f
	goto e
A:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = 6
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = Fn1864(m, q)
	a = m.M
	if I != 0 {
		goto B
	}
	Fn27(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn27(m, ai, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = Fn1864(m, l)
	a = m.M
	if ag != 0 {
		aj = l
		ak = ag
		goto r
	}
	ah = l
	ai = 1
	goto f
o:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if Y == 0 {
		goto q
	}
	Z = 0
	j = Y
	o = Z
	aa = X
	w = Z
C:
	x = aa + 1
	if -1 < base.I32_extend8_s(j) {
		goto D
	}
	if j&255 != 128 {
		goto E
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	p = o + ab
	y = x + ab + 2
	z = w
g:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ae != 0 {
		j = ae
		o = p
		aa = y
		w = z
		goto C
	}
	if z&base.B2i32(uint32(p) < 16) != 0 {
		l = 0
		goto d
	}
	af = 0
	H = p << 1
	if H < af {
		ah = H
		ai = af
		goto f
	}
	l = H
	goto d
D:
	ad = j & 255
	p = o + ad
	y = x + ad
	z = w
	goto g
E:
	ac = base.I32_rotr(j&3, int32(8))
	G = 2
	p = o
	y = x + int32(uint32(ac<<5&1073741824|ac<<7)>>29) + int32(uint32(j)>>1)&G + int32(uint32(j)>>(uint(G)%32))&G
	z = base.B2i32(o == 0) | w
	goto g
s:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aE
	aS = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(W))) = aS
	m.G0 = e + 16
	goto A
F:
	if S != 0 {
		goto G
	}
	ap = b
	aq = K
H:
	if aF != 0 {
		Fn1868(m, am)
		a = m.M
	}
	ar = 3
	if V&ar != ar {
		goto h
	}
	r = V & -4
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = as + -1
	if as != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(r+4)))
		Fn1868(m, aN)
		a = m.M
	}
	Fn1868(m, r)
	a = m.M
h:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = c + 32
	return
I:
	an = 0
	if g < an {
		ao = an
		goto i
	}
	if g != 0 {
		goto J
	}
	J = 1
j:
	b = Fn1864(m, 36)
	a = m.M
	if b == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	goto F
B:
	base.MemoryCopy(m, I, int32(1088756), q)
	goto I
L:
	if g == 0 {
		J = A
		goto j
	}
	base.MemoryCopy(m, A, am, g)
	J = A
	goto j
i:
	Fn27(m, ao, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	A = Fn1864(m, g)
	a = m.M
	if A != 0 {
		goto L
	}
	ao = 1
	goto i
K:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG != 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn1868(m, aH)
		a = m.M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aI != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn1868(m, aJ)
		a = m.M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aK != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, aL)
		a = m.M
	}
	Fn1868(m, b)
	a = m.M
	ap = E
	aq = 0
	goto H
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, b, v, w, j, h, k, x, l, y, z, n, A, B, o int32
	var d, C, p, D, q, r, E, s, i, F, t, e, f, G, H, g int32
	u = m.G0
	c = u - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto e
	}
	j = 0
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h&7 != 0 {
		e = h
		f = j
		goto a
	}
	k = h + -8
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = x + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	e = y
	f = j
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = c + 16
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G0
	g = H - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(g+15)
	Fn92(m, 1050220, g, 1088796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, c, z+(A+-1)&-8+8, l2)
	a = m.M
	o = 1
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&o != 0 {
		e = d
		f = o
		goto a
	}
	if d&7 != 0 {
		goto f
	}
	p = d + -8
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = D + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q == 0 {
		goto c
	}
f:
	r = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s&7 != 0 {
		goto b
	}
	i = s + -8
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	t = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if t != 0 {
		goto b
	}
	Fn244(m, c+12)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	e = d
	f = 0
	goto a
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, l, b, ac, ad, ae, n, N, af, O, ag, ah, P, c, Q, d int32
	var R, g, ai, o, z, h, aj, p, A, q, ak, r, s, B, C, S int32
	var al, T, D, E, U, V, f, am, t, F, an, W, ao, ap, aq, ar int32
	var as, at, k, e, X, i, au, u, G, j, av, v, H, w, aw, x int32
	var y, I, J, Y, ax, Z, ay, aa, K, L, az int32
	ab = m.G0
	l = ab - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch ad {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	e = Fn1864(m, 36)
	a = m.M
	if e == 0 {
		goto n
	}
	X = 1
	i = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i == 0 {
		G = X
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = Fn1864(m, i)
	a = m.M
	if u == 0 {
		goto o
	}
	if i == 0 {
		G = u
		goto b
	}
	base.MemoryCopy(m, u, au, i)
	G = u
b:
	j = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if j == 0 {
		H = X
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = Fn1864(m, j)
	a = m.M
	if v == 0 {
		goto p
	}
	if j == 0 {
		H = v
		goto c
	}
	base.MemoryCopy(m, v, av, j)
	H = v
c:
	w = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if w != 0 {
		goto q
	}
	I = 8
d:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	K = e
	L = 1
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = l + 16
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if J&7 != 0 {
		aa = J
		goto r
	}
	Y = J + -8
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ax + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aa = ay
r:
	K = aa
	L = 0
	goto e
m:
	N = 8
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l+N, af+(ag+-1)&-8+N, l2)
	a = m.M
	P = 1
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q != P {
		goto s
	}
	d = Fn1864(m, 36)
	a = m.M
	if d == 0 {
		goto t
	}
	R = 1
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		z = R
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = Fn1864(m, g)
	a = m.M
	if o == 0 {
		goto u
	}
	if g == 0 {
		z = o
		goto g
	}
	base.MemoryCopy(m, o, ai, g)
	z = o
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		A = R
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = Fn1864(m, h)
	a = m.M
	if p == 0 {
		goto v
	}
	if h == 0 {
		A = p
		goto h
	}
	base.MemoryCopy(m, p, aj, h)
	A = p
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q != 0 {
		goto w
	}
	B = 8
i:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	D = P
	E = d
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U == 2 {
		goto x
	}
	V = 16
	f = *(*int32)(unsafe.Add(a, uint32(b+V)))
	am = m.G0
	t = am - V
	m.G0 = t
	if U != 0 {
		goto y
	}
	if f&7 != 0 {
		goto a
	}
	F = f + -8
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	W = an + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	if W != 0 {
		goto a
	}
	Fn244(m, t+12)
	a = m.M
a:
	m.G0 = t + 16
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b+16))) = E
	K = c
	L = Q
	goto e
k:
	ae = m.G0
	n = ae - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(n+15)
	Fn92(m, 1050220, n, 1088812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	C = 0
	if c&7 == C {
		goto z
	}
	D = C
	E = c
	goto j
A:
	Fn27(m, 8, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = q << 3
	s = Fn1864(m, r)
	a = m.M
	if s == 0 {
		goto A
	}
	if r == 0 {
		B = s
		goto i
	}
	base.MemoryCopy(m, s, ak, r)
	B = s
	goto i
z:
	S = c + -8
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	T = al + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T == 0 {
		goto f
	}
	D = C
	E = c
	goto j
y:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn1867(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aq == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn1867(m, ar)
	a = m.M
C:
	as = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if as == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn1867(m, at)
	a = m.M
D:
	Fn1867(m, f)
	a = m.M
	goto a
E:
	Fn27(m, 8, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn27(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	x = w << 3
	y = Fn1864(m, x)
	a = m.M
	if y == 0 {
		goto E
	}
	if x == 0 {
		I = y
		goto d
	}
	base.MemoryCopy(m, y, aw, x)
	I = y
	goto d
}
func Fn695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, c, w, x, i, y, j, k, l, n, o, e, b, p, z int32
	var A, q, r, f, g, B, C, s, D, E, F int32
	var t, u, v int64
	_, _ = y, D
	d = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if d != 0 {
		goto c
	}
	f = 1
	g = 0
a:
	B = 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(B)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	s = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	D = 0
	E = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(E)
	F = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(F)
	return
b:
	Fn1632(m, 80, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	c = Fn1865(m, 80)
	a = m.M
	if c == 0 {
		goto b
	}
	Fn279(m, c+40, h)
	a = m.M
	w = 13
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(w)
	x = 257
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	i = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	y = 0
	j = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(j)
	k = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(k)
	l = 4
	if d == 1 {
		f = l
		g = c
		goto a
	}
	n = d + -1
	o = c
	e = h + 40
d:
	b = Fn1865(m, 80)
	a = m.M
	if b == 0 {
		goto b
	}
	p = 40
	Fn279(m, b+p, e)
	a = m.M
	z = 13
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(z)
	A = 260
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(A)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	q = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(k)
	r = n + -1
	if r != 0 {
		n = r
		o = b
		e = e + p
		goto d
	}
	f = l
	g = b
	goto a
}
func Fn696(m *base.Module, l0 int32) {
	a := m.M
	var F, c, G, n, o, e, H, b, p, I, J, q, r, f, g, h int32
	var s, t, i, u, v, j, w, x, y, z, K, A, k, L, B, C int32
	var N, l, O, D, E, d int64
	F = m.G0
	c = F - 16
	m.G0 = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if G == 0 {
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
		if n == 0 {
		} else {
			o = 3
			if n&o != o {
			} else {
				e = l0 + 32
				*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16843009
				H = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int64)(unsafe.Add(a, uint32(e))) = 72340172838076673
				b = H ^ 3
				p = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + -1
				if p != 0 {
				} else {
					I = *(*int32)(unsafe.Add(a, uint32(b)))
					if I == 0 {
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(b+4)))
						Fn1868(m, J)
						a = m.M
					}
					Fn1868(m, b)
					a = m.M
				}
			}
		}
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(q)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if r == q {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			N = *(*int64)(unsafe.Add(a, uint32(f)))
			g = f
			h = f + 8
			s = r
			l = (N ^ -1) & -9187201950435737472
			for {
				if l != 0 {
					j = g
					w = h
					d = l
				} else {
					t = g
					i = h
					for {
						u = i + 8
						v = t + -160
						O = *(*int64)(unsafe.Add(a, uint32(i)))
						D = -9187201950435737472
						E = O & D
						if E == D {
							t = v
							i = u
							continue
						}
						break
						break
					}
					j = v
					w = u
					d = E ^ -9187201950435737472
				}
				x = 0
				y = j + (x-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*20
				z = y + -8
				K = *(*int32)(unsafe.Add(a, uint32(z)))
				if K == x {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(y+-4)))
					if A&7 != 0 {
					} else {
						k = A + -8
						L = *(*int32)(unsafe.Add(a, uint32(k)))
						B = L + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = B
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
						if B != 0 {
						} else {
							Fn244(m, c+12)
							a = m.M
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(z))) = 0
				C = s + -1
				if C != 0 {
					g = j
					h = w
					s = C
					l = (d + -1) & d
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = c + 16
	return
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, t, u, v, w, x, y, d, J, z, i, j, e, k, l int32
	var f, g, A, K, n, h, B, L, c, o, C, p, D, N, E, q int32
	var r, O, P, Q, R, S, T, F, s, G, H, U int32
	var V int64
	I = m.G0
	b = I - 16
	m.G0 = b
	if l1 == l2 {
		goto f
	}
	t = l1 + 4
	u = l2 - t
	if u != -4 {
		goto g
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if t == l2 {
		goto c
	}
	k = l2 - l1 + -8
	l = 1
	f = 4
	g = j
	A = e
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	if l != g {
		F = g
		s = A
		goto d
	}
	n = 4
	h = b + n
	B = int32(uint32(k)>>2) + 1
	L = m.G0
	c = L - 16
	m.G0 = c
	o = B + g
	if uint32(B) <= uint32(o) {
		goto i
	}
	C = 0
	Fn27(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	goto a
g:
	v = int32(uint32(u) >> 2)
	w = 3
	if uint32(w) < uint32(v) {
		goto j
	}
	x = w
k:
	y = x + 1
	d = y << 2
	if 2147483644 < uint32(d) {
		i = 0
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto l
	}
	j = 0
	e = 4
	goto b
e:
	if i == 0 {
		goto m
	}
	Fn34(m, i, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = v
	goto k
l:
	z = Fn1865(m, d)
	a = m.M
	if z != 0 {
		j = y
		e = z
		goto b
	}
	i = 4
	goto e
m:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(s+f))) = K
	G = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = f + 4
	if l1+H != l2 {
		k = k + -4
		l = G
		f = H
		g = F
		A = s
		goto h
	}
	goto c
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = T
	s = S
	goto d
i:
	p = 4
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = D << 1
	if uint32(o) < uint32(E) {
		goto o
	}
	q = o
p:
	if uint32(q) < uint32(p) {
		goto q
	}
	r = q
r:
	Fn433(m, c+p, D, N, r, n, n)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != 1 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, P, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	q = E
	goto p
q:
	r = p
	goto r
s:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	m.G0 = c + 16
	goto n
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, D, b, E, o, j, p, f, q, F, r, e, G, s, H, I int32
	var t, J, u, k, c, g, h, v, w, K, l, n, L, x, d, N int32
	var y, z, A, B, C, O, P, Q, R, S int64
	i = 0
	D = m.G0
	b = D - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if o == i {
		goto d
	}
	j = E + 12
	p = o << 4
h:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f&7 != 0 {
		goto i
	}
	q = f + -8
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = F + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto j
	}
i:
	e = b + 48
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	switch G {
	default:
	case 1:
		goto k
	case 2:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 5 {
		k = t
		goto f
	}
l:
	Fn748(m, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	switch J {
	default:
	case 1:
		goto a
	case 2:
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) < 6 {
		k = u
		goto f
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	d = Fn1865(m, 56)
	a = m.M
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = S
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 96
	return
b:
	x = p + -16
	if x != 0 {
		j = j + 16
		p = x
		goto h
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = f
	L = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = L + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	n = l
	goto c
n:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn749(m, b+52, f)
	a = m.M
	goto b
a:
	c = Fn746(m, b+52)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+260))
	h = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if h != 0 {
		goto o
	}
	if g == 64 {
		goto n
	}
o:
	if h == g {
		goto p
	}
	if g != 64 {
		n = g
		goto c
	}
	if h == 64 {
		l = 0
		goto g
	}
	v = h << 2
	w = 256 - v
	if w == 0 {
		goto q
	}
	base.MemoryCopy(m, c, c+v, w)
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+256))
	l = 64 - K
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(e+k<<2)+12)) = f
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if I != 64 {
		goto a
	}
	goto l
p:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	n = 0
	goto c
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, c, G, q, e, H, I, r, o, J, g, j, s, K, L int32
	var d, N, k, O, l, f, t, u, v, p, P, Q, R, n, w, h int32
	var x, S, T, U, y, V, z, W, X, A, Y, Z, aa, B, ab, i int32
	var C, ac, ad, D, ae, E int32
	var af, ag, ah int64
	F = m.G0
	b = F - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != 0 {
		goto g
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	e = b + 20
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch H&3 + q {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if P == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if Q != 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
a:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U + 1
	y = 8
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)+8))
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	m.T0[X].(func(*base.Module, int32, int32, int32))(m, b+y, V+(W+-1)&-8+y, l2)
	a = m.M
	A = l1 + 12
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	B = 3
	if aa&B != B {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 16843009
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 72340172838076673
	i = ab ^ 3
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C + -1
	if C != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac != 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn1868(m, ad)
		a = m.M
	}
	Fn1868(m, i)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ae + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto j
	}
	Fn367(m, A)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	m.G0 = b + 32
	return
d:
	w = 3
	if p&w != w {
		goto a
	}
	h = p & -4
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x + -1
	if x != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(h+4)))
		Fn1868(m, T)
		a = m.M
	}
	Fn1868(m, h)
	a = m.M
	goto a
g:
	R = m.G0
	n = R - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(n+15)
	Fn92(m, 1050220, n, 1088724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	goto c
b:
	f = Fn1864(m, 16)
	a = m.M
	if f != 0 {
		goto k
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn27(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = r ^ 3
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = J
m:
	if 4294967293 < uint32(g) {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if j == g {
		goto o
	}
	s = j
p:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	if j != g {
		g = j
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = r
	u = L
	v = K
	goto f
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto q
	}
	l = 1
	goto b
o:
	s = g + 1
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn1864(m, d)
	a = m.M
	if k == 0 {
		goto l
	}
	if d == 0 {
		l = k
		goto b
	}
	base.MemoryCopy(m, k, N, d)
	l = k
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	t = f | 3
	u = l
	v = d
	goto f
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, D, b, E, o, j, p, f, q, F, r, e, G, s, H, I int32
	var t, J, u, k, c, g, h, v, w, K, l, n, L, x, d, N int32
	var y, z, A, B, C, O, P, Q, R, S int64
	i = 0
	D = m.G0
	b = D - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if o == i {
		goto d
	}
	j = E + 12
	p = o << 4
h:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f&7 != 0 {
		goto i
	}
	q = f + -8
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = F + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto j
	}
i:
	e = b + 48
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	switch G {
	default:
	case 1:
		goto k
	case 2:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 5 {
		k = t
		goto f
	}
l:
	Fn748(m, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	switch J {
	default:
	case 1:
		goto a
	case 2:
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) < 6 {
		k = u
		goto f
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	d = Fn1865(m, 56)
	a = m.M
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = S
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 96
	return
b:
	x = p + -16
	if x != 0 {
		j = j + 16
		p = x
		goto h
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = f
	L = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = L + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	n = l
	goto c
n:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn749(m, b+52, f)
	a = m.M
	goto b
a:
	c = Fn746(m, b+52)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+260))
	h = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if h != 0 {
		goto o
	}
	if g == 64 {
		goto n
	}
o:
	if h == g {
		goto p
	}
	if g != 64 {
		n = g
		goto c
	}
	if h == 64 {
		l = 0
		goto g
	}
	v = h << 2
	w = 256 - v
	if w == 0 {
		goto q
	}
	base.MemoryCopy(m, c, c+v, w)
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+256))
	l = 64 - K
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(e+k<<2)+12)) = f
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if I != 64 {
		goto a
	}
	goto l
p:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	n = 0
	goto c
}
func Fn746(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, c, b, J, K, e, f, s, t, u, j, k, l, v, L, w int32
	var x, n, o, N, y, O, g, d, z, p, q, A, B, r, P, C int32
	var D, Q, E, h, F, R, G, S, i, H int32
	I = m.G0
	c = I - 528
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 1 {
		goto e
	}
	H = b
f:
	m.G0 = c + 528
	return H + 8
g:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	H = i
	goto f
e:
	h = Fn1865(m, 272)
	a = m.M
	if h == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	F = 8
	base.MemoryCopy(m, h+F, b+F, int32(264))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	G = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + G
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + G
	i = h
	goto a
d:
	e = Fn1865(m, 272)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	f = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = f
	s = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(s) <= uint32(f) {
		goto j
	}
	t = f << 2
	u = f
	j = c + 264 + t
	k = t + b + 8
k:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&7 != 0 {
		goto l
	}
	v = l + -8
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	w = L + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w == 0 {
		goto h
	}
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	x = 4
	n = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = n
	if s != n {
		u = n
		j = j + x
		k = k + x
		goto k
	}
j:
	o = 264
	base.MemoryCopy(m, c, c+o, o)
	base.MemoryCopy(m, e+8, c, o)
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	y = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		i = e
		goto a
	}
	O = m.G0
	g = O - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+268))
	p = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if z == p {
		goto m
	}
	q = d + p<<2 + 8
	A = z - p
n:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&7 != 0 {
		goto b
	}
	r = B + -8
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	C = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	if C != 0 {
		goto b
	}
	Fn244(m, g+12)
	a = m.M
b:
	D = A + -1
	if D != 0 {
		q = q + 4
		A = D
		goto n
	}
m:
	if d == -1 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	if E != 0 {
		goto c
	}
	Fn1867(m, d)
	a = m.M
c:
	m.G0 = g + 16
	i = e
	goto a
}
func Fn748(m *base.Module, l0 int32) {
	a := m.M
	var i, K, d, L, x, y, l, j, b, N, z, O, P, e, f, g int32
	var h, A, B, Q, C, D, R, k, c, E, n, o, F, G, p, S int32
	var H, I, T, J, q, r, s, t, u, v, w int32
	i = 0
	K = m.G0
	d = K - 272
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch L {
	default:
	case 1:
		goto e
	case 2:
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = y
	l = y << 2
	if l == x {
		goto f
	}
	base.MemoryCopy(m, d+8, l0+12, l)
f:
	j = Fn1865(m, 272)
	a = m.M
	if j != 0 {
		goto g
	}
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 272
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto b
l:
	B = P - O
	*(*int64)(unsafe.Add(a, uint32(h)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	C = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = 2
	if C != 0 {
		q = b
		r = e
		s = D
		t = B
		u = f
		v = g
		w = h
		goto a
	}
	R = m.G0
	k = R - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+268))
	n = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if E == n {
		goto m
	}
	o = c + n<<2 + 8
	F = E - n
n:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G&7 != 0 {
		goto c
	}
	p = G + -8
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	H = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	if H != 0 {
		goto c
	}
	Fn244(m, k+12)
	a = m.M
c:
	I = F + -1
	if I != 0 {
		o = o + 4
		F = I
		goto n
	}
m:
	if c == -1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = T + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	if J != 0 {
		goto d
	}
	Fn1867(m, c)
	a = m.M
d:
	m.G0 = k + 16
	q = b
	r = e
	s = D
	t = B
	u = f
	v = g
	w = h
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	A = 8
	base.MemoryCopy(m, j+A, d+A, int32(264))
	q = l
	r = j
	s = 1
	t = i
	u = i
	v = i
	w = i
	goto a
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	z = N + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+264))
	P = *(*int32)(unsafe.Add(a, uint32(b)+268))
	e = Fn1865(m, 272)
	a = m.M
	if e == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	f = Fn1865(m, 20)
	a = m.M
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	g = Fn1865(m, 272)
	a = m.M
	if g == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	h = Fn1865(m, 272)
	a = m.M
	if h != 0 {
		goto l
	}
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, O, P, i, Q, R, j, y, z, q, S, d, b, T, U, g int32
	var h, A, B, C, r, s, t, D, V, E, F, u, v, W, G, k int32
	var H, X, I, Y, l, J, c, n, o, Z, e, aa, K, L, ab, ac int32
	var N, f, w, x, ad int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(p)+264))
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+268))
	if P != 64 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	Q = *(*int32)(unsafe.Add(a, uint32(i)+264))
	R = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if Q == R {
		goto a
	}
	j = Fn1865(m, 272)
	a = m.M
	if j == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(j)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	Fn750(m, l0, 1, i)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == -1 {
		goto f
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + z
	q = l0 + 16
	S = m.G0
	d = S - 528
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != z {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U != 1 {
		goto h
	}
	J = b
i:
	m.G0 = d + 528
	c = J + 8
	n = *(*int32)(unsafe.Add(a, uint32(c)+260))
	o = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if o != 0 {
		goto j
	}
	if n == 64 {
		goto k
	}
j:
	if o == n {
		goto l
	}
	if n != 64 {
		x = n
		goto c
	}
	if o != 64 {
		goto m
	}
	w = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = w
	x = w
c:
	*(*int32)(unsafe.Add(a, uint32(c+x<<2))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = ad + 1
	return
e:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G0
	N = 16
	f = ac - N
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(f))) = 1093012
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(N)<<32 | base.I64_extend_i32_u(f)
	Fn92(m, 1050220, f+8, 1094044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn34(m, 4, 272)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	J = l
	goto i
h:
	k = Fn1864(m, 272)
	a = m.M
	if k == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	H = 8
	base.MemoryCopy(m, k+H, b+H, int32(264))
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	I = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + I
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + I
	l = k
	goto b
g:
	g = Fn1864(m, 272)
	a = m.M
	if g == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	h = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(A) <= uint32(h) {
		goto q
	}
	B = h << 2
	C = h
	r = d + 264 + B
	s = B + b + 8
r:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&7 != 0 {
		goto s
	}
	D = t + -8
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	E = V + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto d
	}
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	F = 4
	u = C + 1
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = u
	if A != u {
		C = u
		r = r + F
		s = s + F
		goto r
	}
q:
	v = 264
	base.MemoryCopy(m, d, d+v, v)
	base.MemoryCopy(m, g+8, d, v)
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	G = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		l = g
		goto b
	}
	Fn245(m, q)
	a = m.M
	l = g
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	x = 0
	goto c
m:
	K = o << 2
	L = 256 - K
	if L == 0 {
		goto t
	}
	base.MemoryCopy(m, c, c+K, L)
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+256))
	w = 64 - ab
	goto n
k:
	Z = m.G0
	e = Z - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1092716
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn755(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, G, H, d, g, h, I, i, r, J, e, K, L, s, N int32
	var j, O, t, u, v, k, P, w, l, n, o, Q, x, c, p, y int32
	var R, z, A, S, B, C, T, D, U, E, f, F int32
	var V int64
	q = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 1 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H != 1 {
		goto i
	}
	F = b
j:
	return F + 8
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	F = f
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	x = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		f = d
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - base.B2i32(p != 0) {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	if c == -1 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = U + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if E != 0 {
		goto e
	}
	Fn1867(m, c)
	a = m.M
e:
	f = d
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	w = P + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w == 0 {
		goto b
	}
	l = u
	n = v
	o = k
	goto d
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	t = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	if t == 0 {
		goto b
	}
	u = r
	v = j
	goto f
n:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = Fn1865(m, 20)
	a = m.M
	if e == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	s = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + s
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + s
	f = e
	goto c
h:
	d = Fn1865(m, 20)
	a = m.M
	if d == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch g - base.B2i32(g != 0) {
	default:
	case 1:
		goto p
	case 2:
		l = 3
		n = q
		o = q
		goto d
	}
	r = 1
	if g&r != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 0
	v = J
	goto f
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	i = I + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i == 0 {
		goto b
	}
	l = 2
	n = h
	o = i
	goto d
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	D = T + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto a
	}
	Fn245(m, c+12)
	a = m.M
	goto a
k:
	if p == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	z = R + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto g
	}
	Fn250(m, c+12)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	B = S + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto a
	}
	Fn327(m, c+16)
	a = m.M
	goto a
}
func Fn775(m *base.Module, l0 int32) {
	a := m.M
	var u, d, v, i, j, k, b, w, l, x, e, c, f, n, y, o int32
	var z, p, A, q, g, B, r int32
	var C, s, D, t, E, F, h int64
	u = m.G0
	d = u - 16
	m.G0 = d
	v = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if v == 1 {
		k = 1136436
		goto e
	}
	i = 0
	j = Fn1496(m, 1136436, i)
	a = m.M
	if j == i {
		goto f
	}
	k = j
e:
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	l = w + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	c = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(f) < 63 {
		goto h
	}
	if f != 63 {
		goto i
	}
	n = b + 272
	C = int64(*(*uint32)(unsafe.Add(a, uint32(b)+260)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if s < 1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if y < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s + -256
	Fn635(m, n, c)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	D = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	h = D<<32 | C
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6738671342737314685
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	q = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if g == -1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = B + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	if r != 0 {
		goto a
	}
	Fn1867(m, g)
	a = m.M
a:
	m.G0 = d + 16
	return
f:
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(526))<<32 | base.I64_extend_i32_u(e+15)
	Fn92(m, 1049856, e, 1108260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = 2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f + p
	F = *(*int64)(unsafe.Add(a, uint32(c+f<<(uint(p)%32))))
	h = F
	goto c
i:
	o = b + 272
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if t < 1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if z < 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t + -256
	Fn635(m, o, c)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 2
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	h = E
	goto c
b:
	Fn1500(m, n, c, 0)
	a = m.M
	goto j
d:
	Fn1500(m, o, c, 0)
	a = m.M
	goto k
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, b, z, o, A, s, E, c, B, p, C, F, G, H, d, f int32
	var t, I, u, h, J, j, K, v, k, L, q, N, e, g, w, i int32
	var O, l, P, x, n, Q, r, y int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE int64
	D = m.G0
	b = D - 96
	m.G0 = b
	z = 31
	o = int32(uint32(l1)>>(uint(l4)%32)) & z
	A = int32(uint32(l3)>>(uint(l4)%32)) & z
	if o != A {
		goto c
	}
	if 26 < uint32(l4) {
		goto d
	}
	s = l4 + 5
	E = m.G0
	c = E - 96
	m.G0 = c
	B = 31
	p = int32(uint32(l1)>>(uint(s)%32)) & B
	C = int32(uint32(l3)>>(uint(s)%32)) & B
	if p != C {
		goto e
	}
	if 26 < uint32(s) {
		goto f
	}
	F = Fn803(m, l0, l1, l2, l3, l4+10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 92
	G = Fn288(m, c+8)
	a = m.M
	u = G
a:
	m.G0 = c + 96
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	h = b + 8
	J = m.G0
	j = J - 1168
	m.G0 = j
	K = *(*int32)(unsafe.Add(a, uint32(h)+36))
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	if 32 <= uint32(v) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+1164)) = int32(1) << (uint(v) % 32)
	k = j + 12 + v*36
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = L
	ah = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ak
	q = Fn1864(m, 1164)
	a = m.M
	if q == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	base.MemoryCopy(m, q+8, j+12, int32(1156))
	m.G0 = j + 1168
	y = q
b:
	m.G0 = b + 96
	return y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	e = Fn1865(m, 64)
	a = m.M
	if e == 0 {
		goto i
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aA
	g = Fn1865(m, 24)
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l1
	w = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	i = b + 8
	O = m.G0
	l = O - 1168
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, uint32(i)+36))
	x = *(*int32)(unsafe.Add(a, uint32(P)))
	if 32 <= uint32(x) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+1164)) = int32(1) << (uint(x) % 32)
	n = l + 12 + x*36
	Q = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aE
	r = Fn1864(m, 1164)
	a = m.M
	if r == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	base.MemoryCopy(m, r+8, l+12, int32(1156))
	m.G0 = l + 1168
	y = r
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	N = Fn284(m, b+8)
	a = m.M
	y = N
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = p
	d = Fn1864(m, 64)
	a = m.M
	if d == 0 {
		goto m
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ag
	f = Fn1864(m, 24)
	a = m.M
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	t = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 92
	I = Fn288(m, c+8)
	a = m.M
	u = I
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l3
	H = Fn284(m, c+8)
	a = m.M
	u = H
	goto a
n:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn34(m, 4, 64)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn34(m, 4, 1164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn92(m, 1092956, 81, 1092996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 64, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn34(m, 4, 1164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn92(m, 1092956, 81, 1092996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, b, l, av, C, c, d, n, aw, D, i, j, f, r, E, ax int32
	var ay, az, aA, o, aB, F, G, H, s, t, u, v, I, J, aC, p int32
	var aD, aE, aF, aG, aH, K, aI, aJ, aK, L, aL, N, w, aM, O, x int32
	var aN, P, Q, R, S, T, U, V, q, W, X, Y, k, aO, aP, aQ int32
	var Z, aR, aa, aS, ab, g, y, z, ac, aT, ad, aU, ae, aV, aW, aX int32
	var aY, af, aZ, A, B, ag, a0, ah, a1, ai, a2, h, aj, a3, ak, al int32
	var a4, am, an, a5, ao, ap, a6, aq, ar, a7, as, a8, e, a9 int32
	var at int64
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&7 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if int32(1)<<(uint(av)%32)&144 == 0 {
		goto e
	}
	C = 8
	c = b + C
	d = l + C
	n = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aw {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = d
	H = l + 20
	s = aA
j:
	R = G
	S = n
	T = H
	U = 0
	V = s
	q = s
	W = n
	X = n
	Y = n
k:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(aO) <= uint32(k) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(aQ) <= uint32(k) {
		goto c
	}
	Z = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Z
	y = aR + k<<2
m:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z&7 != 0 {
		ae = z
		goto n
	}
	ac = z + -8
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aT + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = aU
n:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(aV) <= uint32(g) {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aW != 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(aX) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = aY + g<<2
p:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B&7 != 0 {
		ai = B
		goto q
	}
	ag = B + -8
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = a1
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 == 0 {
		goto g
	}
	h = b + 8
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto r
	}
	Fn245(m, h)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto s
	}
	Fn245(m, b+12)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto t
	}
	Fn338(m, b+16)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto u
	}
	Fn245(m, b+20)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto g
	}
	Fn245(m, b+24)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 80
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn80(m, 1070412, 43, 1095644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn80(m, 1070412, 43, 1095628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+76)
	a8 = m.G0
	e = a8 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1048681
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+264))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+268))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+264))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+268))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	K = aH + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	L = aK + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	O = aM + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	if O == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	P = aN + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	if P == 0 {
		goto a
	}
	Q = aE - aD + (aG - aF)
	R = x
	S = p + Q
	T = i
	U = j
	V = f
	q = aJ
	W = w
	X = Q
	Y = aI
	goto k
v:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+264))
	v = 2
	I = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if I == u {
		goto w
	}
	J = t + u<<(uint(v)%32) + I<<(uint(v)%32) + (u^-1)<<(uint(v)%32) + 8
x:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	p = aC
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+268))
	F = *(*int32)(unsafe.Add(a, uint32(o)+264))
	G = o
	H = o + F<<2 + 8
	s = aB - F
	goto j
i:
	D = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch r - base.B2i32(r != D) {
	default:
	case 1:
		goto y
	case 2:
		p = D
		goto b
	}
	if r&1 != 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = az
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(E)+268))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+264))
	p = ax - ay
	goto b
w:
	J = 1092152
	goto x
l:
	aa = Fn411(m, b+8, k)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ab = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if aa == 0 {
		goto c
	}
	g = ab
	y = aa
	goto m
o:
	af = Fn411(m, b+8, g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ + 1
	if af == 0 {
		goto d
	}
	A = af
	goto p
}
func Fn814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, o, p, t, d, b, q, u, v, w, k, l, n int32
	var r, s, x, e, f, c, y int32
	var z int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+264))
	j = 2
	o = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if o == i {
		goto c
	}
	p = h + i<<(uint(j)%32) + o<<(uint(j)%32) + (i^-1)<<(uint(j)%32) + 8
d:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Fn1865(m, 272)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	e = d
	f = 1
a:
	c = Fn1865(m, 784)
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+776)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+264))
	n = 2
	r = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if r == l {
		goto h
	}
	s = k + l<<(uint(n)%32) + r<<(uint(n)%32) + (l^-1)<<(uint(n)%32) + 8
i:
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	e = x
	f = b
	goto a
e:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = 0
	switch g - base.B2i32(g != b) {
	default:
	case 1:
		goto j
	case 2:
		e = b
		f = b
		goto a
	}
	if g&1 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = w
	f = b
	goto a
c:
	p = 1092152
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(q)+268))
	v = *(*int32)(unsafe.Add(a, uint32(q)+264))
	e = u - v
	f = b
	goto a
h:
	s = 1092152
	goto i
f:
	Fn1632(m, 784, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, h, e, n, w, f, i, o, p, q, x, j, r, s, t int32
	var y, z, g, A, c, B, C, d, D, k, l, u, E, F int32
	var G, H int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= uint32(v) {
		goto c
	}
	b = Fn818(m, l0+8)
	a = m.M
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+772))
	e = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if e != 0 {
		goto e
	}
	if h == 64 {
		goto f
	}
e:
	if e == h {
		goto g
	}
	if h != 64 {
		l = h
		goto a
	}
	if e == 64 {
		k = 0
		goto h
	}
	n = (64 - e) * 12
	if n == 0 {
		goto i
	}
	base.MemoryCopy(m, b, b+e*12, n)
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+768))
	k = 64 - w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = k
	l = k
a:
	u = b + l*12
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = E
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(u))) = H
	F = *(*int32)(unsafe.Add(a, uint32(b)+772))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = F + 1
	return
j:
	C = m.G0
	d = C - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1092520
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1092564
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1092716
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G0
	g = z - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1094168
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1094108
	Fn1601(m, g+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+772))
	i = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if i != 0 {
		goto k
	}
	if f == 64 {
		goto j
	}
k:
	if i == f {
		j = 64
		goto b
	}
	if i != 0 {
		r = i
		goto l
	}
	o = 64
	p = o - f
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = p
	if f == 0 {
		j = o
		goto b
	}
	q = f * 12
	if q == 0 {
		goto m
	}
	base.MemoryCopy(m, b+p*12, b, q)
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+768))
	j = x
b:
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = 64
	r = j
l:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = s
	t = b + s*12
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(t))) = G
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	l = 0
	goto a
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, k, l, d, b, G, c, H, n, o, I, p, J, q, r, K int32
	var s, L, t, u, N, v, O, w, x, y, e, z, f, P, Q, A int32
	var B, C, D, h, i, R, S, j, E, T, F, U int32
	g = int32(uint32(l2) >> 2)
	k = 3
	l = g & k
	if uint32(g+-1) < uint32(k) {
		x = 0
		goto b
	}
	d = 0
c:
	b = l0 + d
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l1 + d
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	n = 4
	o = c + n
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = b + n
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	q = 8
	r = b + q
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + q
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	t = 12
	u = c + t
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	v = b + t
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	w = d + 16
	if l2&-16 != w {
		d = w
		goto c
	}
	if l == 0 {
		goto d
	}
	x = g & 1073741820
b:
	y = x << 2
	e = l0 + y
	z = l
	f = l1 + y
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	A = 4
	B = z + -1
	if B != 0 {
		e = e + A
		z = B
		f = f + A
		goto e
	}
d:
	C = l2 & 3
	if C == 0 {
		goto a
	}
	D = l2 & 60
	h = l1 + D
	i = l0 + D
	if C != 1 {
		goto f
	}
	j = 0
g:
	E = i + j
	T = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = h + j
	U = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(T)
a:
	return
f:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	if l2&1 == 0 {
		goto a
	}
	j = 2
	goto g
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, d, q, r, s, E, g, t, h, F, u, G, H, o, I int32
	var v, e, J, K, i, j, k, w, L, x, y, N, z, A, B, p int32
	var O, f, C, P, Q, R, l, S, c, T, U, n int32
	D = m.G0
	b = D - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2147483647 <= uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q + 1
	Fn735(m, b+8, d+16)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E + -1
	g = 0
	t = 10
	if r == g {
		i = t
		j = g
		goto a
	}
	h = s
e:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(h+4)))
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, b, F+(G+-1)&-8+8, l1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&1 == 0 {
		goto f
	}
	i = o
	j = 1
a:
	k = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(k)+32))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	x = L + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	Fn285(m, b+40)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(k)+36))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	z = N + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto h
	}
	Fn250(m, b+44)
	a = m.M
h:
	Fn361(m, k)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if A == 0 {
		goto b
	}
	B = 3
	if A&B != B {
		goto b
	}
	p = b + 52
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16843009
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = 72340172838076673
	f = O ^ 3
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C + -1
	if C != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1867(m, Q)
	a = m.M
i:
	Fn1867(m, f)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 64
	return
j:
	U = m.G0
	n = U - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(n+15)
	Fn92(m, 1050220, n, 1089480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1095548
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G0
	l = R - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(l+15)
	Fn92(m, 1050220, l, 1089464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	Fn740(m, e+16, b+8)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K + 1
	i = 2
	j = g
	goto a
f:
	if o&7 != 2 {
		goto k
	}
	if uint32(o) <= 7 {
		goto c
	}
	v = h + 8
	if v == s+r<<3 {
		i = t
		j = g
		goto a
	}
	h = v
	goto e
	goto c
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, h, g, x, n, y, z, o, i, A, B, p, C, D, E int32
	var F, G, c, q, H, r, I, J, K, L, j, k, s, N, d, O int32
	var e, P, l, Q, f int32
	var t, u, v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, b+24, x+(y+-1)&-8+8, l1)
	a = m.M
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A&o != 0 {
		j = i
		k = o
		goto a
	}
	if i&7 != 2 {
		goto c
	}
	if 7 < uint32(i) {
		goto d
	}
	if uint32(h) <= 2 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, b+16, B+(C+-1)&-8+8, l1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = E
	k = F
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.G0 = b + 32
	return
f:
	l = 1
	Q = m.G0
	f = Q - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	v = base.I64_extend_i32_u(l) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = v | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = v | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1089528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G0
	e = O - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1095548
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 0
	N = m.G0
	d = N - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	u = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1089496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h == 1 {
		goto f
	}
	q = 8
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, b+q, H+(I+-1)&-8+q, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
	k = L
	goto a
e:
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	t = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1089512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, c, k, w, e, x, l, R, y, z, A, i, S, b, j, B int32
	var n, T, U, C, D, o, E, F, V, W, X, Y, G, p, Z, H int32
	var I, aa, f, ab, J, g, h, q, r, d, s, K, L, t, ac, N int32
	var O, P, u, v int32
	var ad, ae int64
	Q = m.G0
	c = Q - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = k << 2
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == 0 {
		goto c
	}
	l = 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(e+l)))
	y = R & 7
	if uint32(y) < 3 {
		goto f
	}
	switch y + -3 {
	default:
	case 1:
		goto g
	}
	J = 1089906
h:
	g = 6
	h = 34
	q = Fn1864(m, g)
	a = m.M
	if q != 0 {
		goto i
	}
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = c + 32
	return
g:
	J = 1089940
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	A = c + 4
	i = c + 16
	S = m.G0
	b = S - 32
	m.G0 = b
	j = Fn1864(m, 396)
	a = m.M
	if j == 0 {
		goto k
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(j)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	n = Fn1864(m, 8)
	a = m.M
	if n == B {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C == D {
		goto m
	}
	o = C
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	Fn268(m, b+24, b+28)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = Fn291(m, b+16)
	a = m.M
	Fn664(m, b, W, V, F, E)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&1 != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 1
b:
	I = o + 4
	if I != D {
		o = I
		goto n
	}
m:
	if T == 0 {
		goto p
	}
	Fn1867(m, U)
	a = m.M
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aa
	ad = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(A))) = ad
	m.G0 = b + 32
	f = Fn1865(m, 56)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	ae = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ae
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ab
	u = 0
	v = f + 8
	goto a
f:
	z = l + 4
	if w != z {
		l = z
		goto e
	}
	goto c
l:
	Fn34(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn34(m, 4, 396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G&7 != 0 {
		goto b
	}
	p = G + -8
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	H = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if H != 0 {
		goto b
	}
	Fn244(m, b+28)
	a = m.M
	goto b
q:
	s = e
	K = k
r:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L&7 != 0 {
		goto d
	}
	t = L + -8
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	N = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if N != 0 {
		goto d
	}
	Fn244(m, c+16)
	a = m.M
d:
	O = K + -1
	if O != 0 {
		s = s + 4
		K = O
		goto r
	}
	P = 1
	if x == 0 {
		u = P
		v = d
		goto a
	}
	Fn1868(m, e)
	a = m.M
	u = P
	v = d
	goto a
s:
	r = Fn1864(m, h)
	a = m.M
	if r != 0 {
		goto t
	}
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.MemoryCopy(m, q, int32(1089900), g)
	goto s
u:
	d = Fn1864(m, 36)
	a = m.M
	if d == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto q
t:
	base.MemoryCopy(m, r, J, h)
	goto u
v:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, c, s, t, P, g, h, u, i, v, j, w, x, Q, b, k int32
	var R, y, f, S, T, U, z, V, A, W, B, d, l, n, C, X int32
	var D, Y, E, Z, aa, ab, ac, F, ad, o, p, G, ae, H, af, I int32
	var ag, ah, ai, q, aj, J, ak, K, r, al, L, N, e, am int32
	var an int64
	O = m.G0
	c = O - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = Fn1865(m, 524)
	a = m.M
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	h = Fn1865(m, 8)
	a = m.M
	if h == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	if s == u {
		goto i
	}
	i = t
	v = s << 2
j:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	w = c + 16
	x = c + 40
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if k&7 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if int32(1)<<(uint(R)%32)&144 == 0 {
		goto e
	}
	y = 8
	Fn615(m, b+y, k+y)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(S) <= uint32(f) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(U) <= uint32(f) {
		goto a
	}
	z = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = z
	l = V + f<<2
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n&7 != 0 {
		E = n
		goto m
	}
	C = n + -8
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	D = X + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	E = Y
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(Z) <= uint32(d) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(ab) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = ac + d<<2
o:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p&7 != 0 {
		I = p
		goto p
	}
	G = p + -8
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ae + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	I = af
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == 0 {
		goto q
	}
	Fn243(m, b+8)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w))) = E
	m.G0 = b + 80
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&7 != 0 {
		goto f
	}
	q = j + -8
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	J = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if J != 0 {
		goto f
	}
	Fn244(m, c+44)
	a = m.M
f:
	Fn405(m, c+8, c+28, ai, ah)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K&7 != 0 {
		goto d
	}
	r = K + -8
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	L = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if L != 0 {
		goto d
	}
	Fn244(m, c+44)
	a = m.M
d:
	N = v + -4
	if N != 0 {
		i = i + 4
		v = N
		goto j
	}
i:
	if P != 0 {
		Fn1868(m, t)
		a = m.M
	}
	e = Fn1865(m, 56)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 6
		*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
		an = *(*int64)(unsafe.Add(a, uint32(c)+28))
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = an
		am = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 8
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		m.G0 = c + 48
		return
	}
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn125(m, 1095644)
	a = m.M
	goto b
a:
	Fn125(m, 1095628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+76)
	Fn92(m, 1048681, b+8, 1095580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = Fn411(m, b+8, f)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = W + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if A == 0 {
		goto a
	}
	d = B
	l = A
	goto l
n:
	F = Fn411(m, b+8, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 1
	if F == 0 {
		goto c
	}
	o = F
	goto o
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, g, q, k, r, P, Q, x, h, b, R, S, y, s, T, l int32
	var n, z, U, V, c, W, o, X, p, j, A, B, C, t, D, Y int32
	var E, Z, F, i, aa, u, G, H, v, ab, I, J, ac, d, ad, K int32
	var ae, e, w, af, f int32
	var ag, ah, ai, L, N int64
	O = m.G0
	g = O - 16
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r&7 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P != 2 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = 4
	h = g + x
	b = r + x
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch R&3 + -1 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ag
c:
	if q == 1 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t&7 != 0 {
		F = t
		goto j
	}
	D = t + -8
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	E = Y + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = Z
j:
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 9
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	ai = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ai
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa
	u = k
	G = q
m:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H&7 != 0 {
		goto d
	}
	v = H + -8
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	if I != 0 {
		goto d
	}
	Fn244(m, g+4)
	a = m.M
d:
	J = G + -1
	if J != 0 {
		u = u + 4
		G = J
		goto m
	}
	if Q != 0 {
		Fn1868(m, k)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = g + 16
	return
l:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = 1
	af = m.G0
	f = af - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	N = base.I64_extend_i32_u(w) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1090244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = 0
	ae = m.G0
	e = ae - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	L = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = L | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095516
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095532
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	goto c
a:
	j = Fn1864(m, 16)
	a = m.M
	if j != 0 {
		goto n
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn27(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ah
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	s = y ^ 3
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	l = T
p:
	if 4294967293 < uint32(l) {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if n == l {
		goto r
	}
	z = n
s:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	if n != l {
		l = n
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = y
	B = V
	C = U
	goto e
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto t
	}
	p = 1
	goto a
r:
	z = l + 1
	goto s
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Fn1864(m, c)
	a = m.M
	if o == 0 {
		goto o
	}
	if c == 0 {
		p = o
		goto a
	}
	base.MemoryCopy(m, o, W, c)
	p = o
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	A = j | 3
	B = p
	C = c
	goto e
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, l, x, f, g, y, z, c, A, B, n, C, D, E, F int32
	var G, e, h, i, o, p, j, H, q, r, s, I, d int32
	var t, J, k, u, v int64
	w = m.G0
	b = w - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	switch g & 7 {
	default:
	case 1:
		goto f
	case 2, 3, 4:
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	switch y {
	default:
	case 1:
		goto g
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if t != int64(-9223372036854775807-1) {
		k = t
		goto b
	}
g:
	Fn812(m, b+16, f)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = b + 29
	C = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	F = 2 - E
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(F)
	G = Fn768(m, b)
	a = m.M
	h = G
c:
	i = f
	o = l
h:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p&7 != 0 {
		goto d
	}
	j = p + -8
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	q = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if q != 0 {
		goto d
	}
	Fn244(m, b+16)
	a = m.M
d:
	r = o + -1
	if r != 0 {
		i = i + 4
		o = r
		goto h
	}
	if x != 0 {
		Fn1868(m, f)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 32
	return
e:
	s = 0
	I = m.G0
	d = I - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	v = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1091252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = 0 - k
	if uint64(k+268435455) < 536870912 {
		goto j
	}
	e = Fn1865(m, 56)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	h = e + 8
	goto c
f:
	k = base.I64_extend_i32_s(g >> 3)
	goto b
a:
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1095456
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = base.I32_wrap_i64(u)<<3 | 1
	goto c
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, c, p, X, i, q, Y, j, Z, aa, d, ab, ac, y, z, e int32
	var ad, b, A, ae, B, af, ag, ah, r, C, s, ai, D, aj, ak, al int32
	var t, E, u, F, am, G, an, ao, H, I, ap, J, l, n, aq, ar int32
	var v, K, L, w, as, N, O, P, at, f, au, Q, av, g, x, aw int32
	var h int32
	var ax, R, o, S, k, T, U, V int64
	W = m.G0
	c = W - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q&7 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if int32(1)<<(uint(Y)%32)&144 == 0 {
		goto b
	}
	if p == 1 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch j & 7 {
	default:
	case 1:
		goto k
	case 2, 3, 4:
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	switch Z {
	default:
	case 1:
		goto l
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(j)+8))
	o = ax
d:
	y = 8
	z = c + y
	e = q + y
	S = o + -1
	if o <= S {
		goto m
	}
	k = S
n:
	ad = m.G0
	b = ad - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	if k < 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	switch A {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = ae
f:
	if uint64(base.I64_extend_i32_u(r)) <= uint64(k) {
		goto e
	}
	C = base.I32_wrap_i64(k)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	s = Fn825(m, e, C)
	a = m.M
	if s != 0 {
		goto q
	}
	switch A {
	default:
	case 1:
		goto r
	case 2:
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = ai
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	T = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T | base.I64_extend_i32_u(b+28)
	Fn92(m, 1049475, b+32, 1097340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = 1
	aw = m.G0
	h = aw - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	V = base.I64_extend_i32_u(x) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = V | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1091412)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Q = 0
	av = m.G0
	g = av - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	U = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = U | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = U | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1091396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = 20
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(c+P)
	at = m.G0
	f = at - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1048681
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ac != 0 {
		goto t
	}
	R = int64(-9223372036854775807 - 1)
u:
	o = R
	goto d
c:
	aa = m.G0
	d = aa - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095456
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = base.I64_extend_i32_s(j >> 3)
	goto d
t:
	R = 9223372036854775807
	goto u
m:
	k = int64(-9223372036854775807 - 1)
	goto n
v:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = i
	K = p
w:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L&7 != 0 {
		goto h
	}
	w = L + -8
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	N = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	if N != 0 {
		goto h
	}
	Fn244(m, c+24)
	a = m.M
h:
	O = K + -1
	if O != 0 {
		v = v + 4
		K = O
		goto w
	}
	if X != 0 {
		Fn1868(m, i)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	m.G0 = c + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	m.G0 = b + 48
	goto v
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(81))<<32 | base.I64_extend_i32_u(b+8)
	Fn38(m, b+32, 1060825, b+16)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = Fn677(m, 1091556, 6, I, ap)
	a = m.M
	if ao == 0 {
		l = J
		n = H
		goto a
	}
	Fn1867(m, I)
	a = m.M
	l = J
	n = H
	goto a
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = ah
	goto f
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(B)+268))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+264))
	r = af - ag
	goto f
q:
	E = 0
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u&7 != 0 {
		l = u
		n = E
		goto a
	}
	F = u + -8
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	G = am + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	l = an
	n = E
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = al
	goto g
r:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(D)+268))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+264))
	t = aj - ak
	goto g
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, c, o, V, j, p, W, k, X, Y, d, Z, aa, x, y, e int32
	var ab, b, z, ac, A, ad, ae, af, q, B, r, ag, C, ah, ai, aj int32
	var s, D, t, E, ak, F, al, am, G, H, an, I, l, n, ao, ap int32
	var u, J, K, v, aq, L, N, O, ar, f, as, P, at, g, w, au int32
	var h int32
	var av, Q, i, R, S, T int64
	U = m.G0
	c = U - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p&7 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if int32(1)<<(uint(W)%32)&144 == 0 {
		goto b
	}
	if o == 1 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch k & 7 {
	default:
	case 1:
		goto k
	case 2, 3, 4:
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	switch X {
	default:
	case 1:
		goto l
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	i = av
d:
	x = 8
	y = c + x
	e = p + x
	ab = m.G0
	b = ab - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	if i < 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	switch z {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = ac
f:
	if uint64(base.I64_extend_i32_u(q)) <= uint64(i) {
		goto e
	}
	B = base.I32_wrap_i64(i)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	r = Fn825(m, e, B)
	a = m.M
	if r != 0 {
		goto o
	}
	switch z {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = ag
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	R = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R | base.I64_extend_i32_u(b+28)
	Fn92(m, 1049475, b+32, 1097340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = 1
	au = m.G0
	h = au - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	T = base.I64_extend_i32_u(w) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = T | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = T | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1091476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = 0
	at = m.G0
	g = at - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	S = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = S | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1091460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = 20
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(c+O)
	ar = m.G0
	f = ar - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1048681
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aa != 0 {
		goto r
	}
	Q = int64(-9223372036854775807 - 1)
s:
	i = Q
	goto d
c:
	Y = m.G0
	d = Y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095456
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = base.I64_extend_i32_s(k >> 3)
	goto d
r:
	Q = 9223372036854775807
	goto s
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = j
	J = o
u:
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K&7 != 0 {
		goto h
	}
	v = K + -8
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	L = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	if L != 0 {
		goto h
	}
	Fn244(m, c+24)
	a = m.M
h:
	N = J + -1
	if N != 0 {
		u = u + 4
		J = N
		goto u
	}
	if V != 0 {
		Fn1868(m, j)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	m.G0 = c + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	m.G0 = b + 48
	goto t
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(81))<<32 | base.I64_extend_i32_u(b+8)
	Fn38(m, b+32, 1060825, b+16)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = Fn677(m, 1091556, 6, H, an)
	a = m.M
	if am == 0 {
		l = I
		n = G
		goto a
	}
	Fn1867(m, H)
	a = m.M
	l = I
	n = G
	goto a
n:
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	q = af
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+268))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+264))
	q = ad - ae
	goto f
o:
	D = 0
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t&7 != 0 {
		l = t
		n = D
		goto a
	}
	E = t + -8
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ak + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	l = al
	n = D
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	s = aj
	goto g
p:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(C)+268))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+264))
	s = ah - ai
	goto g
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, t, D, h, j, E, i, k, l, u, F, v, G, f, g int32
	var n, o, b, p, q, r, w, x, s, H, y, z, I, d, J, A int32
	var K, e int32
	var B int64
	C = m.G0
	c = C - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j&7 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if int32(1)<<(uint(E)%32)&144 == 0 {
		goto a
	}
	i = 0
	k = Fn825(m, j+8, i)
	a = m.M
	if k == i {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&7 != 0 {
		p = i
		q = l
		goto b
	}
	u = l + -8
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	v = F + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	p = i
	q = G
b:
	r = h
	w = t
g:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if x&7 != 0 {
		goto c
	}
	s = x + -8
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	y = H + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	if y != 0 {
		goto c
	}
	Fn244(m, c+8)
	a = m.M
c:
	z = w + -1
	if z != 0 {
		r = r + 4
		w = z
		goto g
	}
	if D != 0 {
		Fn1868(m, h)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = c + 16
	return
d:
	A = 0
	K = m.G0
	e = K - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	B = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1091564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(c+4)
	I = m.G0
	d = I - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1048681
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 6
	g = 30
	n = Fn1864(m, f)
	a = m.M
	if n != 0 {
		goto h
	}
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = 1
	q = b
	goto b
j:
	o = Fn1864(m, g)
	a = m.M
	if o != 0 {
		goto k
	}
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.MemoryCopy(m, n, int32(1089560), f)
	goto j
l:
	b = Fn1864(m, 36)
	a = m.M
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto i
k:
	base.MemoryCopy(m, o, int32(1091580), g)
	goto l
m:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, u, H, n, as, at, h, I, v, J, K, w, au, L, N int32
	var O, P, Q, x, av, d, R, S, g, j, T, o, p, U, V, y int32
	var W, k, q, r, X, Y, z, i, Z, aa, ab, ac, ad, ae, aw, ax int32
	var ay, l, af, e, A, ag, s, ah, B, c, t, C, ai, aj, D, az int32
	var ak, al, am, an, ao, E, F, ap, aA, f int32
	var G, aB, aq int64
	ar = m.G0
	b = ar - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn252(m, b+8, n)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = at
a:
	C = n
	ai = u
l:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj&7 != 0 {
		goto b
	}
	D = aj + -8
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	if ak != 0 {
		goto b
	}
	Fn244(m, b+8)
	a = m.M
b:
	al = ai + -1
	if al != 0 {
		C = C + 4
		ai = al
		goto l
	}
	am = 1
	if H == 0 {
		E = am
		F = t
		goto c
	}
	an = am
	ao = t
m:
	Fn1868(m, n)
	a = m.M
	E = an
	F = ao
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 32
	return
n:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ap = 0
	aA = m.G0
	f = aA - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	aq = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aq | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1091796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	if G < 0 {
		goto o
	}
	h = Fn1865(m, 56)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = G + -1
	I = h + 8
	v = n
	J = u
p:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if K&7 != 0 {
		goto d
	}
	w = K + -8
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	L = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if L != 0 {
		goto d
	}
	Fn244(m, b+8)
	a = m.M
d:
	N = J + -1
	if N != 0 {
		v = v + 4
		J = N
		goto p
	}
	O = 0
	if H != 0 {
		an = O
		ao = I
		goto m
	}
	E = O
	F = I
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b)
	P = b + 8
	Q = 1059566
	x = b + 24
	av = m.G0
	d = av - 16
	m.G0 = d
	if x&1 == 0 {
		goto q
	}
	i = int32(uint32(x) >> 1)
e:
	if i != 0 {
		goto r
	}
s:
	ac = 0
	ad = 1
t:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	aw = Fn91(m, d, 1063220, Q, x)
	a = m.M
	if aw == ae {
		goto u
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = 6
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = Fn1864(m, l)
	a = m.M
	if A != 0 {
		goto w
	}
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn27(m, ab, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = Fn1864(m, i)
	a = m.M
	if Z != 0 {
		ac = i
		ad = Z
		goto t
	}
	aa = i
	ab = 1
	goto f
q:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if R == 0 {
		goto s
	}
	S = 0
	g = R
	j = S
	T = Q
	o = S
x:
	p = T + 1
	if -1 < base.I32_extend8_s(g) {
		goto y
	}
	if g&255 != 128 {
		goto z
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	k = j + U
	q = p + U + 2
	r = o
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if X != 0 {
		g = X
		j = k
		T = q
		o = r
		goto x
	}
	if r&base.B2i32(uint32(k) < 16) != 0 {
		i = 0
		goto e
	}
	Y = 0
	z = k << 1
	if z < Y {
		aa = z
		ab = Y
		goto f
	}
	i = z
	goto e
y:
	W = g & 255
	k = j + W
	q = p + W
	r = o
	goto g
z:
	V = base.I32_rotr(g&3, int32(8))
	y = 2
	k = j
	q = p + int32(uint32(V<<5&1073741824|V<<7)>>29) + int32(uint32(g)>>1)&y + int32(uint32(g)>>(uint(y)%32))&y
	r = base.B2i32(j == 0) | o
	goto g
u:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(P))) = aB
	m.G0 = d + 16
	goto v
A:
	if ay == 0 {
		t = c
		goto a
	}
	Fn1868(m, af)
	a = m.M
	t = c
	goto a
B:
	ag = 0
	if e < ag {
		ah = ag
		goto h
	}
	if e != 0 {
		goto C
	}
	B = 1
i:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto A
w:
	base.MemoryCopy(m, A, int32(1088664), l)
	goto B
E:
	if e == 0 {
		B = s
		goto i
	}
	base.MemoryCopy(m, s, af, e)
	B = s
	goto i
h:
	Fn27(m, ah, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	s = Fn1864(m, e)
	a = m.M
	if s != 0 {
		goto E
	}
	ah = 1
	goto h
D:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, c, r, n, s, U, t, V, W, A, i, b, X, Y, B, u int32
	var Z, k, o, C, aa, ab, d, ac, p, ad, q, j, D, E, F, ae int32
	var v, w, G, af, H, ag, I, ah, J, ai, l, K, aj, ak, x, L int32
	var N, y, al, O, P, am, e, an, Q, ao, f, ap, g, aq, z, ar int32
	var h int32
	var as, at, R, S int64
	T = m.G0
	c = T - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s&7 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if U != 5 {
		goto b
	}
	if r == 1 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if t&7 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if V != 2 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = 4
	i = c + A
	b = t + A
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch X&3 + -1 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i))) = as
d:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	v = Fn265(m, ae, c+4)
	a = m.M
	if v == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w&7 != 0 {
		I = w
		goto m
	}
	G = w + -8
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	H = af + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ag
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	J = 3
	if ah&J != J {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = ai ^ 3
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K + -1
	if K != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn1868(m, ak)
		a = m.M
	}
	Fn1868(m, l)
	a = m.M
e:
	x = n
	L = r
o:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N&7 != 0 {
		goto f
	}
	y = N + -8
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	O = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	if O != 0 {
		goto f
	}
	Fn244(m, c+4)
	a = m.M
f:
	P = L + -1
	if P != 0 {
		x = x + 4
		L = P
		goto o
	}
	if W != 0 {
		Fn1868(m, n)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = c + 16
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn80(m, 1070412, 43, 1091844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = 1
	ar = m.G0
	h = ar - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	S = base.I64_extend_i32_u(z) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = S | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = S | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1091828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = m.G0
	g = ap - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1095516
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1095532
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = 0
	ao = m.G0
	f = ao - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	R = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = R | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1091812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = m.G0
	e = am - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1095424
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095440
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	goto d
a:
	j = Fn1864(m, 16)
	a = m.M
	if j != 0 {
		goto p
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn27(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i))) = at
	goto d
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	u = B ^ 3
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = Z
r:
	if 4294967293 < uint32(k) {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if o == k {
		goto t
	}
	C = o
u:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	if o != k {
		k = o
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = B
	E = ab
	F = aa
	goto g
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto v
	}
	q = 1
	goto a
t:
	C = k + 1
	goto u
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = Fn1864(m, d)
	a = m.M
	if p == 0 {
		goto q
	}
	if d == 0 {
		q = p
		goto a
	}
	base.MemoryCopy(m, p, ac, d)
	q = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	D = j | 3
	E = q
	F = d
	goto g
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, f, p, H, c, g, I, d, q, e, J, K, h, r, s int32
	var i, L, t, u, v, j, w, k, x, y, l, N, z, A, B, C int32
	var D, n, o int32
	var E, F int64
	G = m.G0
	b = G - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch f {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn810(m, b+8, e, e+4)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	h = e
	r = f
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s&7 != 0 {
		goto a
	}
	i = s + -8
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if t != 0 {
		goto a
	}
	Fn244(m, b+8)
	a = m.M
a:
	u = r + -1
	if u != 0 {
		h = h + 4
		r = u
		goto g
	}
	v = (K<<3 | 2) & 250
	j = 0
	if q == j {
		n = j
		o = v
		goto b
	}
	C = j
	D = v
h:
	Fn1868(m, e)
	a = m.M
	n = C
	o = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 16
	return
e:
	g = 1
	I = m.G0
	d = I - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	F = base.I64_extend_i32_u(g) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1091956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	E = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1091940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = e
	x = f
i:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y&7 != 0 {
		goto c
	}
	l = y + -8
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	z = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if z != 0 {
		goto c
	}
	Fn244(m, b+8)
	a = m.M
c:
	A = x + -1
	if A != 0 {
		k = k + 4
		x = A
		goto i
	}
	B = 1
	if q == 0 {
		n = B
		o = w
		goto b
	}
	C = B
	D = w
	goto h
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, f, p, H, c, g, I, d, q, e, J, K, h, r, s int32
	var i, L, t, u, v, j, w, k, x, y, l, N, z, A, B, C int32
	var D, n, o int32
	var E, F int64
	G = m.G0
	b = G - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch f {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn811(m, b+8, e, e+4)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	h = e
	r = f
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s&7 != 0 {
		goto a
	}
	i = s + -8
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if t != 0 {
		goto a
	}
	Fn244(m, b+8)
	a = m.M
a:
	u = r + -1
	if u != 0 {
		h = h + 4
		r = u
		goto g
	}
	v = (K<<3 | 2) & 250
	j = 0
	if q == j {
		n = j
		o = v
		goto b
	}
	C = j
	D = v
h:
	Fn1868(m, e)
	a = m.M
	n = C
	o = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 16
	return
e:
	g = 1
	I = m.G0
	d = I - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	F = base.I64_extend_i32_u(g) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1090468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	E = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1090452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = e
	x = f
i:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y&7 != 0 {
		goto c
	}
	l = y + -8
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	z = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if z != 0 {
		goto c
	}
	Fn244(m, b+8)
	a = m.M
c:
	A = x + -1
	if A != 0 {
		k = k + 4
		x = A
		goto i
	}
	B = 1
	if q == 0 {
		n = B
		o = w
		goto b
	}
	C = B
	D = w
	goto h
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, c, r, l, g, O, P, Q, s, h, R, t, u, v, i, S int32
	var b, j, w, n, x, T, y, z, k, A, U, B, C, V, W, X int32
	var Y, D, o, Z, E, F, aa, ab, ac, f, ad, p, G, H, q, ae int32
	var I, J, af, d, ag, K, ah, e int32
	var ai, aj, ak, al, am, L int64
	N = m.G0
	c = N - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g&7 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O != 6 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = Fn1865(m, 56)
	a = m.M
	if h == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+520))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	t = 8
	*(*int32)(unsafe.Add(a, uint32(h))) = s + t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 7
	v = c + t
	i = c + 20
	S = m.G0
	b = S - 64
	m.G0 = b
	j = Fn1864(m, 396)
	a = m.M
	if j == u {
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(j)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	n = Fn1864(m, 8)
	a = m.M
	if n == w {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	T = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	ai = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	y = Fn313(m, b+24)
	a = m.M
	if y == x {
		goto i
	}
	z = y
j:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	if k&7 != 0 {
		goto k
	}
	A = k + -8
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	B = U + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B == 0 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	Fn268(m, b+56, b+60)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	W = Fn291(m, b+16)
	a = m.M
	Fn664(m, b, W, V, C, k)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&1 != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 1
a:
	F = Fn313(m, b+24)
	a = m.M
	if F != 0 {
		z = F
		goto j
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1867(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	al = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(v))) = al
	m.G0 = b + 64
	f = Fn1865(m, 56)
	a = m.M
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = am
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	p = l
	G = r
o:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H&7 != 0 {
		goto d
	}
	q = H + -8
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	I = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	if I != 0 {
		goto d
	}
	Fn244(m, c+20)
	a = m.M
d:
	J = G + -1
	if J != 0 {
		p = p + 4
		G = J
		goto o
	}
	if P != 0 {
		Fn1868(m, l)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = c + 48
	return
e:
	K = 0
	ah = m.G0
	e = ah - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	L = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = L | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095488
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095500
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn34(m, 4, 8)
	a = m.M
	goto c
g:
	Fn34(m, 4, 396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D&7 != 0 {
		goto a
	}
	o = D + -8
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	E = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if E != 0 {
		goto a
	}
	Fn244(m, b+60)
	a = m.M
	goto a
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, f, g, B, d, h, n, C, o, D, p, i, q, E, r, F int32
	var s, e, j, t, u, k, G, v, w, x, H, b, l, I, c int32
	var y, z int64
	A = m.G0
	f = A - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h&7 != 0 {
		p = h
		goto d
	}
	n = h + -8
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	p = D
d:
	if g == 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&7 != 0 {
		s = i
		goto f
	}
	q = i + -8
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	r = E + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = F
f:
	e = Fn1865(m, 56)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	j = d
	t = g
h:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u&7 != 0 {
		goto b
	}
	k = u + -8
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	v = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	if v != 0 {
		goto b
	}
	Fn244(m, f+12)
	a = m.M
b:
	w = t + -1
	if w != 0 {
		j = j + 4
		t = w
		goto h
	}
	if B != 0 {
		Fn1868(m, d)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = f + 16
	return
g:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = 1
	I = m.G0
	c = I - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	z = base.I64_extend_i32_u(l) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1091056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+12)
	Fn92(m, 1048832, b+16, 1091040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, e, i, h, s, t, j, u, v, k, K, w, x, y, z, A int32
	var L, c, f, g, l, n, b, o, B, C, p, N, D, E, F, G int32
	var H, q, r, O, d, P int32
	var I int64
	J = m.G0
	e = J - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s&7 != 2 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(s) < 8 {
		goto g
	}
	j = h
	u = i
h:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v&7 != 0 {
		goto a
	}
	k = v + -8
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	w = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if w != 0 {
		goto a
	}
	Fn244(m, e+12)
	a = m.M
a:
	x = u + -1
	if x != 0 {
		j = j + 4
		u = x
		goto h
	}
	y = 0
	z = 10
	if t != 0 {
		G = y
		H = z
		goto b
	}
	q = y
	r = z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = e + 16
	return
f:
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095548
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1868(m, h)
	a = m.M
	q = G
	r = H
	goto c
g:
	f = 6
	g = 16
	l = Fn1864(m, f)
	a = m.M
	if l != 0 {
		goto i
	}
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	I = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1089976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = h
	B = i
k:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C&7 != 0 {
		goto d
	}
	p = C + -8
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	D = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	if D != 0 {
		goto d
	}
	Fn244(m, e+8)
	a = m.M
d:
	E = B + -1
	if E != 0 {
		o = o + 4
		B = E
		goto k
	}
	F = 1
	if t == 0 {
		q = F
		r = b
		goto c
	}
	G = F
	H = b
	goto b
l:
	n = Fn1864(m, g)
	a = m.M
	if n != 0 {
		goto m
	}
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.MemoryCopy(m, l, int32(1089796), f)
	goto l
n:
	b = Fn1864(m, 36)
	a = m.M
	if b == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto j
m:
	base.MemoryCopy(m, n, int32(1089992), g)
	goto n
o:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, n, i, ac, ad, E, ae, d, t, af, j, c, ag, ah, F int32
	var u, ai, o, p, G, aj, ak, e, al, q, am, r, l, H, I, J int32
	var v, K, an, L, ao, N, ap, w, aq, s, ar, k, x, O, as, P int32
	var y, at, au, av, aw, ax, z, ay, A, Q, az, R, aA, S, B, T int32
	var U, C, aB, V, W, aC, f, aD, X, aE, g, D, aF, h int32
	var Y, aG, aH, aI, aJ, Z, aa int64
	ab = m.G0
	b = ab - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if 2 < uint32(ad) {
		goto i
	}
	if 1 < uint32(n) {
		goto b
	}
	E = 1
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	Y = base.I64_extend_i32_u(E) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1090104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	D = 1
	aF = m.G0
	h = aF - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	aa = base.I64_extend_i32_u(D) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1090088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = 0
	aE = m.G0
	g = aE - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	Z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Z | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Z | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1090072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G0
	f = aC - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095516
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095532
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A&7 != 0 {
		S = A
		goto l
	}
	Q = A + -8
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = az + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = aA
l:
	B = i
	T = n
m:
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U&7 != 0 {
		goto e
	}
	C = U + -8
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	V = aB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if V != 0 {
		goto e
	}
	Fn244(m, b+20)
	a = m.M
e:
	W = T + -1
	if W != 0 {
		B = B + 4
		T = W
		goto m
	}
	if ac != 0 {
		Fn1868(m, i)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 32
	return
i:
	if n == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t&7 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if af != 2 {
		goto d
	}
	j = b + 20
	c = t + 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ag&3 + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
f:
	if n == 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v&7 != 0 {
		N = v
		goto p
	}
	K = v + -8
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = ao
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	aI = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if w != aq {
		goto g
	}
	s = l1 + 32
	ar = m.G0
	k = ar - 16
	m.G0 = k
	x = 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	P = O << 1
	if uint32(x) < uint32(P) {
		goto q
	}
	y = x
r:
	Fn433(m, k+x, O, as, y, 4, 16)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at != 1 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, au, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	goto f
a:
	l = Fn1864(m, 16)
	a = m.M
	if l != 0 {
		goto t
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn27(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aH
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	u = F ^ 3
	ai = *(*int32)(unsafe.Add(a, uint32(u)+12))
	o = ai
v:
	if 4294967293 < uint32(o) {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if p == o {
		goto x
	}
	G = p
y:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	if p != o {
		o = p
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = F
	I = ak
	J = aj
	goto h
w:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto z
	}
	r = 1
	goto a
x:
	G = o + 1
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = Fn1864(m, e)
	a = m.M
	if q == 0 {
		goto u
	}
	if e == 0 {
		r = q
		goto a
	}
	base.MemoryCopy(m, q, al, e)
	r = q
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	H = l | 3
	I = r
	J = e
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = w + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = ax + w<<4
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = aJ
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	goto b
q:
	y = P
	goto r
s:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aw
	m.G0 = k + 16
	goto g
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var ai, b, C, aj, D, ak, al, am, t, E, u, an, F, ao, ap, aq int32
	var v, G, H, ar, e, I, w, J, as, K, at, L, N, O, x, au int32
	var d, P, Q, g, i, R, l, n, S, T, y, U, j, o, p, V int32
	var W, z, h, X, Y, Z, aa, ab, ac, av, aw, ax, ad, k, ae, f int32
	var A, af, q, ag, B, c, r, s int32
	var ah, ay int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l2
	if l2 < 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch C {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = aj
c:
	if uint64(base.I64_extend_i32_u(t)) <= uint64(l2) {
		goto b
	}
	E = base.I32_wrap_i64(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	u = Fn825(m, l1, E)
	a = m.M
	if u != 0 {
		goto l
	}
	switch C {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = an
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	G = 1
	ah = base.I64_extend_i32_u(G) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah | base.I64_extend_i32_u(b+28)
	H = 32
	ar = m.G0
	e = ar - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1049475
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1097340
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 48
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(81))<<32 | base.I64_extend_i32_u(b+8)
	L = b + 32
	N = 1060825
	O = 16
	x = b + O
	au = m.G0
	d = au - O
	m.G0 = d
	if x&1 == 0 {
		goto o
	}
	h = int32(uint32(x) >> 1)
e:
	if h != 0 {
		goto p
	}
q:
	aa = 0
	ab = 1
r:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	av = Fn91(m, d, 1063220, N, x)
	a = m.M
	if av == ac {
		goto s
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = am
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+268))
	al = *(*int32)(unsafe.Add(a, uint32(D)+264))
	t = ak - al
	goto c
l:
	I = 0
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	if w&7 != 0 {
		r = w
		s = I
		goto a
	}
	J = w + -8
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	K = as + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	r = at
	s = I
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = aq
	goto d
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+268))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+264))
	v = ao - ap
	goto d
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = 1
	k = 6
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = Fn1864(m, k)
	a = m.M
	if A != 0 {
		goto v
	}
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn27(m, Z, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = Fn1864(m, h)
	a = m.M
	if X != 0 {
		aa = h
		ab = X
		goto r
	}
	Y = h
	Z = 1
	goto f
o:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if P == 0 {
		goto q
	}
	Q = 0
	g = P
	i = Q
	R = N
	l = Q
w:
	n = R + 1
	if -1 < base.I32_extend8_s(g) {
		goto x
	}
	if g&255 != 128 {
		goto y
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	j = i + S
	o = n + S + 2
	p = l
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if V != 0 {
		g = V
		i = j
		R = o
		l = p
		goto w
	}
	if p&base.B2i32(uint32(j) < 16) != 0 {
		h = 0
		goto e
	}
	W = 0
	z = j << 1
	if z < W {
		Y = z
		Z = W
		goto f
	}
	h = z
	goto e
x:
	U = g & 255
	j = i + U
	o = n + U
	p = l
	goto g
y:
	T = base.I32_rotr(g&3, int32(8))
	y = 2
	j = i
	o = n + int32(uint32(T<<5&1073741824|T<<7)>>29) + int32(uint32(g)>>1)&y + int32(uint32(g)>>(uint(y)%32))&y
	p = base.B2i32(i == 0) | l
	goto g
s:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aw
	ay = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(L))) = ay
	m.G0 = d + 16
	goto u
z:
	if ax == 0 {
		r = c
		s = ad
		goto a
	}
	Fn1868(m, ae)
	a = m.M
	r = c
	s = ad
	goto a
A:
	af = 0
	if f < af {
		ag = af
		goto h
	}
	if f != 0 {
		goto B
	}
	B = 1
i:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto z
v:
	base.MemoryCopy(m, A, int32(1091556), k)
	goto A
D:
	if f == 0 {
		B = q
		goto i
	}
	base.MemoryCopy(m, q, ae, f)
	B = q
	goto i
h:
	Fn27(m, ag, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	q = Fn1864(m, f)
	a = m.M
	if q != 0 {
		goto D
	}
	ag = 1
	goto h
C:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, i, d, j, e, p, q, f, r, s, t, u, v int32
	var w, g, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1088720, 4)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069010, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn935(m, b+12, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = t
	l = v
d:
	C = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 1069009, 1)
	a = m.M
	c = C
a:
	m.G0 = b + 48
	return c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 1092444, 4)
	a = m.M
	c = G
	goto a
c:
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069011, 2)
	a = m.M
	if w != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	x = Fn935(m, b+12, b+32)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1069007, 2)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, B, C, f, D, g, T, U, i, V, W, d, j, E, X int32
	var k, F, Y, l, Z, n, G, aa, o, ab, p, ac, ad, ae, af, q int32
	var H, h, ag, e, r, I, ah, s, J, ai, t, aj, u, K, ak, v int32
	var al, w, am, an, ao, ap, L, N, aq, ar, as, at, au, c int32
	var av, aw, x, O, ax, y, P, ay, az, z, Q, aA, A, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int64)(unsafe.Add(a, uint32(B)))
	if av != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 8
	C = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(D)+12))
	T = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 1088720, 4)
	a = m.M
	if T != 0 {
		c = C
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if U&128 != 0 {
		goto e
	}
	i = 1
	V = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 1069010, i)
	a = m.M
	if V != 0 {
		c = i
		goto a
	}
	W = m.G0
	d = W - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto f
	}
	if E&67108864 != 0 {
		goto g
	}
	X = Fn89(m, j, l1)
	a = m.M
	p = X
b:
	m.G0 = d + 16
	if p != 0 {
		c = i
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	L = ac
	N = ae
h:
	aq = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, L, 1069009, 1)
	a = m.M
	c = aq
a:
	m.G0 = b + 48
	return c
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, 1092444, 4)
	a = m.M
	c = au
	goto a
e:
	af = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 1069011, 2)
	a = m.M
	if af != 0 {
		c = C
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	h = b + 32
	ag = m.G0
	e = ag - H
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if I&33554432 != 0 {
		goto i
	}
	if I&67108864 != 0 {
		goto j
	}
	ah = Fn89(m, r, h)
	a = m.M
	w = ah
c:
	m.G0 = e + 16
	if w != 0 {
		c = q
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 1069007, 2)
	a = m.M
	if ap != 0 {
		c = q
		goto a
	}
	L = f
	N = g
	goto h
g:
	ax = *(*int64)(unsafe.Add(a, uint32(j)))
	n = 0
	y = ax
k:
	G = 15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&G)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(d+n+G))) = uint8(aa)
	o = n + -1
	P = int64(uint64(y) >> 4)
	if P != 0 {
		n = o
		y = P
		goto k
	}
	ab = Fn109(m, l1, 1, 1074381, 2, d+o+16, 0-o)
	a = m.M
	p = ab
	goto b
f:
	aw = *(*int64)(unsafe.Add(a, uint32(j)))
	k = 0
	x = aw
l:
	F = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&F)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(d+k+F))) = uint8(Y)
	l = k + -1
	O = int64(uint64(x) >> 4)
	if O != 0 {
		k = l
		x = O
		goto l
	}
	Z = Fn109(m, l1, 1, 1074381, 2, d+l+16, 0-l)
	a = m.M
	p = Z
	goto b
j:
	aA = *(*int64)(unsafe.Add(a, uint32(r)))
	u = 0
	A = aA
m:
	K = 15
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&K)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+K))) = uint8(ak)
	v = u + -1
	R = int64(uint64(A) >> 4)
	if R != 0 {
		u = v
		A = R
		goto m
	}
	al = Fn109(m, h, 1, 1074381, 2, e+v+16, 0-v)
	a = m.M
	w = al
	goto c
i:
	az = *(*int64)(unsafe.Add(a, uint32(r)))
	s = 0
	z = az
n:
	J = 15
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&J)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(e+s+J))) = uint8(ai)
	t = s + -1
	Q = int64(uint64(z) >> 4)
	if Q != 0 {
		s = t
		z = Q
		goto n
	}
	aj = Fn109(m, h, 1, 1074381, 2, e+t+16, 0-t)
	a = m.M
	w = aj
	goto c
}
func Fn971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1088720, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069010, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn935(m, b+12, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 1069009, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 48
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 1092444, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1069011, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1069424
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	w = Fn935(m, b+12, b+32)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 1069007, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, o, p, q, h, i, r, e, j, C, s, D, E, t int32
	var F, u, k, c, f, g, v, w, G, l, n, H, x, d, I, y int32
	var z int32
	var J, K, L, N, O, P, Q, R, S, T int64
	A = m.G0
	b = A - 112
	m.G0 = b
	B = Fn1039(m, l1, l2)
	a = m.M
	if B != 0 {
		goto d
	}
	Fn930(m, b+12, l1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == -1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if q == h {
		goto e
	}
	i = p
	r = q << 2
j:
	e = b + 24
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	switch C {
	default:
	case 1:
		goto k
	case 2:
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 5 {
		k = t
		goto g
	}
l:
	Fn748(m, e)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	switch F {
	default:
	case 1:
		goto a
	case 2:
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) < 6 {
		k = u
		goto g
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 112
	return
d:
	y = 0
	z = l2
	goto h
e:
	if o != 0 {
		Fn1868(m, p)
		a = m.M
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	d = Fn1865(m, 56)
	a = m.M
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	P = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = T
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	y = 1
	z = d + 8
	goto h
b:
	x = r + -4
	if x != 0 {
		i = i + 4
		r = x
		goto j
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = j
	H = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = H + 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	n = l
	goto c
n:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn749(m, b+28, j)
	a = m.M
	goto b
a:
	c = Fn746(m, b+28)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+260))
	g = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if g != 0 {
		goto o
	}
	if f == 64 {
		goto n
	}
o:
	if g == f {
		goto p
	}
	if f != 64 {
		n = f
		goto c
	}
	if g == 64 {
		l = 0
		goto i
	}
	v = g << 2
	w = 256 - v
	if w == 0 {
		goto q
	}
	base.MemoryCopy(m, c, c+v, w)
q:
	G = *(*int32)(unsafe.Add(a, uint32(c)+256))
	l = 64 - G
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(e+k<<2)+12)) = j
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if E != 64 {
		goto a
	}
	goto l
p:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	n = 0
	goto c
m:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, b, e, s, P, c, d, k, j, l, n, o, t, u, v int32
	var w, p, Q, x, R, y, S, z, T, A, U, g, h, B, C, f int32
	var V, W, D, E, X, F, Y, Z, aa, ab, G, ac, q, ad, ae, af int32
	var ag, ah, ai, aj, H, ak, al, i, I, J, am, an, ao, K, ap, aq int32
	var L, r int64
	_ = S
	N = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	if s != 0 {
		goto f
	}
	c = e + 4
j:
	d = b + 16
	k = b + 15
	j = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != o {
		goto k
	}
	if uint32(l) <= uint32(j) {
		goto l
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(n) < uint32(o) {
		g = n
		h = o
		goto b
	}
	u = 0
	v = 2147483647
	if uint32(l) < uint32(v) {
		goto m
	}
	w = v
n:
	p = Fn1771(m, u, t, w)
	a = m.M
	if p != -1 {
		goto o
	}
	Q = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R == 1126152 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
p:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if x == 8 {
		g = 0
		h = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
c:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(X)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if F == 255 {
		goto q
	}
	switch F {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	if ai != 0 {
		goto a
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	switch base.I32_wrap_i64(r)&255 + -254 {
	case 0:
		goto g
	case 1:
		J = base.I32_wrap_i64(int64(uint64(r) >> 8))
		goto h
	default:
	}
e:
	m.G0 = b + 32
	return
h:
	if J&255 != 10 {
		goto u
	}
	am = 2815
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao + K
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = an + ap + K
	goto e
f:
	al = m.G0
	i = al - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 31
	I = 1125320
	Fn77(m, 0, i+8, I, i+12, I, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto f
b:
	B = t + g
	C = h - g
	if uint32(j) < uint32(C) {
		goto w
	}
	f = C
x:
	if f != 1 {
		goto y
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(V)
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = 255
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(W)
	D = f + g
	if uint32(D) < uint32(h) {
		goto z
	}
	E = h
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	g = u
	h = p
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	y = Fn1771(m, 0, k, j)
	a = m.M
	if y == -1 {
		goto B
	}
	A = y
	L = 255
C:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A)<<32 | L
	goto c
m:
	w = l
	goto n
D:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto c
B:
	S = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if T == 1126152 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
E:
	if z == 8 {
		goto D
	}
	A = z
	L = 0
	goto C
y:
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, k, B, f)
	goto i
w:
	f = j
	goto x
z:
	E = D
	goto A
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(H)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ak)
	if H == 0 {
		goto j
	}
	goto v
g:
	aj = 254
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	goto e
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ad != 35 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.T0[ae].(func(*base.Module, int32))(m, q)
	a = m.M
	goto a
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	ac = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ac)
	J = G
	goto h
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aa == 35 {
		goto a
	}
	goto d
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if Z == 35 {
		goto a
	}
	goto d
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq + 1
	goto e
}
func Fn1055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, g, U, c, V, r, H, s, W, X, t, I, u, Y int32
	var l, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, h, ak, al, d int32
	var am, v, J, w, an, ao, x, K, y, ap, n, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, i, aB, aC, e, aD, z, L, A, aE, aF int32
	var B, N, C, aG, o, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var j, aS, aT, f, aU, D, O, E, aV, aW, F, P, G, aX, p, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, q, a8, a9, ba, bb, bc, Q int32
	var bd, R, be, bf, k, bg, bh int32
	var bi, bj, bk, bl, bm int64
	S = 0
	T = m.G0
	b = T - 16
	m.G0 = b
	g = b + 4
	U = m.G0
	c = U - 32
	m.G0 = c
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(S)
	if V != 1 {
		goto j
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == -1 {
		l = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != H {
		goto k
	}
	Fn32(m, l1)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(W+s))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s + 1
	l = r
b:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(l)
f:
	m.G0 = c + 32
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag != 1 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ai)
a:
	m.G0 = b + 16
	return
m:
	bi = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi
	ae = Fn1550(m, c+8)
	a = m.M
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = Fn1544(m, c+8, aa, ab)
	a = m.M
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ac
	goto f
j:
	Fn1053(m, c+24, l1+12)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch X + -254 {
	case 0:
		goto n
	case 1:
	default:
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == -1 {
		l = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != I {
		goto o
	}
	Fn32(m, l1)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(Y+u))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u + 1
	l = t
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	h = b + 4
	ak = 0
	al = m.G0
	d = al - 32
	m.G0 = d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(ak)
	if am != 1 {
		goto p
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == -1 {
		n = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != J {
		goto q
	}
	Fn32(m, l1)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(an+w))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w + 1
	n = v
c:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(n)
g:
	m.G0 = d + 32
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ax != 1 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(az)
	goto a
s:
	bj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	av = Fn1550(m, d+8)
	a = m.M
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = av
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = Fn1544(m, d+8, ar, as)
	a = m.M
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = at
	goto g
p:
	Fn1053(m, d+24, l1+12)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch ao + -254 {
	case 0:
		goto t
	case 1:
	default:
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == -1 {
		n = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != K {
		goto u
	}
	Fn32(m, l1)
	a = m.M
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(ap+y))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y + 1
	n = x
	goto c
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	i = b + 4
	aB = 0
	aC = m.G0
	e = aC - 32
	m.G0 = e
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(aB)
	if aD != 1 {
		goto v
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == -1 {
		o = z
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != L {
		goto w
	}
	Fn32(m, l1)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(aE+A))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + 1
	o = z
d:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(o)
h:
	m.G0 = e + 32
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aO != 1 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aQ)
	goto a
y:
	bk = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bk
	aM = Fn1550(m, e+8)
	a = m.M
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aM
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = Fn1544(m, e+8, aI, aJ)
	a = m.M
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aK
	goto h
v:
	Fn1053(m, e+24, l1+12)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	switch aF + -254 {
	case 0:
		goto z
	case 1:
	default:
		goto y
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == -1 {
		o = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != N {
		goto A
	}
	Fn32(m, l1)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(aG+C))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C + 1
	o = B
	goto d
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	j = b + 4
	aS = 0
	aT = m.G0
	f = aT - 32
	m.G0 = f
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(aS)
	if aU != 1 {
		goto B
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == -1 {
		p = D
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != O {
		goto C
	}
	Fn32(m, l1)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(aV+E))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E + 1
	p = D
e:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(p)
i:
	m.G0 = f + 32
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a5 != 1 {
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a7)
	goto a
E:
	bl = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
	a3 = Fn1550(m, f+8)
	a = m.M
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = Fn1544(m, f+8, aZ, a0)
	a = m.M
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a1
	goto i
B:
	Fn1053(m, f+24, l1+12)
	a = m.M
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch aW + -254 {
	case 0:
		goto F
	case 1:
	default:
		goto E
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == -1 {
		p = F
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != P {
		goto G
	}
	Fn32(m, l1)
	a = m.M
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(aX+G))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G + 1
	p = F
	goto e
D:
	q = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(q)%32))+uint32(_consts[32]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(q)%32))+uint32(_consts[33]))))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(aR<<(uint(q)%32))+uint32(_consts[33]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(bb<<(uint(q)%32))+uint32(_consts[32]))))
	Q = base.I32_extend16_s(a8|a9)<<8 | ba | bc
	if !(Q < 0) {
		bd = 0
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bd)
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(Q)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 12
	R = b + 4
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto H
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = be
	bg = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bg
	bm = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bm
	goto I
}
func Fn1073(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, u, v, w, x, y, e, f, g, b, z, A, h, B int32
	var i, j, k, c, C, D, l, E, n, o, p, d, q, F int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r < 1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn1868(m, s)
		a = m.M
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t < 1 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		Fn1868(m, u)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v < 1 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		Fn1868(m, w)
		a = m.M
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x < 1 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		Fn1868(m, y)
		a = m.M
	}
	Fn1074(m, l0+64)
	a = m.M
	Fn1074(m, l0+76)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
	} else {
		g = f
		b = e
		for {
			z = *(*int32)(unsafe.Add(a, uint32(b)))
			if z == 0 {
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn1868(m, A)
				a = m.M
			}
			h = g + -1
			if h != 0 {
				g = h
				b = b + 12
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if B == 0 {
	} else {
		Fn1868(m, e)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if j == 0 {
	} else {
		k = j
		c = i
		for {
			C = *(*int32)(unsafe.Add(a, uint32(c)))
			if C == 0 {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, D)
				a = m.M
			}
			l = k + -1
			if l != 0 {
				k = l
				c = c + 12
				continue
			}
			break
			break
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if E == 0 {
	} else {
		Fn1868(m, i)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if o == 0 {
	} else {
		p = o
		d = n + 32
		for {
			Fn1074(m, d+-16)
			a = m.M
			Fn1064(m, d)
			a = m.M
			q = p + -1
			if q != 0 {
				p = q
				d = d + 48
				continue
			}
			break
			break
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == 0 {
	} else {
		Fn1868(m, n)
		a = m.M
	}
	return
}
func Fn1079(m *base.Module, l0 int32) {
	a := m.M
	var B, c, k, l, f, g, n, o, h, e, p, i, C, q, r, s int32
	var b, t, D, u, E, d, v, F, G, w, j, H, x, y, I, z int32
	var J, A, K int32
	B = m.G0
	c = B - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
	} else {
		f = 0
		for {
			g = k + f*24
			n = *(*int32)(unsafe.Add(a, uint32(g)+12))
			o = *(*int32)(unsafe.Add(a, uint32(g)+16))
			if o == 0 {
			} else {
				h = 0
				for {
					e = n + h<<4
					p = *(*int32)(unsafe.Add(a, uint32(e)+12))
					if p&7 != 0 {
					} else {
						i = p + -8
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
						C = *(*int32)(unsafe.Add(a, uint32(i)))
						q = C + -1
						*(*int32)(unsafe.Add(a, uint32(i))) = q
						if q != 0 {
						} else {
							Fn244(m, c+8)
							a = m.M
						}
					}
					r = *(*int32)(unsafe.Add(a, uint32(e)+4))
					s = *(*int32)(unsafe.Add(a, uint32(e)+8))
					if s == 0 {
					} else {
						b = r
						t = s
						for {
							D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
							u = 3
							if D&u != u {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
								E = *(*int32)(unsafe.Add(a, uint32(b)))
								*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
								d = E ^ 3
								v = *(*int32)(unsafe.Add(a, uint32(d)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + -1
								if v != 0 {
								} else {
									F = *(*int32)(unsafe.Add(a, uint32(d)))
									if F == 0 {
									} else {
										G = *(*int32)(unsafe.Add(a, uint32(d+4)))
										Fn1868(m, G)
										a = m.M
									}
									Fn1868(m, d)
									a = m.M
								}
							}
							w = *(*int32)(unsafe.Add(a, uint32(b+12)))
							if w&7 != 0 {
							} else {
								j = w + -8
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
								H = *(*int32)(unsafe.Add(a, uint32(j)))
								x = H + -1
								*(*int32)(unsafe.Add(a, uint32(j))) = x
								if x != 0 {
								} else {
									Fn244(m, c+12)
									a = m.M
								}
							}
							y = t + -1
							if y != 0 {
								b = b + 16
								t = y
								continue
							}
							break
							break
						}
					}
					I = *(*int32)(unsafe.Add(a, uint32(e)))
					if I == 0 {
					} else {
						Fn1868(m, r)
						a = m.M
					}
					z = h + 1
					if z != o {
						h = z
						continue
					}
					break
					break
				}
			}
			J = *(*int32)(unsafe.Add(a, uint32(g)+8))
			if J == 0 {
			} else {
				Fn1868(m, n)
				a = m.M
			}
			A = f + 1
			if A != l {
				f = A
				continue
			}
			break
			break
		}
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
	} else {
		Fn1868(m, k)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn1089(m *base.Module, l0 int32) {
	a := m.M
	var B, c, l, f, C, g, h, n, o, i, e, p, j, D, q, r int32
	var s, b, t, E, u, F, d, v, G, H, w, k, I, x, y, J int32
	var z, K, A, L, N int32
	B = m.G0
	c = B - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = base.I32_div_u_s(l-f, int32(24))
	if l == f {
	} else {
		g = 0
		for {
			h = f + g*24
			n = *(*int32)(unsafe.Add(a, uint32(h)+12))
			o = *(*int32)(unsafe.Add(a, uint32(h)+16))
			if o == 0 {
			} else {
				i = 0
				for {
					e = n + i<<4
					p = *(*int32)(unsafe.Add(a, uint32(e)+12))
					if p&7 != 0 {
					} else {
						j = p + -8
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
						D = *(*int32)(unsafe.Add(a, uint32(j)))
						q = D + -1
						*(*int32)(unsafe.Add(a, uint32(j))) = q
						if q != 0 {
						} else {
							Fn244(m, c+8)
							a = m.M
						}
					}
					r = *(*int32)(unsafe.Add(a, uint32(e)+4))
					s = *(*int32)(unsafe.Add(a, uint32(e)+8))
					if s == 0 {
					} else {
						b = r
						t = s
						for {
							E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
							u = 3
							if E&u != u {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
								F = *(*int32)(unsafe.Add(a, uint32(b)))
								*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
								d = F ^ 3
								v = *(*int32)(unsafe.Add(a, uint32(d)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + -1
								if v != 0 {
								} else {
									G = *(*int32)(unsafe.Add(a, uint32(d)))
									if G == 0 {
									} else {
										H = *(*int32)(unsafe.Add(a, uint32(d+4)))
										Fn1868(m, H)
										a = m.M
									}
									Fn1868(m, d)
									a = m.M
								}
							}
							w = *(*int32)(unsafe.Add(a, uint32(b+12)))
							if w&7 != 0 {
							} else {
								k = w + -8
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
								I = *(*int32)(unsafe.Add(a, uint32(k)))
								x = I + -1
								*(*int32)(unsafe.Add(a, uint32(k))) = x
								if x != 0 {
								} else {
									Fn244(m, c+12)
									a = m.M
								}
							}
							y = t + -1
							if y != 0 {
								b = b + 16
								t = y
								continue
							}
							break
							break
						}
					}
					J = *(*int32)(unsafe.Add(a, uint32(e)))
					if J == 0 {
					} else {
						Fn1868(m, r)
						a = m.M
					}
					z = i + 1
					if z != o {
						i = z
						continue
					}
					break
					break
				}
			}
			K = *(*int32)(unsafe.Add(a, uint32(h)+8))
			if K == 0 {
			} else {
				Fn1868(m, n)
				a = m.M
			}
			A = g + 1
			if A != C {
				g = A
				continue
			}
			break
			break
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		Fn1868(m, N)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn1128(m *base.Module, l0 int32) {
	a := m.M
	var k, b, c, e, d, f, l, n, o, p, g int32
	var q, r, i, s, j, h, t, u int64
	_, _ = n, o
	k = m.G0
	b = k - 16
	m.G0 = b
	c = Fn1865(m, 780)
	a = m.M
	if c == 0 {
		Fn1632(m, 780, 4)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+776)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
		e = Fn1865(m, 8)
		a = m.M
		if e == 0 {
			Fn1632(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
			d = Fn1865(m, 780)
			a = m.M
			if d == 0 {
				Fn1632(m, 780, 4)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+776)) = 0
				*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
				f = Fn1865(m, 8)
				a = m.M
				if f == 0 {
					Fn1632(m, 8, 4)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
					l = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
					if l != 1 {
						Fn1685(m, b)
						a = m.M
						o = 0
						p = 1
						*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(p)
						i = *(*int64)(unsafe.Add(a, uint32(b)+8))
						*(*int64)(unsafe.Add(a, _consts[35])) = i
						s = *(*int64)(unsafe.Add(a, uint32(b)))
						j = i
						h = s
					} else {
						n = 0
						q = *(*int64)(unsafe.Add(a, _consts[35]))
						r = *(*int64)(unsafe.Add(a, _consts[36]))
						j = q
						h = r
					}
					*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 4
					*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
					*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f
					*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
					g = 0
					*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
					*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
					*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
					*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(g)
					*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(g)
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
					*(*int64)(unsafe.Add(a, _consts[36])) = h + 1
					t = *(*int64)(unsafe.Add(a, _consts[37]))
					*(*int64)(unsafe.Add(a, uint32(l0))) = t
					u = *(*int64)(unsafe.Add(a, _consts[38]))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
					m.G0 = b + 16
					return
				}
			}
		}
	}
}
func Fn1132(m *base.Module, l0 int32) {
	a := m.M
	var N, g, O, p, q, P, k, Q, d, h, l, i, R, n, S, r int32
	var s, c, t, u, v, w, x, y, z, T, e, U, f, A, B, o int32
	var C, j, b, D, V, E, F, G, H, I, J, W, X, K, Y int32
	var L int64
	N = m.G0
	g = N - 16
	m.G0 = g
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if O != 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(p)
	if p == q {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if P != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Q
	h = k*12 + -12
	l = 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if R == 1127181 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n != 0 {
		goto h
	}
	r = S
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	if n != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
j:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto k
	}
	base.MemoryCopy(m, d, d+12, h)
k:
	t = k + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	if c == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + -1
	if u != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	if w != 1 {
		goto m
	}
	Fn1648(m, c+8)
	a = m.M
m:
	if c == -1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + -1
	if x != 1 {
		goto a
	}
	Fn1867(m, c)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	if B == o {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = C
o:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if D != 0 {
		goto p
	}
	E = V
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F + -1
	if F != 1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + -1
	if H != 1 {
		goto r
	}
	Fn1648(m, b+8)
	a = m.M
r:
	if b == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + -1
	if I != 1 {
		goto b
	}
	Fn1867(m, b)
	a = m.M
b:
	J = j + 12
	if J != C+B*12 {
		j = J
		goto o
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W != 0 {
		K = o
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = base.B2i32(X == 0)
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(K)
f:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
d:
	m.G0 = g + 16
	return
e:
	U = m.G0
	f = U - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g + 15
	A = 1125320
	Fn77(m, 0, f+8, A, f+12, A, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	T = m.G0
	e = T - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	L = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = L | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L | base.I64_extend_i32_u(e+8)
	Fn92(m, 1060943, e+16, 1106420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = -12
	z = h + y
	if z != y {
		d = d + 12
		h = z
		l = l + 1
		goto g
	}
	goto a
h:
	r = n
	goto i
p:
	E = D
	goto q
}
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, d, n, x, y, z, o, p, A, B, C, D, g, c, E, f int32
	var j, q, F, e, G, k, r, H, I, J, K, s, t, l, L, N int32
	var h, O, b int32
	var P, Q, i, u, v int64
	w = m.G0
	d = w - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l3) <= uint32(n-x) {
		o = n
		goto a
	}
	Fn1401(m, d+8, l1)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y == 255 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
b:
	m.G0 = d + 16
	return
f:
	h = 1108172
	O = m.G0
	b = O - 32
	m.G0 = b
	if uint32(c) < uint32(e) {
		goto g
	}
	if uint32(c) < uint32(c) {
		goto h
	}
	i = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e) <= uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(o) <= uint32(l3) {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, A+p, l2, l3)
k:
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + l3
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = z
	goto a
j:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(C)
	if l3 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = l2
	c = l3
l:
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	j = Fn1785(m, D, f+8, 1, f+4)
	a = m.M
	if j == 0 {
		goto m
	}
	if j == 76 {
		goto n
	}
	q = j
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	e = -1
p:
	m.G0 = f + 16
	if e != -1 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if G == 1126152 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
r:
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(k)
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if J != 0 {
		t = g
		l = c
		goto d
	}
	s = d + 8
s:
	Q = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
t:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(N)
	goto b
c:
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	goto t
d:
	if l != 0 {
		g = t
		c = l
		goto l
	}
	goto c
u:
	if uint32(c) < uint32(e) {
		goto f
	}
	t = g + e
	l = c - e
	goto d
q:
	K = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if e != 0 {
		goto u
	}
	s = 1108164
	goto s
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = F
	goto p
n:
	q = 8
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	v = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	u = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1177(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var Q, b, k, s, t, u, v, w, x, y, R, S, z, l, A, B int32
	var C, D, E, T, n, F, U, G, V, o, H, W, d, X, c, Y int32
	var Z, I, aa, J, ab, K, ac, ad, e, L int32
	var g, N, p, h, i, O, ae, f, q, j, P, r, af, ag, ah int64
	_ = Y
	Q = m.G0
	b = Q - 64
	m.G0 = b
	if uint64(l1) < 10000 {
		h = l1
		l = 20
		goto b
	}
	g = l1
	k = 20
c:
	s = b + 16 + k
	t = -4
	N = 10000
	p = base.I64_div_u_s(g, N)
	u = base.I32_wrap_i64(g - p*N)
	v = 65535
	w = 100
	x = base.I32_div_u_s(u&v, w)
	y = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(y)%32))+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(s+t))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((u-x*w)&v<<(uint(y)%32))+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(s+-2))) = uint16(S)
	z = k + t
	if 99999999 < uint64(g) {
		g = p
		k = z
		goto c
	}
	h = p
	l = z
b:
	if uint64(h) <= 99 {
		i = h
		n = l
		goto d
	}
	A = l + -2
	B = base.I32_wrap_i64(h)
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((B-E*D)&C<<1)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b+16+A))) = uint16(T)
	i = base.I64_extend_i32_u(E)
	n = A
d:
	if uint64(i) < 10 {
		goto e
	}
	F = n + -2
	U = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)<<1)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b+16+F))) = uint16(U)
	o = F
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	H = 16
	W = m.G0
	d = W - H
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(b+60)))
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	O = *(*int64)(unsafe.Add(a, _consts[23]))
	if O != 0 {
		r = O
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, _consts[24]))
	f = ae
h:
	if f == -1 {
		goto i
	}
	Y = 0
	q = f + 1
	j = *(*int64)(unsafe.Add(a, _consts[24]))
	Z = base.B2i32(j == f)
	if j == f {
		goto j
	}
	P = j
k:
	*(*int64)(unsafe.Add(a, _consts[24])) = P
	if Z == 0 {
		f = j
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = q
	r = q
g:
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	if r == af {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(I)
	if I != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = r
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	Fn1703(m, b+8, d+8, b+H+o, 20-o)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	if K != 0 {
		goto o
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
o:
	m.G0 = d + 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad == 255 {
		L = 0
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b+16)))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = n + -1
	V = base.I32_wrap_i64(i) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+16+G))) = uint8(V)
	o = G
	goto f
q:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1598(m, 0, d+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	P = q
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	goto n
a:
	m.G0 = b + 64
	return L
r:
	L = e
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto r
}
func Fn1180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, W, b, s, t, X, u, j, Y, Z, v, w, aa, x, c, ab int32
	var ac, y, z, ad, A, d, ae, l, af, B, C, ag, D, e, ah, ai int32
	var E, F, aj, G, f, ak, g, n, H, I, J, K, k, L, al, am int32
	var an, ao, N, O, P, Q, o, R, ap, i int32
	var aq, ar, as, at, p, au, av, S, q, aw, ax, T, ay, az, U, r int64
	var aA, aB, V int64
	h = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < h {
		goto e
	}
	t = 21
f:
	switch t + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
	X = m.G0
	u = 16
	j = X - u
	m.G0 = j
	Fn1266(m, j, l1)
	a = m.M
	Y = Fn1556(m, j, b+31, 1100704)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = j + u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
o:
	m.G0 = b + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < 0 {
		goto p
	}
	H = 21
q:
	switch H {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto r
	case 14:
		goto s
	case 17, 19:
		goto t
	case 20:
		goto u
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto v
	}
	K = J
	k = I
w:
	Fn1061(m, k)
	a = m.M
	Fn1061(m, k+16)
	a = m.M
	L = K + -1
	if L != 0 {
		K = L
		k = k + 32
		goto w
	}
v:
	if n == 0 {
		goto b
	}
	i = I
c:
	Fn1867(m, i)
	a = m.M
b:
	goto o
d:
	g = 0
	goto a
n:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < r {
		goto x
	}
	ai = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	E = 8
	F = b + E
	aj = m.G0
	G = 48
	f = aj - G
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 31
	aA = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aB
	V = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(V)%64) | base.I64_extend_i32_u(f+E)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(V)%64) | base.I64_extend_i32_u(f+16)
	ak = Fn1553(m, 1049406, f+32)
	a = m.M
	m.G0 = f + G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	g = 1
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < l {
		goto y
	}
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_s(l)
	B = 8
	C = b + B
	ag = m.G0
	D = 48
	e = ag - D
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 31
	ay = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = az
	U = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(U)%64) | base.I64_extend_i32_u(e+B)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(U)%64) | base.I64_extend_i32_u(e+16)
	ah = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	g = 1
	goto a
l:
	q = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < q {
		goto z
	}
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	y = 8
	z = b + y
	ad = m.G0
	A = 48
	d = ad - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	aw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	T = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(T)%64) | base.I64_extend_i32_u(d+y)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(T)%64) | base.I64_extend_i32_u(d+16)
	ae = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	g = 1
	goto a
k:
	p = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < p {
		goto A
	}
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	v = 8
	w = b + v
	aa = m.G0
	x = 48
	c = aa - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	au = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	S = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(S)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(S)%64) | base.I64_extend_i32_u(c+16)
	ab = Fn1553(m, 1049406, c+32)
	a = m.M
	m.G0 = c + x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	g = 1
	goto a
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	g = h
	goto a
i:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	g = h
	goto a
h:
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	g = h
	goto a
g:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	g = h
	goto a
e:
	t = s ^ -2147483648
	goto f
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(l)
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	goto d
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P == 0 {
		goto B
	}
	Q = P
	o = O
C:
	Fn1061(m, o)
	a = m.M
	R = Q + -1
	if R != 0 {
		Q = R
		o = o + 16
		goto C
	}
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ap == 0 {
		goto b
	}
	i = O
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, N)
	a = m.M
	i = N
	goto c
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = ao
	goto c
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = am
	goto c
p:
	H = n ^ -2147483648
	goto q
}
func Fn1187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, j, ah, k, ai, aj, F, G, e, l, ak, c, H, I int32
	var al, am, an, ao, ap, r, aq, ar, as, at, h, au, av, aw, ax, s int32
	var J, f, g, n, ay, d, K, L, az, aA, aB, aC, aD, t, aE, aF int32
	var aG, aH, i, aI, N, O, aJ, aK, u, P, v, Q, R, S, T, q int32
	var U, aL, aM, aN, aO, V, W, X, Y, w, Z, aP, o, aa, ab, ac int32
	var x, aQ, aR, aS, aT, aU, y, z, A, aV, aW, aX, aY, aZ, a0, B int64
	var C, D, ad, E, ae, p int64
	af = m.G0
	b = af - 48
	m.G0 = b
	x = 2
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		p = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == ah {
		p = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == -1 {
		p = x
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k < 0 {
		goto j
	}
	F = 21
k:
	switch F + -16 {
	case 0, 2:
		u = l1
		E = 0
		P = j
		goto h
	case 1:
		goto l
	default:
	}
	G = 32
	e = b + G
	l = 0
	ak = m.G0
	c = ak - G
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H < l {
		goto m
	}
	I = 21
n:
	switch I + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	default:
	}
	al = Fn1179(m, b, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
w:
	m.G0 = c + 32
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if au != 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = aw
	ae = 1
	ac = av
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(ac)<<32 | base.I64_extend_i32_u(ab)
	p = ae
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 48
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	p = -1
	goto d
h:
	if k == -2147483631 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v < 0 {
		goto z
	}
	Q = 21
A:
	switch Q {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto F
	}
	T = S
	q = R
G:
	Fn1061(m, q)
	a = m.M
	Fn1061(m, q+16)
	a = m.M
	U = T + -1
	if U != 0 {
		T = U
		q = q + 32
		goto G
	}
F:
	if v == 0 {
		goto c
	}
	o = R
e:
	Fn1867(m, o)
	a = m.M
c:
	if E != 2 {
		ab = u
		ae = E
		ac = P
		goto y
	}
	aa = u
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	J = 32
	f = b + J
	g = b + 16
	n = 0
	ay = m.G0
	d = ay - J
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K < n {
		goto H
	}
	L = 21
I:
	switch L + -1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	default:
	}
	az = Fn1179(m, g, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
R:
	m.G0 = d + 32
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = aI & 1
	if N != 0 {
		goto S
	}
	O = 8
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32+O)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1868(m, s)
	a = m.M
	if N != 0 {
		goto U
	}
	ad = 1
V:
	u = aJ
	E = ad
	P = aK
	goto h
j:
	F = k ^ -2147483648
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	Fn1061(m, b)
	a = m.M
	goto w
f:
	h = 0
	goto a
v:
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if -1 < A {
		goto W
	}
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	at = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	h = 1
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 < r {
		goto X
	}
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(r)
	ar = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	h = 1
	goto a
t:
	z = int64(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if -1 < z {
		goto Y
	}
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	ap = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	h = 1
	goto a
s:
	y = int64(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -1 < y {
		goto Z
	}
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	an = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	h = 1
	goto a
r:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	h = l
	goto a
q:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	h = l
	goto a
p:
	aS = int64(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aS
	h = l
	goto a
o:
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	h = l
	goto a
m:
	I = H ^ -2147483648
	goto n
Z:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(r)
	goto f
W:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	goto f
x:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = ax
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	Fn1061(m, g)
	a = m.M
	goto R
g:
	i = 0
	goto b
Q:
	D = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if -1 < D {
		goto aa
	}
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	aH = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	i = 1
	goto b
P:
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if -1 < t {
		goto ab
	}
	aE = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(t)
	aF = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	i = 1
	goto b
O:
	C = int64(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if -1 < C {
		goto ac
	}
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	aD = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	i = 1
	goto b
N:
	B = int64(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	if -1 < B {
		goto ad
	}
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	aB = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	i = 1
	goto b
M:
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	i = n
	goto b
L:
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aZ
	i = n
	goto b
K:
	aY = int64(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aY
	i = n
	goto b
J:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aX
	i = n
	goto b
H:
	L = K ^ -2147483648
	goto I
ad:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = B
	goto g
ac:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	goto g
ab:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(t)
	goto g
aa:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	goto g
S:
	O = 4
	goto T
U:
	ad = 2
	goto V
E:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == 0 {
		goto ae
	}
	Y = X
	w = W
af:
	Fn1061(m, w)
	a = m.M
	Z = Y + -1
	if Z != 0 {
		Y = Z
		w = w + 16
		goto af
	}
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 0 {
		goto c
	}
	o = W
	goto e
D:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1061(m, V)
	a = m.M
	o = V
	goto e
C:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aN == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = aO
	goto e
B:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aL == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = aM
	goto e
z:
	Q = v ^ -2147483648
	goto A
}
func Fn1197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, j, e, v, w, k, l, x, y, z, A, B, Y, n, o int32
	var C, p, D, E, F, G, c, H, q, I, J, K, L, g, N, Z int32
	var aa, ab, ac, O, P, Q, R, r, S, ad, f, T, ae, s, af, h int32
	var i, ag, d, U, ah, V, t, ai, aj, ak, al, am, u, W, an int32
	var ao, ap int64
	X = m.G0
	b = X - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(uint32(j-e) >> 4)
	w = 65536
	if uint32(v) < uint32(w) {
		goto e
	}
	k = w
f:
	if e != 0 {
		goto g
	}
	l = 0
h:
	if l != 0 {
		goto i
	}
	z = 0
	A = 8
j:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if e == B {
		goto c
	}
	if e == j {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = e
	o = Y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	C = 16
	p = n + C
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	Fn1165(m, b+C, n)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 0 {
		goto m
	}
	c = F
	H = G
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 0 {
		goto o
	}
	I = 21
p:
	switch I {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto q
	case 14:
		goto r
	case 17, 19:
		goto s
	case 20:
		goto t
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 0 {
		goto u
	}
	L = K
	g = J
v:
	Fn1061(m, g)
	a = m.M
	Fn1061(m, g+16)
	a = m.M
	N = L + -1
	if N != 0 {
		L = N
		g = g + 32
		goto v
	}
u:
	if q == 0 {
		goto a
	}
	f = J
b:
	Fn1867(m, f)
	a = m.M
a:
	T = H + -1
	if T != 0 {
		c = c + 16
		H = T
		goto n
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae != 0 {
		Fn1868(m, F)
		a = m.M
	}
w:
	m.G0 = b + 32
	return
x:
	Fn34(m, 8, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = l << 4
	y = Fn1865(m, x)
	a = m.M
	if y == 0 {
		goto x
	}
	z = k
	A = y
	goto j
e:
	k = v
	goto f
g:
	l = k
	goto h
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto w
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != af {
		goto d
	}
	h = 4
	i = b + h
	ag = m.G0
	d = ag - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = U << 1
	if uint32(h) < uint32(V) {
		goto y
	}
	t = h
z:
	Fn433(m, d+h, U, ah, t, 8, 16)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != 1 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		goto B
	}
	R = Q
	r = P
C:
	Fn1061(m, r)
	a = m.M
	S = R + -1
	if S != 0 {
		R = S
		r = r + 16
		goto C
	}
B:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad == 0 {
		goto a
	}
	f = P
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, O)
	a = m.M
	f = O
	goto b
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = ac
	goto b
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = aa
	goto b
o:
	I = q ^ -2147483648
	goto p
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = am + s<<4
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	W = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + W
	if p != j {
		n = p
		o = o + W
		goto k
	}
	goto c
y:
	t = V
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = al
	m.G0 = d + 16
	goto d
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b, F int32
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 8:
		goto e
	case 10:
		goto f
	}
a:
	b = 4
b:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if w != 97 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if x != 109 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if y != 101 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if z != 115 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if A != 112 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if B != 97 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if C != 99 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D != 101 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if E != 115 {
		goto a
	}
	b = 3
	goto b
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 105 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 109 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 112 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 111 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 114 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 116 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 101 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if q != 100 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 70 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s != 114 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t != 111 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if u != 109 {
		goto a
	}
	b = 2
	goto b
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 110 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if f != 97 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if g != 109 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if h != 101 {
		goto a
	}
	b = 1
	goto b
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 105 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d != 100 {
		goto a
	}
	b = 0
	goto b
}
func Fn1223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, n, g, v, w, o, x, p, y, z, A, B, C, Y, D int32
	var e, h, i, q, E, F, G, c, r, H, I, J, K, j, L, Z int32
	var aa, ab, ac, N, O, P, Q, s, R, ad, f, S, ae, af, k, l int32
	var ag, d, T, ah, U, t, ai, aj, ak, al, am, u, V, W, an int32
	var ao, ap int64
	X = m.G0
	b = X - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(uint32(n-g) >> 4)
	w = 65536
	if uint32(v) < uint32(w) {
		goto e
	}
	o = w
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x != 0 {
		goto g
	}
	p = 0
h:
	if p != 0 {
		goto i
	}
	A = 0
	B = 8
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	if x == C {
		goto b
	}
	if g == n {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = 0
	e = D
	h = D
k:
	i = g + h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i + 16
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Y + 1 + e
	E = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if q != -2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto m
	}
	G = e
	c = F
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r < 0 {
		goto o
	}
	H = 21
p:
	switch H {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto q
	case 14:
		goto r
	case 17, 19:
		goto s
	case 20:
		goto t
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto u
	}
	K = J
	j = I
v:
	Fn1061(m, j)
	a = m.M
	Fn1061(m, j+16)
	a = m.M
	L = K + -1
	if L != 0 {
		K = L
		j = j + 32
		goto v
	}
u:
	if r == 0 {
		goto a
	}
	f = I
c:
	Fn1867(m, f)
	a = m.M
a:
	S = G + -1
	if S != 0 {
		G = S
		c = c + 16
		goto n
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae != 0 {
		Fn1868(m, F)
		a = m.M
	}
w:
	m.G0 = b + 16
	return
x:
	Fn34(m, 8, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = p << 4
	z = Fn1865(m, y)
	a = m.M
	if z == 0 {
		goto x
	}
	A = o
	B = z
	goto j
e:
	o = v
	goto f
g:
	p = o
	goto h
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto w
l:
	ao = *(*int64)(unsafe.Add(a, uint32(i+8)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != af {
		goto d
	}
	k = 4
	l = b + k
	ag = m.G0
	d = ag - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = T << 1
	if uint32(k) < uint32(U) {
		goto y
	}
	t = k
z:
	Fn433(m, d+k, T, ah, t, 8, 16)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != 1 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 0 {
		goto B
	}
	Q = P
	s = O
C:
	Fn1061(m, s)
	a = m.M
	R = Q + -1
	if R != 0 {
		Q = R
		s = s + 16
		goto C
	}
B:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad == 0 {
		goto a
	}
	f = O
	goto c
s:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, N)
	a = m.M
	f = N
	goto c
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = ac
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = aa
	goto c
o:
	H = r ^ -2147483648
	goto p
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = am + h
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int64)(unsafe.Add(a, uint32(u+8))) = ao
	*(*int32)(unsafe.Add(a, uint32(u+4))) = E
	V = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	W = h + 16
	if g+W != n {
		e = V
		h = W
		goto k
	}
	goto b
y:
	t = U
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	m.G0 = d + 16
	goto d
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, d, G, H, e, b, I, f int32
	var g int64
	h = m.G0
	c = h - 16
	m.G0 = c
	switch l2 + -6 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = m.G0
	e = 32
	b = H - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1102272
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	I = Fn1273(m, 1049341, b+16)
	a = m.M
	m.G0 = b + e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	if !(F < f) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w != 105 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if x != 110 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if y != 115 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if z != 116 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if A != 97 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if B != 110 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if C != 99 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if D != 101 {
		goto a
	}
	E = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(E)
	goto b
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i + -101 {
	case 0:
	default:
		goto a
	case 4:
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q != 120 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if r != 112 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if s != 111 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if t != 114 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if u != 116 {
		goto a
	}
	v = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(v)
	goto b
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 109 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 112 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 111 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 114 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 116 {
		goto a
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	goto b
}
func Fn1235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, d, k, l, n, o, e, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, f, D, g, b, E, F, G, H int32
	var I, h int64
	switch l2 + -3 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	}
b:
	f = 8
	D = m.G0
	g = 32
	b = D - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1102368
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(h)%64) | base.I64_extend_i32_u(b+f)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(h)%64) | base.I64_extend_i32_u(b)
	E = Fn1273(m, 1049341, b+16)
	a = m.M
	m.G0 = b + g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	return
a:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	return
h:
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if B^1869641829|(C^29810) == 0 {
		goto h
	}
	goto b
g:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	if I != 7305804385369681513 {
		goto b
	}
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(A)
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if x^1869639017|(y^29810) != 0 {
		goto i
	}
	z = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if u^1936617315|(v^116) != 0 {
		goto b
	}
	w = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if r^1701869940|(s^1717920869) != 0 {
		goto b
	}
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l1 + 4
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if o^1970500449|(p^25965) != 0 {
		goto j
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	goto a
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	c = l1 + 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if (i^25956|(j^102))&65535 == 0 {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		return
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if (k^24950|(l^114))&65535 != 0 {
		goto b
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	goto a
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, d, k, l, n, o, e, p, q, r, s, t, u, f int32
	var v, w, x, y, z, A, B, C, D, E, F, g, b, G, H, I int32
	var J int32
	var K, L, N, O, P, h int64
	switch l2 + -3 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 8:
		goto h
	}
b:
	F = m.G0
	g = 32
	b = F - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1102052
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(h)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(h)%64) | base.I64_extend_i32_u(b)
	G = Fn1273(m, 1049341, b+16)
	a = m.M
	m.G0 = b + g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	return
a:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	return
i:
	I = 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
	goto a
h:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1+3)))
	if O^8386114214840984175|(P^7957695015159231077) == 0 {
		goto i
	}
	goto b
g:
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if L^7953754356895346281|(N^116) != 0 {
		goto b
	}
	E = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(E)
	goto a
f:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	if K != 7809649051790304628 {
		goto b
	}
	D = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(D)
	goto a
j:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (A^30066|(B^110))&65535 != 0 {
		goto b
	}
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l1 + 4
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if u^1684959086|(v^29797) != 0 {
		goto k
	}
	w = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	goto a
c:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = l1 + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (o^25956|(p^102))&65535 != 0 {
		goto l
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l1 + 3
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if i^1701999984|(j^1717920869) == 0 {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if k^1701999984|(l^1818326629) != 0 {
		goto b
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	goto a
l:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (r^24950|(s^108))&65535 != 0 {
		goto j
	}
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if x^1769235297|(y^28271) != 0 {
		goto b
	}
	z = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
	goto a
}
func Fn1238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var d, O, P, e, b, Q, f int32
	var g int64
	h = m.G0
	c = h - 16
	m.G0 = c
	switch l2 + -3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = m.G0
	e = 32
	b = P - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1102524
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	Q = Fn1273(m, 1049341, b+16)
	a = m.M
	m.G0 = b + e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	if !(N < f) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 108 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if G != 97 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if H != 109 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if I != 98 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J != 100 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if K != 97 {
		goto a
	}
	L = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(L)
	goto b
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s + -97 {
	case 0:
		goto f
	default:
		goto a
	case 8:
		goto g
	case 11:
		goto h
	case 18:
		goto i
	}
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i + -98 {
	case 0:
	default:
		goto a
	case 12:
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if o != 111 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if p != 111 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if q != 108 {
		goto a
	}
	r = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(r)
	goto b
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 97 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 109 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 101 {
		goto a
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if C != 101 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if D != 116 {
		goto a
	}
	E = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(E)
	goto b
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z != 112 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if A != 112 {
		goto a
	}
	B = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(B)
	goto b
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if w != 116 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if x != 114 {
		goto a
	}
	y = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(y)
	goto b
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 110 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if u != 116 {
		goto a
	}
	v = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(v)
	goto b
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, c, k, s, F, G, l, t, n, H, d, u, I, v, w int32
	var o, J, K, L, N, O, P, p, x, q, Q, e, y, R, z, A int32
	var r, S, T, U, V, W, i, X, B, Y, Z, f, aa, h, C, ab int32
	var ac, g, ad, D, j int32
	var ae, af, ag, ah int64
	E = m.G0
	b = E - 32
	m.G0 = b
	c = l0 + 12
	k = l1
	s = l2
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(G)
	if F != 1 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == -1 {
		i = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != t {
		goto c
	}
	H = m.G0
	d = H - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = u << 1
	w = 8
	if uint32(w) < uint32(v) {
		goto g
	}
	o = w
h:
	Fn28(m, d+4, u, I, o)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J != 1 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, K, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return j
j:
	j = 0
	goto b
k:
	D = s + -1
	if D != 0 {
		k = k + 1
		s = D
		goto e
	}
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	C = b + 8
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto o
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if i&255 == X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9
	B = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1053(m, b+24, l0+24)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch P + -254 {
	case 0:
		goto l
	case 1:
		goto q
	default:
		goto n
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(O+n))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	i = l
	goto a
g:
	o = v
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	m.G0 = d + 16
	goto c
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == -1 {
		i = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != x {
		goto d
	}
	Q = m.G0
	e = Q - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = y << 1
	A = 8
	if uint32(A) < uint32(z) {
		goto r
	}
	r = A
s:
	Fn28(m, e+4, y, R, r)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 1 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(W+q))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	i = p
	goto a
r:
	r = z
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	m.G0 = e + 16
	goto d
u:
	j = f
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	aa = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	ae = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ae
	goto u
v:
	j = h
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto v
w:
	j = g
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	ah = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	goto w
}
func Fn1257(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, G, H, I, p, q, r, J, K, f, L, N, k, j, s int32
	var O, l, P, d, t, Q, u, v, n, R, S, T, U, V, c, W int32
	var X, w, Y, o, Z, x, aa, ab, y, z, ac, ad, g, ae, A, B int32
	var af, ag, h, ah, C, D, ai, aj, i, ak, E, al, e int32
	var am, an, ao, ap int64
	F = m.G0
	b = F - 32
	m.G0 = b
	Fn1147(m, b+4, l0)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G != 1 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = H
a:
	m.G0 = b + 32
	return e
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if I != 1 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if p == 93 {
		goto h
	}
	if p == 44 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22
	q = 20
	r = b + q
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = Fn1864(m, q)
	a = m.M
	if f != 0 {
		goto j
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1062(m, x, al)
	a = m.M
	e = E
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22
	C = 20
	D = b + C
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = Fn1864(m, C)
	a = m.M
	if i != 0 {
		goto k
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	A = 20
	B = b + A
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = Fn1864(m, A)
	a = m.M
	if h != 0 {
		goto l
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = l0 + 12
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(W)
	if X != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == -1 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != w {
		goto m
	}
	Fn32(m, c)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(Z+o))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
d:
	Fn1147(m, b+12, l0)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if x == 1 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if aa != 1 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if ab&255 != 93 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21
	y = 20
	z = b + y
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = Fn1864(m, y)
	a = m.M
	if g != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(k)
	if N != 1 {
		e = k
		goto a
	}
	j = l0 + 12
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == -1 {
		e = k
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != s {
		goto e
	}
	P = m.G0
	d = P - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = t << 1
	v = 8
	if uint32(v) < uint32(u) {
		goto o
	}
	n = v
p:
	Fn28(m, d+4, t, Q, n)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 1 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, S, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e = f
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	am = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f))) = am
	goto r
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(V+l))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 1
	e = k
	goto a
o:
	n = u
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = U
	m.G0 = d + 16
	goto e
s:
	E = g
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	an = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g))) = an
	goto s
t:
	e = h
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = af
	ah = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	ao = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ao
	goto t
u:
	E = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ak
	ap = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ap
	goto u
}
func Fn1266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d int32
	var A, B, C, D, E, F, G, H, I, J, K, L int64
	var N float32
	var O float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < 0 {
		goto b
	}
	c = 21
c:
	switch c {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16, 17:
		d = 8
		goto a
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 21:
		goto v
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	return
v:
	d = 11
	goto a
u:
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	return
t:
	y = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	return
s:
	x = 7
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	return
r:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = L
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	return
q:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = K
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	return
p:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = J
	u = 5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	return
o:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = I
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	return
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	s = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	return
m:
	O = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = O
	q = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	return
l:
	N = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_promote_f32(N)
	p = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	return
k:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	return
j:
	G = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	return
i:
	F = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	return
h:
	E = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	return
g:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	return
f:
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	return
e:
	B = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	return
d:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	return
b:
	c = b ^ -2147483648
	goto c
}
func Fn1267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, H, b, o, p, I, q, i, J, K, r, s, L, t, c, N int32
	var O, u, v, P, w, d, Q, j, R, x, y, S, z, e, T, U int32
	var A, B, V, C, f, W, g int32
	var X, Y, Z, aa, k, ab, ac, D, l, ad, ae, E, af, ag, F, n int64
	var ah, ai, G int64
	h = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < h {
		goto c
	}
	p = 21
d:
	switch p + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	default:
	}
	I = m.G0
	q = 16
	i = I - q
	m.G0 = i
	Fn1266(m, i, l1)
	a = m.M
	J = Fn1556(m, i, b+31, 1100704)
	a = m.M
	m.G0 = i + q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	g = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 32
	return
b:
	g = 0
	goto a
l:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < n {
		goto m
	}
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	A = 8
	B = b + A
	V = m.G0
	C = 48
	f = V - C
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 31
	ah = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ai
	G = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(G)%64) | base.I64_extend_i32_u(f+A)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(G)%64) | base.I64_extend_i32_u(f+16)
	W = Fn1553(m, 1049406, f+32)
	a = m.M
	m.G0 = f + C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	g = 1
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < j {
		goto n
	}
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_s(j)
	x = 8
	y = b + x
	S = m.G0
	z = 48
	e = S - z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 31
	af = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	F = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(F)%64) | base.I64_extend_i32_u(e+x)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(F)%64) | base.I64_extend_i32_u(e+16)
	T = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	g = 1
	goto a
j:
	l = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < l {
		goto o
	}
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	u = 8
	v = b + u
	P = m.G0
	w = 48
	d = P - w
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 31
	ad = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ae
	E = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(E)%64) | base.I64_extend_i32_u(d+u)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(E)%64) | base.I64_extend_i32_u(d+16)
	Q = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	g = 1
	goto a
i:
	k = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < k {
		goto p
	}
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	r = 8
	s = b + r
	L = m.G0
	t = 48
	c = L - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	ab = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(D)%64) | base.I64_extend_i32_u(c+r)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(D)%64) | base.I64_extend_i32_u(c+16)
	N = Fn1553(m, 1049406, c+32)
	a = m.M
	m.G0 = c + t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	g = 1
	goto a
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	g = h
	goto a
g:
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	g = h
	goto a
f:
	Y = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	g = h
	goto a
e:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	g = h
	goto a
c:
	p = o ^ -2147483648
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(j)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	goto b
}
func Fn1268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, F, G, f, l, H, j, I, e, n, J int32
	var o, p, k, K, L, N, O, P, c, Q, R, q, S, T, g, U int32
	var r, V, h, W, X, Y, Z, s, aa, d, t, ab, u, ac, ad, ae int32
	var v, af, ag, ah, ai, aj, ak, w, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, x, aw, i, ax, ay, az, aA, y, aB, z int32
	var aC int64
	A = m.G0
	b = A - 32
	m.G0 = b
	Fn1147(m, b+8, l1)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = C
h:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
b:
	m.G0 = b + 32
	return
i:
	d = b + 8
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch t + -3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 3:
		goto l
	}
c:
	as = Fn1233(m, c, t, 1102524, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
e:
	x = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aw != x {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if az == 0 {
		goto n
	}
	y = i
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	z = x
p:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	goto b
q:
	h = Fn1245(m, l1, b+31, 1103624)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Y == 0 {
		goto r
	}
	s = h
s:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if D != 1 {
		goto t
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if E != 34 {
		goto q
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(G)
	f = l1 + 12
	if F != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == -1 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != l {
		goto f
	}
	I = m.G0
	e = I - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = n << 1
	p = 8
	if uint32(p) < uint32(o) {
		goto u
	}
	k = p
v:
	Fn28(m, e+4, n, J, k)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K != 1 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	q = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	Fn1248(m, b+16, f, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q != 2 {
		goto i
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(P+j))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j + 1
	goto d
u:
	k = o
	goto v
w:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	m.G0 = e + 16
	goto f
y:
	r = g
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	aC = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aC
	goto y
r:
	Z = Fn1544(m, h, W, X)
	a = m.M
	Fn1867(m, h)
	a = m.M
	s = Z
	goto s
a:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(av)
	goto e
z:
	au = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(au)
	goto a
A:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (aq^25964|(ar^116))&65535 == 0 {
		goto z
	}
	goto c
l:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if an^1651335532|(ao^24932) != 0 {
		goto c
	}
	ap = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ap)
	goto a
j:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	v = c + 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if (ae^28265|(af^116))&65535 != 0 {
		goto B
	}
	ag = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ag)
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab == 1701667182 {
		u = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(u)
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac != 1819242338 {
		goto c
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ad)
	goto a
B:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if (ah^29811|(ai^114))&65535 == 0 {
		aj = 3
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aj)
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	w = c + 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (ak^28769|(al^112))&65535 != 0 {
		goto A
	}
	am = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(am)
	goto a
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aB)
	z = 0
	goto p
n:
	aA = Fn1544(m, i, ax, ay)
	a = m.M
	Fn1867(m, i)
	a = m.M
	y = aA
	goto o
}
func Fn1275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, d, ae, af, ag, ah, F, ai, aj, g, ak, G, al, l, am, an int32
	var ao, ap, H, aq, ar, as, I, h, J, at, r, au, e, K, av, L int32
	var N, s, aw, ax, ay, az, aA, aB, b, n, t, O, aC, aD, u, P int32
	var v, aE, aF, w, Q, x, aG, o, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var R, i, aP, S, j, T, aQ, y, aR, f, U, aS, V, W, z, aT int32
	var aU, aV, aW, aX, aY, c, p, A, X, aZ, a0, B, Y, C, a1, a2 int32
	var D, Z, E, a3, q, a4, a5, a6, a7, a8, a9, ba, bb, aa, k, ab int32
	var bc, ac, bd int32
	var be, bf, bg int64
	ad = m.G0
	d = ad - 32
	m.G0 = d
	Fn1147(m, d+8, l1)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae != 1 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = af
m:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
a:
	m.G0 = d + 32
	return
h:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ac)
	goto a
i:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto a
n:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(S)
	if aP != 1 {
		goto b
	}
	j = l1 + 12
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T == -1 {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if y != T {
		goto j
	}
	aR = m.G0
	f = aR - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = U << 1
	W = 8
	if uint32(W) < uint32(V) {
		goto o
	}
	z = W
p:
	Fn28(m, f+4, U, aS, z)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT != 1 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aU, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(as)
	I = 1
	if ar != I {
		goto c
	}
	h = l1 + 12
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J == -1 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != J {
		goto k
	}
	au = m.G0
	e = au - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = K << 1
	N = 8
	if uint32(N) < uint32(L) {
		goto s
	}
	s = N
t:
	Fn28(m, e+4, K, av, s)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw != 1 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, ax, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	l = Fn1245(m, l1, d+31, 1103640)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ao == 0 {
		goto w
	}
	H = l
x:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	goto a
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ag != 1 {
		goto y
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	switch ah + -102 {
	case 0:
		goto n
	default:
		goto v
	case 14:
		goto r
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 5
	F = d + 16
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	G = g
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	be = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(g))) = be
	goto A
w:
	ap = Fn1544(m, l, am, an)
	a = m.M
	Fn1867(m, l)
	a = m.M
	H = ap
	goto x
c:
	aB = m.G0
	b = aB - 32
	m.G0 = b
	n = l1 + 12
	t = 1103535
	O = 3
B:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aD)
	if aC != 1 {
		goto C
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P == -1 {
		o = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v != P {
		goto D
	}
	Fn32(m, n)
	a = m.M
D:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aE+v))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v + 1
	o = u
d:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if o&255 == aH {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aK = Fn1544(m, b+8, aI, aJ)
	a = m.M
	i = aK
e:
	m.G0 = b + 32
	if i != 0 {
		ab = i
		goto i
	}
	ac = I
	goto h
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aA+r))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r + 1
	goto c
s:
	s = L
	goto t
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = az
	m.G0 = e + 16
	goto k
F:
	i = 0
	goto e
E:
	R = O + -1
	if R != 0 {
		t = t + 1
		O = R
		goto B
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aO = Fn1544(m, b+8, aM, aN)
	a = m.M
	i = aO
	goto e
H:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	aL = Fn1550(m, b+8)
	a = m.M
	i = aL
	goto e
C:
	Fn1053(m, b+24, l1+24)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch aF + -254 {
	case 0:
		goto G
	case 1:
	default:
		goto H
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if Q == -1 {
		o = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x != Q {
		goto I
	}
	Fn32(m, n)
	a = m.M
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aG+x))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = x + 1
	o = w
	goto d
b:
	aY = m.G0
	c = aY - 32
	m.G0 = c
	p = l1 + 12
	A = 1103538
	X = 4
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(a0)
	if aZ != 1 {
		goto K
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y == -1 {
		q = B
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if C != Y {
		goto L
	}
	Fn32(m, p)
	a = m.M
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(a1+C))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C + 1
	q = B
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if q&255 == a4 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a7 = Fn1544(m, c+8, a5, a6)
	a = m.M
	k = a7
g:
	m.G0 = c + 32
	if k == 0 {
		ac = S
		goto h
	}
	ab = k
	goto i
j:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aX+y))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y + 1
	goto b
o:
	z = V
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aW
	m.G0 = f + 16
	goto j
N:
	k = 0
	goto g
M:
	aa = X + -1
	if aa != 0 {
		A = A + 1
		X = aa
		goto J
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bb = Fn1544(m, c+8, a9, ba)
	a = m.M
	k = bb
	goto g
P:
	bg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bg
	a8 = Fn1550(m, c+8)
	a = m.M
	k = a8
	goto g
K:
	Fn1053(m, c+24, l1+24)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch a2 + -254 {
	case 0:
		goto O
	case 1:
	default:
		goto P
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z == -1 {
		q = D
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != Z {
		goto Q
	}
	Fn32(m, p)
	a = m.M
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(a3+E))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = E + 1
	q = D
	goto f
}
func Fn1288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, x, ao, e, y, z, c, g, A, B, C, D, E, F, G int32
	var H, I, p, J, K, L, ap, aq, ar, as, at, au, av, N, O, q int32
	var h, r, s, aw, t, P, i, Q, R, ax, j, k, d, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ay, az, aA int32
	var aB, aC, aD, aE, ai, aj, u, v, l, aF, b, aG, n, aH, aI, aJ int32
	var aK, aL, aM, ak, aN, aO, aP, aQ, aR, f, al, am, an int32
	var aS, aT int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		return 0
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		return 0
	}
	x = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = o
	y = w
	z = base.B2i32(o != x)
	c = ao
	g = x
e:
	if z&1 == 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	h = g
	r = c
	s = e
h:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(h)+270)))
	if uint32(aw) <= uint32(r) {
		goto i
	}
	j = h
	k = r
	d = s
j:
	if d != 0 {
		goto k
	}
	u = k + 1
	v = j
b:
	l = j + k*12
	aF = m.G0
	b = aF - 16
	m.G0 = b
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aG == 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aH == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1734(m, b, b+8, 1105101, 1)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aI == 255 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aJ = Fn1550(m, b+8)
	a = m.M
	f = aJ
a:
	m.G0 = b + 16
	if f != 0 {
		an = f
		goto m
	}
	al = 0
	am = y + -1
	if am != 0 {
		e = al
		y = am
		z = 1
		c = u
		g = v
		goto e
	}
	an = al
m:
	return an
f:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = 0
	if c == A {
		q = e
		goto d
	}
	B = c & 7
	if B == 0 {
		p = e
		J = c
		goto o
	}
	C = B
	D = e
	E = c
p:
	F = -1
	G = E + F
	H = *(*int32)(unsafe.Add(a, uint32(D)+272))
	I = C + F
	if I != 0 {
		C = I
		D = H
		E = G
		goto p
	}
	p = H
	J = G
o:
	if uint32(c) < 8 {
		q = p
		goto d
	}
	K = p
	L = J
q:
	ap = *(*int32)(unsafe.Add(a, uint32(K)+272))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+272))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+272))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+272))
	at = *(*int32)(unsafe.Add(a, uint32(as)+272))
	au = *(*int32)(unsafe.Add(a, uint32(at)+272))
	av = *(*int32)(unsafe.Add(a, uint32(au)+272))
	N = *(*int32)(unsafe.Add(a, uint32(av)+272))
	O = L + -8
	if O != 0 {
		K = N
		L = O
		goto q
	}
	q = N
d:
	h = q
	r = A
	s = 0
	goto h
i:
	t = h
	P = s
r:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		goto n
	}
	Q = P + 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(t)+268)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(i)+270)))
	if uint32(ax) <= uint32(R) {
		t = i
		P = Q
		goto r
	}
	j = i
	k = R
	d = Q
	goto j
k:
	S = j + k<<2 + 276
	T = d & 7
	if T != 0 {
		goto s
	}
	ac = d
	ad = S
	ae = g
t:
	af = 0
	if uint32(d) < 8 {
		u = af
		v = ae
		goto b
	}
	ag = ac
	ah = ad
u:
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+272))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+272))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+272))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+272))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+272))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+272))
	ai = *(*int32)(unsafe.Add(a, uint32(aE)+272))
	aj = ag + -8
	if aj != 0 {
		ag = aj
		ah = ai + 272
		goto u
	}
	u = af
	v = ai
	goto b
s:
	U = d
	V = S
	W = T
v:
	X = -1
	Y = U + X
	Z = *(*int32)(unsafe.Add(a, uint32(V)))
	aa = Z + 272
	ab = W + X
	if ab != 0 {
		U = Y
		V = aa
		W = ab
		goto v
	}
	ac = Y
	ad = aa
	ae = Z
	goto t
l:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ak = Fn1159(m, n, aL, aM)
	a = m.M
	if ak != 0 {
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1734(m, b, b+8, 1105116, 1)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN != 255 {
		aT = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
		aO = Fn1550(m, b+8)
		a = m.M
		f = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l+140)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l+144)))
	aR = Fn1159(m, n, aP, aQ)
	a = m.M
	f = aR
	goto a
}
func Fn1360(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, c, h, S, e, T, s, F, t, U, V, u, G, v, W int32
	var o, X, Y, Z, aa, ab, ac, ad, ae, w, i, af, ag, f, ah, x int32
	var H, y, ai, aj, z, I, A, ak, p, al, am, an, ao, ap, aq, ar int32
	var as, at, au, J, av, aw, j, ax, K, d, ay, b, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, q, aO, aP, aQ, aR int32
	var aS, L, aT, aU, aV, aW, aX, aY, aZ, N, a0, a1, k, a2, l, a3 int32
	var a4, g, a5, B, O, C, a6, a7, D, P, E, a8, r, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, n int32
	var bi, bj, bk, bl, bm int64
	Q = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	h = c + 4
	S = m.G0
	e = S - 32
	m.G0 = e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(Q)
	if T != 1 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == -1 {
		o = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != F {
		goto k
	}
	Fn32(m, l0)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(U+t))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t + 1
	o = s
c:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(o)
f:
	m.G0 = e + 32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae != 0 {
		goto l
	}
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if w == 92 {
		goto n
	}
	if w == 34 {
		goto o
	}
	if uint32(w) < 32 {
		goto p
	}
g:
	l = c + 4
	a3 = 0
	a4 = m.G0
	g = a4 - 32
	m.G0 = g
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(a3)
	if a5 != 1 {
		goto q
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == -1 {
		r = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != O {
		goto r
	}
	Fn32(m, l0)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(a6+C))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C + 1
	r = B
d:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(r)
h:
	m.G0 = g + 32
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bg == 0 {
		goto m
	}
l:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = bh
a:
	m.G0 = c + 16
	return n
s:
	bi = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bi
	ac = Fn1550(m, e+8)
	a = m.M
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = Fn1544(m, e+8, Y, Z)
	a = m.M
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	goto f
j:
	Fn1053(m, e+24, l0+12)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	switch V + -254 {
	case 0:
		goto t
	case 1:
	default:
		goto s
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == -1 {
		o = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != G {
		goto u
	}
	Fn32(m, l0)
	a = m.M
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(W+v))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + 1
	o = u
	goto c
o:
	n = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16
	N = c + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto v
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i = c + 4
	af = 0
	ag = m.G0
	f = ag - 32
	m.G0 = f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(af)
	if ah != 1 {
		goto w
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == -1 {
		p = x
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != H {
		goto x
	}
	Fn32(m, l0)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ai+y))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + 1
	p = x
e:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(p)
i:
	m.G0 = f + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as != 1 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = at
	goto a
z:
	bj = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bj
	aq = Fn1550(m, f+8)
	a = m.M
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aq
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = Fn1544(m, f+8, am, an)
	a = m.M
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	goto i
w:
	Fn1053(m, f+24, l0+12)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch aj + -254 {
	case 0:
		goto A
	case 1:
	default:
		goto z
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == -1 {
		p = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A != I {
		goto B
	}
	Fn32(m, l0)
	a = m.M
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ak+A))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A + 1
	p = z
	goto e
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	switch au + -34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		goto g
	default:
	case 83:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 12
	J = c + 4
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	K = 4
	d = c + K
	ay = m.G0
	b = ay - 16
	m.G0 = b
	Fn1052(m, b+K, l0)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if az != 1 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aB)
b:
	m.G0 = b + 16
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aY != 1 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = aZ
	goto a
F:
	n = j
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	bk = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bk
	goto F
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	Fn1052(m, b+4, l0)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aD == 1 {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
		aF = 1
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aF)
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	Fn1052(m, b+4, l0)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aH == 1 {
		aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
		aJ = 1
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aJ)
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	Fn1052(m, b+4, l0)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aL == 1 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
		aN = 1
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aN)
		goto b
	}
	q = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(q)%32))+uint32(_consts[32]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(q)%32))+uint32(_consts[33]))))
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(aK<<(uint(q)%32))+uint32(_consts[33]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(aR<<(uint(q)%32))+uint32(_consts[32]))))
	L = base.I32_extend16_s(aO|aP)<<8 | aQ | aS
	if !(L < 0) {
		aT = 0
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aT)
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(L)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 12
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aW = Fn1544(m, b+4, aU, aV)
	a = m.M
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	goto b
G:
	n = k
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a0
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a2
	bl = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bl
	goto G
H:
	bm = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bm
	be = Fn1550(m, g+8)
	a = m.M
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = be
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = Fn1544(m, g+8, ba, bb)
	a = m.M
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bc
	goto h
q:
	Fn1053(m, g+24, l0+12)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	switch a7 + -254 {
	case 0:
		goto I
	case 1:
	default:
		goto H
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == -1 {
		r = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E != P {
		goto J
	}
	Fn32(m, l0)
	a = m.M
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(a8+E))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + 1
	r = D
	goto d
}
func Fn1367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, c, o, p, h, q, r, s, e, t, k, u, i, v int32
	var w, x, f, y, z, A, B, C, j, D, E, g, d int32
	var F, G, H, I, J, K int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(p-h) < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = 44
	*(*uint8)(unsafe.Add(a, uint32(q+h))) = uint8(r)
b:
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	k = Fn1151(m, c, l1, l2)
	a = m.M
	if k != 0 {
		d = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(u-i) < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 1
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 58
	*(*uint8)(unsafe.Add(a, uint32(v+i))) = uint8(w)
f:
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y == -1 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = Fn1151(m, c, z, A)
	a = m.M
	d = B
a:
	m.G0 = b + 16
	return d
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1150(m, b, c, 1105101, 1)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == 255 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b+8)))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto h
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = e
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto i
e:
	Fn1150(m, b, c, 1105116, 1)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x == 255 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b+8)))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto j
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = f
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto k
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(uint32(C-j) < 5) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 4
		D = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(D+j))) = 1819047278
		d = 0
		goto a
	}
	Fn1150(m, b, c, 1105095, 4)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if E == 255 {
		d = 0
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto l
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = g
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto m
}
func Fn1381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, p, P, q, r, s, d, t, j, Q, u, v, w, k, x int32
	var y, z, e, f, R, S, T, c, A, B int32
	var C, D, E, g, h, F, G, H, i, I, J, l, K, U, L, n int64
	var V, N, o int64
	O = m.G0
	b = O - 48
	m.G0 = b
	switch l4 {
	case 0:
		e = 1074276
		f = 38
		goto a
	case 1:
		goto e
	default:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	q = P
f:
	r = base.B2i32(q&255 == 43)
	s = l3 + r
	d = l4 - r
	if uint32(d) < 17 {
		goto g
	}
	w = d
	k = s
	g = 0
h:
	h = 0
	F = 10
	G = g & 4294967295
	H = F * G
	i = 32
	I = h * G
	J = int64(uint64(g) >> (uint(i) % 64))
	l = I + F*J
	K = H + l<<(uint(i)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h*J + (base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(I)))<<(uint(i)%64) | int64(uint64(l)>>(uint(i)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(H))) + (h*g + h)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if U != 0 {
		goto i
	}
	y = x + -48
	if uint32(y) < 10 {
		goto j
	}
c:
	e = 1074314
	f = 29
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	R = Fn117(m, b+28, e, f)
	a = m.M
	if R != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = V
	B = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 48
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	B = 0
	goto l
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch p + -43 {
	case 0, 2:
		e = 1074314
		f = 29
		goto a
	default:
		q = p
		goto f
	}
g:
	C = 0
	if d == 0 {
		o = C
		goto b
	}
	t = d
	j = s
	D = C
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = Q + -48
	if 9 < uint32(u) {
		goto c
	}
	E = D*10 + base.I64_extend_i32_u(u)
	v = t + -1
	if v != 0 {
		t = v
		j = j + 1
		D = E
		goto m
	}
	o = E
	goto b
d:
	e = 1074343
	f = 38
	goto a
j:
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	n = L + base.I64_extend_i32_u(y)
	if uint64(n) < uint64(L) {
		goto d
	}
	z = w + -1
	if z == 0 {
		o = n
		goto b
	}
	w = z
	k = k + 1
	g = n
	goto h
i:
	if 10 <= uint32((x+-48)&255) {
		goto c
	}
	goto d
k:
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 1107644
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1107628
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	N = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(N)%64) | base.I64_extend_i32_u(c+8)
	A = 16
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(A)<<(uint(N)%64) | base.I64_extend_i32_u(c)
	Fn92(m, 1050157, c+A, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, g, c, z, A, d, B, e, l, p, C, h, D, E, q, F int32
	var G, H, I, i, r, J, j, K, b, f, n, s, t, o, u, v int32
	var L, N int32
	var k, w, x int64
	y = m.G0
	g = y - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto c
	}
	r = 0
d:
	J = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	f = r
a:
	if f == 0 {
		goto e
	}
	if uint32(c) < uint32(f) {
		goto f
	}
	n = c - f
	if n == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, s, s+f, n)
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
e:
	m.G0 = g + 16
	return
h:
	j = 1063168
	K = m.G0
	b = K - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto i
	}
	if uint32(c) < uint32(c) {
		goto j
	}
	k = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = 0
l:
	if uint32(c) < uint32(d) {
		goto h
	}
	B = m.G0
	e = B - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c - d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A + d
	l = Fn1785(m, z, e+8, 1, e+4)
	a = m.M
	if l == 0 {
		goto m
	}
	if l == 76 {
		goto n
	}
	p = l
o:
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	h = -1
p:
	m.G0 = e + 16
	if h != -1 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if D == 1126152 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
r:
	E = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if H != 0 {
		i = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(q) << 32
	f = d
	goto a
s:
	r = i
	goto d
b:
	if uint32(i) < uint32(c) {
		d = i
		goto l
	}
	goto s
q:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(I)
	if h != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(1106796))<<32 | 2
	f = d
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	goto p
n:
	p = 8
	goto o
t:
	i = h + d
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	x = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	w = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	t = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	o = g + 4
	u = 1063372
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L != t {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn93(m, v, N, c, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn93(m, 0, v, c, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var n, b, o, p, i, q, j, r, f, g, s, k, t, u, c, v int32
	var h, l, w, x, y, d, e int64
	n = m.G0
	b = n - 32
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if o != 1 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	f = p
c:
	g = f & 255
	if g == 46 {
		goto g
	}
	if g == 69 {
		goto d
	}
	if g == 101 {
		goto d
	}
	if l2 == 0 {
		goto h
	}
	d = l3
	e = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
b:
	m.G0 = b + 32
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto b
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d = y
	e = 0
	goto a
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b+8)))
	c = Fn1864(m, 20)
	a = m.M
	if c != 0 {
		goto k
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 24
	Fn1053(m, b+i, l1+i)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch q + -254 {
	case 0:
		f = 0
		goto c
	case 1:
	default:
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(j)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(r)
	f = j
	goto c
h:
	h = 0
	l = h - l3
	if h <= l {
		goto l
	}
	d = l
	e = 2
	goto a
d:
	k = 0
	Fn1405(m, b+8, l1, l2, l3, k)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == k {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto b
g:
	Fn1404(m, b+8, l1, l2, l3, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto i
	}
	goto e
l:
	d = base.I64_reinterpret_f64(base.F64_convert_i64_u(l3)) | int64(-9223372036854775807-1)
	e = h
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto m
}
func Fn1409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, f, h, w, x, y, l, n, g, i, d, z, A, o, B int32
	var j, C, c, p, D, q, r, k, E, F, G, H, I, s, J, K int32
	var e, L, t int32
	var N, O, P int64
	var u float64
	v = m.G0
	b = v - 32
	m.G0 = b
	if l3 != 0 {
		goto e
	}
	if l4 != 0 {
		goto f
	}
e:
	f = l1 + 12
	h = l4
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if w != 1 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	i = 1
	d = x
b:
	if i == 0 {
		goto h
	}
	if uint32((d+-48)&255) < 10 {
		goto i
	}
h:
	if l2 != 0 {
		goto j
	}
	u = math.Float64frombits(uint64(0x8000000000000000))
k:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = u
	t = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 32
	return
c:
	t = 1
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14
	s = b + 8
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1053(m, b+24, l1+24)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch y + -254 {
	case 0:
		i = 0
		d = h
		goto b
	case 1:
		goto n
	default:
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto o
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(l)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(n)
	i = n
	d = l
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto p
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(A)
	if z != 1 {
		h = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == -1 {
		h = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != o {
		goto d
	}
	C = m.G0
	c = C - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = p << 1
	r = 8
	if uint32(r) < uint32(q) {
		goto q
	}
	k = r
r:
	Fn28(m, c+4, p, D, k)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 1 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = float64(0)
	goto k
d:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(I+j))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j + 1
	h = d
	goto a
q:
	k = q
	goto r
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	m.G0 = c + 16
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	L = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	P = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	goto t
}
func Fn1495(m *base.Module) int32 {
	a := m.M
	var n, o, b, p, q, r, f, s, t, g, u, h, v, w, i, x int32
	var y int32
	var j, z, c, e, d, k, l int64
	_ = p
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, _consts[23]))
	if j != 0 {
		l = j
		goto b
	}
	z = *(*int64)(unsafe.Add(a, _consts[24]))
	c = z
c:
	if c == -1 {
		goto d
	}
	p = 0
	e = c + 1
	d = *(*int64)(unsafe.Add(a, _consts[24]))
	q = base.B2i32(d == c)
	if d == c {
		goto e
	}
	k = d
f:
	*(*int64)(unsafe.Add(a, _consts[24])) = k
	if q == 0 {
		c = d
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = e
	l = e
b:
	r = 0
	*(*int64)(unsafe.Add(a, _consts[40])) = l
	f = Fn1125(m, 359)
	a = m.M
	if f == r {
		i = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(360))<<32 | base.I64_extend_i32_u(b+4)
	s = Fn1675(m, 1063061, b+8)
	a = m.M
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1136632
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 24
	Fn1676(m, b+16, b+28, 1063061, b+8)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if t != 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.T0[w].(func(*base.Module, int32))(m, h)
	a = m.M
	i = 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if x == 3 {
		goto h
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	Fn1588(m, b+16)
	a = m.M
h:
	m.G0 = b + 32
	return i
d:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = e
	goto f
}
func Fn1510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, i, j, k, l, n, o, p float32
	var y, q, z, A, b, c, B, r, s, C, t, d, D, e, u, F int32
	var E, v, G, w, H, x, I int32
	var J, K, L, N int64
	f = *(*float32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*float32)(unsafe.Add(a, uint32(l0+20)))
	if base.F32_eq(f, f)&base.F32_eq(g, g) == 0 {
		Fn80(m, 1070412, 43, 1108536)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*float32)(unsafe.Add(a, uint32(l0+32)))
		i = *(*float32)(unsafe.Add(a, uint32(l0+44)))
		if base.F32_eq(h, h)&base.F32_eq(i, i) == 0 {
			Fn80(m, 1070412, 43, 1108536)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			y = base.F32_lt(f, g)
			q = l0 + y*12
			j = *(*float32)(unsafe.Add(a, uint32(q+8)))
			z = base.F32_lt(h, i)
			if z != 0 {
				A = 36
			} else {
				A = 24
			}
			b = l0 + A
			k = *(*float32)(unsafe.Add(a, uint32(b+8)))
			if base.F32_eq(j, j)&base.F32_eq(k, k) == 0 {
				Fn80(m, 1070412, 43, 1108536)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				c = l0 + (y^1)*12
				l = *(*float32)(unsafe.Add(a, uint32(c+8)))
				if z != 0 {
					B = 24
				} else {
					B = 36
				}
				r = l0 + B
				n = *(*float32)(unsafe.Add(a, uint32(r+8)))
				if base.F32_eq(l, l)&base.F32_eq(n, n) == 0 {
					Fn80(m, 1070412, 43, 1108536)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					s = base.F32_lt(l, n)
					if s != 0 {
						C = b
					} else {
						C = c
					}
					t = base.F32_lt(j, k)
					if t != 0 {
						d = q
					} else {
						d = C
					}
					o = *(*float32)(unsafe.Add(a, uint32(d+8)))
					if t != 0 {
						D = c
					} else {
						D = b
					}
					if s != 0 {
						e = r
					} else {
						e = D
					}
					p = *(*float32)(unsafe.Add(a, uint32(e+8)))
					if base.F32_eq(o, o)&base.F32_eq(p, p) == 0 {
						Fn80(m, 1070412, 43, 1108536)
						a = m.M
						base.Wasm_trap_unreachable()
						for {
						}
					} else {
						if t != 0 {
							u = b
						} else {
							u = q
						}
						F = *(*int32)(unsafe.Add(a, uint32(u)+8))
						*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
						J = *(*int64)(unsafe.Add(a, uint32(u)))
						*(*int64)(unsafe.Add(a, uint32(l1))) = J
						E = base.F32_lt(o, p)
						if E != 0 {
							v = e
						} else {
							v = d
						}
						G = *(*int32)(unsafe.Add(a, uint32(v)+8))
						*(*int32)(unsafe.Add(a, uint32(l1)+20)) = G
						K = *(*int64)(unsafe.Add(a, uint32(v)))
						*(*int64)(unsafe.Add(a, uint32(l1)+12)) = K
						if E != 0 {
							w = d
						} else {
							w = e
						}
						H = *(*int32)(unsafe.Add(a, uint32(w)+8))
						*(*int32)(unsafe.Add(a, uint32(l1)+32)) = H
						L = *(*int64)(unsafe.Add(a, uint32(w)))
						*(*int64)(unsafe.Add(a, uint32(l1)+24)) = L
						if s != 0 {
							x = c
						} else {
							x = r
						}
						N = *(*int64)(unsafe.Add(a, uint32(x)))
						*(*int64)(unsafe.Add(a, uint32(l1)+36)) = N
						I = *(*int32)(unsafe.Add(a, uint32(x)+8))
						*(*int32)(unsafe.Add(a, uint32(l1)+44)) = I
						return
					}
				}
			}
		}
	}
}
func Fn1522(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var p, q, i, r, s, d, e, t, f, G, u, v, H, I, J, j int32
	var k, b, g, l, w, x, y, z, K, L, n, c, A, B, C, D int32
	var N, h, o, O, P int32
	var E, F int64
	if 4294967296 <= uint64(l0) {
		p = l1 + -8
		E = base.I64_div_u_s(l0, int64(100000000))
		q = base.I32_wrap_i64(E*4194967296 + l0)
		i = 10000
		r = base.I32_div_u_s(q, i)
		s = base.I32_rem_u_s(r, i)
		d = 65535
		e = 100
		t = base.I32_div_u_s(s&d, e)
		f = 1
		G = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(f)%32))+uint32(_consts[42]))))
		*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(G)
		u = q - r*i
		v = base.I32_div_u_s(u&d, e)
		H = int32(*(*uint16)(unsafe.Add(a, uint32(v<<(uint(f)%32))+uint32(_consts[42]))))
		*(*uint16)(unsafe.Add(a, uint32(l1+-4))) = uint16(H)
		I = int32(*(*uint16)(unsafe.Add(a, uint32((s-t*e)&d<<(uint(f)%32))+uint32(_consts[42]))))
		*(*uint16)(unsafe.Add(a, uint32(l1+-6))) = uint16(I)
		J = int32(*(*uint16)(unsafe.Add(a, uint32((u-v*e)&d<<(uint(f)%32))+uint32(_consts[42]))))
		*(*uint16)(unsafe.Add(a, uint32(l1+-2))) = uint16(J)
		j = p
		F = E
	} else {
		j = l1
		F = l0
	}
	k = base.I32_wrap_i64(F)
	if uint32(k) < 10000 {
		n = j
		c = k
	} else {
		b = j + -4
		g = k
		for {
			l = base.I32_div_u_s(g, int32(10000))
			w = g + l*-10000
			x = 100
			y = base.I32_div_u_s(w, x)
			z = 1
			K = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(z)%32))+uint32(_consts[42]))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(K)
			L = int32(*(*uint16)(unsafe.Add(a, uint32((w-y*x)<<(uint(z)%32))+uint32(_consts[42]))))
			*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(L)
			if 99999999 < uint32(g) {
				b = b + -4
				g = l
				continue
			}
			break
			break
		}
		n = b + 0
		c = l
	}
	if 99 < uint32(c) {
		A = n + -2
		B = 65535
		C = 100
		D = base.I32_div_u_s(c&B, C)
		N = int32(*(*uint16)(unsafe.Add(a, uint32((c-D*C)&B<<1)+uint32(_consts[42]))))
		*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(N)
		h = D
		o = A
	} else {
		h = c
		o = n
	}
	if 9 < uint32(h) {
		P = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[42]))))
		*(*uint16)(unsafe.Add(a, uint32(o+-2))) = uint16(P)
		return
	}
	O = h | 48
	*(*uint8)(unsafe.Add(a, uint32(o+-1))) = uint8(O)
	return
}
func Fn1526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b {
	default:
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, 1119578, 9)
		a = m.M
		return f
	case 1:
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = *(*int32)(unsafe.Add(a, uint32(h)+12))
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, 1119587, 10)
		a = m.M
		return j
	case 2:
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 1119597, 7)
		a = m.M
		return o
	case 3:
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		r = *(*int32)(unsafe.Add(a, uint32(q)+12))
		s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 1119604, 6)
		a = m.M
		return s
	case 4:
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 1119610, 8)
		a = m.M
		return w
	case 5:
		x = *(*int32)(unsafe.Add(a, uint32(l1)))
		y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		z = *(*int32)(unsafe.Add(a, uint32(y)+12))
		A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 1119618, 12)
		a = m.M
		return A
	case 6:
		B = *(*int32)(unsafe.Add(a, uint32(l1)))
		C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		D = *(*int32)(unsafe.Add(a, uint32(C)+12))
		E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 1119630, 11)
		a = m.M
		return E
	case 7:
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		H = *(*int32)(unsafe.Add(a, uint32(G)+12))
		I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 1119641, 10)
		a = m.M
		return I
	case 8:
		J = *(*int32)(unsafe.Add(a, uint32(l1)))
		K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		L = *(*int32)(unsafe.Add(a, uint32(K)+12))
		N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 1119651, 7)
		a = m.M
		return N
	case 9:
		O = *(*int32)(unsafe.Add(a, uint32(l1)))
		P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
		R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 1119658, 14)
		a = m.M
		return R
	}
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, y, z, A, B, C, D, E, j, d, g, F, k, l, n, o int32
	var e, p, q, r, s, t, u, h, f, v, i, G, w, b, H, I int32
	var x, J, K, L, N int32
	if 7 < uint32(l2) {
		goto d
	}
	c = 0
	if l2 == c {
		b = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 46 {
		goto b
	}
	if l2 == 1 {
		b = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z == 46 {
		goto b
	}
	if l2 == 2 {
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if A == 46 {
		goto b
	}
	if l2 == 3 {
		b = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if B == 46 {
		goto b
	}
	if l2 == 4 {
		b = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if C == 46 {
		goto b
	}
	if l2 == 5 {
		b = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if D == 46 {
		goto b
	}
	if l2 == 6 {
		b = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if E != 46 {
		b = c
		goto a
	}
b:
	b = 1
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	I = H | b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(I)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	K = *(*int32)(unsafe.Add(a, uint32(x)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, l1, l2)
	a = m.M
	return N
d:
	j = (l1 + 3) & -4
	if j == l1 {
		goto e
	}
	d = j - l1
	g = 0
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if F == 46 {
		goto b
	}
	k = g + 1
	if d != k {
		g = k
		goto f
	}
	l = l2 + -8
	if uint32(l) < uint32(d) {
		f = d
		goto c
	}
	n = d
	o = l
g:
	e = n
h:
	p = 16843008
	q = l1 + e
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 774778414
	t = *(*int32)(unsafe.Add(a, uint32(q+4)))
	u = -2139062144
	if (p-(r^s)|r)&(p-(t^s)|t)&u != u {
		f = e
		goto c
	}
	h = e + 8
	if uint32(h) <= uint32(o) {
		e = h
		goto h
	}
	f = h
c:
	v = 0
	if l2 == f {
		b = v
		goto a
	}
	i = f
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	if G == 46 {
		goto b
	}
	w = i + 1
	if l2 != w {
		i = w
		goto i
	}
	b = v
	goto a
e:
	n = 0
	o = l2 + -8
	goto g
}
func Fn1533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, h, e, f, i, s, j, t, k, g, u, v, l, n, o int32
	var w, x, y, z, A, B, C, c, d int32
	var p, q, D int64
	r = m.G0
	b = r - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch h {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, 1119732, 7)
	a = m.M
	if s != 0 {
		d = 1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	p = base.I64_extend_i32_u(int32(494))<<32 | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	t = Fn91(m, e, f, 1060432, b+8)
	a = m.M
	if t != 0 {
		goto b
	}
	k = h<<3 + -8
	g = j + 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, 1119739, 2)
	a = m.M
	if u != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	v = Fn91(m, e, f, 1060432, b+8)
	a = m.M
	if v != 0 {
		goto b
	}
	l = k + -8
	if l != 0 {
		k = l
		g = g + 8
		goto f
	}
	d = 0
a:
	m.G0 = b + 32
	return d
b:
	d = 1
	goto a
c:
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1119716
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1119701
	Fn1601(m, c+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(495))<<32 | D
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = Fn91(m, z, A, 1060432, b+8)
	a = m.M
	d = B
	goto a
e:
	q = base.I64_extend_i32_u(int32(495)) << 32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q | base.I64_extend_i32_u(n)
	o = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(n+o)
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = Fn91(m, w, x, 1060332, b+o)
	a = m.M
	d = y
	goto a
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, d, e, c, w, x, y, z, A, i, p, j, f, s, B, C int32
	var D, E, F, G, q, H, I, g, r, n, J, b, K, k, h, L int32
	var l int32
	var o, t, u, N int64
	v = m.G0
	d = v - 16
	m.G0 = d
	if l3 == 0 {
		goto c
	}
	e = l2
	c = l3
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, e, c)
	a = m.M
	if z == 0 {
		r = c
		goto d
	}
	A = 42
	i = 9
	p = Fn1864(m, i)
	a = m.M
	if p == 0 {
		goto f
	}
	base.MemoryCopy(m, p, int32(1124036), i)
	j = Fn1864(m, 12)
	a = m.M
	if j == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	f = Fn1864(m, 20)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int64)(unsafe.Add(a, uint32(d+8))) = base.I64_extend_i32_u(f)<<32 | 3
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 255 {
		goto i
	}
	switch s {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if E != 0 {
		k = e
		h = c
		goto a
	}
	l = d + 8
b:
	N = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
m:
	m.G0 = d + 16
	return
c:
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	goto m
a:
	if h != 0 {
		e = k
		c = h
		goto e
	}
	goto c
n:
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.T0[K].(func(*base.Module, int32))(m, q)
	a = m.M
	k = e
	h = c
	goto a
o:
	n = 1125172
	J = m.G0
	b = J - 32
	m.G0 = b
	if uint32(c) < uint32(g) {
		goto p
	}
	if uint32(c) < uint32(c) {
		goto q
	}
	o = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(g) <= uint32(c) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = e + r
	h = c - r
	goto a
h:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn27(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto s
	}
	l = 1125164
	goto b
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if I == 35 {
		k = e
		h = c
		goto a
	}
	l = d + 8
	goto b
l:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if H == 35 {
		goto n
	}
	l = d + 8
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if G == 35 {
		k = e
		h = c
		goto a
	}
	l = d + 8
	goto b
s:
	if uint32(c) < uint32(g) {
		goto o
	}
	r = g
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	u = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	t = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var C, b, l, n, D, h, o, i, p, q, j, e, r, s, t, u int32
	var E, v, c, F, G, H, I, J, K, L, w, d, N, O, P, Q int32
	var R, S int32
	var x, f, y, k, z, A, g, B float64
	C = m.G0
	b = C - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(n) <= uint32(l) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+h))))
	if 9 < uint32((o+-48)&255) {
		goto e
	}
	i = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = i
	if n != i {
		h = i
		goto d
	}
b:
	x = base.F64_convert_i64_u(l3)
	p = l4 >> 31
	q = l4 ^ p - p
	if uint32(q) < 309 {
		t = l4
		u = q
		k = x
		goto f
	}
	j = l4
	f = x
g:
	if base.F64_eq(f, float64(0)) != 0 {
		g = f
		goto c
	}
	if -1 < j {
		goto h
	}
	y = base.F64_div(f, float64(1e+308))
	e = j + 308
	r = e >> 31
	s = e ^ r - r
	if 309 <= uint32(s) {
		j = e
		f = y
		goto g
	}
	t = e
	u = s
	k = y
f:
	z = *(*float64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[43])))
	if -1 < t {
		goto i
	}
	g = base.F64_div(k, z)
c:
	if l2 != 0 {
		goto j
	}
	B = base.F64_neg(g)
k:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 16
	return
l:
	Fn1558(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
e:
	if o|32 == 101 {
		goto l
	}
	goto b
i:
	A = base.F64_mul(k, z)
	if base.F64_ne(base.F64_abs(A), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		g = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	L = m.G0
	w = 16
	d = L - w
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, d+8, N, O, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = Fn1544(m, b+4, Q, R)
	a = m.M
	m.G0 = d + w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	E = m.G0
	v = 16
	c = E - v
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, c+8, F, G, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = Fn1544(m, b+4, I, J)
	a = m.M
	m.G0 = c + v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	B = g
	goto k
}
func Fn1590(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, g, c, C, d, r, s, D, e, k, t, E, l, F, n, G int32
	var H, I, J, o, K, h, u, L, i, N, b, f, p, v, w, q int32
	var x, y, O, P int32
	var j, z, A int64
	B = m.G0
	g = B - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto d
	}
	u = 0
e:
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	f = u
a:
	if f == 0 {
		goto f
	}
	if uint32(c) < uint32(f) {
		goto g
	}
	p = c - f
	if p == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, v, v+f, p)
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
f:
	m.G0 = g + 16
	return
i:
	i = 1063168
	N = m.G0
	b = N - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto j
	}
	if uint32(c) < uint32(c) {
		goto k
	}
	j = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = 0
m:
	if uint32(c) < uint32(d) {
		goto i
	}
	r = 1
	s = c - d
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C + d
	k = Fn1785(m, r, e+8, r, e+4)
	a = m.M
	if k == 0 {
		goto n
	}
	if k == 76 {
		goto o
	}
	t = k
p:
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	l = -1
q:
	m.G0 = e + 16
	if l != -1 {
		o = l
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if F == 1126152 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
r:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n == 8 {
		o = s
		goto b
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if J != 0 {
		h = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(n) << 32
	f = d
	goto a
s:
	u = h
	goto e
c:
	if uint32(h) < uint32(c) {
		d = h
		goto m
	}
	goto s
b:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(K)
	if o != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(1127008))<<32 | 2
	f = d
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = E
	goto q
o:
	t = 8
	goto p
t:
	h = o + d
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	A = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	w = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	q = g + 4
	x = 1063372
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if O != w {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Fn93(m, y, P, c, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn93(m, 0, y, c, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, b, L, o, N, p, O, P, Q, g, q, r, R, c, s int32
	var S, t, h, T, u, U, v, w, x, V, y, z, A, i, W, j int32
	var k, l, d, e, X, f, B, C, D, n, Y, E, Z, aa, F, ab int32
	var ac, G, ad, ae, H, af, ag int32
	var I int64
	_, _, _ = J, P, X
	J = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(o)
	I = base.I64_extend_i32_u(o) << 32
	if L != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+12)
	Fn1628(m, b+4, b+31, 1062714, b+16)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N != 3 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[O].(func(*base.Module, int32))(m, p)
	a = m.M
h:
	P = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	q = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(q)
	if q != r {
		goto i
	}
	Fn1598(m, 0, g+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	return
a:
	ag = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(ag)
	goto c
j:
	Fn1628(m, b+16, b+31, 1125832, 157)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ae != 3 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.T0[af].(func(*base.Module, int32))(m, H)
	a = m.M
	goto a
k:
	Fn1626(m, b+16, b+31, 520, 1)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ac != 3 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.T0[ad].(func(*base.Module, int32))(m, G)
	a = m.M
	goto a
l:
	Fn1626(m, b+16, b+31, 520, 0)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aa != 3 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[ab].(func(*base.Module, int32))(m, F)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+12)
	Fn1628(m, b+4, b+31, 1062618, b+16)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y != 3 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[Z].(func(*base.Module, int32))(m, E)
	a = m.M
	goto c
m:
	R = m.G0
	c = R - 16
	m.G0 = c
	s = 3
	S = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	t = S + -1
	if uint32(t&255) < uint32(s) {
		n = t
		goto d
	}
	Fn1666(m, c+4, 1126696, 14)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != -1 {
		goto n
	}
	d = s
	e = 2
b:
	X = 0
	f = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if f != 0 {
		goto o
	}
	B = d
p:
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(B)
	if f == 0 {
		n = e
		goto d
	}
	C = -1
	if uint32(f) < 4 {
		goto q
	}
	D = C
r:
	n = D
d:
	m.G0 = c + 16
	switch n & 255 {
	case 0:
		goto l
	case 1:
		goto k
	case 2:
		goto j
	default:
		goto a
	}
i:
	m.G0 = g + 16
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch T + -1 {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
e:
	A = 1
	i = 0
	if h == i {
		d = A
		e = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = A
	k = i
	l = W
f:
	Fn1867(m, l)
	a = m.M
	d = j
	e = k
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V != 1819047270 {
		goto e
	}
	y = 2
	z = 1
	if h != 0 {
		j = y
		k = z
		l = x
		goto f
	}
	d = y
	e = z
	goto b
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U != 48 {
		goto e
	}
	v = 3
	w = 2
	if h != 0 {
		j = v
		k = w
		l = u
		goto f
	}
	d = v
	e = w
	goto b
o:
	B = f
	goto p
q:
	D = f + C
	goto r
}
func Fn1640(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, h, t, u, v, w, e, i, x, j, k, y, z, A int32
	var l, B, C, D, E, n, F, c, G int32
	var o, H, d, g, f, p, q int64
	_, _, _ = v, z, C
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l0 != 1 {
		goto b
	}
	Fn1628(m, b, b+15, 1127700, 243)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s != 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.T0[t].(func(*base.Module, int32))(m, h)
	a = m.M
c:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[47])) = e + 8
	m.G0 = b + 16
	return e
e:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 189
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1127588
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1127684
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[23]))
	if base.B2i32(o == 0) == u {
		q = o
		goto f
	}
	H = *(*int64)(unsafe.Add(a, _consts[24]))
	d = H
g:
	if d == -1 {
		goto e
	}
	v = 0
	g = d + 1
	f = *(*int64)(unsafe.Add(a, _consts[24]))
	w = base.B2i32(f == d)
	if f == d {
		goto h
	}
	p = f
i:
	*(*int64)(unsafe.Add(a, _consts[24])) = p
	if w == 0 {
		d = f
		goto g
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = g
	q = g
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	e = Fn1641(m, q, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	if i != 0 {
		j = i
		goto j
	}
	x = Fn1642(m)
	a = m.M
	j = x
j:
	k = 1
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	if y == 1137776 {
		goto k
	}
	z = Fn1824(m, 1137776)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	l = A + j<<2
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == k {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	C = 38
	D = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	E = D | 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(E)
l:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	if 0 <= n {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = g
	goto i
}
func Fn1649(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, c, d, f, v, w, g, x, h, y, i, j, z, A, B, k int32
	var C, D, E, F, l, n, o, p, b, e, q, G, H, r, I, J int32
	var s, t int64
	_, _ = A, D
	u = m.G0
	c = u - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	if f < 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	if v != 0 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	t = *(*int64)(unsafe.Add(a, _consts[23]))
	if t == 0 {
		goto f
	}
	if t == s {
		goto b
	}
e:
	Fn1628(m, c+4, c+15, 1126240, 171)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w != 3 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
g:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[47])) = d + 8
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p + -1
	if p != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto c
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == q {
		goto c
	}
	Fn1867(m, e)
	a = m.M
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if H == 2 {
		goto i
	}
	if b == -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + -1
	if r != 1 {
		goto a
	}
	Fn1867(m, b)
	a = m.M
a:
	Fn1868(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.T0[I].(func(*base.Module, int32))(m, o)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if J != 0 {
		Fn1868(m, o)
		a = m.M
	}
	m.G0 = c + 16
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[48]))
	if h != 0 {
		i = h
		goto j
	}
	y = Fn1642(m)
	a = m.M
	i = y
j:
	j = 1
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if z == 1137776 {
		goto k
	}
	A = Fn1824(m, 1137776)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, _consts[50]))
	k = B + i<<2
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C == j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	D = 38
	E = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	F = E | 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(F)
l:
	goto h
f:
	*(*int64)(unsafe.Add(a, _consts[23])) = s
	goto b
i:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, o, w, I, J, K, f, e, d, x, y, p, z, q, A int32
	var L, B, C, g, r, s, h, D, t, i, N, b, O, P, Q, j int32
	var R, c, k int32
	var l, E, F, n, G, H int64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(u) <= 1 {
		goto f
	}
	f = 0
a:
	e = f + base.B2i32(uint32(u) < 2)&v
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(d) < uint32(e) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = x + e
	if e != d {
		goto h
	}
	r = 0
	s = e
	h = y
d:
	D = 255
	t = d - s
	switch t {
	case 0:
		k = D
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
c:
	k = 9
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + t
	return
f:
	if v&1 != 0 {
		f = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch w {
	case 0:
		f = w
		goto a
	case 1:
		goto k
	default:
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if I == 46 {
		goto l
	}
	f = 0
	goto a
e:
	f = 1
	goto a
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 46 {
		f = 0
		goto a
	}
	goto e
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if J == 47 {
		goto e
	}
	f = 0
	goto a
g:
	j = 1126956
	R = m.G0
	c = R - 32
	m.G0 = c
	if uint32(d) < uint32(e) {
		goto m
	}
	if uint32(d) < uint32(d) {
		goto n
	}
	n = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e) <= uint32(d) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P != 46 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if Q != 46 {
		goto c
	}
	k = 8
	goto b
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if O == 46 {
		k = D
		goto b
	}
	goto c
p:
	i = 1126940
	N = m.G0
	b = N - 32
	m.G0 = b
	if uint32(d) < uint32(g) {
		goto q
	}
	if uint32(d) < uint32(d) {
		goto r
	}
	l = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(g) <= uint32(d) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = x
	z = e
	q = 0
t:
	A = p + d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(A+-1))))
	if L == 47 {
		goto u
	}
	B = 1
	C = z + B
	if d != C {
		p = p + -1
		z = C
		q = q + B
		goto t
	}
	r = 0
	s = e
	h = y
	goto d
u:
	g = d - q
	if uint32(d) < uint32(g) {
		goto p
	}
	r = 1
	s = g
	h = A
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	E = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	H = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	G = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1656(m *base.Module, l0 int32) {
	a := m.M
	var v, w, x, e, y, z, j, f, g, k, b, l, n, o, h, p int32
	var q, A, i, B, r, c, s, t, C, D, u, E, d int32
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if x == v {
		g = 1136352
		goto b
	}
	e = 1136352
	y = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	switch y {
	default:
		j = e
	case 1:
		goto c
	case 2:
		goto d
	}
e:
	f = j
f:
	if f == 0 {
		goto g
	}
	g = f
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if k == 0 {
		goto a
	}
	b = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + -1
	if l != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b == -1 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + -1
	if p == 1 {
		Fn1868(m, b)
		a = m.M
	}
i:
	if h == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q == 0 {
		goto j
	}
	m.T0[q].(func(*base.Module, int32))(m, h)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A != 0 {
		Fn1868(m, h)
		a = m.M
	}
	if n != 0 {
		b = n
		goto h
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto k
	}
	c = i
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.T0[C].(func(*base.Module, int32))(m, s)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if D != 0 {
		Fn1868(m, s)
		a = m.M
	}
	u = c + 8
	if u != i+r<<3 {
		c = u
		goto l
	}
k:
	if B != 0 {
		Fn1868(m, i)
		a = m.M
	}
	return
g:
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(526))<<32 | base.I64_extend_i32_u(d+15)
	Fn92(m, 1049856, d, 1125304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 0
	goto e
c:
	Fn1645(m, e, 523)
	a = m.M
	z = 0
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(z)
	f = e
	goto f
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, d, s, D, E, F, t, u, G, H, I, h, c, v, J, f int32
	var k, w, K, e, L, l, x, N, O, P, Q, y, n, i, R, b int32
	var z, S, T int32
	var U, j, A, B, g, o, p, q, r int64
	C = m.G0
	d = C - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l3) <= uint32(s-D) {
		t = s
		goto a
	}
	Fn1590(m, d+8, l1)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E == 255 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
b:
	m.G0 = d + 16
	return
a:
	if uint32(t) <= uint32(l3) {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, G+u, l2, l3)
h:
	H = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u + l3
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = F
	goto a
g:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(I)
	if l3 == 0 {
		goto c
	}
	h = l2
	c = l3
i:
	v = 1
	J = m.G0
	f = J - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	k = Fn1785(m, v, f+8, v, f+4)
	a = m.M
	if k == 0 {
		goto j
	}
	if k == 76 {
		goto k
	}
	w = k
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	e = -1
m:
	m.G0 = f + 16
	if e != -1 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if L == 1126152 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
o:
	l = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(l)
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if P != 0 {
		y = h
		n = c
		goto d
	}
	z = d + 8
p:
	g = *(*int64)(unsafe.Add(a, uint32(z)))
	o = int64(uint64(g) >> 32)
	if g&255 == 0 {
		goto q
	}
	p = o
	q = g
	r = g
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = r&4294967040 | p<<32 | q&255
r:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(T)
	goto b
s:
	S = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	goto r
t:
	i = 1128664
	R = m.G0
	b = R - 32
	m.G0 = b
	if uint32(c) < uint32(e) {
		goto u
	}
	if uint32(c) < uint32(c) {
		goto v
	}
	j = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(e) <= uint32(c) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = 0
	q = 255
	r = 0
	goto e
d:
	if n != 0 {
		h = y
		c = n
		goto i
	}
	goto c
n:
	Q = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if e != 0 {
		goto x
	}
	z = 1127384
	goto p
j:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = K
	goto m
k:
	w = 8
	goto l
x:
	if uint32(c) < uint32(e) {
		goto t
	}
	y = h + e
	n = c - e
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	B = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	A = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if o == 8 {
		goto s
	}
	p = o
	q = g
	r = g
	goto e
}
func Fn1675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, b, B, o, C, j, D, E, p, k, f, d, l, q, r int32
	var F, s, t, G, c, H, u, I, v, J, w, h, x, e, K, L int32
	var y, i, N, g, z int32
	var O int64
	n = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if B == n {
		i = n
		goto a
	}
	o = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if C == o {
		f = 1136344
		goto d
	}
	j = 1136344
	D = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	switch D {
	default:
		p = j
	case 1:
		goto e
	case 2:
		goto f
	}
g:
	k = p
h:
	if k == 0 {
		i = o
		goto a
	}
	f = k
d:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if d == l {
		i = l
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	if q == r {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 255
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 12
	F = Fn91(m, b, 1125480, l0, l1)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F == 0 {
		goto j
	}
	t = 255
	if s&t != t {
		goto k
	}
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1125376
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1125464
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	z = 1125320
	Fn77(m, 0, g+8, z, g+12, z, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return i
f:
	p = 0
	goto g
e:
	Fn1645(m, j, 522)
	a = m.M
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(E)
	k = j
	goto h
b:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(w)
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + -1
	if x != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if K == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Fn1867(m, L)
	a = m.M
l:
	if e == -1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y + -1
	if y != 1 {
		goto c
	}
	Fn1867(m, e)
	a = m.M
c:
	i = 1
	goto a
k:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 3 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.T0[J].(func(*base.Module, int32))(m, v)
	a = m.M
	goto b
j:
	if s&255 != 3 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.T0[I].(func(*base.Module, int32))(m, u)
	a = m.M
	goto b
}
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, c, z, A, l, B, n, C, D, o, p, E, d, F int32
	var q, G, h, H, r, I, s, J, f, t, K, u, e int32
	var v, L, g, j, i, w, k, N, O, P int64
	_ = z
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	v = *(*int64)(unsafe.Add(a, _consts[23]))
	if v != 0 {
		k = v
		goto b
	}
	L = *(*int64)(unsafe.Add(a, _consts[24]))
	g = L
c:
	if g == -1 {
		goto d
	}
	z = 0
	j = g + 1
	i = *(*int64)(unsafe.Add(a, _consts[24]))
	A = base.B2i32(i == g)
	if i == g {
		goto e
	}
	w = i
f:
	*(*int64)(unsafe.Add(a, _consts[24])) = w
	if A == 0 {
		g = i
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = j
	k = j
b:
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	if k == N {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(l)
	if l != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	C = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	D = Fn91(m, b+16, 1125504, l2, l3)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D == 0 {
		goto j
	}
	p = 255
	if o&p != p {
		goto k
	}
	E = m.G0
	d = E - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1125376
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1125464
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = m.G0
	u = 16
	e = K - u
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(e))) = 1126760
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(u)<<32 | base.I64_extend_i32_u(e)
	Fn92(m, 1050220, e+8, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = 16
	J = m.G0
	f = J - s
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + s
	t = 1125320
	Fn77(m, 0, f+8, t, f+12, t, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = j
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	goto i
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	if r != 0 {
		goto m
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
m:
	m.G0 = b + 32
	return
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto a
j:
	if o&255 != 3 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.T0[G].(func(*base.Module, int32))(m, q)
	a = m.M
	goto a
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, c, z, A, l, B, n, C, D, o, p, E, d, F int32
	var q, G, h, H, r, I, s, J, f, t, K, u, e int32
	var v, L, g, j, i, w, k, N, O, P int64
	_ = z
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	v = *(*int64)(unsafe.Add(a, _consts[23]))
	if v != 0 {
		k = v
		goto b
	}
	L = *(*int64)(unsafe.Add(a, _consts[24]))
	g = L
c:
	if g == -1 {
		goto d
	}
	z = 0
	j = g + 1
	i = *(*int64)(unsafe.Add(a, _consts[24]))
	A = base.B2i32(i == g)
	if i == g {
		goto e
	}
	w = i
f:
	*(*int64)(unsafe.Add(a, _consts[24])) = w
	if A == 0 {
		g = i
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = j
	k = j
b:
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	if k == N {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(l)
	if l != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	C = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	D = Fn91(m, b+16, 1125528, l2, l3)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D == 0 {
		goto j
	}
	p = 255
	if o&p != p {
		goto k
	}
	E = m.G0
	d = E - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1125376
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1125464
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = m.G0
	u = 16
	e = K - u
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(e))) = 1126760
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(u)<<32 | base.I64_extend_i32_u(e)
	Fn92(m, 1050220, e+8, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = 16
	J = m.G0
	f = J - s
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + s
	t = 1125320
	Fn77(m, 0, f+8, t, f+12, t, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = j
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	goto i
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	if r != 0 {
		goto m
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
m:
	m.G0 = b + 32
	return
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto a
j:
	if o&255 != 3 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.T0[G].(func(*base.Module, int32))(m, q)
	a = m.M
	goto a
}
func Fn1689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, G, k int64
	var H, s, e, I, t, c, b, J, h, K, i, L, j, N, l, d int32
	var u, v, w, x, n, y, z, A, o, B, C, O, f, p, P, Q int32
	var R, g, q, D, S, T, E, U, V, F, W int32
	r = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if H != 0 {
		k = r
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = Fn1766(m, I)
	a = m.M
	if t == s {
		goto d
	}
	c = t
g:
	b = c + 9
	if b&3 == 0 {
		d = b
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J != 0 {
		goto h
	}
	p = b - b
i:
	switch p + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	g = p + 1
	q = Fn1865(m, g)
	a = m.M
	if q == 0 {
		goto l
	}
	if g == 0 {
		goto m
	}
	base.MemoryCopy(m, q, b, g)
m:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	if D < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
o:
	k = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	return
d:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(U)
	V = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F == V {
		k = r
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	if W == 1126152 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = base.I64_extend_i32_u(F) << 32
	goto o
f:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = Fn1766(m, T)
	a = m.M
	if E != 0 {
		c = E
		goto g
	}
	goto d
k:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if Q == 11822 {
		goto f
	}
	goto e
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P != 46 {
		goto e
	}
	goto f
b:
	p = f - b
	goto i
a:
	u = d + -5
	v = d + -4
q:
	w = 4
	x = u + w
	n = v + w
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = n
		goto q
	}
	A = x
	o = n
r:
	B = 1
	C = A + B
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O != 0 {
		A = C
		o = o + B
		goto r
	}
	f = C
	goto b
h:
	h = c + 10
	if h&3 == 0 {
		d = h
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		f = h
		goto b
	}
	i = c + 11
	if i&3 == 0 {
		d = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		f = i
		goto b
	}
	j = c + 12
	if j&3 == 0 {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 0 {
		f = j
		goto b
	}
	l = c + 13
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
	goto a
l:
	Fn1632(m, g, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, e, J, g, K, r, h, c, L, f, n, s, N, d, O, o int32
	var t, P, Q, R, S, u, p, T, v, U, i, j, V, b, w, x int32
	var y, W, z, X, q int32
	var k, A, B, l, C, D, E, F, G, H int64
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != 0 {
		goto f
	}
	r = -1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	if l2 == 0 {
		v = r
		goto a
	}
	h = l1
	c = l2
g:
	L = m.G0
	f = L - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	n = Fn1785(m, 2, f+8, 1, f+4)
	a = m.M
	if n == 0 {
		goto h
	}
	if n == 76 {
		goto i
	}
	s = n
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	d = -1
k:
	m.G0 = f + 16
	if d != -1 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == 1126152 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
m:
	o = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(o)
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if R != 0 {
		u = h
		p = c
		goto b
	}
	w = e + 8
n:
	l = *(*int64)(unsafe.Add(a, uint32(w)))
	C = int64(uint64(l) >> 32)
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l&255 != 0 {
		goto c
	}
	if C != 8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x + 1
	q = 0
d:
	m.G0 = e + 16
	return q
e:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y + 1
	G = 255
	H = E & G
	if H == G {
		q = 0
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 3 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.T0[X].(func(*base.Module, int32))(m, z)
	a = m.M
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = F&4294967040 | D<<32 | H
	q = 1
	goto d
p:
	j = 1128664
	V = m.G0
	b = V - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto q
	}
	if uint32(c) < uint32(c) {
		goto r
	}
	k = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G0
	i = U - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(i+15)
	Fn92(m, 1050220, i, 1128648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = v
	D = 0
	E = 255
	F = 0
	goto e
t:
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = T
	goto a
b:
	if p != 0 {
		h = u
		c = p
		goto g
	}
	goto t
l:
	S = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto u
	}
	w = 1127384
	goto n
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = N
	goto k
i:
	s = 8
	goto j
u:
	if uint32(c) < uint32(d) {
		goto p
	}
	u = h + d
	p = c - d
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	B = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	A = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = x
	D = C
	E = l
	F = l
	goto e
}
func Fn1711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, d, p, c, q, r, s, C, e, f, t, D, g, u, E int32
	var F, h, i, v, G, j, w, x, H, I, k, l, y, J, n, z int32
	var A, K, o int32
	B = m.G0
	b = B - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&33554432 != 0 {
		goto b
	}
	if p&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) < 10 {
		e = 3
		f = c
		goto d
	}
	q = 1
	r = 100
	s = base.I32_div_u_s(c, r)
	C = int32(*(*uint16)(unsafe.Add(a, uint32((c-s*r)&255<<(uint(q)%32))+uint32(_consts[7]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(C)
	e = q
	f = s
d:
	if c == 0 {
		goto e
	}
	if f == 0 {
		g = e
		goto f
	}
e:
	t = e + -1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(b+11+t))) = uint8(D)
	g = t
f:
	u = 1
	E = Fn109(m, l1, u, u, 0, b+11+g, g^3)
	a = m.M
	o = E
a:
	m.G0 = b + 16
	return o
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = 0
	l = I
g:
	y = 15
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l&y)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+k+1))) = uint8(J)
	n = k + -1
	z = int32(uint32(l)>>4) & y
	if z != 0 {
		k = n
		l = z
		goto g
	}
	A = 2
	K = Fn109(m, l1, 1, 1074381, A, b+14+n+A, 0-n)
	a = m.M
	o = K
	goto a
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = 0
	i = F
h:
	v = 15
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i&v)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+h+1))) = uint8(G)
	j = h + -1
	w = int32(uint32(i)>>4) & v
	if w != 0 {
		h = j
		i = w
		goto h
	}
	x = 2
	H = Fn109(m, l1, 1, 1074381, x, b+9+j+x, 0-j)
	a = m.M
	o = H
	goto a
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, j, o, p, q, r, D, b, k, s, E, g, F, t, G int32
	var u, H, c, l, v, I, n, J, w, K, x, L, e, f, y, z int32
	var d, N, O, A, B int32
	var C int64
	_ = J
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != j {
		goto c
	}
	if uint32(h) <= uint32(l3) {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(i) < uint32(j) {
		e = i
		f = j
		goto a
	}
	p = 0
	q = 2147483647
	if uint32(h) < uint32(q) {
		goto e
	}
	r = q
f:
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	k = Fn1783(m, p, b+8, 1, b+4)
	a = m.M
	if k == 0 {
		goto g
	}
	if k == 76 {
		goto h
	}
	s = k
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	g = -1
j:
	m.G0 = b + 16
	if g != -1 {
		goto k
	}
	F = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if G == 1126152 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
l:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	if t == 8 {
		e = 0
		f = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
a:
	y = o + e
	z = f - e
	if uint32(l3) < uint32(z) {
		goto m
	}
	d = z
n:
	if d != 1 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(N)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	O = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	A = d + e
	if uint32(A) < uint32(f) {
		goto p
	}
	B = f
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g
	e = p
	f = g
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	u = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	l = Fn1783(m, u, c+8, 1, c+4)
	a = m.M
	if l == u {
		goto r
	}
	if l == 76 {
		goto s
	}
	v = l
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	n = -1
u:
	m.G0 = c + 16
	if n == -1 {
		goto v
	}
	x = n
	C = 255
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(x)<<32 | C
	return
e:
	r = h
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = E
	goto j
h:
	s = 8
	goto i
x:
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	return
v:
	J = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if K == 1126152 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
y:
	if w == 8 {
		goto x
	}
	x = w
	C = 0
	goto w
r:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = I
	goto u
s:
	v = 8
	goto t
o:
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, l2, y, d)
	goto b
m:
	d = l3
	goto n
p:
	B = A
	goto q
}
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, z, A, B, C, e, aa, ab, ac, ad, k, l, D, E, F, G int32
	var n, ae, H, I, f, J, o, K, af, b, p, L, N, ag, O, P int32
	var q, r, ah, ai, aj, ak, al, am, Q, R, h, g, i, an, c, S int32
	var ao, d, s, T, U, ap, V, W, t, u, aq, ar, as, at, au, av int32
	var j, v, aw, w, x, X, Y, Z, ax int32
	if l3 != 0 {
		goto d
	}
	Z = 0
e:
	ax = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	return
d:
	y = l3 & 3
	z = 0
	if uint32(l3) < 4 {
		D = z
		E = z
		goto f
	}
	A = 0
	B = A
	C = A
	e = l2 + 28
g:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	ac = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	ad = *(*int32)(unsafe.Add(a, uint32(e+-24)))
	k = aa + (ab + (ac + (ad + B)))
	l = C + 4
	if l3&268435452 != l {
		B = k
		C = l
		e = e + 32
		goto g
	}
	if y == 0 {
		f = k
		goto h
	}
	D = k
	E = l
f:
	F = D
	G = y
	n = E<<3 + l2 + 4
i:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	H = ae + F
	I = G + -1
	if I != 0 {
		F = H
		G = I
		n = n + 8
		goto i
	}
	f = H
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(J-o) {
		Q = o
		R = J
		goto b
	}
	K = 1
	af = m.G0
	b = af - 16
	m.G0 = b
	p = f + o
	if uint32(f) <= uint32(p) {
		goto j
	}
	L = 0
	Fn27(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = l2
	g = Q
	i = R
k:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(c) <= uint32(i-g) {
		goto l
	}
	S = 1
	ao = m.G0
	d = ao - 16
	m.G0 = d
	s = c + g
	if uint32(c) <= uint32(s) {
		goto m
	}
	T = 0
	Fn27(m, T, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = am
	R = al
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = 8
	P = N << 1
	if uint32(p) < uint32(P) {
		goto o
	}
	q = p
p:
	if uint32(q) < uint32(O) {
		goto q
	}
	r = q
r:
	Fn1617(m, b+4, N, ag, r, K, K)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != 1 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	q = P
	goto p
q:
	r = O
	goto r
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	m.G0 = b + 16
	goto n
t:
	Z = f
	goto e
a:
	X = w + c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	Y = h + 8
	if Y != l2+l3<<3 {
		h = Y
		g = X
		i = x
		goto k
	}
	goto t
c:
	if c == 0 {
		w = j
		x = v
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, aw+j, an, c)
	w = j
	x = v
	goto a
l:
	if c == 0 {
		w = g
		x = i
		goto a
	}
	j = g
	v = i
	goto c
u:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = av
	v = au
	goto c
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = 8
	W = U << 1
	if uint32(s) < uint32(W) {
		goto v
	}
	t = s
w:
	if uint32(t) < uint32(V) {
		goto x
	}
	u = t
y:
	Fn1617(m, d+4, U, ap, u, S, S)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq != 1 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	t = W
	goto w
x:
	u = V
	goto y
z:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = at
	m.G0 = d + 16
	goto u
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, z, A, B, C, e, Z, aa, ab, ac, k, l, D, E, F, G int32
	var n, ad, H, I, g, J, o, K, ae, b, p, L, N, af, O, P int32
	var q, r, ag, ah, ai, aj, ak, al, Q, R, h, f, i, am, c, S int32
	var an, d, s, T, U, ao, V, W, t, u, ap, aq, ar, as, at, au int32
	var j, v, av, w, x, X, Y, aw int32
	if l3 == 0 {
		goto b
	}
	y = l3 & 3
	z = 0
	if uint32(l3) < 4 {
		D = z
		E = z
		goto e
	}
	A = 0
	B = A
	C = A
	e = l2 + 28
f:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	ac = *(*int32)(unsafe.Add(a, uint32(e+-24)))
	k = Z + (aa + (ab + (ac + C)))
	l = B + 4
	if l3&268435452 != l {
		B = l
		C = k
		e = e + 32
		goto f
	}
	if y == 0 {
		g = k
		goto g
	}
	D = l
	E = k
e:
	F = y
	G = E
	n = D<<3 + l2 + 4
h:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	H = ad + G
	I = F + -1
	if I != 0 {
		F = I
		G = H
		n = n + 8
		goto h
	}
	g = H
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) <= uint32(J-o) {
		Q = o
		R = J
		goto c
	}
	K = 1
	ae = m.G0
	b = ae - 16
	m.G0 = b
	p = g + o
	if uint32(g) <= uint32(p) {
		goto i
	}
	L = 0
	Fn27(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aw = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aw)
	return
c:
	h = l2
	f = Q
	i = R
j:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(c) <= uint32(i-f) {
		goto k
	}
	S = 1
	an = m.G0
	d = an - 16
	m.G0 = d
	s = c + f
	if uint32(c) <= uint32(s) {
		goto l
	}
	T = 0
	Fn27(m, T, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = al
	R = ak
	goto c
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = 8
	P = N << 1
	if uint32(p) < uint32(P) {
		goto n
	}
	q = p
o:
	if uint32(q) < uint32(O) {
		goto p
	}
	r = q
q:
	Fn1617(m, b+4, N, af, r, K, K)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag != 1 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27(m, ah, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = P
	goto o
p:
	r = O
	goto q
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	m.G0 = b + 16
	goto m
a:
	X = w + c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	Y = h + 8
	if Y != l2+l3<<3 {
		h = Y
		f = X
		i = x
		goto j
	}
	goto b
d:
	if c == 0 {
		w = j
		x = v
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, av+j, am, c)
	w = j
	x = v
	goto a
k:
	if c == 0 {
		w = f
		x = i
		goto a
	}
	j = f
	v = i
	goto d
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = au
	v = at
	goto d
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = 8
	W = U << 1
	if uint32(s) < uint32(W) {
		goto t
	}
	t = s
u:
	if uint32(t) < uint32(V) {
		goto v
	}
	u = t
w:
	Fn1617(m, d+4, U, ao, u, S, S)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 1 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, aq, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = W
	goto u
v:
	u = V
	goto w
x:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = as
	m.G0 = d + 16
	goto s
}
func Fn1733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, u, b, v, w, k, x, l, y, z, A, B, n, C, D int32
	var e, o, E, p, d, F, g int32
	var q, G, f, i, h, r, j, H, I, s int64
	_ = v
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	q = *(*int64)(unsafe.Add(a, _consts[23]))
	if q != 0 {
		j = q
		goto a
	}
	G = *(*int64)(unsafe.Add(a, _consts[24]))
	f = G
b:
	if f == -1 {
		goto c
	}
	v = 0
	i = f + 1
	h = *(*int64)(unsafe.Add(a, _consts[24]))
	w = base.B2i32(h == f)
	if h == f {
		goto d
	}
	r = h
e:
	*(*int64)(unsafe.Add(a, _consts[24])) = r
	if w == 0 {
		f = h
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = i
	j = i
a:
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	if j == H {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(k)
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = j
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	Fn1590(m, c+8, b+20)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 255 {
		goto j
	}
	s = I
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n != 0 {
		goto l
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
l:
	m.G0 = c + 16
	return
i:
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(g+15)
	Fn92(m, 1050220, g, 1128496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	E = m.G0
	p = 16
	d = E - p
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(d))) = 1126760
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(p)<<32 | base.I64_extend_i32_u(d)
	Fn92(m, 1050220, d+8, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 7
	o = 1125320
	Fn77(m, 0, e+8, o, e+12, o, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == -1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	goto h
j:
	s = 255
	goto k
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, e, h, B, i, c, C, f, n, u, D, d, E, o, v, F int32
	var G, H, I, w, p, J, j, k, K, b, x, L, N int32
	var l, y, z, g, q, r, s, t int64
	A = m.G0
	e = A - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	if l3 == 0 {
		goto a
	}
	i = l2
	c = l3
e:
	C = m.G0
	f = C - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	n = Fn1785(m, 2, f+8, 1, f+4)
	a = m.M
	if n == 0 {
		goto f
	}
	if n == 76 {
		goto g
	}
	u = n
h:
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	d = -1
i:
	m.G0 = f + 16
	if d != -1 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E == 1126152 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1126152
k:
	o = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(o)
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if H != 0 {
		w = i
		p = c
		goto b
	}
	x = e + 8
l:
	g = *(*int64)(unsafe.Add(a, uint32(x)))
	q = int64(uint64(g) >> 32)
	if g&255 == 0 {
		goto m
	}
	r = q
	s = g
	t = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t&4294967040 | r<<32 | s&255
n:
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N + 1
	m.G0 = e + 16
	return
o:
	L = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	goto n
p:
	k = 1128664
	K = m.G0
	b = K - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto q
	}
	if uint32(c) < uint32(c) {
		goto r
	}
	l = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G0
	j = J - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(j+15)
	Fn92(m, 1050220, j, 1128648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = 0
	s = 255
	t = 0
	goto c
b:
	if p != 0 {
		i = w
		c = p
		goto e
	}
	goto a
j:
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto t
	}
	x = 1127384
	goto l
f:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = D
	goto i
g:
	u = 8
	goto h
t:
	if uint32(c) < uint32(d) {
		goto p
	}
	w = i + d
	p = c - d
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if q == 8 {
		goto o
	}
	r = q
	s = g
	t = g
	goto c
}
func Fn1739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, y, b, i, l, z, n, o, A, B, C, d, p, f, j, q int32
	var g, h, D, E, F, r, G, k int32
	var e, s, t, u, v, w, x int64
	c = l1
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
		d = 1
	} else {
		i = c&63 | -128
		l = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			n = int32(uint32(c) >> 12)
			o = l&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(o)
				B = n&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(B)
				C = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(o)
				A = n | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(A)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
			z = l | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
			d = 2
		}
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f)+8))
	s = 4294967295
	if uint64(e) < uint64(s) {
		t = e
	} else {
		t = s
	}
	q = j - base.I32_wrap_i64(t)
	if uint32(j) < uint32(q) {
		g = p
	} else {
		g = q
	}
	if uint32(d) < uint32(g) {
		h = d
	} else {
		h = g
	}
	if h == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(f)))
		u = base.I64_extend_i32_u(j)
		if uint64(e) < uint64(u) {
			v = e
		} else {
			v = u
		}
		base.MemoryCopy(m, D+base.I32_wrap_i64(v), b+12, h)
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e + base.I64_extend_i32_u(h)
	if uint32(d) <= uint32(g) {
		k = p
	} else {
		E = 0
		w = *(*int64)(unsafe.Add(a, _consts[55]))
		x = 255
		if w&x == x {
			k = E
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if F != 3 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				G = *(*int32)(unsafe.Add(a, uint32(r)+12))
				m.T0[G].(func(*base.Module, int32))(m, r)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(l0))) = w
			k = 1
		}
	}
	m.G0 = b + 16
	return k
}
func Fn1759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, f, g, u, v, w, h, i, x int32
	var y, d, j, z, k, c, A, B, C, D, E, F, G, H, I, e int32
	var l int32
	var J, K int64
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 1131045, 5)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = Fn102(m, b+24, 1131068, 4, l0, 1131052)
	a = m.M
	f = b + 16
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	w = Fn102(m, t, 1131088, 4, b+32, 1131072)
	a = m.M
	h = b + 8
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	d = Fn102(m, w, 1131092, 7, b+40, 1131072)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if z != 1 {
		l = j
	} else {
		k = 1
		if j&k != 0 {
			e = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(d)))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if A&128 != 0 {
				F = *(*int32)(unsafe.Add(a, uint32(c)))
				G = *(*int32)(unsafe.Add(a, uint32(c)+4))
				H = *(*int32)(unsafe.Add(a, uint32(G)+12))
				I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 1068996, 1)
				a = m.M
				e = I
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 1069373, 2)
				a = m.M
				e = E
			}
		}
		*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(e)
		l = e
	}
	m.G0 = b + 48
	return l & 1
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, g, h, e, r, i, s, f int32
	var c, t, u, v, w, j, d, k, l, n, o, p, x, y, z int64
	q = m.G0
	b = q - 64
	m.G0 = b
	g = -1
	h = Fn1786(m, l0, (l3^g)&1, l1, b)
	a = m.M
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = v
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		w = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = e
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = p
		x = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(x)
		y = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(y)
		z = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(z)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = e
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (r + -2) & 255
		if 5 < uint32(i) {
			f = e
		} else {
			s = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[60]))))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = s
			f = e
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[1])) = h
		f = g
	}
	m.G0 = b + 64
	return f
}
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var t, H, g, u, v, h, I, i, w, x, j, J, k, y, z, A int32
	var l, K, B, c, a, b, L, n, q, N, C, D, E, r, s, o int32
	var e, f, p, F, O, G int32
	t = 0
	if l0&3 == t {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if H != l1&255 {
		goto f
	}
	e = l0
	f = l2
b:
	p = e
	F = f
g:
	O = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if O != l1&255 {
		goto h
	}
	return p
c:
	return 0
a:
	if c == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if L == l1&255 {
		s = a
		o = b
		goto e
	}
	if uint32(b) < 4 {
		s = a
		o = b
		goto e
	}
	n = a
	q = b
i:
	N = *(*int32)(unsafe.Add(d, uint32(n)))
	C = N ^ l1&255*16843009
	D = -2139062144
	if (16843008-C|C)&D != D {
		e = n
		f = q
		goto b
	}
	E = n + 4
	r = q + -4
	if 3 < uint32(r) {
		n = E
		q = r
		goto i
	}
	s = E
	o = r
e:
	if o == 0 {
		goto c
	}
	e = s
	f = o
	goto b
d:
	c = base.B2i32(l2 != t)
	a = l0
	b = l2
	goto a
f:
	g = l2 + -1
	u = 0
	v = base.B2i32(g != u)
	h = l0 + 1
	if h&3 == u {
		c = v
		a = h
		b = g
		goto a
	}
	if g == 0 {
		c = v
		a = h
		b = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if I == l1&255 {
		e = h
		f = g
		goto b
	}
	i = l2 + -2
	w = 0
	x = base.B2i32(i != w)
	j = l0 + 2
	if j&3 == w {
		c = x
		a = j
		b = i
		goto a
	}
	if i == 0 {
		c = x
		a = j
		b = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if J == l1&255 {
		e = j
		f = i
		goto b
	}
	k = l2 + -3
	y = 0
	z = base.B2i32(k != y)
	A = 3
	l = l0 + A
	if l&A == y {
		c = z
		a = l
		b = k
		goto a
	}
	if k == 0 {
		c = z
		a = l
		b = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if K == l1&255 {
		e = l
		f = k
		goto b
	}
	B = l2 + -4
	c = base.B2i32(B != 0)
	a = l0 + 4
	b = B
	goto a
h:
	G = F + -1
	if G != 0 {
		p = p + 1
		F = G
		goto g
	}
	goto c
	goto c
}
func Fn1849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, U, i, V, j, W, x, k, X, n, d, y, z, A, B int32
	var o, C, D, E, p, F, G, Y, e, H, f, I, g, J, K, h int32
	var L, c, q, N, r, O, P, Q, s, t, R, u, S, l, T, b int32
	v = l1 & 255
	if v == 0 {
		goto f
	}
	if l0&3 == 0 {
		c = l0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto g
	}
	return l0
a:
	return b
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	N = -2139062144
	if (16843008-q|q)&N != N {
		u = c
		goto e
	}
	r = c
	O = q
h:
	P = O ^ v*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		u = r
		goto e
	}
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	R = -2139062144
	if (16843008-t|t)&R == R {
		r = s
		O = t
		goto h
	}
	u = s
e:
	S = u + -1
i:
	l = S + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		b = l
		goto a
	}
	if T != l1&255 {
		S = l
		goto i
	}
	b = l
	goto a
j:
	f = l0 + 1
	if f&3 != 0 {
		goto k
	}
	c = f
	goto b
f:
	if l0&3 == 0 {
		d = l0
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if U != 0 {
		goto l
	}
	H = l0 - l0
m:
	return l0 + H
g:
	if w != l1&255 {
		goto j
	}
	return l0
d:
	H = e - l0
	goto m
c:
	y = d + -5
	z = d + -4
n:
	A = 4
	B = y + A
	o = z + A
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = o
		goto n
	}
	E = B
	p = o
o:
	F = 1
	G = E + F
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != 0 {
		E = G
		p = p + F
		goto o
	}
	e = G
	goto d
l:
	i = l0 + 1
	if i&3 == 0 {
		d = i
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		e = i
		goto d
	}
	j = l0 + 2
	if j&3 == 0 {
		d = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		e = j
		goto d
	}
	x = 3
	k = l0 + x
	if k&x == 0 {
		d = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		e = k
		goto d
	}
	n = l0 + 4
	if n&3 != 0 {
		e = n
		goto d
	}
	d = n
	goto c
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if I == 0 {
		b = f
		goto a
	}
	if I == l1&255 {
		b = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J == 0 {
		b = g
		goto a
	}
	if J == l1&255 {
		b = g
		goto a
	}
	K = 3
	h = l0 + K
	if h&K == 0 {
		c = h
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		b = h
		goto a
	}
	if L == l1&255 {
		b = h
		goto a
	}
	c = l0 + 4
	goto b
}
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, v, w, i, j, x, y, k, l, z, n, o, p, A, B, c int32
	var b, e, C, q, D, E, F, G, r, f, H, d, s, g, t, I int32
	var J, u, K, h int32
	if (l1^l0)&3 == 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = l0
	s = l1
	g = L
c:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	if g&255 != 0 {
		goto e
	}
	return d
b:
	return h
d:
	if l1&3 == 0 {
		c = l0
		b = l1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if v != 0 {
		goto f
	}
	return l0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	C = -2139062144
	if (16843008-e|e)&C != C {
		d = c
		s = b
		g = e
		goto c
	}
	q = c
	D = b
	E = e
g:
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	F = 4
	G = q + F
	r = D + F
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	H = -2139062144
	if (16843008-f|f)&H == H {
		q = G
		D = r
		E = f
		goto g
	}
	d = G
	s = r
	g = f
	goto c
f:
	w = 1
	i = l0 + w
	j = l1 + w
	if j&3 == 0 {
		c = i
		b = j
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	if x == 0 {
		h = i
		goto b
	}
	y = 2
	k = l0 + y
	l = l1 + y
	if l&3 == 0 {
		c = k
		b = l
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(z)
	if z == 0 {
		h = k
		goto b
	}
	n = 3
	o = l0 + n
	p = l1 + n
	if p&n == 0 {
		c = o
		b = p
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(A)
	if A == 0 {
		h = o
		goto b
	}
	B = 4
	c = l0 + B
	b = l1 + B
	goto a
e:
	t = s + 1
	I = d
h:
	J = 1
	u = I + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(K)
	if K != 0 {
		t = t + J
		I = u
		goto h
	}
	h = u
	goto b
}
func Fn1873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, L, af, u, b5, G, N, q, al, aP, aQ, aR, aS, aT, t, H int32
	var am, b6, b7, O, aU, aV, b8, b9, f, ca, aW, ag, o, d, cb, v int32
	var an, cc, cd, P, aX, aY, aZ, a0, a1, w, Q, ao, R, a2, a3, a4 int32
	var a5, j, a6, a7, ce, cf, cg, ch, ap, aq, b, h, S, ci, cj, ck int32
	var a8, cl, a9, ba, cm, cn, ah, T, x, ar, co, cp, U, bb, bc, bd int32
	var be, bf, y, V, as, W, bg, bh, k, bi, bj, cq, cr, cs, ct, at int32
	var au, r, av, bk, bl, bm, cu, aw, bn, bo, I, ax, bp, bq, br, cv int32
	var ay, z, cw, bs, bt, bu, A, az, aA, aB, J, ai, bv, cx, g, bw int32
	var aj, p, e, cy, B, aC, cz, cA, X, bx, by, bz, bA, bB, C, Y int32
	var aD, Z, bC, bD, bE, bF, l, bG, bH, cB, cC, cD, cE, aE, aF, c int32
	var i, aa, cF, cG, cH, bI, cI, bJ, bK, cJ, cK, ak, ab, D, aG, cL int32
	var cM, ac, bL, bM, bN, bO, bP, E, ad, aH, ae, bQ, bR, n, bS, bT int32
	var cN, cO, cP, cQ, aI, aJ, s, aK, bU, bV, bW, cR, aL, bX, bY, K int32
	var aM, bZ, b0, b1, cS, aN, F, cT, b2, b3, b4 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cc, cf, cj, cm, co, cr, cz, cC, cG, cJ, cL, cO
	aO = 16
	if uint32(aO) < uint32(l0) {
		goto x
	}
	L = aO
y:
	if L&(L+-1) != 0 {
		goto z
	}
	u = L
A:
	if uint32(l1) < uint32(-64-u) {
		goto B
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = 48
	return b5
z:
	af = 32
C:
	if uint32(af) < uint32(L) {
		af = af << 1
		goto C
	}
	u = af
	goto A
x:
	L = l0
	goto y
B:
	if uint32(l1) < 11 {
		goto D
	}
	G = (l1 + 19) & -16
E:
	N = Fn1865(m, u+G+12)
	a = m.M
	if N == 0 {
		return 0
	}
	q = N + -8
	if (u+-1)&N != 0 {
		goto F
	}
	A = q
m:
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if az&3 == 0 {
		goto a
	}
	aA = az & -8
	if uint32(aA) <= uint32(G+16) {
		goto a
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G | az&aB | 2
	J = A + G
	ai = aA - G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai | 3
	bv = A + aA
	cx = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cx | aB
	g = J + ai
	bw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bw&aB != 0 {
		c = J
		i = ai
		goto b
	}
	if bw&2 == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	p = aj + ai
	e = J - aj
	cy = *(*int32)(unsafe.Add(a, _consts[61]))
	if e == cy {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 255 < uint32(aj) {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aC {
		goto I
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cA & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	c = e
	i = p
b:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa&2 != 0 {
		goto J
	}
	cF = *(*int32)(unsafe.Add(a, _consts[63]))
	if g != cF {
		goto K
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	cH = *(*int32)(unsafe.Add(a, _consts[64]))
	bI = cH + i
	*(*int32)(unsafe.Add(a, _consts[64])) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bI | 1
	cI = *(*int32)(unsafe.Add(a, _consts[61]))
	if c != cI {
		goto g
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bJ
	*(*int32)(unsafe.Add(a, _consts[61])) = bJ
a:
	return A + 8
D:
	G = 16
	goto E
F:
	al = N + -4
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	aQ = -8
	aR = 0
	aS = (N+u+-1)&(aR-u) + aQ
	if 15 < uint32(aS-q) {
		goto L
	}
	aT = u
M:
	t = aS + aT
	H = t - q
	am = aP&aQ - H
	if aP&3 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b6 + H
	A = t
	goto m
L:
	aT = aR
	goto M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = 1
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am | b7&O | aU
	aV = t + am
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = b8 | O
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = H | b9&O | aU
	f = q + H
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ca | O
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aW&O != 0 {
		b = q
		h = H
		goto c
	}
	if aW&2 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	o = ag + H
	d = q - ag
	cb = *(*int32)(unsafe.Add(a, _consts[61]))
	if d == cb {
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(ag) {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != an {
		goto Q
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cd & base.I32_rotl(int32(-2), int32(uint32(ag)>>3))
	b = d
	h = o
c:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&2 != 0 {
		goto R
	}
	ci = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != ci {
		goto S
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	ck = *(*int32)(unsafe.Add(a, _consts[64]))
	a8 = ck + h
	*(*int32)(unsafe.Add(a, _consts[64])) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8 | 1
	cl = *(*int32)(unsafe.Add(a, _consts[61]))
	if b != cl {
		goto h
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = a9
	*(*int32)(unsafe.Add(a, _consts[61])) = a9
d:
	A = t
	goto m
h:
	goto d
i:
	if P == 0 {
		b = d
		h = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a7 = a6 << 2
	ce = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66])))
	if d != ce {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66]))) = j
	if j != 0 {
		goto n
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = cg & base.I32_rotl(int32(-2), a6)
	b = d
	h = o
	goto c
U:
	j = 0
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = v
	b = d
	h = o
	goto c
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = 3
	if a4&a5 != a5 {
		b = d
		h = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a4 & -2
	*(*int32)(unsafe.Add(a, _consts[65])) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o | 1
	goto d
P:
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if v != d {
		aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(aX)+12)) = v
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = aX
		j = v
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aY == 0 {
		goto V
	}
	a0 = aY
	a1 = d + 20
W:
	Q = a0
	R = a1
	w = Q
	ao = R
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a2 != 0 {
		Q = a2
		R = w + 20
		w = Q
		ao = R
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a3 != 0 {
		Q = a3
		R = w + 16
		w = Q
		ao = R
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	j = w
	goto i
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aZ == 0 {
		goto U
	}
	a0 = aZ
	a1 = d + 16
	goto W
n:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = j
X:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aq == 0 {
		b = d
		h = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = j
	b = d
	h = o
	goto c
T:
	ch = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if ch != d {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = j
Z:
	if j == 0 {
		b = d
		h = o
		goto c
	}
	goto n
Y:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
	goto Z
p:
	if 255 < uint32(r) {
		goto aa
	}
	av = r & 248
	bk = av + 1137988
	bl = *(*int32)(unsafe.Add(a, _consts[62]))
	bm = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if bl&bm != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = int32(int64(bl) | int64(bm))
	aw = bk
ac:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[68]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+T))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T | 1
	if b != ba {
		r = T
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = T
	goto d
j:
	if U == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bj = bi << 2
	cq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[66])))
	if f != cq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[66]))) = k
	if k != 0 {
		goto q
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = cs & base.I32_rotl(int32(-2), bi)
	goto e
ae:
	k = 0
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S & -2
	*(*int32)(unsafe.Add(a, uint32(b+h))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h | 1
	r = h
	goto p
S:
	ba = *(*int32)(unsafe.Add(a, _consts[61]))
	if f == ba {
		cm = 0
		*(*int32)(unsafe.Add(a, _consts[61])) = b
		cn = *(*int32)(unsafe.Add(a, _consts[65]))
		ah = cn + h
		*(*int32)(unsafe.Add(a, _consts[65])) = ah
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah | 1
		*(*int32)(unsafe.Add(a, uint32(b+ah))) = ah
		goto d
	}
	T = S&-8 + h
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 255 < uint32(S) {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != ar {
		goto ag
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cp & base.I32_rotl(int32(-2), int32(uint32(S)>>3))
	goto e
af:
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x == f {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bb
	k = x
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
	goto e
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bc == 0 {
		goto ai
	}
	be = bc
	bf = f + 20
aj:
	V = be
	W = bf
	y = V
	as = W
r:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bg != 0 {
		V = bg
		W = y + 20
		y = V
		as = W
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bh != 0 {
		V = bh
		W = y + 16
		y = V
		as = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	k = y
	goto j
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bd == 0 {
		goto ae
	}
	be = bd
	bf = f + 16
	goto aj
q:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = U
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if at == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = k
ak:
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if au == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = k
	goto e
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ct != f {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = k
am:
	if k == 0 {
		goto e
	}
	goto q
al:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = k
	goto am
aa:
	if 16777215 < uint32(r) {
		I = 31
		goto an
	}
	bn = base.I32_clz(int32(uint32(r) >> 8))
	bo = 1
	I = int32(uint32(r)>>(uint(38-bn)%32))&bo | bn<<(uint(bo)%32) ^ 62
an:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ax = I << 2
	bp = *(*int32)(unsafe.Add(a, _consts[67]))
	bq = int32(1) << (uint(I) % 32)
	if bp&bq != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[66]))) = b
	*(*int32)(unsafe.Add(a, _consts[67])) = int32(int64(bp) | int64(bq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax + 1138252
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[68])))
	aw = cu
	goto ac
ao:
	if I == 31 {
		goto ap
	}
	br = 25 - int32(uint32(I)>>1)
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[66])))
	ay = r << (uint(br) % 32)
	z = cv
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cw&-8 == r {
		goto as
	}
	bs = z + int32(uint32(ay)>>29)&4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if bt != 0 {
		ay = ay << 1
		z = bt
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bs+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
ap:
	br = 0
	goto aq
as:
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	goto h
g:
	goto a
k:
	if X == 0 {
		c = e
		i = p
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bH = bG << 2
	cB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66])))
	if e != cB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66]))) = l
	if l != 0 {
		goto s
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = cD & base.I32_rotl(int32(-2), bG)
	c = e
	i = p
	goto b
au:
	l = 0
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = B
	c = e
	i = p
	goto b
G:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bF = 3
	if bE&bF != bF {
		c = e
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bE & -2
	*(*int32)(unsafe.Add(a, _consts[65])) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p | 1
	goto a
H:
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if B != e {
		bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bx)+12)) = B
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = bx
		l = B
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if by == 0 {
		goto av
	}
	bA = by
	bB = e + 20
aw:
	Y = bA
	Z = bB
	C = Y
	aD = Z
t:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bC != 0 {
		Y = bC
		Z = C + 20
		C = Y
		aD = Z
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bD != 0 {
		Y = bD
		Z = C + 16
		C = Y
		aD = Z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	l = C
	goto k
av:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bz == 0 {
		goto au
	}
	bA = bz
	bB = e + 16
	goto aw
s:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = X
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aE == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = l
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aF == 0 {
		c = e
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = l
	c = e
	i = p
	goto b
at:
	cE = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if cE != e {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = l
az:
	if l == 0 {
		c = e
		i = p
		goto b
	}
	goto s
ay:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = l
	goto az
u:
	if 255 < uint32(s) {
		goto aA
	}
	aK = s & 248
	bU = aK + 1137988
	bV = *(*int32)(unsafe.Add(a, _consts[62]))
	bW = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bV&bW != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = int32(int64(bV) | int64(bW))
	aL = bU
aC:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[68]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab | 1
	if c != bK {
		s = ab
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = ab
	goto a
l:
	if ac == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bT = bS << 2
	cN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[66])))
	if g != cN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[66]))) = n
	if n != 0 {
		goto v
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = cP & base.I32_rotl(int32(-2), bS)
	goto f
aE:
	n = 0
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa & -2
	*(*int32)(unsafe.Add(a, uint32(c+i))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	s = i
	goto u
K:
	bK = *(*int32)(unsafe.Add(a, _consts[61]))
	if g == bK {
		cJ = 0
		*(*int32)(unsafe.Add(a, _consts[61])) = c
		cK = *(*int32)(unsafe.Add(a, _consts[65]))
		ak = cK + i
		*(*int32)(unsafe.Add(a, _consts[65])) = ak
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak | 1
		*(*int32)(unsafe.Add(a, uint32(c+ak))) = ak
		goto a
	}
	ab = aa&-8 + i
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 255 < uint32(aa) {
		goto aF
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D != aG {
		goto aG
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cM & base.I32_rotl(int32(-2), int32(uint32(aa)>>3))
	goto f
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if D == g {
		goto aH
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bL
	n = D
	goto l
aG:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = D
	goto f
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM == 0 {
		goto aI
	}
	bO = bM
	bP = g + 20
aJ:
	ad = bO
	ae = bP
	E = ad
	aH = ae
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bQ != 0 {
		ad = bQ
		ae = E + 20
		E = ad
		aH = ae
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bR != 0 {
		ad = bR
		ae = E + 16
		E = ad
		aH = ae
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	n = E
	goto l
aI:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bN == 0 {
		goto aE
	}
	bO = bN
	bP = g + 16
	goto aJ
v:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aI == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = n
aK:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aJ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = n
	goto f
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if cQ != g {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = n
aM:
	if n == 0 {
		goto f
	}
	goto v
aL:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = n
	goto aM
aA:
	if 16777215 < uint32(s) {
		K = 31
		goto aN
	}
	bX = base.I32_clz(int32(uint32(s) >> 8))
	bY = 1
	K = int32(uint32(s)>>(uint(38-bX)%32))&bY | bX<<(uint(bY)%32) ^ 62
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aM = K << 2
	bZ = *(*int32)(unsafe.Add(a, _consts[67]))
	b0 = int32(1) << (uint(K) % 32)
	if bZ&b0 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[66]))) = c
	*(*int32)(unsafe.Add(a, _consts[67])) = int32(int64(bZ) | int64(b0))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM + 1138252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto a
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[68])))
	aL = cR
	goto aC
aO:
	if K == 31 {
		goto aP
	}
	b1 = 25 - int32(uint32(K)>>1)
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[66])))
	aN = s << (uint(b1) % 32)
	F = cS
aR:
	cT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cT&-8 == s {
		goto aS
	}
	b2 = F + int32(uint32(aN)>>29)&4
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if b3 != 0 {
		aN = aN << 1
		F = b3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b2+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto a
aP:
	b1 = 0
	goto aQ
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	goto g
}
func Fn1876(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var G, aQ, b, aR, aS, H, I, J, K, L, q, aT, r int32
	var h, s, c, t, d, N, e, u, O, f, P, Q, R, S, i, T int64
	var U, V, z, W, aU, aV, X, Y, Z, aa, j, ab, ac, ad, A, ae int64
	var af, ag, ah, ai, k, aj, ak, al, B, am, an, aW, ao, aX, aY, ap int64
	var aq, ar, as, l, at, au, av, C, aw, ax, ay, az, aA, n, aB, aC int64
	var aD, D, aE, aF, aZ, aG, a0, a1, aH, aI, aJ, aK, o, aL, aM, aN int64
	var E, aO, a2, a3, p, g, v, F, aP, w, x, y int64
	_, _, _ = aR, aS, aT
	G = 0
	h = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	if l1|l2 == h {
		x = h
		y = h
		r = G
	} else {
		if l3|l4 == 0 {
			x = h
			y = h
			r = G
		} else {
			s = 0
			aR = base.B2i32(l4 < s)
			if l4 < s {
				c = s - l3
			} else {
				c = l3
			}
			t = 0
			aS = base.B2i32(l2 < t)
			if l2 < t {
				d = t - l1
			} else {
				d = l1
			}
			N = 0
			if l4 < s {
				e = N - (l4 + base.I64_extend_i32_u(base.B2i32(l3 != N)))
			} else {
				e = l4
			}
			u = l4 ^ l2
			O = 0
			if l2 < t {
				f = O - (l2 + base.I64_extend_i32_u(base.B2i32(l1 != O)))
			} else {
				f = l2
			}
			if f == 0 {
				if e == 0 {
					aH = 4294967295
					aI = d & aH
					aJ = c & aH
					aK = aI * aJ
					o = 32
					aL = int64(uint64(d) >> (uint(o) % 64))
					aM = aL * aJ
					aN = int64(uint64(c) >> (uint(o) % 64))
					E = aM + aI*aN
					aO = aK + E<<(uint(o)%64)
					*(*int64)(unsafe.Add(a, uint32(b))) = aO
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL*aN + (base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(aM)))<<(uint(o)%64) | int64(uint64(E)>>(uint(o)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(aK))) + (f*c + d*e)
					a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
					a3 = *(*int64)(unsafe.Add(a, uint32(b)))
					p = a2
					g = a3
					q = 0
				} else {
					K = b + 32
					ap = 4294967295
					aq = d & ap
					ar = c & ap
					as = aq * ar
					l = 32
					at = int64(uint64(d) >> (uint(l) % 64))
					au = at * ar
					av = int64(uint64(c) >> (uint(l) % 64))
					C = au + aq*av
					aw = as + C<<(uint(l)%64)
					*(*int64)(unsafe.Add(a, uint32(K))) = aw
					*(*int64)(unsafe.Add(a, uint32(K)+8)) = at*av + (base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(au)))<<(uint(l)%64) | int64(uint64(C)>>(uint(l)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(aw) < uint64(as))) + (f*c + d*0)
					L = b + 16
					ax = 4294967295
					ay = d & ax
					az = e & ax
					aA = ay * az
					n = 32
					aB = int64(uint64(d) >> (uint(n) % 64))
					aC = aB * az
					aD = int64(uint64(e) >> (uint(n) % 64))
					D = aC + ay*aD
					aE = aA + D<<(uint(n)%64)
					*(*int64)(unsafe.Add(a, uint32(L))) = aE
					*(*int64)(unsafe.Add(a, uint32(L)+8)) = aB*aD + (base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(aC)))<<(uint(n)%64) | int64(uint64(D)>>(uint(n)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(aE) < uint64(aA))) + (f*e + d*0)
					aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
					aZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
					aG = aF + aZ
					a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
					a1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
					p = aG
					g = a1
					q = base.B2i32(uint64(aG) < uint64(aF)) | base.B2i32(a0 != 0)
				}
			} else {
				if e == 0 {
					I = b + 64
					X = 4294967295
					Y = c & X
					Z = d & X
					aa = Y * Z
					j = 32
					ab = int64(uint64(c) >> (uint(j) % 64))
					ac = ab * Z
					ad = int64(uint64(d) >> (uint(j) % 64))
					A = ac + Y*ad
					ae = aa + A<<(uint(j)%64)
					*(*int64)(unsafe.Add(a, uint32(I))) = ae
					*(*int64)(unsafe.Add(a, uint32(I)+8)) = ab*ad + (base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(ac)))<<(uint(j)%64) | int64(uint64(A)>>(uint(j)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(aa))) + (e*d + c*0)
					J = b + 48
					af = 4294967295
					ag = c & af
					ah = f & af
					ai = ag * ah
					k = 32
					aj = int64(uint64(c) >> (uint(k) % 64))
					ak = aj * ah
					al = int64(uint64(f) >> (uint(k) % 64))
					B = ak + ag*al
					am = ai + B<<(uint(k)%64)
					*(*int64)(unsafe.Add(a, uint32(J))) = am
					*(*int64)(unsafe.Add(a, uint32(J)+8)) = aj*al + (base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(ak)))<<(uint(k)%64) | int64(uint64(B)>>(uint(k)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(ai))) + (e*f + c*0)
					an = *(*int64)(unsafe.Add(a, uint32(b)+48))
					aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
					ao = an + aW
					aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
					aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
					p = ao
					g = aY
					q = base.B2i32(uint64(ao) < uint64(an)) | base.B2i32(aX != 0)
				} else {
					H = b + 80
					P = 4294967295
					Q = d & P
					R = c & P
					S = Q * R
					i = 32
					T = int64(uint64(d) >> (uint(i) % 64))
					U = T * R
					V = int64(uint64(c) >> (uint(i) % 64))
					z = U + Q*V
					W = S + z<<(uint(i)%64)
					*(*int64)(unsafe.Add(a, uint32(H))) = W
					*(*int64)(unsafe.Add(a, uint32(H)+8)) = T*V + (base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(U)))<<(uint(i)%64) | int64(uint64(z)>>(uint(i)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(W) < uint64(S))) + (f*c + d*e)
					aU = *(*int64)(unsafe.Add(a, uint32(b)+88))
					aV = *(*int64)(unsafe.Add(a, uint32(b)+80))
					p = aU
					g = aV
					q = 1
				}
			}
			v = 0
			aT = base.B2i32(u < v)
			if u < v {
				F = v - g
			} else {
				F = g
			}
			aP = 0
			if u < v {
				w = aP - (p + base.I64_extend_i32_u(base.B2i32(g != aP)))
			} else {
				w = p
			}
			if 0 <= w^u {
				x = w
				y = F
				r = q
			} else {
				x = w
				y = F
				r = 1
			}
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(l5))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	m.G0 = b + 96
	return
}

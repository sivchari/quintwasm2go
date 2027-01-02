package p13

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p12"
	"math"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, c, J, d, K, L, t, ai, N, u, O, v, P, w, Q, R int32
	var b, S, T, x, aj, U, g, o, y, p, ak, f, z, V, W, al int32
	var X, A, Y, B, C, am, an, ao, ap, aq, ar, q, r, D, E, Z int32
	var aa, h, ab, as, ac, i, ad, at, F, j, ae, au, G, k, af, av int32
	var H, l, ag, aw, I, s, ax, n, ay, e, az int32
	var aA int64
	ah = m.G0
	c = ah - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = J + d
	if uint32(K) < uint32(J) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = L + K
	if uint32(t) < uint32(L) {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == 3 {
		b = t
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	u = N + t
	if uint32(u) < uint32(N) {
		goto a
	}
	if l2 == 4 {
		b = u
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	v = O + u
	if uint32(v) < uint32(O) {
		goto a
	}
	if l2 == 5 {
		b = v
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	w = P + v
	if uint32(w) < uint32(P) {
		goto a
	}
	if l2 == 6 {
		b = w
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	R = Q + w
	if uint32(R) < uint32(Q) {
		goto a
	}
	b = R
c:
	S = 0
	if b < S {
		x = S
		goto f
	}
	if b != 0 {
		goto h
	}
	o = 1
i:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	if uint32(d) <= uint32(b) {
		goto j
	}
	p = c + 4
	ak = m.G0
	f = ak - 16
	m.G0 = f
	z = d + 0
	if uint32(d) <= uint32(z) {
		goto k
	}
	V = 0
	Fn27(m, V, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aj = m.G0
	U = 16
	g = aj - U
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(g))) = 1063404
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(U)<<32 | base.I64_extend_i32_u(g)
	Fn92(m, 1050220, g+8, 1063460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if x == 0 {
		goto l
	}
	Fn34(m, x, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = Fn1865(m, b)
	a = m.M
	if T != 0 {
		o = T
		goto i
	}
	x = 1
	goto f
l:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = E + d
	aa = b - Z
	h = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if uint32(aa) < uint32(h) {
		goto b
	}
	ab = D + Z
	if h == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, ab, as, h)
m:
	ac = aa - h
	i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(ac) < uint32(i) {
		goto b
	}
	ad = ab + h
	if i == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, ad, at, i)
n:
	F = ac - i
	if l2 == 3 {
		n = F
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if uint32(F) < uint32(j) {
		goto b
	}
	ae = ad + i
	if j == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	base.MemoryCopy(m, ae, au, j)
o:
	G = F - j
	if l2 == 4 {
		n = G
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if uint32(G) < uint32(k) {
		goto b
	}
	af = ae + j
	if k == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, af, av, k)
p:
	H = G - k
	if l2 == 5 {
		n = H
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if uint32(H) < uint32(l) {
		goto b
	}
	ag = af + k
	if l == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	base.MemoryCopy(m, ag, aw, l)
q:
	I = H - l
	if l2 == 6 {
		n = I
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if uint32(I) < uint32(s) {
		goto b
	}
	if s == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, ag+l, ax, s)
r:
	n = I - s
d:
	aA = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - n
	m.G0 = c + 16
	return
g:
	if d == 0 {
		D = q
		E = r
		goto e
	}
	base.MemoryCopy(m, q+r, ai, d)
	D = q
	E = r
	goto e
j:
	if d == 0 {
		D = o
		E = y
		goto e
	}
	q = o
	r = y
	goto g
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aq
	r = ar
	goto g
k:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = W << 1
	if uint32(z) < uint32(X) {
		goto t
	}
	A = z
u:
	Y = 8
	if uint32(Y) < uint32(A) {
		goto v
	}
	B = Y
w:
	C = 1
	Fn49(m, f+4, W, al, B, C, C)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am != C {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	A = X
	goto u
v:
	B = A
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ap
	m.G0 = f + 16
	goto s
b:
	ay = m.G0
	e = ay - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1063656
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1063388
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn66(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, c, X, Y, b, y, j, Z, e, z, q, aa, A, ab, ac, r int32
	var B, C, D, E, ad, s, t, k, ae, af, ag, ah, ai, F, u, aj int32
	var d, G, H, f, h, I, l, n, J, K, v, L, i, o, p, N int32
	var O, w, g, P, Q, R, S, T, U, ak, al int32
	var am, V, an, ao, x, ap int64
	W = m.G0
	c = W - 32
	m.G0 = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch X {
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
	case 16:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065860
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = c + 32
	return
v:
	Y = m.G0
	b = Y - 32
	m.G0 = b
	Fn1666(m, b+20, 1066015, 9)
	a = m.M
	y = -1
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j == y {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = *(*int64)(unsafe.Add(a, uint32(b)+12))
	z = base.I32_wrap_i64(V)
	q = base.I32_wrap_i64(int64(uint64(V) >> 32))
	Fn94(m, b+20, z, q)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto x
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(am)
	B = q
	C = z
	D = b + 20
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad < 1 {
		k = E
		goto b
	}
	s = C
	t = E
c:
	Fn1867(m, s)
	a = m.M
	k = t
b:
	m.G0 = b + 32
	if k != 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn68(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	Fn66(m, l0, c+8)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065897
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065894
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065891
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065888
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065885
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065882
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065879
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065876
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065874
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065872
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065870
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065868
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065866
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065864
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065862
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
z:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ai)
	x = base.I64_extend_i32_u(int32(9)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x | base.I64_extend_i32_u(c+7)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x | base.I64_extend_i32_u(c+6)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x | base.I64_extend_i32_u(c+5)
	F = 1048582
	u = c + 8
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if u&1 == 0 {
		goto A
	}
	g = int32(uint32(u) >> 1)
d:
	if g != 0 {
		goto B
	}
C:
	S = 0
	T = 1
D:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	ak = Fn91(m, d, 1063220, F, u)
	a = m.M
	if ak == U {
		goto E
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	B = y
	C = 0
	D = b + 4
	goto y
x:
	switch q + -5 {
	case 0:
		goto F
	default:
		r = 0
	case 4:
		goto G
	}
H:
	if j != 0 {
		s = e
		t = r
		goto c
	}
	k = r
	goto b
F:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	r = base.B2i32(ab^1768043570|(ac^116) == 0)
	goto H
G:
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	A = base.B2i32(an^8028914708389393012|(ao^114) == 0)
	if j != 0 {
		s = e
		t = A
		goto c
	}
	k = A
	goto b
e:
	Fn27(m, R, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	P = Fn1864(m, g)
	a = m.M
	if P != 0 {
		S = g
		T = P
		goto D
	}
	Q = g
	R = 1
	goto e
A:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if G == 0 {
		goto C
	}
	H = 0
	f = G
	h = H
	I = F
	l = H
I:
	n = I + 1
	if -1 < base.I32_extend8_s(f) {
		goto J
	}
	if f&255 != 128 {
		goto K
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	i = h + J
	o = n + J + 2
	p = l
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N != 0 {
		f = N
		h = i
		I = o
		l = p
		goto I
	}
	if p&base.B2i32(uint32(i) < 16) != 0 {
		g = 0
		goto d
	}
	O = 0
	w = i << 1
	if w < O {
		Q = w
		R = O
		goto e
	}
	g = w
	goto d
J:
	L = f & 255
	i = h + L
	o = n + L
	p = l
	goto f
K:
	K = base.I32_rotr(f&3, int32(8))
	v = 2
	i = h
	o = n + int32(uint32(K<<5&1073741824|K<<7)>>29) + int32(uint32(f)>>1)&v + int32(uint32(f)>>(uint(v)%32))&v
	p = base.B2i32(h == 0) | l
	goto f
E:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	ap = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = d + 16
	goto a
}
func Fn67(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, c, X, Y, b, y, j, Z, e, z, q, aa, A, ab, ac, r int32
	var B, C, D, E, ad, s, t, k, ae, af, ag, ah, ai, F, u, aj int32
	var d, G, H, f, h, I, l, n, J, K, v, L, i, o, p, N int32
	var O, w, g, P, Q, R, S, T, U, ak, al int32
	var am, V, an, ao, x, ap int64
	W = m.G0
	c = W - 32
	m.G0 = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch X {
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
	case 16:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065900
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = c + 32
	return
v:
	Y = m.G0
	b = Y - 32
	m.G0 = b
	Fn1666(m, b+20, 1066015, 9)
	a = m.M
	y = -1
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j == y {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = *(*int64)(unsafe.Add(a, uint32(b)+12))
	z = base.I32_wrap_i64(V)
	q = base.I32_wrap_i64(int64(uint64(V) >> 32))
	Fn94(m, b+20, z, q)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto x
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(am)
	B = q
	C = z
	D = b + 20
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad < 1 {
		k = E
		goto b
	}
	s = C
	t = E
c:
	Fn1867(m, s)
	a = m.M
	k = t
b:
	m.G0 = b + 32
	if k != 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn68(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	Fn67(m, l0, c+8)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065930
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065928
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065926
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065924
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065922
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065920
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065918
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065916
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065914
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065912
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065910
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065908
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065906
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065904
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1065902
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
z:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ai)
	x = base.I64_extend_i32_u(int32(9)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x | base.I64_extend_i32_u(c+7)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x | base.I64_extend_i32_u(c+6)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x | base.I64_extend_i32_u(c+5)
	F = 1048596
	u = c + 8
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if u&1 == 0 {
		goto A
	}
	g = int32(uint32(u) >> 1)
d:
	if g != 0 {
		goto B
	}
C:
	S = 0
	T = 1
D:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	ak = Fn91(m, d, 1063220, F, u)
	a = m.M
	if ak == U {
		goto E
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	B = y
	C = 0
	D = b + 4
	goto y
x:
	switch q + -5 {
	case 0:
		goto F
	default:
		r = 0
	case 4:
		goto G
	}
H:
	if j != 0 {
		s = e
		t = r
		goto c
	}
	k = r
	goto b
F:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	r = base.B2i32(ab^1768043570|(ac^116) == 0)
	goto H
G:
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	A = base.B2i32(an^8028914708389393012|(ao^114) == 0)
	if j != 0 {
		s = e
		t = A
		goto c
	}
	k = A
	goto b
e:
	Fn27(m, R, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	P = Fn1864(m, g)
	a = m.M
	if P != 0 {
		S = g
		T = P
		goto D
	}
	Q = g
	R = 1
	goto e
A:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if G == 0 {
		goto C
	}
	H = 0
	f = G
	h = H
	I = F
	l = H
I:
	n = I + 1
	if -1 < base.I32_extend8_s(f) {
		goto J
	}
	if f&255 != 128 {
		goto K
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	i = h + J
	o = n + J + 2
	p = l
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N != 0 {
		f = N
		h = i
		I = o
		l = p
		goto I
	}
	if p&base.B2i32(uint32(i) < 16) != 0 {
		g = 0
		goto d
	}
	O = 0
	w = i << 1
	if w < O {
		Q = w
		R = O
		goto e
	}
	g = w
	goto d
J:
	L = f & 255
	i = h + L
	o = n + L
	p = l
	goto f
K:
	K = base.I32_rotr(f&3, int32(8))
	v = 2
	i = h
	o = n + int32(uint32(K<<5&1073741824|K<<7)>>29) + int32(uint32(f)>>1)&v + int32(uint32(f)>>(uint(v)%32))&v
	p = base.B2i32(h == 0) | l
	goto f
E:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	ap = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = d + 16
	goto a
}
func Fn71(m *base.Module) int32 {
	a := m.M
	var X, br, b, aG, Y, bs, s, t, l, g, aH, Z, h, E, F, G int32
	var aI, bt, bu, aa, bv, ab, aJ, aK, bw, H, ac, aL, bx, ad, by, ae int32
	var bz, af, u, I, bA, aM, v, bB, bC, aN, aO, aP, aQ, ag, aR, bD int32
	var ah, bE, bF, bG, bH, aS, J, bI, bJ, w, aT, aU, bK, bL, ai, bM int32
	var aV, aW, aX, aY, aj, bN, K, x, n, f, aZ, ak, i, L, N, O int32
	var a0, bO, bP, al, bQ, am, a1, a2, bR, P, an, a3, bS, ao, bT, ap int32
	var bU, aq, y, Q, bV, a4, z, bW, ar, as, at, au, av, aw, a5, ax int32
	var bX, ay, A, o, j, a6, az, k, R, S, T, a7, bY, bZ, aA, b0 int32
	var aB, a8, a9, b1, U, aC, ba, b2, aD, b3, aE, b4, aF, B, V, b5 int32
	var bb, C, b6, b7, bc, bd, be, bf, bg, bh, b8, bi, bj, bk, bl, W int32
	var D int32
	var b9, bm, bn, p, c, ca, bo, q, d, cb, bp, bq, r, e int64
	X = 0
	br = m.G0
	b = br - 48
	m.G0 = b
	Fn1666(m, b+36, 1065985, 8)
	a = m.M
	aG = -1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y == aG {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = b + 36
	bm = *(*int64)(unsafe.Add(a, uint32(b)+28))
	l = base.I32_wrap_i64(bm)
	bn = int64(uint64(bm) >> 32)
	g = base.I32_wrap_i64(bn)
	if g == 0 {
		goto s
	}
	aH = g + -7
	if uint32(g) < uint32(aH) {
		goto C
	}
	Z = aH
D:
	h = 0
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l+h))))
	F = base.I32_extend8_s(E)
	if F < 0 {
		goto F
	}
	if ((l+3)&-4-l-h)&3 != 0 {
		goto G
	}
	if uint32(Z) <= uint32(h) {
		u = h
		goto t
	}
	G = h
H:
	aI = l + G
	bt = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if (bt|bu)&-2139062144 != 0 {
		u = G
		goto t
	}
	aa = G + 8
	if uint32(aa) < uint32(Z) {
		G = aa
		goto H
	}
	u = aa
t:
	if uint32(g) <= uint32(u) {
		v = u
		goto d
	}
	I = u
I:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(l+I))))
	if bA < 0 {
		v = I
		goto d
	}
	aM = I + 1
	if g != aM {
		I = aM
		goto I
	}
s:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
J:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bB == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(b9)
	aP = g
	aQ = b + 16
	ag = s
	aR = l
L:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bD < 1 {
		ah = ag
		goto u
	}
	Fn1868(m, aR)
	a = m.M
	ah = ag
u:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bE == 3 {
		goto v
	}
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	switch bF {
	default:
	case 2:
		goto M
	case 3:
		goto v
	}
	bG = 0
	bH = 2
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(bH)
	aS = Fn1864(m, 1024)
	a = m.M
	if aS == bG {
		goto N
	}
	J = 0
	bI = 3
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(bI)
	*(*int32)(unsafe.Add(a, _consts[3])) = aS
	*(*int64)(unsafe.Add(a, _consts[4])) = 4398046511104
	*(*int64)(unsafe.Add(a, _consts[5])) = 0
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(J)
	*(*int32)(unsafe.Add(a, _consts[7])) = J
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(J)
	*(*int32)(unsafe.Add(a, _consts[9])) = J
v:
	bJ = m.G0
	w = bJ - 32
	m.G0 = w
	aT = Fn1780(m, 1, w+8)
	a = m.M
	if aT != 0 {
		ai = aT
		goto l
	}
	aU = 59
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bK != 2 {
		ai = aU
		goto l
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if bL&36 != 0 {
		ai = aU
		goto l
	}
	aV = 1
O:
	m.G0 = w + 32
	aW = base.B2i32(aV != 0)
	aX = ah
P:
	Fn1666(m, b+36, 1065993, 8)
	a = m.M
	aY = -1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aj == aY {
		goto Q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	x = b + 36
	bo = *(*int64)(unsafe.Add(a, uint32(b)+28))
	n = base.I32_wrap_i64(bo)
	f = base.I32_wrap_i64(int64(uint64(bo) >> 32))
	if f == 0 {
		goto w
	}
	aZ = f + -7
	if uint32(f) < uint32(aZ) {
		goto R
	}
	ak = aZ
S:
	i = 0
T:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n+i))))
	N = base.I32_extend8_s(L)
	if N < 0 {
		goto U
	}
	if ((n+3)&-4-n-i)&3 != 0 {
		goto V
	}
	if uint32(ak) <= uint32(i) {
		y = i
		goto x
	}
	O = i
W:
	a0 = n + O
	bO = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if (bO|bP)&-2139062144 != 0 {
		y = O
		goto x
	}
	al = O + 8
	if uint32(al) < uint32(ak) {
		O = al
		goto W
	}
	y = al
x:
	if uint32(f) <= uint32(y) {
		z = y
		goto e
	}
	Q = y
X:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(n+Q))))
	if bV < 0 {
		z = Q
		goto e
	}
	a4 = Q + 1
	if f != a4 {
		Q = a4
		goto X
	}
w:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bW == 0 {
		goto Z
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(ca)
	ar = f
	as = n
	at = b + 12
	au = K
	av = 1
	aw = 0
y:
	*(*int32)(unsafe.Add(a, uint32(at))) = ar
	Fn1666(m, b+36, 1066001, 14)
	a = m.M
	a5 = -1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ax == a5 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	A = b + 36
	bp = *(*int64)(unsafe.Add(a, uint32(b)+28))
	o = base.I32_wrap_i64(bp)
	bq = int64(uint64(bp) >> 32)
	j = base.I32_wrap_i64(bq)
	if j == 0 {
		goto z
	}
	a6 = j + -7
	if uint32(j) < uint32(a6) {
		goto ab
	}
	az = a6
ac:
	k = 0
ad:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o+k))))
	S = base.I32_extend8_s(R)
	if S < 0 {
		goto ae
	}
	if ((o+3)&-4-o-k)&3 != 0 {
		goto af
	}
	if uint32(az) <= uint32(k) {
		B = k
		goto A
	}
	T = k
ag:
	a7 = o + T
	bY = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if (bY|bZ)&-2139062144 != 0 {
		B = T
		goto A
	}
	aA = T + 8
	if uint32(aA) < uint32(az) {
		T = aA
		goto ag
	}
	B = aA
A:
	if uint32(j) <= uint32(B) {
		C = B
		goto f
	}
	V = B
ah:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(o+V))))
	if b5 < 0 {
		C = V
		goto f
	}
	bb = V + 1
	if j != bb {
		V = bb
		goto ah
	}
z:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b6 == 0 {
		goto aj
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(cb)
	bf = j
	bg = b + 36
	bh = o
ak:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if !(b8 < 1) {
		Fn1868(m, bh)
		a = m.M
	}
al:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if av != 0 {
		goto am
	}
	bj = 0
	if bi != 0 {
		W = bj
		goto g
	}
	D = bj
h:
	m.G0 = b + 48
	return D | aW
B:
	aP = aG
	aQ = b + 20
	ag = X
	aR = X
	goto L
C:
	Z = 0
	goto D
d:
	if uint32(v) < uint32(g) {
		h = v
		goto E
	}
	goto s
G:
	v = h + 1
	goto d
F:
	p = 1103806595072
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[10]))))
	switch bv + -2 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
		c = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = c | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto J
m:
	v = af + 1
	goto d
i:
	ae = h + 2
	if uint32(g) <= uint32(ae) {
		c = 0
		goto a
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(l+ae))))
	if bz <= -65 {
		af = ae
		goto m
	}
	c = 2203318222848
	goto a
aq:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l+aK))))
	switch E + -240 {
	case 0:
		goto ar
	default:
	case 4:
		goto as
	}
	if 2 < uint32((F+15)&255) {
		c = p
		goto a
	}
	if ac < -64 {
		goto n
	}
	c = p
	goto a
at:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l+aJ))))
	switch E + -224 {
	case 0:
		goto au
	default:
	case 13:
		goto av
	}
	if uint32((F+31)&255) < 12 {
		goto aw
	}
	if F&-2 != -18 {
		c = p
		goto a
	}
	if H < -64 {
		goto i
	}
	c = p
	goto a
ax:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(l+ab))))
	if -65 < bw {
		c = p
		goto a
	}
	af = ab
	goto m
ap:
	aK = h + 1
	if uint32(aK) < uint32(g) {
		goto aq
	}
	c = 0
	goto a
ao:
	aJ = h + 1
	if uint32(aJ) < uint32(g) {
		goto at
	}
	c = 0
	goto a
an:
	ab = h + 1
	if uint32(ab) < uint32(g) {
		goto ax
	}
	c = 0
	goto a
av:
	if -97 < H {
		c = p
		goto a
	}
	goto i
au:
	if H&-32 == -96 {
		goto i
	}
	c = p
	goto a
aw:
	if H < -64 {
		goto i
	}
	c = p
	goto a
n:
	aL = h + 2
	if uint32(aL) < uint32(g) {
		goto ay
	}
	c = 0
	goto a
as:
	if -113 < ac {
		c = p
		goto a
	}
	goto n
ar:
	if uint32((ac+112)&255) < 48 {
		goto n
	}
	c = p
	goto a
ay:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(l+aL))))
	if !(bx <= -65) {
		c = 2203318222848
		goto a
	}
	ad = h + 3
	if uint32(g) <= uint32(ad) {
		c = 0
		goto a
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(l+ad))))
	if by < -64 {
		af = ad
		goto m
	}
	c = 3302829850624
	goto a
K:
	if bn != 1 {
		aN = 0
		goto az
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aN = base.B2i32(bC == 48)
az:
	if Y != 0 {
		Fn1868(m, s)
		a = m.M
	}
	aO = 0
	if aN == aO {
		ah = s
		goto u
	}
	aW = aO
	aX = s
	goto P
M:
	Fn92(m, 1125246, 113, 1125188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn27(m, 1, 1024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ai
	aV = bM
	goto O
Q:
	ar = aY
	as = aX
	at = b + 16
	au = X
	av = 1
	aw = 0
	goto y
R:
	ak = 0
	goto S
e:
	if uint32(z) < uint32(f) {
		i = z
		goto T
	}
	goto w
V:
	z = i + 1
	goto e
U:
	q = 1103806595072
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))))
	switch bQ + -2 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
		d = q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = d | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto Y
o:
	z = aq + 1
	goto e
j:
	ap = i + 2
	if uint32(f) <= uint32(ap) {
		d = 0
		goto b
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(n+ap))))
	if bU <= -65 {
		aq = ap
		goto o
	}
	d = 2203318222848
	goto b
aD:
	an = int32(*(*int8)(unsafe.Add(a, uint32(n+a2))))
	switch L + -240 {
	case 0:
		goto aE
	default:
	case 4:
		goto aF
	}
	if 2 < uint32((N+15)&255) {
		d = q
		goto b
	}
	if an < -64 {
		goto p
	}
	d = q
	goto b
aG:
	P = int32(*(*int8)(unsafe.Add(a, uint32(n+a1))))
	switch L + -224 {
	case 0:
		goto aH
	default:
	case 13:
		goto aI
	}
	if uint32((N+31)&255) < 12 {
		goto aJ
	}
	if N&-2 != -18 {
		d = q
		goto b
	}
	if P < -64 {
		goto j
	}
	d = q
	goto b
aK:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(n+am))))
	if -65 < bR {
		d = q
		goto b
	}
	aq = am
	goto o
aC:
	a2 = i + 1
	if uint32(a2) < uint32(f) {
		goto aD
	}
	d = 0
	goto b
aB:
	a1 = i + 1
	if uint32(a1) < uint32(f) {
		goto aG
	}
	d = 0
	goto b
aA:
	am = i + 1
	if uint32(am) < uint32(f) {
		goto aK
	}
	d = 0
	goto b
aI:
	if -97 < P {
		d = q
		goto b
	}
	goto j
aH:
	if P&-32 == -96 {
		goto j
	}
	d = q
	goto b
aJ:
	if P < -64 {
		goto j
	}
	d = q
	goto b
p:
	a3 = i + 2
	if uint32(a3) < uint32(f) {
		goto aL
	}
	d = 0
	goto b
aF:
	if -113 < an {
		d = q
		goto b
	}
	goto p
aE:
	if uint32((an+112)&255) < 48 {
		goto p
	}
	d = q
	goto b
aL:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(n+a3))))
	if !(bS <= -65) {
		d = 2203318222848
		goto b
	}
	ao = i + 3
	if uint32(f) <= uint32(ao) {
		d = 0
		goto b
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(n+ao))))
	if bT < -64 {
		aq = ao
		goto o
	}
	d = 3302829850624
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ar = f
	as = K
	at = b + 12
	au = K
	av = 0
	aw = 1
	goto y
g:
	Fn1868(m, as)
	a = m.M
	D = W
	goto h
aM:
	bl = 256
	if bd < 1 {
		D = bl
		goto h
	}
	W = bl
	goto g
aa:
	bf = a5
	bg = b + 20
	bh = au
	goto ak
ab:
	az = 0
	goto ac
f:
	if uint32(C) < uint32(j) {
		k = C
		goto ad
	}
	goto z
af:
	C = k + 1
	goto f
ae:
	r = 1103806595072
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))))
	switch b0 + -2 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	default:
		e = r
	}
c:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = e | base.I64_extend_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto ai
q:
	C = aF + 1
	goto f
k:
	aE = k + 2
	if uint32(j) <= uint32(aE) {
		e = 0
		goto c
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(o+aE))))
	if b4 <= -65 {
		aF = aE
		goto q
	}
	e = 2203318222848
	goto c
aQ:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(o+a9))))
	switch R + -240 {
	case 0:
		goto aR
	default:
	case 4:
		goto aS
	}
	if 2 < uint32((S+15)&255) {
		e = r
		goto c
	}
	if aC < -64 {
		goto r
	}
	e = r
	goto c
aT:
	U = int32(*(*int8)(unsafe.Add(a, uint32(o+a8))))
	switch R + -224 {
	case 0:
		goto aU
	default:
	case 13:
		goto aV
	}
	if uint32((S+31)&255) < 12 {
		goto aW
	}
	if S&-2 != -18 {
		e = r
		goto c
	}
	if U < -64 {
		goto k
	}
	e = r
	goto c
aX:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(o+aB))))
	if -65 < b1 {
		e = r
		goto c
	}
	aF = aB
	goto q
aP:
	a9 = k + 1
	if uint32(a9) < uint32(j) {
		goto aQ
	}
	e = 0
	goto c
aO:
	a8 = k + 1
	if uint32(a8) < uint32(j) {
		goto aT
	}
	e = 0
	goto c
aN:
	aB = k + 1
	if uint32(aB) < uint32(j) {
		goto aX
	}
	e = 0
	goto c
aV:
	if -97 < U {
		e = r
		goto c
	}
	goto k
aU:
	if U&-32 == -96 {
		goto k
	}
	e = r
	goto c
aW:
	if U < -64 {
		goto k
	}
	e = r
	goto c
r:
	ba = k + 2
	if uint32(ba) < uint32(j) {
		goto aY
	}
	e = 0
	goto c
aS:
	if -113 < aC {
		e = r
		goto c
	}
	goto r
aR:
	if uint32((aC+112)&255) < 48 {
		goto r
	}
	e = r
	goto c
aY:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(o+ba))))
	if !(b2 <= -65) {
		e = 2203318222848
		goto c
	}
	aD = k + 3
	if uint32(j) <= uint32(aD) {
		e = 0
		goto c
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(o+aD))))
	if b3 < -64 {
		aF = aD
		goto q
	}
	e = 3302829850624
	goto c
aj:
	if bq != 1 {
		bc = 0
		goto aZ
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bc = base.B2i32(b7 == 48)
aZ:
	if ax != 0 {
		Fn1868(m, ay)
		a = m.M
	}
	if bc != 0 {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == 0 {
		goto aM
	}
	be = 256
	if bd != 0 {
		W = be
		goto g
	}
	D = be
	goto h
am:
	bk = 512
	if 0 < bi {
		W = bk
		goto g
	}
	D = bk
	goto h
}
func Fn94(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var t, l, c, g, h, i, u, z, A, n, B, o, v, w, C, j int32
	var p, x, D, q, E, r, F, s, e, k, G, y, f int32
	var d, a int64
	if l2 == 0 {
		goto f
	}
	t = l2 + -7
	if uint32(l2) < uint32(t) {
		goto h
	}
	l = t
i:
	c = 0
j:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	h = base.I32_extend8_s(g)
	if h < 0 {
		goto k
	}
	if ((l1+3)&-4-l1-c)&3 != 0 {
		goto l
	}
	if uint32(l) <= uint32(c) {
		e = c
		goto g
	}
	i = c
m:
	u = l1 + i
	z = *(*int32)(unsafe.Add(b, uint32(u+4)))
	A = *(*int32)(unsafe.Add(b, uint32(u)))
	if (z|A)&-2139062144 != 0 {
		e = i
		goto g
	}
	n = i + 8
	if uint32(n) < uint32(l) {
		i = n
		goto m
	}
	e = n
g:
	if uint32(l2) <= uint32(e) {
		f = e
		goto b
	}
	k = e
n:
	G = int32(*(*int8)(unsafe.Add(b, uint32(l1+k))))
	if G < 0 {
		f = k
		goto b
	}
	y = k + 1
	if l2 != y {
		k = y
		goto n
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	return
h:
	l = 0
	goto i
b:
	if uint32(f) < uint32(l2) {
		c = f
		goto j
	}
	goto f
l:
	f = c + 1
	goto b
k:
	d = 1103806595072
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[10]))))
	switch B + -2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		a = d
	}
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = a | base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 1
	return
d:
	f = s + 1
	goto b
c:
	r = c + 2
	if uint32(l2) <= uint32(r) {
		a = 0
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(l1+r))))
	if F <= -65 {
		s = r
		goto d
	}
	a = 2203318222848
	goto a
r:
	p = int32(*(*int8)(unsafe.Add(b, uint32(l1+w))))
	switch g + -240 {
	case 0:
		goto s
	default:
	case 4:
		goto t
	}
	if 2 < uint32((h+15)&255) {
		a = d
		goto a
	}
	if p < -64 {
		goto e
	}
	a = d
	goto a
u:
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+v))))
	switch g + -224 {
	case 0:
		goto v
	default:
	case 13:
		goto w
	}
	if uint32((h+31)&255) < 12 {
		goto x
	}
	if h&-2 != -18 {
		a = d
		goto a
	}
	if j < -64 {
		goto c
	}
	a = d
	goto a
y:
	C = int32(*(*int8)(unsafe.Add(b, uint32(l1+o))))
	if -65 < C {
		a = d
		goto a
	}
	s = o
	goto d
q:
	w = c + 1
	if uint32(w) < uint32(l2) {
		goto r
	}
	a = 0
	goto a
p:
	v = c + 1
	if uint32(v) < uint32(l2) {
		goto u
	}
	a = 0
	goto a
o:
	o = c + 1
	if uint32(o) < uint32(l2) {
		goto y
	}
	a = 0
	goto a
w:
	if -97 < j {
		a = d
		goto a
	}
	goto c
v:
	if j&-32 == -96 {
		goto c
	}
	a = d
	goto a
x:
	if j < -64 {
		goto c
	}
	a = d
	goto a
e:
	x = c + 2
	if uint32(x) < uint32(l2) {
		goto z
	}
	a = 0
	goto a
t:
	if -113 < p {
		a = d
		goto a
	}
	goto e
s:
	if uint32((p+112)&255) < 48 {
		goto e
	}
	a = d
	goto a
z:
	D = int32(*(*int8)(unsafe.Add(b, uint32(l1+x))))
	if !(D <= -65) {
		a = 2203318222848
		goto a
	}
	q = c + 3
	if uint32(l2) <= uint32(q) {
		a = 0
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(l1+q))))
	if E < -64 {
		s = q
		goto d
	}
	a = 3302829850624
	goto a
}
func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, T, U, aS, aT, c, V, j, W, aU, k, X, aV, l, Y int32
	var Z, aW, n, aa, aX, o, ab, aY, p, ac, aZ, ad, ae, af, q, r int32
	var a0, s, a1, ag, ah, a2, ai, t, aj, g, a3, ak, u, v, a4, a5 int32
	var a6, a7, a8, a9, al, w, am, ba, x, an, bb, y, ao, bc, z, ap int32
	var bd, aq, ar, as, A, B, be, C, bf, at, au, bg, av, D, aw, h int32
	var bh, ax, E, F, ay, G, az, bi, H, aA, bj, I, aB, bk, J, aC int32
	var bl, aD, aE, aF, K, L, bm, N, bn, aG, aH, bo, aI, O, aJ, i int32
	var bp, aK, P, Q, e, d, bq, aL, aM, br, f, bs, bt, bu, bv, aN int32
	var aO, aP, bw, bx, aQ, by, bz, bA, bB, bC, R, S int32
	var bD int64
	aR = m.G0
	b = aR - 16
	m.G0 = b
	switch l1 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 13:
		goto p
	case 34:
		goto q
	case 39:
		goto r
	default:
	}
	if l1 == 92 {
		goto s
	}
m:
	if uint32(l1+-32) < 95 {
		goto c
	}
	if l1&2097150 == 65438 {
		goto c
	}
	if uint32(l1) < 32 {
		goto a
	}
	if uint32(l1+-127) < 33 {
		goto a
	}
	if uint32(l1+-57344) < 6400 {
		goto a
	}
	if uint32(l1+-983040) < 65534 {
		goto a
	}
	if l1 == 32 {
		goto a
	}
	if uint32(l1+-1048576) < 65534 {
		goto a
	}
	if uint32(l1) < 133 {
		goto f
	}
	T = 0
	U = int32(uint32(l1) >> 8)
	switch U + -22 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		c = T
		goto d
	case 10:
		goto u
	case 26:
		goto v
	default:
	}
	if U != 0 {
		c = T
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1&255)+uint32(_consts[12]))))
	c = aS
d:
	if c&1 != 0 {
		goto a
	}
	if uint32(l1) < 768 {
		goto w
	}
	V = 0
	if uint32(l1) < 69291 {
		goto x
	}
	j = 16
y:
	W = j | 8
	aU = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[13])))
	if uint32(l1) < uint32(aU&2097151) {
		goto z
	}
	k = W
A:
	X = k | 4
	aV = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[13])))
	if uint32(l1) < uint32(aV&2097151) {
		goto B
	}
	l = X
C:
	Y = 2
	Z = l | Y
	aW = *(*int32)(unsafe.Add(a, uint32(Z<<(uint(Y)%32))+uint32(_consts[13])))
	if uint32(l1) < uint32(aW&2097151) {
		goto D
	}
	n = Z
E:
	aa = n + 1
	aX = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[13])))
	if uint32(l1) < uint32(aX&2097151) {
		goto F
	}
	o = aa
G:
	ab = o + 1
	aY = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[13])))
	if uint32(l1) < uint32(aY&2097151) {
		goto H
	}
	p = ab
I:
	ac = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(p<<(uint(ac)%32))+uint32(_consts[13])))
	ad = 11
	ae = aZ << (uint(ad) % 32)
	af = l1 << (uint(ad) % 32)
	q = base.B2i32(ae == af) + base.B2i32(uint32(ae) < uint32(af)) + p
	r = q << (uint(ac) % 32)
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	s = int32(uint32(a0) >> 21)
	if 31 < uint32(q) {
		ah = 779
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	ag = int32(uint32(a1) >> 21)
	if q == 0 {
		ai = V
		t = ag
		goto K
	}
	ah = ag
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	ai = a2 & 2097151
	t = ah
K:
	if t+(s^-1) == 0 {
		v = s
		goto g
	}
	aj = 0
	g = s
L:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
	ak = aj + a3
	if uint32(l1-ai) < uint32(ak) {
		v = g
		goto g
	}
	u = g + 1
	if t+-1 != u {
		aj = ak
		g = u
		goto L
	}
	v = u
g:
	if v&1 == 0 {
		goto h
	}
a:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aM)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aM)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>20))+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(br)
	f = 15
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&f)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8)&f)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>12)&f)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>16)&f)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bv)
	aN = b + 6
	aO = int32(uint32(base.I32_clz(l1|1)) >> 2)
	aP = aN + aO
	bw = 123
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bw)
	bx = 117
	*(*uint8)(unsafe.Add(a, uint32(aP+-1))) = uint8(bx)
	aQ = aO + -2
	by = 92
	*(*uint8)(unsafe.Add(a, uint32(aN+aQ))) = uint8(by)
	bD = *(*int64)(unsafe.Add(a, uint32(b)+6))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	bz = 125
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1&f)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bA)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bB)
	R = 10
	S = aQ
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(S)
	m.G0 = b + 16
	return
b:
	R = 2
	S = 0
	goto i
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bC = 8796
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bC)
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = 129
	S = 128
	goto i
f:
	e = 1
	if uint32(l1) < 888 {
		d = e
		goto e
	}
	if uint32(l1) < 262142 {
		goto N
	}
	if l1 == 917505 {
		d = e
		goto e
	}
	if uint32(l1+-917536) < 96 {
		d = e
		goto e
	}
	if uint32(l1+-917760) < 240 {
		d = e
		goto e
	}
	if uint32(l1+-983040) < 65534 {
		d = e
		goto e
	}
	d = base.B2i32(uint32(l1+-1048576) < 65534)
e:
	aL = d
O:
	if aL != 0 {
		goto c
	}
	goto a
h:
	al = 0
	if uint32(l1) < 65024 {
		goto P
	}
	w = 6
Q:
	am = w + 3
	ba = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[18])))
	if uint32(l1) < uint32(ba&2097151) {
		goto R
	}
	x = am
S:
	an = x + 1
	bb = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[18])))
	if uint32(l1) < uint32(bb&2097151) {
		goto T
	}
	y = an
U:
	ao = y + 1
	bc = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[18])))
	if uint32(l1) < uint32(bc&2097151) {
		goto V
	}
	z = ao
W:
	ap = 2
	bd = *(*int32)(unsafe.Add(a, uint32(z<<(uint(ap)%32))+uint32(_consts[18])))
	aq = 11
	ar = bd << (uint(aq) % 32)
	as = l1 << (uint(aq) % 32)
	A = base.B2i32(ar == as) + base.B2i32(uint32(ar) < uint32(as)) + z
	B = A << (uint(ap) % 32)
	be = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	C = int32(uint32(be) >> 21)
	if 10 < uint32(A) {
		au = 35
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	at = int32(uint32(bf) >> 21)
	if A == 0 {
		av = al
		D = at
		goto Y
	}
	au = at
X:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	av = bg & 2097151
	D = au
Y:
	if D+(C^-1) == 0 {
		F = C
		goto j
	}
	aw = 0
	h = C
Z:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))))
	ax = aw + bh
	if uint32(l1-av) < uint32(ax) {
		F = h
		goto j
	}
	E = h + 1
	if D+-1 != E {
		aw = ax
		h = E
		goto Z
	}
	F = E
j:
	if F&1 != 0 {
		goto a
	}
	ay = 0
	if uint32(l1) < 69821 {
		goto aa
	}
	G = 5
ab:
	az = G + 3
	bi = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[22])))
	if uint32(l1) < uint32(bi&2097151) {
		goto ac
	}
	H = az
ad:
	aA = H + 1
	bj = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[22])))
	if uint32(l1) < uint32(bj&2097151) {
		goto ae
	}
	I = aA
af:
	aB = I + 1
	bk = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[22])))
	if uint32(l1) < uint32(bk&2097151) {
		goto ag
	}
	J = aB
ah:
	aC = 2
	bl = *(*int32)(unsafe.Add(a, uint32(J<<(uint(aC)%32))+uint32(_consts[22])))
	aD = 11
	aE = bl << (uint(aD) % 32)
	aF = l1 << (uint(aD) % 32)
	K = base.B2i32(aE == aF) + base.B2i32(uint32(aE) < uint32(aF)) + J
	L = K << (uint(aC) % 32)
	bm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	N = int32(uint32(bm) >> 21)
	if 9 < uint32(K) {
		aH = 43
		goto ai
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	aG = int32(uint32(bn) >> 21)
	if K == 0 {
		aI = ay
		O = aG
		goto aj
	}
	aH = aG
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	aI = bo & 2097151
	O = aH
aj:
	if O+(N^-1) == 0 {
		Q = N
		goto k
	}
	aJ = 0
	i = N
ak:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	aK = aJ + bp
	if uint32(l1-aI) < uint32(aK) {
		Q = i
		goto k
	}
	P = i + 1
	if O+-1 != P {
		aJ = aK
		i = P
		goto ak
	}
	Q = P
k:
	if Q&1 != 0 {
		goto a
	}
	goto f
w:
	if uint32(l1) < 173 {
		goto f
	}
	goto h
q:
	if l3 != 0 {
		goto M
	}
	goto c
r:
	if l2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a9 = 10076
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a9)
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a8 = 12380
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a8)
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a7 = 29276
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a7)
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a6 = 29788
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a6)
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a5 = 28252
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a5)
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a4 = 23644
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a4)
	goto b
u:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1&255)+uint32(_consts[12]))))
	c = int32(uint32(aT&2) >> 1)
	goto d
v:
	c = base.B2i32(l1 == 12288)
	goto d
t:
	c = base.B2i32(l1 == 5760)
	goto d
x:
	j = V
	goto y
z:
	k = j
	goto A
B:
	l = k
	goto C
D:
	n = l
	goto E
F:
	o = n
	goto G
H:
	p = o
	goto I
P:
	w = al
	goto Q
R:
	x = w
	goto S
T:
	y = x
	goto U
V:
	z = y
	goto W
aa:
	G = ay
	goto ab
ac:
	H = G
	goto ad
ae:
	I = H
	goto af
ag:
	J = I
	goto ah
N:
	bq = Fn96(m, l1)
	a = m.M
	aL = bq ^ 1
	goto O
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, P, e, d, Q, R, S, z, n, o, j, A, T, U, V, W int32
	var p, B, q, X, Y, Z, C, aa, ab, ac, ad, k, r, s, ae, aJ int32
	var af, ag, ah, aK, f, aL, g, ai, aj, t, ak, D, E, u, l, al int32
	var am, an, ao, ap, F, v, w, aq, ar, G, as, at, au, aM, h, aN int32
	var i, av, H, I, aO, b, aw, J, K, aP, c, L, ax int32
	var ay, aQ, aR, az, N, aA, aB, aC, aS, aT, aD, O, aE, aF, x, aG int64
	var y, aH int64
	aI = m.G0
	P = 160
	e = aI - P
	m.G0 = e
	base.MemoryFill(m, e, int32(0), P)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(d) < uint32(l2) {
		goto c
	}
	if 41 <= uint32(d) {
		goto d
	}
	Q = l1 + l2<<2
	if d == 0 {
		goto e
	}
	R = 0
	S = l1
	z = R
	n = R
f:
	o = S
	j = z
	A = e + z<<2
g:
	if o == Q {
		L = n
		goto a
	}
	T = 4
	U = j + 1
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = o + T
	if V == 0 {
		o = W
		j = U
		A = A + T
		goto g
	}
	p = j
	B = l0
	q = A
	X = d << 2
	ay = 0
h:
	if 40 <= uint32(p) {
		goto i
	}
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	az = ay + aQ + aR*base.I64_extend_i32_u(V)
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(az)
	N = int64(uint64(az) >> 32)
	Y = 4
	Z = X + -4
	if Z != 0 {
		p = p + 1
		B = B + Y
		q = q + Y
		X = Z
		ay = N
		goto h
	}
	if N == 0 {
		aa = d
		goto j
	}
	C = j + d
	if 40 <= uint32(C) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+C<<2))) = base.I32_wrap_i64(N)
	aa = d + 1
j:
	ab = aa + j
	if uint32(ab) < uint32(n) {
		goto l
	}
	ac = ab
m:
	S = W
	z = U
	n = ac
	goto f
a:
	ax = 160
	base.MemoryCopy(m, l0, e, ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = L
	m.G0 = e + ax
	return l0
n:
	aw = 0
	J = 40
	K = 1069376
	aP = m.G0
	c = aP - 32
	m.G0 = c
	if uint32(J) < uint32(d) {
		goto o
	}
	y = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aw) <= uint32(d) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 0
	H = 40
	I = 1069376
	aO = m.G0
	b = aO - 32
	m.G0 = b
	if uint32(H) < uint32(d) {
		goto q
	}
	x = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(av) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if 41 <= uint32(d) {
		goto n
	}
	ai = 2
	aj = 0
	t = aj
	ak = l0
	D = aj
s:
	E = e + D<<2
	u = ak
	l = D
t:
	if u == l0+d<<(uint(ai)%32) {
		L = t
		goto a
	}
	al = 4
	am = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = u + al
	if an == 0 {
		E = E + al
		u = ao
		l = am
		goto t
	}
	ap = l2 << (uint(ai) % 32)
	F = l1
	v = l
	w = E
	aC = 0
u:
	if 40 <= uint32(v) {
		goto v
	}
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	aD = aC + aS + aT*base.I64_extend_i32_u(an)
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(aD)
	O = int64(uint64(aD) >> 32)
	aq = 4
	ar = ap + -4
	if ar != 0 {
		ap = ar
		F = F + aq
		v = v + 1
		w = w + aq
		aC = O
		goto u
	}
	if O == 0 {
		as = l2
		goto w
	}
	G = l + l2
	if 40 <= uint32(G) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e+G<<2))) = base.I32_wrap_i64(O)
	as = l2 + 1
w:
	at = as + l
	if uint32(at) < uint32(t) {
		goto y
	}
	au = at
z:
	t = au
	ak = ao
	D = am
	goto s
i:
	aL = m.G0
	g = aL - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	aB = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aB | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aB | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = m.G0
	f = aK - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	aA = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aA | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aA | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = 0
	k = l1
	r = ad
	s = ad
b:
	if k == Q {
		L = r
		goto a
	}
	ae = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	af = k + 4
	if aJ == 0 {
		k = af
		s = ae
		goto b
	}
	ag = s + 0
	if uint32(ag) < uint32(r) {
		goto A
	}
	ah = ag
B:
	k = af
	r = ah
	s = ae
	goto b
l:
	ac = n
	goto m
A:
	ah = r
	goto B
v:
	aN = m.G0
	i = aN - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	aF = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aF | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aF | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aM = m.G0
	h = aM - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	aE = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aE | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto C
y:
	au = t
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	aG = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	aH = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bo, ad, ae, af, E, d, j, F, G, H, ag, I, ah, ai, aj, ak int32
	var al, J, k, bp, l, bq, br, bs, am, K, an, ao, ap, L, aq, bt int32
	var ar, as, at, au, av, N, bu, aw, bv, ax, bw, n, e, O, f, ay int32
	var g, P, az, aA, c, aB, aC, o, p, q, r, aD, aE, aF, aG, aH int32
	var Q, aI, aJ, R, aK, aL, aM, aN, aO, s, aP, aQ, aR, aS, S, t int32
	var bx, u, by, bz, bA, T, U, aT, aU, V, aV, aW, bB, aX, aY, v int32
	var aZ, a0, a1, a2, a3, W, w, bC, x, bD, bE, bF, X, Y, a4, a5 int32
	var a6, a7, Z, bG, a8, a9, y, z, h, A, B, ba, bb, bH, i, bc int32
	var C, D, bd, bI, be, bJ, bf, bg, aa, ab, bK, bL, bh, bM, bN, bO int32
	var bi, bP, bj, ac, bk, bl, bQ, bm, bR, bS, bT, bU, b int32
	var bn int64
	if l1 != 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = l5 + 1
	d = bo
	j = 45
k:
	if d&8388608 != 0 {
		goto l
	}
	z = 0
	h = E
m:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(A) <= uint32(h) {
		goto n
	}
	if d&16777216 != 0 {
		goto o
	}
	B = A - h
	switch int32(uint32(d)>>29) & 3 {
	default:
		i = 0
	case 1, 3:
		goto p
	case 2:
		goto q
	}
e:
	bc = d & 2097151
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = i & 65535
	if bd == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	be = 0
r:
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, D, bc)
	a = m.M
	if bJ != 0 {
		b = 1
		goto a
	}
	bf = be + 1
	if uint32(bd) <= uint32(bf&65535) {
		goto f
	}
	be = bf
	goto r
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = ad & 2097152
	if ae != 0 {
		goto s
	}
	af = -1
t:
	E = int32(uint32(ae)>>21) + l5
	d = ad
	j = af
	goto k
s:
	af = 43
	goto t
l:
	if uint32(l3) < 16 {
		goto u
	}
	F = (l2 + 3) & -4
	G = F - l2
	if uint32(l3) < uint32(G) {
		goto g
	}
	H = l3 - G
	ag = int32(uint32(H) >> 2)
	if ag == 0 {
		goto g
	}
	I = H & 3
	ah = 0
	if F == l2 {
		au = ah
		goto v
	}
	ai = 0
	aj = l2 - F
	if 4294967292 < uint32(aj) {
		an = ai
		ao = ai
		goto w
	}
	ak = 0
	al = ak
	J = ak
x:
	k = l2 + J
	bp = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = -65
	bq = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(k+3))))
	am = al + base.B2i32(l < bp) + base.B2i32(l < bq) + base.B2i32(l < br) + base.B2i32(l < bs)
	K = J + 4
	if K != 0 {
		al = am
		J = K
		goto x
	}
	an = am
	ao = K
w:
	ap = an
	L = l2 + ao
	aq = aj
y:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ar = ap + base.B2i32(-65 < bt)
	as = 1
	at = aq + as
	if at != 0 {
		ap = ar
		L = L + as
		aq = at
		goto y
	}
	au = ar
v:
	av = l2 + G
	if I == 0 {
		n = ah
		goto b
	}
	N = av + H&2147483644
	bu = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aw = base.B2i32(-65 < bu)
	if I == 1 {
		n = aw
		goto b
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(N)+1)))
	ax = aw + base.B2i32(-65 < bv)
	if I == 2 {
		n = ax
		goto b
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	n = ax + base.B2i32(-65 < bw)
b:
	e = ag
	O = n + au
	f = av
z:
	if e == 0 {
		v = O
		goto c
	}
	ay = 192
	if uint32(e) < uint32(ay) {
		goto A
	}
	g = ay
B:
	P = g & 3
	az = g << 2
	aA = az & 1008
	if aA != 0 {
		goto C
	}
	Q = 0
D:
	aI = 16711935
	aJ = int32(uint32((int32(uint32(Q)>>8)&aI+Q&aI)*65537)>>16) + O
	if P == 0 {
		e = e - g
		O = aJ
		f = f + az
		goto z
	}
	R = f + g&252<<2
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = (int32(uint32(aK^-1)>>7) | int32(uint32(aK)>>6)) & 16843009
	if P == 1 {
		s = aL
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aN = (int32(uint32(aM^-1)>>7)|int32(uint32(aM)>>6))&16843009 + aL
	if P == 2 {
		s = aN
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	s = (int32(uint32(aO^-1)>>7)|int32(uint32(aO)>>6))&16843009 + aN
h:
	v = int32(uint32((int32(uint32(s)>>8)&459007+s&16711935)*65537)>>16) + aJ
c:
	aZ = v
E:
	y = aZ
d:
	z = l2
	h = y + E
	goto m
u:
	if l3 != 0 {
		goto F
	}
	y = 0
	goto d
g:
	if l3 != 0 {
		goto G
	}
	aZ = 0
	goto E
A:
	g = e
	goto B
C:
	c = f
	aB = 0
H:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	o = -1
	p = 7
	q = 6
	r = 16843009
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aG = (int32(uint32(aC^o)>>(uint(p)%32))|int32(uint32(aC)>>(uint(q)%32)))&r + aB + (int32(uint32(aD^o)>>(uint(p)%32))|int32(uint32(aD)>>(uint(q)%32)))&r + (int32(uint32(aE^o)>>(uint(p)%32))|int32(uint32(aE)>>(uint(q)%32)))&r + (int32(uint32(aF^o)>>(uint(p)%32))|int32(uint32(aF)>>(uint(q)%32)))&r
	aH = c + 16
	if aH != f+aA {
		c = aH
		aB = aG
		goto H
	}
	Q = aG
	goto D
G:
	aP = l3 & 3
	aQ = 0
	if uint32(l3) < 4 {
		aT = aQ
		aU = aQ
		goto I
	}
	aR = 0
	aS = aR
	S = aR
J:
	t = l2 + S
	bx = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = -65
	by = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	T = aS + base.B2i32(u < bx) + base.B2i32(u < by) + base.B2i32(u < bz) + base.B2i32(u < bA)
	U = S + 4
	if l3&-4 != U {
		aS = T
		S = U
		goto J
	}
	if aP == 0 {
		v = T
		goto c
	}
	aT = T
	aU = U
I:
	V = l2 + aU
	aV = aP
	aW = aT
K:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aX = aW + base.B2i32(-65 < bB)
	aY = aV + -1
	if aY != 0 {
		V = V + 1
		aV = aY
		aW = aX
		goto K
	}
	v = aX
	goto c
F:
	a0 = l3 & 3
	a1 = 0
	if uint32(l3) < 4 {
		a4 = a1
		a5 = a1
		goto L
	}
	a2 = 0
	a3 = a2
	W = a2
M:
	w = l2 + W
	bC = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	x = -65
	bD = int32(*(*int8)(unsafe.Add(a, uint32(w+1))))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(w+2))))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(w+3))))
	X = a3 + base.B2i32(x < bC) + base.B2i32(x < bD) + base.B2i32(x < bE) + base.B2i32(x < bF)
	Y = W + 4
	if l3&12 != Y {
		a3 = X
		W = Y
		goto M
	}
	if a0 == 0 {
		y = X
		goto d
	}
	a4 = X
	a5 = Y
L:
	a6 = a4
	a7 = a0
	Z = l2 + a5
N:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	a8 = a6 + base.B2i32(-65 < bG)
	a9 = a7 + -1
	if a9 != 0 {
		a6 = a8
		a7 = a9
		Z = Z + 1
		goto N
	}
	y = a8
	goto d
a:
	return b
O:
	bT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, ba, l4, l5)
	a = m.M
	b = bU
	goto a
i:
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, aa, l4, l5)
	a = m.M
	if bS != 0 {
		b = bg
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	return 0
P:
	bl = 0
Q:
	bQ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, aa, 48)
	a = m.M
	if bQ != 0 {
		goto R
	}
	bm = bl + 1
	if uint32((A-h)&65535) <= uint32(bm&65535) {
		goto i
	}
	bl = bm
	goto Q
f:
	bh = 1
	bM = Fn111(m, D, C, j, z, l3)
	a = m.M
	if bM != 0 {
		b = bh
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bO = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, D, l4, l5)
	a = m.M
	if bO != 0 {
		b = bh
		goto a
	}
	bi = 65535
	if B&bi != i&bi {
		goto S
	}
	return 0
o:
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_wrap_i64(bn)&-1612709888 | 536870960
	bg = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = Fn111(m, aa, ab, j, z, l3)
	a = m.M
	if bK != 0 {
		b = bg
		goto a
	}
	if A == h&65535 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	goto P
q:
	i = int32(uint32(B&65534) >> 1)
	goto e
p:
	i = B
	goto e
n:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = Fn111(m, ba, bb, j, z, l3)
	a = m.M
	if bH == 0 {
		goto O
	}
	return 1
S:
	bP = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bj = 0
T:
	ac = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, D, bc)
	a = m.M
	if ac != 0 {
		b = ac
		goto a
	}
	bk = bj + 1
	if uint32(bk&65535) < uint32((B-i)&65535) {
		bj = bk
		goto T
	}
	b = ac
	goto a
R:
	return 1
}
func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, B, C, D, E, ad, F, ae, af, ag, ah, ai, G, k, bm, l int32
	var bn, bo, bp, aj, H, ak, al, am, I, an, bq, ao, ap, aq, ar, as int32
	var J, br, at, bs, au, bt, n, f, K, g, av, h, L, aw, ax, c int32
	var ay, az, o, p, q, r, aA, aB, aC, aD, aE, N, aF, aG, O, aH int32
	var aI, aJ, aK, aL, s, aM, aN, aO, aP, P, t, bu, u, bv, bw, bx int32
	var Q, R, aQ, aR, S, aS, aT, by, aU, aV, v, aW, aX, aY, aZ, a0 int32
	var T, w, bz, x, bA, bB, bC, U, V, a1, a2, a3, a4, W, bD, a5 int32
	var a6, X, Y, b, Z, a7, y, a8, a9, ba, bb, bc, d, e, bd, z int32
	var i, be, aa, ab, bf, bE, bg, bF, bh, bG, bH, bi, bI, bj, ac, bk int32
	var bl, bJ, bK, bL, bM, A int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&402653184 == 0 {
		bl = l2
		goto e
	}
	if j&268435456 == 0 {
		goto j
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if B != 0 {
		goto k
	}
	ba = 0
l:
	bb = ba
	bc = 0
m:
	d = bb
	e = B - bc
a:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(bd) <= uint32(e) {
		bl = d
		goto e
	}
	z = bd - e
	switch int32(uint32(j)>>29) & 3 {
	default:
		i = 0
	case 1:
		goto n
	case 2:
		goto o
	}
f:
	be = j & 2097151
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = i & 65535
	if bf == 0 {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bg = 0
q:
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, ab, be)
	a = m.M
	if bF != 0 {
		A = 1
		goto b
	}
	bh = bg + 1
	if uint32(bh&65535) < uint32(bf) {
		bg = bh
		goto q
	}
p:
	bG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, ab, l1, d)
	a = m.M
	if bH == 0 {
		goto r
	}
	return 1
b:
	return A
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, bJ, l1, bl)
	a = m.M
	A = bM
	goto b
k:
	X = 0
	Y = B
	b = l1
s:
	if b == l1+l2 {
		bb = X
		bc = Y
		goto m
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if Z <= -1 {
		goto t
	}
	y = b + 1
g:
	a8 = y - b + X
	a9 = Y + -1
	if a9 != 0 {
		X = a8
		Y = a9
		b = y
		goto s
	}
	ba = a8
	goto l
j:
	if uint32(l2) < 16 {
		goto u
	}
	C = (l1 + 3) & -4
	D = C - l1
	if uint32(l2) < uint32(D) {
		goto h
	}
	E = l2 - D
	ad = int32(uint32(E) >> 2)
	if ad == 0 {
		goto h
	}
	F = E & 3
	ae = 0
	if C == l1 {
		ar = ae
		goto v
	}
	af = 0
	ag = l1 - C
	if 4294967292 < uint32(ag) {
		ak = af
		al = af
		goto w
	}
	ah = 0
	ai = ah
	G = ah
x:
	k = l1 + G
	bm = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = -65
	bn = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(k+3))))
	aj = ai + base.B2i32(l < bm) + base.B2i32(l < bn) + base.B2i32(l < bo) + base.B2i32(l < bp)
	H = G + 4
	if H != 0 {
		ai = aj
		G = H
		goto x
	}
	ak = aj
	al = H
w:
	am = ak
	I = l1 + al
	an = ag
y:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	ao = am + base.B2i32(-65 < bq)
	ap = 1
	aq = an + ap
	if aq != 0 {
		am = ao
		I = I + ap
		an = aq
		goto y
	}
	ar = ao
v:
	as = l1 + D
	if F == 0 {
		n = ae
		goto c
	}
	J = as + E&2147483644
	br = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	at = base.B2i32(-65 < br)
	if F == 1 {
		n = at
		goto c
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(J)+1)))
	au = at + base.B2i32(-65 < bs)
	if F == 2 {
		n = au
		goto c
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(J)+2)))
	n = au + base.B2i32(-65 < bt)
c:
	f = ad
	K = n + ar
	g = as
z:
	if f == 0 {
		v = K
		goto d
	}
	av = 192
	if uint32(f) < uint32(av) {
		goto A
	}
	h = av
B:
	L = h & 3
	aw = h << 2
	ax = aw & 1008
	if ax != 0 {
		goto C
	}
	N = 0
D:
	aF = 16711935
	aG = int32(uint32((int32(uint32(N)>>8)&aF+N&aF)*65537)>>16) + K
	if L == 0 {
		f = f - h
		K = aG
		g = g + aw
		goto z
	}
	O = g + h&252<<2
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = (int32(uint32(aH^-1)>>7) | int32(uint32(aH)>>6)) & 16843009
	if L == 1 {
		s = aI
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aK = (int32(uint32(aJ^-1)>>7)|int32(uint32(aJ)>>6))&16843009 + aI
	if L == 2 {
		s = aK
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	s = (int32(uint32(aL^-1)>>7)|int32(uint32(aL)>>6))&16843009 + aK
i:
	v = int32(uint32((int32(uint32(s)>>8)&459007+s&16711935)*65537)>>16) + aG
d:
	aW = v
E:
	d = l2
	e = aW
	goto a
u:
	if l2 != 0 {
		goto F
	}
	d = l2
	e = 0
	goto a
h:
	if l2 != 0 {
		goto G
	}
	aW = 0
	goto E
A:
	h = f
	goto B
C:
	c = g
	ay = 0
H:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	o = -1
	p = 7
	q = 6
	r = 16843009
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aD = (int32(uint32(az^o)>>(uint(p)%32))|int32(uint32(az)>>(uint(q)%32)))&r + ay + (int32(uint32(aA^o)>>(uint(p)%32))|int32(uint32(aA)>>(uint(q)%32)))&r + (int32(uint32(aB^o)>>(uint(p)%32))|int32(uint32(aB)>>(uint(q)%32)))&r + (int32(uint32(aC^o)>>(uint(p)%32))|int32(uint32(aC)>>(uint(q)%32)))&r
	aE = c + 16
	if aE != g+ax {
		c = aE
		ay = aD
		goto H
	}
	N = aD
	goto D
G:
	aM = l2 & 3
	aN = 0
	if uint32(l2) < 4 {
		aQ = aN
		aR = aN
		goto I
	}
	aO = 0
	aP = aO
	P = aO
J:
	t = l1 + P
	bu = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = -65
	bv = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	Q = aP + base.B2i32(u < bu) + base.B2i32(u < bv) + base.B2i32(u < bw) + base.B2i32(u < bx)
	R = P + 4
	if l2&-4 != R {
		aP = Q
		P = R
		goto J
	}
	if aM == 0 {
		v = Q
		goto d
	}
	aQ = Q
	aR = R
I:
	S = l1 + aR
	aS = aM
	aT = aQ
K:
	by = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aU = aT + base.B2i32(-65 < by)
	aV = aS + -1
	if aV != 0 {
		S = S + 1
		aS = aV
		aT = aU
		goto K
	}
	v = aU
	goto d
F:
	aX = l2 & 3
	aY = 0
	if uint32(l2) < 4 {
		a1 = aY
		a2 = aY
		goto L
	}
	aZ = 0
	a0 = aZ
	T = aZ
M:
	w = l1 + T
	bz = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	x = -65
	bA = int32(*(*int8)(unsafe.Add(a, uint32(w+1))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(w+2))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(w+3))))
	U = a0 + base.B2i32(x < bz) + base.B2i32(x < bA) + base.B2i32(x < bB) + base.B2i32(x < bC)
	V = T + 4
	if l2&12 != V {
		a0 = U
		T = V
		goto M
	}
	if aX == 0 {
		d = l2
		e = U
		goto a
	}
	a1 = U
	a2 = V
L:
	a3 = a1
	a4 = aX
	W = l1 + a2
N:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	a5 = a3 + base.B2i32(-65 < bD)
	a6 = a4 + -1
	if a6 != 0 {
		a3 = a5
		a4 = a6
		W = W + 1
		goto N
	}
	d = l2
	e = a5
	goto a
t:
	if !(4294967264 <= uint32(Z)) {
		y = b + 2
		goto g
	}
	if 4294967279 < uint32(Z) {
		goto O
	}
	a7 = 3
P:
	y = b + a7
	goto g
O:
	a7 = 4
	goto P
o:
	i = int32(uint32(z&65534) >> 1)
	goto f
n:
	i = z
	goto f
r:
	bi = 65535
	if z&bi == i&bi {
		return 0
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bj = 0
Q:
	ac = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, ab, be)
	a = m.M
	if ac != 0 {
		A = ac
		goto b
	}
	bk = bj + 1
	if uint32((z-i)&65535) <= uint32(bk&65535) {
		A = ac
		goto b
	}
	bj = bk
	goto Q
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, g, B, i, s, t, U, C, u, b, h, o, v, d, j, w int32
	var D, E, k, V, F, x, G, W, H, I, X, l, c, J, K, L int32
	var N, p, Y, Z, O, aa, ab, ac, ad, P, y, z, Q, A, R, S int32
	var e, f, ae, af, q, n, ag, ah, ai, r int32
	T = m.G0
	g = T - 16
	m.G0 = g
	B = 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	U = m.T0[t].(func(*base.Module, int32, int32) int32)(m, i, 34)
	a = m.M
	if U != 0 {
		r = B
		goto c
	}
	if l1 != 0 {
		goto l
	}
	C = 0
	q = C
	n = C
d:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, i, l0+n, q-n)
	a = m.M
	if ah != 0 {
		r = B
		goto c
	}
	ai = m.T0[t].(func(*base.Module, int32, int32) int32)(m, i, 34)
	a = m.M
	r = ai
c:
	m.G0 = g + 16
	return r
e:
	r = 1
	goto c
a:
	Fn121(m, l0, l1, f, e, 1074444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = 0
	b = u
	h = u
	o = l1
	v = l0
m:
	d = 0
n:
	j = v + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((w+-127)&255) < 161 {
		goto f
	}
	if w == 34 {
		goto f
	}
	if w == 92 {
		goto f
	}
	D = d + 1
	if o != D {
		d = D
		goto n
	}
	e = o + h
	f = b
o:
	if uint32(e) < uint32(f) {
		goto a
	}
	if uint32(l1) < uint32(e) {
		goto a
	}
	if f != l1 {
		goto p
	}
	q = e
	n = l1
	goto d
q:
	e = R + d
	f = z
	goto o
f:
	E = j + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if k <= -1 {
		goto r
	}
	l = E
	c = k & 255
g:
	J = 1
	Fn97(m, g, c, 0, J)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	N = K - L
	if N&255 == J {
		z = b
		goto h
	}
	p = h + d
	if uint32(p) < uint32(b) {
		goto b
	}
	if uint32(l1) < uint32(p) {
		goto b
	}
	if b == l1 {
		goto i
	}
	if b == 0 {
		goto s
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l0+b))))
	if Y <= -65 {
		goto b
	}
s:
	if p+(u-l1) == 0 {
		goto i
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+d))))
	if Z <= -65 {
		goto b
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aa = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, i, l0+b, h-b+d)
	a = m.M
	if aa == 0 {
		goto t
	}
	goto e
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = V & 63
	x = k & 31
	G = j + 2
	if !(4294967263 < uint32(k)) {
		l = G
		c = x<<6 | F
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = F<<6 | W&63
	I = j + 3
	if !(4294967280 <= uint32(k)) {
		l = I
		c = H | x<<12
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	l = j + 4
	c = H<<6 | X&63 | x<<18&1835008
	goto g
h:
	if 128 <= uint32(c) {
		goto u
	}
	A = 1
j:
	R = A + h
	S = v + o - l
	if S != 0 {
		b = z
		h = R + d
		o = S
		v = l
		goto m
	}
	goto q
t:
	if uint32(K) < 129 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = m.T0[t].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	if ac != 0 {
		goto e
	}
w:
	if 128 <= uint32(c) {
		goto x
	}
	y = 1
k:
	z = y + h + d
	goto h
b:
	Fn121(m, l0, l1, b, p, 1074428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, i, g+L, N)
	a = m.M
	if ad != 0 {
		goto e
	}
	goto w
x:
	if !(2048 <= uint32(c)) {
		y = 2
		goto k
	}
	if uint32(c) < 65536 {
		goto y
	}
	P = 4
z:
	y = P
	goto k
y:
	P = 3
	goto z
u:
	if !(2048 <= uint32(c)) {
		A = 2
		goto j
	}
	if uint32(c) < 65536 {
		goto A
	}
	Q = 4
B:
	A = Q
	goto j
A:
	Q = 3
	goto B
p:
	if f == 0 {
		goto C
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l0+f))))
	if ae <= -65 {
		goto a
	}
C:
	if e == l1 {
		q = l1
		n = f
		goto d
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0+e))))
	if af < -64 {
		goto a
	}
	q = e
	n = f
	goto d
}
func Fn186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, d, v, w, x, y, z, A, e, f, B, C, D, E int32
	var F, G, g, h, i, H, I, l, J, K, L, N, n, O, j, k int32
	var P, Q, o, R, S, T, U, V, W, X, Y, p, Z, aa, ab, ac int32
	var ad, q, ae, c int32
	var r, s int64
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	if u&128 != 0 {
		goto c
	}
	r = base.I64_extend_i32_u(int32(39)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r | base.I64_extend_i32_u(b+32)
	d = 1
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	x = Fn91(m, v, w, 1050220, b+48)
	a = m.M
	if x != 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.T0[A].(func(*base.Module, int32, int32))(m, b+24, y)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 1075660, 12)
	a = m.M
	if E != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.T0[F].(func(*base.Module, int32, int32))(m, b+16, e)
	a = m.M
	s = r | base.I64_extend_i32_u(b+40)
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == 0 {
		goto d
	}
	g = f
	h = e
	i = 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.T0[H].(func(*base.Module, int32, int32))(m, b+8, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 1075672, 1)
	a = m.M
	if N != 0 {
		c = d
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	O = Fn91(m, b+48, 1075680, 1050220, b+72)
	a = m.M
	if O != 0 {
		c = d
		goto a
	}
	if l != 0 {
		g = I
		h = l
		i = i + 1
		goto e
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto f
	}
	c = 0
a:
	m.G0 = b + 80
	return c
c:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l1, l3)
	a = m.M
	c = Y
	goto a
d:
	j = f
	k = e
g:
	P = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.T0[P].(func(*base.Module, int32, int32))(m, b, k)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 1075672, 1)
	a = m.M
	if U != 0 {
		c = d
		goto a
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1075673
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	W = Fn91(m, b+48, 1075680, 1050220, b+72)
	a = m.M
	if W != 0 {
		c = d
		goto a
	}
	if o == 0 {
		goto b
	}
	j = Q
	k = o
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 1075704, 12)
	a = m.M
	if ac != 0 {
		c = d
		goto a
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1075673
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	q = 40
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(q)<<32 | base.I64_extend_i32_u(b+q)
	ae = Fn91(m, b+48, 1075680, 1050220, b+72)
	a = m.M
	if ae != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
}
func Fn207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a4, b, J, K, a5, a6, a7, L, aa, a8, a9, ba, ab, u, bb, v int32
	var bc, w, x, N, y, ac, bd, be, bf, z, O, l, c, A, bg, f int32
	var n, ad, ae, af, ag, P, j, ah, ai, aj, ak, al, am, an, B, ao int32
	var ap, bh, bi, aq, bj, bk, bl, bm, bn, bo, C, D, E, Q, d, bp int32
	var g, o, ar, as, at, au, R, k, av, aw, ax, ay, az, aA, aB, F int32
	var aC, aD, bq, br, aE, bs, bt, bu, bv, bw, bx, by, bz, S, G, e int32
	var T, h, bA, U, V, bB, aF, aG, aH, i, aI, aJ, aK, p, q, r int32
	var bC, bD, aL, bE, bF, bG int32
	var bH, bI, bJ, bK, s, aM, bL, aN, bM, H, aO, bN, aP, bO, aQ, W int64
	var aR, aS, bP, aT, aU, X, bQ, bR, t, aV, bS, aW, bT, I, aX, bU int64
	var aY, bV, aZ, Y, a0, a1, bW, a2, a3, Z, bX, bY, bZ, b0, b1 int64
	a4 = m.G0
	b = a4 - 48
	m.G0 = b
	if l2 != 0 {
		goto l
	}
	J = Fn1865(m, 4)
	a = m.M
	if J == 0 {
		goto m
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 != 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Fn1868(m, a6)
		a = m.M
	}
e:
	m.G0 = b + 48
	return
f:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bE
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bF == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1868(m, bG)
	a = m.M
	goto e
n:
	Fn34(m, 4, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn34(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aL = 4
	Fn1632(m, aL, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	if l2&1 == 0 {
		goto p
	}
	u = l2
q:
	if u != 1 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto e
p:
	L = l2
s:
	aa = b + 8
	Fn215(m, b+36, aa, aa)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a8 != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1868(m, a9)
		a = m.M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	bI = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	ab = int32(uint32(L) >> 1)
	if L&2 == 0 {
		L = ab
		goto s
	}
	u = ab
	goto q
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto t
	}
	N = 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if u == 0 {
		goto f
	}
	y = u
u:
	ac = b + 8
	Fn215(m, b+36, ac, ac)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1868(m, be)
		a = m.M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bK = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	if y&2 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch l {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z != 1 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = l << 2
	Q = Fn1865(m, E)
	a = m.M
	if Q == 0 {
		goto n
	}
	if E == 0 {
		goto y
	}
	base.MemoryCopy(m, Q, O, E)
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	d = b + 36
	bp = m.G0
	g = bp - 16
	m.G0 = g
	switch D {
	case 0:
		goto z
	case 1:
		goto b
	default:
	}
	if base.I32_popcnt(D) == 1 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto b
	}
	ar = (o + -1) & 1073741823
	as = ar + 1
	at = 3
	au = as & at
	t = base.I64_extend_i32_u(D)
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ar) < uint32(at) {
		aB = R
		a0 = 0
		goto B
	}
	k = R
	av = as & 2147483644
	aV = 0
C:
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	aW = bS*t + aV
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(aW)
	aw = k + 4
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	I = 32
	aX = bT*t + int64(uint64(aW)>>(uint(I)%64))
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(aX)
	ax = k + 8
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	aY = bU*t + int64(uint64(aX)>>(uint(I)%64))
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(aY)
	ay = k + 12
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	aZ = bV*t + int64(uint64(aY)>>(uint(I)%64))
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(aZ)
	Y = int64(uint64(aZ) >> (uint(I) % 64))
	az = k + 16
	aA = av + -4
	if aA != 0 {
		k = az
		av = aA
		aV = Y
		goto C
	}
	if au == 0 {
		Z = Y
		goto D
	}
	aB = az
	a0 = Y
B:
	F = aB
	aC = au
	a1 = a0
E:
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	a2 = bW*t + a1
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(a2)
	a3 = int64(uint64(a2) >> 32)
	aD = aC + -1
	if aD != 0 {
		F = F + 4
		aC = aD
		a1 = a3
		goto E
	}
	Z = a3
D:
	if Z == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != bq {
		aE = R
		goto F
	}
	Fn204(m, d)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = br
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(aE+o<<2))) = base.I32_wrap_i64(Z)
b:
	m.G0 = g + 16
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if by != 0 {
		Fn1868(m, C)
		a = m.M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
a:
	if 3 < uint32(y) {
		y = int32(uint32(y) >> 1)
		goto u
	}
	goto f
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = v << 2
	x = Fn1865(m, w)
	a = m.M
	if x == 0 {
		goto o
	}
	if w == 0 {
		N = x
		goto g
	}
	base.MemoryCopy(m, x, bc, w)
	N = x
	goto g
w:
	c = b + 24
	A = *(*int32)(unsafe.Add(a, uint32(O)))
	bg = m.G0
	f = bg - 16
	m.G0 = f
	switch A {
	case 0:
		goto G
	case 1:
		goto c
	default:
	}
	if base.I32_popcnt(A) == 1 {
		goto H
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto c
	}
	ad = (n + -1) & 1073741823
	ae = ad + 1
	af = 3
	ag = ae & af
	s = base.I64_extend_i32_u(A)
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ad) < uint32(af) {
		an = P
		aR = 0
		goto I
	}
	j = P
	ah = ae & 2147483644
	aM = 0
J:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	aN = bL*s + aM
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(aN)
	ai = j + 4
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	H = 32
	aO = bM*s + int64(uint64(aN)>>(uint(H)%64))
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(aO)
	aj = j + 8
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	aP = bN*s + int64(uint64(aO)>>(uint(H)%64))
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(aP)
	ak = j + 12
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	aQ = bO*s + int64(uint64(aP)>>(uint(H)%64))
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(aQ)
	W = int64(uint64(aQ) >> (uint(H) % 64))
	al = j + 16
	am = ah + -4
	if am != 0 {
		j = al
		ah = am
		aM = W
		goto J
	}
	if ag == 0 {
		X = W
		goto K
	}
	an = al
	aR = W
I:
	B = an
	ao = ag
	aS = aR
L:
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	aT = bP*s + aS
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(aT)
	aU = int64(uint64(aT) >> 32)
	ap = ao + -1
	if ap != 0 {
		B = B + 4
		ao = ap
		aS = aU
		goto L
	}
	X = aU
K:
	if X == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != bh {
		aq = P
		goto M
	}
	Fn204(m, c)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = bi
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	*(*int32)(unsafe.Add(a, uint32(aq+n<<2))) = base.I32_wrap_i64(X)
c:
	m.G0 = f + 16
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
H:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj == -1 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk != 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bl
	bQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bQ
i:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bo
	bR = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bR
	goto c
h:
	Fn210(m, f, c, 0, base.I32_ctz(A))
	a = m.M
	goto i
N:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if bn != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 17179869184
	goto i
x:
	S = b + 36
	G = l + z
	e = G + 1
	T = e << 2
	if uint32(G) <= 536870910 {
		goto O
	}
	Fn27(m, 0, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto b
A:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs == -1 {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt != 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bu
	bX = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bX
k:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	bY = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bY
	goto b
j:
	Fn210(m, g, d, 0, base.I32_ctz(D))
	a = m.M
	goto k
P:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if bw != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869184
	goto k
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bC != 0 {
		Fn1868(m, C)
		a = m.M
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	goto a
O:
	h = Fn1869(m, T, 1)
	a = m.M
	if h != 0 {
		goto R
	}
	Fn27(m, 4, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn212(m, h, e, C, z, O, l)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(h+e<<2+-4)))
	if bA == 0 {
		goto S
	}
	p = e
	q = e
	r = h
d:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	goto Q
T:
	Fn27(m, 4, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	U = G << 2
	V = G
V:
	bB = *(*int32)(unsafe.Add(a, uint32(h+U)))
	if bB != 0 {
		goto W
	}
	aF = -4
	aG = U + aF
	if aG != aF {
		U = aG
		V = V + -1
		goto V
	}
	i = 0
X:
	if uint32(int32(uint32(e)>>2)) <= uint32(i) {
		p = i
		q = e
		r = h
		goto d
	}
	if uint32(e) < uint32(i) {
		goto U
	}
	if i != 0 {
		goto Y
	}
	Fn1867(m, h)
	a = m.M
	aI = 0
	p = aI
	q = aI
	r = 4
	goto d
W:
	aH = V + 1
	if uint32(aH) <= uint32(e) {
		i = aH
		goto X
	}
	p = e
	q = e
	r = h
	goto d
Y:
	aJ = i << 2
	aK = Fn1870(m, h, aJ)
	a = m.M
	if aK == 0 {
		goto T
	}
	p = i
	q = i
	r = aK
	goto d
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, e, I, J, c, u, v, K, L, w, N, g, O, x, h int32
	var y, d, i, z, f, j, k, A, B, P, C, Q, R, S, D, T int32
	var U, V, E, l, n, W, o, F, G, p, q, r, s, X, Y, t int32
	var Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	H = m.G0
	b = H - 32
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if e != 1 {
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn1868(m, J)
		a = m.M
	}
a:
	m.G0 = b + 32
	return
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch c {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	if e == 0 {
		goto e
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == i {
		goto m
	}
	B = base.B2i32(uint32(i) < uint32(d)) - base.B2i32(uint32(d) < uint32(i))
n:
	switch B & 255 {
	case 0:
		goto b
	case 1:
		goto o
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn224(m, b+16, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S != 0 {
		Fn1868(m, y)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	if C != 0 {
		goto p
	}
	D = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(D)
	goto a
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1868(m, ab)
	a = m.M
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	am = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(X) < 4 {
		t = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1868(m, Y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	t = g
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) <= uint32(u) {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn223(m, b+4, b+16, l1)
	a = m.M
	if u != 0 {
		w = l1
		goto f
	}
g:
	g = 1
	if c == g {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		goto t
	}
	x = 1
u:
	t = x
	goto d
k:
	if e == 0 {
		goto l
	}
	goto e
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto c
f:
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn1868(m, N)
	a = m.M
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn223(m, b+4, b+16, l2)
	a = m.M
	if v == 0 {
		goto g
	}
	w = l2
	goto f
t:
	x = c
	goto u
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn224(m, b+16, l2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W != 0 {
		Fn1868(m, h)
		a = m.M
	}
	o = 1
	if c == o {
		goto v
	}
	if E != 0 {
		goto w
	}
	F = 1
x:
	p = E
	q = F
	r = l
	s = n
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(q)
	goto a
b:
	T = 0
	aj = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == T {
		goto c
	}
	Fn1868(m, h)
	a = m.M
	goto c
m:
	if d == 0 {
		goto b
	}
	z = -4
	f = d << 2
y:
	j = *(*int32)(unsafe.Add(a, uint32(y+z+f)))
	k = *(*int32)(unsafe.Add(a, uint32(h+z+f)))
	if j != k {
		goto z
	}
	A = f + -4
	if A == 0 {
		goto b
	}
	f = A
	goto y
z:
	B = base.B2i32(uint32(k) < uint32(j)) - base.B2i32(uint32(j) < uint32(k))
	goto n
p:
	D = e
	goto q
v:
	if uint32(n) < 4 {
		p = 0
		q = o
		r = l
		s = n
		goto h
	}
	Fn1868(m, l)
	a = m.M
	G = 0
	p = G
	q = o
	r = 4
	s = G
	goto h
w:
	F = c
	goto x
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, e, c, d, j, I, w, J, f, k, l, x, y, K, z int32
	var A, L, N, B, O, P, C, Q, R, D, n, S, T, o, p, q int32
	var E, F, G, r, s, t, u, g, U, h, i, v, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	_ = L
	H = m.G0
	b = H - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if e != 1 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
a:
	m.G0 = b + 48
	return
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch c {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	if e == 0 {
		goto d
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn223(m, b+24, b+8, l2)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	if z != 0 {
		goto m
	}
	A = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(A)
	goto a
o:
	Fn34(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1868(m, X)
	a = m.M
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g != 0 {
		goto p
	}
	v = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	V = 2 - e
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(V)
	goto e
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn224(m, b+8, l2)
	a = m.M
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == o {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		goto s
	}
	F = 1
t:
	r = q
	s = p
	t = F
	u = E
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	goto a
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
	ag = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn225(m, b+36, l2, b+8)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		goto u
	}
	D = 1
v:
	n = D
	goto b
w:
	C = 0
	goto h
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn225(m, b+36, l2, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	B = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(O) < 4 {
		n = B
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1868(m, P)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 17179869184
	n = B
	goto b
c:
	L = 0
	ac = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto e
y:
	switch c {
	default:
		C = 2
		goto h
	case 1:
		goto x
	case 2:
		goto w
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == j {
		goto z
	}
	y = base.B2i32(uint32(j) < uint32(d)) - base.B2i32(uint32(d) < uint32(j))
A:
	switch y & 255 {
	case 0:
		goto c
	case 1:
		goto q
	default:
		goto y
	}
k:
	if e == 0 {
		goto l
	}
	goto d
z:
	if d == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = -4
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = d << 2
B:
	k = *(*int32)(unsafe.Add(a, uint32(J+w+f)))
	l = *(*int32)(unsafe.Add(a, uint32(I+w+f)))
	if k != l {
		goto C
	}
	x = f + -4
	if x == 0 {
		goto c
	}
	f = x
	goto B
C:
	y = base.B2i32(uint32(l) < uint32(k)) - base.B2i32(uint32(k) < uint32(l))
	goto A
m:
	A = c
	goto n
u:
	D = C
	goto v
r:
	if uint32(q) < 4 {
		r = q
		s = p
		t = o
		u = 0
		goto g
	}
	Fn1868(m, p)
	a = m.M
	G = 0
	r = G
	s = 4
	t = o
	u = G
	goto g
s:
	F = c
	goto t
p:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = g << 2
	i = Fn1865(m, h)
	a = m.M
	if i == 0 {
		goto o
	}
	if h == 0 {
		v = i
		goto f
	}
	base.MemoryCopy(m, i, U, h)
	v = i
	goto f
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, B, n, g, C, D, E, F, h, o, p, w, x, q, y, f int32
	var b, c, G, i, H, j, I, J, K, L, N, O, k, P, Q, R int32
	var S, T, U, V, W, X, r, Y, Z, aa, ab, ac, s, ad, ae, af int32
	var ag, ah, ai, an, z, t, ao, aj, ak, d, A, al, am, u, v, ap int32
	var e, aq int32
	var ar int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == -1 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(B) <= uint32(l2) {
		goto j
	}
	n = B - l2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		f = l
		b = n
		c = g
		goto a
	}
	C = n << 2
	if C == 0 {
		f = l
		b = n
		c = g
		goto a
	}
	base.MemoryCopy(m, g, g+l2<<2, C)
	f = l
	b = n
	c = g
a:
	if l3&255 != 0 {
		goto k
	}
	if b != 0 {
		goto b
	}
c:
	d = 0
e:
	if uint32(d) < uint32(int32(uint32(f)>>2)) {
		goto l
	}
	u = f
	v = c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return
b:
	ai = b << 2
	an = *(*int32)(unsafe.Add(a, uint32(c+ai+-4)))
	if an != 0 {
		d = b
		goto e
	}
	if b == 0 {
		goto c
	}
	z = ai
	t = b
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c+-4+z)))
	if ao != 0 {
		goto n
	}
	aj = z + -4
	if aj == 0 {
		goto c
	}
	z = aj
	t = t + -1
	goto m
f:
	s = ab + -4
	ad = O << 2
	ae = ac
o:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32(af)>>(uint(i)%32)) | ae
	ag = -4
	ah = ad + ag
	if ah != 0 {
		s = s + ag
		ad = ah
		ae = af << (uint(j) % 32)
		goto o
	}
	goto b
p:
	if O == 0 {
		goto b
	}
	ab = r
	ac = Z
	goto f
q:
	Fn34(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn34(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto g
i:
	D = 4
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E+D)))
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(l2) < uint32(h) {
		goto s
	}
	if h == 0 {
		w = D
		goto h
	}
	o = h << 2
	p = Fn1865(m, o)
	a = m.M
	if p == 0 {
		goto r
	}
	if o == 0 {
		w = p
		goto h
	}
	base.MemoryCopy(m, p, F, o)
	w = p
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto g
s:
	x = h - l2
	q = x << 2
	y = Fn1865(m, q)
	a = m.M
	if y == 0 {
		goto q
	}
	if q == 0 {
		goto t
	}
	base.MemoryCopy(m, y, F+l2<<2, q)
t:
	f = x
	b = x
	c = y
	goto a
k:
	if b == 0 {
		goto c
	}
	G = 31
	i = l3 & G
	H = 0
	j = (H - l3) & G
	I = 2
	J = b << (uint(I) % 32)
	K = c + J
	L = J + -4
	N = int32(uint32(L)>>(uint(I)%32)) + 1
	O = N & 3
	if uint32(L) < 12 {
		ab = K
		ac = H
		goto f
	}
	k = K
	P = N & 2147483644
	Q = 0
u:
	R = -4
	S = k + R
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(uint32(T)>>(uint(i)%32)) | Q
	U = k + -8
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = int32(int64(int32(uint32(V)>>(uint(i)%32))) | int64(T<<(uint(j)%32)))
	W = k + -12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(int64(int32(uint32(X)>>(uint(i)%32))) | int64(V<<(uint(j)%32)))
	r = k + -16
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(int32(uint32(Y)>>(uint(i)%32))) | int64(X<<(uint(j)%32)))
	Z = Y << (uint(j) % 32)
	aa = P + R
	if aa != 0 {
		k = r
		P = aa
		Q = Z
		goto u
	}
	goto p
n:
	if uint32(t) < uint32(b) {
		goto v
	}
	ak = b
w:
	d = ak
	goto e
v:
	ak = t
	goto w
x:
	Fn34(m, 4, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ap = m.G0
	e = ap - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1076713
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(f) < uint32(d) {
		goto y
	}
	A = 0
	if f == A {
		u = A
		v = c
		goto d
	}
	if d == 0 {
		Fn1868(m, c)
		a = m.M
		u = A
		v = 4
		goto d
	}
	al = d << 2
	am = Fn1870(m, c, al)
	a = m.M
	if am == 0 {
		goto x
	}
	u = d
	v = am
	goto d
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, c, R, k, q, as, at, r, s, S, t, au, f, av, u, v int32
	var T, U, C, w, aw, i, D, V, W, ax, X, E, Y, F, ay, az int32
	var aA, aB, aC, aD, g, G, n, Z, x, H, I, l, aa, J, ab, o int32
	var ac, aE, aF, aG, ad, K, aH, L, ae, af, ag, ah, ai, N, aI, aj int32
	var ak, al, O, j, am, p, y, z, P, aJ, an, ao, d, b, e, Q int32
	var ap, aq, A, B, aK, h, aL int32
	ar = m.G0
	c = ar - 16
	m.G0 = c
	R = l3 & 255
	if R == 0 {
		goto e
	}
	if 32 < uint32(R) {
		goto f
	}
	k = base.I32_div_u_s(int32(32), l3&255)
	q = 0
	if l2 == q {
		r = q
		goto g
	}
	as = base.I32_div_u_s(l2, k)
	at = base.I32_rem_u_s(l2, k)
	r = as + base.B2i32(at != 0)
g:
	s = r << 2
	if 1073741823 < uint32(r) {
		t = q
		goto b
	}
	if 2147483644 < uint32(s) {
		t = q
		goto b
	}
	if s != 0 {
		goto h
	}
	u = 0
	v = 4
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	if l2 != 0 {
		goto j
	}
	d = u
	b = 0
	e = v
a:
	if uint32(b) < uint32(int32(uint32(d)>>2)) {
		goto k
	}
	A = d
	B = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = c + 16
	return
f:
	au = m.G0
	f = au - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 55
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1077392
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1077500
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn92(m, 1070960, 51, 1077484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if t == 0 {
		goto l
	}
	Fn34(m, t, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = Fn1865(m, s)
	a = m.M
	if S != 0 {
		u = r
		v = S
		goto i
	}
	t = 4
	goto b
l:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = 0
	U = base.I32_div_u_s(l2, k)
	C = U + base.B2i32(l2-U*k != T)
	if uint32(C) <= uint32(u) {
		g = v
		G = T
		goto d
	}
	w = c + 4
	aw = m.G0
	i = aw - 16
	m.G0 = i
	D = C + 0
	if uint32(C) <= uint32(D) {
		goto m
	}
	V = 0
	Fn27(m, V, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = l3 & 31
	Z = l1
	x = l2
	H = G<<2 + 4
	I = G
n:
	if uint32(x) < uint32(k) {
		goto o
	}
	l = k
p:
	aa = l & 3
	J = Z + l
	if uint32(l) < 4 {
		af = 0
		ag = J
		goto q
	}
	ab = 0
	o = J
	ac = l & 60
r:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o+-2))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o+-3))))
	ad = -4
	K = o + ad
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = int32(int64(int32(int64(int32(int64(int32(int64(ab<<(uint(n)%32))|int64(aE))<<(uint(n)%32))|int64(aF))<<(uint(n)%32))|int64(aG))<<(uint(n)%32)) | int64(aH))
	ae = ac + ad
	if ae != 0 {
		ab = L
		o = K
		ac = ae
		goto r
	}
	if aa == 0 {
		O = L
		goto s
	}
	af = L
	ag = K
q:
	ah = af
	ai = aa
	N = ag + -1
t:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aj = int32(int64(ah<<(uint(n)%32)) | int64(aI))
	ak = -1
	al = ai + ak
	if al != 0 {
		ah = aj
		ai = al
		N = N + ak
		goto t
	}
	O = aj
s:
	*(*int32)(unsafe.Add(a, uint32(g+I<<2))) = O
	j = I + 1
	am = x - l
	if am != 0 {
		Z = J
		x = am
		H = H + 4
		I = j
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = 0
	if j == y {
		d = p
		b = y
		e = g
		goto a
	}
	if O == 0 {
		goto u
	}
	d = p
	b = j
	e = g
	goto a
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = aC
	G = aD
	goto d
m:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X = W << 1
	if uint32(D) < uint32(X) {
		goto w
	}
	E = D
x:
	Y = 4
	if uint32(Y) < uint32(E) {
		goto y
	}
	F = Y
z:
	Fn202(m, i+4, W, ax, F)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ay != 1 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	E = X
	goto x
y:
	F = E
	goto z
A:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	m.G0 = i + 16
	goto v
o:
	l = x
	goto p
u:
	if j<<2 == 0 {
		d = p
		b = y
		e = g
		goto a
	}
	z = j & 1073741823
	P = H
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+P+-4)))
	if aJ != 0 {
		goto C
	}
	an = P + -4
	if an == 0 {
		d = p
		b = y
		e = g
		goto a
	}
	z = z + -1
	P = an
	goto B
C:
	if uint32(z) < uint32(j) {
		goto D
	}
	ao = j
E:
	d = p
	b = ao
	e = g
	goto a
D:
	ao = z
	goto E
F:
	Fn34(m, 4, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aK = m.G0
	h = aK - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1076713
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(d) < uint32(b) {
		goto G
	}
	Q = 0
	if d == Q {
		A = Q
		B = e
		goto c
	}
	if b == 0 {
		Fn1868(m, e)
		a = m.M
		A = Q
		B = 4
		goto c
	}
	ap = b << 2
	aq = Fn1870(m, e, ap)
	a = m.M
	if aq == 0 {
		goto F
	}
	A = b
	B = aq
	goto c
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, c, k, l, q, ag, r, B, C, h, D, ah, ai, s int32
	var aj, t, E, n, F, d, u, G, ak, al, H, am, v, I, w, J int32
	var e, x, K, an, ao, L, y, N, f, z, O, ap, aq, P, ar, as int32
	var o, Q, at, au, R, S, T, U, i, V, p, W, X, Y, g, A int32
	var Z, av, aw, aa, ab, ac, ax, j, ad int32
	ae = m.G0
	b = ae - 16
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = af
b:
	k = c & 3
n:
	if k == 3 {
		goto n
	}
	switch k {
	default:
	case 1:
		goto o
	case 2:
		goto c
	}
	if l1 != 0 {
		goto p
	}
o:
	l = c
q:
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	if 2 < uint32(q) {
		goto r
	}
	ag = Fn1640(m, q)
	a = m.M
	C = ag
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == l {
		goto t
	}
	D = h
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l & -4
	if h != l {
		goto v
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ai != 0 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	if 2 < uint32(s) {
		goto y
	}
	aj = Fn1640(m, s)
	a = m.M
	n = aj
z:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F + -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if F != 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+12)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u == 0 {
		goto g
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(G)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak == G {
		goto g
	}
	Fn1867(m, u)
	a = m.M
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if al == 2 {
		goto A
	}
	if d == -1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H + -1
	if H != 1 {
		goto d
	}
	Fn1867(m, d)
	a = m.M
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am == 0 {
		goto x
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I + -1
	if I == 1 {
		goto h
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = as
	goto b
B:
	Fn80(m, 1070412, 43, 1081920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ab = 0
	ac = 12
	ax = m.G0
	j = ax - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1081916
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + ac
	ad = 1068820
	Fn77(m, ab, j+8, ad, j+ac, ad, ab, b, 1081936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return
D:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto E
	}
	S = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	T = R & 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	if T != 1 {
		goto C
	}
	U = R + -1
	if U == 0 {
		goto c
	}
	i = U
G:
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if p == W {
		goto B
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if Y != X {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if A == 0 {
		goto i
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Z)
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if av == Z {
		goto i
	}
	Fn1867(m, A)
	a = m.M
i:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if aw == 2 {
		goto H
	}
	if g == -1 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa + -1
	if aa != 1 {
		goto f
	}
	Fn1867(m, g)
	a = m.M
f:
	if V != 0 {
		i = V
		goto G
	}
	goto c
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == c {
		goto I
	}
	Q = o
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	if o != c {
		c = o
		goto b
	}
	goto D
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if z == 0 {
		goto j
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(O)
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ap == O {
		goto j
	}
	Fn1867(m, z)
	a = m.M
j:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if aq == 2 {
		goto K
	}
	if f == -1 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P + -1
	if P != 1 {
		goto k
	}
	Fn1867(m, f)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ar
	goto b
L:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + -1
	if N != 1 {
		goto e
	}
	goto h
v:
	if h&3 != k {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = J + -1
	if J != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if x == 0 {
		goto l
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(K)
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if an == K {
		goto l
	}
	Fn1867(m, x)
	a = m.M
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if ao == 2 {
		goto N
	}
	if e == -1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L + -1
	if L != 1 {
		goto a
	}
	Fn1867(m, e)
	a = m.M
a:
	l = h
	goto q
m:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	r = q + -8
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	if B <= -1 {
		goto m
	}
	C = r
	goto s
t:
	D = b | k
	goto u
y:
	t = s + -8
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	if E <= -1 {
		goto m
	}
	n = t
	goto z
A:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto L
N:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Q = c + 1
	goto J
E:
	S = 2
	goto F
H:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, aG, aH, c, k, J, K, L, N, O, d, P, aI, aJ, aK, aL int32
	var l, n, r, s, t, Q, R, S, T, U, V, u, W, X, Y, aM int32
	var Z, aa, i, e, j, ab, ac, ad, v, ae, aN, af, ag, w, ah, ai int32
	var f, o, aO, p, aP, aQ, aR, aj, ak, x, al, aS, y, g, z, am int32
	var q, an, ao, aT, A, ap, aq, aU, ar, aV, B, aW, C, aX, D, as int32
	var at, au, av, aY, aw, b, ax, ay, aZ, E, az, aA, a0, aB, a1, F int32
	var a2, G, a3, H, aC, aD, aE, a4, h, aF int32
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch I&3 + -1 {
	default:
	case 1, 2:
		goto g
	}
	c = int32(uint32(I) >> 2)
	k = l1 + 1
h:
	if uint32(c) < 4 {
		i = 0
		e = c
		j = k
		goto b
	}
	J = c + -4
	K = int32(uint32(J)>>2) + 1
	L = K & 3
	if uint32(J) < 12 {
		R = 0
		S = c
		T = k
		goto i
	}
	N = 0
	O = c
	d = k
	P = K & 2147483644
j:
	aI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 5
	n = 656542357
	r = (aI ^ base.I32_rotl((aJ^base.I32_rotl((aK^base.I32_rotl((aL^base.I32_rotl(N, l))*n, l))*n, l))*n, l)) * n
	s = O + -16
	t = d + 16
	Q = P + -4
	if Q != 0 {
		N = r
		O = s
		d = t
		P = Q
		goto j
	}
	if L == 0 {
		i = r
		e = s
		j = t
		goto b
	}
	R = r
	S = s
	T = t
i:
	U = R
	V = S
	u = T
	W = L
k:
	X = V + -4
	Y = u + 4
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = (aM ^ base.I32_rotl(U, int32(5))) * 656542357
	aa = W + -1
	if aa != 0 {
		U = Z
		V = X
		u = Y
		W = aa
		goto k
	}
	i = Z
	e = X
	j = Y
b:
	if e == 0 {
		x = i
		goto c
	}
	ab = e & 3
	if ab != 0 {
		goto l
	}
	w = i
	ah = j
m:
	if uint32(e) < 4 {
		x = w
		goto c
	}
	ai = w
	f = ah
n:
	o = 5
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = 656542357
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	aj = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(ai, o)^aO)*p, o)^aP)*p, o)^aQ)*p, o) ^ aR) * p
	ak = f + 4
	if ak != j+e {
		ai = aj
		f = ak
		goto n
	}
	x = aj
c:
	al = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	y = (base.I32_rotl(x, int32(5)) ^ 255) * 656542357
	if int32(uint32(aS)>>(uint(y)%32))&1 == al {
		h = al
		goto a
	}
	g = l0 + 8 + y&31*24
	z = 5
o:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 2 {
		goto p
	}
	switch am {
	default:
	case 1:
		goto q
	}
	q = g + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ao = an & 3
	switch ao + -1 {
	default:
	case 1, 2:
		goto r
	}
	A = int32(uint32(an) >> 2)
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aq = ap & 3
	switch aq + -1 {
	default:
	case 1, 2:
		goto t
	}
	ar = int32(uint32(ap) >> 2)
u:
	if A == ar {
		goto v
	}
	D = 0
d:
	if D != 0 {
		goto w
	}
	as = 0
x:
	h = as
a:
	if h != 0 {
		goto y
	}
	aF = 0
z:
	return aF
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = aG
	k = aH
	goto h
l:
	ac = i
	ad = ab
	v = j
A:
	ae = v + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	af = (base.I32_rotl(ac, int32(5)) ^ aN) * 656542357
	ag = ad + -1
	if ag != 0 {
		ac = af
		ad = ag
		v = ae
		goto A
	}
	w = af
	ah = ae
	goto m
e:
	h = 0
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = int32(uint32(y) >> (uint(z) % 32))
	a4 = *(*int32)(unsafe.Add(a, uint32(aD)+776))
	if int32(uint32(a4)>>(uint(aE)%32))&1 != 0 {
		g = aD + aE&31*24 + 8
		z = z + 5
		goto o
	}
	goto e
q:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au+16)))
	if av == at {
		h = at
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(au+12)))
	aw = av << 4
	b = aY
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ay = ax & 3
	switch ay + -1 {
	default:
	case 1, 2:
		goto C
	}
	E = int32(uint32(ax) >> 2)
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aA = az & 3
	switch aA + -1 {
	default:
	case 1, 2:
		goto E
	}
	aB = int32(uint32(az) >> 2)
F:
	if E == aB {
		goto G
	}
	H = 0
f:
	if H != 0 {
		h = b
		goto a
	}
	aC = aw + -16
	if aC == 0 {
		goto e
	}
	aw = aC
	b = b + 16
	goto B
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aT
	goto s
t:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = aU
	goto u
v:
	switch ao + -1 {
	default:
	case 1, 2:
		goto H
	}
	B = l1 + 1
I:
	switch aq + -1 {
	default:
	case 1, 2:
		goto J
	}
	C = g + 9
K:
	if B != C {
		goto L
	}
	D = 1
	goto d
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = aV
	goto I
J:
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = aW
	goto K
L:
	aX = Fn1848(m, B, C, A)
	a = m.M
	D = base.B2i32(aX == 0)
	goto d
w:
	as = q
	goto x
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = aZ
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = a0
	goto F
G:
	switch ay + -1 {
	default:
	case 1, 2:
		goto M
	}
	F = l1 + 1
N:
	switch aA + -1 {
	default:
	case 1, 2:
		goto O
	}
	G = b + 1
P:
	if F != G {
		goto Q
	}
	H = 1
	goto f
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = a1
	goto N
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = a2
	goto P
Q:
	a3 = Fn1848(m, F, G, E)
	a = m.M
	H = base.B2i32(a3 == 0)
	goto f
y:
	aF = h + 12
	goto z
}
func Fn281(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, w, K, x, y, L, n, N, z, O, aB, P, Q, R, A int32
	var aC, d, S, T, g, j, U, o, p, V, W, B, X, k, q, r int32
	var Y, Z, C, h, aa, ab, ac, ad, ae, af, aD, aE, aF, l, ag, e int32
	var D, ah, s, ai, E, c, i, f, t, F, G, aj, H, ak, al, am int32
	var an, aG, ao, u, ap, I, aH, aq, aI, ar, aJ, as, at, aK int32
	var J, au, av, v, aL, aw, aM, aN, ax, aO, ay, az, aP int64
	aA = m.G0
	b = aA - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = 656542357
	x = (base.I32_rotl(base.I32_wrap_i64(l1)*K, int32(5)) ^ base.I32_wrap_i64(int64(uint64(l1)>>32))) * K
	y = int32(uint32(x) >> 25)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	n = w & x
	N = 0
g:
	J = *(*int64)(unsafe.Add(a, uint32(L+n)))
	au = J ^ base.I64_extend_i32_u(y)*72340172838076673
	av = (au ^ -1) & (au + -72340172838076673) & -9187201950435737472
	if av == 0 {
		goto h
	}
	v = av
i:
	z = L - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(v)))>>3)+n)&w<<4
	aL = *(*int64)(unsafe.Add(a, uint32(z+-16)))
	if aL == l1 {
		goto j
	}
	aw = (v + -1) & v
	if base.B2i32(aw == 0) == 0 {
		v = aw
		goto i
	}
h:
	if base.B2i32(J&(J<<1)&-9187201950435737472 == 0) == 0 {
		goto k
	}
	O = N + 8
	n = (n + O) & w
	N = O
	goto g
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = *(*int32)(unsafe.Add(a, uint32(at+-8)))
	m.G0 = b + 48
	return aK
j:
	ar = *(*int32)(unsafe.Add(a, uint32(z+-8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as == 0 {
		goto l
	}
	at = z
	goto a
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aB != 0 {
		goto o
	}
	P = 1
	Fn277(m, b+8, l0+60, P, b, P)
	a = m.M
o:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(b+20)
	Q = b + 28
	R = 1088909
	A = b + 40
	aC = m.G0
	d = aC - 16
	m.G0 = d
	if A&1 == 0 {
		goto p
	}
	h = int32(uint32(A) >> 1)
b:
	if h != 0 {
		goto q
	}
r:
	ad = 0
	ae = 1
s:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	aD = Fn91(m, d, 1063220, R, A)
	a = m.M
	if aD == af {
		goto t
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto n
u:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = 6
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = Fn1864(m, l)
	a = m.M
	if D != 0 {
		goto v
	}
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn27(m, ac, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aa = Fn1864(m, h)
	a = m.M
	if aa != 0 {
		ad = h
		ae = aa
		goto s
	}
	ab = h
	ac = 1
	goto c
p:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if S == 0 {
		goto r
	}
	T = 0
	g = S
	j = T
	U = R
	o = T
w:
	p = U + 1
	if -1 < base.I32_extend8_s(g) {
		goto x
	}
	if g&255 != 128 {
		goto y
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	k = j + V
	q = p + V + 2
	r = o
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Y != 0 {
		g = Y
		j = k
		U = q
		o = r
		goto w
	}
	if r&base.B2i32(uint32(k) < 16) != 0 {
		h = 0
		goto b
	}
	Z = 0
	C = k << 1
	if C < Z {
		ab = C
		ac = Z
		goto c
	}
	h = C
	goto b
x:
	X = g & 255
	k = j + X
	q = p + X
	r = o
	goto d
y:
	W = base.I32_rotr(g&3, int32(8))
	B = 2
	k = j
	q = p + int32(uint32(W<<5&1073741824|W<<7)>>29) + int32(uint32(g)>>1)&B + int32(uint32(g)>>(uint(B)%32))&B
	r = base.B2i32(j == 0) | o
	goto d
t:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aE
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = aM
	m.G0 = d + 16
	goto u
z:
	i = Fn1865(m, 20)
	a = m.M
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 1
	if aF != 0 {
		Fn1868(m, ag)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = t & x
	aN = *(*int64)(unsafe.Add(a, uint32(f+F)))
	ax = aN & -9187201950435737472
	if ax != 0 {
		ak = F
		az = ax
		goto A
	}
	G = 8
	aj = F
B:
	H = (aj + G) & t
	aO = *(*int64)(unsafe.Add(a, uint32(f+H)))
	ay = aO & -9187201950435737472
	if ay == 0 {
		G = G + 8
		aj = H
		goto B
	}
	ak = H
	az = ay
A:
	al = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(az)))>>3) + ak) & t
	am = int32(*(*int8)(unsafe.Add(a, uint32(f+al))))
	if am < 0 {
		ao = am
		u = al
		goto C
	}
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	an = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aP&-9187201950435737472))) >> 3)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f+an))))
	ao = aG
	u = an
C:
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(y)
	ap = -8
	*(*uint8)(unsafe.Add(a, uint32(f+(u+ap)&t+8))) = uint8(y)
	I = f - u<<4
	*(*int32)(unsafe.Add(a, uint32(I+ap))) = i
	*(*int64)(unsafe.Add(a, uint32(I+-16))) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH - ao&aq
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aI + aq
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	at = I
	goto a
D:
	ah = 0
	if e < ah {
		ai = ah
		goto e
	}
	if e != 0 {
		goto E
	}
	E = 1
f:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto z
v:
	base.MemoryCopy(m, D, int32(1082880), l)
	goto D
G:
	if e == 0 {
		E = s
		goto f
	}
	base.MemoryCopy(m, s, ag, e)
	E = s
	goto f
e:
	Fn27(m, ai, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	s = Fn1864(m, e)
	a = m.M
	if s != 0 {
		goto G
	}
	ai = 1
	goto e
F:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, C, c, e, D, q, r, E, s, F, G, H, I, J, b, K int32
	var aA, k, f, t, g, d, L, u, v, N, O, aB, h, P, aC, Q int32
	var aD, l, aE, aF, R, aG, w, S, T, n, i, aH, j, aI, U, V int32
	var aJ, W, aK, X, Y, aL, Z, aM, aa, ab, aN, ac, aO, ad, ae, af int32
	var o, ag, p, aP, aQ, ah, ai, aj, ak, x, y, aR, aS, z, al, aT int32
	var am, aU, an, aV, A, ao, ap, aW int32
	var aq, ar, as, at, au, av, aw, aX, aY, aZ, ax, a0, ay, az, a1 int64
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = C + 1
	if c == B {
		ap = B
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 0
	q = int32(uint32(c)>>3) + base.B2i32(c&7 != D)
	if q == 1 {
		I = D
		goto e
	}
	r = 0
	E = q & 1073741822
f:
	s = e + r
	aq = *(*int64)(unsafe.Add(a, uint32(s)))
	ar = -1
	as = 7
	at = 72340172838076673
	au = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(s))) = int64(uint64(aq^ar)>>(uint(as)%64))&at + (aq | au)
	F = s + 8
	av = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = int64(uint64(av^ar)>>(uint(as)%64))&at + (av | au)
	G = r + 16
	H = E + -2
	if H != 0 {
		r = G
		E = H
		goto f
	}
	if q&1 == 0 {
		goto g
	}
	I = G
e:
	J = e + I
	aw = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = int64(uint64(aw^-1)>>7)&72340172838076673 + (aw | 9187201950435737471)
g:
	if uint32(c) < 8 {
		goto h
	}
	aX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+c))) = aX
b:
	b = 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K+b))))
	if aA != 128 {
		goto a
	}
	k = K + l3*(b^-1)
j:
	aY = m.T0[l2].(func(*base.Module, int32, int32, int32) int64)(m, l1, l0, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = base.I32_wrap_i64(aY)
	g = f & t
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int64)(unsafe.Add(a, uint32(d+g)))
	ax = aZ & -9187201950435737472
	if ax != 0 {
		N = g
		az = ax
		goto k
	}
	L = g
	u = 8
l:
	v = (L + u) & f
	a0 = *(*int64)(unsafe.Add(a, uint32(d+v)))
	ay = a0 & -9187201950435737472
	if ay == 0 {
		L = v
		u = u + 8
		goto l
	}
	N = v
	az = ay
k:
	O = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(az)))>>3) + N) & f
	aB = int32(*(*int8)(unsafe.Add(a, uint32(d+O))))
	if aB < 0 {
		h = O
		goto m
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(d)))
	h = int32(uint32(base.I32_wrap_i64(base.I64_ctz(a1&-9187201950435737472))) >> 3)
m:
	if uint32((h-g^(b-g))&f) < 8 {
		goto n
	}
	P = d + h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = int32(uint32(t) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(aD+(h+-8)&f+8))) = uint8(Q)
	l = d + l3*(h^-1)
	if aC != 255 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 255
	*(*uint8)(unsafe.Add(a, uint32(aF+b))) = uint8(R)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(aG+aE&(b+-8)+8))) = uint8(R)
	if l3 == 0 {
		goto a
	}
	base.MemoryCopy(m, l, k, l3)
a:
	if b != C {
		b = b + 1
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < 8 {
		goto p
	}
	ao = int32(uint32(A+1)>>3) * 7
q:
	ap = ao
d:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap - aW
	return
h:
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, e+8, e, c)
	goto b
n:
	an = int32(uint32(t) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(an)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(aV+f&(b+-8)+8))) = uint8(an)
	goto a
o:
	w = int32(uint32(l3) >> 2)
	S = 3
	T = w & S
	if uint32(w+-1) < uint32(S) {
		ae = 0
		goto r
	}
	n = 0
s:
	i = k + n
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l + n
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	U = 4
	V = j + U
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	W = i + U
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	X = 8
	Y = i + X
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = j + X
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	aa = 12
	ab = j + aa
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = i + aa
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN
	ad = n + 16
	if l3&-16 != ad {
		n = ad
		goto s
	}
	if T == 0 {
		goto t
	}
	ae = w & 1073741820
r:
	af = ae << 2
	o = k + af
	ag = T
	p = l + af
u:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	ah = 4
	ai = ag + -1
	if ai != 0 {
		o = o + ah
		ag = ai
		p = p + ah
		goto u
	}
t:
	aj = l3 & 3
	if aj == 0 {
		goto c
	}
	ak = l3 & 60
	x = l + ak
	y = k + ak
	if aj != 1 {
		goto v
	}
	z = 0
w:
	al = y + z
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	am = x + z
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aT)
c:
	goto j
v:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aS)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aR)
	if l3&1 == 0 {
		goto c
	}
	z = 2
	goto w
p:
	ao = A
	goto q
}
func Fn307(m *base.Module, l0 int32) {
	a := m.M
	var n, V, b, c, o, W, X, Y, Z, aa, p, q, r, d, s, ab int32
	var t, u, v, e, w, ac, f, x, y, z, ad, A, g, B, C, ae int32
	var D, h, E, F, G, af, H, i, I, J, ag, K, L, N, j, O int32
	var P, ah, k, Q, R, l, S, T, ai, aj, U int32
	n = 0
	V = m.G0
	b = V - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < n {
		o = c ^ -2147483648
	} else {
		o = 3
	}
	switch o {
	case 0, 1:
	case 2:
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if Y == 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			Fn1868(m, Z)
			a = m.M
		}
	case 3:
		if c == 0 {
		} else {
			aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			Fn1868(m, aa)
			a = m.M
		}
	case 4:
		p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if q == 0 {
		} else {
			r = q
			d = p
			for {
				Fn307(m, d)
				a = m.M
				s = r + -1
				if s != 0 {
					r = s
					d = d + 16
					continue
				}
				break
				break
			}
		}
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if ab == 0 {
		} else {
			Fn1868(m, p)
			a = m.M
		}
	case 5:
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if u == 0 {
		} else {
			v = u
			e = t
			for {
				Fn307(m, e)
				a = m.M
				w = v + -1
				if w != 0 {
					v = w
					e = e + 16
					continue
				}
				break
				break
			}
		}
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if ac == 0 {
		} else {
			Fn1868(m, t)
			a = m.M
		}
	case 6:
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if f != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
			y = 0
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
			z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			A = ad
			g = 1
		} else {
			x = 0
			A = x
			g = x
		}
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		Fn388(m, b+36, b)
		a = m.M
		B = *(*int32)(unsafe.Add(a, uint32(b)+36))
		if B == 0 {
		} else {
			C = B
			for {
				ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
				Fn307(m, C+ae<<4)
				a = m.M
				Fn388(m, b+36, b)
				a = m.M
				D = *(*int32)(unsafe.Add(a, uint32(b)+36))
				if D != 0 {
					C = D
					continue
				}
				break
				break
			}
		}
	case 7:
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if h != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
			F = 0
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
			G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
			af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			H = af
			i = 1
		} else {
			E = 0
			H = E
			i = E
		}
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		Fn389(m, b+36, b)
		a = m.M
		I = *(*int32)(unsafe.Add(a, uint32(b)+36))
		if I == 0 {
		} else {
			J = I
			for {
				ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
				K = J + ag<<4
				Fn307(m, K)
				a = m.M
				Fn307(m, K+176)
				a = m.M
				Fn389(m, b+36, b)
				a = m.M
				L = *(*int32)(unsafe.Add(a, uint32(b)+36))
				if L != 0 {
					J = L
					continue
				}
				break
				break
			}
		}
	case 8:
		N = 0
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if j == N {
			k = n
			Q = N
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
			O = 0
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
			P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			k = 1
			Q = ah
		}
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		Fn390(m, b+36, b)
		a = m.M
		R = *(*int32)(unsafe.Add(a, uint32(b)+36))
		if R == 0 {
		} else {
			l = R
			for {
				S = *(*int32)(unsafe.Add(a, uint32(b)+44))
				T = l + S*12
				ai = *(*int32)(unsafe.Add(a, uint32(T)+180))
				if ai == 0 {
				} else {
					aj = *(*int32)(unsafe.Add(a, uint32(T+180)+4))
					Fn1868(m, aj)
					a = m.M
				}
				Fn307(m, l+S<<4)
				a = m.M
				Fn390(m, b+36, b)
				a = m.M
				U = *(*int32)(unsafe.Add(a, uint32(b)+36))
				if U != 0 {
					l = U
					continue
				}
				break
				break
			}
		}
	default:
		W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if W == 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			Fn1868(m, X)
			a = m.M
		}
	}
	m.G0 = b + 48
	return
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, v, r, aN, e, w, aa, ab, aO, ac, ad, x, y, aP, aQ, aR int32
	var aS, aT, z, A, aU, aV, ae, af, n, c, B, b, ag, C, D, ah int32
	var o, aW, aX, aY, ai, aZ, f, E, aj, ak, a0, al, am, F, G, a1 int32
	var a2, a3, a4, a5, H, a6, an, g, a7, a8, a9, ao, ap, ba, h, I int32
	var aq, ar, bb, as, at, J, K, bc, bd, be, bf, bg, L, bh, N, i int32
	var bi, au, av, bj, j, O, aw, ax, bk, ay, az, P, Q, bl, bm, bn int32
	var bo, bp, R, bq, br, s, aA, aB, p, d, bs, q, bt, aC, bu, k int32
	var S, aD, aE, bv, aF, aG, T, U, bw, bx, by, bz, bA, V, bB, aH int32
	var t, bC, u, bD, l, W, aI, aJ, bE, aK, aL, X, Y, bF, bG, bH int32
	var bI, bJ, Z, bK, bL int32
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != v {
		z = v
		goto c
	}
	r = 1
	aN = m.G0
	e = aN - 16
	m.G0 = e
	w = r + v
	if uint32(r) <= uint32(w) {
		goto o
	}
	aa = 0
	Fn27(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = 34
	*(*uint8)(unsafe.Add(a, uint32(aU+z))) = uint8(aV)
	if l2 != 0 {
		goto p
	}
	p = A
	d = 0
d:
	if l2 == d {
		t = p
		goto e
	}
	if d == 0 {
		goto q
	}
	if uint32(l2) <= uint32(d) {
		goto f
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(l1+d))))
	if bs < -64 {
		goto f
	}
q:
	q = l2 - d
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(q) <= uint32(bt-p) {
		V = p
		goto g
	}
	aC = 1
	bu = m.G0
	k = bu - 16
	m.G0 = k
	S = q + p
	if uint32(q) <= uint32(S) {
		goto r
	}
	aD = 0
	Fn27(m, aD, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = aT
	goto c
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 8
	ad = ab << 1
	if uint32(w) < uint32(ad) {
		goto t
	}
	x = w
u:
	if uint32(x) < uint32(ac) {
		goto v
	}
	y = x
w:
	Fn433(m, e+4, ab, aO, y, r, r)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP != 1 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, aQ, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	x = ad
	goto u
v:
	y = ac
	goto w
x:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	m.G0 = e + 16
	goto s
p:
	ae = l1 + l2
	af = 0
	n = A
	c = af
	B = l1
y:
	b = 0
z:
	ag = B + b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[30]))))
	if D != 0 {
		goto A
	}
	ah = b + 1
	if B+ah == ae {
		p = n
		d = c
		goto d
	}
	b = ah
	goto z
B:
	p = s
	d = o + 1
	goto d
C:
	Fn92(m, 1083036, 81, 1083076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	o = c + b
	if uint32(o) <= uint32(c) {
		g = n
		goto h
	}
	if uint32(l2) < uint32(o) {
		goto b
	}
	if c == 0 {
		goto D
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if aW <= -65 {
		goto b
	}
D:
	if o+(af-l2) == 0 {
		goto E
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l1+c+b))))
	if aX <= -65 {
		goto b
	}
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b) <= uint32(aY-n) {
		H = n
		goto i
	}
	ai = 1
	aZ = m.G0
	f = aZ - 16
	m.G0 = f
	E = b + n
	if uint32(b) <= uint32(E) {
		goto F
	}
	aj = 0
	Fn27(m, aj, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto C
k:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	aB = ag + aA
	if aB == ae {
		goto B
	}
	n = s
	c = o + aA
	B = aB
	goto y
a:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1 < uint32(bi-g) {
		R = g
		goto l
	}
	au = 2
	av = 1
	bj = m.G0
	j = bj - 16
	m.G0 = j
	O = au + g
	if uint32(au) <= uint32(O) {
		goto G
	}
	aw = 0
	Fn27(m, aw, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if D != 34 {
		goto j
	}
	i = 1088082
	goto a
I:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[31]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[31]))))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 5 < uint32(a9-g) {
		L = g
		goto m
	}
	ao = 6
	ap = 1
	ba = m.G0
	h = ba - 16
	m.G0 = h
	I = ao + g
	if uint32(ao) <= uint32(I) {
		goto J
	}
	aq = 0
	Fn27(m, aq, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	i = 1088094
	goto a
L:
	i = 1088092
	goto a
M:
	i = 1088090
	goto a
N:
	i = 1088088
	goto a
O:
	i = 1088086
	goto a
P:
	i = 1088084
	goto a
b:
	Fn121(m, l1, l2, c, o, 1083020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	switch D + -92 {
	case 0:
		goto P
	case 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23:
		goto j
	case 6:
		goto O
	case 10:
		goto N
	case 18:
		goto M
	case 22:
		goto L
	case 24:
		goto K
	case 25:
		goto I
	default:
		goto H
	}
i:
	if b == 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+H, l1+c, b)
Q:
	an = H + b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	g = an
	goto h
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = a5
	goto i
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = 8
	am = ak << 1
	if uint32(E) < uint32(am) {
		goto S
	}
	F = E
T:
	if uint32(F) < uint32(al) {
		goto U
	}
	G = F
V:
	Fn433(m, f+4, ak, a0, G, ai, ai)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a1 != 1 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	F = am
	goto T
U:
	G = al
	goto V
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	m.G0 = f + 16
	goto R
m:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = bh + L
	*(*uint8)(unsafe.Add(a, uint32(N)+5)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(N))) = 808482140
	s = L + 6
	goto k
X:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = bg
	goto m
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = 8
	at = ar << 1
	if uint32(I) < uint32(at) {
		goto Y
	}
	J = I
Z:
	if uint32(J) < uint32(as) {
		goto aa
	}
	K = J
ab:
	Fn433(m, h+4, ar, bb, K, ap, ap)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bc != 1 {
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	J = at
	goto Z
aa:
	K = as
	goto ab
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf
	m.G0 = h + 16
	goto X
l:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(bq+R))) = uint16(br)
	s = R + 2
	goto k
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = bp
	goto l
G:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = 8
	az = ax << 1
	if uint32(O) < uint32(az) {
		goto ae
	}
	P = O
af:
	if uint32(P) < uint32(ay) {
		goto ag
	}
	Q = P
ah:
	Fn433(m, j+4, ax, bk, Q, av, av)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bl != 1 {
		goto ai
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	P = az
	goto af
ag:
	Q = ay
	goto ah
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	m.G0 = j + 16
	goto ad
f:
	Fn121(m, l1, l2, d, l2, 1083092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bC != t {
		Z = t
		goto n
	}
	u = 1
	bD = m.G0
	l = bD - 16
	m.G0 = l
	W = u + t
	if uint32(u) <= uint32(W) {
		goto aj
	}
	aI = 0
	Fn27(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if q == 0 {
		goto ak
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bB+V, l1+d, q)
ak:
	aH = V + q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	t = aH
	goto e
al:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = bA
	goto g
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = 8
	aG = aE << 1
	if uint32(S) < uint32(aG) {
		goto am
	}
	T = S
an:
	if uint32(T) < uint32(aF) {
		goto ao
	}
	U = T
ap:
	Fn433(m, k+4, aE, bv, U, aC, aC)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bw != 1 {
		goto aq
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	T = aG
	goto an
ao:
	U = aF
	goto ap
aq:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	m.G0 = k + 16
	goto al
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = 34
	*(*uint8)(unsafe.Add(a, uint32(bK+Z))) = uint8(bL)
	return
ar:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = bJ
	goto n
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = 8
	aL = aJ << 1
	if uint32(W) < uint32(aL) {
		goto as
	}
	X = W
at:
	if uint32(X) < uint32(aK) {
		goto au
	}
	Y = X
av:
	Fn433(m, l+4, aJ, bE, Y, u, u)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bF != 1 {
		goto aw
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, bG, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	X = aL
	goto at
au:
	Y = aK
	goto av
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	m.G0 = l + 16
	goto ar
}
func Fn359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aw, w, n, c, x, y, z, A, B, C, D, E, o, F, G int32
	var H, ax, ay, az, aA, aB, aC, aD, I, J, f, g, K, aE, L, aF int32
	var aG, p, d, N, O, P, Q, R, S, T, U, q, V, W, X, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, Z, h, aa, i, r, s, aO, e, ab int32
	var j, ac, ad, aP, b, k, l, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, aQ, aR, aS, aT, aU, aV, aW, au, av int32
	var t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if aw != 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != 0 {
		f = w
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		f = n
		goto a
	}
	x = c & 7
	if x != 0 {
		goto f
	}
	o = n
	F = c
g:
	if uint32(c) < 8 {
		f = o
		goto a
	}
	G = o
	H = F
h:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+408))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+408))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+408))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+408))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+408))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+408))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+408))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+408))
	J = H + -8
	if J != 0 {
		G = I
		H = J
		goto h
	}
	f = I
a:
	g = f
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)+264))
	if K == 0 {
		goto j
	}
	Fn1868(m, g)
	a = m.M
	g = K
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v + -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = L
	r = aG
	s = aF
m:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+402)))
	if uint32(aO) <= uint32(s) {
		goto n
	}
	b = r
	k = i
	l = s
o:
	if b != 0 {
		goto p
	}
	t = l + 1
	u = k
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
f:
	y = n
	z = x
	A = c
q:
	B = -1
	C = A + B
	D = *(*int32)(unsafe.Add(a, uint32(y)+408))
	E = z + B
	if E != 0 {
		y = D
		z = E
		A = C
		goto q
	}
	o = D
	F = C
	goto g
j:
	Fn1868(m, g)
	a = m.M
	goto b
r:
	Fn1868(m, e)
	a = m.M
	Fn80(m, 1070412, 43, 1082988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn80(m, 1070412, 43, 1096708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		h = p
		goto d
	}
	N = d & 7
	if N != 0 {
		goto s
	}
	q = p
	V = d
t:
	if uint32(d) < 8 {
		h = q
		goto d
	}
	W = q
	X = V
u:
	aH = *(*int32)(unsafe.Add(a, uint32(W)+408))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+408))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+408))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+408))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+408))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+408))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+408))
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+408))
	Z = X + -8
	if Z != 0 {
		W = Y
		X = Z
		goto u
	}
	h = Y
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	aa = 0
	i = h
	r = aa
	s = aa
	goto m
s:
	O = p
	P = N
	Q = d
v:
	R = -1
	S = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(O)+408))
	U = P + R
	if U != 0 {
		O = T
		P = U
		Q = S
		goto v
	}
	q = T
	V = S
	goto t
n:
	e = i
	ab = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(e)+264))
	if j == 0 {
		goto r
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+400)))
	Fn1868(m, e)
	a = m.M
	ad = ab + 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+402)))
	if uint32(aP) <= uint32(ac) {
		e = j
		ab = ad
		goto w
	}
	b = ad
	k = j
	l = ac
	goto o
p:
	ae = k + l<<2 + 412
	af = b & 7
	if af != 0 {
		goto x
	}
	ao = ae
	ap = b
	aq = 0
y:
	ar = 0
	if uint32(b) < 8 {
		t = ar
		u = aq
		goto c
	}
	as = ao
	at = ap
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+408))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+408))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+408))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+408))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+408))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+408))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+408))
	av = at + -8
	if av != 0 {
		as = au + 408
		at = av
		goto z
	}
	t = ar
	u = au
	goto c
x:
	ag = ae
	ah = b
	ai = af
A:
	aj = -1
	ak = ah + aj
	al = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = al + 408
	an = ai + aj
	if an != 0 {
		ag = am
		ah = ak
		ai = an
		goto A
	}
	ao = am
	ap = ak
	aq = al
	goto y
}
func Fn388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aw, w, n, c, x, y, z, A, B, C, D, E, o, F, G int32
	var H, ax, ay, az, aA, aB, aC, aD, I, J, f, g, K, aE, L, aF int32
	var aG, p, d, N, O, P, Q, R, S, T, U, q, V, W, X, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, Z, h, aa, i, r, s, aO, e, ab int32
	var j, ac, ad, aP, b, k, l, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, aQ, aR, aS, aT, aU, aV, aW, au, av int32
	var t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if aw != 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != 0 {
		f = w
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		f = n
		goto a
	}
	x = c & 7
	if x != 0 {
		goto f
	}
	o = n
	F = c
g:
	if uint32(c) < 8 {
		f = o
		goto a
	}
	G = o
	H = F
h:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+184))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+184))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+184))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+184))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+184))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+184))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+184))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	J = H + -8
	if J != 0 {
		G = I
		H = J
		goto h
	}
	f = I
a:
	g = f
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if K == 0 {
		goto j
	}
	Fn1868(m, g)
	a = m.M
	g = K
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v + -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = L
	r = aG
	s = aF
m:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+182)))
	if uint32(aO) <= uint32(s) {
		goto n
	}
	b = r
	k = i
	l = s
o:
	if b != 0 {
		goto p
	}
	t = l + 1
	u = k
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
f:
	y = n
	z = x
	A = c
q:
	B = -1
	C = A + B
	D = *(*int32)(unsafe.Add(a, uint32(y)+184))
	E = z + B
	if E != 0 {
		y = D
		z = E
		A = C
		goto q
	}
	o = D
	F = C
	goto g
j:
	Fn1868(m, g)
	a = m.M
	goto b
r:
	Fn1868(m, e)
	a = m.M
	Fn80(m, 1070412, 43, 1082988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn80(m, 1070412, 43, 1096708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		h = p
		goto d
	}
	N = d & 7
	if N != 0 {
		goto s
	}
	q = p
	V = d
t:
	if uint32(d) < 8 {
		h = q
		goto d
	}
	W = q
	X = V
u:
	aH = *(*int32)(unsafe.Add(a, uint32(W)+184))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+184))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+184))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+184))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+184))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+184))
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+184))
	Z = X + -8
	if Z != 0 {
		W = Y
		X = Z
		goto u
	}
	h = Y
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	aa = 0
	i = h
	r = aa
	s = aa
	goto m
s:
	O = p
	P = N
	Q = d
v:
	R = -1
	S = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(O)+184))
	U = P + R
	if U != 0 {
		O = T
		P = U
		Q = S
		goto v
	}
	q = T
	V = S
	goto t
n:
	e = i
	ab = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if j == 0 {
		goto r
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+180)))
	Fn1868(m, e)
	a = m.M
	ad = ab + 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+182)))
	if uint32(aP) <= uint32(ac) {
		e = j
		ab = ad
		goto w
	}
	b = ad
	k = j
	l = ac
	goto o
p:
	ae = k + l<<2 + 188
	af = b & 7
	if af != 0 {
		goto x
	}
	ao = ae
	ap = b
	aq = 0
y:
	ar = 0
	if uint32(b) < 8 {
		t = ar
		u = aq
		goto c
	}
	as = ao
	at = ap
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+184))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+184))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+184))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+184))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+184))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+184))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+184))
	av = at + -8
	if av != 0 {
		as = au + 184
		at = av
		goto z
	}
	t = ar
	u = au
	goto c
x:
	ag = ae
	ah = b
	ai = af
A:
	aj = -1
	ak = ah + aj
	al = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = al + 184
	an = ai + aj
	if an != 0 {
		ag = am
		ah = ak
		ai = an
		goto A
	}
	ao = am
	ap = ak
	aq = al
	goto y
}
func Fn389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aw, w, n, c, x, y, z, A, B, C, D, E, o, F, G int32
	var H, ax, ay, az, aA, aB, aC, aD, I, J, f, g, K, aE, L, aF int32
	var aG, p, d, N, O, P, Q, R, S, T, U, q, V, W, X, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, Z, h, aa, i, r, s, aO, e, ab int32
	var j, ac, ad, aP, b, k, l, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, aQ, aR, aS, aT, aU, aV, aW, au, av int32
	var t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if aw != 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != 0 {
		f = w
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		f = n
		goto a
	}
	x = c & 7
	if x != 0 {
		goto f
	}
	o = n
	F = c
g:
	if uint32(c) < 8 {
		f = o
		goto a
	}
	G = o
	H = F
h:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+360))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+360))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+360))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+360))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+360))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+360))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+360))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+360))
	J = H + -8
	if J != 0 {
		G = I
		H = J
		goto h
	}
	f = I
a:
	g = f
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)+352))
	if K == 0 {
		goto j
	}
	Fn1868(m, g)
	a = m.M
	g = K
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v + -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = L
	r = aG
	s = aF
m:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+358)))
	if uint32(aO) <= uint32(s) {
		goto n
	}
	b = r
	k = i
	l = s
o:
	if b != 0 {
		goto p
	}
	t = l + 1
	u = k
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
f:
	y = n
	z = x
	A = c
q:
	B = -1
	C = A + B
	D = *(*int32)(unsafe.Add(a, uint32(y)+360))
	E = z + B
	if E != 0 {
		y = D
		z = E
		A = C
		goto q
	}
	o = D
	F = C
	goto g
j:
	Fn1868(m, g)
	a = m.M
	goto b
r:
	Fn1868(m, e)
	a = m.M
	Fn80(m, 1070412, 43, 1082988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn80(m, 1070412, 43, 1096708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		h = p
		goto d
	}
	N = d & 7
	if N != 0 {
		goto s
	}
	q = p
	V = d
t:
	if uint32(d) < 8 {
		h = q
		goto d
	}
	W = q
	X = V
u:
	aH = *(*int32)(unsafe.Add(a, uint32(W)+360))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+360))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+360))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+360))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+360))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+360))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+360))
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+360))
	Z = X + -8
	if Z != 0 {
		W = Y
		X = Z
		goto u
	}
	h = Y
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	aa = 0
	i = h
	r = aa
	s = aa
	goto m
s:
	O = p
	P = N
	Q = d
v:
	R = -1
	S = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(O)+360))
	U = P + R
	if U != 0 {
		O = T
		P = U
		Q = S
		goto v
	}
	q = T
	V = S
	goto t
n:
	e = i
	ab = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if j == 0 {
		goto r
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+356)))
	Fn1868(m, e)
	a = m.M
	ad = ab + 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+358)))
	if uint32(aP) <= uint32(ac) {
		e = j
		ab = ad
		goto w
	}
	b = ad
	k = j
	l = ac
	goto o
p:
	ae = k + l<<2 + 364
	af = b & 7
	if af != 0 {
		goto x
	}
	ao = ae
	ap = b
	aq = 0
y:
	ar = 0
	if uint32(b) < 8 {
		t = ar
		u = aq
		goto c
	}
	as = ao
	at = ap
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+360))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+360))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+360))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+360))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+360))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+360))
	av = at + -8
	if av != 0 {
		as = au + 360
		at = av
		goto z
	}
	t = ar
	u = au
	goto c
x:
	ag = ae
	ah = b
	ai = af
A:
	aj = -1
	ak = ah + aj
	al = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = al + 360
	an = ai + aj
	if an != 0 {
		ag = am
		ah = ak
		ai = an
		goto A
	}
	ao = am
	ap = ak
	aq = al
	goto y
}
func Fn390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aw, w, n, c, x, y, z, A, B, C, D, E, o, F, G int32
	var H, ax, ay, az, aA, aB, aC, aD, I, J, f, g, K, aE, L, aF int32
	var aG, p, d, N, O, P, Q, R, S, T, U, q, V, W, X, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, Z, h, aa, i, r, s, aO, e, ab int32
	var j, ac, ad, aP, b, k, l, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, aQ, aR, aS, aT, aU, aV, aW, au, av int32
	var t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if aw != 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != 0 {
		f = w
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		f = n
		goto a
	}
	x = c & 7
	if x != 0 {
		goto f
	}
	o = n
	F = c
g:
	if uint32(c) < 8 {
		f = o
		goto a
	}
	G = o
	H = F
h:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+320))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+320))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+320))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+320))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+320))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+320))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+320))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+320))
	J = H + -8
	if J != 0 {
		G = I
		H = J
		goto h
	}
	f = I
a:
	g = f
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if K == 0 {
		goto j
	}
	Fn1868(m, g)
	a = m.M
	g = K
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v + -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = L
	r = aG
	s = aF
m:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+314)))
	if uint32(aO) <= uint32(s) {
		goto n
	}
	b = r
	k = i
	l = s
o:
	if b != 0 {
		goto p
	}
	t = l + 1
	u = k
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
f:
	y = n
	z = x
	A = c
q:
	B = -1
	C = A + B
	D = *(*int32)(unsafe.Add(a, uint32(y)+320))
	E = z + B
	if E != 0 {
		y = D
		z = E
		A = C
		goto q
	}
	o = D
	F = C
	goto g
j:
	Fn1868(m, g)
	a = m.M
	goto b
r:
	Fn1868(m, e)
	a = m.M
	Fn80(m, 1070412, 43, 1082988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn80(m, 1070412, 43, 1096708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		h = p
		goto d
	}
	N = d & 7
	if N != 0 {
		goto s
	}
	q = p
	V = d
t:
	if uint32(d) < 8 {
		h = q
		goto d
	}
	W = q
	X = V
u:
	aH = *(*int32)(unsafe.Add(a, uint32(W)+320))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+320))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+320))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+320))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+320))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+320))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+320))
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+320))
	Z = X + -8
	if Z != 0 {
		W = Y
		X = Z
		goto u
	}
	h = Y
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	aa = 0
	i = h
	r = aa
	s = aa
	goto m
s:
	O = p
	P = N
	Q = d
v:
	R = -1
	S = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(O)+320))
	U = P + R
	if U != 0 {
		O = T
		P = U
		Q = S
		goto v
	}
	q = T
	V = S
	goto t
n:
	e = i
	ab = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if j == 0 {
		goto r
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+312)))
	Fn1868(m, e)
	a = m.M
	ad = ab + 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+314)))
	if uint32(aP) <= uint32(ac) {
		e = j
		ab = ad
		goto w
	}
	b = ad
	k = j
	l = ac
	goto o
p:
	ae = k + l<<2 + 324
	af = b & 7
	if af != 0 {
		goto x
	}
	ao = ae
	ap = b
	aq = 0
y:
	ar = 0
	if uint32(b) < 8 {
		t = ar
		u = aq
		goto c
	}
	as = ao
	at = ap
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+320))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+320))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+320))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+320))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+320))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+320))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+320))
	av = at + -8
	if av != 0 {
		as = au + 320
		at = av
		goto z
	}
	t = ar
	u = au
	goto c
x:
	ag = ae
	ah = b
	ai = af
A:
	aj = -1
	ak = ah + aj
	al = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = al + 320
	an = ai + aj
	if an != 0 {
		ag = am
		ah = ak
		ai = an
		goto A
	}
	ao = am
	ap = ak
	aq = al
	goto y
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, aj, b, s, D, t, E, ak, al, g, am, c, an, u, F, G int32
	var H, ao, v, I, ap, J, aq, ar, as, at, au, k, av, aw, ax, K int32
	var ay, az, h, aA, d, aB, w, L, N, O, aC, x, P, aD, Q, aE int32
	var aF, aG, aH, aI, l, aJ, aK, aL, R, aM, aN, i, aO, e, aP, y int32
	var S, T, U, aQ, z, V, aR, W, aS, aT, aU, aV, aW, n, aX, aY int32
	var X, aZ, Y, a0, j, a1, f, a2, A, Z, aa, ab, a3, B, ac, a4 int32
	var ad, a5, a6, a7, a8, a9, ba, bb int32
	var bc, ae, bd int64
	var o, p, q, af, r, ag, ah, ai float64
	_, _, _ = av, aJ, aX
	C = 0
	aj = m.G0
	b = aj - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	s = Fn1865(m, 4)
	a = m.M
	if s == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1701869940
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	t = Fn1865(m, 8)
	a = m.M
	if t == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 8319104478719472240
	E = 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ak = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(ak)
	Fn764(m, b+24, b+12, b+52, b+64)
	a = m.M
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if al == 255 {
		goto i
	}
	g = b + 24
	am = m.G0
	c = am - 48
	m.G0 = c
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch an {
	case 0, 1, 2:
		goto a
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u != 0 {
		goto l
	}
	F = 0
	v = F
	I = F
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn359(m, c+36, c)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap == 0 {
		goto a
	}
n:
	J = c + 36
	Fn387(m, J)
	a = m.M
	Fn359(m, J, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aq != 0 {
		goto n
	}
a:
	m.G0 = c + 48
i:
	k = Fn1865(m, 7)
	a = m.M
	if k == 0 {
		goto o
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(k)+3)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	K = 7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ay = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(l1)
	Fn764(m, b+64, b+12, b+24, b+88)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if az == 255 {
		goto p
	}
	h = b + 64
	aA = m.G0
	d = aA - 48
	m.G0 = d
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aB {
	case 0, 1, 2:
		goto b
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto s
	}
	L = 0
	x = L
	P = L
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	Fn359(m, d+36, d)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aD == 0 {
		goto b
	}
u:
	Q = d + 36
	Fn387(m, Q)
	a = m.M
	Fn359(m, Q, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aE != 0 {
		goto u
	}
b:
	m.G0 = d + 48
p:
	l = Fn1865(m, 5)
	a = m.M
	if l == 0 {
		goto v
	}
	aJ = 0
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	R = 5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aM = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(l2)
	Fn764(m, b+64, b+12, b+24, b+112)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aN == 255 {
		goto w
	}
	i = b + 64
	aO = m.G0
	e = aO - 48
	m.G0 = e
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch aP {
	case 0, 1, 2:
		goto c
	case 3:
		goto x
	case 4:
		goto y
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if y != 0 {
		goto z
	}
	S = 0
	z = S
	V = S
A:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	Fn359(m, e+36, e)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aR == 0 {
		goto c
	}
B:
	W = e + 36
	Fn387(m, W)
	a = m.M
	Fn359(m, W, e)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aS != 0 {
		goto B
	}
c:
	m.G0 = e + 48
w:
	n = Fn1865(m, 10)
	a = m.M
	if n == 0 {
		goto C
	}
	aX = 0
	aY = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(aY)
	bc = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(n))) = bc
	X = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aZ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aZ)
	o = base.F64_mul(base.F64_div(base.F64_convert_i32_u(l1), base.F64_convert_i32_u(l2)), float64(100))
	ae = base.I64_reinterpret_f64(o)
	Y = base.I32_wrap_i64(int64(uint64(ae)>>52)) & 2047
	if 1074 < uint32(Y) {
		ah = o
		goto e
	}
	if 1021 < uint32(Y) {
		goto D
	}
	ai = base.F64_mul(o, float64(0))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai))
	Fn764(m, b+64, b+12, b+24, b+136)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if a0 == 255 {
		goto F
	}
	j = b + 64
	a1 = m.G0
	f = a1 - 48
	m.G0 = f
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch a2 {
	case 0, 1, 2:
		goto d
	case 3:
		goto G
	case 4:
		goto H
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if A != 0 {
		goto I
	}
	Z = 0
	B = Z
	ac = Z
J:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	Fn359(m, f+36, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if a4 == 0 {
		goto d
	}
K:
	ad = f + 36
	Fn387(m, ad)
	a = m.M
	Fn359(m, ad, f)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if a5 != 0 {
		goto K
	}
d:
	m.G0 = f + 48
F:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	bd = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bd
	bb = 5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bb)
	m.G0 = b + 160
	return
C:
	Fn34(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn34(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn34(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn34(m, 1, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn34(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn360(m, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if at == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn1867(m, au)
	a = m.M
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn1867(m, as)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = 1
	I = ao
	goto m
r:
	Fn360(m, b+68)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aH == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn1867(m, aI)
	a = m.M
	goto b
q:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn1867(m, aG)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = 1
	P = aC
	goto t
y:
	Fn360(m, b+68)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aV == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn1867(m, aW)
	a = m.M
	goto c
x:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aT == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn1867(m, aU)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = 1
	V = aQ
	goto A
e:
	ai = ah
	goto E
D:
	p = base.F64_abs(o)
	q = base.F64_sub(base.F64_add(base.F64_add(p, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), p)
	if base.F64_gt(q, float64(0.5)) == 0 {
		goto L
	}
	r = base.F64_add(base.F64_add(p, q), float64(-1))
f:
	if ae < 0 {
		goto M
	}
	ag = r
N:
	ah = ag
	goto e
L:
	af = base.F64_add(p, q)
	if base.F64_le(q, float64(-0.5)) == 0 {
		r = af
		goto f
	}
	r = base.F64_add(af, float64(1))
	goto f
M:
	ag = base.F64_neg(r)
	goto N
H:
	Fn360(m, b+68)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a8 == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn1867(m, a9)
	a = m.M
	goto d
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6 == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn1867(m, a7)
	a = m.M
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = 1
	ac = a3
	goto J
}
func Fn439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, f, e, r, c, g, p, v, s, w, x, y, z, A, ab int32
	var ac, h, ad, B, ae, C, q, o, D, t, af, u, E, F, G, H int32
	var ag, ah, i, ai, I, J, K, L, N, aj, ak, j, al, O, P, Q int32
	var R, am, an, k, ao, ap, S, T, U, V, aq, ar, l, as, W, X int32
	var Y, Z, at, au, n, av, d int32
	var aw, ax, ay, az, aA, aB int64
	aa = m.G0
	b = aa - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(c) <= uint32(r) {
		w = r
		goto d
	}
	g = r
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	v = p + -9
	if 23 < uint32(v) {
		goto b
	}
	if int32(1)<<(uint(v)%32)&8388627 == 0 {
		goto b
	}
	s = g + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	if c != s {
		g = s
		goto e
	}
	w = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	x = 1
	y = w + x
	if uint32(c) < uint32(y) {
		goto f
	}
	z = y
g:
	Fn1543(m, b+40, e, c, z)
	a = m.M
	A = b + 52
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto h
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	m.G0 = b + 64
	return
b:
	if p != 125 {
		goto i
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(B)
	d = B
	goto a
f:
	z = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	d = x
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	aw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aw
	goto j
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ae != 0 {
		goto k
	}
	if p != 44 {
		goto l
	}
	C = 1
	q = g + C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	if uint32(c) <= uint32(q) {
		E = q
		goto c
	}
	o = q
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	t = D + -9
	if 25 < uint32(t) {
		goto n
	}
	if int32(1)<<(uint(t)%32)&8388627 != 0 {
		goto o
	}
	if t == 25 {
		af = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(af)
		d = 0
		goto a
	}
n:
	if D == 125 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 17
	S = 1
	T = o + S
	if uint32(c) < uint32(T) {
		goto q
	}
	U = T
r:
	Fn1543(m, b+8, e, c, U)
	a = m.M
	V = b + 52
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto s
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ap)
	d = I
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8
	O = 1
	P = g + O
	if uint32(c) < uint32(P) {
		goto u
	}
	Q = P
v:
	Fn1543(m, b+32, e, c, Q)
	a = m.M
	R = b + 52
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto w
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(I)
	if p == 34 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 17
	J = 1
	K = g + J
	if uint32(c) < uint32(K) {
		goto x
	}
	L = K
y:
	Fn1543(m, b, e, c, L)
	a = m.M
	N = b + 52
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 5
	F = E + 1
	if uint32(c) < uint32(F) {
		goto A
	}
	G = F
B:
	Fn1543(m, b+16, e, c, G)
	a = m.M
	H = b + 52
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto C
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	E = c
	goto c
o:
	u = o + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	if c != u {
		o = u
		goto m
	}
	goto D
A:
	G = c
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	d = C
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	ax = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ax
	goto E
x:
	L = c
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	d = J
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	al = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	ay = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ay
	goto F
u:
	Q = c
	goto v
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	d = O
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	ao = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ao
	az = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(k))) = az
	goto G
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 21
	W = 1
	X = o + W
	if uint32(c) < uint32(X) {
		goto H
	}
	Y = X
I:
	Fn1543(m, b+24, e, c, Y)
	a = m.M
	Z = b + 52
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto J
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = c
	goto r
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	d = S
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aq
	as = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	aA = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aA
	goto K
H:
	Y = c
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	d = W
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = at
	av = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = av
	aB = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aB
	goto L
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, b, W, aN, k, aO, d, aP, aQ, X, aR, Y, aS, Z, aT, aU int32
	var aa, ab, c, A, l, ac, H, I, ad, s, aV, aW, ae, aX, n, aY int32
	var e, aZ, a0, af, a1, ag, a2, ah, a3, a4, a5, ai, a6, o, a7, f int32
	var a8, a9, aj, ba, ak, bb, al, bc, bd, be, am, bf, p, bg, g, bh int32
	var bi, an, bj, ao, bk, ap, bl, bm, bn, bo, aq, bp, q, bq, h, br int32
	var bs, ar, bt, as, bu, at, bv, j, au, bw, r, bx, i, by, bz, av int32
	var bA, aw, bB, ax, bC, ay, bD, t, az int32
	var aA, bE, u, J, B, aB, K, bF, aC, bG, v, L, C, aD, N, bH int64
	var aE, bI, w, O, D, aF, P, bJ, aG, bK, x, Q, E, aH, R, bL int64
	var aI, bM, y, S, F, aJ, T, bN, aK, bO, z, U, G, aL, V, bP int64
	var bQ, bR int64
	_, _, _, _, _, _ = aP, aZ, a8, bh, br, by
	aM = m.G0
	b = aM - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	W = 16
	aN = m.G0
	k = aN - W
	m.G0 = k
	aO = *(*int32)(unsafe.Add(a, uint32(b+W)))
	d = *(*int32)(unsafe.Add(a, uint32(aO)))
	aA = *(*int64)(unsafe.Add(a, _consts[38]))
	if aA != 0 {
		K = aA
		goto k
	}
	bE = *(*int64)(unsafe.Add(a, _consts[39]))
	u = bE
l:
	if u == -1 {
		goto m
	}
	aP = 0
	J = u + 1
	B = *(*int64)(unsafe.Add(a, _consts[39]))
	aQ = base.B2i32(B == u)
	if B == u {
		goto n
	}
	aB = B
o:
	*(*int64)(unsafe.Add(a, _consts[39])) = aB
	if aQ == 0 {
		u = B
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = J
	K = J
k:
	bF = *(*int64)(unsafe.Add(a, uint32(d)))
	if K == bF {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(X)
	if X != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = K
r:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	Fn1703(m, b+8, k+8, 1088065, 1)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	if Z != 0 {
		goto s
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
s:
	m.G0 = k + 16
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aU != 255 {
		goto b
	}
	aa = 0
	ab = l1 + l2
	c = aa
	A = l1
t:
	if A == ab {
		goto d
	}
	l = 0
u:
	ac = A + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[30]))))
	if I != 0 {
		goto v
	}
	ad = l + 1
	if A+ad == ab {
		goto d
	}
	l = ad
	goto u
w:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1598(m, 0, k+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = J
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y + 1
	goto r
e:
	Fn92(m, 1083036, 81, 1083076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 32
	return az
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto b
g:
	ay = 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bD == 255 {
		c = s + ay
		A = ac + ay
		goto t
	}
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	au = 16
	bw = m.G0
	r = bw - au
	m.G0 = r
	bx = *(*int32)(unsafe.Add(a, uint32(b+au)))
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	aK = *(*int64)(unsafe.Add(a, _consts[38]))
	if aK != 0 {
		V = aK
		goto z
	}
	bO = *(*int64)(unsafe.Add(a, _consts[39]))
	z = bO
A:
	if z == -1 {
		goto B
	}
	by = 0
	U = z + 1
	G = *(*int64)(unsafe.Add(a, _consts[39]))
	bz = base.B2i32(G == z)
	if G == z {
		goto C
	}
	aL = G
D:
	*(*int64)(unsafe.Add(a, _consts[39])) = aL
	if bz == 0 {
		z = G
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = U
	V = U
z:
	bP = *(*int64)(unsafe.Add(a, uint32(i)))
	if V == bP {
		goto E
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(av)
	if av != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = V
G:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	Fn1703(m, b+8, r+8, j, 2)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	if ax != 0 {
		goto H
	}
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
H:
	m.G0 = r + 16
	goto g
I:
	if I != 34 {
		goto e
	}
	j = 1088082
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 808482140
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	aq = 16
	bp = m.G0
	q = bp - aq
	m.G0 = q
	bq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	aI = *(*int64)(unsafe.Add(a, _consts[38]))
	if aI != 0 {
		T = aI
		goto K
	}
	bM = *(*int64)(unsafe.Add(a, _consts[39]))
	y = bM
L:
	if y == -1 {
		goto M
	}
	br = 0
	S = y + 1
	F = *(*int64)(unsafe.Add(a, _consts[39]))
	bs = base.B2i32(F == y)
	if F == y {
		goto N
	}
	aJ = F
O:
	*(*int64)(unsafe.Add(a, _consts[39])) = aJ
	if bs == 0 {
		y = F
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = S
	T = S
K:
	bN = *(*int64)(unsafe.Add(a, uint32(h)))
	if T == bN {
		goto P
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(ar)
	if ar != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = T
R:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b+8, q+8, b+aq, 6)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	if at != 0 {
		goto S
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
S:
	m.G0 = q + 16
	goto g
T:
	j = 1088094
	goto a
U:
	j = 1088092
	goto a
V:
	j = 1088090
	goto a
W:
	j = 1088088
	goto a
X:
	j = 1088086
	goto a
Y:
	j = 1088084
	goto a
c:
	Fn121(m, l1, l2, c, s, 1083020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	switch I + -92 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23:
		goto e
	case 6:
		goto X
	case 10:
		goto W
	case 18:
		goto V
	case 22:
		goto U
	case 24:
		goto T
	case 25:
		goto J
	default:
		goto I
	}
i:
	if s+(aa-l2) == 0 {
		goto Z
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(l1+c+l))))
	if be <= -65 {
		goto c
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	am = 16
	bf = m.G0
	p = bf - am
	m.G0 = p
	bg = *(*int32)(unsafe.Add(a, uint32(b+am)))
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	aG = *(*int64)(unsafe.Add(a, _consts[38]))
	if aG != 0 {
		R = aG
		goto aa
	}
	bK = *(*int64)(unsafe.Add(a, _consts[39]))
	x = bK
ab:
	if x == -1 {
		goto ac
	}
	bh = 0
	Q = x + 1
	E = *(*int64)(unsafe.Add(a, _consts[39]))
	bi = base.B2i32(E == x)
	if E == x {
		goto ad
	}
	aH = E
ae:
	*(*int64)(unsafe.Add(a, _consts[39])) = aH
	if bi == 0 {
		x = E
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = Q
	R = Q
aa:
	bL = *(*int64)(unsafe.Add(a, uint32(g)))
	if R == bL {
		goto af
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(an)
	if an != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = R
ah:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+8, p+8, l1+c, l)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
	if ap != 0 {
		goto ai
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
ai:
	m.G0 = p + 16
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bm != 255 {
		goto b
	}
	goto h
d:
	if l2 == c {
		goto aj
	}
	if c == 0 {
		goto ak
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if aW <= -65 {
		goto j
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ae = 16
	aX = m.G0
	n = aX - ae
	m.G0 = n
	aY = *(*int32)(unsafe.Add(a, uint32(b+ae)))
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aC = *(*int64)(unsafe.Add(a, _consts[38]))
	if aC != 0 {
		N = aC
		goto al
	}
	bG = *(*int64)(unsafe.Add(a, _consts[39]))
	v = bG
am:
	if v == -1 {
		goto an
	}
	aZ = 0
	L = v + 1
	C = *(*int64)(unsafe.Add(a, _consts[39]))
	a0 = base.B2i32(C == v)
	if C == v {
		goto ao
	}
	aD = C
ap:
	*(*int64)(unsafe.Add(a, _consts[39])) = aD
	if a0 == 0 {
		v = C
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = L
	N = L
al:
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	if N == bH {
		goto aq
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(af)
	if af != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = N
as:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+8, n+8, l1+c, l2-c)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	if ah != 0 {
		goto at
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
at:
	m.G0 = n + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a4 != 255 {
		goto b
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ai = 16
	a6 = m.G0
	o = a6 - ai
	m.G0 = o
	a7 = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	f = *(*int32)(unsafe.Add(a, uint32(a7)))
	aE = *(*int64)(unsafe.Add(a, _consts[38]))
	if aE != 0 {
		P = aE
		goto av
	}
	bI = *(*int64)(unsafe.Add(a, _consts[39]))
	w = bI
aw:
	if w == -1 {
		goto ax
	}
	a8 = 0
	O = w + 1
	D = *(*int64)(unsafe.Add(a, _consts[39]))
	a9 = base.B2i32(D == w)
	if D == w {
		goto ay
	}
	aF = D
az:
	*(*int64)(unsafe.Add(a, _consts[39])) = aF
	if a9 == 0 {
		w = D
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = O
	P = O
av:
	bJ = *(*int64)(unsafe.Add(a, uint32(f)))
	if P == bJ {
		goto aA
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(aj)
	if aj != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = P
aC:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+8, o+8, 1088065, 1)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if al != 0 {
		goto aD
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
aD:
	m.G0 = o + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bd == 255 {
		az = 0
		goto f
	}
	goto b
v:
	s = c + l
	if uint32(s) <= uint32(c) {
		goto h
	}
	if uint32(l2) < uint32(s) {
		goto c
	}
	if c == 0 {
		goto i
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if -65 < aV {
		goto i
	}
	goto c
j:
	Fn121(m, l1, l2, c, l2, 1083092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	a5 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(a5)
	goto au
aE:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aD = L
	goto ap
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag == -1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag + 1
	goto as
aF:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aF = O
	goto az
aA:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == -1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak + 1
	goto aC
aG:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aH = Q
	goto ae
af:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao == -1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao + 1
	goto ah
aH:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aJ = S
	goto O
P:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if as == -1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as + 1
	goto R
aI:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aL = U
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw == -1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw + 1
	goto G
aJ:
	az = t
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto aJ
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, k, l, c, h, e, n, i, j, o, f, t, u, v int32
	var w, x, y, z, A, B, d, p, C, g, q int32
	var D, E int64
	r = m.G0
	b = r - 16
	m.G0 = b
	Fn1735(m, b, l0, 1088065, 1)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s != 255 {
		goto b
	}
	k = 0
	l = l1 + l2
	c = k
	h = l1
k:
	if h == l {
		goto d
	}
	e = 0
l:
	n = h + e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))))
	if j != 0 {
		goto m
	}
	o = e + 1
	if h+o == l {
		goto d
	}
	e = o
	goto l
e:
	Fn92(m, 1083036, 81, 1083076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 16
	return q
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto b
g:
	p = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C == 255 {
		c = f + p
		h = n + p
		goto k
	}
	goto o
a:
	Fn1735(m, b, l0, d, 2)
	a = m.M
	goto g
p:
	if j != 34 {
		goto e
	}
	d = 1088082
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 808482140
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>4))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(B)
	Fn1735(m, b, l0, b+8, 6)
	a = m.M
	goto g
r:
	d = 1088094
	goto a
s:
	d = 1088092
	goto a
t:
	d = 1088090
	goto a
u:
	d = 1088088
	goto a
v:
	d = 1088086
	goto a
w:
	d = 1088084
	goto a
c:
	Fn121(m, l1, l2, c, f, 1083020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	switch j + -92 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23:
		goto e
	case 6:
		goto v
	case 10:
		goto u
	case 18:
		goto t
	case 22:
		goto s
	case 24:
		goto r
	case 25:
		goto q
	default:
		goto p
	}
i:
	if f+(k-l2) == 0 {
		goto x
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l1+c+e))))
	if y <= -65 {
		goto c
	}
x:
	Fn1735(m, b, l0, l1+c, e)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z != 255 {
		goto b
	}
	goto h
d:
	if l2 == c {
		goto y
	}
	if c == 0 {
		goto z
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if u <= -65 {
		goto j
	}
z:
	Fn1735(m, b, l0, l1+c, l2-c)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v != 255 {
		goto b
	}
A:
	Fn1735(m, b, l0, 1088065, 1)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x == 255 {
		q = 0
		goto f
	}
	goto b
m:
	f = c + e
	if uint32(f) <= uint32(c) {
		goto h
	}
	if uint32(l2) < uint32(f) {
		goto c
	}
	if c == 0 {
		goto i
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if -65 < t {
		goto i
	}
	goto c
j:
	Fn121(m, l1, l2, c, l2, 1083092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	goto A
B:
	q = g
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto B
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, b, W, aN, k, aO, d, aP, aQ, X, aR, Y, aS, Z, aT, aU int32
	var aa, ab, c, A, l, ac, H, I, ad, s, aV, aW, ae, aX, n, aY int32
	var e, aZ, a0, af, a1, ag, a2, ah, a3, a4, a5, ai, a6, o, a7, f int32
	var a8, a9, aj, ba, ak, bb, al, bc, bd, be, am, bf, p, bg, g, bh int32
	var bi, an, bj, ao, bk, ap, bl, bm, bn, bo, aq, bp, q, bq, h, br int32
	var bs, ar, bt, as, bu, at, bv, j, au, bw, r, bx, i, by, bz, av int32
	var bA, aw, bB, ax, bC, ay, bD, t, az int32
	var aA, bE, u, J, B, aB, K, bF, aC, bG, v, L, C, aD, N, bH int64
	var aE, bI, w, O, D, aF, P, bJ, aG, bK, x, Q, E, aH, R, bL int64
	var aI, bM, y, S, F, aJ, T, bN, aK, bO, z, U, G, aL, V, bP int64
	var bQ, bR int64
	_, _, _, _, _, _ = aP, aZ, a8, bh, br, by
	aM = m.G0
	b = aM - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	W = 16
	aN = m.G0
	k = aN - W
	m.G0 = k
	aO = *(*int32)(unsafe.Add(a, uint32(b+W)))
	d = *(*int32)(unsafe.Add(a, uint32(aO)))
	aA = *(*int64)(unsafe.Add(a, _consts[38]))
	if aA != 0 {
		K = aA
		goto k
	}
	bE = *(*int64)(unsafe.Add(a, _consts[39]))
	u = bE
l:
	if u == -1 {
		goto m
	}
	aP = 0
	J = u + 1
	B = *(*int64)(unsafe.Add(a, _consts[39]))
	aQ = base.B2i32(B == u)
	if B == u {
		goto n
	}
	aB = B
o:
	*(*int64)(unsafe.Add(a, _consts[39])) = aB
	if aQ == 0 {
		u = B
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = J
	K = J
k:
	bF = *(*int64)(unsafe.Add(a, uint32(d)))
	if K == bF {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(X)
	if X != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = K
r:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	Fn1703(m, b+8, k+8, 1088065, 1)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	if Z != 0 {
		goto s
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
s:
	m.G0 = k + 16
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aU != 255 {
		goto b
	}
	aa = 0
	ab = l1 + l2
	c = aa
	A = l1
t:
	if A == ab {
		goto d
	}
	l = 0
u:
	ac = A + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[30]))))
	if I != 0 {
		goto v
	}
	ad = l + 1
	if A+ad == ab {
		goto d
	}
	l = ad
	goto u
w:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1598(m, 0, k+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = J
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y + 1
	goto r
e:
	Fn92(m, 1083036, 81, 1083076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 32
	return az
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto b
g:
	ay = 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bD == 255 {
		c = s + ay
		A = ac + ay
		goto t
	}
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	au = 16
	bw = m.G0
	r = bw - au
	m.G0 = r
	bx = *(*int32)(unsafe.Add(a, uint32(b+au)))
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	aK = *(*int64)(unsafe.Add(a, _consts[38]))
	if aK != 0 {
		V = aK
		goto z
	}
	bO = *(*int64)(unsafe.Add(a, _consts[39]))
	z = bO
A:
	if z == -1 {
		goto B
	}
	by = 0
	U = z + 1
	G = *(*int64)(unsafe.Add(a, _consts[39]))
	bz = base.B2i32(G == z)
	if G == z {
		goto C
	}
	aL = G
D:
	*(*int64)(unsafe.Add(a, _consts[39])) = aL
	if bz == 0 {
		z = G
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = U
	V = U
z:
	bP = *(*int64)(unsafe.Add(a, uint32(i)))
	if V == bP {
		goto E
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(av)
	if av != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = V
G:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	Fn1703(m, b+8, r+8, j, 2)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	if ax != 0 {
		goto H
	}
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
H:
	m.G0 = r + 16
	goto g
I:
	if I != 34 {
		goto e
	}
	j = 1088082
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 808482140
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	aq = 16
	bp = m.G0
	q = bp - aq
	m.G0 = q
	bq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	aI = *(*int64)(unsafe.Add(a, _consts[38]))
	if aI != 0 {
		T = aI
		goto K
	}
	bM = *(*int64)(unsafe.Add(a, _consts[39]))
	y = bM
L:
	if y == -1 {
		goto M
	}
	br = 0
	S = y + 1
	F = *(*int64)(unsafe.Add(a, _consts[39]))
	bs = base.B2i32(F == y)
	if F == y {
		goto N
	}
	aJ = F
O:
	*(*int64)(unsafe.Add(a, _consts[39])) = aJ
	if bs == 0 {
		y = F
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = S
	T = S
K:
	bN = *(*int64)(unsafe.Add(a, uint32(h)))
	if T == bN {
		goto P
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(ar)
	if ar != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = T
R:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b+8, q+8, b+aq, 6)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	if at != 0 {
		goto S
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
S:
	m.G0 = q + 16
	goto g
T:
	j = 1088094
	goto a
U:
	j = 1088092
	goto a
V:
	j = 1088090
	goto a
W:
	j = 1088088
	goto a
X:
	j = 1088086
	goto a
Y:
	j = 1088084
	goto a
c:
	Fn121(m, l1, l2, c, s, 1083020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	switch I + -92 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23:
		goto e
	case 6:
		goto X
	case 10:
		goto W
	case 18:
		goto V
	case 22:
		goto U
	case 24:
		goto T
	case 25:
		goto J
	default:
		goto I
	}
i:
	if s+(aa-l2) == 0 {
		goto Z
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(l1+c+l))))
	if be <= -65 {
		goto c
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	am = 16
	bf = m.G0
	p = bf - am
	m.G0 = p
	bg = *(*int32)(unsafe.Add(a, uint32(b+am)))
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	aG = *(*int64)(unsafe.Add(a, _consts[38]))
	if aG != 0 {
		R = aG
		goto aa
	}
	bK = *(*int64)(unsafe.Add(a, _consts[39]))
	x = bK
ab:
	if x == -1 {
		goto ac
	}
	bh = 0
	Q = x + 1
	E = *(*int64)(unsafe.Add(a, _consts[39]))
	bi = base.B2i32(E == x)
	if E == x {
		goto ad
	}
	aH = E
ae:
	*(*int64)(unsafe.Add(a, _consts[39])) = aH
	if bi == 0 {
		x = E
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = Q
	R = Q
aa:
	bL = *(*int64)(unsafe.Add(a, uint32(g)))
	if R == bL {
		goto af
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(an)
	if an != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = R
ah:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+8, p+8, l1+c, l)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
	if ap != 0 {
		goto ai
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
ai:
	m.G0 = p + 16
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bm != 255 {
		goto b
	}
	goto h
d:
	if l2 == c {
		goto aj
	}
	if c == 0 {
		goto ak
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if aW <= -65 {
		goto j
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ae = 16
	aX = m.G0
	n = aX - ae
	m.G0 = n
	aY = *(*int32)(unsafe.Add(a, uint32(b+ae)))
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aC = *(*int64)(unsafe.Add(a, _consts[38]))
	if aC != 0 {
		N = aC
		goto al
	}
	bG = *(*int64)(unsafe.Add(a, _consts[39]))
	v = bG
am:
	if v == -1 {
		goto an
	}
	aZ = 0
	L = v + 1
	C = *(*int64)(unsafe.Add(a, _consts[39]))
	a0 = base.B2i32(C == v)
	if C == v {
		goto ao
	}
	aD = C
ap:
	*(*int64)(unsafe.Add(a, _consts[39])) = aD
	if a0 == 0 {
		v = C
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = L
	N = L
al:
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	if N == bH {
		goto aq
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(af)
	if af != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = N
as:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+8, n+8, l1+c, l2-c)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	if ah != 0 {
		goto at
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
at:
	m.G0 = n + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a4 != 255 {
		goto b
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ai = 16
	a6 = m.G0
	o = a6 - ai
	m.G0 = o
	a7 = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	f = *(*int32)(unsafe.Add(a, uint32(a7)))
	aE = *(*int64)(unsafe.Add(a, _consts[38]))
	if aE != 0 {
		P = aE
		goto av
	}
	bI = *(*int64)(unsafe.Add(a, _consts[39]))
	w = bI
aw:
	if w == -1 {
		goto ax
	}
	a8 = 0
	O = w + 1
	D = *(*int64)(unsafe.Add(a, _consts[39]))
	a9 = base.B2i32(D == w)
	if D == w {
		goto ay
	}
	aF = D
az:
	*(*int64)(unsafe.Add(a, _consts[39])) = aF
	if a9 == 0 {
		w = D
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = O
	P = O
av:
	bJ = *(*int64)(unsafe.Add(a, uint32(f)))
	if P == bJ {
		goto aA
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(aj)
	if aj != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = P
aC:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+8, o+8, 1088065, 1)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if al != 0 {
		goto aD
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
aD:
	m.G0 = o + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bd == 255 {
		az = 0
		goto f
	}
	goto b
v:
	s = c + l
	if uint32(s) <= uint32(c) {
		goto h
	}
	if uint32(l2) < uint32(s) {
		goto c
	}
	if c == 0 {
		goto i
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if -65 < aV {
		goto i
	}
	goto c
j:
	Fn121(m, l1, l2, c, l2, 1083092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	a5 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(a5)
	goto au
aE:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aD = L
	goto ap
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag == -1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag + 1
	goto as
aF:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aF = O
	goto az
aA:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == -1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak + 1
	goto aC
aG:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aH = Q
	goto ae
af:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao == -1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao + 1
	goto ah
aH:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aJ = S
	goto O
P:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if as == -1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as + 1
	goto R
aI:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aL = U
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw == -1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw + 1
	goto G
aJ:
	az = t
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto aJ
}
func Fn458(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, s, B, c, R, S, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, T, U, bz, V int32
	var f, bA, bB, C, W, X, Y, Z, t, aa, bC, bD, bE, bF, ab, ac int32
	var ad, ae, D, af, bG, n, E, e, F, l, ag, bH, bI, ah, bJ, ai int32
	var g, bK, bL, aj, G, ak, u, al, bM, bN, am, v, bO, bP, d, an int32
	var H, ao, ap, aq, ar, w, as, bQ, bR, bS, bT, at, au, av, aw, I int32
	var ax, bU, o, h, J, ay, az, aA, aB, x, aC, bV, bW, bX, bY, aD int32
	var aE, aF, aG, K, aH, bZ, p, aI, b0, aJ, b1, b2, aK, b3, aL, i int32
	var b4, b5, j, L, aM, aN, aO, aP, y, aQ, b6, b7, b8, b9, aR, aS int32
	var aT, aU, N, aV, ca, q, k, O, aW, aX, aY, aZ, z, a0, cb, cc int32
	var cd, ce, a1, a2, a3, a4, P, a5, cf, r, a6, Q, a7, A, a8, cg int32
	var ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, a9, cw int64
	var cx, cy, cz, cA, ba, bb, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, bc, cM, cN int64
	var cO float32
	var cP float64
	bd = m.G0
	b = bd - 112
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < 0 {
		goto n
	}
	B = 21
o:
	if uint32(B+-12) < 2 {
		goto p
	}
	if B == 21 {
		goto q
	}
	c = b + 80
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R < 0 {
		goto r
	}
	S = 21
s:
	switch S {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16, 17:
		T = 8
		goto l
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 21:
		goto L
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(be)
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bf)
a:
	U = b + 80
	bz = m.G0
	V = 48
	f = bz - V
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1087056
	cu = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cv
	a9 = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(a9)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(a9)%64) | base.I64_extend_i32_u(f+16)
	bA = Fn1553(m, 1049437, f+32)
	a = m.M
	m.G0 = f + V
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < 0 {
		goto M
	}
	W = 21
N:
	switch W {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto O
	case 14:
		goto P
	case 17, 19:
		goto Q
	case 20:
		goto R
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto S
	}
	Z = Y
	t = X
T:
	Fn324(m, t)
	a = m.M
	Fn324(m, t+16)
	a = m.M
	aa = Z + -1
	if aa != 0 {
		Z = aa
		t = t + 32
		goto T
	}
S:
	if C == 0 {
		goto b
	}
	n = X
g:
	Fn1867(m, n)
	a = m.M
b:
	m.G0 = b + 112
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	Fn614(m, l0, b+80)
	a = m.M
	goto b
n:
	B = s ^ -2147483648
	goto o
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	F = e + E<<5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if E == 0 {
		goto m
	}
	l = e + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == -1 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	cw = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	cx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	if E != 1 {
		goto U
	}
	v = l
V:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	bO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == v {
		goto W
	}
	d = v
	an = int32(uint32(F-v) >> 5)
X:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H < 0 {
		goto Y
	}
	ao = 21
Z:
	switch ao {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto aa
	case 14:
		goto ab
	case 17, 19:
		goto ac
	case 20:
		goto ad
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq == 0 {
		goto ae
	}
	ar = aq
	w = ap
af:
	Fn324(m, w)
	a = m.M
	Fn324(m, w+16)
	a = m.M
	as = ar + -1
	if as != 0 {
		ar = as
		w = w + 32
		goto af
	}
ae:
	if H == 0 {
		goto c
	}
	o = ap
h:
	Fn1867(m, o)
	a = m.M
c:
	h = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J < 0 {
		goto ag
	}
	ay = 21
ah:
	switch ay {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
	case 12:
		goto ai
	case 14:
		goto aj
	case 17, 19:
		goto ak
	case 20:
		goto al
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aA == 0 {
		goto am
	}
	aB = aA
	x = az
an:
	Fn324(m, x)
	a = m.M
	Fn324(m, x+16)
	a = m.M
	aC = aB + -1
	if aC != 0 {
		aB = aC
		x = x + 32
		goto an
	}
am:
	if J == 0 {
		goto d
	}
	p = az
i:
	Fn1867(m, p)
	a = m.M
d:
	aI = an + -1
	if aI != 0 {
		d = d + 32
		an = aI
		goto X
	}
W:
	if s != 0 {
		Fn1868(m, e)
		a = m.M
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cJ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	Fn614(m, l0, b+80)
	a = m.M
	goto b
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	goto a
L:
	T = 11
	goto l
K:
	by = 10
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
	goto a
J:
	bx = 9
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bx)
	goto a
I:
	bw = 7
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bw)
	goto a
H:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ct
	bv = 6
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bv)
	goto a
G:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cs
	bu = 6
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bu)
	goto a
F:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cr
	bt = 5
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	goto a
E:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cq
	bs = 5
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bs)
	goto a
D:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bq
	br = 4
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(br)
	goto a
C:
	cP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cP
	bp = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bp)
	goto a
B:
	cO = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_promote_f32(cO)
	bo = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bo)
	goto a
A:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cp
	bn = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bn)
	goto a
z:
	co = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = co
	bm = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	goto a
y:
	cn = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cn
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto a
x:
	cm = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cm
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bk)
	goto a
w:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cl
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bj)
	goto a
v:
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ck
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bi)
	goto a
u:
	cj = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cj
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
	goto a
t:
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ci
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bg)
	goto a
r:
	S = R ^ -2147483648
	goto s
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad == 0 {
		goto ao
	}
	ae = ad
	D = ac
ap:
	Fn324(m, D)
	a = m.M
	af = ae + -1
	if af != 0 {
		ae = af
		D = D + 16
		goto ap
	}
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bG == 0 {
		goto b
	}
	n = ac
	goto g
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, ab)
	a = m.M
	n = ab
	goto g
P:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bE == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bF
	goto g
O:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bC == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bD
	goto g
M:
	W = C ^ -2147483648
	goto N
aq:
	aJ = b + 80
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b1 == -1 {
		goto ar
	}
	Fn324(m, aJ)
	a = m.M
	Fn324(m, b+96)
	a = m.M
ar:
	b2 = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(b2)
	aK = b + 80
	b3 = m.G0
	aL = 48
	i = b3 - aL
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1087032
	cK = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cL
	bc = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bc)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bc)%64) | base.I64_extend_i32_u(i+16)
	b4 = Fn1553(m, 1049406, i+32)
	a = m.M
	m.G0 = i + aL
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b4
	j = b + 32
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L < 0 {
		goto as
	}
	aM = 21
at:
	switch aM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto au
	case 14:
		goto av
	case 17, 19:
		goto aw
	case 20:
		goto ax
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aO == 0 {
		goto ay
	}
	aP = aO
	y = aN
az:
	Fn324(m, y)
	a = m.M
	Fn324(m, y+16)
	a = m.M
	aQ = aP + -1
	if aQ != 0 {
		aP = aQ
		y = y + 32
		goto az
	}
ay:
	if L == 0 {
		goto e
	}
	q = aN
j:
	Fn1867(m, q)
	a = m.M
e:
	k = b + 16
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O < 0 {
		goto aA
	}
	aW = 21
aB:
	switch aW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto aC
	case 14:
		goto aD
	case 17, 19:
		goto aE
	case 20:
		goto aF
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aY == 0 {
		goto aG
	}
	aZ = aY
	z = aX
aH:
	Fn324(m, z)
	a = m.M
	Fn324(m, z+16)
	a = m.M
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		z = z + 32
		goto aH
	}
aG:
	if O == 0 {
		goto f
	}
	r = aX
k:
	Fn1867(m, r)
	a = m.M
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a6 == Q {
		goto aI
	}
	a7 = int32(uint32(a6-Q) >> 5)
	A = Q
aJ:
	Fn324(m, A)
	a = m.M
	Fn324(m, A+16)
	a = m.M
	a8 = a7 + -1
	if a8 != 0 {
		a7 = a8
		A = A + 32
		goto aJ
	}
aI:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cg == 0 {
		goto aK
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn1867(m, ch)
	a = m.M
aK:
	goto b
U:
	am = e + 64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	bb = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	cB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	if base.I32_wrap_i64(bb) != -1 {
		goto aq
	}
	v = am
	goto V
m:
	bI = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bI)
	ah = b + 80
	bJ = m.G0
	ai = 48
	g = bJ - ai
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1087032
	cz = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cA
	ba = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ba)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ba)%64) | base.I64_extend_i32_u(g+16)
	bK = Fn1553(m, 1049406, g+32)
	a = m.M
	m.G0 = g + ai
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj == G {
		goto aL
	}
	ak = int32(uint32(aj-G) >> 5)
	u = G
aM:
	Fn324(m, u)
	a = m.M
	Fn324(m, u+16)
	a = m.M
	al = ak + -1
	if al != 0 {
		ak = al
		u = u + 32
		goto aM
	}
aL:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM == 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn1867(m, bN)
	a = m.M
aN:
	goto b
ad:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av == 0 {
		goto aO
	}
	aw = av
	I = au
aP:
	Fn324(m, I)
	a = m.M
	ax = aw + -1
	if ax != 0 {
		aw = ax
		I = I + 16
		goto aP
	}
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bU == 0 {
		goto c
	}
	o = au
	goto h
ac:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn324(m, at)
	a = m.M
	o = at
	goto h
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bS == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = bT
	goto h
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bQ == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = bR
	goto h
Y:
	ao = H ^ -2147483648
	goto Z
al:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aF == 0 {
		goto aQ
	}
	aG = aF
	K = aE
aR:
	Fn324(m, K)
	a = m.M
	aH = aG + -1
	if aH != 0 {
		aG = aH
		K = K + 16
		goto aR
	}
aQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bZ == 0 {
		goto d
	}
	p = aE
	goto i
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn324(m, aD)
	a = m.M
	p = aD
	goto i
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bX == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = bY
	goto i
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bV == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = bW
	goto i
ag:
	ay = J ^ -2147483648
	goto ah
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aT == 0 {
		goto aS
	}
	aU = aT
	N = aS
aT:
	Fn324(m, N)
	a = m.M
	aV = aU + -1
	if aV != 0 {
		aU = aV
		N = N + 16
		goto aT
	}
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ca == 0 {
		goto e
	}
	q = aS
	goto j
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn324(m, aR)
	a = m.M
	q = aR
	goto j
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b8 == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = b9
	goto j
au:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b6 == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = b7
	goto j
as:
	aM = L ^ -2147483648
	goto at
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 == 0 {
		goto aU
	}
	a4 = a3
	P = a2
aV:
	Fn324(m, P)
	a = m.M
	a5 = a4 + -1
	if a5 != 0 {
		a4 = a5
		P = P + 16
		goto aV
	}
aU:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cf == 0 {
		goto f
	}
	r = a2
	goto k
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn324(m, a1)
	a = m.M
	r = a1
	goto k
aD:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cd == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = ce
	goto k
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cb == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = cc
	goto k
aA:
	aW = O ^ -2147483648
	goto aB
}
func Fn499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, h, r, s, af, t, l, ag, ah, u, ai, v, w, aj, x, e int32
	var ak, al, y, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var z, A, az, B, f, aA, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, d, D, aP, E, aQ, aR, aS, F, aT, aU, aV int32
	var aW, aX, aY, G, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, g int32
	var H, ba, I, bb, bc, bd, J, be, bf, bg, bh, bi, bj, K, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, b, L, bw, i, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, N, b1, b2, O int32
	var c, P, b3, j, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, Q, cy, cz, R, o, S, T, U, V, n, W, cA, cB, cC int32
	var cD, X, Y, Z, aa, p, ab, cE, k int32
	var cF, cG, ac, q, cH, cI, ad int64
	ae = m.G0
	h = ae - 32
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < 0 {
		goto o
	}
	s = 21
p:
	switch s + -1 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	}
	af = m.G0
	t = 16
	l = af - t
	m.G0 = l
	Fn628(m, l, l1)
	a = m.M
	ag = Fn1556(m, l, h+31, 1087384)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = l + t
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
h:
	m.G0 = h + 32
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < 0 {
		goto w
	}
	S = 21
x:
	switch S {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto y
	case 14:
		goto z
	case 17, 19:
		goto A
	case 20:
		goto B
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto C
	}
	V = U
	n = T
D:
	Fn324(m, n)
	a = m.M
	Fn324(m, n+16)
	a = m.M
	W = V + -1
	if W != 0 {
		V = W
		n = n + 32
		goto D
	}
C:
	if o == 0 {
		goto i
	}
	k = T
j:
	Fn1867(m, k)
	a = m.M
i:
	goto h
v:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = m.G0
	j = b3 - 16
	m.G0 = j
	switch P + -3 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	case 3:
		goto G
	}
a:
	Fn31(m, j+4, c, P)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cz = Fn606(m, Q, cy, 1085392, 7)
	a = m.M
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cz
	if cx < R {
		goto d
	}
	Fn1867(m, Q)
	a = m.M
d:
	m.G0 = j + 16
	goto c
u:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = m.G0
	i = bw - 16
	m.G0 = i
	switch L + -3 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	case 3:
		goto J
	}
b:
	Fn31(m, i+4, b, L)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = Fn606(m, N, b1, 1085392, 7)
	a = m.M
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b2
	if b0 < O {
		goto e
	}
	Fn1867(m, N)
	a = m.M
e:
	m.G0 = i + 16
	if bv == 0 {
		goto h
	}
	Fn1868(m, b)
	a = m.M
	goto h
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch H + -3 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	case 3:
		goto M
	}
k:
	br = Fn606(m, g, H, 1085392, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bs)
m:
	goto c
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch D + -3 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	case 3:
		goto P
	}
l:
	a6 = Fn606(m, d, D, 1085392, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a7)
n:
	if aO == 0 {
		goto h
	}
	Fn1868(m, d)
	a = m.M
	goto h
r:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 6 < uint64(q) {
		goto Q
	}
	switch base.I32_wrap_i64(q) {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	goto c
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch u {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	default:
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(u)
	v = 8
	w = h + v
	aj = m.G0
	x = 48
	e = aj - x
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1085472
	cF = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cG
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ac)%64) | base.I64_extend_i32_u(e+v)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ac)%64) | base.I64_extend_i32_u(e+16)
	ak = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	goto c
o:
	s = r ^ -2147483648
	goto p
ad:
	aw = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aw)
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	goto c
ac:
	au = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(au)
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(av)
	goto c
ab:
	as = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	goto c
aa:
	aq = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
	goto c
Z:
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ao)
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	goto c
Y:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(am)
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(an)
	goto c
X:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	goto c
W:
	aM = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aM)
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aN)
	goto c
V:
	aK = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	goto c
U:
	aI = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aI)
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	goto c
T:
	aG = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aG)
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	goto c
S:
	aE = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aF)
	goto c
R:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aC)
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aD)
	goto c
Q:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = q
	z = 8
	A = h + z
	az = m.G0
	B = 48
	f = az - B
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1085472
	cH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cI
	ad = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ad)%64) | base.I64_extend_i32_u(f+z)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ad)%64) | base.I64_extend_i32_u(f+16)
	aA = Fn1553(m, 1049406, f+32)
	a = m.M
	m.G0 = f + B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	goto c
f:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a9)
	goto n
ae:
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a8)
	goto f
af:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if (a4^25964|(a5^116))&65535 == 0 {
		goto ae
	}
	goto l
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if a1^1651335532|(a2^24932) != 0 {
		goto l
	}
	a3 = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a3)
	goto f
N:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	F = d + 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if (aS^28265|(aT^116))&65535 != 0 {
		goto ag
	}
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aU)
	goto f
O:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 1701667182 {
		E = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(E)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ != 1819242338 {
		goto l
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aR)
	goto f
ag:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if (aV^29811|(aW^114))&65535 == 0 {
		aX = 3
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aX)
		goto f
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	G = d + 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if (aY^28769|(aZ^112))&65535 != 0 {
		goto af
	}
	a0 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a0)
	goto f
g:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bu)
	goto m
ah:
	bt = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bt)
	goto g
ai:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if (bp^25964|(bq^116))&65535 == 0 {
		goto ah
	}
	goto k
M:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if bm^1651335532|(bn^24932) != 0 {
		goto k
	}
	bo = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bo)
	goto g
K:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	J = g + 2
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if (bd^28265|(be^116))&65535 != 0 {
		goto aj
	}
	bf = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bf)
	goto g
L:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba == 1701667182 {
		I = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if bb != 1819242338 {
		goto k
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bc)
	goto g
aj:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if (bg^29811|(bh^114))&65535 == 0 {
		bi = 3
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bi)
		goto g
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	K = g + 2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if (bj^28769|(bk^112))&65535 != 0 {
		goto ai
	}
	bl = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bl)
	goto g
J:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bT != 108 {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bU != 97 {
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bV != 109 {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bW != 98 {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bX != 100 {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if bY != 97 {
		goto b
	}
	bZ = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bZ)
	goto e
H:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bG + -97 {
	case 0:
		goto ak
	default:
		goto b
	case 8:
		goto al
	case 11:
		goto am
	case 18:
		goto an
	}
I:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bx + -98 {
	case 0:
	default:
		goto b
	case 12:
		goto ao
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bC != 111 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bD != 111 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bE != 108 {
		goto b
	}
	bF = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bF)
	goto e
ao:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if by != 97 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bz != 109 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bA != 101 {
		goto b
	}
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bB)
	goto e
am:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bQ != 101 {
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bR != 116 {
		goto b
	}
	bS = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bS)
	goto e
ak:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bN != 112 {
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bO != 112 {
		goto b
	}
	bP = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bP)
	goto e
an:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bK != 116 {
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bL != 114 {
		goto b
	}
	bM = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bM)
	goto e
al:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bH != 110 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bI != 116 {
		goto b
	}
	bJ = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bJ)
	goto e
G:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq != 108 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cr != 97 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cs != 109 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ct != 98 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cu != 100 {
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cv != 97 {
		goto a
	}
	cw = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cw)
	goto d
E:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch cd + -97 {
	case 0:
		goto ap
	default:
		goto a
	case 8:
		goto aq
	case 11:
		goto ar
	case 18:
		goto as
	}
F:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch b4 + -98 {
	case 0:
	default:
		goto a
	case 12:
		goto at
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b9 != 111 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ca != 111 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cb != 108 {
		goto a
	}
	cc = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cc)
	goto d
at:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b5 != 97 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if b6 != 109 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if b7 != 101 {
		goto a
	}
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b8)
	goto d
ar:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cn != 101 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if co != 116 {
		goto a
	}
	cp = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cp)
	goto d
ap:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck != 112 {
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cl != 112 {
		goto a
	}
	cm = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cm)
	goto d
as:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ch != 116 {
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ci != 114 {
		goto a
	}
	cj = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cj)
	goto d
aq:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ce != 110 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cf != 116 {
		goto a
	}
	cg = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cg)
	goto d
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z == 0 {
		goto au
	}
	aa = Z
	p = Y
av:
	Fn324(m, p)
	a = m.M
	ab = aa + -1
	if ab != 0 {
		aa = ab
		p = p + 16
		goto av
	}
au:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cE == 0 {
		goto i
	}
	k = Y
	goto j
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, X)
	a = m.M
	k = X
	goto j
z:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cC == 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = cD
	goto j
y:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cA == 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = cB
	goto j
w:
	S = o ^ -2147483648
	goto x
}
func Fn542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, q, n, f, j, E, o, b, F, G, p, r, s, t, u int32
	var H, I, g, J, K, k, L, h, N, O, P, Q, R, S, T, v int32
	var U, w, V, W, X, x, Y, Z, aa, y, ab, z, d, l, ac, i int32
	var ad, ae, af, ag, ah, ai, aj, A, e, B int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, C int64
	D = m.G0
	c = D - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(f) <= uint32(n) {
		r = n
		goto d
	}
	j = n
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q+j))))
	o = E + -9
	if 25 < uint32(o) {
		goto e
	}
	if int32(1)<<(uint(o)%32)&8388627 != 0 {
		goto g
	}
	if o != 25 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j + 1
	Fn1574(m, c+16, l1+12, l1)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F != 2 {
		goto h
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
c:
	m.G0 = c + 32
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch w + -5 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 9:
		goto p
	}
b:
	ab = m.G0
	z = 32
	d = ab - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1085564
	C = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(C)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(C)%64) | base.I64_extend_i32_u(d)
	l = Fn629(m, 1049341, d+16)
	a = m.M
	m.G0 = d + z
	ac = m.G0
	i = ac - 16
	m.G0 = i
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ad == 0 {
		goto q
	}
	A = l
r:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	B = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto c
e:
	k = Fn631(m, l1, c+31)
	a = m.M
	L = m.G0
	h = L - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N == 0 {
		goto t
	}
	v = k
u:
	m.G0 = h + 16
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	s = r + 1
	if uint32(f) < uint32(s) {
		goto v
	}
	t = s
w:
	Fn1543(m, c+8, q, f, t)
	a = m.M
	u = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
y:
	r = f
	goto d
g:
	p = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p
	if f != p {
		j = p
		goto f
	}
	goto y
v:
	t = f
	goto w
z:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	ak = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	goto z
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, h+8, O, P, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = Fn1544(m, k, R, S)
	a = m.M
	Fn1867(m, k)
	a = m.M
	v = T
	goto u
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	B = 0
	goto s
o:
	y = 8
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b+y))))
	if au^8026103265495377235|(av^2037672307) == 0 {
		e = y
		goto a
	}
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	x = b + 3
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if X^1400137031|(Y^1684366675) != 0 {
		goto A
	}
	e = 6
	goto a
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if V^1702061394|(W^116) != 0 {
		goto b
	}
	e = 5
	goto a
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	at = *(*int64)(unsafe.Add(a, uint32(b+6)))
	if base.B2i32(as^7305790164196156743|(at^8315180248921761123) == 0) == 0 {
		goto b
	}
	e = 4
	goto a
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if base.B2i32(aq^7379544171934147922|(ar^116) == 0) == 0 {
		goto b
	}
	e = 3
	goto a
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)))
	if ap != 7310575252086552133 {
		goto b
	}
	e = 2
	goto a
n:
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	ao = *(*int64)(unsafe.Add(a, uint32(b+3)))
	if base.B2i32(an^7013342070247288917|(ao^7308324465482757217) == 0) == 0 {
		goto b
	}
	e = 1
	goto a
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	am = int64(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if base.B2i32(al^7596553777019711049|(am^25978) == 0) == 0 {
		goto b
	}
	e = 0
	goto a
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if Z^1400137043|(aa^1684366675) != 0 {
		goto b
	}
	e = 7
	goto a
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, i+8, ae, af, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = Fn1544(m, l, ah, ai)
	a = m.M
	Fn1867(m, l)
	a = m.M
	A = aj
	goto r
}
func Fn554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, I, J, aN, K, r, aO, v, aP, L, N, aQ, O, c, aR int32
	var w, aS, P, Q, aT, R, d, aU, aV, S, T, aW, U, e, aX, x int32
	var aY, V, W, aZ, X, f, a0, y, a1, Y, Z, a2, aa, g, a3, z int32
	var a4, ab, ac, a5, ad, h, a6, a7, ae, af, a8, ag, i, a9, k, A int32
	var ah, ai, aj, ak, s, al, ba, bb, bc, bd, am, an, ao, ap, B, aq int32
	var be, p, ar, bf, bg, j, C, as, at, au, av, t, aw, bh, bi, bj int32
	var bk, ax, ay, az, aA, D, aB, bl, q, aC, aD, E, bm, l, aE, n int32
	var u, F, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, aF, bx, by, aG, G, bz, bA, aH, bB, bC, aI, bD, bE, aJ int64
	var bF, bG, aK, H, bH, bI, aL, o int64
	aM = m.G0
	b = aM - 80
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I < 0 {
		goto i
	}
	J = 21
j:
	switch J + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	default:
	}
	aN = m.G0
	K = 16
	r = aN - K
	m.G0 = r
	Fn628(m, r, l1)
	a = m.M
	aO = Fn1556(m, r, b+79, 1082936)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = r + K
	ar = aO
s:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
b:
	m.G0 = b + 80
	return
a:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < 0 {
		goto t
	}
	as = 21
u:
	switch as {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
	case 12:
		goto v
	case 14:
		goto w
	case 17, 19:
		goto x
	case 20:
		goto y
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au == 0 {
		goto z
	}
	av = au
	t = at
A:
	Fn324(m, t)
	a = m.M
	Fn324(m, t+16)
	a = m.M
	aw = av + -1
	if aw != 0 {
		av = aw
		t = t + 32
		goto A
	}
z:
	if C == 0 {
		goto d
	}
	q = at
f:
	Fn1867(m, q)
	a = m.M
d:
	switch j & 255 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	o = base.I64_extend_i32_u(int32(9)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o | base.I64_extend_i32_u(int32(1086636))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o | base.I64_extend_i32_u(int32(1086635))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o | base.I64_extend_i32_u(int32(1086634))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o | base.I64_extend_i32_u(int32(1086633))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o | base.I64_extend_i32_u(int32(1086632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(int32(1063164))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+15)
	aC = 1050163
	aD = 16
	E = b + aD
	bm = m.G0
	l = bm - aD
	m.G0 = l
	aE = 1
	if E&aE == 0 {
		goto H
	}
	n = int32(uint32(E) >> 1)
	if n == 0 {
		F = aE
		goto h
	}
	u = Fn1864(m, n)
	a = m.M
	if u == 0 {
		goto I
	}
	if n == 0 {
		F = u
		goto h
	}
	base.MemoryCopy(m, u, aC, n)
	F = u
h:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
J:
	bn = Fn1554(m, l+4)
	a = m.M
	m.G0 = l + 16
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	goto b
K:
	j = base.I32_wrap_i64(H)
	goto a
k:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	j = bg
	goto a
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A < 0 {
		goto L
	}
	ah = 21
M:
	switch ah {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto N
	case 14:
		goto O
	case 17, 19:
		goto P
	case 20:
		goto Q
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj == 0 {
		goto R
	}
	ak = aj
	s = ai
S:
	Fn324(m, s)
	a = m.M
	Fn324(m, s+16)
	a = m.M
	al = ak + -1
	if al != 0 {
		ak = al
		s = s + 32
		goto S
	}
R:
	if A == 0 {
		goto e
	}
	p = ai
g:
	Fn1867(m, p)
	a = m.M
e:
	ar = k
	goto s
r:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(H) < 256 {
		goto K
	}
	a7 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	ae = 16
	af = b + ae
	a8 = m.G0
	ag = 48
	i = a8 - ag
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1082936
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 79
	bH = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI
	aL = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aL)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aL)%64) | base.I64_extend_i32_u(i+ae)
	a9 = Fn1553(m, 1049406, i+32)
	a = m.M
	m.G0 = i + ag
	k = a9
	goto c
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(z) < 256 {
		j = z
		goto a
	}
	a4 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(z)
	ab = 16
	ac = b + ab
	a5 = m.G0
	ad = 48
	h = a5 - ad
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1082936
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 79
	bF = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bG
	aK = 32
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aK)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aK)%64) | base.I64_extend_i32_u(h+ab)
	a6 = Fn1553(m, 1049406, h+32)
	a = m.M
	m.G0 = h + ad
	k = a6
	goto c
p:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(y) < 256 {
		j = y
		goto a
	}
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend16_s(base.I64_extend_i32_u(y))
	Y = 16
	Z = b + Y
	a2 = m.G0
	aa = 48
	g = a2 - aa
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1082936
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 79
	bD = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bE
	aJ = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aJ)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aJ)%64) | base.I64_extend_i32_u(g+Y)
	a3 = Fn1553(m, 1049406, g+32)
	a = m.M
	m.G0 = g + aa
	k = a3
	goto c
o:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	if -1 < x {
		j = x
		goto a
	}
	aY = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(x)
	V = 16
	W = b + V
	aZ = m.G0
	X = 48
	f = aZ - X
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1082936
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 79
	bB = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bC
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aI)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aI)%64) | base.I64_extend_i32_u(f+V)
	a0 = Fn1553(m, 1049406, f+32)
	a = m.M
	m.G0 = f + X
	k = a0
	goto c
n:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(G) < 256 {
		goto T
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	S = 16
	T = b + S
	aW = m.G0
	U = 48
	e = aW - U
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1082936
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 79
	bz = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bA
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aH)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aH)%64) | base.I64_extend_i32_u(e+S)
	aX = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + U
	k = aX
	goto c
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(w) < 256 {
		j = w
		goto a
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(w)
	P = 16
	Q = b + P
	aT = m.G0
	R = 48
	d = aT - R
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1082936
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aG)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aG)%64) | base.I64_extend_i32_u(d+P)
	aU = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + R
	k = aU
	goto c
l:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(v) < 256 {
		j = v
		goto a
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(v)
	L = 16
	N = b + L
	aQ = m.G0
	O = 48
	c = aQ - O
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1082936
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	bv = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bw
	aF = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aF)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aF)%64) | base.I64_extend_i32_u(c+L)
	aR = Fn1553(m, 1049406, c+32)
	a = m.M
	m.G0 = c + O
	k = aR
	goto c
i:
	J = I ^ -2147483648
	goto j
T:
	j = base.I32_wrap_i64(G)
	goto a
Q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao == 0 {
		goto U
	}
	ap = ao
	B = an
V:
	Fn324(m, B)
	a = m.M
	aq = ap + -1
	if aq != 0 {
		ap = aq
		B = B + 16
		goto V
	}
U:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if be == 0 {
		goto e
	}
	p = an
	goto g
P:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, am)
	a = m.M
	p = am
	goto g
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bc == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = bd
	goto g
N:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ba == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = bb
	goto g
L:
	ah = A ^ -2147483648
	goto M
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if az == 0 {
		goto W
	}
	aA = az
	D = ay
X:
	Fn324(m, D)
	a = m.M
	aB = aA + -1
	if aB != 0 {
		aA = aB
		D = D + 16
		goto X
	}
W:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bl == 0 {
		goto d
	}
	q = ay
	goto f
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, ax)
	a = m.M
	q = ax
	goto f
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bj == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = bk
	goto f
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bh == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = bi
	goto f
t:
	as = C ^ -2147483648
	goto u
G:
	bu = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bu)
	goto b
F:
	bt = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bt)
	goto b
E:
	bs = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bs)
	goto b
D:
	br = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(br)
	goto b
C:
	bq = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bq)
	goto b
B:
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bp)
	goto b
I:
	Fn27(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn38(m, l+4, aC, E)
	a = m.M
	goto J
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, d, aj, e, ak, f, b, al, g int32
	var h int64
	i = m.G0
	c = i - 16
	m.G0 = c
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
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = 8
	ak = m.G0
	f = 32
	b = ak - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1085236
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(h)%64) | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(h)%64) | base.I64_extend_i32_u(b)
	al = Fn629(m, 1049341, b+16)
	a = m.M
	m.G0 = b + f
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	if !(ai < g) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Z != 105 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aa != 110 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ab != 115 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ac != 116 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ad != 97 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ae != 110 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if af != 99 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ag != 101 {
		goto a
	}
	ah = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	goto b
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T != 99 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 111 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if V != 110 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if W != 115 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if X != 116 {
		goto a
	}
	Y = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Y)
	goto b
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 116 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L != 121 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if N != 112 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if O != 101 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if P != 100 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if Q != 101 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if R != 102 {
		goto a
	}
	S = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(S)
	goto b
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch r + -97 {
	case 0:
		goto h
	default:
		goto a
	case 4:
		goto i
	case 8:
		goto j
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch j + -100 {
	case 0:
		goto k
	default:
		goto a
	case 18:
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if o != 97 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if p != 114 {
		goto a
	}
	q = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	goto b
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if k != 101 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if l != 102 {
		goto a
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if E != 120 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if F != 112 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if G != 111 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if H != 114 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if I != 116 {
		goto a
	}
	J = 1792
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(J)
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if y != 109 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if z != 112 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if B != 114 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if C != 116 {
		goto a
	}
	D = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
	goto b
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if s != 115 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if t != 115 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if u != 117 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if v != 109 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if w != 101 {
		goto a
	}
	x = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	goto b
}
func Fn630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, h, u, v, ak, w, o, al, am, x, an, y, z, ao, A, d int32
	var ap, aq, B, ar, as, at, au, av, C, D, aw, E, e, ax, ay, F int32
	var az, aA, aB, aC, i, aD, G, aE, H, aF, I, aG, aH, aI, aJ, J int32
	var f, aK, aL, q, l, K, aM, L, aN, N, aO, aP, aQ, aR, aS, O int32
	var g, aT, aU, aV, aW, aX, b, P, aY, j, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, Q, bm, bn, R, c, S, bo, k, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var T, bM, bN, U, r, V, W, X, Y, p, Z, bO, bP, bQ, bR, aa int32
	var ab, ac, ad, s, ae, bS, n int32
	var bT, bU, af, t, bV, bW, ag, bX, ah, bY, ai int64
	aj = m.G0
	h = aj - 32
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < 0 {
		goto m
	}
	v = 21
n:
	switch v + -1 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	}
	ak = m.G0
	w = 16
	o = ak - w
	m.G0 = o
	Fn628(m, o, l1)
	a = m.M
	al = Fn1556(m, o, h+31, 1087192)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = o + w
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
d:
	m.G0 = h + 32
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < 0 {
		goto u
	}
	V = 21
v:
	switch V {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto w
	case 14:
		goto x
	case 17, 19:
		goto y
	case 20:
		goto z
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto A
	}
	Y = X
	p = W
B:
	Fn324(m, p)
	a = m.M
	Fn324(m, p+16)
	a = m.M
	Z = Y + -1
	if Z != 0 {
		Y = Z
		p = p + 32
		goto B
	}
A:
	if r == 0 {
		goto e
	}
	n = W
f:
	Fn1867(m, n)
	a = m.M
e:
	goto d
t:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = m.G0
	k = bo - 16
	m.G0 = k
	switch S + -6 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
a:
	Fn31(m, k+4, c, S)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = Fn606(m, T, bM, 1085156, 3)
	a = m.M
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bN
	if bL < U {
		goto g
	}
	Fn1867(m, T)
	a = m.M
g:
	m.G0 = k + 16
	goto c
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = m.G0
	j = aY - 16
	m.G0 = j
	switch P + -6 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
b:
	Fn31(m, j+4, b, P)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = Fn606(m, Q, bm, 1085156, 3)
	a = m.M
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	if bl < R {
		goto h
	}
	Fn1867(m, Q)
	a = m.M
h:
	m.G0 = j + 16
	if aX == 0 {
		goto d
	}
	Fn1868(m, b)
	a = m.M
	goto d
r:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K + -6 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
i:
	aS = m.G0
	O = 32
	g = aS - O
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1085156
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(ai)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(ai)%64) | base.I64_extend_i32_u(g)
	aT = Fn629(m, 1049341, g+16)
	a = m.M
	m.G0 = g + O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aU)
	goto c
q:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch G + -6 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	}
j:
	aJ = m.G0
	J = 32
	f = aJ - J
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1085156
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(ah)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(ah)%64) | base.I64_extend_i32_u(f)
	aK = Fn629(m, 1049341, f+16)
	a = m.M
	m.G0 = f + J
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	q = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	if aD == 0 {
		goto d
	}
	Fn1868(m, i)
	a = m.M
	goto d
p:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint64(t) {
		goto K
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1:
		goto L
	case 2:
		goto M
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	goto c
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch x {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(x)
	y = 8
	z = h + y
	ao = m.G0
	A = 48
	d = ao - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1085204
	bT = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	af = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(af)%64) | base.I64_extend_i32_u(d+y)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(af)%64) | base.I64_extend_i32_u(d+16)
	ap = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aq)
	goto c
m:
	v = u ^ -2147483648
	goto n
P:
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(at)
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(au)
	goto c
O:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ar)
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	goto c
N:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto c
M:
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aB)
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	goto c
L:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(az)
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	goto c
K:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = t
	C = 8
	D = h + C
	aw = m.G0
	E = 48
	e = aw - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1085204
	bV = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bW
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ag)%64) | base.I64_extend_i32_u(e+C)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ag)%64) | base.I64_extend_i32_u(e+16)
	ax = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ay)
	goto c
l:
	q = 0
	goto k
Q:
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aL)
	goto l
R:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aH^1869641829|(aI^29810) == 0 {
		goto Q
	}
	goto j
J:
	bX = *(*int64)(unsafe.Add(a, uint32(i)))
	if bX != 7305804385369681513 {
		goto j
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aG)
	goto l
I:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	H = i + 4
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aE^1869639017|(aF^29810) != 0 {
		goto R
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
	q = I
	goto k
S:
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aV)
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	goto c
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aQ^1869641829|(aR^29810) == 0 {
		goto S
	}
	goto i
H:
	bY = *(*int64)(unsafe.Add(a, uint32(l)))
	if bY != 7305804385369681513 {
		goto i
	}
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aO)
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aP)
	goto c
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	L = l + 4
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aM^1869639017|(aN^29810) != 0 {
		goto T
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	goto c
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc != 105 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bd != 110 {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if be != 115 {
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bf != 116 {
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bg != 97 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if bh != 110 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if bi != 99 {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if bj != 101 {
		goto b
	}
	bk = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bk)
	goto h
E:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aZ + -101 {
	case 0:
	default:
		goto b
	case 4:
		goto U
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a6 != 120 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if a7 != 112 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if a8 != 111 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a9 != 114 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ba != 116 {
		goto b
	}
	bb = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bb)
	goto h
U:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a0 != 109 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if a1 != 112 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if a2 != 111 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a3 != 114 {
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a4 != 116 {
		goto b
	}
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a5)
	goto h
D:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bC != 105 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bD != 110 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bE != 115 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bF != 116 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bG != 97 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bH != 110 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bI != 99 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bJ != 101 {
		goto a
	}
	bK = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bK)
	goto g
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bp + -101 {
	case 0:
	default:
		goto a
	case 4:
		goto V
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw != 120 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bx != 112 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if by != 111 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bz != 114 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bA != 116 {
		goto a
	}
	bB = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bB)
	goto g
V:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bq != 109 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if br != 112 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bs != 111 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bt != 114 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bu != 116 {
		goto a
	}
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bv)
	goto g
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		goto W
	}
	ad = ac
	s = ab
X:
	Fn324(m, s)
	a = m.M
	ae = ad + -1
	if ae != 0 {
		ad = ae
		s = s + 16
		goto X
	}
W:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bS == 0 {
		goto e
	}
	n = ab
	goto f
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, aa)
	a = m.M
	n = aa
	goto f
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bQ == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bR
	goto f
w:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bO == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bP
	goto f
u:
	V = r ^ -2147483648
	goto v
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, A, ac, ad, c, ae, B, C, p, D, E, q, af, F int32
	var G, H, ag, ah, I, ai, J, r, aj, K, s, t, L, N, g, ak int32
	var al, am, O, P, d, an, j, u, ao, Q, ap, aq, ar, as, at, au int32
	var av, R, S, aw, T, ax, ay, h, az, v, aA, k, aB, i, w, U int32
	var aC, V, x, W, aD, aE, aF, aG, X, aH, y, z, aI, Y, l, n int32
	var aJ, e, aK, aL, f, aM, o int32
	var aN, Z int64
	aa = m.G0
	b = aa - 32
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, b+16, ab+(ac+-1)&-8+8, l2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae != 1 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == 0 {
		goto h
	}
	p = B
	D = C
i:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E&7 != 0 {
		goto c
	}
	q = E + -8
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	F = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if F != 0 {
		goto c
	}
	Fn244(m, b+28)
	a = m.M
c:
	G = D + -1
	if G != 0 {
		p = p + 4
		D = G
		goto i
	}
h:
	H = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag != 0 {
		goto j
	}
	l = c
	n = H
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 32
	return
k:
	aM = m.G0
	o = aM - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(o+15)
	Fn92(m, 1050220, o, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aL = m.G0
	f = aL - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	Z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Z | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Z | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G0
	e = aJ - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1094992
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if c&7 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 8 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = J << 2
	s = aj
	t = I
	L = -1
n:
	N = L + 1
	if r == N {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ak != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = 16
	P = g + O
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	an = m.G0
	j = an - O
	m.G0 = j
	if am != 0 {
		goto o
	}
	if d&7 != 0 {
		goto b
	}
	u = d + -8
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	if Q != 0 {
		goto b
	}
	Fn244(m, j+12)
	a = m.M
b:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = al
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av + 1
	R = K + -4
	if R != 0 {
		K = R
		s = s + 4
		t = t + 4
		L = N
		goto n
	}
m:
	if ai != 0 {
		Fn1868(m, I)
		a = m.M
	}
	S = 8
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, b+S, aw+(ax+-1)&-8+S, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != 1 {
		y = 0
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if v != aA {
		goto f
	}
	k = h + 24
	aB = m.G0
	i = aB - 16
	m.G0 = i
	w = 4
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = U << 1
	if uint32(w) < uint32(V) {
		goto p
	}
	x = w
q:
	W = 8
	Fn433(m, i+w, U, aC, x, W, W)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aD != 1 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, aE, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1868(m, B)
	a = m.M
	l = c
	n = H
	goto a
o:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1867(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn1867(m, as)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if at == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Fn1867(m, au)
	a = m.M
u:
	Fn1867(m, d)
	a = m.M
	goto b
e:
	z = c + -8
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if Y != 0 {
		l = h
		n = y
		goto a
	}
	Fn244(m, b+28)
	a = m.M
	l = h
	n = y
	goto a
f:
	X = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v + X
	aH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(aH+v<<3))) = aN
	y = X
	goto e
p:
	x = V
	goto q
r:
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aG
	m.G0 = i + 16
	goto f
}
func Fn693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, b, n, T, U, t, u, d, V, W, v, aB, aC, w, x, h int32
	var y, z, A, X, Y, B, Z, aa, C, ab, ac, ad, aD, ae, aE, af int32
	var D, E, e, ag, ah, o, i, p, aF, j, F, ai, f, aG, aH, aI int32
	var G, aj, ak, H, I, J, aJ, aK, aL, c, aM, k, q, aN, l, K int32
	var al, g, aO, aP, aQ, L, am, an, N, O, P, aR, aS, ao, aT, Q int32
	var ap, aU, r, aq, R, aV, ar, as, at, au, av int32
	var aW, S, aX, aw, ax, s, ay, az, aY int64
	aA = m.G0
	b = aA - 144
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n != 0 {
		goto l
	}
	T = 0
	af = 1082680
	D = T
	E = T
m:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto n
	}
	ag = E + D
	ah = 15790320
	if uint32(ag) < uint32(ah) {
		goto o
	}
	o = ah
p:
	if uint32(o) <= uint32(e) {
		goto b
	}
	i = 8
	p = b + i
	aF = m.G0
	j = aF - 16
	m.G0 = j
	F = 1
	ai = 4
	ay = base.I64_extend_i32_u(int32(136)) * base.I64_extend_i32_u(o)
	if base.I32_wrap_i64(int64(uint64(ay)>>32)) == 0 {
		goto q
	}
	H = 0
	I = F
	J = ai
c:
	*(*int32)(unsafe.Add(a, uint32(p+J))) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	m.G0 = j + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ == 1 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = aK
	ap = o
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = 0
	aq = e
s:
	R = aU + r
	aV = *(*int32)(unsafe.Add(a, uint32(R+128)))
	aY = *(*int64)(unsafe.Add(a, uint32(R+120)))
	ar = b + 8
	Fn788(m, ar, R)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	as = 136
	base.MemoryCopy(m, Q+r, ar, as)
	at = aq + -1
	if at != 0 {
		r = r + as
		aq = at
		goto s
	}
	au = Q
	av = ap
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 144
	return
b:
	k = 8
	q = b + k
	aN = m.G0
	l = aN - 16
	m.G0 = l
	K = 1
	al = 4
	az = base.I64_extend_i32_u(int32(136)) * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(az)>>32)) == 0 {
		goto u
	}
	N = 0
	O = K
	P = al
d:
	*(*int32)(unsafe.Add(a, uint32(q+P))) = N
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	m.G0 = l + 16
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aR != 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = aS
	ap = e
	goto r
n:
	au = 8
	av = 0
	goto t
e:
	Fn1632(m, d, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aL = m.G0
	c = aL - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1076528
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1076556
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	U = n + 1
	if 1073741822 < uint32(U) {
		goto a
	}
	t = (U<<2 + 4) & -8
	u = n + 9
	d = t + u
	if uint32(d) < uint32(t) {
		goto a
	}
	if 2147483640 < uint32(d) {
		goto a
	}
	if 7 < uint32(d) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		W = 28
		goto f
	}
	if uint32(d) <= 4294967224 {
		goto x
	}
	v = 48
g:
	if v != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = aB
y:
	if w == 0 {
		goto e
	}
	x = w + t
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		goto z
	}
	base.MemoryCopy(m, x, h, u)
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y == 0 {
		goto A
	}
	aW = *(*int64)(unsafe.Add(a, uint32(h)))
	z = h
	A = h + 8
	X = y
	S = (aW ^ -1) & -9187201950435737472
B:
	if S != 0 {
		C = z
		ab = A
		s = S
		goto C
	}
	Y = z
	B = A
D:
	Z = B + 8
	aa = Y + -32
	aX = *(*int64)(unsafe.Add(a, uint32(B)))
	aw = -9187201950435737472
	ax = aX & aw
	if ax == aw {
		Y = aa
		B = Z
		goto D
	}
	C = aa
	ab = Z
	s = ax ^ -9187201950435737472
C:
	ac = C - int32(uint32(base.I32_wrap_i64(base.I64_ctz(s)))>>1)&60
	ad = -4
	aD = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	*(*int32)(unsafe.Add(a, uint32(x+(ac-h)+ad))) = aD
	ae = X + -1
	if ae != 0 {
		z = C
		A = ab
		X = ae
		S = (s + -1) & s
		goto B
	}
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = x
	D = y
	E = aE
	goto m
w:
	aC = Fn1865(m, d)
	a = m.M
	w = aC
	goto y
f:
	v = W
	goto g
E:
	if V != 0 {
		goto F
	}
	v = 48
	goto g
x:
	V = Fn1873(m, 16, d)
	a = m.M
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = V
	W = 0
	goto f
o:
	o = ag
	goto p
q:
	f = base.I32_wrap_i64(ay)
	if !(uint32(f) <= 2147483640) {
		H = 0
		I = F
		J = ai
		goto c
	}
	if f != 0 {
		goto G
	}
	aj = i
H:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aj
	ak = 0
I:
	H = f
	I = ak
	J = 8
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	ak = F
	goto I
i:
	if G != 0 {
		aj = G
		goto H
	}
	goto h
G:
	if uint32(i) <= uint32(f) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aG = Fn1872(m, j+12, i, f)
	a = m.M
	if aG != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = aH
	goto i
J:
	aI = Fn1864(m, f)
	a = m.M
	G = aI
	goto i
u:
	g = base.I32_wrap_i64(az)
	if !(uint32(g) <= 2147483640) {
		N = 0
		O = K
		P = al
		goto d
	}
	if g != 0 {
		goto K
	}
	am = k
L:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	an = 0
M:
	N = g
	O = an
	P = 8
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	an = K
	goto M
k:
	if L != 0 {
		am = L
		goto L
	}
	goto j
K:
	if uint32(k) <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aO = Fn1872(m, l+12, k, g)
	a = m.M
	if aO != 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	L = aP
	goto k
N:
	aQ = Fn1864(m, g)
	a = m.M
	L = aQ
	goto k
v:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto O
	}
	Fn34(m, ao, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, aj, b, o, f, F, g, p, h, G, H, I, q, ak, J, r int32
	var s, i, t, K, L, u, N, al, O, am, P, Q, v, R, w, S int32
	var an, T, ao, U, ap, j, aq, d, x, V, ar, W, y, as, at, au int32
	var av, aw, z, X, Y, A, Z, ax, ay, aa, B, k, l, C, ab, n int32
	var az, aA, aB, ac, D, aC, ad, ae, e, aD, af, ag, aE, ah, aF, c int32
	var aG, ai int64
	E = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = o << 3
	if 536870911 < uint32(o) {
		g = E
		goto a
	}
	if 2147483644 < uint32(f) {
		g = E
		goto a
	}
	if f != 0 {
		goto f
	}
	p = 0
	h = 4
g:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == G {
		aa = p
		B = 0
		k = h
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 4
	s = l1
	i = I
	t = 0
	K = h
	L = H << 2
i:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u&7 != 0 {
		P = u
		goto j
	}
	N = u + -8
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	O = al + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	P = am
j:
	Q = base.I32_div_u_s(s, q)
	v = s - Q*q
	if uint32(J) <= uint32(v) {
		goto k
	}
	R = ak + v<<2
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if w&7 != 0 {
		U = w
		goto l
	}
	S = w + -8
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	T = an + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	U = ao
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t != ap {
		z = K
		goto e
	}
	j = b + 20
	aq = m.G0
	d = aq - 16
	m.G0 = d
	x = 4
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = V << 1
	if uint32(x) < uint32(W) {
		goto m
	}
	y = x
n:
	Fn433(m, d+x, V, ar, y, 4, 8)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as != 1 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, at, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if g == 0 {
		goto p
	}
	Fn34(m, g, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = Fn1865(m, f)
	a = m.M
	if F != 0 {
		p = o
		h = F
		goto g
	}
	g = 4
	goto a
p:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aF = m.G0
	c = aF - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	ai = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1089008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af&7 != 0 {
		goto t
	}
	ag = af + -8
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aE + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah == 0 {
		goto b
	}
t:
	Fn92(m, 1070985, 115, 1088992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = Fn1865(m, 524)
	a = m.M
	if l == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	C = Fn1865(m, 8)
	a = m.M
	if C == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967297
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if B == ab {
		goto u
	}
	n = k
v:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn405(m, b+8, b+32, az, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac&7 != 0 {
		goto c
	}
	D = ac + -8
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if ad != 0 {
		goto c
	}
	Fn244(m, b+44)
	a = m.M
c:
	ae = n + 8
	if ae != k+B<<3 {
		n = ae
		goto v
	}
u:
	if aa != 0 {
		Fn1868(m, k)
		a = m.M
	}
	e = Fn1865(m, 56)
	a = m.M
	if e == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = aG
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aD
	m.G0 = b + 48
	return e + 8
w:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = ay
	B = A
	k = ax
	goto d
e:
	X = z + r
	*(*int32)(unsafe.Add(a, uint32(X))) = U
	Y = -4
	*(*int32)(unsafe.Add(a, uint32(X+Y))) = P
	A = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	Z = L + Y
	if Z != 0 {
		r = r + 8
		s = Q
		i = i + 4
		t = A
		K = z
		L = Z
		goto i
	}
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = aw
	goto e
m:
	y = W
	goto n
o:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = av
	m.G0 = d + 16
	goto x
}
func Fn747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var be, l, n, o, bf, bg, C, bh, bi, u, D, ai, bj, bk, bl, E int32
	var F, G, aj, ak, bm, H, al, I, am, b, bn, bo, f, J, K, bp int32
	var L, an, bq, p, br, bs, ao, bt, N, bu, ap, aq, ar, O, bv, as int32
	var P, Q, R, bw, at, v, q, k, bx, by, bz, S, au, bA, av, w int32
	var bB, aw, ax, bC, ay, g, az, T, h, aA, U, aB, aC, bD, aD, aE int32
	var bE, aF, aG, aH, bF, aI, aJ, bG, aK, aL, bH, aM, bI, x, i, aN int32
	var V, W, aO, aP, X, bJ, aQ, aR, bK, aS, aT, bL, aU, bM, y, j int32
	var aV, Y, Z, aW, aX, aa, bN, aY, aZ, bO, a0, bP, ab, bQ, bR, bS int32
	var r, bT, d, c, bU, bV, s, t, a1, a2, a3, ac, ad, ae, a4, bW int32
	var a5, a6, af, ag, bX, a7, z, a8, bY, a9, bZ, A, ba, B, ah, b0 int32
	var b1, bb, bc, bd, b2, e, b3 int32
	var b4 int64
	be = m.G0
	l = be - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n != 0 {
		goto s
	}
	bc = 0
	bd = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = l + 16
	return
u:
	b2 = m.G0
	e = b2 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1092656
	b3 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+264))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if bf != bg {
		r = n
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+264))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+268))
	if bh == bi {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	r = n
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r + -1
	bT = m.G0
	d = bT - 528
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU != 1 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bV != 1 {
		goto x
	}
	ba = c
y:
	m.G0 = d + 528
	B = ba + 8
	ah = *(*int32)(unsafe.Add(a, uint32(B)+256))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+260))
	if ah == b0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B+ah<<2)))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(B)+256)) = ah + bb
	bc = bb
	bd = b1
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)+8))
	switch D - base.B2i32(D != 0) {
	default:
	case 1:
		goto z
	case 2:
		goto i
	}
	if D&1 != 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = bl
j:
	if H == 0 {
		goto i
	}
	al = 8
	I = l1 + al
	am = 0
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if bn != 1 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bo != 1 {
		goto C
	}
	q = b
D:
	k = q + 8
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn757(m, l+al, k, bx, 0)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	switch bz {
	default:
	case 1:
		goto E
	case 2:
		goto F
	}
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto H
	}
	bM = m.G0
	y = bM - 16
	m.G0 = y
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+268))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+264))
	if aV == Y {
		goto I
	}
	Z = j + Y<<2 + 8
	aW = aV - Y
J:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aX&7 != 0 {
		goto k
	}
	aa = aX + -8
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	aY = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aa
	if aY != 0 {
		goto k
	}
	Fn244(m, y+12)
	a = m.M
k:
	aZ = aW + -1
	if aZ != 0 {
		Z = Z + 4
		aW = aZ
		goto J
	}
I:
	if j == -1 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a0
	if a0 != 0 {
		goto l
	}
	Fn1867(m, j)
	a = m.M
l:
	m.G0 = y + 16
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = by
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = bP
	goto a
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+264))
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+268))
	if bQ == bR {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	r = n
	goto a
z:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+268))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+264))
	H = bj - bk
	goto j
A:
	E = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+264))
	G = 2
	aj = *(*int32)(unsafe.Add(a, uint32(E)+268))
	if aj == F {
		goto L
	}
	ak = E + F<<(uint(G)%32) + aj<<(uint(G)%32) + (F^-1)<<(uint(G)%32) + 8
M:
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	H = bm
	goto j
L:
	ak = 1092152
	goto M
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	q = v
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	at = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		v = f
		goto f
	}
	Fn338(m, I)
	a = m.M
	v = f
	goto f
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	as = bv + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	if as == 0 {
		goto e
	}
	P = aq
	Q = ar
	R = O
	goto g
N:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = bu + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ap
	if ap == 0 {
		goto e
	}
	aq = an
	ar = N
	goto m
O:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	p = Fn1864(m, 20)
	a = m.M
	if p == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = b4
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bs + ao
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt + ao
	v = p
	goto f
B:
	f = Fn1864(m, 20)
	a = m.M
	if f == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch J - base.B2i32(J != 0) {
	default:
	case 1:
		goto Q
	case 2:
		P = 3
		Q = am
		R = am
		goto g
	}
	an = 1
	if J&an != 0 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = 0
	ar = bq
	goto m
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bp + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L == 0 {
		goto e
	}
	P = 2
	Q = K
	R = L
	goto g
F:
	Fn80(m, 1070412, 43, 1094028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	switch S - base.B2i32(S != 0) {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	goto G
S:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto b
	}
	bI = m.G0
	x = bI - 16
	m.G0 = x
	i = *(*int32)(unsafe.Add(a, uint32(q+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+268))
	V = *(*int32)(unsafe.Add(a, uint32(i)+264))
	if aN == V {
		goto T
	}
	W = i + V<<2 + 8
	aO = aN - V
U:
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if aP&7 != 0 {
		goto n
	}
	X = aP + -8
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	aQ = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = X
	if aQ != 0 {
		goto n
	}
	Fn244(m, x+12)
	a = m.M
n:
	aR = aO + -1
	if aR != 0 {
		W = W + 4
		aO = aR
		goto U
	}
T:
	if i == -1 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aS
	if aS != 0 {
		goto o
	}
	Fn1867(m, i)
	a = m.M
o:
	m.G0 = x + 16
	goto b
R:
	if S == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if w == -1 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aw = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aw
	if aw != 0 {
		goto c
	}
	Fn1867(m, w)
	a = m.M
c:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(q+16)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+780))
	T = *(*int32)(unsafe.Add(a, uint32(g)+776))
	if az == T {
		goto V
	}
	h = T*12 + g + 16
	aA = az - T
W:
	U = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	switch U - base.B2i32(U != 0) {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
d:
	aJ = aA + -1
	if aJ != 0 {
		h = h + 12
		aA = aJ
		goto W
	}
V:
	if g == -1 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	if aK != 0 {
		goto p
	}
	Fn1867(m, g)
	a = m.M
p:
	goto b
Y:
	aG = h + -4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto d
	}
	Fn245(m, aG)
	a = m.M
	goto d
X:
	if U == 0 {
		goto q
	}
	aB = h + -4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	bD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto q
	}
	Fn250(m, aB)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto d
	}
	Fn327(m, h)
	a = m.M
	goto d
K:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = bS
	r = n
	goto a
Z:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn34(m, 4, 272)
	a = m.M
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	ba = A
	goto y
x:
	z = Fn1864(m, 272)
	a = m.M
	if z == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 4294967297
	a8 = 8
	base.MemoryCopy(m, z+a8, c+a8, int32(264))
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + a9
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bZ + a9
	A = z
	goto h
w:
	s = Fn1864(m, 272)
	a = m.M
	if s == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	t = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(a1) <= uint32(t) {
		goto ab
	}
	a2 = t << 2
	a3 = t
	ac = d + 264 + a2
	ad = a2 + c + 8
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae&7 != 0 {
		goto ad
	}
	a4 = ae + -8
	bW = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = bW + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if a5 == 0 {
		goto r
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	a6 = 4
	af = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = af
	if a1 != af {
		a3 = af
		ac = ac + a6
		ad = ad + a6
		goto ac
	}
ab:
	ag = 264
	base.MemoryCopy(m, d, d+ag, ag)
	base.MemoryCopy(m, s+8, d, ag)
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		A = s
		goto h
	}
	Fn245(m, l1)
	a = m.M
	A = s
	goto h
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, aK, b, aL, aM, i, X, c, aN, aO, g, p, q, aP, r, Y int32
	var aQ, j, aR, aS, Z, aT, s, aU, aa, ab, ac, t, aV, ad, u, v int32
	var w, aW, ae, l, af, d, f, n, x, aX, ag, aY, o, h, ah, y int32
	var z, ai, aj, A, aZ, ak, al, a0, am, B, a1, an, ao, a2, C, D int32
	var a3, E, a4, ap, F, G, a5, aq, ar, a6, H, a7, as, at, au, I int32
	var a8, av, J, K, L, N, a9, aw, ax, ay, O, ba, az, P, Q, R int32
	var S, T, bb, U, bc, aA, k, bd, aB, be, aC, e, V, aD, bf, aE int32
	var aF, bg, aG, aH, bh, aI, bi, aJ int32
	var bj, bk, bl, bm int64
	W = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+264))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+268))
	if aL == aM {
		goto n
	}
	i = l0 + 8
	X = 0
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN != 1 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO != 1 {
		goto p
	}
	af = c
q:
	d = af + 8
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn773(m, b, d, f, l1, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto c
	}
	if l1 == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	switch x - base.B2i32(x != 0) {
	default:
	case 1:
		goto s
	case 2:
		P = l1
		Q = 3
		R = W
		goto h
	}
	ao = 1
	if x&ao != 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = a2
	ay = 0
u:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	az = ba + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	if az == 0 {
		goto a
	}
	P = ax
	Q = ay
	R = O
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	S = b + 40
	T = b + 52
	bb = m.G0
	U = bb - 16
	m.G0 = U
	if f != 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bc
	bl = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S))) = bl
w:
	m.G0 = U + 16
	Fn774(m, b+16, b+28, b+40, f)
	a = m.M
x:
	k = Fn1865(m, 20)
	a = m.M
	if k == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bm
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = be + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch V - base.B2i32(V != 0) {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	if e == -1 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	if aJ != 0 {
		goto d
	}
	Fn1867(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
c:
	m.G0 = b + 64
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aw
	if aw == 0 {
		goto a
	}
	ax = N
	ay = ao
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	C = b + 40
	D = b + 52
	a3 = m.G0
	E = a3 - 16
	m.G0 = E
	if f != 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a4
	bk = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(C))) = bk
C:
	m.G0 = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	switch F - base.B2i32(F != 0) {
	default:
	case 1:
		goto D
	case 2:
		J = l1
		K = n
		L = 3
		goto i
	}
	ar = 1
	if F&ar != 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = a6
	au = 0
F:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	av = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	if av == 0 {
		goto a
	}
	J = I
	K = at
	L = au
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	Fn774(m, b+16, b+40, b+52, f)
	a = m.M
	goto x
s:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	an = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	if an == 0 {
		goto a
	}
	P = B
	Q = 2
	R = W
	goto h
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	if ag != 0 {
		goto c
	}
	aY = m.G0
	o = aY - 16
	m.G0 = o
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+268))
	y = *(*int32)(unsafe.Add(a, uint32(h)+264))
	if ah == y {
		goto G
	}
	z = h + y<<2 + 8
	ai = ah - y
H:
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if aj&7 != 0 {
		goto j
	}
	A = aj + -8
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	if ak != 0 {
		goto j
	}
	Fn244(m, o+12)
	a = m.M
j:
	al = ai + -1
	if al != 0 {
		z = z + 4
		ai = al
		goto H
	}
G:
	if h == -1 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = am
	if am != 0 {
		goto k
	}
	Fn1867(m, h)
	a = m.M
k:
	m.G0 = o + 16
	goto c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	af = l
	goto q
g:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		l = g
		goto f
	}
	Fn338(m, i)
	a = m.M
	l = g
	goto f
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = aV + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad == 0 {
		goto e
	}
	u = ab
	v = ac
	w = t
	goto g
I:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = aU + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa == 0 {
		goto e
	}
	ab = Y
	ac = s
	goto l
J:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j = Fn1864(m, 20)
	a = m.M
	if j == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bj
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + Z
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT + Z
	l = j
	goto f
o:
	g = Fn1864(m, 20)
	a = m.M
	if g == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - base.B2i32(p != 0) {
	default:
	case 1:
		goto L
	case 2:
		u = 3
		v = X
		w = X
		goto g
	}
	Y = 1
	if p&Y != 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = 0
	ac = aQ
	goto l
L:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aP + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto e
	}
	u = 2
	v = q
	w = r
	goto g
B:
	ap = E + 4
	Fn751(m, ap, D, f+-1)
	a = m.M
	Fn814(m, C, ap)
	a = m.M
	goto C
D:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq == 0 {
		goto a
	}
	J = l1
	K = G
	L = 2
	goto i
E:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	as = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = as
	if as == 0 {
		goto a
	}
	at = H
	au = ar
	goto F
v:
	aA = U + 4
	Fn751(m, aA, T, f+-1)
	a = m.M
	Fn814(m, S, aA)
	a = m.M
	goto w
A:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto b
	}
	Fn245(m, e+12)
	a = m.M
	goto b
z:
	if V == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto m
	}
	Fn250(m, e+12)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto b
	}
	Fn327(m, e+16)
	a = m.M
	goto b
}
func Fn753(m *base.Module, l0 int32) {
	a := m.M
	var l, D, d, n, E, ao, ap, aq, o, p, q, F, G, ar, r, H int32
	var f, s, I, t, u, J, K, L, N, as, at, v, au, O, P, h int32
	var w, x, av, Q, aw, ax, g, R, y, ay, S, T, U, z, az, V int32
	var A, i, j, e, aA, W, b, B, X, aB, Y, Z, aC, aa, ab, aD int32
	var ac, aE, ad, ae, af, k, aF, ag, c, C, ah, aG, ai, aj, aH, ak int32
	var al, aI, am, aJ, an int32
	l = 0
	D = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch n - base.B2i32(n != l) {
	default:
	case 1:
		goto l
	case 2:
		goto g
	}
	if n&1 != 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = aq
h:
	if r == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		goto c
	}
	f = d
	s = H + -1
	I = l
	t = l
n:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch u - base.B2i32(u != 0) {
	default:
		J = 776
		K = 780
		L = 8
	case 1:
		goto o
	case 2:
		goto c
	}
p:
	N = *(*int32)(unsafe.Add(a, uint32(f+8+L)))
	as = *(*int32)(unsafe.Add(a, uint32(N+K)))
	at = *(*int32)(unsafe.Add(a, uint32(N+J)))
	if as-at != 1 {
		goto c
	}
	if 2 <= uint32(u) {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+16)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+780))
	O = *(*int32)(unsafe.Add(a, uint32(v)+776))
	if au == O {
		goto r
	}
	P = v + O*12
	h = P + 8
	w = *(*int32)(unsafe.Add(a, uint32(P)+8))
	switch w - base.B2i32(w != 0) {
	default:
	case 1:
		goto s
	case 2:
		A = 3
		i = I
		j = t
		goto i
	}
	if w&1 != 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = 0
	U = aw
u:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	V = az + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	if V == 0 {
		goto d
	}
	A = T
	i = U
	j = z
i:
	e = Fn1865(m, 20)
	a = m.M
	if e == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	W = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(D)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch B - base.B2i32(B != 0) {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
a:
	if b == -1 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if ad != 0 {
		goto e
	}
	Fn1867(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	ae = -1
	af = s + ae
	if af != ae {
		f = e
		s = af
		I = i
		t = j
		goto n
	}
c:
	return
g:
	k = Fn1865(m, 20)
	a = m.M
	if k == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch C - base.B2i32(C != 0) {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	if c == -1 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	if an != 0 {
		goto f
	}
	Fn1867(m, c)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	return
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(E)+268))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+264))
	r = ao - ap
	goto h
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+264))
	q = 2
	F = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if F == p {
		goto B
	}
	G = o + p<<(uint(q)%32) + F<<(uint(q)%32) + (p^-1)<<(uint(q)%32) + 8
C:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	r = ar
	goto h
B:
	G = 1092152
	goto C
d:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 264
	K = 268
	L = 4
	goto p
t:
	R = 1
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	S = ay + R
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S == 0 {
		goto d
	}
	T = R
	U = y
	goto u
r:
	Fn80(m, 1070412, 43, 1095676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ax = m.G0
	g = ax - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1093940
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 54
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1093884
	Fn1601(m, g+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = av + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q == 0 {
		goto d
	}
	A = 2
	i = x
	j = t
	goto i
x:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto a
	}
	Fn245(m, b+12)
	a = m.M
	goto a
w:
	if B == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto j
	}
	Fn250(m, b+12)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto a
	}
	Fn327(m, b+16)
	a = m.M
	goto a
y:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	am = aI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto b
	}
	Fn245(m, c+12)
	a = m.M
	goto b
z:
	if C == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto k
	}
	Fn250(m, c+12)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto b
	}
	Fn327(m, c+16)
	a = m.M
	goto b
}
func Fn770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, ck, h, cl, b, B, p, S, q, T, aD, aE, cm, aF, cn, aG int32
	var co, aH, U, cp, V, W, X, aI, aJ, aK, Y, cq, Z, aa, aL, ab int32
	var ac, C, cr, aM, j, s, ad, D, cs, aN, i, aO, t, aP, aQ, ae int32
	var u, f, ct, cu, af, cv, cw, aR, cx, cy, cz, ag, d, E, cA, aS int32
	var v, w, k, ah, aT, cB, cC, cD, cE, F, cF, aU, aV, aW, ai, aj int32
	var ak, al, aX, aY, cG, G, cH, cI, cJ, cK, cL, aZ, cM, cN, cO, a0 int32
	var cP, a1, am, cQ, a2, an, cR, a3, a4, a5, a6, a7, a8, a9, H, ba int32
	var bb, bc, e, I, cS, bd, x, y, l, ao, be, cT, cU, cV, cW, J int32
	var cX, bf, bg, bh, ap, aq, ar, as, bi, bj, cY, K, cZ, c0, c1, c2 int32
	var c3, bk, c4, c5, c6, bl, c7, bm, at, c8, bn, au, c9, bo, bp, bq int32
	var br, bs, bt, bu, L, bv, bw, bx, g, c, da, n, db, dc, dd, by int32
	var de, bz, df, bA, bB, bC, r, dg, dh, di, bD, dj, bE, bF, dk, bG int32
	var dl, N, dm, dn, do, dp, dq, bH, bI, bJ, z, dr, ds, O, bK, bL int32
	var dt, bM, P, bN, du, bO, dv, A, bP, dw, bQ, bR, dx, bS, bT, dy int32
	var bU, bV, dz, bW, bX, dA, bY, av, bZ, b0, aw, dB, b1, b2, dC, b3 int32
	var dD, Q, o, b4, ax, ay, b5, b6, az, dE, b7, b8, dF, b9, ca, cb int32
	var cc int32
	var cd, ce, aA, cf, cg, R, ch, ci, cj, aB, dG, dH, dI, dJ, dK, dL int64
	aC = 0
	ck = m.G0
	h = ck - 176
	m.G0 = h
	cl = m.G0
	b = cl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	Fn615(m, b+16, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(S) <= uint32(p) {
		C = B
		goto g
	}
	if B == 0 {
		goto r
	}
	q = p
	T = B
	aD = S
	aE = B
s:
	if aE != 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(cm) <= uint32(q) {
		ab = q
		ac = T
		goto h
	}
	aF = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aF
	W = T
	X = aD
	aI = 0
	aJ = cn + q<<2
u:
	Fn268(m, aJ, b+12)
	a = m.M
	if uint32(V) < uint32(X) {
		q = V
		T = W
		aD = X
		aE = aI
		goto s
	}
	C = W
g:
	if C == 0 {
		goto i
	}
	Fn243(m, b+16)
	a = m.M
i:
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	m.G0 = b + 80
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cr != 0 {
		goto v
	}
	aM = 1
	Fn296(m, h, l0, aM, l1, aM)
	a = m.M
v:
	j = l1 + 4
	ce = int64(uint64(cd) >> 25)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = 0
	t = s & base.I32_wrap_i64(cd)
	aP = aO
	aQ = aO
	ae = aC
w:
	aA = *(*int64)(unsafe.Add(a, uint32(i+t)))
	cf = aA ^ ce*72340172838076673
	cg = (cf ^ -1) & (cf + -72340172838076673) & -9187201950435737472
	if cg == 0 {
		goto x
	}
	R = cg
y:
	u = i + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(R)))>>3)+t)&s)*40
	f = u + -40
	switch aN {
	default:
		af = ad
	case 1:
		goto z
	case 2:
		goto A
	}
j:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cv {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u+-32)))
	ag = cw
k:
	if af != ag {
		goto D
	}
	d = h + 48
	E = 0
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cA {
	default:
	case 1:
		goto E
	case 2:
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = l1
	aW = l1 + 12
	ai = cE
G:
	a5 = aV
	a6 = E
	a7 = aW
	a8 = 0
	a9 = ai
	H = ai
	ba = E
	bb = E
	bc = E
H:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = H
	e = h + 112
	I = 0
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cS {
	default:
	case 1:
		goto I
	case 2:
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = f
	bh = u + -28
	ap = cW
K:
	bq = bg
	br = I
	bs = bh
	bt = 0
	bu = ap
	L = ap
	bv = I
	bw = I
	bx = I
L:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = br
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bw
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = L
	g = h + 48
	c = h + 112
	da = *(*int32)(unsafe.Add(a, uint32(g)+56))
	n = da
M:
	db = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(db) <= uint32(n) {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if dc != 0 {
		goto N
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(n) < uint32(dd) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = n + 1
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(dm) <= uint32(N) {
		bJ = 0
		goto P
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if dn == 0 {
		goto Q
	}
	do = Fn411(m, c, N)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bH = base.B2i32(do != 0)
	bI = dp
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI + 1
	bJ = bH
P:
	z = 0 - bJ
d:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if dr == 0 {
		goto S
	}
	Fn243(m, c)
	a = m.M
S:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if ds == 0 {
		goto T
	}
	Fn243(m, g)
	a = m.M
T:
	if z&255 == 0 {
		goto U
	}
D:
	cj = (R + -1) & R
	if base.B2i32(cj == 0) == 0 {
		R = cj
		goto y
	}
x:
	aB = aA & -9187201950435737472
	if aP == 1 {
		O = ae
		goto V
	}
	if aB == 0 {
		goto W
	}
	O = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aB)))>>3) + t) & s
V:
	if aB&(aA<<1) != 0 {
		goto X
	}
	ca = 1
	cb = O
Y:
	cc = aQ + 8
	t = (cc + t) & s
	aP = ca
	aQ = cc
	ae = cb
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab + 1
	C = ac
	goto g
r:
	aK = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(Y) <= uint32(p) {
		ab = p
		ac = aK
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = p
	aa = cq + p<<2
Z:
	Fn268(m, aa, b+12)
	a = m.M
	if S+-1 == Z {
		goto i
	}
	aL = Z + 1
	if Y != aL {
		Z = aL
		aa = aa + 4
		goto Z
	}
	ab = Y
	ac = aK
	goto h
t:
	aG = Fn411(m, b+16, q)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = co + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == 0 {
		C = U
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = aH
	W = U
	X = cp
	aI = U
	aJ = aG
	goto u
W:
	ca = 0
	cb = ae
	goto Y
a:
	m.G0 = h + 176
	return
U:
	switch aN {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	dw = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto ac
	}
	Fn245(m, j)
	a = m.M
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = dx + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto ad
	}
	Fn245(m, l1+8)
	a = m.M
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = dy + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto ae
	}
	Fn338(m, l1+12)
	a = m.M
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW != 0 {
		goto af
	}
	Fn245(m, l1+16)
	a = m.M
af:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto ag
	}
	Fn245(m, l1+20)
	a = m.M
ag:
	goto a
A:
	af = cs
	goto j
z:
	ct = *(*int32)(unsafe.Add(a, uint32(D)+268))
	cu = *(*int32)(unsafe.Add(a, uint32(D)+264))
	af = ct - cu
	goto j
C:
	cz = *(*int32)(unsafe.Add(a, uint32(u+-16)))
	ag = cz
	goto k
B:
	aR = *(*int32)(unsafe.Add(a, uint32(u+-36)))
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+268))
	cy = *(*int32)(unsafe.Add(a, uint32(aR)+264))
	ag = cx - cy
	goto k
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cH = *(*int32)(unsafe.Add(a, uint32(v)+264))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+268))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+264))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+268))
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = cL + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ == 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = cO + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = cP + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	a2 = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = a2
	if a2 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	a3 = cR + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	if a3 == 0 {
		goto b
	}
	a4 = cI - cH + (cK - cJ)
	a5 = an
	a6 = G + a4
	a7 = v
	a8 = w
	a9 = k
	H = cN
	ba = am
	bb = a4
	bc = cM
	goto H
ah:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+264))
	al = 2
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+268))
	if aX == ak {
		goto ai
	}
	aY = aj + ak<<(uint(al)%32) + aX<<(uint(al)%32) + (ak^-1)<<(uint(al)%32) + 8
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	G = cG
	goto e
E:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+268))
	aU = *(*int32)(unsafe.Add(a, uint32(F)+264))
	aV = F
	aW = F + aU<<2 + 8
	ai = cF - aU
	goto G
F:
	aS = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch ah - base.B2i32(ah != aS) {
	default:
	case 1:
		goto ak
	case 2:
		G = aS
		goto e
	}
	if ah&1 != 0 {
		goto ah
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	G = cD
	goto e
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aT)+268))
	cC = *(*int32)(unsafe.Add(a, uint32(aT)+264))
	G = cB - cC
	goto e
ai:
	aY = 1092152
	goto aj
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+264))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+268))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+264))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+268))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk == 0 {
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl == 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	bn = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bn
	if bn == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	bo = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bo
	if bo == 0 {
		goto c
	}
	bp = c0 - cZ + (c2 - c1)
	bq = au
	br = K + bp
	bs = x
	bt = y
	bu = l
	L = c5
	bv = at
	bw = bp
	bx = c4
	goto L
al:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+264))
	as = 2
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+268))
	if bi == ar {
		goto am
	}
	bj = aq + ar<<(uint(as)%32) + bi<<(uint(as)%32) + (ar^-1)<<(uint(as)%32) + 8
an:
	cY = *(*int32)(unsafe.Add(a, uint32(bj)))
	K = cY
	goto f
I:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(J)+268))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+264))
	bg = J
	bh = J + bf<<2 + 8
	ap = cX - bf
	goto K
J:
	bd = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	switch ao - base.B2i32(ao != bd) {
	default:
	case 1:
		goto ao
	case 2:
		K = bd
		goto f
	}
	if ao&1 != 0 {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = cV
	goto f
ao:
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(be)+268))
	cU = *(*int32)(unsafe.Add(a, uint32(be)+264))
	K = cT - cU
	goto f
am:
	bj = 1092152
	goto an
ap:
	z = 254
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(r) < uint32(dg) {
		goto aq
	}
	z = 1
	goto d
N:
	bz = Fn411(m, g, n)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bA = df + 1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bA
	if bz == 0 {
		goto l
	}
	bB = bA
	bC = bz
	goto m
O:
	by = n + 1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = by
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = by
	bC = de + n<<2
	goto m
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if dh != 0 {
		goto ar
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(r) < uint32(di) {
		goto as
	}
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r + bD
	z = bD
	goto d
n:
	dl = Fn269(m, bC, bG)
	a = m.M
	if dl != 0 {
		n = bB
		goto M
	}
	goto ap
ar:
	bE = Fn411(m, c, r)
	a = m.M
	bF = 1
	dk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dk + bF
	if bE == 0 {
		z = bF
		goto d
	}
	bG = bE
	goto n
as:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r + 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = dj + r<<2
	goto n
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = base.B2i32(uint32(N) < uint32(dq))
	bI = N
	goto R
X:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(i+O))))
	if bK < 0 {
		bM = bK
		P = O
		goto at
	}
	dG = *(*int64)(unsafe.Add(a, uint32(i)))
	bL = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dG&-9187201950435737472))) >> 3)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i+bL))))
	bM = dt
	P = bL
at:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(l1)))
	bN = base.I32_wrap_i64(ce)
	*(*uint8)(unsafe.Add(a, uint32(i+P))) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(i+(P+-8)&s+8))) = uint8(bN)
	du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = du - bM&bO
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dv + bO
	A = i + (0-P)*40 + -40
	*(*int64)(unsafe.Add(a, uint32(A))) = dL
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dJ
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dI
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = dH
	goto a
ab:
	dC = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = dC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto a
	}
	dD = m.G0
	Q = dD - 16
	m.G0 = Q
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+268))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+264))
	if b4 == ax {
		goto au
	}
	ay = o + ax<<2 + 8
	b5 = b4 - ax
av:
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if b6&7 != 0 {
		goto o
	}
	az = b6 + -8
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	b7 = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b7
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = az
	if b7 != 0 {
		goto o
	}
	Fn244(m, Q+12)
	a = m.M
o:
	b8 = b5 + -1
	if b8 != 0 {
		ay = ay + 4
		b5 = b8
		goto av
	}
au:
	if o == -1 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b9 = dF + -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b9
	if b9 != 0 {
		goto p
	}
	Fn1867(m, o)
	a = m.M
p:
	m.G0 = Q + 16
	goto a
aa:
	if ad == 0 {
		goto a
	}
	av = l1 + 12
	bZ = ad
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b0&7 != 0 {
		goto q
	}
	aw = b0 + -8
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	b1 = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = aw
	if b1 != 0 {
		goto q
	}
	Fn244(m, h+112)
	a = m.M
q:
	b2 = bZ + -1
	if b2 != 0 {
		av = av + 4
		bZ = b2
		goto aw
	}
	goto a
	goto a
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var ai, b, F, G, j, c, H, aj, ak, I, J, p, d, k, l, al int32
	var w, K, am, an, e, ao, q, n, ap, x, y, L, aq, r, N, O int32
	var ar, z, as, A, at, P, au, Q, av, aw, f, ax, s, g, B, R int32
	var C, S, o, T, U, D, t, V, W, X, Y, Z, ay, az, h, aA int32
	var aa, aB, aC, i, aD, ab int32
	var aE, aF, aG, aH int64
	var ac, ad, u, ae, E, af, ag, v, ah float64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = G + F
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(c) <= uint32(j) {
		p = F
		d = j
		goto c
	}
	H = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+j))))
	switch ak + -43 {
	case 0:
		I = H
		goto d
	default:
		p = H
		d = j
	case 2:
		goto i
	}
c:
	if uint32(c) <= uint32(d) {
		goto j
	}
	k = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	w = (al + -48) & 255
	if uint32(w) < 10 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	Fn1543(m, b+16, l, c, k)
	a = m.M
	K = b + 36
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto l
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = G + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J
	p = I
	d = J
	goto c
i:
	I = 0
	goto d
a:
	m.G0 = b + 48
	return
b:
	if p != 0 {
		goto m
	}
	B = l4 - g
	if base.B2i32(l4 < g)^base.B2i32(B < 0) != 0 {
		goto n
	}
	R = B
o:
	o = R
p:
	ad = base.F64_convert_i64_u(l3)
	T = o >> 31
	U = o ^ T - T
	if uint32(U) < 309 {
		X = o
		Y = U
		E = ad
		goto q
	}
	D = o
	u = ad
r:
	if base.F64_eq(u, float64(0)) != 0 {
		v = u
		goto e
	}
	if -1 < D {
		goto s
	}
	ae = base.F64_div(u, float64(1e+308))
	t = D + 308
	V = t >> 31
	W = t ^ V - V
	if 309 <= uint32(W) {
		D = t
		u = ae
		goto r
	}
	X = t
	Y = W
	E = ae
q:
	af = *(*float64)(unsafe.Add(a, uint32(Y<<3)+uint32(_consts[40])))
	if -1 < X {
		goto t
	}
	v = base.F64_div(E, af)
e:
	if l2 != 0 {
		goto u
	}
	ah = base.F64_neg(v)
v:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ab = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1543(m, b+24, au, c, d)
	a = m.M
	Q = b + 36
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(c) <= uint32(k) {
		s = k
		g = w
		goto b
	}
	q = k
	n = w
y:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l+q))))
	x = (ap + -48) & 255
	if 10 <= uint32(x) {
		s = q
		g = n
		goto b
	}
	y = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y
	if n <= 214748363 {
		goto z
	}
	if n != 214748364 {
		goto f
	}
	if 7 < uint32(x) {
		goto f
	}
z:
	L = n*10 + x
	if c != y {
		q = y
		n = L
		goto y
	}
	s = c
	g = L
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	ao = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	aE = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	goto A
f:
	aq = m.G0
	r = aq - 16
	m.G0 = r
	if l3 == 0 {
		goto B
	}
	if p != 0 {
		goto C
	}
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(O) <= uint32(N) {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = N
D:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+z))))
	if 10 <= uint32((as+-48)&255) {
		goto g
	}
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	if O != A {
		z = A
		goto D
	}
g:
	if l2 != 0 {
		goto E
	}
	ac = math.Float64frombits(uint64(0x8000000000000000))
F:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ac
	P = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = r + 16
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 14
	at = Fn1559(m, l1, r+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	P = 1
	goto G
E:
	ac = float64(0)
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	aF = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aF
	goto H
m:
	C = l4 + g
	if base.B2i32(g < 0)^base.B2i32(C < l4) != 0 {
		goto I
	}
	S = C
J:
	o = S
	goto p
n:
	R = B>>31 ^ -2147483648
	goto o
I:
	S = C>>31 ^ -2147483648
	goto J
h:
	ab = 1
	goto w
t:
	ag = base.F64_mul(E, af)
	if base.F64_ne(base.F64_abs(ag), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v = ag
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 14
	Fn1543(m, b, l, c, s)
	a = m.M
	aa = b + 36
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto K
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 14
	Fn1543(m, b+8, l, c, s)
	a = m.M
	Z = b + 36
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto L
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA
	aG = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aG
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aD
	aH = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aH
	goto N
u:
	ah = v
	goto v
}
func Fn791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, c, K, w, x, L, N, O, P, y, z, Q, aD, R, S, T int32
	var A, aE, d, U, V, g, j, W, n, o, X, Y, B, Z, k, p int32
	var q, aa, ab, C, h, ac, ad, ae, af, ag, ah, aF, aG, aH, l, ai int32
	var e, D, aj, r, ak, E, b, i, f, s, F, G, al, H, am, an int32
	var ao, ap, aI, aq, t, ar, I, aJ, as, aK, at, aL, au, av, aM int32
	var u, J, aw, ax, v, aN, ay, aO, aP, az, aQ, aA, aB, aR int64
	aC = m.G0
	c = aC - 32
	m.G0 = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = 656542357
	w = (base.I32_rotl(base.I32_wrap_i64(u)*K, int32(5)) ^ base.I32_wrap_i64(int64(uint64(u)>>32))) * K
	x = int32(uint32(w) >> 25)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	O = 0
	P = w
g:
	y = P & N
	J = *(*int64)(unsafe.Add(a, uint32(L+y)))
	aw = J ^ base.I64_extend_i32_u(x)*72340172838076673
	ax = (aw ^ -1) & (aw + -72340172838076673) & -9187201950435737472
	if ax == 0 {
		goto h
	}
	v = ax
i:
	z = L - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(v)))>>3)+y)&N<<4
	aN = *(*int64)(unsafe.Add(a, uint32(z+-16)))
	if aN == u {
		goto j
	}
	ay = (v + -1) & v
	if base.B2i32(ay == 0) == 0 {
		v = ay
		goto i
	}
h:
	if base.B2i32(J&(J<<1)&-9187201950435737472 == 0) == 0 {
		goto k
	}
	Q = O + 8
	O = Q
	P = y + Q
	goto g
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aM = *(*int32)(unsafe.Add(a, uint32(av+-8)))
	m.G0 = c + 32
	return aM
j:
	at = *(*int32)(unsafe.Add(a, uint32(z+-8)))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	au = aL + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au == 0 {
		goto l
	}
	av = z
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aD != 0 {
		goto o
	}
	R = 1
	Fn277(m, c, l0+44, R, l0, R)
	a = m.M
o:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(67))<<32 | base.I64_extend_i32_u(l1+8)
	S = c + 12
	T = 1050222
	A = c + 24
	aE = m.G0
	d = aE - 16
	m.G0 = d
	if A&1 == 0 {
		goto p
	}
	h = int32(uint32(A) >> 1)
b:
	if h != 0 {
		goto q
	}
r:
	af = 0
	ag = 1
s:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	aF = Fn91(m, d, 1063220, T, A)
	a = m.M
	if aF == ah {
		goto t
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto n
u:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 6
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = Fn1864(m, l)
	a = m.M
	if D != 0 {
		goto v
	}
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn27(m, ae, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ac = Fn1864(m, h)
	a = m.M
	if ac != 0 {
		af = h
		ag = ac
		goto s
	}
	ad = h
	ae = 1
	goto c
p:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if U == 0 {
		goto r
	}
	V = 0
	g = U
	j = V
	W = T
	n = V
w:
	o = W + 1
	if -1 < base.I32_extend8_s(g) {
		goto x
	}
	if g&255 != 128 {
		goto y
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	k = j + X
	p = o + X + 2
	q = n
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aa != 0 {
		g = aa
		j = k
		W = p
		n = q
		goto w
	}
	if q&base.B2i32(uint32(k) < 16) != 0 {
		h = 0
		goto b
	}
	ab = 0
	C = k << 1
	if C < ab {
		ad = C
		ae = ab
		goto c
	}
	h = C
	goto b
x:
	Z = g & 255
	k = j + Z
	p = o + Z
	q = n
	goto d
y:
	Y = base.I32_rotr(g&3, int32(8))
	B = 2
	k = j
	p = o + int32(uint32(Y<<5&1073741824|Y<<7)>>29) + int32(uint32(g)>>1)&B + int32(uint32(g)>>(uint(B)%32))&B
	q = base.B2i32(j == 0) | n
	goto d
t:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aG
	aO = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(S))) = aO
	m.G0 = d + 16
	goto u
z:
	i = Fn1865(m, 20)
	a = m.M
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 1
	if aH != 0 {
		Fn1868(m, ai)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = s & w
	aP = *(*int64)(unsafe.Add(a, uint32(f+F)))
	az = aP & -9187201950435737472
	if az != 0 {
		am = F
		aB = az
		goto A
	}
	G = 8
	al = F
B:
	H = (al + G) & s
	aQ = *(*int64)(unsafe.Add(a, uint32(f+H)))
	aA = aQ & -9187201950435737472
	if aA == 0 {
		G = G + 8
		al = H
		goto B
	}
	am = H
	aB = aA
A:
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aB)))>>3) + am) & s
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f+an))))
	if ao < 0 {
		aq = ao
		t = an
		goto C
	}
	aR = *(*int64)(unsafe.Add(a, uint32(f)))
	ap = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aR&-9187201950435737472))) >> 3)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f+ap))))
	aq = aI
	t = ap
C:
	*(*uint8)(unsafe.Add(a, uint32(f+t))) = uint8(x)
	ar = -8
	*(*uint8)(unsafe.Add(a, uint32(f+(t+ar)&s+8))) = uint8(x)
	I = f - t<<4
	*(*int32)(unsafe.Add(a, uint32(I+ar))) = i
	*(*int64)(unsafe.Add(a, uint32(I+-16))) = u
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ - aq&as
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aK + as
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	av = I
	goto a
D:
	aj = 0
	if e < aj {
		ak = aj
		goto e
	}
	if e != 0 {
		goto E
	}
	E = 1
f:
	b = Fn1864(m, 36)
	a = m.M
	if b == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto z
v:
	base.MemoryCopy(m, D, int32(1082880), l)
	goto D
G:
	if e == 0 {
		E = r
		goto f
	}
	base.MemoryCopy(m, r, ai, e)
	E = r
	goto f
e:
	Fn27(m, ak, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	r = Fn1864(m, e)
	a = m.M
	if r != 0 {
		goto G
	}
	ak = 1
	goto e
F:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, g, j, h, k, r, s, t, u, v, b, i, w, d, n int32
	var x int32
	var y, z, o, A, p, l, B, C, D, E, e, f, F, G, H int64
	_, _, _ = s, t, v
	q = m.G0
	c = q - 32
	m.G0 = c
	g = Fn1865(m, 780)
	a = m.M
	if g == 0 {
		Fn1632(m, 780, 4)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(g)+776)) = 0
		*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
		j = Fn1865(m, 8)
		a = m.M
		if j == 0 {
			Fn1632(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
			h = Fn1865(m, 780)
			a = m.M
			if h == 0 {
				Fn1632(m, 780, 4)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(h)+776)) = 0
				*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
				k = Fn1865(m, 8)
				a = m.M
				if k == 0 {
					Fn1632(m, 8, 4)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
					r = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
					if r != 1 {
						Fn1685(m, c+8)
						a = m.M
						t = 0
						u = 1
						*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(u)
						o = *(*int64)(unsafe.Add(a, uint32(c)+16))
						*(*int64)(unsafe.Add(a, _consts[43])) = o
						A = *(*int64)(unsafe.Add(a, uint32(c)+8))
						p = o
						l = A
					} else {
						s = 0
						y = *(*int64)(unsafe.Add(a, _consts[43]))
						z = *(*int64)(unsafe.Add(a, _consts[44]))
						p = y
						l = z
					}
					v = 0
					*(*int64)(unsafe.Add(a, _consts[44])) = l + 1
					B = *(*int64)(unsafe.Add(a, _consts[45]))
					*(*int64)(unsafe.Add(a, uint32(c)+12)) = B
					C = *(*int64)(unsafe.Add(a, _consts[46]))
					*(*int64)(unsafe.Add(a, uint32(c)+20)) = C
					b = Fn1865(m, 104)
					a = m.M
					if b == 0 {
						Fn1632(m, 104, 8)
						a = m.M
						base.Wasm_trap_unreachable()
						for {
						}
					} else {
						i = 0
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
						*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
						D = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = D
						E = *(*int64)(unsafe.Add(a, uint32(c)+16))
						*(*int64)(unsafe.Add(a, uint32(b)+20)) = E
						w = *(*int32)(unsafe.Add(a, uint32(c)+24))
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
						*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(i)
						*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4
						*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
						*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(i)
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
						*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
						d = Fn1865(m, 28)
						a = m.M
						if d == 0 {
							Fn1632(m, 28, 4)
							a = m.M
							base.Wasm_trap_unreachable()
							for {
							}
						} else {
							n = 0
							*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
							*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
							*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
							e = *(*int64)(unsafe.Add(a, _consts[45]))
							*(*int64)(unsafe.Add(a, uint32(d)+12)) = e
							f = *(*int64)(unsafe.Add(a, _consts[46]))
							*(*int64)(unsafe.Add(a, uint32(d)+20)) = f
							F = *(*int64)(unsafe.Add(a, uint32(l1)))
							*(*int64)(unsafe.Add(a, uint32(l0))) = F
							G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
							*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
							H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
							*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
							x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
							*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
							*(*int64)(unsafe.Add(a, uint32(l0)+44)) = e
							*(*int64)(unsafe.Add(a, uint32(l0)+52)) = f
							*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
							*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 17179869184
							*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
							*(*int64)(unsafe.Add(a, uint32(l0)+68)) = f
							*(*int64)(unsafe.Add(a, uint32(l0)+60)) = e
							*(*int64)(unsafe.Add(a, uint32(l0)+84)) = f
							*(*int64)(unsafe.Add(a, uint32(l0)+76)) = e
							*(*int64)(unsafe.Add(a, uint32(l0)+104)) = f
							*(*int64)(unsafe.Add(a, uint32(l0)+96)) = e
							*(*int64)(unsafe.Add(a, uint32(l0)+120)) = f
							*(*int64)(unsafe.Add(a, uint32(l0)+112)) = e
							m.G0 = c + 32
							return
						}
					}
				}
			}
		}
	}
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aj, b, y, d, p, z, ak, i, A, B, q, C, D, E, c, al int32
	var F, G, H, am, I, an, j, g, r, J, s, K, h, ao, L, ap int32
	var N, O, t, aq, P, Q, ar, R, S, as, T, U, u, at, V, W int32
	var au, X, av, k, e, Y, Z, v, aa, ab, w, aw, ac, ad, ax, ay int32
	var ae, l, n, f, af, ag, ah, o, x int32
	var ai int64
	aj = m.G0
	b = aj - 416
	m.G0 = b
	y = 31
	d = int32(uint32(l1)>>(uint(l4)%32)) & y
	p = int32(uint32(l3)>>(uint(l4)%32)) & y
	if d != p {
		goto h
	}
	if 26 < uint32(l4) {
		goto i
	}
	z = b + 28 + d*12
	ak = Fn800(m, l0, l1, l2, l3, l4+5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = int32(1) << (uint(d) % 32)
	i = Fn1865(m, 396)
	a = m.M
	if i == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	base.MemoryCopy(m, i+8, b+28, int32(388))
	x = i
c:
	m.G0 = b + 416
	return x
k:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n = Fn1865(m, 8)
	a = m.M
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	f = Fn1865(m, 24)
	a = m.M
	if f == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	af = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	ag = b + 28 + d*12
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = f
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ah << (uint(d) % 32)
	o = Fn1865(m, 396)
	a = m.M
	if o == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	base.MemoryCopy(m, o+8, b+28, int32(388))
	x = o
	goto c
h:
	A = b + 28
	B = 12
	q = A + d*B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	C = 1
	D = C << (uint(d) % 32)
	E = C << (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = int32(int64(D) | int64(E))
	c = A + p*B
	if D&E != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
a:
	l = Fn1865(m, 396)
	a = m.M
	if l == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	base.MemoryCopy(m, l+8, b+28, int32(388))
	x = l
	goto c
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	ai = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	F = base.I32_wrap_i64(ai)
	if F == -1 {
		goto a
	}
	G = b + 8 | 4
	switch F {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	I = am + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto a
	}
	an = m.G0
	j = an - 16
	m.G0 = j
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+392))
	if r == 0 {
		goto d
	}
	J = r
r:
	s = base.I32_ctz(J)
	K = g + 8 + s*12
	h = K + 4
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	switch ao {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ap + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	Fn251(m, h)
	a = m.M
b:
	if s == 31 {
		goto d
	}
	S = int32(-2) << (uint(s) % 32) & r
	if S != 0 {
		J = S
		goto r
	}
d:
	if g == -1 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = as + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	if T != 0 {
		goto e
	}
	Fn1867(m, g)
	a = m.M
e:
	m.G0 = j + 16
	goto a
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	X = au + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto a
	}
	av = m.G0
	k = av - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Z == 0 {
		goto u
	}
	v = Y
	aa = Z
v:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if ab&7 != 0 {
		goto f
	}
	w = ab + -8
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	if ac != 0 {
		goto f
	}
	Fn244(m, k+12)
	a = m.M
f:
	ad = aa + -1
	if ad != 0 {
		v = v + 4
		aa = ad
		goto v
	}
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax == 0 {
		goto w
	}
	Fn1867(m, Y)
	a = m.M
w:
	if e == -1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	if ae != 0 {
		goto g
	}
	Fn1867(m, e)
	a = m.M
g:
	m.G0 = k + 16
	goto a
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U&7 != 0 {
		goto a
	}
	u = U + -8
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	V = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if V != 0 {
		goto a
	}
	Fn244(m, b+24)
	a = m.M
	goto a
t:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ar + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto b
	}
	Fn294(m, h)
	a = m.M
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O&7 != 0 {
		goto b
	}
	t = O + -8
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	P = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	if P != 0 {
		goto b
	}
	Fn244(m, j+12)
	a = m.M
	goto b
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, b, p, d, l, q, J, h, r, s, i, t, u, v, c, K int32
	var w, L, x, N, y, n, O, g, z, P, Q, A, R, B, C, S int32
	var D, j, f, e, E, F, G, k, o int32
	var T, U, V, W, H, X, Y, Z, aa, ab, ac, ad, ae int64
	I = m.G0
	b = I - 800
	m.G0 = b
	p = 31
	d = int32(uint32(l1)>>(uint(l4)%32)) & p
	l = int32(uint32(l3)>>(uint(l4)%32)) & p
	if d != l {
		goto f
	}
	if 26 < uint32(l4) {
		goto g
	}
	q = b + 28 + d*24
	J = Fn801(m, l0, l1, l2, l3, l4+5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = int32(1) << (uint(d) % 32)
	h = Fn1865(m, 780)
	a = m.M
	if h == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	base.MemoryCopy(m, h+8, b+28, int32(772))
	o = h
b:
	m.G0 = b + 800
	return o
i:
	Fn1632(m, 780, 4)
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
k:
	Fn1632(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = Fn1865(m, 32)
	a = m.M
	if f == 0 {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ae
	e = Fn1865(m, 24)
	a = m.M
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1
	E = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	F = b + 28 + d*24
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	G = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = G << (uint(d) % 32)
	k = Fn1865(m, 780)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	base.MemoryCopy(m, k+8, b+28, int32(772))
	o = k
	goto b
f:
	r = b + 28
	s = 24
	i = r + d*s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = U
	t = 1
	u = t << (uint(d) % 32)
	v = t << (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = int32(int64(u) | int64(v))
	c = r + l*s
	if u&v != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W
c:
	j = Fn1865(m, 780)
	a = m.M
	if j == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	base.MemoryCopy(m, j+8, b+28, int32(772))
	o = j
	goto b
m:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	if base.I32_wrap_i64(H) == -1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	switch K {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	x = L + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	Fn345(m, b+4)
	a = m.M
d:
	goto c
a:
	goto d
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	D = S + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto a
	}
	Fn347(m, b+4)
	a = m.M
	goto a
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	y = 3
	if N&y != y {
		goto e
	}
	n = b + 8
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16843009
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = 72340172838076673
	g = O ^ 3
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z + -1
	if z != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn1867(m, Q)
	a = m.M
p:
	Fn1867(m, g)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	B = R + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto a
	}
	Fn346(m, b+20)
	a = m.M
	goto d
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, b, r, d, n, s, L, h, t, u, i, v, w, x, c, N int32
	var j, O, y, P, z, Q, A, o, R, g, B, S, T, C, p, U int32
	var D, E, V, F, k, f, e, G, H, I, l, q int32
	var W, X, Y, Z, J, aa, ab, ac, ad, ae, af, ag, ah int64
	K = m.G0
	b = K - 800
	m.G0 = b
	r = 31
	d = int32(uint32(l1)>>(uint(l4)%32)) & r
	n = int32(uint32(l3)>>(uint(l4)%32)) & r
	if d != n {
		goto e
	}
	if 26 < uint32(l4) {
		goto f
	}
	s = b + 28 + d*24
	L = Fn802(m, l0, l1, l2, l3, l4+5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = int32(1) << (uint(d) % 32)
	h = Fn1865(m, 780)
	a = m.M
	if h == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	base.MemoryCopy(m, h+8, b+28, int32(772))
	q = h
b:
	m.G0 = b + 800
	return q
h:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1632(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = Fn1865(m, 32)
	a = m.M
	if f == 0 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ah
	e = Fn1865(m, 24)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1
	G = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	H = b + 28 + d*24
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	I = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = I << (uint(d) % 32)
	l = Fn1865(m, 780)
	a = m.M
	if l == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	base.MemoryCopy(m, l+8, b+28, int32(772))
	q = l
	goto b
e:
	t = b + 28
	u = 24
	i = t + d*u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = X
	v = 1
	w = v << (uint(d) % 32)
	x = v << (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = int32(int64(w) | int64(x))
	c = t + n*u
	if w&x != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
c:
	k = Fn1865(m, 780)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	base.MemoryCopy(m, k+8, b+28, int32(772))
	q = k
	goto b
l:
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	if base.I32_wrap_i64(J) == -1 {
		goto c
	}
	N = m.G0
	j = N - 16
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	switch O {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	z = P + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto a
	}
	Fn349(m, b+4)
	a = m.M
a:
	m.G0 = j + 16
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	F = V + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto a
	}
	Fn350(m, b+4)
	a = m.M
	goto a
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	A = 3
	if Q&A != A {
		goto d
	}
	o = b + 8
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16843009
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = 72340172838076673
	g = R ^ 3
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B + -1
	if B != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn1867(m, T)
	a = m.M
o:
	Fn1867(m, g)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C&7 != 0 {
		goto a
	}
	p = C + -8
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	D = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	if D != 0 {
		goto a
	}
	Fn244(m, j+12)
	a = m.M
	goto a
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, aJ, b, aK, s, D, E, aL, R, S, aM, c, aN, aO, aP, aQ int32
	var aR, T, t, aS, aT, aU, U, u, F, aV, aW, i, aX, d, aY, G int32
	var V, W, X, aZ, H, Y, a0, Z, a1, a2, a3, a4, a5, v, a6, a7 int32
	var a8, aa, ab, w, p, l, x, I, ac, ad, a9, h, ae, af, n, q int32
	var ag, y, z, ah, ai, J, aj, r, A, B, ak, al, K, o, am, an int32
	var ao, ap, aq, ar, ba, bb, bc, as, bd, be, j, bf, e, bg, L, at int32
	var au, av, bh, N, aw, bi, ax, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, ay, C, bu, az, k, bv, f, bw, O, aA, aB, aC, bx, P int32
	var aD, by, aE, bz, bA, bB, bC, bD, Q, bE, g int32
	var aF, bF, aG, bG, bH, bI, aH int64
	_ = aS
	aI = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aK != 0 {
		goto l
	}
	if l1 < 0 {
		D = aI
		goto d
	}
	if l1 != 0 {
		goto m
	}
	E = 1
e:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 1095216660483
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	aF = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(157))<<(uint(aF)%64) | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(158))<<(uint(aF)%64) | base.I64_extend_i32_u(b+56)
	R = 1096724
	S = b + 16
	aM = m.G0
	c = aM - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = 1127392
	aN = Fn1675(m, R, S)
	a = m.M
	if aN != 0 {
		goto n
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aO == 3 {
		goto o
	}
	Fn1585(m)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1136520
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 20
	Fn1678(m, c+8, c+32, R, S)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aP != 255 {
		goto p
	}
n:
	m.G0 = c + 48
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, aR)
		a = m.M
	}
q:
	m.G0 = b + 80
	return
l:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	t = Fn1865(m, 6)
	a = m.M
	if t == 0 {
		goto r
	}
	aS = 0
	aT = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	U = 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if l1 != 0 {
		goto s
	}
	F = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	aV = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aV)
	Fn764(m, b+16, b+4, b+44, b+56)
	a = m.M
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aW == 255 {
		goto t
	}
	i = b + 16
	aX = m.G0
	d = aX - 48
	m.G0 = d
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch aY {
	case 0, 1, 2:
		goto a
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G != 0 {
		goto w
	}
	V = 0
	H = V
	Y = V
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	Fn359(m, d+36, d)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if a0 == 0 {
		goto a
	}
y:
	Z = d + 36
	Fn387(m, Z)
	a = m.M
	Fn359(m, Z, d)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if a1 != 0 {
		goto y
	}
a:
	m.G0 = d + 48
t:
	v = Fn1865(m, 7)
	a = m.M
	if v == 0 {
		goto z
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(v)+3)) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	aa = 7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	ab = 1
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p&ab == a6 {
		goto A
	}
	l = int32(uint32(p) >> 1)
	if l == 0 {
		I = ab
		goto g
	}
	x = Fn1865(m, l)
	a = m.M
	if x == 0 {
		goto B
	}
	if l == 0 {
		I = x
		goto g
	}
	base.MemoryCopy(m, x, w, l)
	I = x
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	as = l
C:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bd = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bd)
	Fn764(m, b+16, b+4, b+44, b+56)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if be == 255 {
		goto D
	}
	j = b + 16
	bf = m.G0
	e = bf - 48
	m.G0 = e
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch bg {
	case 0, 1, 2:
		goto b
	case 3:
		goto E
	case 4:
		goto F
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L != 0 {
		goto G
	}
	at = 0
	N = at
	aw = at
H:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	Fn359(m, e+36, e)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bi == 0 {
		goto b
	}
I:
	ax = e + 36
	Fn387(m, ax)
	a = m.M
	Fn359(m, ax, e)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bj != 0 {
		goto I
	}
b:
	m.G0 = e + 48
D:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bI
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bq == 3 {
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	switch br {
	default:
	case 2:
		goto J
	case 3:
		goto h
	}
	bs = 0
	bt = 2
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(bt)
	ay = Fn1864(m, 1024)
	a = m.M
	if ay == bs {
		goto K
	}
	C = 0
	bu = 3
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(bu)
	*(*int32)(unsafe.Add(a, _consts[3])) = ay
	*(*int64)(unsafe.Add(a, _consts[4])) = 4398046511104
	*(*int64)(unsafe.Add(a, _consts[5])) = 0
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(C)
	*(*int32)(unsafe.Add(a, _consts[7])) = C
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(C)
	*(*int32)(unsafe.Add(a, _consts[9])) = C
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1136520
	az = Fn440(m, b+56, b+16)
	a = m.M
	if az != 0 {
		goto L
	}
	k = b + 56
	bv = m.G0
	f = bv - 48
	m.G0 = f
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bw {
	case 0, 1, 2:
		goto c
	case 3:
		goto M
	case 4:
		goto N
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if O != 0 {
		goto O
	}
	aA = 0
	P = aA
	aD = aA
P:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	Fn359(m, f+36, f)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if by == 0 {
		goto c
	}
Q:
	aE = f + 36
	Fn387(m, aE)
	a = m.M
	Fn359(m, aE, f)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bz != 0 {
		goto Q
	}
c:
	m.G0 = f + 48
	goto q
R:
	if l1 == 0 {
		E = s
		goto e
	}
	base.MemoryCopy(m, s, l0, l1)
	E = s
	goto e
d:
	if D == 0 {
		goto S
	}
	Fn34(m, D, l1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = Fn1865(m, l1)
	a = m.M
	if s != 0 {
		goto R
	}
	D = 1
	goto d
S:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bF
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(297))<<(uint(aG)%64) | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(517))<<(uint(aG)%64) | base.I64_extend_i32_u(c)
	Fn92(m, 1050137, c+32, 1125632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn34(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	Q = 16
	bE = m.G0
	g = bE - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 29
	*(*int32)(unsafe.Add(a, uint32(g))) = 1096743
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1093232
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + Q
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(aH)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(Q)<<(uint(aH)%64) | base.I64_extend_i32_u(g)
	Fn92(m, 1050157, g+Q, 1096772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn34(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn34(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn34(m, 1, l1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = Fn1865(m, l1)
	a = m.M
	if u == 0 {
		goto T
	}
	if l1 == 0 {
		F = u
		goto f
	}
	base.MemoryCopy(m, u, l0, l1)
	F = u
	goto f
v:
	Fn360(m, b+20)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn1867(m, a5)
	a = m.M
	goto a
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a2 == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn1867(m, a3)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = 1
	Y = aZ
	goto x
A:
	ac = 16
	ad = b + ac
	a9 = m.G0
	h = a9 - ac
	m.G0 = h
	if p&1 == 0 {
		goto U
	}
	o = int32(uint32(p) >> 1)
i:
	if o != 0 {
		goto V
	}
W:
	ap = 0
	aq = 1
X:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	ba = Fn91(m, h, 1063220, w, p)
	a = m.M
	if ba == ar {
		goto Y
	}
	Fn131(m, 1063260, 86, h+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = bc
	goto C
j:
	Fn27(m, ao, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	am = Fn1864(m, o)
	a = m.M
	if am != 0 {
		ap = o
		aq = am
		goto X
	}
	an = o
	ao = 1
	goto j
U:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ae == 0 {
		goto W
	}
	af = 0
	n = ae
	q = af
	ag = w
	y = af
aa:
	z = ag + 1
	if -1 < base.I32_extend8_s(n) {
		goto ab
	}
	if n&255 != 128 {
		goto ac
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	r = q + ah
	A = z + ah + 2
	B = y
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ak != 0 {
		n = ak
		q = r
		ag = A
		y = B
		goto aa
	}
	if B&base.B2i32(uint32(r) < 16) != 0 {
		o = 0
		goto i
	}
	al = 0
	K = r << 1
	if K < al {
		an = K
		ao = al
		goto j
	}
	o = K
	goto i
ab:
	aj = n & 255
	r = q + aj
	A = z + aj
	B = y
	goto k
ac:
	ai = base.I32_rotr(n&3, int32(8))
	J = 2
	r = q
	A = z + int32(uint32(ai<<5&1073741824|ai<<7)>>29) + int32(uint32(n)>>1)&J + int32(uint32(n)>>(uint(J)%32))&J
	B = base.B2i32(q == 0) | y
	goto k
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bb
	bG = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = bG
	m.G0 = h + 16
	goto Z
F:
	Fn360(m, b+20)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn1867(m, bn)
	a = m.M
	goto b
E:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn1867(m, bl)
	a = m.M
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	au = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = 1
	aw = bh
	goto H
J:
	Fn92(m, 1125246, 113, 1125188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn27(m, 1, 1024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn360(m, b+60)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bC == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn1867(m, bD)
	a = m.M
	goto c
M:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bA == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn1867(m, bB)
	a = m.M
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = 1
	aD = bx
	goto P
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, b, aN, ab, aO, f, ac, w, aP, ad, aQ, aR, H, I, aS, o int32
	var p, J, K, c, q, ae, L, aT, aU, k, e, aV, af, ag, ah, aW int32
	var aX, aY, N, aZ, a0, l, a1, O, a2, a3, ai, a4, aj, ak, a5, x int32
	var al, am, a6, n, a7, y, z, an, a8, j, P, ao, Q, ap, a9, aq int32
	var R, S, ba, bb, bc, bd, be, A, ar, bf, T, U, bg, as, bh, at int32
	var bi, bj, V, bk, r, bl, au, bm, s, t, W, X, d, av, B, aw int32
	var bn, ax, ay, bo, az, aA, aB, Y, bp, u, aC, bq, br, Z, bs, g int32
	var bt, h, bu, bv, C, bw, i, bx, by, D, E, aD, bz, aE, aF, bA int32
	var aG, aH, aI, aa, bB, v, aJ, bC, bD, F, G int32
	var aK, bE, bF, aL int64
	aM = m.G0
	b = aM - 80
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aN {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	ac = 8
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	m.T0[aR].(func(*base.Module, int32, int32, int32))(m, b+ac, aP+(aQ+-1)&-8+ac, l1)
	a = m.M
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS&H != 0 {
		F = I
		G = H
		goto a
	}
	if I&7 != 2 {
		goto j
	}
	if 7 < uint32(I) {
		goto k
	}
	o = 6
	p = 27
	J = Fn1864(m, o)
	a = m.M
	if J != 0 {
		goto l
	}
	Fn27(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 80
	return
m:
	E = b + 16
	aD = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto n
	}
	Fn285(m, b+48)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto o
	}
	Fn250(m, b+52)
	a = m.M
o:
	Fn361(m, E)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+44)))
	if aH == 0 {
		goto c
	}
	aI = 3
	if aH&aI != aI {
		goto c
	}
	aa = b + 60
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 16843009
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = 72340172838076673
	v = bB ^ 3
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aJ + -1
	if aJ != 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if bC == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Fn1867(m, bD)
	a = m.M
p:
	Fn1867(m, v)
	a = m.M
c:
	F = 10
	G = 0
	goto a
q:
	by = m.G0
	D = by - 16
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(D+15)
	Fn92(m, 1050220, D, 1089884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bw = m.G0
	i = bw - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1095548
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bv = m.G0
	C = bv - 16
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(C+15)
	Fn92(m, 1050220, C, 1089832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bt = m.G0
	h = bt - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1095548
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = 1
	bs = m.G0
	g = bs - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	aL = base.I64_extend_i32_u(Z) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aL | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aL | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1089780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = 0
	aO = m.G0
	f = aO - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	aK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aK | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aK | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1089764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 2147483647 <= uint32(ae) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ae + 1
	L = 16
	Fn735(m, b+L, q+L)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT + -1
	aU = m.G0
	k = aU - L
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	af = e + 16
	Fn733(m, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	if 2147483647 <= uint32(ah) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag + 2
	aW = Fn741(m, af)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX + -1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(k))) = bE
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if N != aZ {
		l = e
		goto v
	}
	Fn776(m, l1+20)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = a0
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = N + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = a1 + N<<4
	bF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(O))) = bF
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aW
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a3 == 0 {
		goto w
	}
	Fn126(m, 1094076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = c
	G = H
	goto a
y:
	K = Fn1864(m, p)
	a = m.M
	if K != 0 {
		goto z
	}
	Fn27(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.MemoryCopy(m, J, int32(1089796), o)
	goto y
A:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	goto x
z:
	base.MemoryCopy(m, K, int32(1089802), p)
	goto A
B:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aj == 0 {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = a5 + ak<<4
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	am = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	n = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(n) <= uint32(a7-y) {
		goto D
	}
	z = l1 + 32
	an = 16
	a8 = m.G0
	j = a8 - an
	m.G0 = j
	P = n + y
	if uint32(n) <= uint32(P) {
		goto E
	}
	ao = 0
	Fn27(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	ai = 16
	Fn696(m, l+ai)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a4 + 1
	m.G0 = k + ai
	goto C
t:
	Fn126(m, 1094092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn128(m, 1094060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(at)+20))
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, b, bh+(bi+-1)&-8+8, l1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if bk&1 != 0 {
		av = V
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bl != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	au = 16
	Fn740(m, r+au, b+au)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bm + 1
	if V&7 != 2 {
		goto r
	}
	if 7 < uint32(V) {
		goto m
	}
	s = 6
	t = 35
	W = Fn1864(m, s)
	a = m.M
	if W != 0 {
		goto F
	}
	Fn27(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = T + n
	if a6 != 0 {
		Fn1868(m, am)
		a = m.M
	}
	if al&7 != 0 {
		goto b
	}
	U = al + -8
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	as = bg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	if as != 0 {
		goto b
	}
	Fn244(m, b+76)
	a = m.M
	goto b
g:
	ar = n << 4
	if ar == 0 {
		T = A
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	base.MemoryCopy(m, bf+A<<4, am, ar)
	T = A
	goto d
D:
	if n == 0 {
		T = y
		goto d
	}
	A = y
	goto g
G:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	A = be
	goto g
E:
	Q = 4
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = ap << 1
	if uint32(P) < uint32(aq) {
		goto H
	}
	R = P
I:
	if uint32(R) < uint32(Q) {
		goto J
	}
	S = R
K:
	Fn433(m, j+Q, ap, a9, S, 4, an)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ba != 1 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	R = aq
	goto I
J:
	S = Q
	goto K
L:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bd
	m.G0 = j + 16
	goto G
f:
	B = b + 16
	aw = *(*int32)(unsafe.Add(a, uint32(B)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto M
	}
	Fn285(m, b+48)
	a = m.M
M:
	ay = *(*int32)(unsafe.Add(a, uint32(B)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto N
	}
	Fn250(m, b+52)
	a = m.M
N:
	Fn361(m, B)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+44)))
	if aA == 0 {
		goto e
	}
	aB = 3
	if aA&aB != aB {
		goto e
	}
	Y = b + 60
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 16843009
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = 72340172838076673
	u = bp ^ 3
	aC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aC + -1
	if aC != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if bq == 0 {
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Fn1867(m, br)
	a = m.M
O:
	Fn1867(m, u)
	a = m.M
e:
	F = av
	G = 1
	goto a
P:
	av = d
	goto f
Q:
	X = Fn1864(m, t)
	a = m.M
	if X != 0 {
		goto R
	}
	Fn27(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.MemoryCopy(m, W, int32(1089796), s)
	goto Q
S:
	d = Fn1864(m, 36)
	a = m.M
	if d == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto P
R:
	base.MemoryCopy(m, X, int32(1089848), t)
	goto S
T:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, b, ac, bd, x, i, be, bf, ad, bg, j, bh, ae, bi, bj, bk int32
	var H, d, e, y, bl, af, s, t, o, I, ag, bm, bn, bo, bp, z int32
	var bq, ah, ai, aj, J, K, L, N, ak, al, br, A, bs, bt, bu, bv int32
	var bw, am, bx, by, bz, an, bA, ao, O, bB, ap, P, bC, aq, ar, as int32
	var at, au, av, aw, B, ax, ay, az, aA, aB, Q, aC, p, bD, bE, bF int32
	var bG, bH, R, S, c, bI, aD, q, T, bJ, bK, bL, bM, bN, aE, aF int32
	var k, aG, bO, bP, bQ, bR, bS, bT, C, D, E, U, bU, aH, r, aI int32
	var bV, aJ, aK, bW, aL, aM, bX, aN, aO, bY, aP, aQ, bZ, aR, g, b0 int32
	var u, aS, b1, aT, l, b2, aU, b3, b4, aV, b5, aW, V, f, F, G int32
	var aX, aY, b6, W, X, b7, b8, v, w, Y, Z, h, aZ, a0, aa, a1 int32
	var a2, ab, b9, a3, a4, ca, n, cb int32
	var a5, a6, a7, a8, a9, ba, bb, cc, cd, ce, cf, cg int64
	bc = m.G0
	b = bc - 160
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if i&7 != 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if int32(1)<<(uint(be)%32)&144 == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch bf {
	default:
	case 1:
		goto r
	case 2:
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = bh
i:
	if H == 0 {
		goto t
	}
	d = b + 88
	e = i + 8
	y = 0
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bl {
	default:
	case 1:
		goto u
	case 2:
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = e
	aj = i + 20
	J = bp
w:
	as = ai
	at = y
	au = aj
	av = 0
	aw = J
	B = J
	ax = y
	ay = y
	az = y
x:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = B
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	Q = aA
y:
	if Q != 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bD) <= uint32(p) {
		aH = aC
		goto A
	}
	if aC == 0 {
		goto B
	}
	bE = Fn411(m, b+88, p)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	R = bF
	S = bE
j:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R + 1
	U = S
C:
	if U != 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aH = bU
A:
	if aH == 0 {
		goto k
	}
	r = b + 88
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto E
	}
	Fn245(m, r)
	a = m.M
E:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto F
	}
	Fn245(m, b+92)
	a = m.M
F:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto G
	}
	Fn338(m, b+96)
	a = m.M
G:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto H
	}
	Fn245(m, b+100)
	a = m.M
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto k
	}
	Fn245(m, b+104)
	a = m.M
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a7
	g = Fn1865(m, 56)
	a = m.M
	if g == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	cc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = cg
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = b0
	aZ = g + 8
	a0 = 0
J:
	aa = x
	a1 = ac
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a2&7 != 0 {
		goto l
	}
	ab = a2 + -8
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a3 = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if a3 != 0 {
		goto l
	}
	Fn244(m, b+88)
	a = m.M
l:
	a4 = a1 + -1
	if a4 != 0 {
		aa = aa + 4
		a1 = a4
		goto K
	}
	if bd != 0 {
		Fn1868(m, x)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = b + 160
	return
I:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+48)
	ca = m.G0
	n = ca - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1048681
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = bk
	goto i
r:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+268))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+264))
	H = bi - bj
	goto i
q:
	ad = 0
	bg = m.G0
	j = bg - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	a5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a5 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a5 | base.I64_extend_i32_u(j+12)
	Fn92(m, 1048832, j+16, 1091612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	v = 6
	w = 30
	Y = Fn1864(m, v)
	a = m.M
	if Y != 0 {
		goto M
	}
	Fn27(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = *(*int32)(unsafe.Add(a, uint32(s)+264))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+268))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+264))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+268))
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	am = bw + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	an = bz + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = bA + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = bB + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	if ap == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	aq = bC + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aq
	if aq == 0 {
		goto a
	}
	ar = bt - bs + (bv - bu)
	as = P
	at = A + ar
	au = s
	av = t
	aw = o
	B = by
	ax = O
	ay = ar
	az = bx
	goto x
N:
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+264))
	N = 2
	ak = *(*int32)(unsafe.Add(a, uint32(K)+268))
	if ak == L {
		goto O
	}
	al = K + L<<(uint(N)%32) + ak<<(uint(N)%32) + (L^-1)<<(uint(N)%32) + 8
P:
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	A = br
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+268))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+264))
	ai = z
	aj = z + ah<<2 + 8
	J = bq - ah
	goto w
v:
	af = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(o)+8))
	switch I - base.B2i32(I != af) {
	default:
	case 1:
		goto Q
	case 2:
		A = af
		goto b
	}
	if I&1 != 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	A = bo
	goto b
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ag)+268))
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+264))
	A = bm - bn
	goto b
O:
	al = 1092152
	goto P
D:
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	if u&7 != 0 {
		goto R
	}
	aS = u + -8
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT == 0 {
		goto L
	}
R:
	l = b + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	switch b2 {
	default:
	case 1:
		goto S
	case 2:
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aV) <= 5 {
		V = aV
		goto n
	}
T:
	Fn748(m, l)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	switch b5 {
	default:
	case 1:
		goto c
	case 2:
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aW) < 6 {
		V = aW
		goto n
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c = b + 88
	bI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aD = Q
	q = bI
U:
	T = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bJ) <= uint32(q) {
		E = T
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK != 0 {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(q) < uint32(bL) {
		goto W
	}
	C = q
	D = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C + 1
	E = D
d:
	U = E
	goto C
B:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(bG) <= uint32(p) {
		R = p
		S = 0
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = p
	S = bH + p<<2
	goto j
X:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bO) <= uint32(k) {
		E = T
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP == 0 {
		goto Y
	}
	bQ = Fn411(m, c, k)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	C = bR
	D = bQ
	goto e
o:
	aG = aD + -1
	if aG != 0 {
		aD = aG
		q = k
		goto U
	}
	goto X
W:
	aF = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aF
	k = aF
	goto o
V:
	bM = Fn411(m, c, q)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aE = bN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	if bM != 0 {
		k = aE
		goto o
	}
	E = T
	goto d
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(uint32(k) < uint32(bS)) {
		C = k
		D = 0
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = k
	D = bT + k<<2
	goto e
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Q = b8
	goto y
g:
	*(*int32)(unsafe.Add(a, uint32(f+X<<2))) = u
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+260))
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = b7 + 1
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = W
	X = W
	goto g
Z:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn749(m, b+52, u)
	a = m.M
	goto f
c:
	f = Fn746(m, b+52)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)+260))
	G = *(*int32)(unsafe.Add(a, uint32(f)+256))
	if G != 0 {
		goto aa
	}
	if F == 64 {
		goto Z
	}
aa:
	if G == F {
		goto ab
	}
	if F != 64 {
		X = F
		goto g
	}
	if G == 64 {
		W = 0
		goto p
	}
	aX = G << 2
	aY = 256 - aX
	if aY == 0 {
		goto ac
	}
	base.MemoryCopy(m, f, f+aX, aY)
ac:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+256))
	W = 64 - b6
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(l+V<<2)+12)) = u
	goto f
S:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+264))
	if b3 != 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)+268))
	if b4 != 64 {
		goto c
	}
	goto T
ab:
	*(*int64)(unsafe.Add(a, uint32(f)+256)) = 0
	X = 0
	goto g
ad:
	aZ = h
	a0 = 1
	goto J
ae:
	Z = Fn1864(m, w)
	a = m.M
	if Z != 0 {
		goto af
	}
	Fn27(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.MemoryCopy(m, Y, int32(1089560), v)
	goto ae
ag:
	h = Fn1864(m, 36)
	a = m.M
	if h == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	goto ad
af:
	base.MemoryCopy(m, Z, int32(1091628), w)
	goto ag
ah:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, V, E, u, aK, aL, aM, W, v, aN, w, F, X, c, aO int32
	var p, aP, x, Y, aQ, j, Z, aa, ab, ac, G, ad, aR, y, ae, H int32
	var I, J, aS, aT, af, aU, aV, K, ag, ah, ai, aW, q, e, i, aX int32
	var aY, aj, L, aZ, r, z, ak, a0, a1, f, a2, A, a3, B, k, al int32
	var am, an, l, a4, ao, ap, a5, a6, a7, a8, aq, N, a9, ar, d, ba int32
	var s, bb, C, as, bc, n, at, au, av, aw, O, ax, bd, D, ay, P int32
	var Q, R, be, bf, az, bg, bh, S, aA, aB, aC, bi, t, bj, bk, bl int32
	var o, bm, T, aD, aE, U, bn, aF, aG, bo, g, bp, aH, bq, h int32
	var br, bs, bt, bu, bv, aI int64
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	if u&7 != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if aK != 5 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	W = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = Fn1865(m, 56)
	a = m.M
	if v == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)+776))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 8
	w = Fn1865(m, 396)
	a = m.M
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	F = Fn1865(m, 8)
	a = m.M
	if F == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967297
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	c = b + 20
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = aO
q:
	if p == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p == aP {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + 16
	ai = p
s:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW + -1
	q = ai
a:
	if q == 0 {
		goto t
	}
	e = q
u:
	i = b + 48
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aX&3 + -1 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aY
	br = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = br
g:
	l = Fn1865(m, 56)
	a = m.M
	if l == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = bt
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a4
	ao = l + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn268(m, b+60, b+48)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a6 = Fn291(m, b+12)
	a = m.M
	Fn664(m, b, a6, a5, ap, ao)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a7&1 != 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8 + 1
b:
	d = b + 20
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = ba
z:
	if s == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if s == bb {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s + 16
	aC = s
B:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi + -1
	t = aC
c:
	if t != 0 {
		e = t
		goto u
	}
t:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bj != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn1868(m, bk)
		a = m.M
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	o = Fn1865(m, 56)
	a = m.M
	if o == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = bv
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bm
	T = E
	aD = V
D:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE&7 != 0 {
		goto i
	}
	U = aE + -8
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	aF = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	if aF != 0 {
		goto i
	}
	Fn244(m, b+20)
	a = m.M
i:
	aG = aD + -1
	if aG != 0 {
		T = T + 4
		aD = aG
		goto D
	}
	if aL != 0 {
		Fn1868(m, E)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 64
	return
m:
	aH = 0
	bq = m.G0
	h = bq - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aH
	aI = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aI | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aI | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1091860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G0
	g = bo - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1095424
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1095440
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y == x {
		q = x
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = Y
	Z = aQ
j:
	aa = j << 3
	ab = Z + aa
	ac = ab + -4
	G = *(*int32)(unsafe.Add(a, uint32(ac)))
	if G == 0 {
		goto E
	}
	ad = base.I32_ctz(G)
	*(*int32)(unsafe.Add(a, uint32(ac))) = G & base.I32_rotl(int32(-2), ad)
	aR = *(*int32)(unsafe.Add(a, uint32(ab+-8)))
	y = aR + ad*24
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if ae == 2 {
		goto F
	}
	switch ae {
	default:
	case 1:
		goto G
	}
	ai = y + 8
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto f
F:
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(af)+776))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != aV {
		goto H
	}
	Fn404(m, c)
	a = m.M
H:
	K = j + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = ag + aa
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ah))) = af + 8
	if K == 0 {
		q = x
		goto a
	}
	j = K
	Z = ag
	goto j
G:
	I = *(*int32)(unsafe.Add(a, uint32(y)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aS = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J + aT<<4
	p = J
	goto q
E:
	H = j + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	if H == 0 {
		q = x
		goto a
	}
	j = H
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	goto g
d:
	k = Fn1864(m, 16)
	a = m.M
	if k != 0 {
		goto I
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a3
	bs = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bs
	goto g
w:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aj ^ 3
	aZ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	r = aZ
K:
	if 4294967293 < uint32(r) {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if z == r {
		goto M
	}
	ak = z
N:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ak
	if z != r {
		r = z
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = aj
	am = a1
	an = a0
	goto k
L:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f != 0 {
		goto O
	}
	B = 1
	goto d
M:
	ak = r + 1
	goto N
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = Fn1864(m, f)
	a = m.M
	if A == 0 {
		goto J
	}
	if f == 0 {
		B = A
		goto d
	}
	base.MemoryCopy(m, A, a2, f)
	B = A
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	al = k | 3
	am = B
	an = f
	goto k
y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq&7 != 0 {
		goto b
	}
	N = aq + -8
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	if ar != 0 {
		goto b
	}
	Fn244(m, b+48)
	a = m.M
	goto b
h:
	C = 0
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as == C {
		t = C
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = as
	at = bc
l:
	au = n << 3
	av = at + au
	aw = av + -4
	O = *(*int32)(unsafe.Add(a, uint32(aw)))
	if O == 0 {
		goto P
	}
	ax = base.I32_ctz(O)
	*(*int32)(unsafe.Add(a, uint32(aw))) = O & base.I32_rotl(int32(-2), ax)
	bd = *(*int32)(unsafe.Add(a, uint32(av+-8)))
	D = bd + ax*24
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if ay == 2 {
		goto Q
	}
	switch ay {
	default:
	case 1:
		goto R
	}
	aC = D + 8
	goto B
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto h
Q:
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(az)+776))
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != bh {
		goto S
	}
	Fn404(m, d)
	a = m.M
S:
	S = n + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = aA + au
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aB))) = az + 8
	if S == 0 {
		t = C
		goto c
	}
	n = S
	at = aA
	goto l
R:
	Q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	be = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + bf<<4
	s = R
	goto z
P:
	P = n + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	if P == 0 {
		t = C
		goto c
	}
	n = P
	goto l
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, n, d, i, aP, R, S, aQ, T, aR, o, U, aS, V, w int32
	var x, W, aT, X, aU, p, Y, y, z, aV, q, aW, A, r, B, Z int32
	var aa, aX, ab, ac, ad, ae, aY, af, u, aZ, ag, ah, ai, a0, j, aj int32
	var s, t, C, D, c, E, a1, ak, a2, al, k, F, am, G, an, a3 int32
	var ao, a4, ap, v, a5, aq, ar, H, as, I, a6, at, au, av, aw, a7 int32
	var e, J, ax, a8, ay, a9, az, ba, aA, K, bb, aB, l, bc, aC, aD int32
	var L, aE, N, bd, aF, aG, aH, be, f, bf, O, bg, g, aI, bh, h int32
	var aJ, aK, P, Q int32
	var aL, bi, aM, aN int64
	aO = m.G0
	b = aO - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&7 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if aP != 6 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aS + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if n == 1 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&7 != 0 {
		p = x
		goto p
	}
	W = x + -8
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aT + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aU
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	Y = 12
	y = b + Y
	z = 0
	aV = m.G0
	q = aV - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	Fn268(m, y, q+Y)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(o)+520))
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if int32(uint32(aW)>>(uint(A)%32))&1 == z {
		j = z
		goto b
	}
	r = o + A&31<<4 + 8
	B = 5
q:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z == 2 {
		goto r
	}
	switch Z {
	default:
	case 1:
		goto s
	}
	aa = r + 8
	aX = Fn269(m, y, aa)
	a = m.M
	if aX != 0 {
		goto t
	}
	ab = 0
u:
	j = ab
b:
	m.G0 = q + 16
	if j != 0 {
		goto v
	}
	aj = 0
w:
	if aj != 0 {
		goto x
	}
	s = 6
	t = 36
	C = Fn1864(m, s)
	a = m.M
	if C != 0 {
		goto y
	}
	Fn27(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 32
	return
h:
	Fn1868(m, d)
	a = m.M
	P = aJ
	Q = aK
	goto c
a:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aI = 2
	bh = m.G0
	h = bh - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	aN = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aN | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aN | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1090800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 1
	bg = m.G0
	g = bg - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	aM = base.I64_extend_i32_u(O) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aM | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aM | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1090748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G0
	f = be - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095488
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095500
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32(n) <= 2 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J&7 != 0 {
		az = J
		goto B
	}
	ax = J + -8
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = a9
B:
	Fn405(m, b, b+16, p, az)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA&7 != 0 {
		goto d
	}
	K = aA + -8
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if aB != 0 {
		goto d
	}
	Fn244(m, b+28)
	a = m.M
d:
	l = Fn1865(m, 56)
	a = m.M
	if l == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = bi
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bc
	aC = l + 8
	aD = n
	L = d
C:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if aE&7 != 0 {
		goto i
	}
	N = aE + -8
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if aF != 0 {
		goto i
	}
	Fn244(m, b+28)
	a = m.M
i:
	aG = aD + -1
	if aG != 0 {
		aD = aG
		L = L + 4
		goto C
	}
	aH = 0
	if R != 0 {
		aJ = aH
		aK = aC
		goto h
	}
	P = aH
	Q = aC
	goto c
n:
	aw = 0
	a7 = m.G0
	e = a7 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	aL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aL | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = int32(uint32(A) >> (uint(B) % 32))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)+520))
	if int32(uint32(a0)>>(uint(ai)%32))&1 != 0 {
		r = ah + ai&31<<4 + 8
		B = B + 5
		goto q
	}
	goto j
s:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if ae == ac {
		j = ac
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = ae << 3
	u = aY
D:
	aZ = Fn269(m, y, u)
	a = m.M
	if aZ != 0 {
		j = u
		goto b
	}
	ag = af + -8
	if ag == 0 {
		goto j
	}
	af = ag
	u = u + 8
	goto D
t:
	ab = aa
	goto u
v:
	aj = j + 4
	goto w
E:
	if p&7 != 0 {
		goto k
	}
	E = p + -8
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if ak != 0 {
		goto k
	}
	Fn244(m, b+28)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	al = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+520))
	if F == 0 {
		goto l
	}
	am = F
F:
	G = base.I32_ctz(am)
	Fn351(m, k+8+G<<4)
	a = m.M
	if G == 31 {
		goto l
	}
	an = int32(-2) << (uint(G) % 32) & F
	if an != 0 {
		am = an
		goto F
	}
l:
	if k == -1 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	if ao != 0 {
		goto e
	}
	Fn1867(m, k)
	a = m.M
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if v == -1 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aq
	if aq != 0 {
		goto f
	}
	Fn1867(m, v)
	a = m.M
f:
	ar = n
	H = d
G:
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if as&7 != 0 {
		goto m
	}
	I = as + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	at = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if at != 0 {
		goto m
	}
	Fn244(m, b+28)
	a = m.M
m:
	au = ar + -1
	if au != 0 {
		ar = au
		H = H + 4
		goto G
	}
	av = 1
	if R == 0 {
		P = av
		Q = c
		goto c
	}
	aJ = av
	aK = c
	goto h
H:
	D = Fn1864(m, t)
	a = m.M
	if D != 0 {
		goto I
	}
	Fn27(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.MemoryCopy(m, C, int32(1090724), s)
	goto H
J:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto E
I:
	base.MemoryCopy(m, D, int32(1090764), t)
	goto J
K:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, R, S, T, U, d, aQ, aR, V, aS, aT, A, B, W, X, Y int32
	var Z, C, aU, aa, ab, ac, ad, ae, e, af, D, k, ag, b, ah, l int32
	var ai, E, aj, F, ak, G, al, H, n, o, p, I, am, an, ao, q int32
	var J, ap, aq, ar, r, as, s, at, K, L, au, av, aw, ax, f, ay int32
	var c, t, az, u, aA, v, aB, w, aV, g, aW, h, aX, i, aY, N int32
	var aC, aD, aE, x, O, aF, aG, aH, aI, aJ, j, y, z, aZ, aK, P int32
	var aL, aM, a0, a1, aN, aO int32
	var aP int64
	_, _, _, _, _ = aV, aW, aX, aY, aZ
	if l2 == 0 {
		goto a
	}
	Q = l2 & 3
	R = 0
	if uint32(l2) < 4 {
		W = R
		X = R
		goto b
	}
	S = 0
	T = S
	U = S
	d = l1
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = 4
	aS = *(*int32)(unsafe.Add(a, uint32(d+V)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aQ + (aR + (aS + (aT + U)))
	B = T + V
	if l2&536870908 != B {
		T = B
		U = A
		d = d + 16
		goto c
	}
	if Q == 0 {
		ac = A
		goto d
	}
	W = B
	X = A
b:
	Y = Q
	Z = X
	C = l1 + W<<2
e:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = aU + Z
	ab = Y + -1
	if ab != 0 {
		Y = ab
		Z = aa
		C = C + 4
		goto e
	}
	ac = aa
d:
	if l2 != 1 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = ad
	aO = ad
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_u(ac), base.F64_convert_i32_u(l2))
	return
a:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	return
f:
	ae = 1073741823
	e = l2 + ae
	af = 3
	D = e & af
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = e&ae + -1
	if uint32(ag) < uint32(af) {
		ap = l1
		aq = k
		ar = 0
		goto h
	}
	b = l1 + 16
	ah = l1
	l = k
	ai = 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = b + -8
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = b + -12
	H = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(l) < uint32(H) {
		goto j
	}
	n = l
k:
	if uint32(n) < uint32(G) {
		goto l
	}
	o = n
m:
	if uint32(o) < uint32(F) {
		goto n
	}
	p = o
o:
	if uint32(p) < uint32(E) {
		goto p
	}
	I = p
q:
	if uint32(H) < uint32(l) {
		goto r
	}
	am = al
s:
	if uint32(G) < uint32(n) {
		goto t
	}
	an = ak
u:
	if uint32(F) < uint32(o) {
		goto v
	}
	ao = aj
w:
	if uint32(E) < uint32(p) {
		goto x
	}
	q = b
y:
	J = ai + 4
	if e&1073741820 != J {
		b = b + 16
		ah = q
		l = I
		ai = J
		goto i
	}
	if D == 0 {
		aw = q
		goto z
	}
	ap = q
	aq = I
	ar = J
h:
	r = ar<<2 + l1 + 4
	as = ap
	s = aq
	at = D
A:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(K) < uint32(s) {
		goto B
	}
	L = r
C:
	if uint32(s) < uint32(K) {
		goto D
	}
	au = s
E:
	av = at + -1
	if av != 0 {
		r = r + 4
		as = L
		s = au
		at = av
		goto A
	}
	aw = L
z:
	if 3 <= uint32(ag) {
		goto F
	}
	aF = l1
	aG = k
	aH = 0
G:
	aI = D
	aJ = aF
	j = aG
	y = aH<<2 + l1 + 4
H:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = base.B2i32(uint32(z) < uint32(j))
	if uint32(z) < uint32(j) {
		goto I
	}
	aK = j
J:
	if uint32(z) < uint32(j) {
		goto K
	}
	P = aJ
L:
	aL = aI + -1
	if aL != 0 {
		aI = aL
		aJ = P
		j = aK
		y = y + 4
		goto H
	}
	aM = P
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = a0
	aO = a1
	goto g
j:
	n = H
	goto k
l:
	o = G
	goto m
n:
	p = F
	goto o
p:
	I = E
	goto q
r:
	am = ah
	goto s
t:
	an = am
	goto u
v:
	ao = an
	goto w
x:
	q = ao
	goto y
B:
	L = as
	goto C
D:
	au = K
	goto E
F:
	ax = l1
	f = k
	ay = 0
	c = l1 + 16
N:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	az = c + -4
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = c + -8
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = c + -12
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	aV = base.B2i32(uint32(w) < uint32(f))
	if uint32(w) < uint32(f) {
		goto O
	}
	g = f
P:
	aW = base.B2i32(uint32(v) < uint32(g))
	if uint32(v) < uint32(g) {
		goto Q
	}
	h = g
R:
	aX = base.B2i32(uint32(u) < uint32(h))
	if uint32(u) < uint32(h) {
		goto S
	}
	i = h
T:
	aY = base.B2i32(uint32(t) < uint32(i))
	if uint32(t) < uint32(i) {
		goto U
	}
	N = i
V:
	if uint32(w) < uint32(f) {
		goto W
	}
	aC = ax
X:
	if uint32(v) < uint32(g) {
		goto Y
	}
	aD = aC
Z:
	if uint32(u) < uint32(h) {
		goto aa
	}
	aE = aD
ab:
	if uint32(t) < uint32(i) {
		goto ac
	}
	x = aE
ad:
	O = ay + 4
	if e&1073741820 != O {
		ax = x
		f = N
		ay = O
		c = c + 16
		goto N
	}
	if e&3 == 0 {
		aM = x
		goto M
	}
	aF = x
	aG = N
	aH = O
	goto G
O:
	g = w
	goto P
Q:
	h = v
	goto R
S:
	i = u
	goto T
U:
	N = t
	goto V
W:
	aC = aB
	goto X
Y:
	aD = aA
	goto Z
aa:
	aE = az
	goto ab
ac:
	x = c
	goto ad
I:
	aK = z
	goto J
K:
	P = y
	goto L
}
func Fn935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, k, g, d, l, n, F, o, p, G, q, H, I, r, J int32
	var K, s, t, L, N, O, P, Q, u, R, S, v, w, T, f, x int32
	var c, y, z, U, A, V, W, X, Y, Z, h, i, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, B, aj, ak, al, am, an, ao, ap, e, C, j int32
	var aq, ar, as, at, D int32
	var au, av, aw, ax int64
	E = m.G0
	b = E - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(k+8)))
	d = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, n, 1070668, l)
	a = m.M
	if g != 0 {
		if p != 0 {
			f = l
		} else {
			G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if G&128 == 0 {
				u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				switch u&3 + -1 {
				default:
					v = int32(uint32(u) >> 2)
					w = d + 1
				case 1, 2:
					R = *(*int32)(unsafe.Add(a, uint32(d)+8))
					S = *(*int32)(unsafe.Add(a, uint32(d)+4))
					v = R
					w = S
				}
				T = Fn147(m, w, v, l1)
				a = m.M
				f = T
			} else {
				q = 1
				H = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, n, 1069014, q)
				a = m.M
				if H != 0 {
					f = q
				} else {
					au = *(*int64)(unsafe.Add(a, uint32(l1)))
					I = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
					*(*int64)(unsafe.Add(a, uint32(b))) = au
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
					av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					switch r&3 + -1 {
					default:
						s = int32(uint32(r) >> 2)
						t = d + 1
					case 1, 2:
						J = *(*int32)(unsafe.Add(a, uint32(d)+8))
						K = *(*int32)(unsafe.Add(a, uint32(d)+4))
						s = J
						t = K
					}
					L = Fn147(m, t, s, b+16)
					a = m.M
					if L != 0 {
						f = 1
					} else {
						N = *(*int32)(unsafe.Add(a, uint32(b)+16))
						O = *(*int32)(unsafe.Add(a, uint32(b)+20))
						P = *(*int32)(unsafe.Add(a, uint32(O)+12))
						Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 1069007, 2)
						a = m.M
						f = Q
					}
				}
			}
		}
		if g == 1 {
			j = f
		} else {
			x = 12
			c = d + x
			y = g*x + -12
			z = f
			for {
				if z&1 == 0 {
					U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if U&128 == 0 {
						af = *(*int32)(unsafe.Add(a, uint32(l1)))
						ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
						ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 1069000, 2)
						a = m.M
						if ai != 0 {
							e = 1
						} else {
							B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
							switch B&3 + -1 {
							default:
								ap = Fn147(m, c+1, int32(uint32(B)>>2), l1)
								a = m.M
								e = ap
							case 1:
								aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
								ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
								al = Fn147(m, aj, ak, l1)
								a = m.M
								e = al
							case 2:
								am = *(*int32)(unsafe.Add(a, uint32(c+4)))
								an = *(*int32)(unsafe.Add(a, uint32(c+8)))
								ao = Fn147(m, am, an, l1)
								a = m.M
								e = ao
							}
						}
					} else {
						A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
						aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						ax = *(*int64)(unsafe.Add(a, uint32(l1)))
						V = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(V)
						*(*int64)(unsafe.Add(a, uint32(b))) = ax
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						switch A&3 + -1 {
						default:
							h = c + 1
							i = int32(uint32(A) >> 2)
						case 1:
							Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
							Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
							h = Z
							i = Y
						case 2:
							W = *(*int32)(unsafe.Add(a, uint32(c+8)))
							X = *(*int32)(unsafe.Add(a, uint32(c+4)))
							h = X
							i = W
						}
						aa = Fn147(m, h, i, b+16)
						a = m.M
						if aa == 0 {
							ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
							ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
							ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
							ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 1069007, 2)
							a = m.M
							e = ae
						} else {
							e = 1
						}
					}
				} else {
					e = 1
				}
				C = y + -12
				if C != 0 {
					c = c + 12
					y = C
					z = e
					continue
				}
				break
				break
			}
			j = e
		}
	} else {
		j = p
	}
	if j != 0 {
		D = 1
	} else {
		aq = *(*int32)(unsafe.Add(a, uint32(l1)))
		ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 1069015, 1)
		a = m.M
		D = at
	}
	m.G0 = b + 32
	return D
}
func Fn956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, b, aO, N, aP, O, P, aQ, Q, R, p, aR, c, aS, h, aT int32
	var S, aU, i, s, T, U, V, t, W, aV, X, u, Y, Z, v, w int32
	var aW, aX, aa, aY, aZ, ab, ac, ad, x, ae, af, a0, j, a1, ag, a2 int32
	var a3, ah, a4, a5, a6, a7, a8, a9, ba, f, d, bb, k, bc, ai, bd int32
	var l, y, aj, ak, al, z, am, be, an, A, ao, ap, B, C, bf, bg int32
	var aq, bh, bi, ar, as, at, D, au, av, bj, q, aw, E, ax, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, g, e, bw, n, bx, ay int32
	var by, o, F, az, aA, aB, G, aC, bz, aD, H, aE, aF, I, J, bA int32
	var bB, aG, bC, bD, aH, aI, aJ, K, aK, aL, bE, r, L, bF, bG, bH int32
	var bI, bJ, bK, aM int32
	var bL, bM, bN int64
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(N+8)))
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, P, 1070667, 1)
	a = m.M
	p = Fn1865(m, 56)
	a = m.M
	if p == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)+392))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	c = b + 4
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = aS
n:
	if h == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == aT {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h + 4
	af = h
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0 + -1
	j = af
d:
	if j != 0 {
		goto q
	}
	L = R
e:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bF != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Fn1868(m, bG)
		a = m.M
	}
	if L != 0 {
		aM = 1
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, bH, 1068996, 1)
	a = m.M
	aM = bK
r:
	m.G0 = b + 64
	return aM
m:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if R != 0 {
		f = 1
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if a1&128 == 0 {
		goto s
	}
	ag = 1
	a2 = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, P, 1069014, ag)
	a = m.M
	if a2 != 0 {
		f = ag
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1069424
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	a5 = Fn932(m, j, b+48)
	a = m.M
	if a5 != 0 {
		f = ah
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, a6, 1069007, 2)
	a = m.M
	f = a9
a:
	d = b + 4
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = bb
t:
	if k == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == bc {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k + 4
	av = k
v:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bj + -1
	q = av
g:
	if q == 0 {
		L = f
		goto e
	}
	aw = f
	E = q
w:
	ax = 1
	if aw&ax != 0 {
		g = ax
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bk&128 != 0 {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, bl, 1069000, 2)
	a = m.M
	if bo != 0 {
		g = 1
		goto b
	}
	bp = Fn932(m, E, l1)
	a = m.M
	g = bp
b:
	e = b + 4
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = bw
y:
	if n == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == bx {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n + 4
	aL = n
A:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bE + -1
	r = aL
i:
	if r != 0 {
		aw = g
		E = r
		goto w
	}
	L = g
	goto e
B:
	j = 0
	goto d
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != 0 {
		goto C
	}
	j = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto c
C:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = S
	s = aU
D:
	T = i << 3
	U = s + T
	V = U + -4
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	if t == 0 {
		goto E
	}
	W = base.I32_ctz(t)
	*(*int32)(unsafe.Add(a, uint32(V))) = t & base.I32_rotl(int32(-2), W)
	aV = *(*int32)(unsafe.Add(a, uint32(U+-8)))
	X = aV + W*12
	u = X + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 2 {
		goto F
	}
	switch Y {
	default:
		af = u
		goto p
	case 1:
		goto G
	}
H:
	goto B
j:
	if x != 0 {
		i = x
		s = ae
		goto D
	}
	goto H
F:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+392))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != aZ {
		goto I
	}
	Fn404(m, c)
	a = m.M
I:
	ab = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = ac + T
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa + 8
	x = ab
	ae = ac
	goto j
G:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	aW = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w + aX<<2
	h = w
	goto n
E:
	Z = i + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	x = Z
	ae = s
	goto j
s:
	ba = Fn932(m, j, l1)
	a = m.M
	f = ba
	goto a
J:
	q = 0
	goto g
f:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai != 0 {
		goto K
	}
	q = 0
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto f
K:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = ai
	y = bd
L:
	aj = l << 3
	ak = y + aj
	al = ak + -4
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	if z == 0 {
		goto M
	}
	am = base.I32_ctz(z)
	*(*int32)(unsafe.Add(a, uint32(al))) = z & base.I32_rotl(int32(-2), am)
	be = *(*int32)(unsafe.Add(a, uint32(ak+-8)))
	an = be + am*12
	A = an + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == 2 {
		goto N
	}
	switch ao {
	default:
		av = A
		goto v
	case 1:
		goto O
	}
P:
	goto J
k:
	if D != 0 {
		l = D
		y = au
		goto L
	}
	goto P
N:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)+392))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != bi {
		goto Q
	}
	Fn404(m, d)
	a = m.M
Q:
	ar = l + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = as + aj
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(at))) = aq + 8
	D = ar
	au = as
	goto k
O:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	bf = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + bg<<2
	k = C
	goto t
M:
	ap = l + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	D = ap
	au = y
	goto k
x:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1069424
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	br = Fn932(m, E, b+48)
	a = m.M
	if br != 0 {
		g = 1
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, bs, 1069007, 2)
	a = m.M
	g = bv
	goto b
R:
	r = 0
	goto i
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ay != 0 {
		goto S
	}
	r = 0
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto h
S:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = ay
	F = by
T:
	az = o << 3
	aA = F + az
	aB = aA + -4
	G = *(*int32)(unsafe.Add(a, uint32(aB)))
	if G == 0 {
		goto U
	}
	aC = base.I32_ctz(G)
	*(*int32)(unsafe.Add(a, uint32(aB))) = G & base.I32_rotl(int32(-2), aC)
	bz = *(*int32)(unsafe.Add(a, uint32(aA+-8)))
	aD = bz + aC*12
	H = aD + 4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 2 {
		goto V
	}
	switch aE {
	default:
		aL = H
		goto A
	case 1:
		goto W
	}
X:
	goto R
l:
	if K != 0 {
		o = K
		F = aK
		goto T
	}
	goto X
V:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	bC = *(*int32)(unsafe.Add(a, uint32(aG)+392))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != bD {
		goto Y
	}
	Fn404(m, e)
	a = m.M
Y:
	aH = o + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = aI + az
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aG + 8
	K = aH
	aK = aI
	goto l
W:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	bA = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J + bB<<2
	n = J
	goto y
U:
	aF = o + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	K = aF
	aK = F
	goto l
}
func Fn1022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, c, aL, t, O, aM, k, P, aN, u, f, Q, v, l, w, x int32
	var b, aO, R, n, y, aP, S, aQ, o, g, z, T, A, U, i, aR int32
	var V, aS, W, X, B, aT, Y, Z, aU, aa, ab, aV, ac, aW, aX, aY int32
	var ad, ae, aZ, af, h, p, a0, C, q, j, ag, D, ah, a1, ai, aj int32
	var E, a2, ak, a3, r, d, al, am, F, an, ao, G, a4, ap, aq, a5 int32
	var a6, ar, H, as, at, au, av, I, aw, ax, J, a7, ay, az, a8, a9 int32
	var e, K, aA, ba, aB, L, aC, bb, bc, bd, be, N, aD, aE, aF, bf int32
	var bg, bh, bi, aG, aH, s int32
	var bj, aI, aJ int64
	aK = m.G0
	c = aK - 16
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = aL
m:
	if t == -1 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if O != 0 {
		goto o
	}
	if t != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		Fn1868(m, aM)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = -1
n:
	k = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == k {
		s = k
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = aN
	f = P
c:
	Q = f << 2
	v = Fn291(m, u+Q+-4)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(v)+384))
	if l == 0 {
		goto d
	}
	w = base.I32_ctz(l)
	*(*int32)(unsafe.Add(a, uint32(v)+384)) = l & base.I32_rotl(int32(-2), w)
	if int32(uint32(l)>>(uint(w)%32))&1 == 0 {
		goto d
	}
	x = v + w*12
	b = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	switch aO + 1 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
d:
	R = -1
	n = f + R
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	y = *(*int32)(unsafe.Add(a, uint32(u+n<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	S = aP + R
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	if S != 0 {
		goto s
	}
	aQ = m.G0
	o = aQ - 16
	m.G0 = o
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+392))
	if z == 0 {
		goto e
	}
	T = z
t:
	A = base.I32_ctz(T)
	U = g + 8 + A*12
	i = U + 4
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	switch aR {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto a
	}
	Fn251(m, i)
	a = m.M
a:
	if A == 31 {
		goto e
	}
	ab = int32(-2) << (uint(A) % 32) & z
	if ab != 0 {
		T = ab
		goto t
	}
e:
	if g == -1 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ac
	if ac != 0 {
		goto f
	}
	Fn1867(m, g)
	a = m.M
f:
	m.G0 = o + 16
s:
	if n != 0 {
		f = n
		goto c
	}
	s = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 16
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	s = 1
	goto b
o:
	aE = -1
	aF = O + aE
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aF
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bf + aE
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+aF<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = bi
	aH = bh
	goto g
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn34(m, 4, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto x
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != a8 {
		goto h
	}
	a9 = m.G0
	e = a9 - 16
	m.G0 = e
	K = 4
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = aA << 1
	if uint32(K) < uint32(aB) {
		goto z
	}
	L = K
A:
	aC = 4
	Fn433(m, e+K, aA, ba, L, aC, aC)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bb != 1 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY == 1 {
		goto C
	}
	h = b
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aI = *(*int64)(unsafe.Add(a, uint32(h+16)))
	p = base.I32_wrap_i64(aI)
	if p != 0 {
		goto E
	}
	E = 4
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto F
	}
	a3 = m.G0
	r = a3 - 16
	m.G0 = r
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am == 0 {
		goto G
	}
	F = al
	an = am
H:
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if ao&7 != 0 {
		goto j
	}
	G = ao + -8
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	if ap != 0 {
		goto j
	}
	Fn244(m, r+12)
	a = m.M
j:
	aq = an + -1
	if aq != 0 {
		F = F + 4
		an = aq
		goto H
	}
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 == 0 {
		goto I
	}
	Fn1867(m, al)
	a = m.M
I:
	if d == -1 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	if ar != 0 {
		goto k
	}
	Fn1867(m, d)
	a = m.M
k:
	m.G0 = r + 16
F:
	H = p
	as = E
	aJ = aI
J:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at == -1 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if av == 0 {
		goto L
	}
	I = au
	aw = av
M:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if ax&7 != 0 {
		goto l
	}
	J = ax + -8
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if ay != 0 {
		goto l
	}
	Fn244(m, c+12)
	a = m.M
l:
	az = aw + -1
	if az != 0 {
		I = I + 4
		aw = az
		goto M
	}
L:
	if at != 0 {
		Fn1868(m, au)
		a = m.M
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = H
	t = H
	goto m
p:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aW + -1
	aX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aG = aX
	aH = b
	goto g
v:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto a
	}
	Fn294(m, i)
	a = m.M
	goto a
u:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X&7 != 0 {
		goto a
	}
	B = X + -8
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	if Y != 0 {
		goto a
	}
	Fn244(m, o+12)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b == -1 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if af == 0 {
		Fn1868(m, b)
		a = m.M
	}
N:
	if ae != -1 {
		H = ae
		as = ad
		aJ = bj
		goto J
	}
	h = ad
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = p << 2
	q = Fn1865(m, C)
	a = m.M
	if q == 0 {
		goto y
	}
	j = 0
	ag = p
O:
	if C == j {
		E = q
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(a0+j)))
	if D&7 != 0 {
		goto P
	}
	ah = D + -8
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai == 0 {
		goto w
	}
P:
	*(*int32)(unsafe.Add(a, uint32(q+j))) = D
	aj = ag + -1
	if aj != 0 {
		j = j + 4
		ag = aj
		goto O
	}
	E = q
	goto i
h:
	N = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+Q))) = b
	if N != 0 {
		u = aD
		f = N
		goto c
	}
	s = k
	goto b
z:
	L = aB
	goto A
B:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be
	m.G0 = e + 16
	goto h
}
func Fn1074(m *base.Module, l0 int32) {
	a := m.M
	var e, c, x, f, b, y, h, z, A, B, C, D, E, F, G, H int32
	var I, q, J, K, az, aA, aB, aC, aD, aE, aF, L, N, r, i, s int32
	var t, aG, g, O, j, P, Q, aH, k, d, l, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, aI, aJ, aK, aL, aM int32
	var aN, aO, ah, ai, u, n, v, aj, aP, aQ, aR, aS, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, w, au, av, aT, aU, aV, aW, aX, aY, aZ int32
	var aw, ax, o, p, ay int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto e
	}
	f = e
	b = c
	y = x
	h = 0
f:
	if h == 0 {
		goto g
	}
	i = h
	s = b
	t = f
h:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+270)))
	if uint32(aG) <= uint32(s) {
		goto i
	}
	k = i
	d = t
	l = s
j:
	if d != 0 {
		goto k
	}
	u = l + 1
	n = k
c:
	v = k + l*12
	aj = v + 136
	aP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(v+4)+4))
		Fn1868(m, aQ)
		a = m.M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aR != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
		Fn1868(m, aS)
		a = m.M
	}
	ak = y + -1
	if ak != 0 {
		f = 0
		b = u
		y = ak
		h = n
		goto f
	}
	o = n
b:
	p = o
l:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if ay == 0 {
		goto m
	}
	Fn1868(m, p)
	a = m.M
	p = ay
	goto l
a:
	return
e:
	if c != 0 {
		goto n
	}
	o = e
	goto b
g:
	z = 0
	if b == z {
		r = f
		goto d
	}
	A = b & 7
	if A == 0 {
		I = b
		q = f
		goto o
	}
	B = b
	C = f
	D = A
p:
	E = -1
	F = B + E
	G = *(*int32)(unsafe.Add(a, uint32(C)+272))
	H = D + E
	if H != 0 {
		B = F
		C = G
		D = H
		goto p
	}
	I = F
	q = G
o:
	if uint32(b) < 8 {
		r = q
		goto d
	}
	J = I
	K = q
q:
	az = *(*int32)(unsafe.Add(a, uint32(K)+272))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+272))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+272))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+272))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+272))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+272))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+272))
	L = *(*int32)(unsafe.Add(a, uint32(aF)+272))
	N = J + -8
	if N != 0 {
		J = N
		K = L
		goto q
	}
	r = L
d:
	i = r
	s = 0
	t = z
	goto h
i:
	g = i
	O = t
r:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto s
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g)+268)))
	Fn1868(m, g)
	a = m.M
	Q = O + 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+270)))
	if uint32(P) < uint32(aH) {
		k = j
		d = Q
		l = P
		goto j
	}
	g = j
	O = Q
	goto r
s:
	Fn1868(m, g)
	a = m.M
	Fn80(m, 1070412, 43, 1100832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	R = k + l<<2 + 276
	S = d & 7
	if S != 0 {
		goto t
	}
	ab = R
	ac = h
	ad = d
u:
	ae = 0
	if uint32(d) < 8 {
		u = ae
		n = ac
		goto c
	}
	af = ab
	ag = ad
v:
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+272))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+272))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+272))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+272))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+272))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+272))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+272))
	ai = ag + -8
	if ai != 0 {
		af = ah + 272
		ag = ai
		goto v
	}
	u = ae
	n = ah
	goto c
t:
	T = R
	U = S
	V = d
w:
	W = -1
	X = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(T)))
	Z = Y + 272
	aa = U + W
	if aa != 0 {
		T = Z
		U = aa
		V = X
		goto w
	}
	ab = Z
	ac = Y
	ad = X
	goto u
n:
	al = c & 7
	if al != 0 {
		goto x
	}
	at = c
	w = e
y:
	if uint32(c) < 8 {
		o = w
		goto b
	}
	au = at
	av = w
z:
	aT = *(*int32)(unsafe.Add(a, uint32(av)+272))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+272))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+272))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+272))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+272))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+272))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+272))
	aw = *(*int32)(unsafe.Add(a, uint32(aZ)+272))
	ax = au + -8
	if ax != 0 {
		au = ax
		av = aw
		goto z
	}
	o = aw
	goto b
x:
	am = al
	an = c
	ao = e
A:
	ap = -1
	aq = an + ap
	ar = *(*int32)(unsafe.Add(a, uint32(ao)+272))
	as = am + ap
	if as != 0 {
		am = as
		an = aq
		ao = ar
		goto A
	}
	at = aq
	w = ar
	goto y
m:
	Fn1868(m, p)
	a = m.M
	goto a
	goto a
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, b, W, aN, k, aO, d, aP, aQ, X, aR, Y, aS, Z, aT, aU int32
	var aa, ab, c, A, l, ac, H, I, ad, s, aV, aW, ae, aX, n, aY int32
	var e, aZ, a0, af, a1, ag, a2, ah, a3, a4, a5, ai, a6, o, a7, f int32
	var a8, a9, aj, ba, ak, bb, al, bc, bd, be, am, bf, p, bg, g, bh int32
	var bi, an, bj, ao, bk, ap, bl, bm, bn, bo, aq, bp, q, bq, h, br int32
	var bs, ar, bt, as, bu, at, bv, j, au, bw, r, bx, i, by, bz, av int32
	var bA, aw, bB, ax, bC, ay, bD, t, az int32
	var aA, bE, u, J, B, aB, K, bF, aC, bG, v, L, C, aD, N, bH int64
	var aE, bI, w, O, D, aF, P, bJ, aG, bK, x, Q, E, aH, R, bL int64
	var aI, bM, y, S, F, aJ, T, bN, aK, bO, z, U, G, aL, V, bP int64
	var bQ, bR int64
	_, _, _, _, _, _ = aP, aZ, a8, bh, br, by
	aM = m.G0
	b = aM - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	W = 16
	aN = m.G0
	k = aN - W
	m.G0 = k
	aO = *(*int32)(unsafe.Add(a, uint32(b+W)))
	d = *(*int32)(unsafe.Add(a, uint32(aO)))
	aA = *(*int64)(unsafe.Add(a, _consts[38]))
	if aA != 0 {
		K = aA
		goto k
	}
	bE = *(*int64)(unsafe.Add(a, _consts[39]))
	u = bE
l:
	if u == -1 {
		goto m
	}
	aP = 0
	J = u + 1
	B = *(*int64)(unsafe.Add(a, _consts[39]))
	aQ = base.B2i32(B == u)
	if B == u {
		goto n
	}
	aB = B
o:
	*(*int64)(unsafe.Add(a, _consts[39])) = aB
	if aQ == 0 {
		u = B
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = J
	K = J
k:
	bF = *(*int64)(unsafe.Add(a, uint32(d)))
	if K == bF {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(X)
	if X != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = K
r:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	Fn1703(m, b+8, k+8, 1105085, 1)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	if Z != 0 {
		goto s
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
s:
	m.G0 = k + 16
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aU != 255 {
		goto b
	}
	aa = 0
	ab = l1 + l2
	c = aa
	A = l1
t:
	if A == ab {
		goto d
	}
	l = 0
u:
	ac = A + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[30]))))
	if I != 0 {
		goto v
	}
	ad = l + 1
	if A+ad == ab {
		goto d
	}
	l = ad
	goto u
w:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1598(m, 0, k+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = J
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y + 1
	goto r
e:
	Fn92(m, 1100864, 81, 1100904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 32
	return az
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto b
g:
	ay = 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bD == 255 {
		c = s + ay
		A = ac + ay
		goto t
	}
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	au = 16
	bw = m.G0
	r = bw - au
	m.G0 = r
	bx = *(*int32)(unsafe.Add(a, uint32(b+au)))
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	aK = *(*int64)(unsafe.Add(a, _consts[38]))
	if aK != 0 {
		V = aK
		goto z
	}
	bO = *(*int64)(unsafe.Add(a, _consts[39]))
	z = bO
A:
	if z == -1 {
		goto B
	}
	by = 0
	U = z + 1
	G = *(*int64)(unsafe.Add(a, _consts[39]))
	bz = base.B2i32(G == z)
	if G == z {
		goto C
	}
	aL = G
D:
	*(*int64)(unsafe.Add(a, _consts[39])) = aL
	if bz == 0 {
		z = G
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = U
	V = U
z:
	bP = *(*int64)(unsafe.Add(a, uint32(i)))
	if V == bP {
		goto E
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(av)
	if av != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = V
G:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	Fn1703(m, b+8, r+8, j, 2)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	if ax != 0 {
		goto H
	}
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
H:
	m.G0 = r + 16
	goto g
I:
	if I != 34 {
		goto e
	}
	j = 1105102
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 808482140
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	aq = 16
	bp = m.G0
	q = bp - aq
	m.G0 = q
	bq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	aI = *(*int64)(unsafe.Add(a, _consts[38]))
	if aI != 0 {
		T = aI
		goto K
	}
	bM = *(*int64)(unsafe.Add(a, _consts[39]))
	y = bM
L:
	if y == -1 {
		goto M
	}
	br = 0
	S = y + 1
	F = *(*int64)(unsafe.Add(a, _consts[39]))
	bs = base.B2i32(F == y)
	if F == y {
		goto N
	}
	aJ = F
O:
	*(*int64)(unsafe.Add(a, _consts[39])) = aJ
	if bs == 0 {
		y = F
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = S
	T = S
K:
	bN = *(*int64)(unsafe.Add(a, uint32(h)))
	if T == bN {
		goto P
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(ar)
	if ar != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = T
R:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b+8, q+8, b+aq, 6)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	if at != 0 {
		goto S
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
S:
	m.G0 = q + 16
	goto g
T:
	j = 1105114
	goto a
U:
	j = 1105112
	goto a
V:
	j = 1105110
	goto a
W:
	j = 1105108
	goto a
X:
	j = 1105106
	goto a
Y:
	j = 1105104
	goto a
c:
	Fn121(m, l1, l2, c, s, 1100848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	switch I + -92 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23:
		goto e
	case 6:
		goto X
	case 10:
		goto W
	case 18:
		goto V
	case 22:
		goto U
	case 24:
		goto T
	case 25:
		goto J
	default:
		goto I
	}
i:
	if s+(aa-l2) == 0 {
		goto Z
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(l1+c+l))))
	if be <= -65 {
		goto c
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	am = 16
	bf = m.G0
	p = bf - am
	m.G0 = p
	bg = *(*int32)(unsafe.Add(a, uint32(b+am)))
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	aG = *(*int64)(unsafe.Add(a, _consts[38]))
	if aG != 0 {
		R = aG
		goto aa
	}
	bK = *(*int64)(unsafe.Add(a, _consts[39]))
	x = bK
ab:
	if x == -1 {
		goto ac
	}
	bh = 0
	Q = x + 1
	E = *(*int64)(unsafe.Add(a, _consts[39]))
	bi = base.B2i32(E == x)
	if E == x {
		goto ad
	}
	aH = E
ae:
	*(*int64)(unsafe.Add(a, _consts[39])) = aH
	if bi == 0 {
		x = E
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = Q
	R = Q
aa:
	bL = *(*int64)(unsafe.Add(a, uint32(g)))
	if R == bL {
		goto af
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(an)
	if an != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = R
ah:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+8, p+8, l1+c, l)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
	if ap != 0 {
		goto ai
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
ai:
	m.G0 = p + 16
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bm != 255 {
		goto b
	}
	goto h
d:
	if l2 == c {
		goto aj
	}
	if c == 0 {
		goto ak
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if aW <= -65 {
		goto j
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ae = 16
	aX = m.G0
	n = aX - ae
	m.G0 = n
	aY = *(*int32)(unsafe.Add(a, uint32(b+ae)))
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aC = *(*int64)(unsafe.Add(a, _consts[38]))
	if aC != 0 {
		N = aC
		goto al
	}
	bG = *(*int64)(unsafe.Add(a, _consts[39]))
	v = bG
am:
	if v == -1 {
		goto an
	}
	aZ = 0
	L = v + 1
	C = *(*int64)(unsafe.Add(a, _consts[39]))
	a0 = base.B2i32(C == v)
	if C == v {
		goto ao
	}
	aD = C
ap:
	*(*int64)(unsafe.Add(a, _consts[39])) = aD
	if a0 == 0 {
		v = C
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = L
	N = L
al:
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	if N == bH {
		goto aq
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(af)
	if af != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = N
as:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+8, n+8, l1+c, l2-c)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	if ah != 0 {
		goto at
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
at:
	m.G0 = n + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a4 != 255 {
		goto b
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ai = 16
	a6 = m.G0
	o = a6 - ai
	m.G0 = o
	a7 = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	f = *(*int32)(unsafe.Add(a, uint32(a7)))
	aE = *(*int64)(unsafe.Add(a, _consts[38]))
	if aE != 0 {
		P = aE
		goto av
	}
	bI = *(*int64)(unsafe.Add(a, _consts[39]))
	w = bI
aw:
	if w == -1 {
		goto ax
	}
	a8 = 0
	O = w + 1
	D = *(*int64)(unsafe.Add(a, _consts[39]))
	a9 = base.B2i32(D == w)
	if D == w {
		goto ay
	}
	aF = D
az:
	*(*int64)(unsafe.Add(a, _consts[39])) = aF
	if a9 == 0 {
		w = D
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = O
	P = O
av:
	bJ = *(*int64)(unsafe.Add(a, uint32(f)))
	if P == bJ {
		goto aA
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(aj)
	if aj != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = P
aC:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+8, o+8, 1105085, 1)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if al != 0 {
		goto aD
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
aD:
	m.G0 = o + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bd == 255 {
		az = 0
		goto f
	}
	goto b
v:
	s = c + l
	if uint32(s) <= uint32(c) {
		goto h
	}
	if uint32(l2) < uint32(s) {
		goto c
	}
	if c == 0 {
		goto i
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if -65 < aV {
		goto i
	}
	goto c
j:
	Fn121(m, l1, l2, c, l2, 1100920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	a5 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(a5)
	goto au
aE:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aD = L
	goto ap
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag == -1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag + 1
	goto as
aF:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aF = O
	goto az
aA:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == -1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak + 1
	goto aC
aG:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aH = Q
	goto ae
af:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao == -1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao + 1
	goto ah
aH:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aJ = S
	goto O
P:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if as == -1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as + 1
	goto R
aI:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aL = U
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw == -1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw + 1
	goto G
aJ:
	az = t
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto aJ
}
func Fn1167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, aK, b, am, an, aL, ao, z, aM, ap, p, aN, A, P, Q, q int32
	var aO, B, R, S, t, i, e, aq, T, f, C, D, E, ar, aP, aQ int32
	var U, aR, V, as, at, aS, F, W, au, aT, X, aU, Y, aV, Z, u int32
	var G, aW, av, v, aX, aY, aw, aZ, ax, k, a0, ay, r, a1, H, aa int32
	var ab, w, j, g, az, ac, h, I, J, K, aA, a2, a3, ad, a4, ae int32
	var aB, aC, a5, L, af, aD, a6, ag, a7, ah, a8, ai, x, N, a9, aE int32
	var y, ba, bb, aF, bc, aG, l, bd, aH, s, be, O, aj, ak int32
	var n, c, bf, bg, aI, o, d, bh, bi, aJ int64
	al = 0
	aK = m.G0
	b = aK - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am < al {
		goto x
	}
	an = 21
y:
	switch an + -12 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
	}
	aL = m.G0
	ao = 16
	z = aL - ao
	m.G0 = z
	Fn1266(m, z, l1)
	a = m.M
	aM = Fn1556(m, z, b+47, 1103516)
	a = m.M
	m.G0 = z + ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
c:
	m.G0 = b + 48
	return
C:
	w = b + 12
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto l
	}
	az = g + -7
	if uint32(g) < uint32(az) {
		goto D
	}
	ac = az
E:
	h = 0
F:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	J = base.I32_extend8_s(I)
	if J < 0 {
		goto G
	}
	if ((j+3)&-4-j-h)&3 != 0 {
		goto H
	}
	if uint32(ac) <= uint32(h) {
		x = h
		goto m
	}
	K = h
I:
	aA = j + K
	a2 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if (a2|a3)&-2139062144 != 0 {
		x = K
		goto m
	}
	ad = K + 8
	if uint32(ad) < uint32(ac) {
		K = ad
		goto I
	}
	x = ad
m:
	if uint32(g) <= uint32(x) {
		y = x
		goto d
	}
	N = x
J:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(j+N))))
	if a9 < 0 {
		y = N
		goto d
	}
	aE = N + 1
	if g != aE {
		N = aE
		goto J
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
K:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ba != 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	bb = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bb)
	aF = b + 24
	bc = m.G0
	aG = 48
	l = bc - aG
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1103516
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 47
	bh = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bi
	aJ = 32
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aJ)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aJ)%64) | base.I64_extend_i32_u(l+16)
	bd = Fn1553(m, 1049406, l+32)
	a = m.M
	m.G0 = l + aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	goto c
B:
	t = b + 12
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto n
	}
	aq = e + -7
	if uint32(e) < uint32(aq) {
		goto M
	}
	T = aq
N:
	f = 0
O:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i+f))))
	D = base.I32_extend8_s(C)
	if D < 0 {
		goto P
	}
	if ((i+3)&-4-i-f)&3 != 0 {
		goto Q
	}
	if uint32(T) <= uint32(f) {
		u = f
		goto o
	}
	E = f
R:
	ar = i + E
	aP = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if (aP|aQ)&-2139062144 != 0 {
		u = E
		goto o
	}
	U = E + 8
	if uint32(U) < uint32(T) {
		E = U
		goto R
	}
	u = U
o:
	if uint32(e) <= uint32(u) {
		v = u
		goto e
	}
	G = u
S:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(i+G))))
	if aW < 0 {
		v = G
		goto e
	}
	av = G + 1
	if e != av {
		G = av
		goto S
	}
n:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
T:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX != 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aY = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aY)
	aw = b + 24
	aZ = m.G0
	ax = 48
	k = aZ - ax
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1103516
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 47
	bf = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bg
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aI)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aI)%64) | base.I64_extend_i32_u(k+16)
	a0 = Fn1553(m, 1049406, k+32)
	a = m.M
	m.G0 = k + ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0
	goto c
A:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q < 0 {
		R = al
		goto p
	}
	if q != 0 {
		goto V
	}
	S = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto c
z:
	ap = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p < ap {
		P = ap
		goto r
	}
	if p != 0 {
		goto W
	}
	Q = 1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto c
x:
	an = am ^ -2147483648
	goto y
X:
	if p == 0 {
		Q = A
		goto s
	}
	base.MemoryCopy(m, A, aN, p)
	Q = A
	goto s
r:
	if P == 0 {
		goto Y
	}
	Fn34(m, P, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = Fn1865(m, p)
	a = m.M
	if A != 0 {
		goto X
	}
	P = 1
	goto r
Y:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if q == 0 {
		S = B
		goto q
	}
	base.MemoryCopy(m, B, aO, q)
	S = B
	goto q
p:
	if R == 0 {
		goto aa
	}
	Fn34(m, R, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = Fn1865(m, q)
	a = m.M
	if B != 0 {
		goto Z
	}
	R = 1
	goto p
aa:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	T = 0
	goto N
e:
	if uint32(v) < uint32(e) {
		f = v
		goto O
	}
	goto n
Q:
	v = f + 1
	goto e
P:
	n = 1103806595072
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))))
	switch aR + -2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		c = n
	}
a:
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto T
h:
	v = Z + 1
	goto e
f:
	Y = f + 2
	if uint32(e) <= uint32(Y) {
		c = 0
		goto a
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(i+Y))))
	if aV <= -65 {
		Z = Y
		goto h
	}
	c = 2203318222848
	goto a
ae:
	W = int32(*(*int8)(unsafe.Add(a, uint32(i+at))))
	switch C + -240 {
	case 0:
		goto af
	default:
	case 4:
		goto ag
	}
	if 2 < uint32((D+15)&255) {
		c = n
		goto a
	}
	if W < -64 {
		goto i
	}
	c = n
	goto a
ah:
	F = int32(*(*int8)(unsafe.Add(a, uint32(i+as))))
	switch C + -224 {
	case 0:
		goto ai
	default:
	case 13:
		goto aj
	}
	if uint32((D+31)&255) < 12 {
		goto ak
	}
	if D&-2 != -18 {
		c = n
		goto a
	}
	if F < -64 {
		goto f
	}
	c = n
	goto a
al:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(i+V))))
	if -65 < aS {
		c = n
		goto a
	}
	Z = V
	goto h
ad:
	at = f + 1
	if uint32(at) < uint32(e) {
		goto ae
	}
	c = 0
	goto a
ac:
	as = f + 1
	if uint32(as) < uint32(e) {
		goto ah
	}
	c = 0
	goto a
ab:
	V = f + 1
	if uint32(V) < uint32(e) {
		goto al
	}
	c = 0
	goto a
aj:
	if -97 < F {
		c = n
		goto a
	}
	goto f
ai:
	if F&-32 == -96 {
		goto f
	}
	c = n
	goto a
ak:
	if F < -64 {
		goto f
	}
	c = n
	goto a
i:
	au = f + 2
	if uint32(au) < uint32(e) {
		goto am
	}
	c = 0
	goto a
ag:
	if -113 < W {
		c = n
		goto a
	}
	goto i
af:
	if uint32((W+112)&255) < 48 {
		goto i
	}
	c = n
	goto a
am:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(i+au))))
	if !(aT <= -65) {
		c = 2203318222848
		goto a
	}
	X = f + 3
	if uint32(e) <= uint32(X) {
		c = 0
		goto a
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(i+X))))
	if aU < -64 {
		Z = X
		goto h
	}
	c = 3302829850624
	goto a
U:
	ay = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r < ay {
		aa = ay
		goto t
	}
	if r != 0 {
		goto an
	}
	ab = 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto c
ao:
	if r == 0 {
		ab = H
		goto u
	}
	base.MemoryCopy(m, H, a1, r)
	ab = H
	goto u
t:
	if aa == 0 {
		goto ap
	}
	Fn34(m, aa, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = Fn1865(m, r)
	a = m.M
	if H != 0 {
		goto ao
	}
	aa = 1
	goto t
ap:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ac = 0
	goto E
d:
	if uint32(y) < uint32(g) {
		h = y
		goto F
	}
	goto l
H:
	y = h + 1
	goto d
G:
	o = 1103806595072
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[10]))))
	switch a4 + -2 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
		d = o
	}
b:
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = d | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto K
j:
	y = ai + 1
	goto d
g:
	ah = h + 2
	if uint32(g) <= uint32(ah) {
		d = 0
		goto b
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(j+ah))))
	if a8 <= -65 {
		ai = ah
		goto j
	}
	d = 2203318222848
	goto b
at:
	af = int32(*(*int8)(unsafe.Add(a, uint32(j+aC))))
	switch I + -240 {
	case 0:
		goto au
	default:
	case 4:
		goto av
	}
	if 2 < uint32((J+15)&255) {
		d = o
		goto b
	}
	if af < -64 {
		goto k
	}
	d = o
	goto b
aw:
	L = int32(*(*int8)(unsafe.Add(a, uint32(j+aB))))
	switch I + -224 {
	case 0:
		goto ax
	default:
	case 13:
		goto ay
	}
	if uint32((J+31)&255) < 12 {
		goto az
	}
	if J&-2 != -18 {
		d = o
		goto b
	}
	if L < -64 {
		goto g
	}
	d = o
	goto b
aA:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(j+ae))))
	if -65 < a5 {
		d = o
		goto b
	}
	ai = ae
	goto j
as:
	aC = h + 1
	if uint32(aC) < uint32(g) {
		goto at
	}
	d = 0
	goto b
ar:
	aB = h + 1
	if uint32(aB) < uint32(g) {
		goto aw
	}
	d = 0
	goto b
aq:
	ae = h + 1
	if uint32(ae) < uint32(g) {
		goto aA
	}
	d = 0
	goto b
ay:
	if -97 < L {
		d = o
		goto b
	}
	goto g
ax:
	if L&-32 == -96 {
		goto g
	}
	d = o
	goto b
az:
	if L < -64 {
		goto g
	}
	d = o
	goto b
k:
	aD = h + 2
	if uint32(aD) < uint32(g) {
		goto aB
	}
	d = 0
	goto b
av:
	if -113 < af {
		d = o
		goto b
	}
	goto k
au:
	if uint32((af+112)&255) < 48 {
		goto k
	}
	d = o
	goto b
aB:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(j+aD))))
	if !(a6 <= -65) {
		d = 2203318222848
		goto b
	}
	ag = h + 3
	if uint32(g) <= uint32(ag) {
		d = 0
		goto b
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(j+ag))))
	if a7 < -64 {
		ai = ag
		goto j
	}
	d = 3302829850624
	goto b
L:
	aH = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s < aH {
		aj = aH
		goto v
	}
	if s != 0 {
		goto aC
	}
	ak = 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto c
aD:
	if s == 0 {
		ak = O
		goto w
	}
	base.MemoryCopy(m, O, be, s)
	ak = O
	goto w
v:
	if aj == 0 {
		goto aE
	}
	Fn34(m, aj, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = Fn1865(m, s)
	a = m.M
	if O != 0 {
		goto aD
	}
	aj = 1
	goto v
aE:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, s, B, c, R, S, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, T, U, bz, V int32
	var f, bA, bB, C, W, X, Y, Z, t, aa, bC, bD, bE, bF, ab, ac int32
	var ad, ae, D, af, bG, n, E, e, F, l, ag, bH, bI, ah, bJ, ai int32
	var g, bK, bL, aj, G, ak, u, al, bM, bN, am, v, bO, bP, d, an int32
	var H, ao, ap, aq, ar, w, as, bQ, bR, bS, bT, at, au, av, aw, I int32
	var ax, bU, o, h, J, ay, az, aA, aB, x, aC, bV, bW, bX, bY, aD int32
	var aE, aF, aG, K, aH, bZ, p, aI, b0, aJ, b1, b2, aK, b3, aL, i int32
	var b4, b5, j, L, aM, aN, aO, aP, y, aQ, b6, b7, b8, b9, aR, aS int32
	var aT, aU, N, aV, ca, q, k, O, aW, aX, aY, aZ, z, a0, cb, cc int32
	var cd, ce, a1, a2, a3, a4, P, a5, cf, r, a6, Q, a7, A, a8, cg int32
	var ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, a9, cw int64
	var cx, cy, cz, cA, ba, bb, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, bc, cM, cN int64
	var cO float32
	var cP float64
	bd = m.G0
	b = bd - 112
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < 0 {
		goto n
	}
	B = 21
o:
	if uint32(B+-12) < 2 {
		goto p
	}
	if B == 21 {
		goto q
	}
	c = b + 80
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R < 0 {
		goto r
	}
	S = 21
s:
	switch S {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16, 17:
		T = 8
		goto l
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 21:
		goto L
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(be)
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bf)
a:
	U = b + 80
	bz = m.G0
	V = 48
	f = bz - V
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1104160
	cu = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cv
	a9 = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(a9)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(a9)%64) | base.I64_extend_i32_u(f+16)
	bA = Fn1553(m, 1049437, f+32)
	a = m.M
	m.G0 = f + V
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < 0 {
		goto M
	}
	W = 21
N:
	switch W {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto O
	case 14:
		goto P
	case 17, 19:
		goto Q
	case 20:
		goto R
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto S
	}
	Z = Y
	t = X
T:
	Fn1061(m, t)
	a = m.M
	Fn1061(m, t+16)
	a = m.M
	aa = Z + -1
	if aa != 0 {
		Z = aa
		t = t + 32
		goto T
	}
S:
	if C == 0 {
		goto b
	}
	n = X
g:
	Fn1867(m, n)
	a = m.M
b:
	m.G0 = b + 112
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	Fn1240(m, l0, b+80)
	a = m.M
	goto b
n:
	B = s ^ -2147483648
	goto o
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	F = e + E<<5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if E == 0 {
		goto m
	}
	l = e + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == -1 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	cw = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	cx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	if E != 1 {
		goto U
	}
	v = l
V:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	bO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == v {
		goto W
	}
	d = v
	an = int32(uint32(F-v) >> 5)
X:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H < 0 {
		goto Y
	}
	ao = 21
Z:
	switch ao {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto aa
	case 14:
		goto ab
	case 17, 19:
		goto ac
	case 20:
		goto ad
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq == 0 {
		goto ae
	}
	ar = aq
	w = ap
af:
	Fn1061(m, w)
	a = m.M
	Fn1061(m, w+16)
	a = m.M
	as = ar + -1
	if as != 0 {
		ar = as
		w = w + 32
		goto af
	}
ae:
	if H == 0 {
		goto c
	}
	o = ap
h:
	Fn1867(m, o)
	a = m.M
c:
	h = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J < 0 {
		goto ag
	}
	ay = 21
ah:
	switch ay {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
	case 12:
		goto ai
	case 14:
		goto aj
	case 17, 19:
		goto ak
	case 20:
		goto al
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aA == 0 {
		goto am
	}
	aB = aA
	x = az
an:
	Fn1061(m, x)
	a = m.M
	Fn1061(m, x+16)
	a = m.M
	aC = aB + -1
	if aC != 0 {
		aB = aC
		x = x + 32
		goto an
	}
am:
	if J == 0 {
		goto d
	}
	p = az
i:
	Fn1867(m, p)
	a = m.M
d:
	aI = an + -1
	if aI != 0 {
		d = d + 32
		an = aI
		goto X
	}
W:
	if s != 0 {
		Fn1868(m, e)
		a = m.M
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cJ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	Fn1240(m, l0, b+80)
	a = m.M
	goto b
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	goto a
L:
	T = 11
	goto l
K:
	by = 10
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
	goto a
J:
	bx = 9
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bx)
	goto a
I:
	bw = 7
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bw)
	goto a
H:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ct
	bv = 6
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bv)
	goto a
G:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cs
	bu = 6
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bu)
	goto a
F:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cr
	bt = 5
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	goto a
E:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cq
	bs = 5
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bs)
	goto a
D:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bq
	br = 4
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(br)
	goto a
C:
	cP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cP
	bp = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bp)
	goto a
B:
	cO = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_promote_f32(cO)
	bo = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bo)
	goto a
A:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cp
	bn = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bn)
	goto a
z:
	co = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = co
	bm = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	goto a
y:
	cn = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cn
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto a
x:
	cm = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cm
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bk)
	goto a
w:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cl
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bj)
	goto a
v:
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ck
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bi)
	goto a
u:
	cj = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cj
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
	goto a
t:
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ci
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bg)
	goto a
r:
	S = R ^ -2147483648
	goto s
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad == 0 {
		goto ao
	}
	ae = ad
	D = ac
ap:
	Fn1061(m, D)
	a = m.M
	af = ae + -1
	if af != 0 {
		ae = af
		D = D + 16
		goto ap
	}
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bG == 0 {
		goto b
	}
	n = ac
	goto g
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, ab)
	a = m.M
	n = ab
	goto g
P:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bE == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bF
	goto g
O:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bC == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bD
	goto g
M:
	W = C ^ -2147483648
	goto N
aq:
	aJ = b + 80
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b1 == -1 {
		goto ar
	}
	Fn1061(m, aJ)
	a = m.M
	Fn1061(m, b+96)
	a = m.M
ar:
	b2 = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(b2)
	aK = b + 80
	b3 = m.G0
	aL = 48
	i = b3 - aL
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1104136
	cK = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cL
	bc = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bc)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bc)%64) | base.I64_extend_i32_u(i+16)
	b4 = Fn1553(m, 1049406, i+32)
	a = m.M
	m.G0 = i + aL
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b4
	j = b + 32
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L < 0 {
		goto as
	}
	aM = 21
at:
	switch aM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto au
	case 14:
		goto av
	case 17, 19:
		goto aw
	case 20:
		goto ax
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aO == 0 {
		goto ay
	}
	aP = aO
	y = aN
az:
	Fn1061(m, y)
	a = m.M
	Fn1061(m, y+16)
	a = m.M
	aQ = aP + -1
	if aQ != 0 {
		aP = aQ
		y = y + 32
		goto az
	}
ay:
	if L == 0 {
		goto e
	}
	q = aN
j:
	Fn1867(m, q)
	a = m.M
e:
	k = b + 16
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O < 0 {
		goto aA
	}
	aW = 21
aB:
	switch aW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto aC
	case 14:
		goto aD
	case 17, 19:
		goto aE
	case 20:
		goto aF
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aY == 0 {
		goto aG
	}
	aZ = aY
	z = aX
aH:
	Fn1061(m, z)
	a = m.M
	Fn1061(m, z+16)
	a = m.M
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		z = z + 32
		goto aH
	}
aG:
	if O == 0 {
		goto f
	}
	r = aX
k:
	Fn1867(m, r)
	a = m.M
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a6 == Q {
		goto aI
	}
	a7 = int32(uint32(a6-Q) >> 5)
	A = Q
aJ:
	Fn1061(m, A)
	a = m.M
	Fn1061(m, A+16)
	a = m.M
	a8 = a7 + -1
	if a8 != 0 {
		a7 = a8
		A = A + 32
		goto aJ
	}
aI:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cg == 0 {
		goto aK
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn1867(m, ch)
	a = m.M
aK:
	goto b
U:
	am = e + 64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	bb = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	cB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	if base.I32_wrap_i64(bb) != -1 {
		goto aq
	}
	v = am
	goto V
m:
	bI = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bI)
	ah = b + 80
	bJ = m.G0
	ai = 48
	g = bJ - ai
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1104136
	cz = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cA
	ba = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ba)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ba)%64) | base.I64_extend_i32_u(g+16)
	bK = Fn1553(m, 1049406, g+32)
	a = m.M
	m.G0 = g + ai
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj == G {
		goto aL
	}
	ak = int32(uint32(aj-G) >> 5)
	u = G
aM:
	Fn1061(m, u)
	a = m.M
	Fn1061(m, u+16)
	a = m.M
	al = ak + -1
	if al != 0 {
		ak = al
		u = u + 32
		goto aM
	}
aL:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM == 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn1867(m, bN)
	a = m.M
aN:
	goto b
ad:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av == 0 {
		goto aO
	}
	aw = av
	I = au
aP:
	Fn1061(m, I)
	a = m.M
	ax = aw + -1
	if ax != 0 {
		aw = ax
		I = I + 16
		goto aP
	}
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bU == 0 {
		goto c
	}
	o = au
	goto h
ac:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1061(m, at)
	a = m.M
	o = at
	goto h
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bS == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = bT
	goto h
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bQ == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = bR
	goto h
Y:
	ao = H ^ -2147483648
	goto Z
al:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aF == 0 {
		goto aQ
	}
	aG = aF
	K = aE
aR:
	Fn1061(m, K)
	a = m.M
	aH = aG + -1
	if aH != 0 {
		aG = aH
		K = K + 16
		goto aR
	}
aQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bZ == 0 {
		goto d
	}
	p = aE
	goto i
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, aD)
	a = m.M
	p = aD
	goto i
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bX == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = bY
	goto i
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bV == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = bW
	goto i
ag:
	ay = J ^ -2147483648
	goto ah
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aT == 0 {
		goto aS
	}
	aU = aT
	N = aS
aT:
	Fn1061(m, N)
	a = m.M
	aV = aU + -1
	if aV != 0 {
		aU = aV
		N = N + 16
		goto aT
	}
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ca == 0 {
		goto e
	}
	q = aS
	goto j
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn1061(m, aR)
	a = m.M
	q = aR
	goto j
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b8 == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = b9
	goto j
au:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b6 == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = b7
	goto j
as:
	aM = L ^ -2147483648
	goto at
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 == 0 {
		goto aU
	}
	a4 = a3
	P = a2
aV:
	Fn1061(m, P)
	a = m.M
	a5 = a4 + -1
	if a5 != 0 {
		a4 = a5
		P = P + 16
		goto aV
	}
aU:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cf == 0 {
		goto f
	}
	r = a2
	goto k
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, a1)
	a = m.M
	r = a1
	goto k
aD:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cd == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = ce
	goto k
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cb == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = cc
	goto k
aA:
	aW = O ^ -2147483648
	goto aB
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, h, r, s, af, t, l, ag, ah, u, ai, v, w, aj, x, e int32
	var ak, al, y, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var z, A, az, B, f, aA, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, d, D, aP, E, aQ, aR, aS, F, aT, aU, aV int32
	var aW, aX, aY, G, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, g int32
	var H, ba, I, bb, bc, bd, J, be, bf, bg, bh, bi, bj, K, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, b, L, bw, i, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, N, b1, b2, O int32
	var c, P, b3, j, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, Q, cy, cz, R, o, S, T, U, V, n, W, cA, cB, cC int32
	var cD, X, Y, Z, aa, p, ab, cE, k int32
	var cF, cG, ac, q, cH, cI, ad int64
	ae = m.G0
	h = ae - 32
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < 0 {
		goto o
	}
	s = 21
p:
	switch s + -1 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	}
	af = m.G0
	t = 16
	l = af - t
	m.G0 = l
	Fn1266(m, l, l1)
	a = m.M
	ag = Fn1556(m, l, h+31, 1103624)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = l + t
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
h:
	m.G0 = h + 32
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < 0 {
		goto w
	}
	S = 21
x:
	switch S {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto y
	case 14:
		goto z
	case 17, 19:
		goto A
	case 20:
		goto B
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto C
	}
	V = U
	n = T
D:
	Fn1061(m, n)
	a = m.M
	Fn1061(m, n+16)
	a = m.M
	W = V + -1
	if W != 0 {
		V = W
		n = n + 32
		goto D
	}
C:
	if o == 0 {
		goto i
	}
	k = T
j:
	Fn1867(m, k)
	a = m.M
i:
	goto h
v:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = m.G0
	j = b3 - 16
	m.G0 = j
	switch P + -3 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	case 3:
		goto G
	}
a:
	Fn31(m, j+4, c, P)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cz = Fn1233(m, Q, cy, 1102524, 7)
	a = m.M
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cz
	if cx < R {
		goto d
	}
	Fn1867(m, Q)
	a = m.M
d:
	m.G0 = j + 16
	goto c
u:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = m.G0
	i = bw - 16
	m.G0 = i
	switch L + -3 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	case 3:
		goto J
	}
b:
	Fn31(m, i+4, b, L)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = Fn1233(m, N, b1, 1102524, 7)
	a = m.M
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b2
	if b0 < O {
		goto e
	}
	Fn1867(m, N)
	a = m.M
e:
	m.G0 = i + 16
	if bv == 0 {
		goto h
	}
	Fn1868(m, b)
	a = m.M
	goto h
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch H + -3 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	case 3:
		goto M
	}
k:
	br = Fn1233(m, g, H, 1102524, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bs)
m:
	goto c
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch D + -3 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	case 3:
		goto P
	}
l:
	a6 = Fn1233(m, d, D, 1102524, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a7)
n:
	if aO == 0 {
		goto h
	}
	Fn1868(m, d)
	a = m.M
	goto h
r:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 6 < uint64(q) {
		goto Q
	}
	switch base.I32_wrap_i64(q) {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	goto c
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch u {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	default:
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(u)
	v = 8
	w = h + v
	aj = m.G0
	x = 48
	e = aj - x
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1102604
	cF = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cG
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ac)%64) | base.I64_extend_i32_u(e+v)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ac)%64) | base.I64_extend_i32_u(e+16)
	ak = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	goto c
o:
	s = r ^ -2147483648
	goto p
ad:
	aw = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aw)
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	goto c
ac:
	au = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(au)
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(av)
	goto c
ab:
	as = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	goto c
aa:
	aq = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
	goto c
Z:
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ao)
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	goto c
Y:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(am)
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(an)
	goto c
X:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	goto c
W:
	aM = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aM)
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aN)
	goto c
V:
	aK = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	goto c
U:
	aI = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aI)
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	goto c
T:
	aG = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aG)
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	goto c
S:
	aE = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aF)
	goto c
R:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aC)
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aD)
	goto c
Q:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = q
	z = 8
	A = h + z
	az = m.G0
	B = 48
	f = az - B
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1102604
	cH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cI
	ad = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ad)%64) | base.I64_extend_i32_u(f+z)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ad)%64) | base.I64_extend_i32_u(f+16)
	aA = Fn1553(m, 1049406, f+32)
	a = m.M
	m.G0 = f + B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	goto c
f:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a9)
	goto n
ae:
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a8)
	goto f
af:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if (a4^25964|(a5^116))&65535 == 0 {
		goto ae
	}
	goto l
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if a1^1651335532|(a2^24932) != 0 {
		goto l
	}
	a3 = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a3)
	goto f
N:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	F = d + 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if (aS^28265|(aT^116))&65535 != 0 {
		goto ag
	}
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aU)
	goto f
O:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 1701667182 {
		E = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(E)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ != 1819242338 {
		goto l
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aR)
	goto f
ag:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if (aV^29811|(aW^114))&65535 == 0 {
		aX = 3
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aX)
		goto f
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	G = d + 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if (aY^28769|(aZ^112))&65535 != 0 {
		goto af
	}
	a0 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a0)
	goto f
g:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bu)
	goto m
ah:
	bt = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bt)
	goto g
ai:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if (bp^25964|(bq^116))&65535 == 0 {
		goto ah
	}
	goto k
M:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if bm^1651335532|(bn^24932) != 0 {
		goto k
	}
	bo = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bo)
	goto g
K:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	J = g + 2
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if (bd^28265|(be^116))&65535 != 0 {
		goto aj
	}
	bf = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bf)
	goto g
L:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba == 1701667182 {
		I = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if bb != 1819242338 {
		goto k
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bc)
	goto g
aj:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if (bg^29811|(bh^114))&65535 == 0 {
		bi = 3
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bi)
		goto g
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	K = g + 2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if (bj^28769|(bk^112))&65535 != 0 {
		goto ai
	}
	bl = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bl)
	goto g
J:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bT != 108 {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bU != 97 {
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bV != 109 {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bW != 98 {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bX != 100 {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if bY != 97 {
		goto b
	}
	bZ = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bZ)
	goto e
H:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bG + -97 {
	case 0:
		goto ak
	default:
		goto b
	case 8:
		goto al
	case 11:
		goto am
	case 18:
		goto an
	}
I:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bx + -98 {
	case 0:
	default:
		goto b
	case 12:
		goto ao
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bC != 111 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bD != 111 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bE != 108 {
		goto b
	}
	bF = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bF)
	goto e
ao:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if by != 97 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bz != 109 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bA != 101 {
		goto b
	}
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bB)
	goto e
am:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bQ != 101 {
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bR != 116 {
		goto b
	}
	bS = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bS)
	goto e
ak:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bN != 112 {
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bO != 112 {
		goto b
	}
	bP = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bP)
	goto e
an:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bK != 116 {
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bL != 114 {
		goto b
	}
	bM = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bM)
	goto e
al:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bH != 110 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bI != 116 {
		goto b
	}
	bJ = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bJ)
	goto e
G:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq != 108 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cr != 97 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cs != 109 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ct != 98 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cu != 100 {
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cv != 97 {
		goto a
	}
	cw = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cw)
	goto d
E:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch cd + -97 {
	case 0:
		goto ap
	default:
		goto a
	case 8:
		goto aq
	case 11:
		goto ar
	case 18:
		goto as
	}
F:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch b4 + -98 {
	case 0:
	default:
		goto a
	case 12:
		goto at
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b9 != 111 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ca != 111 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cb != 108 {
		goto a
	}
	cc = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cc)
	goto d
at:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b5 != 97 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if b6 != 109 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if b7 != 101 {
		goto a
	}
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b8)
	goto d
ar:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cn != 101 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if co != 116 {
		goto a
	}
	cp = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cp)
	goto d
ap:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck != 112 {
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cl != 112 {
		goto a
	}
	cm = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cm)
	goto d
as:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ch != 116 {
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ci != 114 {
		goto a
	}
	cj = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cj)
	goto d
aq:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ce != 110 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cf != 116 {
		goto a
	}
	cg = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cg)
	goto d
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z == 0 {
		goto au
	}
	aa = Z
	p = Y
av:
	Fn1061(m, p)
	a = m.M
	ab = aa + -1
	if ab != 0 {
		aa = ab
		p = p + 16
		goto av
	}
au:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cE == 0 {
		goto i
	}
	k = Y
	goto j
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, X)
	a = m.M
	k = X
	goto j
z:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cC == 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = cD
	goto j
y:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cA == 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = cB
	goto j
w:
	S = o ^ -2147483648
	goto x
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, d, aj, e, ak, f, b, al, g int32
	var h int64
	i = m.G0
	c = i - 16
	m.G0 = c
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
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = 8
	ak = m.G0
	f = 32
	b = ak - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1102368
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(h)%64) | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(h)%64) | base.I64_extend_i32_u(b)
	al = Fn1273(m, 1049341, b+16)
	a = m.M
	m.G0 = b + f
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	if !(ai < g) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Z != 105 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aa != 110 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ab != 115 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ac != 116 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ad != 97 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ae != 110 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if af != 99 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ag != 101 {
		goto a
	}
	ah = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	goto b
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T != 99 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 111 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if V != 110 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if W != 115 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if X != 116 {
		goto a
	}
	Y = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Y)
	goto b
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 116 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L != 121 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if N != 112 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if O != 101 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if P != 100 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if Q != 101 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if R != 102 {
		goto a
	}
	S = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(S)
	goto b
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch r + -97 {
	case 0:
		goto h
	default:
		goto a
	case 4:
		goto i
	case 8:
		goto j
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch j + -100 {
	case 0:
		goto k
	default:
		goto a
	case 18:
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if o != 97 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if p != 114 {
		goto a
	}
	q = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	goto b
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if k != 101 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if l != 102 {
		goto a
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if E != 120 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if F != 112 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if G != 111 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if H != 114 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if I != 116 {
		goto a
	}
	J = 1792
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(J)
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if y != 109 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if z != 112 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if B != 114 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if C != 116 {
		goto a
	}
	D = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
	goto b
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if s != 115 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if t != 115 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if u != 117 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if v != 109 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if w != 101 {
		goto a
	}
	x = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	goto b
}
func Fn1243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, as, F, at, au, n, G, av, w int32
	var aw, h, H, ax, I, J, x, ay, az, aA, aB, aC, aD, aE, K, aF int32
	var L, d, aG, aH, N, aI, O, e, aJ, s, aK, aL, aM, aN, P, aO int32
	var aP, Q, aQ, R, f, aR, aS, S, aT, T, g, aU, i, aV, aW, aX int32
	var aY, U, aZ, a0, o, V, a1, y, a2, j, W, a3, X, Y, z, a4 int32
	var a5, a6, a7, a8, a9, c, t, A, Z, ba, bb, B, aa, C, bc, bd int32
	var D, ab, E, be, u, bf, bg, bh, bi, bj, bk, bl, bm, ac, p, ad int32
	var bn, bo, k, bp, l, ae int32
	var af, q, bq, br, ag, bs, bt, ah, ai, r, bu, bv, aj, bw, bx, ak int64
	var v, by, bz int64
	al = m.G0
	b = al - 48
	m.G0 = b
	Fn1147(m, b, l1)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if am != 1 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = an
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
d:
	m.G0 = b + 48
	return
k:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ao != 1 {
		goto m
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ap&255 == 110 {
		goto n
	}
m:
	Fn1147(m, b+8, l1)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aq != 1 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = ar
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	ad = b + 24
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(a0)
	if aZ != 1 {
		goto e
	}
	o = l1 + 12
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V == -1 {
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if y != V {
		goto i
	}
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = W << 1
	Y = 8
	if uint32(Y) < uint32(X) {
		goto r
	}
	z = Y
s:
	Fn28(m, j+4, W, a3, z)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a4 != 1 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if as != 1 {
		goto p
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if F&255 != 45 {
		goto u
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(au)
	if at != 1 {
		goto f
	}
	n = l1 + 12
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G == -1 {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != G {
		goto j
	}
	aw = m.G0
	h = aw - 16
	m.G0 = h
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = H << 1
	J = 8
	if uint32(J) < uint32(I) {
		goto v
	}
	x = J
w:
	Fn28(m, h+4, H, ax, x)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ay != 1 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto d
c:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aX == 0 {
		goto y
	}
	U = i
z:
	l = U
	goto a
u:
	if uint32((F+-48)&255) < 10 {
		goto A
	}
	s = Fn1245(m, l1, b+47, 1100704)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aM == 0 {
		goto B
	}
	P = s
C:
	l = P
	goto a
f:
	Fn1244(m, b+8, l1, 0)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if af != -1 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = aD
	goto a
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aC+w))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w + 1
	goto f
v:
	x = I
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aB
	m.G0 = h + 16
	goto j
D:
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	switch base.I32_wrap_i64(af) {
	default:
	case 1:
		v = q
		goto b
	case 2:
		goto E
	}
	aE = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	K = b + 24
	aF = m.G0
	L = 48
	d = aF - L
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 47
	bq = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = br
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ag)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ag)%64) | base.I64_extend_i32_u(d+16)
	aG = Fn1553(m, 1049437, d+32)
	a = m.M
	m.G0 = d + L
	i = aG
	goto c
E:
	if -1 < q {
		v = q
		goto b
	}
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	N = b + 24
	aI = m.G0
	O = 48
	e = aI - O
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 47
	bs = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bt
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ah)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ah)%64) | base.I64_extend_i32_u(e+16)
	aJ = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + O
	i = aJ
	goto c
A:
	Fn1244(m, b+8, l1, 1)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ai != -1 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = aO
	goto a
B:
	aN = Fn1544(m, s, aK, aL)
	a = m.M
	Fn1867(m, s)
	a = m.M
	P = aN
	goto C
F:
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	switch base.I32_wrap_i64(ai) {
	default:
	case 1:
		v = r
		goto b
	case 2:
		goto G
	}
	aP = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Q = b + 24
	aQ = m.G0
	R = 48
	f = aQ - R
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 47
	bu = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bv
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aj)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aj)%64) | base.I64_extend_i32_u(f+16)
	aR = Fn1553(m, 1049437, f+32)
	a = m.M
	m.G0 = f + R
	i = aR
	goto c
G:
	if -1 < r {
		v = r
		goto b
	}
	aS = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	S = b + 24
	aT = m.G0
	T = 48
	g = aT - T
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1100704
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 47
	bw = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bx
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ak)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ak)%64) | base.I64_extend_i32_u(g+16)
	aU = Fn1553(m, 1049406, g+32)
	a = m.M
	m.G0 = g + T
	i = aU
	goto c
y:
	aY = Fn1544(m, i, aV, aW)
	a = m.M
	Fn1867(m, i)
	a = m.M
	U = aY
	goto z
e:
	a9 = m.G0
	c = a9 - 32
	m.G0 = c
	t = l1 + 12
	A = 1103532
	Z = 3
H:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bb)
	if ba != 1 {
		goto I
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == -1 {
		u = B
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if C != aa {
		goto J
	}
	Fn32(m, t)
	a = m.M
J:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bc+C))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C + 1
	u = B
g:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if u&255 == bf {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bi = Fn1544(m, c+8, bg, bh)
	a = m.M
	p = bi
h:
	m.G0 = c + 32
	if p != 0 {
		ae = p
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(a8+y))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y + 1
	goto e
r:
	z = X
	goto s
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a7
	m.G0 = j + 16
	goto i
L:
	p = 0
	goto h
K:
	ac = Z + -1
	if ac != 0 {
		A = A + 1
		Z = ac
		goto H
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bm = Fn1544(m, c+8, bk, bl)
	a = m.M
	p = bm
	goto h
N:
	by = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	bj = Fn1550(m, c+8)
	a = m.M
	p = bj
	goto h
I:
	Fn1053(m, c+24, l1+24)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch bd + -254 {
	case 0:
		goto M
	case 1:
	default:
		goto N
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if ab == -1 {
		u = D
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != ab {
		goto O
	}
	Fn32(m, t)
	a = m.M
O:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(be+E))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = E + 1
	u = D
	goto g
P:
	l = k
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bn
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bp
	bz = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bz
	goto P
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aS, aT, an, b, q, aU, i, aV, J, ao, K, aW, aX, L, ap, N int32
	var aY, B, aZ, a0, a1, a2, a3, a4, a5, a6, x, a7, a8, y, f, e int32
	var aq, O, d, C, D, E, ar, a9, ba, P, bb, Q, as, at, bc, F int32
	var R, au, bd, S, be, T, bf, U, z, G, bg, av, A, bh, aw, ax int32
	var r, bi, s, bj, bk, j, bl, V, ay, W, bm, bn, X, az, Y, bo int32
	var H, bp, bq, br, bs, bt, bu, bv, bw, bx, by, aA, aB, bz, bA, t int32
	var bB, aC, Z, bC, aD, aa, bD, aE, ab, bE, aF, ac, bF, aG, ad, bG int32
	var aH, ae, bH, aI, af, bI, aJ, ag, bJ, aK, ah, bK, n, o, bL, p int32
	var aL, bM, aM, aN, ai, bN, bO, bP, bQ, k, g, bR, u, bS, bT, l int32
	var bU, aj, aO, ak, bV, bW, al, aP, am, bX, I, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, aQ, aR, b7, b8, v, b9, w int32
	var ca, h, c, cb, cc, cd, ce, cf, cg int64
	aS = 0
	aT = m.G0
	an = 32
	b = aT - an
	m.G0 = b
	q = b + 20
	aU = m.G0
	i = aU - an
	m.G0 = i
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(aS)
	if aV != 1 {
		goto t
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == -1 {
		B = J
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K != ao {
		goto u
	}
	Fn32(m, l1)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(aW+K))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K + 1
	B = J
g:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(B)
l:
	m.G0 = i + 32
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a6 != 0 {
		goto m
	}
v:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if x == 92 {
		goto w
	}
	if x != 34 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		goto n
	}
	aq = e + -7
	if uint32(e) < uint32(aq) {
		goto y
	}
	O = aq
z:
	d = 0
A:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	D = base.I32_extend8_s(C)
	if D < 0 {
		goto B
	}
	if ((f+3)&-4-f-d)&3 != 0 {
		goto C
	}
	if uint32(O) <= uint32(d) {
		z = d
		goto o
	}
	E = d
D:
	ar = f + E
	a9 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if (a9|ba)&-2139062144 != 0 {
		z = E
		goto o
	}
	P = E + 8
	if uint32(P) < uint32(O) {
		E = P
		goto D
	}
	z = P
o:
	if uint32(e) <= uint32(z) {
		A = z
		goto e
	}
	G = z
E:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f+G))))
	if bg < 0 {
		A = G
		goto e
	}
	av = G + 1
	if e != av {
		G = av
		goto E
	}
n:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
F:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh != 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15
	aw = 20
	ax = b + aw
	r = Fn1864(m, aw)
	a = m.M
	if r != 0 {
		goto H
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ca = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ca
	a4 = Fn1550(m, i+8)
	a = m.M
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a4
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a2 = Fn1544(m, i+8, a0, a1)
	a = m.M
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a2
	goto l
t:
	Fn1053(m, i+24, l1+12)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	switch aX + -254 {
	case 0:
		goto J
	case 1:
	default:
		goto I
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap == -1 {
		B = L
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != ap {
		goto K
	}
	Fn32(m, l1)
	a = m.M
K:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(aY+N))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N + 1
	B = L
	goto g
p:
	m.G0 = b + 32
	return
G:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto p
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16
	aQ = 20
	aR = b + aQ
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = Fn1864(m, aQ)
	a = m.M
	if v != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = b6
	goto d
q:
	u = b + 20
	bS = 0
	bT = m.G0
	l = bT - 32
	m.G0 = l
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(bS)
	if bU != 1 {
		goto N
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO == -1 {
		I = aj
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak != aO {
		goto O
	}
	Fn32(m, l1)
	a = m.M
O:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(bV+ak))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak + 1
	I = aj
h:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(I)
r:
	m.G0 = l + 32
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if b5 == 0 {
		goto v
	}
	goto m
b:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(bR+g))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto q
c:
	bL = m.G0
	p = bL - 16
	m.G0 = p
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = aL << 1
	aN = 8
	if uint32(aN) < uint32(aM) {
		goto P
	}
	ai = aN
Q:
	Fn28(m, p+4, aL, bM, ai)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bN != 1 {
		goto R
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, bO, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32(x) < 32 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah != bK {
		k = x
		g = ah
		goto b
	}
	n = x
	o = ah
	goto c
w:
	s = b + 20
	bj = 0
	bk = m.G0
	j = bk - 32
	m.G0 = j
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(bj)
	if bl != 1 {
		goto S
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay == -1 {
		H = V
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W != ay {
		goto T
	}
	Fn32(m, l1)
	a = m.M
T:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(bm+W))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W + 1
	H = V
i:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(H)
s:
	m.G0 = j + 32
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bw != 1 {
		goto U
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = bx
	goto d
y:
	O = 0
	goto z
e:
	if uint32(A) < uint32(e) {
		d = A
		goto A
	}
	goto n
C:
	A = d + 1
	goto e
B:
	h = 1103806595072
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))))
	switch bb + -2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	goto F
j:
	A = U + 1
	goto e
f:
	T = d + 2
	if uint32(e) <= uint32(T) {
		c = 0
		goto a
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	if bf <= -65 {
		U = T
		goto j
	}
	c = 2203318222848
	goto a
Y:
	R = int32(*(*int8)(unsafe.Add(a, uint32(f+at))))
	switch C + -240 {
	case 0:
		goto Z
	default:
	case 4:
		goto aa
	}
	if 2 < uint32((D+15)&255) {
		c = h
		goto a
	}
	if R < -64 {
		goto k
	}
	c = h
	goto a
ab:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f+as))))
	switch C + -224 {
	case 0:
		goto ac
	default:
	case 13:
		goto ad
	}
	if uint32((D+31)&255) < 12 {
		goto ae
	}
	if D&-2 != -18 {
		c = h
		goto a
	}
	if F < -64 {
		goto f
	}
	c = h
	goto a
af:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+Q))))
	if -65 < bc {
		c = h
		goto a
	}
	U = Q
	goto j
X:
	at = d + 1
	if uint32(at) < uint32(e) {
		goto Y
	}
	c = 0
	goto a
W:
	as = d + 1
	if uint32(as) < uint32(e) {
		goto ab
	}
	c = 0
	goto a
V:
	Q = d + 1
	if uint32(Q) < uint32(e) {
		goto af
	}
	c = 0
	goto a
ad:
	if -97 < F {
		c = h
		goto a
	}
	goto f
ac:
	if F&-32 == -96 {
		goto f
	}
	c = h
	goto a
ae:
	if F < -64 {
		goto f
	}
	c = h
	goto a
k:
	au = d + 2
	if uint32(au) < uint32(e) {
		goto ag
	}
	c = 0
	goto a
aa:
	if -113 < R {
		c = h
		goto a
	}
	goto k
Z:
	if uint32((R+112)&255) < 48 {
		goto k
	}
	c = h
	goto a
ag:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(f+au))))
	if !(bd <= -65) {
		c = 2203318222848
		goto a
	}
	S = d + 3
	if uint32(e) <= uint32(S) {
		c = 0
		goto a
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(f+S))))
	if be < -64 {
		U = S
		goto j
	}
	c = 3302829850624
	goto a
ah:
	w = r
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a8
	bi = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bi
	cb = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(r))) = cb
	goto ah
ai:
	cc = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cc
	bu = Fn1550(m, j+8)
	a = m.M
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bu
	goto s
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bs = Fn1544(m, j+8, bq, br)
	a = m.M
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bs
	goto s
S:
	Fn1053(m, j+24, l1+12)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	switch bn + -254 {
	case 0:
		goto aj
	case 1:
	default:
		goto ai
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if az == -1 {
		H = X
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y != az {
		goto ak
	}
	Fn32(m, l1)
	a = m.M
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(bo+Y))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y + 1
	H = X
	goto i
U:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	switch by + -34 {
	case 0:
		goto al
	default:
	case 13:
		goto am
	case 58:
		goto an
	case 64:
		goto ao
	case 68:
		goto ap
	case 76:
		goto aq
	case 80:
		goto ar
	case 82:
		goto as
	case 83:
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12
	aA = 20
	aB = b + aA
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = Fn1864(m, aA)
	a = m.M
	if t != 0 {
		goto au
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aK = Fn1054(m, l1, l2)
	a = m.M
	if aK == 0 {
		goto q
	}
	w = aK
	goto d
as:
	aJ = 9
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag == bJ {
		n = aJ
		o = ag
		goto c
	}
	k = aJ
	g = ag
	goto b
ar:
	aI = 13
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af == bI {
		n = aI
		o = af
		goto c
	}
	k = aI
	g = af
	goto b
aq:
	aH = 10
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae == bH {
		n = aH
		o = ae
		goto c
	}
	k = aH
	g = ae
	goto b
ap:
	aG = 12
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad == bG {
		n = aG
		o = ad
		goto c
	}
	k = aG
	g = ad
	goto b
ao:
	aF = 8
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac == bF {
		n = aF
		o = ac
		goto c
	}
	k = aF
	g = ac
	goto b
am:
	aE = 47
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == bE {
		n = aE
		o = ab
		goto c
	}
	k = aE
	g = ab
	goto b
an:
	aD = 92
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa == bD {
		n = aD
		o = aa
		goto c
	}
	k = aD
	g = aa
	goto b
al:
	aC = 34
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z == bC {
		n = aC
		o = Z
		goto c
	}
	k = aC
	g = Z
	goto b
av:
	w = t
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bz
	bB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bB
	cd = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cd
	goto av
aw:
	k = n
	g = o
	goto b
P:
	ai = aM
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bQ
	m.G0 = p + 16
	goto aw
ax:
	ce = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ce
	b3 = Fn1550(m, l+8)
	a = m.M
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b3
	goto r
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b1 = Fn1544(m, l+8, bZ, b0)
	a = m.M
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b1
	goto r
N:
	Fn1053(m, l+24, l1+12)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	switch bW + -254 {
	case 0:
		goto ay
	case 1:
	default:
		goto ax
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+25)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP == -1 {
		I = al
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am != aP {
		goto az
	}
	Fn32(m, l1)
	a = m.M
az:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(bX+am))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am + 1
	I = al
	goto h
aA:
	w = v
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b7
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b9
	cf = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v))) = cf
	goto aA
}
func Fn1259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ab, b, ac, ad, ae, af, ag, A, B, C, ah, ai, g, aj, D int32
	var ak, al, h, am, E, l, an, ao, ap, aq, F, ar, as, k, G, H int32
	var q, at, e, I, au, J, K, r, av, aw, ax, ay, az, s, aA, aB int32
	var aC, aD, L, aE, aF, aG, aH, t, aI, n, aJ, f, u, N, aK, O int32
	var v, P, aL, aM, aN, aO, aP, aQ, aR, Q, aS, aT, o, i, R, aU int32
	var S, aV, aW, c, aX, aY, aZ, T, a0, a1, a2, a3, p, U, V, a4 int32
	var w, a5, W, X, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, Y int32
	var bh, d, bi, bj, bk, bl, Z, bm, x, y, j, bn, bo, bp, bq, aa int32
	var br, bs int64
	z = 0
	ab = m.G0
	b = ab - 48
	m.G0 = b
	Fn1147(m, b+36, l1)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if ac != 1 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = ad
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
b:
	m.G0 = b + 48
	return
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(as)
	if ar != 1 {
		s = z
		goto d
	}
	k = l1 + 12
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == -1 {
		s = z
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != G {
		goto g
	}
	at = m.G0
	e = at - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = I << 1
	K = 8
	if uint32(K) < uint32(J) {
		goto o
	}
	r = K
p:
	Fn28(m, e+4, I, au, r)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = Fn1245(m, l1, b+47, 1103608)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ap == 0 {
		goto s
	}
	F = l
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto b
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if ae != 1 {
		goto u
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if af != 91 {
		goto r
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	A = ag + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(A)
	if A&255 != 0 {
		goto n
	}
	B = 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = b + B
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto v
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	D = b + 24
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto w
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	br = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(g))) = br
	goto x
y:
	E = h
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	bs = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bs
	goto y
s:
	aq = Fn1544(m, l, an, ao)
	a = m.M
	Fn1867(m, l)
	a = m.M
	F = aq
	goto t
d:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17179869184
	Fn1146(m, b+36, b+16)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aB != 0 {
		goto h
	}
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if aC != 1 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1260(m, b+8, aD)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE != 1 {
		goto B
	}
	Q = L
C:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aS != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, aT)
		a = m.M
	}
	o = -1
	i = Q
	R = s
D:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	S = 1
	aV = aU + S
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(aV)
	aW = m.G0
	c = aW - 32
	m.G0 = c
	Fn1147(m, c+4, l1)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX != S {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = aY
a:
	m.G0 = c + 32
	if o == -1 {
		goto F
	}
	if d == 0 {
		goto G
	}
	if o != 0 {
		x = d
		y = i
		goto e
	}
	j = d
i:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bp == 0 {
		goto H
	}
	aa = j
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	goto b
g:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(az+q))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q + 1
	s = H
	goto d
o:
	r = J
	goto p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay
	m.G0 = e + 16
	goto g
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q = aR
	goto C
B:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != aI {
		goto j
	}
	n = b + 24
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	u = 4
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = N << 1
	if uint32(u) < uint32(O) {
		goto J
	}
	v = u
K:
	P = 4
	Fn433(m, f+u, N, aK, v, P, P)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL != 1 {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aM, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = aH
	i = aG
	R = aF
	goto D
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aP+t<<2))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 1
	Fn1146(m, b+36, b+16)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aQ == 0 {
		goto z
	}
	goto h
J:
	v = O
	goto K
L:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aO
	m.G0 = f + 16
	goto j
E:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aZ != 1 {
		goto M
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if T == 93 {
		goto N
	}
	if T == 44 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 22
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a2 = Fn1544(m, c+20, a0, a1)
	a = m.M
	d = a2
	goto a
k:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn1062(m, X, bh)
	a = m.M
	d = Y
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 22
	be = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bg = Fn1544(m, c+20, be, bf)
	a = m.M
	Y = bg
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bd = Fn1544(m, c+20, bb, bc)
	a = m.M
	d = bd
	goto a
O:
	W = 12
	Fn1056(m, l1+W)
	a = m.M
	Fn1147(m, c+W, l1)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if X == 1 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if a6 != 1 {
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if a7&255 != 93 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ba = Fn1544(m, c+20, a8, a9)
	a = m.M
	Y = ba
	goto k
N:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(p)
	if a3 != 1 {
		d = p
		goto a
	}
	U = l1 + 12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == -1 {
		d = p
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != V {
		goto P
	}
	Fn32(m, U)
	a = m.M
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(a5+w))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w + 1
	d = p
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
e:
	Fn1868(m, y)
	a = m.M
	j = x
	goto i
F:
	if d == 0 {
		j = i
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bi {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		x = i
		y = d
		goto e
	}
c:
	x = i
	y = d
	goto e
R:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl != 3 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.T0[bm].(func(*base.Module, int32))(m, Z)
	a = m.M
	goto c
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1868(m, bk)
	a = m.M
	goto c
H:
	bq = Fn1544(m, j, bn, bo)
	a = m.M
	Fn1867(m, j)
	a = m.M
	aa = bq
	goto I
}
func Fn1260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, u, aa, ab, ac, v, ad, ae, q, w, af, s, ag, l, x int32
	var ah, y, z, t, ai, aj, ak, al, am, an, ao, A, ap, B, c, aq int32
	var ar, C, as, D, d, at, au, E, av, F, e, aw, r, ax, ay, az int32
	var aA, G, H, aB, aC, I, aD, J, f, aE, aF, K, aG, L, g, aH int32
	var aI, N, aJ, O, h, aK, i, aL, aM, aN, aO, P, Q, aP, aQ, n int32
	var aR, j, k int32
	var R, o, aS, aT, S, aU, aV, T, aW, aX, U, V, p, aY, aZ, W int64
	var a0, a1, X, a2, a3, Y, a4 int64
	Z = m.G0
	b = Z - 48
	m.G0 = b
	Fn1147(m, b+8, l1)
	a = m.M
	u = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa != u {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = ab
	k = u
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 48
	return
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ac != 1 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if v&255 != 45 {
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ae)
	if ad != 1 {
		goto c
	}
	q = l1 + 12
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if w == -1 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s != w {
		goto d
	}
	ag = m.G0
	l = ag - 16
	m.G0 = l
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	y = x << 1
	z = 8
	if uint32(z) < uint32(y) {
		goto j
	}
	t = z
k:
	Fn28(m, l+4, x, ah, t)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ai != 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = base.I32_wrap_i64(p)
	k = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	Q = b + 24
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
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
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aN == 0 {
		goto n
	}
	P = i
o:
	j = P
	k = 1
	goto a
i:
	if uint32((v+-48)&255) < 10 {
		goto p
	}
	r = Fn1245(m, l1, b+47, 1100720)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if az == 0 {
		goto q
	}
	G = r
r:
	j = G
	k = 1
	goto a
c:
	Fn1244(m, b+8, l1, 0)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if R != -1 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = an
	k = 1
	goto a
d:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(am+s))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s + 1
	goto c
j:
	t = y
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = al
	m.G0 = l + 16
	goto d
s:
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	switch base.I32_wrap_i64(R) {
	default:
	case 1:
		goto t
	case 2:
		goto u
	}
	ao = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	A = b + 24
	ap = m.G0
	B = 48
	c = ap - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1100720
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	aS = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	S = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(S)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(S)%64) | base.I64_extend_i32_u(c+16)
	aq = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + B
	i = aq
	goto b
f:
	j = base.I32_wrap_i64(o)
	k = 0
	goto a
u:
	if uint64(o) < 4294967296 {
		goto f
	}
	au = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	E = b + 24
	av = m.G0
	F = 48
	e = av - F
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1100720
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 47
	aW = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	U = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(U)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(U)%64) | base.I64_extend_i32_u(e+16)
	aw = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + F
	i = aw
	goto b
t:
	if uint64(o) < 4294967296 {
		goto f
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	C = b + 24
	as = m.G0
	D = 48
	d = as - D
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1100720
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 47
	aU = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV
	T = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(T)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(T)%64) | base.I64_extend_i32_u(d+16)
	at = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + D
	i = at
	goto b
p:
	H = 1
	Fn1244(m, b+8, l1, H)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if V != -1 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = aB
	k = H
	goto a
q:
	aA = Fn1544(m, r, ax, ay)
	a = m.M
	Fn1867(m, r)
	a = m.M
	G = aA
	goto r
v:
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	switch base.I32_wrap_i64(V) {
	default:
	case 1:
		goto w
	case 2:
		goto x
	}
	aC = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	I = b + 24
	aD = m.G0
	J = 48
	f = aD - J
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1100720
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 47
	aY = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aZ
	W = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(W)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(W)%64) | base.I64_extend_i32_u(f+16)
	aE = Fn1553(m, 1049437, f+32)
	a = m.M
	m.G0 = f + J
	i = aE
	goto b
x:
	if uint64(p) < 4294967296 {
		goto e
	}
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	N = b + 24
	aJ = m.G0
	O = 48
	h = aJ - O
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1100720
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 47
	a2 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a3
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(Y)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(Y)%64) | base.I64_extend_i32_u(h+16)
	aK = Fn1553(m, 1049406, h+32)
	a = m.M
	m.G0 = h + O
	i = aK
	goto b
w:
	if uint64(p) < 4294967296 {
		goto e
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	K = b + 24
	aG = m.G0
	L = 48
	g = aG - L
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1100720
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 47
	a0 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a1
	X = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(X)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(X)%64) | base.I64_extend_i32_u(g+16)
	aH = Fn1553(m, 1049406, g+32)
	a = m.M
	m.G0 = g + L
	i = aH
	goto b
n:
	aO = Fn1544(m, i, aL, aM)
	a = m.M
	Fn1867(m, i)
	a = m.M
	P = aO
	goto o
y:
	j = n
	k = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aR
	a4 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(n))) = a4
	goto y
}
func Fn1274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, h, u, v, ak, w, o, al, am, x, an, y, z, ao, A, d int32
	var ap, aq, B, ar, as, at, au, av, C, D, aw, E, e, ax, ay, F int32
	var az, aA, aB, aC, i, aD, G, aE, H, aF, I, aG, aH, aI, aJ, J int32
	var f, aK, aL, q, l, K, aM, L, aN, N, aO, aP, aQ, aR, aS, O int32
	var g, aT, aU, aV, aW, aX, b, P, aY, j, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, Q, bm, bn, R, c, S, bo, k, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var T, bM, bN, U, r, V, W, X, Y, p, Z, bO, bP, bQ, bR, aa int32
	var ab, ac, ad, s, ae, bS, n int32
	var bT, bU, af, t, bV, bW, ag, bX, ah, bY, ai int64
	aj = m.G0
	h = aj - 32
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < 0 {
		goto m
	}
	v = 21
n:
	switch v + -1 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	}
	ak = m.G0
	w = 16
	o = ak - w
	m.G0 = o
	Fn1266(m, o, l1)
	a = m.M
	al = Fn1556(m, o, h+31, 1104296)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = o + w
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
d:
	m.G0 = h + 32
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < 0 {
		goto u
	}
	V = 21
v:
	switch V {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto w
	case 14:
		goto x
	case 17, 19:
		goto y
	case 20:
		goto z
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto A
	}
	Y = X
	p = W
B:
	Fn1061(m, p)
	a = m.M
	Fn1061(m, p+16)
	a = m.M
	Z = Y + -1
	if Z != 0 {
		Y = Z
		p = p + 32
		goto B
	}
A:
	if r == 0 {
		goto e
	}
	n = W
f:
	Fn1867(m, n)
	a = m.M
e:
	goto d
t:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = m.G0
	k = bo - 16
	m.G0 = k
	switch S + -6 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
a:
	Fn31(m, k+4, c, S)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = Fn1233(m, T, bM, 1102272, 3)
	a = m.M
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bN
	if bL < U {
		goto g
	}
	Fn1867(m, T)
	a = m.M
g:
	m.G0 = k + 16
	goto c
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = m.G0
	j = aY - 16
	m.G0 = j
	switch P + -6 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
b:
	Fn31(m, j+4, b, P)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = Fn1233(m, Q, bm, 1102272, 3)
	a = m.M
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	if bl < R {
		goto h
	}
	Fn1867(m, Q)
	a = m.M
h:
	m.G0 = j + 16
	if aX == 0 {
		goto d
	}
	Fn1868(m, b)
	a = m.M
	goto d
r:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K + -6 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
i:
	aS = m.G0
	O = 32
	g = aS - O
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1102272
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(ai)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(ai)%64) | base.I64_extend_i32_u(g)
	aT = Fn1273(m, 1049341, g+16)
	a = m.M
	m.G0 = g + O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aU)
	goto c
q:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch G + -6 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	}
j:
	aJ = m.G0
	J = 32
	f = aJ - J
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1102272
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(ah)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(ah)%64) | base.I64_extend_i32_u(f)
	aK = Fn1273(m, 1049341, f+16)
	a = m.M
	m.G0 = f + J
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	q = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	if aD == 0 {
		goto d
	}
	Fn1868(m, i)
	a = m.M
	goto d
p:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint64(t) {
		goto K
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1:
		goto L
	case 2:
		goto M
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	goto c
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch x {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(x)
	y = 8
	z = h + y
	ao = m.G0
	A = 48
	d = ao - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1102320
	bT = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	af = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(af)%64) | base.I64_extend_i32_u(d+y)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(af)%64) | base.I64_extend_i32_u(d+16)
	ap = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aq)
	goto c
m:
	v = u ^ -2147483648
	goto n
P:
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(at)
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(au)
	goto c
O:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ar)
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	goto c
N:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto c
M:
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aB)
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	goto c
L:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(az)
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	goto c
K:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = t
	C = 8
	D = h + C
	aw = m.G0
	E = 48
	e = aw - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1102320
	bV = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bW
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ag)%64) | base.I64_extend_i32_u(e+C)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ag)%64) | base.I64_extend_i32_u(e+16)
	ax = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ay)
	goto c
l:
	q = 0
	goto k
Q:
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aL)
	goto l
R:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aH^1869641829|(aI^29810) == 0 {
		goto Q
	}
	goto j
J:
	bX = *(*int64)(unsafe.Add(a, uint32(i)))
	if bX != 7305804385369681513 {
		goto j
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aG)
	goto l
I:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	H = i + 4
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aE^1869639017|(aF^29810) != 0 {
		goto R
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
	q = I
	goto k
S:
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aV)
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	goto c
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aQ^1869641829|(aR^29810) == 0 {
		goto S
	}
	goto i
H:
	bY = *(*int64)(unsafe.Add(a, uint32(l)))
	if bY != 7305804385369681513 {
		goto i
	}
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aO)
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aP)
	goto c
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	L = l + 4
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aM^1869639017|(aN^29810) != 0 {
		goto T
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	goto c
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc != 105 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bd != 110 {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if be != 115 {
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bf != 116 {
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bg != 97 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if bh != 110 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if bi != 99 {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if bj != 101 {
		goto b
	}
	bk = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bk)
	goto h
E:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aZ + -101 {
	case 0:
	default:
		goto b
	case 4:
		goto U
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a6 != 120 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if a7 != 112 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if a8 != 111 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a9 != 114 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ba != 116 {
		goto b
	}
	bb = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bb)
	goto h
U:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a0 != 109 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if a1 != 112 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if a2 != 111 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a3 != 114 {
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a4 != 116 {
		goto b
	}
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a5)
	goto h
D:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bC != 105 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bD != 110 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bE != 115 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bF != 116 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bG != 97 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bH != 110 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bI != 99 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bJ != 101 {
		goto a
	}
	bK = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bK)
	goto g
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bp + -101 {
	case 0:
	default:
		goto a
	case 4:
		goto V
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw != 120 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bx != 112 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if by != 111 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bz != 114 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bA != 116 {
		goto a
	}
	bB = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bB)
	goto g
V:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bq != 109 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if br != 112 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bs != 111 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bt != 114 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bu != 116 {
		goto a
	}
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bv)
	goto g
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		goto W
	}
	ad = ac
	s = ab
X:
	Fn1061(m, s)
	a = m.M
	ae = ad + -1
	if ae != 0 {
		ad = ae
		s = s + 16
		goto X
	}
W:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bS == 0 {
		goto e
	}
	n = ab
	goto f
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, aa)
	a = m.M
	n = aa
	goto f
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bQ == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bR
	goto f
w:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bO == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = bP
	goto f
u:
	V = r ^ -2147483648
	goto v
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var L, b, N, c, O, P, j, Q, R, S, T, t, U, k, V, W int32
	var X, l, u, v, w, x, y, z, A, Y, Z, B, n, C, D, E int32
	var F, G, aa, o, H, ab, I, ac, p, J, e, ad, q, ae, af, ag int32
	var r, ah, ai, f, d int32
	var aj, ak, g, K, s, h, i, al, am, an int64
	L = m.G0
	b = L - 48
	m.G0 = b
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N == 1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if O == 1 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(P-j) < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 44
	*(*uint8)(unsafe.Add(a, uint32(Q+j))) = uint8(R)
c:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(T)
	t = Fn1151(m, c, l1, l2)
	a = m.M
	if t != 0 {
		d = t
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(U-k) < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = 58
	*(*uint8)(unsafe.Add(a, uint32(V+k))) = uint8(W)
g:
	if l3 != 1 {
		goto h
	}
	if uint64(l4) < 10000 {
		n = 20
		h = l4
		goto i
	}
	l = 20
	g = l4
j:
	u = b + l
	v = -4
	K = 10000
	s = base.I64_div_u_s(g, K)
	w = base.I32_wrap_i64(g - s*K)
	x = 65535
	y = 100
	z = base.I32_div_u_s(w&x, y)
	A = 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(A)%32))+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(u+v))) = uint16(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32((w-z*y)&x<<(uint(A)%32))+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(u+-2))) = uint16(Z)
	B = l + v
	if 99999999 < uint64(g) {
		l = B
		g = s
		goto j
	}
	n = B
	h = s
i:
	if uint64(h) <= 99 {
		o = n
		i = h
		goto k
	}
	C = n + -2
	D = base.I32_wrap_i64(h)
	E = 65535
	F = 100
	G = base.I32_div_u_s(D&E, F)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32((D-G*F)&E<<1)+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(b+C))) = uint16(aa)
	o = C
	i = base.I64_extend_i32_u(G)
k:
	if uint64(i) < 10 {
		goto l
	}
	H = o + -2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)<<1)+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(b+H))) = uint16(ab)
	p = H
m:
	J = b + p
	e = 20 - p
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ad-q) <= uint32(e) {
		goto n
	}
	if e == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, ae+q, J, e)
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + e
	d = 0
a:
	m.G0 = b + 48
	return d
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)))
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
d:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1150(m, b+40, c, 1105101, 1)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if S == 255 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	goto b
f:
	Fn1150(m, b+40, c, 1105116, 1)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if X == 255 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	goto b
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ag-r) < 5 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 4
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ah+r))) = 1819047278
	d = 0
	goto a
l:
	I = o + -1
	ac = base.I32_wrap_i64(i) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(ac)
	p = I
	goto m
n:
	Fn1150(m, b+40, c, J, e)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if af == 255 {
		d = 0
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	goto b
q:
	Fn1150(m, b+40, c, 1105095, 4)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ai == 255 {
		d = 0
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	goto b
r:
	d = f
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto r
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, C, c, D, E, o, F, G, H, f, t, u, e, I, J int32
	var v, K, p, w, L, N, O, P, l, Q, R, S, T, g, h, U int32
	var q, V, W, X, i, Y, Z, x, n, y, aa, ab, ac, r, ad, ae int32
	var af, j, z, A, ag, s, ah, ai, aj, k, d int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	B = m.G0
	b = B - 32
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if D == 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(E-o) < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 44
	*(*uint8)(unsafe.Add(a, uint32(F+o))) = uint8(G)
b:
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(J)
	v = Fn1151(m, c, l1, l2)
	a = m.M
	if v != 0 {
		d = v
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(K-p) < 2 {
		goto e
	}
	w = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = 58
	*(*uint8)(unsafe.Add(a, uint32(L+p))) = uint8(N)
	l = w
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(Q-l) < 2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 91
	*(*uint8)(unsafe.Add(a, uint32(R+l))) = uint8(S)
h:
	if l4 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(U-q) < 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(V+q))) = uint8(W)
k:
	d = 0
a:
	m.G0 = b + 32
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	t = b + 16
	u = 0
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto l
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1150(m, b+8, c, 1105101, 1)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H == 255 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b+16)))
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = f
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto n
o:
	d = e
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	I = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	am = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	goto o
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b+16)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1150(m, b+8, c, 1105116, 1)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if O != 255 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = P
	goto f
g:
	Fn1150(m, b+8, c, 1105099, 1)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T == 255 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b+16)))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto r
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d = g
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto s
t:
	d = h
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto t
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	x = Fn1151(m, c, Y, Z)
	a = m.M
	if x != 0 {
		d = x
		goto a
	}
	if l4 == 1 {
		goto u
	}
	n = l3 + 16
	y = l4*12 + -12
v:
	aa = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ac-r) < 2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = 44
	*(*uint8)(unsafe.Add(a, uint32(ad+r))) = uint8(ae)
x:
	z = Fn1151(m, c, ab, aa)
	a = m.M
	if z != 0 {
		d = z
		goto a
	}
	A = y + -12
	if A != 0 {
		n = n + 12
		y = A
		goto v
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ag-s) < 2 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 93
	*(*uint8)(unsafe.Add(a, uint32(ah+s))) = uint8(ai)
	d = 0
	goto a
j:
	Fn1150(m, b+8, c, 1105117, 1)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if X == 255 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b+16)))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d = i
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto A
w:
	Fn1150(m, b+8, c, 1105101, 1)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if af == 255 {
		goto x
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b+16)))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	d = j
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto C
y:
	Fn1150(m, b+8, c, 1105117, 1)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aj == 255 {
		d = 0
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b+16)))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	d = k
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto E
}
func Fn1284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bl, b, bm, p, bn, bo, y, bp, j, bq, br, aA, bs, aB, bt, aC int32
	var bu, bv, F, bw, aD, bx, z, by, k, bz, bA, aE, bB, aF, bC, aG int32
	var bD, bE, G, bF, A, bG, l, bH, bI, aH, bJ, aI, bK, aJ, bL, bM int32
	var H, bN, aK, bO, B, bP, n, bQ, bR, aL, bS, aM, bT, aN, bU, bV int32
	var I, bW, C, bX, o, bY, bZ, aO, b0, aP, b1, aQ, b2, b3, J, b4 int32
	var aj, W, ak, b5, c, b6, K, b7, b8, b9, ca, aR, cb, cc, cd, ce int32
	var cf, cg, ch, ci, s, aS, X, al, cj, d, ck, L, cl, cm, cn, co int32
	var aT, cp, cq, cr, cs, ct, cu, cv, cw, t, aU, Y, am, cx, e, cy int32
	var N, cz, cA, cB, cC, aV, cD, cE, cF, cG, cH, cI, cJ, cK, u, aW int32
	var Z, an, cL, f, cM, O, cN, cO, cP, cQ, aX, cR, cS, cT, cU, cV int32
	var cW, cX, cY, v, aY, aZ, aa, cZ, g, c0, P, c1, c2, c3, c4, a0 int32
	var c5, c6, c7, c8, c9, w, a1, ao, da, q, db, dc, dd, de, df, ab int32
	var dg, dh, a2, di, dj, a3, dk, a4, a5, D, dl, ac, dm, h, dn, Q int32
	var do, dp, dq, dr, a6, ds, dt, du, dv, dw, x, dx, dy, a7, ap, a8 int32
	var dz, r, dA, dB, dC, dD, dE, ad, a9, ba, E, dF, i int32
	var bb, dG, R, aq, ae, bc, ar, dH, dI, dJ, bd, dK, S, as, af, be int64
	var at, dL, dM, dN, bf, dO, T, au, ag, bg, av, dP, dQ, dR, bh, dS int64
	var U, aw, ah, bi, ax, dT, dU, dV, bj, dW, V, ay, ai, bk, az, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	_, _, _, _, _ = bq, bz, bH, bQ, bY
	bl = m.G0
	b = bl - 48
	m.G0 = b
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bm != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bn == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bo = m.G0
	y = bo - 16
	m.G0 = y
	bp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	bb = *(*int64)(unsafe.Add(a, _consts[38]))
	if bb != 0 {
		ar = bb
		goto r
	}
	dG = *(*int64)(unsafe.Add(a, _consts[39]))
	R = dG
s:
	if R == -1 {
		goto t
	}
	bq = 0
	aq = R + 1
	ae = *(*int64)(unsafe.Add(a, _consts[39]))
	br = base.B2i32(ae == R)
	if ae == R {
		goto u
	}
	bc = ae
v:
	*(*int64)(unsafe.Add(a, _consts[39])) = bc
	if br == 0 {
		R = ae
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = aq
	ar = aq
r:
	dH = *(*int64)(unsafe.Add(a, uint32(j)))
	if ar == dH {
		goto w
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(aA)
	if aA != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = ar
y:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	Fn1703(m, b+24, y+8, 1105101, 1)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	if aC != 0 {
		goto z
	}
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
z:
	m.G0 = y + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bv == 255 {
		goto i
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b+32)))
	F = Fn1864(m, 20)
	a = m.M
	if F != 0 {
		goto A
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return i
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	a9 = b + 32
	ba = 0
	E = Fn1864(m, 20)
	a = m.M
	if E != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bw)
	aD = Fn1159(m, p, 1101544, 6)
	a = m.M
	if aD != 0 {
		i = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bx = m.G0
	z = bx - 16
	m.G0 = z
	by = *(*int32)(unsafe.Add(a, uint32(b+32)))
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	bd = *(*int64)(unsafe.Add(a, _consts[38]))
	if bd != 0 {
		at = bd
		goto C
	}
	dK = *(*int64)(unsafe.Add(a, _consts[39]))
	S = dK
D:
	if S == -1 {
		goto E
	}
	bz = 0
	as = S + 1
	af = *(*int64)(unsafe.Add(a, _consts[39]))
	bA = base.B2i32(af == S)
	if af == S {
		goto F
	}
	be = af
G:
	*(*int64)(unsafe.Add(a, _consts[39])) = be
	if bA == 0 {
		S = af
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = as
	at = as
C:
	dL = *(*int64)(unsafe.Add(a, uint32(k)))
	if at == dL {
		goto H
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(aE)
	if aE != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = at
J:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	Fn1703(m, b+24, z+8, 1105116, 1)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	if aG != 0 {
		goto K
	}
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
K:
	m.G0 = z + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bE == 255 {
		goto L
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b+32)))
	G = Fn1864(m, 20)
	a = m.M
	if G != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1598(m, 0, y+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bc = aq
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aB == -1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB + 1
	goto y
O:
	i = F
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto O
P:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1598(m, 0, z+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	be = as
	goto G
H:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aF == -1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aF + 1
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bF = m.G0
	A = bF - 16
	m.G0 = A
	bG = *(*int32)(unsafe.Add(a, uint32(b+32)))
	l = *(*int32)(unsafe.Add(a, uint32(bG)))
	bf = *(*int64)(unsafe.Add(a, _consts[38]))
	if bf != 0 {
		av = bf
		goto Q
	}
	dO = *(*int64)(unsafe.Add(a, _consts[39]))
	T = dO
R:
	if T == -1 {
		goto S
	}
	bH = 0
	au = T + 1
	ag = *(*int64)(unsafe.Add(a, _consts[39]))
	bI = base.B2i32(ag == T)
	if ag == T {
		goto T
	}
	bg = ag
U:
	*(*int64)(unsafe.Add(a, _consts[39])) = bg
	if bI == 0 {
		T = ag
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = au
	av = au
Q:
	dP = *(*int64)(unsafe.Add(a, uint32(l)))
	if av == dP {
		goto V
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(aH)
	if aH != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = av
X:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	Fn1703(m, b+24, A+8, 1105100, 1)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aJ
	if aJ != 0 {
		goto Y
	}
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
Y:
	m.G0 = A + 16
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bM == 255 {
		goto Z
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b+32)))
	H = Fn1864(m, 20)
	a = m.M
	if H != 0 {
		goto aa
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	i = G
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto ab
ac:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1598(m, 0, A+15, 1063164, 1126710, 65, 1126744)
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
	bg = au
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aI == -1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aI + 1
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	bN = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bN)
	aK = Fn1159(m, p, 1101649, 5)
	a = m.M
	if aK != 0 {
		i = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bO = m.G0
	B = bO - 16
	m.G0 = B
	bP = *(*int32)(unsafe.Add(a, uint32(b+32)))
	n = *(*int32)(unsafe.Add(a, uint32(bP)))
	bh = *(*int64)(unsafe.Add(a, _consts[38]))
	if bh != 0 {
		ax = bh
		goto ad
	}
	dS = *(*int64)(unsafe.Add(a, _consts[39]))
	U = dS
ae:
	if U == -1 {
		goto af
	}
	bQ = 0
	aw = U + 1
	ah = *(*int64)(unsafe.Add(a, _consts[39]))
	bR = base.B2i32(ah == U)
	if ah == U {
		goto ag
	}
	bi = ah
ah:
	*(*int64)(unsafe.Add(a, _consts[39])) = bi
	if bR == 0 {
		U = ah
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = aw
	ax = aw
ad:
	dT = *(*int64)(unsafe.Add(a, uint32(n)))
	if ax == dT {
		goto ai
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(B)+15)) = uint8(aL)
	if aL != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = ax
ak:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	Fn1703(m, b+24, B+8, 1105116, 1)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aN
	if aN != 0 {
		goto al
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
al:
	m.G0 = B + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bV == 255 {
		goto am
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b+32)))
	I = Fn1864(m, 20)
	a = m.M
	if I != 0 {
		goto an
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	i = H
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto ao
ap:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn1598(m, 0, B+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bi = aw
	goto ah
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aM == -1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aM + 1
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bW = m.G0
	C = bW - 16
	m.G0 = C
	bX = *(*int32)(unsafe.Add(a, uint32(b+32)))
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	bj = *(*int64)(unsafe.Add(a, _consts[38]))
	if bj != 0 {
		az = bj
		goto aq
	}
	dW = *(*int64)(unsafe.Add(a, _consts[39]))
	V = dW
ar:
	if V == -1 {
		goto as
	}
	bY = 0
	ay = V + 1
	ai = *(*int64)(unsafe.Add(a, _consts[39]))
	bZ = base.B2i32(ai == V)
	if ai == V {
		goto at
	}
	bk = ai
au:
	*(*int64)(unsafe.Add(a, _consts[39])) = bk
	if bZ == 0 {
		V = ai
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = ay
	az = ay
aq:
	dX = *(*int64)(unsafe.Add(a, uint32(o)))
	if az == dX {
		goto av
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(aO)
	if aO != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = az
ax:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	Fn1703(m, b+24, C+8, 1105100, 1)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aQ
	if aQ != 0 {
		goto ay
	}
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
ay:
	m.G0 = C + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b3 == 255 {
		goto az
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b+32)))
	J = Fn1864(m, 20)
	a = m.M
	if J != 0 {
		goto aA
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	i = I
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto aB
aC:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1598(m, 0, C+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bk = ay
	goto au
av:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aP == -1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aP + 1
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	b4 = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(b4)
	aj = 16
	W = b + aj
	ak = l1 + aj
	b5 = m.G0
	c = b5 - aj
	m.G0 = c
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if b6 == 1 {
		goto aD
	}
	K = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if b7 == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	Fn1734(m, c, c+8, 1105101, 1)
	a = m.M
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b8 == 255 {
		goto j
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d0
	b9 = Fn1550(m, c+8)
	a = m.M
	s = b9
b:
	m.G0 = c + 16
	if s != 0 {
		i = s
		goto a
	}
	aS = 16
	X = b + aS
	al = l1 + 28
	cj = m.G0
	d = cj - aS
	m.G0 = d
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ck == 1 {
		goto aE
	}
	L = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if cl == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	Fn1734(m, d, d+8, 1105101, 1)
	a = m.M
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cm == 255 {
		goto k
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = d3
	cn = Fn1550(m, d+8)
	a = m.M
	t = cn
c:
	m.G0 = d + 16
	if t != 0 {
		i = t
		goto a
	}
	aU = 16
	Y = b + aU
	am = l1 + 40
	cx = m.G0
	e = cx - aU
	m.G0 = e
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cy == 1 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if cz == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	Fn1734(m, e, e+8, 1105101, 1)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cA == 255 {
		goto l
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d6
	cB = Fn1550(m, e+8)
	a = m.M
	u = cB
d:
	m.G0 = e + 16
	if u != 0 {
		i = u
		goto a
	}
	aW = 16
	Z = b + aW
	an = l1 + 52
	cL = m.G0
	f = cL - aW
	m.G0 = f
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cM == 1 {
		goto aG
	}
	O = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if cN == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	Fn1734(m, f, f+8, 1105101, 1)
	a = m.M
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cO == 255 {
		goto m
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d9
	cP = Fn1550(m, f+8)
	a = m.M
	v = cP
e:
	m.G0 = f + 16
	if v != 0 {
		i = v
		goto a
	}
	aY = Fn1286(m, b+16, l1+64)
	a = m.M
	if aY != 0 {
		i = aY
		goto a
	}
	aZ = 16
	aa = b + aZ
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cZ = m.G0
	g = cZ - aZ
	m.G0 = g
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c0 == 1 {
		goto aH
	}
	P = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if c1 == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	Fn1734(m, g, g+8, 1105101, 1)
	a = m.M
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c2 == 255 {
		goto n
	}
	ee = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ee
	c3 = Fn1550(m, g+8)
	a = m.M
	w = c3
f:
	m.G0 = g + 16
	if w != 0 {
		i = w
		goto a
	}
	a1 = Fn1288(m, b+16, l1+76)
	a = m.M
	if a1 != 0 {
		i = a1
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eh
	ao = b + 32
	da = m.G0
	q = da - 16
	m.G0 = q
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if db == 1 {
		goto aI
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if dc != 0 {
		goto aJ
	}
	ab = 0
o:
	m.G0 = q + 16
	if ab != 0 {
		i = ab
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	a2 = Fn1290(m, b+8, 1101711, 6, dg, dh)
	a = m.M
	if a2 != 0 {
		i = a2
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	a3 = Fn1290(m, b+8, 1101717, 4, di, dj)
	a = m.M
	if a3 != 0 {
		i = a3
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dk != 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	a4 = b + 32
	a5 = 0
	D = Fn1864(m, 20)
	a = m.M
	if D != 0 {
		goto aL
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	i = J
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	goto aM
aD:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(W)+1)) = uint8(ca)
	aR = Fn1159(m, K, 1101654, 6)
	a = m.M
	if aR != 0 {
		s = aR
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	Fn1734(m, c, c+8, 1105116, 1)
	a = m.M
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cb != 255 {
		d1 = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = d1
		cc = Fn1550(m, c+8)
		a = m.M
		s = cc
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cd != -1 {
		ce = *(*int32)(unsafe.Add(a, uint32(ak)+4))
		cf = *(*int32)(unsafe.Add(a, uint32(ak)+8))
		cg = Fn1159(m, K, ce, cf)
		a = m.M
		s = cg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	Fn1734(m, c, c+8, 1105095, 4)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ch == 255 {
		s = 0
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d2
	ci = Fn1550(m, c+8)
	a = m.M
	s = ci
	goto b
aE:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = 2
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(co)
	aT = Fn1159(m, L, 1101660, 18)
	a = m.M
	if aT != 0 {
		t = aT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	Fn1734(m, d, d+8, 1105116, 1)
	a = m.M
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cp != 255 {
		d4 = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = d4
		cq = Fn1550(m, d+8)
		a = m.M
		t = cq
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if cr != -1 {
		cs = *(*int32)(unsafe.Add(a, uint32(al)+4))
		ct = *(*int32)(unsafe.Add(a, uint32(al)+8))
		cu = Fn1159(m, L, cs, ct)
		a = m.M
		t = cu
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	Fn1734(m, d, d+8, 1105095, 4)
	a = m.M
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cv == 255 {
		t = 0
		goto c
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = d5
	cw = Fn1550(m, d+8)
	a = m.M
	t = cw
	goto c
aF:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cC = 2
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(cC)
	aV = Fn1159(m, N, 1101377, 6)
	a = m.M
	if aV != 0 {
		u = aV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	Fn1734(m, e, e+8, 1105116, 1)
	a = m.M
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cD != 255 {
		d7 = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = d7
		cE = Fn1550(m, e+8)
		a = m.M
		u = cE
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	if cF != -1 {
		cG = *(*int32)(unsafe.Add(a, uint32(am)+4))
		cH = *(*int32)(unsafe.Add(a, uint32(am)+8))
		cI = Fn1159(m, N, cG, cH)
		a = m.M
		u = cI
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	Fn1734(m, e, e+8, 1105095, 4)
	a = m.M
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cJ == 255 {
		u = 0
		goto d
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d8
	cK = Fn1550(m, e+8)
	a = m.M
	u = cK
	goto d
aG:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(cQ)
	aX = Fn1159(m, O, 1101678, 11)
	a = m.M
	if aX != 0 {
		v = aX
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	Fn1734(m, f, f+8, 1105116, 1)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cR != 255 {
		ea = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ea
		cS = Fn1550(m, f+8)
		a = m.M
		v = cS
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if cT != -1 {
		cU = *(*int32)(unsafe.Add(a, uint32(an)+4))
		cV = *(*int32)(unsafe.Add(a, uint32(an)+8))
		cW = Fn1159(m, O, cU, cV)
		a = m.M
		v = cW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	Fn1734(m, f, f+8, 1105095, 4)
	a = m.M
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cX == 255 {
		v = 0
		goto e
	}
	eb = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eb
	cY = Fn1550(m, f+8)
	a = m.M
	v = cY
	goto e
aH:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(aa)+1)) = uint8(c4)
	a0 = Fn1159(m, P, 1101697, 9)
	a = m.M
	if a0 != 0 {
		w = a0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	Fn1734(m, g, g+8, 1105116, 1)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c5 != 255 {
		ef = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ef
		c6 = Fn1550(m, g+8)
		a = m.M
		w = c6
		goto f
	}
	if ec == 1 {
		c7 = Fn1177(m, P, ed)
		a = m.M
		w = c7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	Fn1734(m, g, g+8, 1105095, 4)
	a = m.M
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c8 == 255 {
		w = 0
		goto f
	}
	eg = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eg
	c9 = Fn1550(m, g+8)
	a = m.M
	w = c9
	goto f
aI:
	Fn80(m, 1100864, 40, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dd
	Fn1734(m, q, q+8, 1105084, 1)
	a = m.M
	de = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if de == 255 {
		ab = 0
		goto o
	}
	ei = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ei
	df = Fn1550(m, q+8)
	a = m.M
	ab = df
	goto o
aK:
	ac = b + 8
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	el = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	dm = m.G0
	h = dm - 16
	m.G0 = h
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dn == 1 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if do == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	Fn1734(m, h, h+8, 1105101, 1)
	a = m.M
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dp == 255 {
		goto p
	}
	em = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = em
	dq = Fn1550(m, h+8)
	a = m.M
	x = dq
g:
	m.G0 = h + 16
	if x != 0 {
		i = x
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	a7 = Fn1291(m, b+8, dx, dy)
	a = m.M
	if a7 != 0 {
		i = a7
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	ap = b + 32
	a8 = 0
	dz = m.G0
	r = dz - 16
	m.G0 = r
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dA != 0 {
		ad = a8
		goto h
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if dB == 0 {
		ad = a8
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dC
	Fn1734(m, r, r+8, 1105084, 1)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dD == 255 {
		ad = 0
		goto h
	}
	eq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eq
	dE = Fn1550(m, r+8)
	a = m.M
	ad = dE
h:
	m.G0 = r + 16
	i = ad
	goto a
aO:
	i = D
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a5
	dl = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dl
	ej = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ej
	goto aO
aN:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dr = 2
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(dr)
	a6 = Fn1159(m, Q, 1101721, 4)
	a = m.M
	if a6 != 0 {
		x = a6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	Fn1734(m, h, h+8, 1105116, 1)
	a = m.M
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ds != 255 {
		en = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = en
		dt = Fn1550(m, h+8)
		a = m.M
		x = dt
		goto g
	}
	if ek == 1 {
		du = Fn1177(m, Q, el)
		a = m.M
		x = du
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	Fn1734(m, h, h+8, 1105095, 4)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dv == 255 {
		x = 0
		goto g
	}
	eo = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eo
	dw = Fn1550(m, h+8)
	a = m.M
	x = dw
	goto g
aP:
	i = E
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ba
	dF = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dF
	er = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(E))) = er
	goto aP
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var S, b, u, g, j, T, U, V, v, w, d, o, W, X, Y, Z int32
	var aa, x, ab, p, ac, c, y, ad, z, A, q, ae, af, ag, ah, ai int32
	var h, B, aj, r, C, D, E, F, s, k, G, H, I, J, K, e int32
	var ak, L, f, al, i int32
	var am, an, ao, ap, aq, ar int64
	var N, l, O, t, P, Q, n, R float64
	S = m.G0
	b = S - 32
	m.G0 = b
	u = l1 + 24
	g = l1 + 12
	j = 0
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if T != 1 {
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	d = U
	o = 1
c:
	if o == 0 {
		goto h
	}
	if uint32((d+-48)&255) < 10 {
		goto i
	}
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if W != 1 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	r = X
d:
	if (r|32)&255 == 101 {
		goto k
	}
	N = base.F64_convert_i64_u(l3)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	E = l4 >> 31
	F = l4 ^ E - E
	if uint32(F) < 309 {
		I = F
		J = l4
		t = N
		goto l
	}
	s = l4
	l = N
m:
	if base.F64_eq(l, float64(0)) != 0 {
		n = l
		goto e
	}
	if -1 < s {
		goto n
	}
	O = base.F64_div(l, float64(1e+308))
	k = s + 308
	G = k >> 31
	H = k ^ G - G
	if 309 <= uint32(H) {
		s = k
		l = O
		goto m
	}
	I = H
	J = k
	t = O
l:
	P = *(*float64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[40])))
	if -1 < J {
		goto o
	}
	n = base.F64_div(t, P)
e:
	if l2 != 0 {
		goto p
	}
	R = base.F64_neg(n)
q:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 32
	return
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b+16)))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto s
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(B)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aj)
	r = B
	goto d
u:
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b+16)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto v
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1053(m, b+8, u)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch V + -254 {
	case 0:
		d = j
		o = 0
		goto c
	case 1:
	default:
		goto r
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(v)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(w)
	d = v
	o = w
	goto c
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aa)
	if Z != 1 {
		j = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == -1 {
		j = d
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p != x {
		goto f
	}
	ac = m.G0
	c = ac - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = y << 1
	A = 8
	if uint32(A) < uint32(z) {
		goto w
	}
	q = A
x:
	Fn28(m, c+4, y, ad, q)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae != 1 {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, af, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1053(m, b+8, u)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch Y + -254 {
	case 0:
		r = 0
		goto d
	case 1:
		goto t
	default:
		goto u
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(ai+p))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p + 1
	j = d
	goto b
w:
	q = z
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	m.G0 = c + 16
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto z
k:
	Fn1405(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
o:
	Q = base.F64_mul(t, P)
	if base.F64_ne(base.F64_abs(Q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		n = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14
	L = b + 16
	f = Fn1864(m, 20)
	a = m.M
	if f != 0 {
		goto A
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14
	K = b + 16
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	ak = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	ao = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ao
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	al = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	ap = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto E
p:
	R = n
	goto q
}
func Fn1408(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, ao, c, ap, b, I, aq, s, ar, d, J, as, K, L, t, at int32
	var au, av, aw, ax, N, ay, az, O, aA, P, aB, u, aC, aD, Q, aE int32
	var v, aF, e, R, aG, S, T, w, aH, aI, aJ, aK, aL, n, U, V int32
	var x, W, X, aM, y, Y, z, aN, f, Z, aO, aa, ab, A, aP, aQ int32
	var aR, aS, aT, ac, B, aU, g, ad, aV, ae, af, C, aW, aX, aY, aZ int32
	var a0, ag, i, o, r, a1, a2, a3, ah, ai, j, D, E, a4, a5, aj int32
	var a6, F, a7, h, ak, a8, al, am, G, a9, ba, bb, bc, bd, p, an int32
	var be, bf, k, bg, q, l int32
	var bh, bi, bj, bk, bl, bm, bn int64
	H = 0
	ao = m.G0
	c = ao - 32
	m.G0 = c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(H)
	b = l0 + 12
	if ap != 1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I == -1 {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != I {
		goto g
	}
	ar = m.G0
	d = ar - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	L = 8
	if uint32(L) < uint32(K) {
		goto n
	}
	t = L
o:
	Fn28(m, d+4, J, as, t)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at != 1 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, au, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return l
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(V)
	if U != 1 {
		goto q
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W != -1 {
		goto r
	}
	i = x
	o = 1
c:
	if o == 0 {
		goto h
	}
	if 9 < uint32((i+-48)&255) {
		goto h
	}
	r = i
e:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if a1 != 1 {
		goto s
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	j = a2
	D = 1
i:
	E = 0
	if D == E {
		l = E
		goto a
	}
	if 9 < uint32((j+-48)&255) {
		l = E
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a5)
	if a4 != 1 {
		r = j
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == -1 {
		r = j
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != aj {
		goto j
	}
	a7 = m.G0
	h = a7 - 16
	m.G0 = h
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = ak << 1
	am = 8
	if uint32(am) < uint32(al) {
		goto t
	}
	G = am
u:
	Fn28(m, h+4, ak, a8, G)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a9 != 1 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c+8)))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	switch u&255 + -43 {
	case 0, 2:
		goto y
	default:
		goto b
	}
d:
	O = 24
	Fn1053(m, c+O, l0+O)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aA + -254 {
	case 0:
		u = H
		goto f
	case 1:
		goto z
	default:
		goto w
	}
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ax+s))) = uint8(aq)
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ay != N {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	u = az
	goto f
n:
	t = K
	goto o
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	m.G0 = d + 16
	goto g
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(P)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aB)
	u = P
	goto f
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aD)
	if aC != 1 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q == -1 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v != Q {
		goto k
	}
	aF = m.G0
	e = aF - 16
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = R << 1
	T = 8
	if uint32(T) < uint32(S) {
		goto A
	}
	w = T
B:
	Fn28(m, e+4, R, aG, w)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != 1 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(aL+v))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
	goto b
A:
	w = S
	goto B
C:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	m.G0 = e + 16
	goto k
D:
	l = n
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto D
E:
	bm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c+8)))
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto F
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B != W {
		goto l
	}
	aU = m.G0
	g = aU - 16
	m.G0 = g
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = ad << 1
	af = 8
	if uint32(af) < uint32(ae) {
		goto G
	}
	C = af
H:
	Fn28(m, g+4, ad, aV, C)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW != 1 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = 24
	Fn1053(m, c+X, l0+X)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aM + -254 {
	case 0:
		i = U
		o = V
		goto c
	case 1:
	default:
		goto E
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == -1 {
		i = y
		o = 1
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z != Y {
		goto m
	}
	aN = m.G0
	f = aN - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = Z << 1
	ab = 8
	if uint32(ab) < uint32(aa) {
		goto J
	}
	A = ab
K:
	Fn28(m, f+4, Z, aO, A)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aP != 1 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aQ, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(aT+z))) = uint8(y)
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + ac
	i = y
	o = ac
	goto c
J:
	A = aa
	goto K
L:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	m.G0 = f + 16
	goto m
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(a0+B))) = uint8(x)
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + ag
	i = x
	o = ag
	goto c
G:
	C = ae
	goto H
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	m.G0 = g + 16
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	an = c + 8
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c+8)))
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
s:
	Fn1053(m, c+24, l0+24)
	a = m.M
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch a3 + -254 {
	case 0:
		j = r
		D = 0
		goto i
	case 1:
	default:
		goto N
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(ah)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ai)
	j = ah
	D = ai
	goto i
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bd+F))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F + 1
	r = j
	goto e
t:
	G = al
	goto u
v:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	m.G0 = h + 16
	goto j
P:
	l = p
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto P
Q:
	l = k
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = be
	bg = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bg
	bl = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bl
	goto Q
R:
	l = q
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto R
}
func Fn1519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, s, t, n, u, b, E, f, F, v, o, G, w, H, e, l int32
	var x, y, c, I, g, J, z, p, K, A, L, h, d, N, i, O int32
	var B, q, P, C, Q, r, D, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch k + 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	s = -1
	if k == s {
		goto h
	}
	t = s
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	if k != -1 {
		e = k
		goto b
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == -2 {
		goto j
	}
	u = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = u
	if n != u {
		e = n
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = -3
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b == E {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < base.I32_extend8_s(f) {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b + 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	v = F & 63
	o = f & 31
	if 223 < uint32(f) {
		goto k
	}
	e = o<<6 | v
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == -2 {
		goto l
	}
	x = -1
	if l == x {
		goto m
	}
	y = x
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if l != -1 {
		h = l
		goto c
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if -1 < base.I32_extend8_s(g) {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c + 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = J & 63
	p = g & 31
	if 223 < uint32(g) {
		goto o
	}
	h = p<<6 | z
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == N {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = d + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if -1 < base.I32_extend8_s(i) {
		j = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = d + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	B = O & 63
	q = i & 31
	if 223 < uint32(i) {
		goto q
	}
	j = q<<6 | B
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
h:
	t = -2
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b + 3
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	w = v<<6 | G&63
	if !(240 <= uint32(f)) {
		e = w | o<<12
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b + 4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	e = w<<6 | H&63 | o<<18&1835008
	goto b
m:
	y = -2
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c + 3
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	A = z<<6 | K&63
	if !(240 <= uint32(g)) {
		h = A | p<<12
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c + 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	h = A<<6 | L&63 | p<<18&1835008
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == -2 {
		goto a
	}
	D = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = D
	if r == D {
		goto a
	}
	j = r
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = d + 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	C = B<<6 | P&63
	if !(240 <= uint32(i)) {
		j = C | q<<12
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = d + 4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	j = C<<6 | Q&63 | q<<18&1835008
	goto d
}
func Fn1523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, c int32
	var az, aA, aB int64
	var aC float64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch e {
	default:
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(82))<<32 | base.I64_extend_i32_u(b)
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = Fn91(m, g, h, 1060376, b+8)
		a = m.M
		c = i
	case 1:
		az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b))) = az
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b)
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = Fn91(m, j, k, 1060362, b+8)
		a = m.M
		c = l
	case 2:
		aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b))) = aA
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(81))<<32 | base.I64_extend_i32_u(b)
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		p = Fn91(m, n, o, 1060362, b+8)
		a = m.M
		c = p
	case 3:
		aC = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		*(*float64)(unsafe.Add(a, uint32(b))) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(490))<<32 | base.I64_extend_i32_u(b)
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		s = Fn91(m, q, r, 1060311, b+8)
		a = m.M
		c = s
	case 4:
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(491))<<32 | base.I64_extend_i32_u(b)
		u = *(*int32)(unsafe.Add(a, uint32(l1)))
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		w = Fn91(m, u, v, 1060346, b+8)
		a = m.M
		c = w
	case 5:
		aB = *(*int64)(unsafe.Add(a, uint32(l0)+4))
		*(*int64)(unsafe.Add(a, uint32(b))) = aB
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(492))<<32 | base.I64_extend_i32_u(b)
		x = *(*int32)(unsafe.Add(a, uint32(l1)))
		y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		z = Fn91(m, x, y, 1049283, b+8)
		a = m.M
		c = z
	case 6:
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = *(*int32)(unsafe.Add(a, uint32(B)+12))
		D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 1119459, 10)
		a = m.M
		c = D
	case 7:
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		G = *(*int32)(unsafe.Add(a, uint32(F)+12))
		H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 1119469, 10)
		a = m.M
		c = H
	case 8:
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		K = *(*int32)(unsafe.Add(a, uint32(J)+12))
		L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 1119479, 12)
		a = m.M
		c = L
	case 9:
		N = *(*int32)(unsafe.Add(a, uint32(l1)))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		P = *(*int32)(unsafe.Add(a, uint32(O)+12))
		Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 1119491, 14)
		a = m.M
		c = Q
	case 10:
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		T = *(*int32)(unsafe.Add(a, uint32(S)+12))
		U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 1119505, 8)
		a = m.M
		c = U
	case 11:
		V = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		X = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 1119513, 3)
		a = m.M
		c = Y
	case 12:
		Z = *(*int32)(unsafe.Add(a, uint32(l1)))
		aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 1119516, 4)
		a = m.M
		c = ac
	case 13:
		ad = *(*int32)(unsafe.Add(a, uint32(l1)))
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 1119520, 12)
		a = m.M
		c = ag
	case 14:
		ah = *(*int32)(unsafe.Add(a, uint32(l1)))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 1119532, 15)
		a = m.M
		c = ak
	case 15:
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(am)+12))
		ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 1119547, 13)
		a = m.M
		c = ao
	case 16:
		ap = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 1119560, 14)
		a = m.M
		c = as
	case 17:
		at = *(*int32)(unsafe.Add(a, uint32(l1)))
		au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
		ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, at, au, av)
		a = m.M
		c = ay
	}
	m.G0 = b + 16
	return c
}
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, n, B, C, D, x, E, o, F, y, G, H, I, J, K, L int32
	var h, i, ag, j, ah, k, ai, l, aj, p, N, f, d, O, P, g int32
	var Q, R, ak, q, al, am, an, z, S, T, U, V, A, W, X, ao int32
	var Y, Z, aa, ab, r, s, ap, b, t, u, aq, c int32
	var v, ac, ad, w, ae, af int64
	if uint32(l2) < uint32(l3) {
		goto d
	}
	e = 0
	if l3 == e {
		d = e
		goto a
	}
	n = l1 + l3
	if 3 < uint32(l3) {
		goto e
	}
	l = n + -1
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aj == 10 {
		p = l
		goto b
	}
	if uint32(l) <= uint32(l1) {
		d = e
		goto a
	}
	l = l + -1
	goto f
g:
	t = 0
	u = 1120384
	aq = m.G0
	c = aq - 32
	m.G0 = c
	if uint32(l2) < uint32(t) {
		goto h
	}
	if uint32(l2) < uint32(f) {
		goto i
	}
	w = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(t) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = 0
	s = 1120400
	ap = m.G0
	b = ap - 32
	m.G0 = b
	if uint32(l2) < uint32(r) {
		goto k
	}
	if uint32(l2) < uint32(l3) {
		goto l
	}
	v = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(r) <= uint32(l3) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(l1+d) <= uint32(l1) {
		ab = 1
		goto n
	}
	O = 3
	P = d & O
	if uint32(d+-1) < uint32(O) {
		U = l1
		V = 0
		goto o
	}
	g = l1
	Q = d & -4
	R = 0
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = 10
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	z = R + base.B2i32(ak == q) + base.B2i32(al == q) + base.B2i32(am == q) + base.B2i32(an == q)
	S = g + 4
	T = Q + -4
	if T != 0 {
		g = S
		Q = T
		R = z
		goto p
	}
	if P == 0 {
		aa = z
		goto q
	}
	U = S
	V = z
o:
	A = U
	W = V
	X = P
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Y = W + base.B2i32(ao == 10)
	Z = X + -1
	if Z != 0 {
		A = A + 1
		W = Y
		X = Z
		goto r
	}
	aa = Y
q:
	ab = aa + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3 - d
	return
b:
	N = p - l1
	f = N + 1
	if uint32(l2) <= uint32(N) {
		goto g
	}
	d = f
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	C = -2139062144
	if (16843008-(B^168430090)|B)&C == C {
		goto s
	}
	k = n + -1
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai == 10 {
		p = k
		goto b
	}
	if uint32(k) <= uint32(l1) {
		d = e
		goto a
	}
	k = k + -1
	goto t
s:
	D = n & 3
	if 8 < uint32(l3) {
		goto u
	}
	j = l1 + (D ^ -1 + l3)
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah == 10 {
		p = j
		goto b
	}
	if uint32(j) <= uint32(l1) {
		d = e
		goto a
	}
	j = j + -1
	goto v
u:
	x = l3 - D
	E = l1 + x
	if uint32(x) < 8 {
		h = E
		goto c
	}
	o = x
	F = E
w:
	y = o + -8
	G = y + l1
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = -2139062144
	if (16843008-(H^168430090)|H)&I != I {
		h = F
		goto c
	}
	J = l1 + o
	K = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	L = -2139062144
	if (16843008-(K^168430090)|K)&L != L {
		h = J
		goto c
	}
	if base.B2i32(o < 16) == 0 {
		o = y
		F = G
		goto w
	}
	h = y + l1
c:
	if uint32(h) <= uint32(l1) {
		d = e
		goto a
	}
	i = h + -1
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == 10 {
		p = i
		goto b
	}
	if uint32(i) <= uint32(l1) {
		d = e
		goto a
	}
	i = i + -1
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ad = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ac = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	af = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ae = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b {
	default:
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)+12))
		h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, d, e)
		a = m.M
		return h
	case 1:
		i = Fn152(m, l0+4, l1)
		a = m.M
		return i
	case 2:
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 1124045, 24)
		a = m.M
		return n
	case 3:
		o = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = *(*int32)(unsafe.Add(a, uint32(p)+12))
		r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 1124069, 27)
		a = m.M
		return r
	case 4:
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		u = *(*int32)(unsafe.Add(a, uint32(t)+12))
		v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 1124096, 26)
		a = m.M
		return v
	case 5:
		w = *(*int32)(unsafe.Add(a, uint32(l1)))
		x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		y = *(*int32)(unsafe.Add(a, uint32(x)+12))
		z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 1124122, 25)
		a = m.M
		return z
	case 6:
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = *(*int32)(unsafe.Add(a, uint32(B)+12))
		D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 1124147, 12)
		a = m.M
		return D
	case 7:
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		G = *(*int32)(unsafe.Add(a, uint32(F)+12))
		H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 1124159, 19)
		a = m.M
		return H
	case 8:
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		K = *(*int32)(unsafe.Add(a, uint32(J)+12))
		L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 1124178, 19)
		a = m.M
		return L
	case 9:
		N = *(*int32)(unsafe.Add(a, uint32(l1)))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		P = *(*int32)(unsafe.Add(a, uint32(O)+12))
		Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 1124197, 14)
		a = m.M
		return Q
	case 10:
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		T = *(*int32)(unsafe.Add(a, uint32(S)+12))
		U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 1124211, 14)
		a = m.M
		return U
	case 11:
		V = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		X = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 1124225, 12)
		a = m.M
		return Y
	case 12:
		Z = *(*int32)(unsafe.Add(a, uint32(l1)))
		aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 1124237, 14)
		a = m.M
		return ac
	case 13:
		ad = *(*int32)(unsafe.Add(a, uint32(l1)))
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 1124251, 14)
		a = m.M
		return ag
	case 14:
		ah = *(*int32)(unsafe.Add(a, uint32(l1)))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 1124265, 19)
		a = m.M
		return ak
	case 15:
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(am)+12))
		ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 1124284, 26)
		a = m.M
		return ao
	case 16:
		ap = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 1124310, 62)
		a = m.M
		return as
	case 17:
		at = *(*int32)(unsafe.Add(a, uint32(l1)))
		au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		av = *(*int32)(unsafe.Add(a, uint32(au)+12))
		aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 1124372, 20)
		a = m.M
		return aw
	case 18:
		ax = *(*int32)(unsafe.Add(a, uint32(l1)))
		ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
		aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 1124392, 52)
		a = m.M
		return aA
	case 19:
		aB = *(*int32)(unsafe.Add(a, uint32(l1)))
		aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 1124444, 44)
		a = m.M
		return aE
	case 20:
		aF = *(*int32)(unsafe.Add(a, uint32(l1)))
		aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
		aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 1124488, 36)
		a = m.M
		return aI
	case 21:
		aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
		aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
		aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 1124524, 14)
		a = m.M
		return aM
	case 22:
		aN = *(*int32)(unsafe.Add(a, uint32(l1)))
		aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
		aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, 1124538, 19)
		a = m.M
		return aQ
	case 23:
		aR = *(*int32)(unsafe.Add(a, uint32(l1)))
		aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, 1124557, 28)
		a = m.M
		return aU
	case 24:
		aV = *(*int32)(unsafe.Add(a, uint32(l1)))
		aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
		aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, 1124585, 24)
		a = m.M
		return aY
	}
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, I, J, f, K, L, am, an, v, w, N, O, ao, h, x, P int32
	var ap, n, aq, y, Q, ar, as, at, l, o, d, b, au, R, S, p int32
	var q, av, T, U, aw, i, ax, ay, az, aA, aB, aC, V, W, r, X int32
	var Y, aD, Z, aE, aa, ab, z, s, ac, t, aF, ad, g, ae, c, e int32
	var aG, A, af, aH, j, B, ag, ah, aI, ai, aj, C, D, aJ, aK, aL int32
	var aM, aN, u, aO, E, k, F, ak, G, al, aP int32
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto g
	}
	J = I
h:
	f = l2 & 255
	K = f * 16843009
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = am
	w = an
	N = 0
i:
	if uint32(w) < uint32(v) {
		l = v
		o = w
		goto j
	}
k:
	O = 0
	ao = m.G0
	h = ao - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	x = Fn1783(m, O, h+8, 1, h+4)
	a = m.M
	if x == O {
		goto l
	}
	if x == 76 {
		goto m
	}
	P = x
n:
	*(*int32)(unsafe.Add(a, _consts[11])) = P
	n = -1
o:
	m.G0 = h + 16
	if n != -1 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	if aq == 1126152 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1126152
q:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	if y != 8 {
		goto r
	}
	Q = 0
s:
	l = Q
	o = 0
j:
	d = L + o
	b = l - o
	if 7 < uint32(b) {
		goto t
	}
	if b != 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = 0
	E = au
	k = R
	F = R
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = E + k
	ak = k + o
	if uint32(ak) < uint32(l) {
		goto v
	}
	G = l
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	al = k + N
	if F != 0 {
		goto x
	}
	if k != 0 {
		v = l
		w = G
		N = al
		goto i
	}
x:
	aP = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	return
g:
	J = H
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
r:
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if at != 0 {
		goto k
	}
	goto y
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
	Q = n
	goto s
l:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = ap
	goto o
m:
	P = 8
	goto n
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(c) <= uint32(aG-A) {
		u = A
		goto e
	}
	af = 1
	aH = m.G0
	j = aH - 16
	m.G0 = j
	B = c + A
	if uint32(c) <= uint32(B) {
		goto z
	}
	ag = 0
	Fn27(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ae = 1
	c = g + ae
	e = ae
	goto a
c:
	ac = 0
	if b == s {
		c = b
		e = ac
		goto a
	}
	t = s
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	if aF != f {
		goto B
	}
	g = t
	goto b
f:
	r = V
C:
	X = 16843008
	Y = d + r
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aD ^ K
	aE = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	aa = aE ^ K
	ab = -2139062144
	if (X-Z|Z)&(X-aa|aa)&ab != ab {
		s = r
		goto c
	}
	z = r + 8
	if uint32(z) <= uint32(W) {
		r = z
		goto C
	}
	s = z
	goto c
D:
	V = 0
	W = b + -8
	goto f
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aw != f {
		goto E
	}
	g = 0
	goto b
t:
	S = (d + 3) & -4
	if S == d {
		goto D
	}
	p = S - d
	q = 0
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	if av == f {
		g = q
		goto b
	}
	T = q + 1
	if p != T {
		q = T
		goto F
	}
	U = b + -8
	if uint32(U) < uint32(p) {
		s = p
		goto c
	}
	V = p
	W = U
	goto f
E:
	i = 0
	if b == 1 {
		c = b
		e = i
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ax == f {
		g = 1
		goto b
	}
	if b == 2 {
		c = b
		e = i
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ay == f {
		g = 2
		goto b
	}
	if b == 3 {
		c = b
		e = i
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if az == f {
		g = 3
		goto b
	}
	if b == 4 {
		c = b
		e = i
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA == f {
		g = 4
		goto b
	}
	if b == 5 {
		c = b
		e = i
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aB == f {
		g = 5
		goto b
	}
	if b == 6 {
		c = b
		e = i
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aC != f {
		c = b
		e = i
		goto a
	}
	g = 6
	goto b
B:
	ad = t + 1
	if b != ad {
		t = ad
		goto A
	}
	c = b
	e = ac
	goto a
e:
	if c == 0 {
		E = u
		k = c
		F = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aO+u, d, c)
	E = u
	k = c
	F = e
	goto d
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = aN
	goto e
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = 8
	aj = ah << 1
	if uint32(B) < uint32(aj) {
		goto H
	}
	C = B
I:
	if uint32(C) < uint32(ai) {
		goto J
	}
	D = C
K:
	Fn1617(m, j+4, ah, aI, D, af, af)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aJ != 1 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	C = aj
	goto I
J:
	D = ai
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aM
	m.G0 = j + 16
	goto G
v:
	G = ak
	goto w
}
func Fn1611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, c, b, u, G, X, H, I, J, Y, h, x, i, d, K, Z int32
	var aa, ab, j, y, k, e, ac, ad, l, z, A, ae, n, B, o, f int32
	var af, ag, ah, C, L, N, O, P, ai, p, D, q, g, Q, aj, ak int32
	var r, v, w, al, R, S, s, t, am, an, ao, E, ap, T, U, aq int32
	var ar, F, as, at, V, au, av, aw, ax int32
	var ay, az int64
	_ = at
	W = m.G0
	c = W - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if X != 0 {
		goto j
	}
	if G&1 != 0 {
		goto k
	}
	if u&1 != 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if J != 0 {
		goto f
	}
	if I&1 != 0 {
		goto f
	}
	if H&1 == 0 {
		goto l
	}
f:
	Y = 20
	h = 61
	x = Fn1864(m, h)
	a = m.M
	if x == 0 {
		goto m
	}
	base.MemoryCopy(m, x, int32(1127078), h)
	i = Fn1864(m, 12)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	d = Fn1864(m, 20)
	a = m.M
	if d == 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(c+8))) = base.I64_extend_i32_u(d)<<32 | 3
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 255 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = ad
	L = H
	N = I
	O = J
r:
	if L&1 != 0 {
		goto g
	}
	if O&1 != 0 {
		goto g
	}
	P = 0
	if N&1 == P {
		s = C
		t = P
		goto a
	}
g:
	ai = 20
	p = 61
	D = Fn1864(m, p)
	a = m.M
	if D == 0 {
		goto s
	}
	base.MemoryCopy(m, D, int32(1127078), p)
	q = Fn1864(m, 12)
	a = m.M
	if q == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	g = Fn1864(m, 20)
	a = m.M
	if g == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int64)(unsafe.Add(a, uint32(c+8))) = base.I64_extend_i32_u(g)<<32 | 3
	Q = C
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aj != 255 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = Q
	t = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ao = m.G0
	E = ao - 16
	m.G0 = E
	ap = *(*int32)(unsafe.Add(a, _consts[54]))
	T = Fn1813(m, l2, E+12, 1136664, ap)
	a = m.M
	U = -1
	if T != U {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	F = U
z:
	m.G0 = E + 16
	if F != -1 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	if as == 1126152 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1126152
B:
	at = 0
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	au = *(*int32)(unsafe.Add(a, _consts[53]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if aw != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(V) << 32
b:
	m.G0 = c + 16
	return
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if al != 0 {
		goto C
	}
	if v&1 != 0 {
		goto h
	}
	if w&1 != 0 {
		goto D
	}
	R = 0
E:
	s = r
	t = R
	goto a
F:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	C = 67108864
	L = ah
	N = af
	O = ag
	goto r
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if A != 1 {
		r = l
		v = z
		w = A
		goto c
	}
	if z&1 != 0 {
		r = l
		v = z
		w = A
		goto c
	}
	ae = 20
	n = 42
	B = Fn1864(m, n)
	a = m.M
	if B == 0 {
		goto G
	}
	base.MemoryCopy(m, B, int32(1127139), n)
	o = Fn1864(m, 12)
	a = m.M
	if o == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	f = Fn1864(m, 20)
	a = m.M
	if f == 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int64)(unsafe.Add(a, uint32(c+8))) = base.I64_extend_i32_u(f)<<32 | 3
	Q = l
	goto v
e:
	l = 268435457
	goto d
l:
	ab = 20
	j = 58
	y = Fn1864(m, j)
	a = m.M
	if y == 0 {
		goto J
	}
	base.MemoryCopy(m, y, int32(1127020), j)
	k = Fn1864(m, 12)
	a = m.M
	if k == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	e = Fn1864(m, 20)
	a = m.M
	if e == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int64)(unsafe.Add(a, uint32(c+8))) = base.I64_extend_i32_u(e)<<32 | 3
	goto p
M:
	l = 335544321
	goto d
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	r = K
	v = aa
	w = Z
	goto c
j:
	if G&1 != 0 {
		goto N
	}
	if u&1 == 0 {
		goto F
	}
	l = 335544321
	goto d
k:
	if u&1 != 0 {
		goto e
	}
	K = 268435456
	goto i
o:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if u&1 != 0 {
		goto M
	}
	K = 335544320
	goto i
L:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto b
I:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn27(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn27(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	az = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto b
h:
	s = r
	t = 20480
	goto a
C:
	if v&1 != 0 {
		goto h
	}
	if w&1 != 0 {
		goto O
	}
	S = 4096
P:
	s = r
	t = S
	goto a
D:
	R = 32768
	goto E
O:
	S = 36864
	goto P
A:
	ax = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto b
y:
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
	ar = Fn1794(m, T, aq, s|t|am&-503316481)
	a = m.M
	F = ar
	goto z
}
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, n, o, e, g, I, p, q, J, K, L, N, O, P, Q int32
	var r, s, h, t, u, v, w, x, j, i, y, f, R, z, c, d int32
	var A, S, k, T, B, C, U, V, D, W, X, Y, Z, l, aa, E int32
	var F, ab, ac, G, ad, ae, af int32
	var ag, ah, ai int64
	_, _ = W, ad
	H = m.G0
	b = H - 528
	m.G0 = b
	if 383 < uint32(l2) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, b, l1, l2)
f:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(n)
	if uint32(l2) < 7 {
		goto g
	}
	o = (b + 3) & -4
	if o == b {
		goto h
	}
	e = o - b
	g = 0
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	if I == 0 {
		c = e
		d = g
		goto b
	}
	p = g + 1
	if e != p {
		g = p
		goto i
	}
	q = l2 + -7
	if uint32(q) < uint32(e) {
		i = e
		goto d
	}
	r = e
	s = q
j:
	h = r
k:
	t = 16843008
	u = b + h
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(u+4)))
	x = -2139062144
	if (t-v|v)&(t-w|w)&x != x {
		i = h
		goto d
	}
	j = h + 8
	if uint32(j) <= uint32(s) {
		h = j
		goto k
	}
	i = j
d:
	y = l2 + 1
	if y == i {
		goto a
	}
	f = i
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	if R != 0 {
		goto m
	}
	c = f
	d = f
b:
	if d == l2 {
		goto n
	}
a:
	ag = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
c:
	m.G0 = b + 528
	return
n:
	A = b + 384
	base.MemoryFill(m, A, int32(0), int32(144))
	S = m.G0
	k = S - 16
	m.G0 = k
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	B = Fn1813(m, b, k+12, 1136664, T)
	a = m.M
	C = -1
	if B != C {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	D = C
p:
	m.G0 = k + 16
	if D != -1 {
		goto q
	}
	W = 0
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[11])))
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	if X == 1126152 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1126152
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah << 32
	goto c
h:
	r = 0
	s = l2 + -7
	goto j
e:
	Fn1613(m, l0, l1, l2, 1, 527)
	a = m.M
	goto c
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J == 0 {
		c = l1
		d = n
		goto b
	}
	if l2 == 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if K == 0 {
		c = l1
		d = 1
		goto b
	}
	if l2 == 1 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if L == 0 {
		c = l1
		d = 2
		goto b
	}
	if l2 == 2 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if N == 0 {
		c = l1
		d = 3
		goto b
	}
	if l2 == 3 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O == 0 {
		c = l1
		d = 4
		goto b
	}
	if l2 == 4 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if P == 0 {
		c = l1
		d = 5
		goto b
	}
	if l2 == 5 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Q&255 != 0 {
		goto a
	}
	c = l1
	d = 6
	goto b
m:
	z = f + 1
	if y != z {
		f = z
		goto l
	}
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if Y&61440 == 40960 {
		goto s
	}
	Fn1682(m, l0, 0, c, b)
	a = m.M
	goto c
o:
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	V = Fn1795(m, B, U, A, 1)
	a = m.M
	D = V
	goto p
s:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	aa = *(*int32)(unsafe.Add(a, _consts[54]))
	E = Fn1813(m, b, l+12, 1136664, aa)
	a = m.M
	F = -1
	if E != F {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	G = F
u:
	m.G0 = l + 16
	if G != -1 {
		goto v
	}
	ad = 0
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[11])))
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	if ae == 1126152 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1126152
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai << 32
	goto c
v:
	af = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	goto c
t:
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	ac = Fn1796(m, E, ab)
	a = m.M
	G = ac
	goto u
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, c, d, ae, v, F, G, n, H, o, af, I, J, K, g, L int32
	var N, ag, O, ah, P, Q, R, p, ai, S, w, T, x, y, i, aj int32
	var ak, h, q, r, e, U, al, j, z, V, am, f, an, A, W, ao int32
	var ap, aq, ar, X, B, as, at, au, av, aw, s, t, ax, b, C, ay int32
	var az, aA, aB, k, aC, aD, aE, Y, Z, l, aF, D, aG, aH, aI int32
	var aJ, aK, u, aa, ab, aL, E, ac int64
	ad = m.G0
	c = ad - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	v = (l2+3)&-4 - l2
	if uint32(l3) < uint32(v) {
		n = l3
		H = l3
		goto k
	}
	F = (l3 - v) & 7
	G = l3 - F
	if uint32(l3) < uint32(F) {
		goto l
	}
	n = G
	H = v
k:
	if n == l3 {
		goto d
	}
	o = l3 + -1
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2+o))))
	if af == 10 {
		T = o
		goto e
	}
	I = -1
	J = o + I
	if 0-n+J == I {
		goto d
	}
	o = J
	goto m
a:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI + 1
	m.G0 = c + 16
	return
b:
	Z = l2 + h
	l = l3 - h
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(l) < uint32(aF-D) {
		goto n
	}
	Fn1658(m, l0, i, Z, l)
	a = m.M
	goto a
f:
	E = *(*int64)(unsafe.Add(a, uint32(Y)))
	if E&-4294967041 == 34359738368 {
		goto b
	}
	ac = 255
	if E&ac == ac {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if C != 0 {
		goto p
	}
	k = 0
g:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(l3) < uint32(aC-k) {
		goto q
	}
	Fn1658(m, l0, i, l2, l3)
	a = m.M
	goto a
r:
	t = 1128664
	ax = m.G0
	b = ax - 32
	m.G0 = b
	if uint32(e) < uint32(f) {
		goto s
	}
	if uint32(e) < uint32(e) {
		goto t
	}
	u = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(f) <= uint32(e) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = m.G0
	s = aw - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(s+15)
	Fn92(m, 1050220, s, 1128512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = d + 20
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 1 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = ak + 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if q != 0 {
		goto w
	}
	r = l2
	e = h
x:
	U = 1
	al = m.G0
	j = al - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	z = Fn1785(m, U, j+8, U, j+4)
	a = m.M
	if z == 0 {
		goto y
	}
	if z == 76 {
		goto z
	}
	V = z
A:
	*(*int32)(unsafe.Add(a, _consts[11])) = V
	f = -1
B:
	m.G0 = j + 16
	if f != -1 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, _consts[53]))
	if an == 1126152 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1126152
D:
	A = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if aq != 0 {
		X = r
		B = e
		goto h
	}
	Y = c + 8
	goto f
E:
	Fn93(m, 0, g, l3, 1070928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto v
e:
	x = T
	y = 1
	goto c
d:
	K = 168430090
	g = n
F:
	if uint32(g) <= uint32(H) {
		goto G
	}
	L = 16843008
	N = l2 + -8 + g
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ag ^ K
	ah = *(*int32)(unsafe.Add(a, uint32(N+4)))
	P = ah ^ K
	Q = -2139062144
	if (L-O|O)&(L-P|P)&Q == Q {
		g = g + -8
		goto F
	}
G:
	if uint32(l3) < uint32(g) {
		goto E
	}
	R = 0
	if g != 0 {
		goto H
	}
	x = g
	y = R
	goto c
l:
	Fn93(m, G, l3, l3, 1070944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	p = g + -1
I:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2+p))))
	if ai == 10 {
		T = p
		goto e
	}
	S = -1
	w = p + S
	if w != S {
		p = w
		goto I
	}
	x = w
	y = R
	goto c
w:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(h) < uint32(as-q) {
		goto J
	}
	Fn1658(m, c+8, i, l2, h)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if at == 255 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto a
h:
	if B != 0 {
		r = X
		e = B
		goto x
	}
	goto b
C:
	ar = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if f != 0 {
		goto K
	}
	Y = 1127384
	goto f
y:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = am
	goto B
z:
	V = 8
	goto A
K:
	if uint32(e) < uint32(f) {
		goto r
	}
	X = r + f
	B = e - f
	goto h
i:
	Fn1590(m, c+8, i)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if av == 255 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto a
J:
	if h == 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	base.MemoryCopy(m, au+q, l2, h)
L:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q + h
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	ab = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aa = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l3 == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	base.MemoryCopy(m, aD+k, l2, l3)
M:
	aE = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k + l3
	goto a
N:
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto a
p:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+C+-1))))
	if az != 10 {
		k = C
		goto g
	}
	Fn1590(m, c+8, i)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aA != 255 {
		goto N
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = aB
	goto g
n:
	if l == 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	base.MemoryCopy(m, aG+D, Z, l)
O:
	aH = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D + l
	goto a
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, e, P, c, Q, R, A, S, B, T, l, d, U, g, r, C int32
	var V, f, W, s, D, X, Y, Z, aa, E, t, ab, j, F, ac, G int32
	var h, ad, n, o, ae, b, H, af, ag, ah, I, ai int32
	var J, aj, k, u, p, K, v, ak, q, L, N, i, w, x, y, z int64
	_ = Q
	O = m.G0
	e = O - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	J = *(*int64)(unsafe.Add(a, _consts[38]))
	if J != 0 {
		v = J
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, _consts[39]))
	k = aj
e:
	if k == -1 {
		goto f
	}
	Q = 0
	u = k + 1
	p = *(*int64)(unsafe.Add(a, _consts[39]))
	R = base.B2i32(p == k)
	if p == k {
		goto g
	}
	K = p
h:
	*(*int64)(unsafe.Add(a, _consts[39])) = K
	if R == 0 {
		k = p
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = u
	v = u
d:
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	if v == ak {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(A)
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = v
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	if l3 == 0 {
		goto a
	}
	l = l2
	d = l3
m:
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	r = Fn1785(m, 2, g+8, 1, g+4)
	a = m.M
	if r == 0 {
		goto n
	}
	if r == 76 {
		goto o
	}
	C = r
p:
	*(*int32)(unsafe.Add(a, _consts[11])) = C
	f = -1
q:
	m.G0 = g + 16
	if f != -1 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	if W == 1126152 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1126152
s:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(s)
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if Z != 0 {
		E = l
		t = d
		goto b
	}
	H = e + 8
t:
	i = *(*int64)(unsafe.Add(a, uint32(H)))
	w = int64(uint64(i) >> 32)
	if i&255 == 0 {
		goto u
	}
	x = i
	y = i
	z = w
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = x&4294967040 | z<<32 | y&255
v:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	if I != 0 {
		goto w
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
w:
	m.G0 = e + 16
	return
x:
	af = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	goto v
y:
	o = 1128664
	ae = m.G0
	b = ae - 32
	m.G0 = b
	if uint32(d) < uint32(f) {
		goto z
	}
	if uint32(d) < uint32(d) {
		goto A
	}
	q = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(f) <= uint32(d) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G0
	n = ad - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(n+15)
	Fn92(m, 1050220, n, 1128648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = m.G0
	G = 16
	h = ac - G
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(h))) = 1126760
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(G)<<32 | base.I64_extend_i32_u(h)
	Fn92(m, 1050220, h+8, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = m.G0
	j = ab - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e + 7
	F = 1125320
	Fn77(m, 0, j+8, F, j+12, F, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = u
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B + 1
	goto k
a:
	x = 0
	y = 255
	z = 0
	goto c
b:
	if t != 0 {
		l = E
		d = t
		goto m
	}
	goto a
r:
	aa = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f != 0 {
		goto D
	}
	H = 1127384
	goto t
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = V
	goto q
o:
	C = 8
	goto p
D:
	if uint32(d) < uint32(f) {
		goto y
	}
	E = l + f
	t = d - f
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	N = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	L = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if w == 8 {
		goto x
	}
	x = i
	y = i
	z = w
	goto c
}

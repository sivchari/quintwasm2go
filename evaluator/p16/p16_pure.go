package p16

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p15"
	"unsafe"
)

func Fn21(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn42(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, t, u, d, g, l, n, v, o, h, p, i, w int32
	var x, y, z, A, c, j, q, B, r, s, C, D, E int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(t-f) {
		goto c
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	l = 0
	Fn27(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = A + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	q = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	B = q | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto j
	}
	h = g
k:
	p = 8
	if uint32(p) < uint32(h) {
		goto l
	}
	i = p
m:
	Fn28(m, d+4, n, v, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = o
	goto k
l:
	i = h
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	r = int32(uint32(b) >> 12)
	s = q&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
		C = r | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	D = r&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	goto a
}
func Fn49(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, c, e, n, b, o, p, f, g, q, w, r, s, h, x, y int32
	var d, i, t, j, k, l int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	n = 4
	u = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) == 0 {
		goto i
	}
	j = 0
	k = e
	l = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0+l))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(u)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		j = 0
		k = e
		l = n
		goto c
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		p = 28
		goto d
	}
	if uint32(b) <= 4294967228 {
		goto l
	}
	f = 48
e:
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto a
	}
	q = l5 * l1
	if q == 0 {
		goto m
	}
	base.MemoryCopy(m, g, l2, q)
m:
	Fn1868(m, l2)
	a = m.M
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	t = 0
n:
	j = b
	k = t
	l = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	t = e
	goto n
b:
	if d != 0 {
		i = d
		goto f
	}
	goto a
j:
	if b != 0 {
		goto o
	}
	i = l4
	goto f
k:
	w = Fn1870(m, l2, b)
	a = m.M
	d = w
	goto b
d:
	f = p
	goto e
p:
	if o != 0 {
		goto q
	}
	f = 48
	goto e
l:
	o = Fn1873(m, 16, b)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = o
	p = 0
	goto d
o:
	if uint32(l4) <= uint32(b) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		s = 28
		goto g
	}
	if uint32(b) <= 4294967228 {
		goto s
	}
	h = 48
h:
	if h != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	goto b
r:
	y = Fn1865(m, b)
	a = m.M
	d = y
	goto b
g:
	h = s
	goto h
t:
	if r != 0 {
		goto u
	}
	h = 48
	goto h
s:
	r = Fn1873(m, 16, b)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	s = 0
	goto g
}
func Fn57(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, A, B, C, ac, D, ad, ae, af, ag, ah, E, k, bn, l int32
	var bo, bp, bq, ai, F, aj, ak, al, G, am, br, an, ao, ap, aq, ar int32
	var H, bs, as, bt, at, bu, n, h, I, i, au, j, J, av, aw, g int32
	var ax, ay, o, p, q, r, az, aA, aB, aC, aD, K, aE, aF, L, aG int32
	var aH, aI, aJ, aK, s, aL, aM, aN, aO, N, t, bv, u, bw, bx, by int32
	var O, P, aP, aQ, Q, aR, aS, bz, aT, aU, v, aV, aW, aX, aY, aZ int32
	var R, w, bA, x, bB, bC, bD, S, T, a0, a1, a2, a3, U, bE, a4 int32
	var a5, d, V, a6, bF, e, W, a7, a8, bG, a9, X, ba, Y, bH, bI int32
	var bJ, bK, bL, bM, bb, bc, y, z, bd, be, bN, f, Z, bf, bg, bO int32
	var bh, aa, bi, ab, bP, bQ, bR, bS, bT, bj, bk, bl, bU, bV, bm int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < 16 {
		goto i
	}
	A = (c + 3) & -4
	B = A - c
	if uint32(b) < uint32(B) {
		goto d
	}
	C = b - B
	ac = int32(uint32(C) >> 2)
	if ac == 0 {
		goto d
	}
	D = C & 3
	ad = 0
	if A == c {
		aq = ad
		goto j
	}
	ae = 0
	af = c - A
	if 4294967292 < uint32(af) {
		aj = ae
		ak = ae
		goto k
	}
	ag = 0
	ah = ag
	E = ag
l:
	k = c + E
	bn = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = -65
	bo = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(k+3))))
	ai = ah + base.B2i32(l < bn) + base.B2i32(l < bo) + base.B2i32(l < bp) + base.B2i32(l < bq)
	F = E + 4
	if F != 0 {
		ah = ai
		E = F
		goto l
	}
	aj = ai
	ak = F
k:
	al = aj
	G = c + ak
	am = af
m:
	br = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	an = al + base.B2i32(-65 < br)
	ao = 1
	ap = am + ao
	if ap != 0 {
		al = an
		G = G + ao
		am = ap
		goto m
	}
	aq = an
j:
	ar = c + B
	if D == 0 {
		n = ad
		goto a
	}
	H = ar + C&2147483644
	bs = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	as = base.B2i32(-65 < bs)
	if D == 1 {
		n = as
		goto a
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(H)+1)))
	at = as + base.B2i32(-65 < bt)
	if D == 2 {
		n = at
		goto a
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	n = at + base.B2i32(-65 < bu)
a:
	h = ac
	I = n + aq
	i = ar
n:
	if h == 0 {
		v = I
		goto b
	}
	au = 192
	if uint32(h) < uint32(au) {
		goto o
	}
	j = au
p:
	J = j & 3
	av = j << 2
	aw = av & 1008
	if aw != 0 {
		goto q
	}
	K = 0
r:
	aE = 16711935
	aF = int32(uint32((int32(uint32(K)>>8)&aE+K&aE)*65537)>>16) + I
	if J == 0 {
		h = h - j
		I = aF
		i = i + av
		goto n
	}
	L = i + j&252<<2
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	aH = (int32(uint32(aG^-1)>>7) | int32(uint32(aG)>>6)) & 16843009
	if J == 1 {
		s = aH
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aJ = (int32(uint32(aI^-1)>>7)|int32(uint32(aI)>>6))&16843009 + aH
	if J == 2 {
		s = aJ
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	s = (int32(uint32(aK^-1)>>7)|int32(uint32(aK)>>6))&16843009 + aJ
e:
	v = int32(uint32((int32(uint32(s)>>8)&459007+s&16711935)*65537)>>16) + aF
b:
	aV = v
s:
	d = aV
c:
	if 19 < uint32(d) {
		goto f
	}
	V = 20 - d
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(V) <= uint32(a6-b) {
		bb = b
		bc = a6
		goto g
	}
	bF = m.G0
	e = bF - 16
	m.G0 = e
	W = V + b
	if uint32(V) <= uint32(W) {
		goto t
	}
	a7 = 0
	Fn27(m, a7, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if b != 0 {
		goto u
	}
	d = 0
	goto c
d:
	if b != 0 {
		goto v
	}
	aV = 0
	goto s
o:
	j = h
	goto p
q:
	g = i
	ax = 0
w:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	o = -1
	p = 7
	q = 6
	r = 16843009
	az = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aC = (int32(uint32(ay^o)>>(uint(p)%32))|int32(uint32(ay)>>(uint(q)%32)))&r + ax + (int32(uint32(az^o)>>(uint(p)%32))|int32(uint32(az)>>(uint(q)%32)))&r + (int32(uint32(aA^o)>>(uint(p)%32))|int32(uint32(aA)>>(uint(q)%32)))&r + (int32(uint32(aB^o)>>(uint(p)%32))|int32(uint32(aB)>>(uint(q)%32)))&r
	aD = g + 16
	if aD != i+aw {
		g = aD
		ax = aC
		goto w
	}
	K = aC
	goto r
v:
	aL = b & 3
	aM = 0
	if uint32(b) < 4 {
		aP = aM
		aQ = aM
		goto x
	}
	aN = 0
	aO = aN
	N = aN
y:
	t = c + N
	bv = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = -65
	bw = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	O = aO + base.B2i32(u < bv) + base.B2i32(u < bw) + base.B2i32(u < bx) + base.B2i32(u < by)
	P = N + 4
	if b&-4 != P {
		aO = O
		N = P
		goto y
	}
	if aL == 0 {
		v = O
		goto b
	}
	aP = O
	aQ = P
x:
	Q = c + aQ
	aR = aL
	aS = aP
z:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aT = aS + base.B2i32(-65 < bz)
	aU = aR + -1
	if aU != 0 {
		Q = Q + 1
		aR = aU
		aS = aT
		goto z
	}
	v = aT
	goto b
u:
	aW = b & 3
	aX = 0
	if uint32(b) < 4 {
		a0 = aX
		a1 = aX
		goto A
	}
	aY = 0
	aZ = aY
	R = aY
B:
	w = c + R
	bA = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	x = -65
	bB = int32(*(*int8)(unsafe.Add(a, uint32(w+1))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(w+2))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(w+3))))
	S = aZ + base.B2i32(x < bA) + base.B2i32(x < bB) + base.B2i32(x < bC) + base.B2i32(x < bD)
	T = R + 4
	if b&12 != T {
		aZ = S
		R = T
		goto B
	}
	if aW == 0 {
		d = S
		goto c
	}
	a0 = S
	a1 = T
A:
	a2 = a0
	a3 = aW
	U = c + a1
C:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	a4 = a2 + base.B2i32(-65 < bE)
	a5 = a3 + -1
	if a5 != 0 {
		a2 = a4
		a3 = a5
		U = U + 1
		goto C
	}
	d = a4
	goto c
f:
	return base.B2i32(uint32(d) < 20)
g:
	y = bb
	z = bc
	bd = d + -20
D:
	if y != z {
		bj = z
		goto h
	}
	be = 1
	bN = m.G0
	f = bN - 16
	m.G0 = f
	Z = be + z
	if uint32(be) <= uint32(Z) {
		goto E
	}
	bf = 0
	Fn27(m, bf, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = bM
	bc = bL
	goto g
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = a8 << 1
	if uint32(W) < uint32(a9) {
		goto G
	}
	X = W
H:
	ba = 8
	if uint32(ba) < uint32(X) {
		goto I
	}
	Y = ba
J:
	Fn55(m, e+4, a8, bG, Y)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bH != 1 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	X = a9
	goto H
I:
	Y = X
	goto J
K:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK
	m.G0 = e + 16
	goto F
h:
	bk = 1
	bl = y + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = 32
	*(*uint8)(unsafe.Add(a, uint32(bU+y))) = uint8(bV)
	bm = bd + bk
	if bm != 0 {
		y = bl
		z = bj
		bd = bm
		goto D
	}
	goto f
L:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = bT
	goto h
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = bg << 1
	if uint32(Z) < uint32(bh) {
		goto M
	}
	aa = Z
N:
	bi = 8
	if uint32(bi) < uint32(aa) {
		goto O
	}
	ab = bi
P:
	Fn55(m, f+4, bg, bO, ab)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bP != 1 {
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, bQ, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aa = bh
	goto N
O:
	ab = aa
	goto P
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bS
	m.G0 = f + 16
	goto L
}
func Fn58(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, o, p, q, i, r, d, j, s, k, z, A, b, l int32
	var n, t, B, u, v, e, w, C, c int32
	var x, y int64
	f = 0
	g = l0 + 365
	if g < l0 {
		e = f
		goto a
	}
	h = 146097
	o = base.I32_div_s(g, h)
	p = g - o*h
	q = p >> 31
	i = q&h + p
	r = 365
	d = base.I32_div_u_s(i, r)
	j = i - d*r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))))
	if uint32(s) <= uint32(j) {
		goto b
	}
	k = d + -1
	if 400 < uint32(k) {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))))
	l = k
	n = j - z + 365
d:
	if 365 < uint32(n) {
		e = f
		goto a
	}
	t = l + (q+o)*400
	if uint32(t+-262143) < 4294443010 {
		e = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	u = n<<4 + t<<13 + 16 | B
	if uint32(u&8184) < 5857 {
		goto e
	}
	v = 0
f:
	e = v
a:
	return e
g:
	w = 400
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1064244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if 145999 < uint32(i) {
		goto g
	}
	l = d
	n = j - s
	goto d
c:
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 401
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	x = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+12)
	Fn92(m, 1048832, b+16, 1065576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = u
	goto f
}
func Fn59(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, v, w, d, e, f, g, h, i, j, k, l, n, x, o, p int32
	var q, r, s, t, u, y, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = w + l2
	e = 86400
	f = base.I32_div_s(d, e)
	g = d - f*e
	h = g >> 31
	switch h + f + 1 {
	case 0:
		i = c & 8176
		if 16 < uint32(i) {
			b = i + -16 | c&-8177
		} else {
			j = c >> 13
			k = j + -1
			l = base.I32_rem_s(k, int32(400))
			n = -2147477785
			if j < -262142 {
				b = n
			} else {
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l>>31&400+l)+uint32(_consts[1]))))
				o = x | 6640
				p = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(o)>>3))+uint32(_consts[2]))))
				if p == 0 {
					b = n
				} else {
					b = o - p<<3 | k<<13
				}
			}
		}
	default:
		b = c
	case 2:
		q = c & 8184
		if uint32(q) < 5841 {
			b = q + 16 | c&-8185
		} else {
			r = c >> 13
			if uint32(r+-262142) < 4294443010 {
				b = 2147475487
			} else {
				s = r + 1
				t = 400
				u = base.I32_rem_s(s, t)
				y = int32(*(*uint8)(unsafe.Add(a, uint32(u>>31&t+u)+uint32(_consts[1]))))
				b = s<<13 | y | 16
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h&86400 + g
	return
}
func Fn61(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, r, f, s, j, G, H, q, I, J, t, g, k, c, K int32
	var u, v, L, N, w, x, O, l, P, n, h, Q, y, i, o, d int32
	var R, z, A, S, T, B, C, U, p, V, W, e int32
	var D, X, E int64
	F = m.G0
	b = F - 32
	m.G0 = b
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, 1065592, 15)
	a = m.M
	if G != 0 {
		e = r
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if H&128 != 0 {
		goto e
	}
	q = 1
	I = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, 1069010, q)
	a = m.M
	if I != 0 {
		e = q
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = J & 2097152
	if t != 0 {
		goto f
	}
	g = 1
g:
	k = int32(uint32(t) >> 21)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto h
	}
	if 999999 < uint32(c) {
		goto i
	}
	if 999 < uint32(c) {
		goto j
	}
	K = Fn140(m, l1, base.I64_extend_i32_u(c), 0, 1, g, k, 1074410, 2)
	a = m.M
	l = K
b:
	if l == 0 {
		goto d
	}
	e = q
a:
	m.G0 = b + 32
	return e
d:
	W = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, 1069009, 1)
	a = m.M
	e = W
	goto a
e:
	P = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, 1069011, 2)
	a = m.M
	if P != 0 {
		e = r
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = b + 16
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = Q & 2097152
	if y != 0 {
		goto k
	}
	i = n
l:
	o = int32(uint32(y) >> 21)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto m
	}
	if 999999 < uint32(d) {
		goto n
	}
	if 999 < uint32(d) {
		goto o
	}
	R = Fn140(m, h, base.I64_extend_i32_u(d), 0, 1, i, o, 1074410, 2)
	a = m.M
	p = R
c:
	if p != 0 {
		e = n
		goto a
	}
	V = Fn103(m, b, 1069007, 2)
	a = m.M
	if V != 0 {
		e = n
		goto a
	}
	goto d
f:
	g = 1068932
	goto g
i:
	w = 1000000
	x = base.I32_div_u_s(c, w)
	O = Fn140(m, l1, base.I64_extend_i32_u(x), c-x*w, 100000, g, k, 1074415, 2)
	a = m.M
	l = O
	goto b
h:
	N = Fn140(m, l1, D, c, 100000000, g, k, 1074417, 1)
	a = m.M
	l = N
	goto b
j:
	u = 1000
	v = base.I32_div_u_s(c, u)
	L = Fn140(m, l1, base.I64_extend_i32_u(v), c-v*u, 100, g, k, 1074412, 3)
	a = m.M
	l = L
	goto b
k:
	i = 1068932
	goto l
n:
	B = 1000000
	C = base.I32_div_u_s(d, B)
	U = Fn140(m, h, base.I64_extend_i32_u(C), d-C*B, 100000, i, o, 1074415, 2)
	a = m.M
	p = U
	goto c
m:
	T = Fn140(m, h, E, d, 100000000, i, o, 1074417, 1)
	a = m.M
	p = T
	goto c
o:
	z = 1000
	A = base.I32_div_u_s(d, z)
	S = Fn140(m, h, base.I64_extend_i32_u(A), d-A*z, 100, i, o, 1074412, 3)
	a = m.M
	p = S
	goto c
}
func Fn64(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, c, e, n, b, o, p, f, g, q, w, r, s, h, x, y int32
	var d, i, t, j, k, l int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	n = 4
	u = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) == 0 {
		goto i
	}
	j = 0
	k = e
	l = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0+l))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(u)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		j = 0
		k = e
		l = n
		goto c
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		p = 28
		goto d
	}
	if uint32(b) <= 4294967228 {
		goto l
	}
	f = 48
e:
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto a
	}
	q = l5 * l1
	if q == 0 {
		goto m
	}
	base.MemoryCopy(m, g, l2, q)
m:
	Fn1868(m, l2)
	a = m.M
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	t = 0
n:
	j = b
	k = t
	l = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	t = e
	goto n
b:
	if d != 0 {
		i = d
		goto f
	}
	goto a
j:
	if b != 0 {
		goto o
	}
	i = l4
	goto f
k:
	w = Fn1870(m, l2, b)
	a = m.M
	d = w
	goto b
d:
	f = p
	goto e
p:
	if o != 0 {
		goto q
	}
	f = 48
	goto e
l:
	o = Fn1873(m, 16, b)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = o
	p = 0
	goto d
o:
	if uint32(l4) <= uint32(b) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		s = 28
		goto g
	}
	if uint32(b) <= 4294967228 {
		goto s
	}
	h = 48
h:
	if h != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	goto b
r:
	y = Fn1865(m, b)
	a = m.M
	d = y
	goto b
g:
	h = s
	goto h
t:
	if r != 0 {
		goto u
	}
	h = 48
	goto h
s:
	r = Fn1873(m, 16, b)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	s = 0
	goto g
}
func Fn70(m *base.Module) int32 {
	a := m.M
	var R, c, D, l, S, h, i, f, d, E, t, e, n, o, p, F int32
	var T, U, u, V, v, G, H, W, q, w, I, X, x, Y, y, Z int32
	var z, j, r, aa, J, k, ab, K, ac, ad, A, L, N, O, P, ae int32
	var B, C, s int32
	var af, Q, g, b, ag, ah int64
	R = m.G0
	c = R - 32
	m.G0 = c
	Fn1666(m, c+20, 1066015, 9)
	a = m.M
	D = -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == D {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	i = c + 20
	Q = *(*int64)(unsafe.Add(a, uint32(c)+12))
	f = base.I32_wrap_i64(Q)
	d = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	if d == 0 {
		goto g
	}
	E = d + -7
	if uint32(d) < uint32(E) {
		goto k
	}
	t = E
l:
	e = 0
m:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	o = base.I32_extend8_s(n)
	if o < 0 {
		goto n
	}
	if ((f+3)&-4-f-e)&3 != 0 {
		goto o
	}
	if uint32(t) <= uint32(e) {
		j = e
		goto h
	}
	p = e
p:
	F = f + p
	T = *(*int32)(unsafe.Add(a, uint32(F+4)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if (T|U)&-2139062144 != 0 {
		j = p
		goto h
	}
	u = p + 8
	if uint32(u) < uint32(t) {
		p = u
		goto p
	}
	j = u
h:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	r = j
q:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(f+r))))
	if aa < 0 {
		k = r
		goto b
	}
	J = r + 1
	if d != J {
		r = J
		goto q
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ab == 0 {
		goto s
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(af)
	L = d
	N = f
	O = c + 20
t:
	*(*int32)(unsafe.Add(a, uint32(O))) = L
	P = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae < 1 {
		s = P
		goto d
	}
	B = N
	C = P
i:
	Fn1868(m, B)
	a = m.M
	s = C
d:
	m.G0 = c + 32
	return s
j:
	L = D
	N = 0
	O = c + 4
	goto t
k:
	t = 0
	goto l
b:
	if uint32(k) < uint32(d) {
		e = k
		goto m
	}
	goto g
o:
	k = e + 1
	goto b
n:
	g = 1103806595072
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))))
	switch V + -2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		b = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = b | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto r
e:
	k = z + 1
	goto b
c:
	y = e + 2
	if uint32(d) <= uint32(y) {
		b = 0
		goto a
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(f+y))))
	if Z <= -65 {
		z = y
		goto e
	}
	b = 2203318222848
	goto a
x:
	w = int32(*(*int8)(unsafe.Add(a, uint32(f+H))))
	switch n + -240 {
	case 0:
		goto y
	default:
	case 4:
		goto z
	}
	if 2 < uint32((o+15)&255) {
		b = g
		goto a
	}
	if w < -64 {
		goto f
	}
	b = g
	goto a
A:
	q = int32(*(*int8)(unsafe.Add(a, uint32(f+G))))
	switch n + -224 {
	case 0:
		goto B
	default:
	case 13:
		goto C
	}
	if uint32((o+31)&255) < 12 {
		goto D
	}
	if o&-2 != -18 {
		b = g
		goto a
	}
	if q < -64 {
		goto c
	}
	b = g
	goto a
E:
	W = int32(*(*int8)(unsafe.Add(a, uint32(f+v))))
	if -65 < W {
		b = g
		goto a
	}
	z = v
	goto e
w:
	H = e + 1
	if uint32(H) < uint32(d) {
		goto x
	}
	b = 0
	goto a
v:
	G = e + 1
	if uint32(G) < uint32(d) {
		goto A
	}
	b = 0
	goto a
u:
	v = e + 1
	if uint32(v) < uint32(d) {
		goto E
	}
	b = 0
	goto a
C:
	if -97 < q {
		b = g
		goto a
	}
	goto c
B:
	if q&-32 == -96 {
		goto c
	}
	b = g
	goto a
D:
	if q < -64 {
		goto c
	}
	b = g
	goto a
f:
	I = e + 2
	if uint32(I) < uint32(d) {
		goto F
	}
	b = 0
	goto a
z:
	if -113 < w {
		b = g
		goto a
	}
	goto f
y:
	if uint32((w+112)&255) < 48 {
		goto f
	}
	b = g
	goto a
F:
	X = int32(*(*int8)(unsafe.Add(a, uint32(f+I))))
	if !(X <= -65) {
		b = 2203318222848
		goto a
	}
	x = e + 3
	if uint32(d) <= uint32(x) {
		b = 0
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if Y < -64 {
		z = x
		goto e
	}
	b = 3302829850624
	goto a
s:
	switch d + -5 {
	case 0:
		goto G
	default:
		A = 0
	case 4:
		goto H
	}
I:
	if l != 0 {
		B = h
		C = A
		goto i
	}
	s = A
	goto d
G:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	A = base.B2i32(ac^1768043570|(ad^116) == 0)
	goto I
H:
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	K = base.B2i32(ag^8028914708389393012|(ah^114) == 0)
	if l != 0 {
		B = h
		C = K
		goto i
	}
	s = K
	goto d
}
func Fn89(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, l, n, o, p, q, r, s, D, E, t, g, u, v int32
	var w, x, y, F, h, z, G, i, A, H int32
	var c, d, B, j, e, k int64
	C = m.G0
	b = C - 32
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(c) < 1000 {
		g = 20
		e = c
		goto a
	}
	f = 20
	d = c
b:
	l = b + 12 + f
	n = -4
	B = 10000
	j = base.I64_div_u_s(d, B)
	o = base.I32_wrap_i64(d - j*B)
	p = 65535
	q = 100
	r = base.I32_div_u_s(o&p, q)
	s = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(r<<(uint(s)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((o-r*q)&p<<(uint(s)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(E)
	t = f + n
	if 9999999 < uint64(d) {
		f = t
		d = j
		goto b
	}
	g = t
	e = j
a:
	if uint64(e) <= 9 {
		h = g
		k = e
		goto c
	}
	u = g + -2
	v = base.I32_wrap_i64(e)
	w = 65535
	x = 100
	y = base.I32_div_u_s(v&w, x)
	F = int32(*(*uint16)(unsafe.Add(a, uint32((v-y*x)&w<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(b+12+u))) = uint16(F)
	h = u
	k = base.I64_extend_i32_u(y)
c:
	if c == 0 {
		goto d
	}
	if k == 0 {
		i = h
		goto e
	}
d:
	z = h + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b+12+z))) = uint8(G)
	i = z
e:
	A = 1
	H = Fn109(m, l1, A, A, 0, b+12+i, 20-i)
	a = m.M
	m.G0 = b + 32
	return H
}
func Fn100(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, A, d, p, B, e, q, C, f, r, D, s, t, u int32
	var g, h, E, i, F, v, w, G, x, j, y, b, H, z, k, l int32
	n = 0
	if uint32(l0) < 65024 {
		goto b
	}
	c = 6
c:
	o = c + 3
	A = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[6])))
	if uint32(l0) < uint32(A&2097151) {
		goto d
	}
	d = o
e:
	p = d + 1
	B = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[6])))
	if uint32(l0) < uint32(B&2097151) {
		goto f
	}
	e = p
g:
	q = e + 1
	C = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[6])))
	if uint32(l0) < uint32(C&2097151) {
		goto h
	}
	f = q
i:
	r = 2
	D = *(*int32)(unsafe.Add(a, uint32(f<<(uint(r)%32))+uint32(_consts[6])))
	s = 11
	t = D << (uint(s) % 32)
	u = l0 << (uint(s) % 32)
	g = base.B2i32(t == u) + base.B2i32(uint32(t) < uint32(u)) + f
	h = g << (uint(r) % 32)
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	i = int32(uint32(E) >> 21)
	if 10 < uint32(g) {
		w = 35
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	v = int32(uint32(F) >> 21)
	if g == 0 {
		x = n
		j = v
		goto k
	}
	w = v
j:
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	x = G & 2097151
	j = w
k:
	if j+(i^-1) == 0 {
		l = i
		goto a
	}
	y = 0
	b = i
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	z = y + H
	if uint32(l0-x) < uint32(z) {
		l = b
		goto a
	}
	k = b + 1
	if j+-1 != k {
		y = z
		b = k
		goto l
	}
	l = k
a:
	return l & 1
b:
	c = n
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
}
func Fn101(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, A, d, p, B, e, q, C, f, r, D, s, t, u int32
	var g, h, E, i, F, v, w, G, x, j, y, b, H, z, k, l int32
	n = 0
	if uint32(l0) < 69821 {
		goto b
	}
	c = 5
c:
	o = c + 3
	A = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[10])))
	if uint32(l0) < uint32(A&2097151) {
		goto d
	}
	d = o
e:
	p = d + 1
	B = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[10])))
	if uint32(l0) < uint32(B&2097151) {
		goto f
	}
	e = p
g:
	q = e + 1
	C = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[10])))
	if uint32(l0) < uint32(C&2097151) {
		goto h
	}
	f = q
i:
	r = 2
	D = *(*int32)(unsafe.Add(a, uint32(f<<(uint(r)%32))+uint32(_consts[10])))
	s = 11
	t = D << (uint(s) % 32)
	u = l0 << (uint(s) % 32)
	g = base.B2i32(t == u) + base.B2i32(uint32(t) < uint32(u)) + f
	h = g << (uint(r) % 32)
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	i = int32(uint32(E) >> 21)
	if 9 < uint32(g) {
		w = 43
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	v = int32(uint32(F) >> 21)
	if g == 0 {
		x = n
		j = v
		goto k
	}
	w = v
j:
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	x = G & 2097151
	j = w
k:
	if j+(i^-1) == 0 {
		l = i
		goto a
	}
	y = 0
	b = i
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))))
	z = y + H
	if uint32(l0-x) < uint32(z) {
		l = b
		goto a
	}
	k = b + 1
	if j+-1 != k {
		y = z
		b = k
		goto l
	}
	l = k
a:
	return l & 1
b:
	c = n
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
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, e, f, g, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn102(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn102(m, o, l7, l8, l9, l10)
	a = m.M
	q = Fn102(m, p, l11, l12, l13, l14)
	a = m.M
	r = Fn102(m, q, l15, l16, l17, l18)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 1068996, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 1069373, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, s, e, f, g, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn102(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn102(m, o, l7, l8, l9, l10)
	a = m.M
	q = Fn102(m, p, l11, l12, l13, l14)
	a = m.M
	r = Fn102(m, q, l15, l16, l17, l18)
	a = m.M
	s = Fn102(m, r, l19, l20, l21, l22)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1068996, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 1069373, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, d, f, e, l, n, o, g, p, q, r, s, t, C, D int32
	var u, h, c, v, w, x, y, E, i, j, z, F, k, A, G int32
	B = m.G0
	b = B - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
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
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(t)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32((p-s*r)&q<<(uint(t)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(D)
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b+6+z))) = uint8(F)
	k = z
f:
	A = 1
	G = Fn109(m, l1, A, A, 0, b+6+k, 10-k)
	a = m.M
	m.G0 = b + 16
	return G
c:
	v = h + -2
	w = 65535
	x = 100
	y = base.I32_div_u_s(c&w, x)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((c-y*x)&w<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+v))) = uint16(E)
	i = y
	j = v
	goto d
}
func Fn148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, g, v, R, c, e, h, f, w, x, y, i, z, A, B int32
	var C, D, S, T, E, j, d, F, G, H, I, U, k, l, J, V int32
	var n, K, W, X, o, p, Y, q, L, N, Z, aa, r, s, ab, t int32
	var O, P, ac, u int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	y = 10000
	i = base.I32_div_u_s(f, y)
	z = f - i*y
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(D)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(T)
	E = h + x
	if 9999999 < uint32(f) {
		h = E
		f = i
		goto e
	}
	j = E
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	J = l + -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+J))) = uint8(V)
	n = J
i:
	K = 1
	W = Fn109(m, l1, K, K, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = W
a:
	m.G0 = b + 16
	return u
c:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 0
	s = aa
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+7))) = uint8(ab)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	P = 8
	ac = Fn109(m, l1, 1, 1074381, 2, b+P+t+P, 0-t)
	a = m.M
	u = ac
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 0
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+7))) = uint8(Y)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	N = 8
	Z = Fn109(m, l1, 1, 1074381, 2, b+N+q+N, 0-q)
	a = m.M
	u = Z
	goto a
f:
	F = j + -2
	G = 65535
	H = 100
	I = base.I32_div_u_s(d&G, H)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((d-I*H)&G<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+F))) = uint16(U)
	k = I
	l = F
	goto g
}
func Fn149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, g, v, S, c, h, w, x, y, z, A, B, C, T, U int32
	var D, i, E, F, G, H, I, V, j, J, W, k, K, X, l, L int32
	var Y, n, Z, o, N, aa, p, ab, q int32
	var d, e, O, r, f, s, ac, t, P, ad, u, Q int64
	R = m.G0
	b = R - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	S = m.G0
	c = S - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(d) < 1000 {
		i = 20
		f = d
		goto d
	}
	h = 20
	e = d
e:
	w = c + 12 + h
	x = -4
	O = 10000
	r = base.I64_div_u_s(e, O)
	y = base.I32_wrap_i64(e - r*O)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(U)
	D = h + x
	if 9999999 < uint64(e) {
		h = D
		e = r
		goto e
	}
	i = D
	f = r
d:
	if uint64(f) <= 9 {
		j = i
		s = f
		goto f
	}
	E = i + -2
	F = base.I32_wrap_i64(f)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	V = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+E))) = uint16(V)
	j = E
	s = base.I64_extend_i32_u(I)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		k = j
		goto h
	}
g:
	J = j + -1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+J))) = uint8(W)
	k = J
h:
	K = 1
	X = Fn109(m, l1, K, K, 0, c+12+k, 20-k)
	a = m.M
	m.G0 = c + 32
	q = X
a:
	m.G0 = b + 16
	return q
c:
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	o = 0
	u = ad
i:
	N = 15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&N)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+o+N))) = uint8(aa)
	p = o + -1
	Q = int64(uint64(u) >> 4)
	if Q != 0 {
		o = p
		u = Q
		goto i
	}
	ab = Fn109(m, l1, 1, 1074381, 2, b+p+16, 0-p)
	a = m.M
	q = ab
	goto a
b:
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	l = 0
	t = ac
j:
	L = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&L)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+l+L))) = uint8(Y)
	n = l + -1
	P = int64(uint64(t) >> 4)
	if P != 0 {
		l = n
		t = P
		goto j
	}
	Z = Fn109(m, l1, 1, 1074381, 2, b+n+16, 0-n)
	a = m.M
	q = Z
	goto a
}
func Fn150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, e, b, k, l, n, o, p, q, r, s, f, g, h, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 1074383, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn102(m, b+8, 1074192, 4, l0+e, 1074176)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn102(m, p, 1074389, 5, q, r)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1068996, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 1069373, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, n, o, p, e, q, r, s, t, u, f int32
	var v, w, x, g, y, z, A, B, c int32
	var h int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch j {
	default:
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
		d = b + 8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		h = 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(22))<<(uint(h)%64) | base.I64_extend_i32_u(d)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(23))<<(uint(h)%64) | base.I64_extend_i32_u(b+12)
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = Fn91(m, l, n, 1060990, b+16)
		a = m.M
		c = o
	case 1:
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		q = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[16])))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
		s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		t = *(*int32)(unsafe.Add(a, uint32(s)+12))
		u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, p, q, r)
		a = m.M
		c = u
	case 2:
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		w = *(*int32)(unsafe.Add(a, uint32(f)+4))
		x = Fn117(m, l1, v, w)
		a = m.M
		c = x
	case 3:
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		z = *(*int32)(unsafe.Add(a, uint32(g)+4))
		A = *(*int32)(unsafe.Add(a, uint32(z)+16))
		B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, y, l1)
		a = m.M
		c = B
	}
	m.G0 = b + 32
	return c
}
func Fn153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, d, n, f, g, e, o, p, q, h, r, s, t, u, v int32
	var D, E, w, i, c, x, y, z, A, F, j, k, B, G, l, H int32
	C = m.G0
	b = C - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = d >> 31
	f = d ^ n - n
	if uint32(f) < 1000 {
		i = 10
		c = f
		goto a
	}
	g = 10
	e = f
b:
	o = b + 6 + g
	p = -4
	q = 10000
	h = base.I32_div_u_s(e, q)
	r = e - h*q
	s = 65535
	t = 100
	u = base.I32_div_u_s(r&s, t)
	v = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(v)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((r-u*t)&s<<(uint(v)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(o+-2))) = uint16(E)
	w = g + p
	if 9999999 < uint32(e) {
		g = w
		e = h
		goto b
	}
	i = w
	c = h
a:
	if 9 < uint32(c) {
		goto c
	}
	j = c
	k = i
d:
	if d == 0 {
		goto e
	}
	if j == 0 {
		l = k
		goto f
	}
e:
	B = k + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b+6+B))) = uint8(G)
	l = B
f:
	H = Fn109(m, l1, int32(uint32(d^-1)>>31), 1, 0, b+6+l, 10-l)
	a = m.M
	m.G0 = b + 16
	return H
c:
	x = i + -2
	y = 65535
	z = 100
	A = base.I32_div_u_s(c&y, z)
	F = int32(*(*uint16)(unsafe.Add(a, uint32((c-A*z)&y<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+x))) = uint16(F)
	j = A
	k = x
	goto d
}
func Fn155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, b, f, h, i, j, k, l, n, t, u, o, p, v, d int32
	var e, q, w, g, r, x int32
	s = m.G0
	c = s - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto b
	}
	f = 1
	h = 10000
	i = base.I32_div_u_s(b, h)
	j = b - i*h
	k = 65535
	l = 100
	n = base.I32_div_u_s(j&k, l)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n<<(uint(f)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(t)
	u = int32(*(*uint16)(unsafe.Add(a, uint32((j-n*l)&k<<(uint(f)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(u)
	d = f
	e = i
a:
	if b == 0 {
		goto c
	}
	if e == 0 {
		g = d
		goto d
	}
c:
	q = d + -1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+q))) = uint8(w)
	g = q
d:
	r = 1
	x = Fn109(m, l1, r, r, 0, c+11+g, 5-g)
	a = m.M
	m.G0 = c + 16
	return x
b:
	if uint32(b) < 10 {
		d = 5
		e = b
		goto a
	}
	o = 100
	p = base.I32_div_u_s(b, o)
	v = int32(*(*uint16)(unsafe.Add(a, uint32((b-p*o)&65535<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(v)
	d = 3
	e = p
	goto a
}
func Fn161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, v, R, c, e, w, g, h, f, x, y, z, i, A, B int32
	var C, D, E, S, T, F, j, d, G, H, I, J, U, k, l, K int32
	var V, n, W, X, o, p, Y, q, L, N, Z, aa, r, s, ab, t int32
	var O, P, ac, u int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = e >> 31
	g = e ^ w - w
	if uint32(g) < 1000 {
		j = 10
		d = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(E)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((A-D*C)&B<<(uint(E)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(T)
	F = h + y
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	K = l + -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(V)
	n = K
i:
	W = Fn109(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = W
a:
	m.G0 = b + 16
	return u
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 0
	s = aa
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+7))) = uint8(ab)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	P = 8
	ac = Fn109(m, l1, 1, 1074381, 2, b+P+t+P, 0-t)
	a = m.M
	u = ac
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+7))) = uint8(Y)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	N = 8
	Z = Fn109(m, l1, 1, 1074381, 2, b+N+q+N, 0-q)
	a = m.M
	u = Z
	goto a
f:
	G = j + -2
	H = 65535
	I = 100
	J = base.I32_div_u_s(d&H, I)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((d-J*I)&H<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(U)
	k = J
	l = G
	goto g
}
func Fn162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, e, c, d, a, l, f, g, n, o, h, i, p int32
	var j int64
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = k & 2097152
	if e != 0 {
		c = 1068932
	} else {
		c = 1
	}
	d = int32(uint32(e) >> 21)
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		o = Fn140(m, l1, j, a, 100000000, c, d, 1074417, 1)
		b = m.M
		return o
	}
	if 999999 < uint32(a) {
		h = 1000000
		i = base.I32_div_u_s(a, h)
		p = Fn140(m, l1, base.I64_extend_i32_u(i), a-i*h, 100000, c, d, 1074415, 2)
		b = m.M
		return p
	}
	if 999 < uint32(a) {
		f = 1000
		g = base.I32_div_u_s(a, f)
		n = Fn140(m, l1, base.I64_extend_i32_u(g), a-g*f, 100, c, d, 1074412, 3)
		b = m.M
		return n
	}
	l = Fn140(m, l1, base.I64_extend_i32_u(a), 0, 1, c, d, 1074410, 2)
	b = m.M
	return l
}
func Fn163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, f, n, o, p, q, r, s, t, E, F, u, g, v, w int32
	var x, y, z, G, h, A, H, i, I int32
	var c, B, j, d, C, k, e, l int64
	D = m.G0
	b = D - 32
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	B = c >> 63
	j = c ^ B - B
	if uint64(j) < 1000 {
		g = 20
		e = j
		goto a
	}
	f = 20
	d = j
b:
	n = b + 12 + f
	o = -4
	C = 10000
	k = base.I64_div_u_s(d, C)
	p = base.I32_wrap_i64(d - k*C)
	q = 65535
	r = 100
	s = base.I32_div_u_s(p&q, r)
	t = 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(t)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32((p-s*r)&q<<(uint(t)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(n+-2))) = uint16(F)
	u = f + o
	if 9999999 < uint64(d) {
		f = u
		d = k
		goto b
	}
	g = u
	e = k
a:
	if uint64(e) <= 9 {
		h = g
		l = e
		goto c
	}
	v = g + -2
	w = base.I32_wrap_i64(e)
	x = 65535
	y = 100
	z = base.I32_div_u_s(w&x, y)
	G = int32(*(*uint16)(unsafe.Add(a, uint32((w-z*y)&x<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(b+12+v))) = uint16(G)
	h = v
	l = base.I64_extend_i32_u(z)
c:
	if c == 0 {
		goto d
	}
	if l == 0 {
		i = h
		goto e
	}
d:
	A = h + -1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(b+12+A))) = uint8(H)
	i = A
e:
	I = Fn109(m, l1, base.B2i32(-1 < c), 1, 0, b+12+i, 20-i)
	a = m.M
	m.G0 = b + 32
	return I
}
func Fn166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, k, l, n, o, p, e, f, q, g, h, r, s, t int32
	var d, u, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if k&24 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		if uint32(c) < 128 {
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
			d = 1
		} else {
			e = c&63 | -128
			f = int32(uint32(c) >> 6)
			if 2048 <= uint32(c) {
				g = int32(uint32(c) >> 12)
				h = f&63 | -128
				if 65535 < uint32(c) {
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
					*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(h)
					s = g&63 | -128
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(s)
					t = int32(uint32(c)>>18) | -16
					*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
					d = 4
				} else {
					*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
					r = g | 224
					*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
					d = 3
				}
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(e)
				q = f | 192
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				d = 2
			}
		}
		u = Fn117(m, l1, b+12, d)
		a = m.M
		i = u
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = *(*int32)(unsafe.Add(a, uint32(n)+16))
		p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l, c)
		a = m.M
		i = p
	}
	m.G0 = b + 16
	return i
}
func Fn188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, i, a, e, f, j, g, h, k, l, n, d, o int32
	c = l1
	i = m.G0
	a = i - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		d = 1
	} else {
		e = c&63 | -128
		f = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			g = int32(uint32(c) >> 12)
			h = f&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(e)
				*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(h)
				l = g&63 | -128
				*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(l)
				n = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(n)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(e)
				*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(h)
				k = g | 224
				*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(k)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(e)
			j = f | 192
			*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(j)
			d = 2
		}
	}
	o = Fn181(m, l0, a+12, d)
	b = m.M
	m.G0 = a + 16
	return o
}
func Fn193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -1 < c {
		goto c
	}
	d = c & 2147483647
	if 14 < uint32(d) {
		goto a
	}
	if int32(base.Ui32(int32(31231))>>(uint(c&65535)%32))&1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[18])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, h, i)
	a = m.M
	e = l
b:
	m.G0 = b + 16
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(22))<<32 | base.I64_extend_i32_u(b+4)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = Fn91(m, q, r, 1049765, b+8)
	a = m.M
	e = s
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(1))<<32 | base.I64_extend_i32_u(b+4)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = Fn91(m, n, o, 1049747, b+8)
	a = m.M
	e = p
	goto b
}
func Fn195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, v, R, c, e, w, g, h, f, x, y, z, i, A, B int32
	var C, D, E, S, T, F, j, d, G, H, I, J, U, k, l, K int32
	var V, n, W, X, o, p, Y, q, L, N, Z, aa, r, s, ab, t int32
	var O, P, ac, u int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = e >> 31
	g = e ^ w - w
	if uint32(g) < 1000 {
		j = 10
		d = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(E)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((A-D*C)&B<<(uint(E)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(T)
	F = h + y
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	K = l + -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(V)
	n = K
i:
	W = Fn109(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = W
a:
	m.G0 = b + 16
	return u
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 0
	s = aa
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+7))) = uint8(ab)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	P = 8
	ac = Fn109(m, l1, 1, 1074381, 2, b+P+t+P, 0-t)
	a = m.M
	u = ac
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+7))) = uint8(Y)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	N = 8
	Z = Fn109(m, l1, 1, 1074381, 2, b+N+q+N, 0-q)
	a = m.M
	u = Z
	goto a
f:
	G = j + -2
	H = 65535
	I = 100
	J = base.I32_div_u_s(d&H, I)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((d-J*I)&H<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(U)
	k = J
	l = G
	goto g
}
func Fn196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, u, Q, c, e, g, f, v, w, x, h, y, z, A, B int32
	var C, R, S, D, i, d, E, F, G, H, T, j, k, I, U, l int32
	var J, V, W, n, o, X, p, K, L, Y, Z, q, r, aa, s, N int32
	var O, ab, t int32
	P = m.G0
	b = P - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 1000 {
		i = 10
		d = e
		goto d
	}
	g = 10
	f = e
e:
	v = c + 6 + g
	w = -4
	x = 10000
	h = base.I32_div_u_s(f, x)
	y = f - h*x
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(S)
	D = g + w
	if 9999999 < uint32(f) {
		g = D
		f = h
		goto e
	}
	i = D
	d = h
d:
	if 9 < uint32(d) {
		goto f
	}
	j = d
	k = i
g:
	if e == 0 {
		goto h
	}
	if j == 0 {
		l = k
		goto i
	}
h:
	I = k + -1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+I))) = uint8(U)
	l = I
i:
	J = 1
	V = Fn109(m, l1, J, J, 0, c+6+l, 10-l)
	a = m.M
	m.G0 = c + 16
	t = V
a:
	m.G0 = b + 16
	return t
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 0
	r = Z
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+q+7))) = uint8(aa)
	s = q + -1
	N = int32(uint32(r) >> 4)
	if N != 0 {
		q = s
		r = N
		goto j
	}
	O = 8
	ab = Fn109(m, l1, 1, 1074381, 2, b+O+s+O, 0-s)
	a = m.M
	t = ab
	goto a
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 0
	o = W
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+n+7))) = uint8(X)
	p = n + -1
	K = int32(uint32(o) >> 4)
	if K != 0 {
		n = p
		o = K
		goto k
	}
	L = 8
	Y = Fn109(m, l1, 1, 1074381, 2, b+L+p+L, 0-p)
	a = m.M
	t = Y
	goto a
f:
	E = i + -2
	F = 65535
	G = 100
	H = base.I32_div_u_s(d&F, G)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((d-H*G)&F<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+E))) = uint16(T)
	j = H
	k = E
	goto g
}
func Fn205(m *base.Module, l0 int32) {
	a := m.M
	var d, j, g, q, h, e, r, k, f, b, i, l, n, o, s, c int32
	var t, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	b = 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(int32(uint32(i)>>2)) <= uint32(b) {
		goto b
	}
	if uint32(i) < uint32(b) {
		goto e
	}
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto f
	}
	Fn1868(m, l)
	a = m.M
	p = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = d << 2
	q = *(*int32)(unsafe.Add(a, uint32(j+g+-4)))
	if q != 0 {
		b = d
		goto a
	}
	if g != 0 {
		goto h
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	b = f
	goto a
h:
	h = g
	e = d & 1073741823
i:
	r = *(*int32)(unsafe.Add(a, uint32(j+-4+h)))
	if r != 0 {
		goto j
	}
	k = h + -4
	if k != 0 {
		h = k
		e = e + -1
		goto i
	}
	f = 0
	goto c
j:
	if uint32(d) < uint32(e) {
		b = d
		goto a
	}
	f = e
	goto c
b:
	return
e:
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1076713
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = b << 2
	o = Fn1870(m, l, n)
	a = m.M
	if o != 0 {
		p = o
		goto g
	}
	Fn34(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, k, c, g, h, r, d, e, i, l, j, s, n, o, t int32
	var u, f, v, p int32
	var w int64
	q = m.G0
	b = q - 32
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto d
	}
	i = 4
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn207(m, b+8, b+20, l2)
	a = m.M
	if l2&1 != 0 {
		goto e
	}
	l = 2
f:
	if k != 0 {
		goto g
	}
	j = l
h:
	if j == 1 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		goto j
	}
	n = 1
k:
	f = n
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
l:
	Fn34(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p = 4
	Fn1632(m, p, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c << 2
	e = Fn1865(m, d)
	a = m.M
	if e == 0 {
		goto l
	}
	if d == 0 {
		i = e
		goto b
	}
	base.MemoryCopy(m, e, r, d)
	i = e
	goto b
c:
	g = Fn1865(m, 4)
	a = m.M
	if g == 0 {
		goto m
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	f = 2
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	o = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(t) < 4 {
		f = o
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1868(m, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17179869184
	f = o
	goto a
e:
	l = 0
	goto f
g:
	j = k
	goto h
j:
	n = j
	goto k
}
func Fn211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, j, o, c, d, p, k, e, l, n, g, h, i, q, r int32
	var s int32
	var t, u, v, w int64
	_, _ = r, s
	if l2 == 0 {
		goto a
	}
	f = l2 << 2
	b = Fn1865(m, f)
	a = m.M
	if b == 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, b, l1, f)
f:
	j = l2 << 2
	o = *(*int32)(unsafe.Add(a, uint32(b+j+-4)))
	if o == 0 {
		goto g
	}
	g = l2
	h = b
	i = l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(q)
	return
a:
	s = 0
	v = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	return
c:
	Fn1868(m, b)
	a = m.M
	goto a
e:
	Fn34(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = 0
	t = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	Fn1868(m, b)
	a = m.M
	return
h:
	if 4 <= uint32(l2) {
		goto c
	}
	goto d
g:
	c = l2
	d = j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b+-4+d)))
	if p != 0 {
		goto j
	}
	k = d + -4
	if k == 0 {
		goto h
	}
	c = c + -1
	d = k
	goto i
j:
	if uint32(c) < uint32(l2) {
		goto k
	}
	e = l2
l:
	if uint32(int32(uint32(l2)>>2)) <= uint32(c) {
		goto m
	}
	if d == 0 {
		goto c
	}
	l = e << 2
	n = Fn1870(m, b, l)
	a = m.M
	if n != 0 {
		g = e
		h = n
		i = e
		goto b
	}
	Fn34(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = c
	goto l
m:
	if d == 0 {
		goto d
	}
	g = l2
	h = b
	i = e
	goto b
}
func Fn235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, g, v, R, c, e, h, f, w, x, y, i, z, A, B int32
	var C, D, S, T, E, j, d, F, G, H, I, U, k, l, J, V int32
	var n, K, W, X, o, p, Y, q, L, N, Z, aa, r, s, ab, t int32
	var O, P, ac, u int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	y = 10000
	i = base.I32_div_u_s(f, y)
	z = f - i*y
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(D)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(T)
	E = h + x
	if 9999999 < uint32(f) {
		h = E
		f = i
		goto e
	}
	j = E
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	J = l + -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+J))) = uint8(V)
	n = J
i:
	K = 1
	W = Fn109(m, l1, K, K, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = W
a:
	m.G0 = b + 16
	return u
c:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 0
	s = aa
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+7))) = uint8(ab)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	P = 8
	ac = Fn109(m, l1, 1, 1074381, 2, b+P+t+P, 0-t)
	a = m.M
	u = ac
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 0
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+7))) = uint8(Y)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	N = 8
	Z = Fn109(m, l1, 1, 1074381, 2, b+N+q+N, 0-q)
	a = m.M
	u = Z
	goto a
f:
	F = j + -2
	G = 65535
	H = 100
	I = base.I32_div_u_s(d&G, H)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((d-I*H)&G<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+F))) = uint16(U)
	k = I
	l = F
	goto g
}
func Fn246(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, E, n, F, d, e, o, p, q, f, r, G, s, g, t int32
	var u, h, i, H, I, v, J, K, L, b, j, w, N, x, k, O int32
	var P, Q, R, y, z, A, l, B, C, S int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = D
d:
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == E {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	C = c
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S + -1
	return C
g:
	return 0
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto h
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = n
	e = F
i:
	o = d << 3
	p = e + o
	q = p + -4
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
		goto j
	}
	r = base.I32_ctz(f)
	*(*int32)(unsafe.Add(a, uint32(q))) = f & base.I32_rotl(int32(-2), r)
	G = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	s = G + r*12
	g = s + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 2 {
		goto k
	}
	switch t {
	default:
		C = g
		goto f
	case 1:
		goto l
	}
m:
	goto g
b:
	if l != 0 {
		d = l
		e = B
		goto i
	}
	goto m
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(v)+392))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != K {
		goto c
	}
	L = m.G0
	b = L - 16
	m.G0 = b
	j = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = w << 1
	if uint32(j) < uint32(x) {
		goto n
	}
	k = j
o:
	Fn433(m, b+j, w, N, k, 4, 8)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O != 1 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27(m, P, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	H = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i + I<<2
	c = i
	goto d
j:
	u = d + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	l = u
	B = e
	goto b
c:
	y = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = z + o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(A))) = v + 8
	l = y
	B = z
	goto b
n:
	k = x
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	m.G0 = b + 16
	goto c
}
func Fn264(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, k, g, l, h, i, n, o, p, q, z, f, r int32
	var s, t, A, u, B, j, C, v int32
	var D, E, F, w, G, x, y, H int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = Fn1865(m, 20)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.I32_wrap_i64(E)
	g = e & k
	F = *(*int64)(unsafe.Add(a, uint32(b+g)))
	w = F & -9187201950435737472
	if w != 0 {
		y = w
		n = g
		goto c
	}
	l = g
	h = 8
d:
	i = (l + h) & e
	G = *(*int64)(unsafe.Add(a, uint32(b+i)))
	x = G & -9187201950435737472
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
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	q = int32(uint32(base.I32_wrap_i64(base.I64_ctz(H&-9187201950435737472))) >> 3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	f = q
	r = z
e:
	s = int32(uint32(k) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(s)
	t = -8
	*(*uint8)(unsafe.Add(a, uint32(b+(f+t)&e+8))) = uint8(s)
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A - r&u
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + u
	j = b - f<<4
	*(*int32)(unsafe.Add(a, uint32(j+t))) = d
	*(*int64)(unsafe.Add(a, uint32(j+-16))) = D
	v = j
f:
	return v + -8
b:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = C
	goto f
}
func Fn267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, u, c, v, g, d, h, i, j, w, k, l, n, o, x, p int32
	var e, y, q, r, s, z, b, t int32
	f = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	Fn268(m, l1, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if int32(uint32(v)>>(uint(g)%32))&1 == f {
		b = f
		goto a
	}
	d = l0 + g&31<<4 + 8
	h = 5
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 2 {
		goto d
	}
	switch i {
	default:
	case 1:
		goto e
	}
	j = d + 8
	w = Fn269(m, l1, j)
	a = m.M
	if w != 0 {
		goto f
	}
	k = 0
g:
	b = k
a:
	m.G0 = c + 16
	if b != 0 {
		goto h
	}
	t = 0
i:
	return t
b:
	b = 0
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = int32(uint32(g) >> (uint(h) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(r)+520))
	if int32(uint32(z)>>(uint(s)%32))&1 != 0 {
		d = r + s&31<<4 + 8
		h = h + 5
		goto c
	}
	goto b
e:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o == l {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = o << 3
	e = x
j:
	y = Fn269(m, l1, e)
	a = m.M
	if y != 0 {
		b = e
		goto a
	}
	q = p + -8
	if q == 0 {
		goto b
	}
	p = q
	e = e + 8
	goto j
f:
	k = j
	goto g
h:
	t = b + 4
	goto i
}
func Fn273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, d, s, e, f, g, h, l, t, n, o, u, i, j, k int32
	var p, q, v, b int32
	c = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	Fn268(m, l1, d+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if int32(uint32(s)>>(uint(e)%32))&1 == c {
		b = c
		goto a
	}
	f = l0 + e&31*12 + 8
	g = 5
b:
	h = f + 4
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 2 {
		goto c
	}
	switch l {
	default:
	case 1:
		goto d
	}
	t = Fn269(m, l1, h)
	a = m.M
	b = t
a:
	m.G0 = d + 16
	return b
e:
	b = c
	goto a
c:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = int32(uint32(e) >> (uint(g) % 32))
	v = *(*int32)(unsafe.Add(a, uint32(p)+392))
	if int32(uint32(v)>>(uint(q)%32))&1 != 0 {
		f = p + q&31*12 + 8
		g = g + 5
		goto b
	}
	goto e
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = u
	j = o<<2 + -4
f:
	k = Fn269(m, l1, i)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -4
		goto f
	}
	b = k
	goto a
}
func Fn276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, i, h, q, d, e, j, r, s, b, t, f, u, g, c int32
	var k, l, n int32
	var v, w int64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch o&3 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
a:
	c = Fn1865(m, 16)
	a = m.M
	if c != 0 {
		goto e
	}
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn34(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = i ^ 3
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = q
g:
	if 4294967293 < uint32(d) {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == d {
		goto i
	}
	j = e
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	if e != d {
		d = e
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = i
	l = s
	n = r
	goto b
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 0 {
		goto k
	}
	g = 1
	goto a
i:
	j = d + 1
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn1865(m, b)
	a = m.M
	if f == 0 {
		goto f
	}
	if b == 0 {
		g = f
		goto a
	}
	base.MemoryCopy(m, f, t, b)
	g = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	k = c | 3
	l = g
	n = b
	goto b
}
func Fn278(m *base.Module, l0 int32) {
	a := m.M
	var b, d, k, e, f, l, g, n, h, o, p, i, q, r, s, z int32
	var t, u, v, A, B, w int32
	var C, j, D, x, y, c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+24))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)+12))
			C = *(*int64)(unsafe.Add(a, uint32(e)))
			f = e
			l = k
			g = e + 8
			j = (C ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -128
						D = *(*int64)(unsafe.Add(a, uint32(h)))
						x = -9187201950435737472
						y = D & x
						if y == x {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = y ^ -9187201950435737472
				}
				r = i - base.I32_wrap_i64(base.I64_ctz(c))<<1&240 + -8
				s = *(*int32)(unsafe.Add(a, uint32(r)))
				z = *(*int32)(unsafe.Add(a, uint32(s)))
				t = z + -1
				*(*int32)(unsafe.Add(a, uint32(s))) = t
				if t != 0 {
				} else {
					Fn367(m, r)
					a = m.M
				}
				u = l + -1
				if u != 0 {
					f = i
					l = u
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		v = d << 4
		if v+d == -25 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(b)+12))
			Fn1868(m, A-v+-16)
			a = m.M
		}
	}
	if b == -1 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		w = B + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
		if w != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	return
}
func Fn286(m *base.Module, l0 int32) {
	a := m.M
	var n, d, o, g, p, b, h, q, r, s, i, e, t, c, j, u int32
	var v, w, k, f, x, l int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 3
	if o&g != g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
		b = p ^ 3
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + -1
		if h != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)))
			if q == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn1868(m, r)
				a = m.M
			}
			Fn1868(m, b)
			a = m.M
		}
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	i = 3
	if s&i != i {
	} else {
		e = l0 + 20
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16843009
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e))) = 72340172838076673
		c = t ^ 3
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -1
		if j != 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(c)))
			if u == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, v)
				a = m.M
			}
			Fn1868(m, c)
			a = m.M
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if k&7 != 0 {
		} else {
			f = k + -8
			x = *(*int32)(unsafe.Add(a, uint32(f)))
			l = x + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = l
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
			if l != 0 {
			} else {
				Fn244(m, d+12)
				a = m.M
			}
		}
	}
	m.G0 = d + 16
	return
}
func Fn297(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, ay, b, c, az, I, i, j, d, q, J, aA, aB, aC, aD, k int32
	var aE, K, L, N, r, s, t, u, O, P, aF, l, aG, aH, aI, aJ int32
	var aK, Q, aL, aM, aN, R, aO, S, v, aP, T, w, aQ, U, V, W int32
	var X, Y, Z, aa, n, ab, ac, ad, o, e, x, f, y, ae, af, aR int32
	var ag, aS, ah, aT, ai, z, aU, A, B, C, aj, ak, al, D, aV, E int32
	var F, am, G, H, p, g, an, aW, ao, ap, aX, aq, ar, aY, as, at int32
	var aZ, au, av, a0, aw int32
	var ax, a1 int64
	h = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = b + 16
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch az {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = l0
	N = l0 + 12
	r = aD
h:
	W = L
	X = h
	Y = N
	Z = 0
	aa = r
	n = r
	ab = h
	ac = h
	ad = h
i:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(x) <= uint32(e) {
		p = o
		goto c
	}
	if o == 0 {
		goto j
	}
	f = e
	y = o
	ae = x
	af = o
k:
	if af != 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(aR) <= uint32(f) {
		G = f
		H = y
		goto d
	}
	ag = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = ag
	B = y
	C = ae
	aj = 0
	ak = aS + f<<2
m:
	Fn268(m, ak, b+12)
	a = m.M
	if uint32(A) < uint32(C) {
		f = A
		y = B
		ae = C
		af = aj
		goto k
	}
	p = B
c:
	if p == 0 {
		goto e
	}
	g = b + 16
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto n
	}
	Fn245(m, g)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto o
	}
	Fn245(m, b+20)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto p
	}
	Fn338(m, b+24)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(at)))
	au = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto q
	}
	Fn245(m, b+28)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto e
	}
	Fn245(m, b+32)
	a = m.M
e:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	m.G0 = b + 80
	return a1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(i)+264))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+268))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+264))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+268))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = aK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aN + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	T = aP + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	U = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U == 0 {
		goto a
	}
	V = aH - aG + (aJ - aI)
	W = w
	X = l + V
	Y = i
	Z = j
	aa = d
	n = aM
	ab = v
	ac = V
	ad = aL
	goto i
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+264))
	u = 2
	O = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if O == t {
		goto s
	}
	P = s + t<<(uint(u)%32) + O<<(uint(u)%32) + (t^-1)<<(uint(u)%32) + 8
t:
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	l = aF
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+268))
	K = *(*int32)(unsafe.Add(a, uint32(k)+264))
	L = k
	N = k + K<<2 + 8
	r = aE - K
	goto h
g:
	I = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch q - base.B2i32(q != I) {
	default:
	case 1:
		goto u
	case 2:
		l = I
		goto b
	}
	if q&1 != 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = aC
	goto b
u:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+268))
	aB = *(*int32)(unsafe.Add(a, uint32(J)+264))
	l = aA - aB
	goto b
s:
	P = 1092152
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G + 1
	p = H
	goto c
j:
	al = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(D) <= uint32(e) {
		G = e
		H = al
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = e
	F = aV + e<<2
v:
	Fn268(m, F, b+12)
	a = m.M
	if x+-1 == E {
		goto e
	}
	am = E + 1
	if D != am {
		E = am
		F = F + 4
		goto v
	}
	G = D
	H = al
	goto d
l:
	ah = Fn411(m, b+16, f)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = aT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah == 0 {
		p = z
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = ai
	B = z
	C = aU
	aj = z
	ak = ah
	goto m
}
func Fn309(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, D, e, p, E, c, q, r, s, t, h, u, F, f, v int32
	var i, j, k, G, H, w, I, J, K, b, l, x, L, y, n, N int32
	var O, P, Q, o, z, A, B, R, g int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = C
e:
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == D {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 16
	B = d
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R + -1
	g = B
a:
	return g
b:
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == e {
		g = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = p
	q = E
c:
	r = c << 3
	s = q + r
	t = s + -4
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if h == 0 {
		goto h
	}
	u = base.I32_ctz(h)
	*(*int32)(unsafe.Add(a, uint32(t))) = h & base.I32_rotl(int32(-2), u)
	F = *(*int32)(unsafe.Add(a, uint32(s+-8)))
	f = F + u*24
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 2 {
		goto i
	}
	switch v {
	default:
	case 1:
		goto j
	}
	B = f + 8
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)+776))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != J {
		goto d
	}
	K = m.G0
	b = K - 16
	m.G0 = b
	l = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x << 1
	if uint32(l) < uint32(y) {
		goto k
	}
	n = l
l:
	Fn433(m, b+l, x, L, n, 4, 8)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N != 1 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + H<<4
	d = k
	goto e
h:
	i = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if i == 0 {
		g = e
		goto a
	}
	c = i
	goto c
d:
	o = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = z + r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(A))) = w + 8
	if o == 0 {
		g = e
		goto a
	}
	c = o
	q = z
	goto c
k:
	n = y
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	m.G0 = b + 16
	goto d
}
func Fn313(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, D, e, p, E, c, q, r, s, t, h, u, F, f, v int32
	var i, j, k, G, H, w, I, J, K, b, l, x, L, y, n, N int32
	var O, P, Q, o, z, A, B, R, g int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = C
e:
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == D {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	B = d
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R + -1
	g = B
a:
	return g
b:
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == e {
		g = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = p
	q = E
c:
	r = c << 3
	s = q + r
	t = s + -4
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if h == 0 {
		goto h
	}
	u = base.I32_ctz(h)
	*(*int32)(unsafe.Add(a, uint32(t))) = h & base.I32_rotl(int32(-2), u)
	F = *(*int32)(unsafe.Add(a, uint32(s+-8)))
	f = F + u<<4
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 2 {
		goto i
	}
	switch v {
	default:
	case 1:
		goto j
	}
	B = f + 8
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)+520))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != J {
		goto d
	}
	K = m.G0
	b = K - 16
	m.G0 = b
	l = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x << 1
	if uint32(l) < uint32(y) {
		goto k
	}
	n = l
l:
	Fn433(m, b+l, x, L, n, 4, 8)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N != 1 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + H<<3
	d = k
	goto e
h:
	i = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if i == 0 {
		g = e
		goto a
	}
	c = i
	goto c
d:
	o = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = z + r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(A))) = w + 8
	if o == 0 {
		g = e
		goto a
	}
	c = o
	q = z
	goto c
k:
	n = y
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	m.G0 = b + 16
	goto d
}
func Fn319(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, g, k, h, l, c, i, n, o, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f == 0 {
		} else {
			b = e
			g = f
			for {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				h = 3
				if k&h != h {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
					l = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
					c = l ^ 3
					i = *(*int32)(unsafe.Add(a, uint32(c)+12))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + -1
					if i != 0 {
					} else {
						n = *(*int32)(unsafe.Add(a, uint32(c)))
						if n == 0 {
						} else {
							o = *(*int32)(unsafe.Add(a, uint32(c+4)))
							Fn1868(m, o)
							a = m.M
						}
						Fn1868(m, c)
						a = m.M
					}
				}
				j = g + -1
				if j != 0 {
					b = b + 12
					g = j
					continue
				}
				break
				break
			}
		}
		if d == 0 {
		} else {
			Fn1868(m, e)
			a = m.M
		}
	}
	return
}
func Fn324(m *base.Module, l0 int32) {
	a := m.M
	var p, y, z, A, B, b, q, C, D, E, F, k, G, aw, ax, ay int32
	var az, H, I, J, K, r, L, aA, f, e, s, N, O, P, Q, l int32
	var R, aB, aC, aD, aE, S, T, U, V, t, W, aF, g, X, aG, aH int32
	var aI, aJ, d, u, Y, Z, aa, ab, n, ac, aK, aL, aM, aN, ad, ae int32
	var af, ag, v, ah, aO, h, ai, aj, ak, c, w, al, am, an, ao, o int32
	var ap, aP, aQ, aR, aS, aq, ar, as, at, x, au, aT, i, av, aU, j int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < 0 {
		goto k
	}
	y = 21
l:
	switch y {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto m
	case 14:
		goto n
	case 17, 19:
		goto o
	case 20:
		goto p
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto q
	}
	B = A
	b = z
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < 0 {
		goto s
	}
	C = 21
t:
	switch C {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto u
	case 14:
		goto v
	case 17, 19:
		goto w
	case 20:
		goto x
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto y
	}
	F = E
	k = D
z:
	Fn324(m, k)
	a = m.M
	Fn324(m, k+16)
	a = m.M
	G = F + -1
	if G != 0 {
		F = G
		k = k + 32
		goto z
	}
y:
	if q == 0 {
		goto b
	}
	f = D
f:
	Fn1867(m, f)
	a = m.M
b:
	e = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s < 0 {
		goto A
	}
	N = 21
B:
	switch N {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto C
	case 14:
		goto D
	case 17, 19:
		goto E
	case 20:
		goto F
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto G
	}
	Q = P
	l = O
H:
	Fn324(m, l)
	a = m.M
	Fn324(m, l+16)
	a = m.M
	R = Q + -1
	if R != 0 {
		Q = R
		l = l + 32
		goto H
	}
G:
	if s == 0 {
		goto c
	}
	g = O
g:
	Fn1867(m, g)
	a = m.M
c:
	X = B + -1
	if X != 0 {
		B = X
		b = b + 32
		goto r
	}
q:
	if p == 0 {
		goto a
	}
	j = z
h:
	Fn1868(m, j)
	a = m.M
a:
	return
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj == 0 {
		goto I
	}
	ak = aj
	c = ai
J:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w < 0 {
		goto K
	}
	al = 21
L:
	switch al {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
	case 12:
		goto M
	case 14:
		goto N
	case 17, 19:
		goto O
	case 20:
		goto P
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an == 0 {
		goto Q
	}
	ao = an
	o = am
R:
	Fn324(m, o)
	a = m.M
	Fn324(m, o+16)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		o = o + 32
		goto R
	}
Q:
	if w == 0 {
		goto d
	}
	i = am
i:
	Fn1867(m, i)
	a = m.M
d:
	av = ak + -1
	if av != 0 {
		ak = av
		c = c + 16
		goto J
	}
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aU == 0 {
		goto a
	}
	j = ai
	goto h
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u < 0 {
		goto S
	}
	Y = 21
T:
	switch Y {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto U
	case 14:
		goto V
	case 17, 19:
		goto W
	case 20:
		goto X
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa == 0 {
		goto Y
	}
	ab = aa
	n = Z
Z:
	Fn324(m, n)
	a = m.M
	Fn324(m, n+16)
	a = m.M
	ac = ab + -1
	if ac != 0 {
		ab = ac
		n = n + 32
		goto Z
	}
Y:
	if u == 0 {
		goto e
	}
	h = Z
j:
	Fn1867(m, h)
	a = m.M
e:
	j = d
	goto h
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = aJ
	goto h
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = aH
	goto h
k:
	y = p ^ -2147483648
	goto l
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J == 0 {
		goto aa
	}
	K = J
	r = I
ab:
	Fn324(m, r)
	a = m.M
	L = K + -1
	if L != 0 {
		K = L
		r = r + 16
		goto ab
	}
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA == 0 {
		goto b
	}
	f = I
	goto f
w:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn324(m, H)
	a = m.M
	f = H
	goto f
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = az
	goto f
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = ax
	goto f
s:
	C = q ^ -2147483648
	goto t
F:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U == 0 {
		goto ac
	}
	V = U
	t = T
ad:
	Fn324(m, t)
	a = m.M
	W = V + -1
	if W != 0 {
		V = W
		t = t + 16
		goto ad
	}
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF == 0 {
		goto c
	}
	g = T
	goto g
E:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn324(m, S)
	a = m.M
	g = S
	goto g
D:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = aE
	goto g
C:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = aC
	goto g
A:
	N = s ^ -2147483648
	goto B
X:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af == 0 {
		goto ae
	}
	ag = af
	v = ae
af:
	Fn324(m, v)
	a = m.M
	ah = ag + -1
	if ah != 0 {
		ag = ah
		v = v + 16
		goto af
	}
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == 0 {
		goto e
	}
	h = ae
	goto j
W:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn324(m, ad)
	a = m.M
	h = ad
	goto j
V:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = aN
	goto j
U:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = aL
	goto j
S:
	Y = u ^ -2147483648
	goto T
P:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		goto ag
	}
	at = as
	x = ar
ah:
	Fn324(m, x)
	a = m.M
	au = at + -1
	if au != 0 {
		at = au
		x = x + 16
		goto ah
	}
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aT == 0 {
		goto d
	}
	i = ar
	goto i
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn324(m, aq)
	a = m.M
	i = aq
	goto i
N:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aS
	goto i
M:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aQ
	goto i
K:
	al = w ^ -2147483648
	goto L
}
func Fn330(m *base.Module, l0 int32) {
	a := m.M
	var o, d, f, g, h, b, p, i, q, c, j, r, s, k, e, t int32
	var l, n, u int32
	o = m.G0
	d = o - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
	} else {
		h = g
		b = f
		for {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			i = 3
			if p&i != i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
				q = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
				c = q ^ 3
				j = *(*int32)(unsafe.Add(a, uint32(c)+12))
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -1
				if j != 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if r == 0 {
					} else {
						s = *(*int32)(unsafe.Add(a, uint32(c+4)))
						Fn1868(m, s)
						a = m.M
					}
					Fn1868(m, c)
					a = m.M
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if k&7 != 0 {
			} else {
				e = k + -8
				t = *(*int32)(unsafe.Add(a, uint32(e)))
				l = t + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = l
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
				if l != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			n = h + -1
			if n != 0 {
				h = n
				b = b + 16
				continue
			}
			break
			break
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
	} else {
		Fn1868(m, f)
		a = m.M
	}
	m.G0 = d + 16
	return
}
func Fn341(m *base.Module, l0 int32) {
	a := m.M
	var J, d, l, n, o, e, p, K, q, L, f, b, g, r, h, s int32
	var c, N, t, O, u, v, i, P, w, x, Q, y, z, R, A, B int32
	var S, C, D, E, F, j, G, k, T, H, I int32
	J = m.G0
	d = J - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto e
	}
	o = n
	e = l
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	q = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto g
	}
	L = m.G0
	f = L - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if g == 0 {
		goto b
	}
	r = g
h:
	h = base.I32_ctz(r)
	s = b + 8 + h*12
	c = s + 4
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	switch N {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	u = O + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto a
	}
	Fn251(m, c)
	a = m.M
a:
	if h == 31 {
		goto b
	}
	z = int32(-2) << (uint(h) % 32) & g
	if z != 0 {
		r = z
		goto h
	}
b:
	if b == -1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	if A != 0 {
		goto c
	}
	Fn1867(m, b)
	a = m.M
c:
	m.G0 = f + 16
g:
	B = o + -1
	if B != 0 {
		o = B
		e = e + 4
		goto f
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		Fn1868(m, l)
		a = m.M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == -1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E == 0 {
		goto l
	}
	F = E
	j = D
m:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G&7 != 0 {
		goto d
	}
	k = G + -8
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	H = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	if H != 0 {
		goto d
	}
	Fn244(m, d+12)
	a = m.M
d:
	I = F + -1
	if I != 0 {
		F = I
		j = j + 4
		goto m
	}
l:
	if C != 0 {
		Fn1868(m, D)
		a = m.M
	}
k:
	m.G0 = d + 16
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto a
	}
	Fn294(m, c)
	a = m.M
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&7 != 0 {
		goto a
	}
	i = v + -8
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	if w != 0 {
		goto a
	}
	Fn244(m, f+12)
	a = m.M
	goto a
}
func Fn344(m *base.Module, l0 int32) {
	a := m.M
	var Q, q, R, r, d, k, s, l, t, S, u, T, v, n, U, e int32
	var w, V, W, x, X, y, Y, i, b, Z, z, o, aa, f, A, ab int32
	var ac, ad, B, p, ae, C, af, D, E, ag, F, c, G, H, g, I int32
	var j, ah, J, ai, h, K, aj, ak, L, al, N, O, am, an, P int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch Q {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	r = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+776))
	if k == 0 {
		goto c
	}
	s = k
l:
	l = base.I32_ctz(s)
	Fn344(m, d+8+l*24)
	a = m.M
	if l == 31 {
		goto c
	}
	t = int32(-2) << (uint(l) % 32) & k
	if t != 0 {
		s = t
		goto l
	}
c:
	if d == -1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = S + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	if u != 0 {
		goto d
	}
	Fn1867(m, d)
	a = m.M
d:
	return
a:
	return
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ag + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H == 0 {
		goto m
	}
	g = G + 12
	I = H
n:
	j = g + -12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = 3
	if ah&J != J {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16843009
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j))) = 72340172838076673
	h = ai ^ 3
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K + -1
	if K != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn1867(m, ak)
	a = m.M
o:
	Fn1867(m, h)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	N = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto p
	}
	Fn346(m, g)
	a = m.M
p:
	O = I + -1
	if O != 0 {
		g = g + 16
		I = O
		goto n
	}
m:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 0 {
		goto q
	}
	Fn1867(m, G)
	a = m.M
q:
	if c == -1 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = an + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	if P != 0 {
		goto f
	}
	Fn1867(m, c)
	a = m.M
f:
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	v = 3
	if T&v != v {
		goto g
	}
	n = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16843009
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = 72340172838076673
	e = U ^ 3
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w + -1
	if w != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(e+4)))
		Fn1868(m, W)
		a = m.M
	}
	Fn1868(m, e)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto a
	}
	Y = m.G0
	i = Y - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	z = 3
	if Z&z != z {
		goto h
	}
	o = b + 20
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16843009
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = 72340172838076673
	f = aa ^ 3
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A + -1
	if A != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1867(m, ac)
	a = m.M
r:
	Fn1867(m, f)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B&7 != 0 {
		goto b
	}
	p = B + -8
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	if C != 0 {
		goto b
	}
	Fn244(m, i+12)
	a = m.M
b:
	if b == -1 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = af + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if D != 0 {
		goto i
	}
	Fn1867(m, b)
	a = m.M
i:
	m.G0 = i + 16
	return
}
func Fn345(m *base.Module, l0 int32) {
	a := m.M
	var c, e, h, f, b, t, i, u, j, v, k, g, w, d, l, x int32
	var y, n, z, o, p, A, q, r, B, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+776))
	if e == 0 {
		goto b
	}
	h = e
e:
	f = base.I32_ctz(h)
	b = c + 8 + f*24
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	switch t {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	Fn345(m, b+4)
	a = m.M
c:
	if f == 31 {
		goto b
	}
	r = int32(-2) << (uint(f) % 32) & e
	if r != 0 {
		h = r
		goto e
	}
b:
	if c == -1 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = B + -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	if s == 0 {
		Fn1868(m, c)
		a = m.M
	}
h:
	return
a:
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	q = A + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	Fn347(m, b+4)
	a = m.M
	goto a
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	k = 3
	if v&k != k {
		goto d
	}
	g = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	d = w ^ 3
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + -1
	if l != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn1867(m, y)
	a = m.M
i:
	Fn1867(m, d)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto a
	}
	Fn346(m, b+20)
	a = m.M
	goto c
}
func Fn346(m *base.Module, l0 int32) {
	a := m.M
	var l, d, b, n, g, e, o, c, h, p, q, r, i, f, s, j int32
	var t, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	g = 3
	if n&g != g {
	} else {
		e = b + 20
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16843009
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e))) = 72340172838076673
		c = o ^ 3
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + -1
		if h != 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			if p == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, q)
				a = m.M
			}
			Fn1868(m, c)
			a = m.M
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if i&7 != 0 {
		} else {
			f = i + -8
			s = *(*int32)(unsafe.Add(a, uint32(f)))
			j = s + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = j
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
			if j != 0 {
			} else {
				Fn244(m, d+12)
				a = m.M
			}
		}
	}
	if b == -1 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		k = t + -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		if k != 0 {
		} else {
			Fn1868(m, b)
			a = m.M
		}
	}
	m.G0 = d + 16
	return
}
func Fn347(m *base.Module, l0 int32) {
	a := m.M
	var c, k, l, d, n, g, z, o, A, e, p, B, C, q, D, r int32
	var E, h, b, F, s, i, G, f, t, H, I, J, u, j, K, v int32
	var L, w, x, N, O, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
	} else {
		d = k + 12
		n = l
		for {
			g = d + -12
			z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			o = 3
			if z&o != o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
				A = *(*int32)(unsafe.Add(a, uint32(g)))
				*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
				e = A ^ 3
				p = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = p + -1
				if p != 0 {
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(e)))
					if B == 0 {
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(e+4)))
						Fn1868(m, C)
						a = m.M
					}
					Fn1868(m, e)
					a = m.M
				}
			}
			q = *(*int32)(unsafe.Add(a, uint32(d)))
			D = *(*int32)(unsafe.Add(a, uint32(q)))
			r = D + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = r
			if r != 0 {
			} else {
				E = m.G0
				h = E - 16
				m.G0 = h
				b = *(*int32)(unsafe.Add(a, uint32(d)))
				F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
				s = 3
				if F&s != s {
				} else {
					i = b + 20
					*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16843009
					G = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int64)(unsafe.Add(a, uint32(i))) = 72340172838076673
					f = G ^ 3
					t = *(*int32)(unsafe.Add(a, uint32(f)+12))
					*(*int32)(unsafe.Add(a, uint32(f)+12)) = t + -1
					if t != 0 {
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(f)))
						if H == 0 {
						} else {
							I = *(*int32)(unsafe.Add(a, uint32(f+4)))
							Fn1867(m, I)
							a = m.M
						}
						Fn1867(m, f)
						a = m.M
					}
				}
				J = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if J == 0 {
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(b)+16))
					if u&7 != 0 {
					} else {
						j = u + -8
						K = *(*int32)(unsafe.Add(a, uint32(j)))
						v = K + -1
						*(*int32)(unsafe.Add(a, uint32(j))) = v
						*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
						if v != 0 {
						} else {
							Fn244(m, h+12)
							a = m.M
						}
					}
				}
				if b == -1 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(b)+4))
					w = L + -1
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
					if w != 0 {
					} else {
						Fn1867(m, b)
						a = m.M
					}
				}
				m.G0 = h + 16
			}
			x = n + -1
			if x != 0 {
				d = d + 16
				n = x
				continue
			}
			break
			break
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
	} else {
		Fn1868(m, k)
		a = m.M
	}
	if c == -1 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(c)+4))
		y = O + -1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
		if y != 0 {
		} else {
			Fn1868(m, c)
			a = m.M
		}
	}
	return
}
func Fn355(m *base.Module, l0 int32) {
	a := m.M
	var t, b, g, h, i, c, j, d, u, k, l, v, n, o, p, e int32
	var q, f, w, r, s, x int32
	t = m.G0
	b = t - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
	} else {
		i = h
		c = g
		for {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if j&7 != 0 {
			} else {
				d = j + -8
				u = *(*int32)(unsafe.Add(a, uint32(d)))
				k = u + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = k
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
				if k != 0 {
				} else {
					Fn244(m, b+8)
					a = m.M
				}
			}
			l = i + -1
			if l != 0 {
				i = l
				c = c + 4
				continue
			}
			break
			break
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
	} else {
		Fn1868(m, g)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
	} else {
		p = o
		e = n
		for {
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			if q&7 != 0 {
			} else {
				f = q + -8
				w = *(*int32)(unsafe.Add(a, uint32(f)))
				r = w + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = r
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				if r != 0 {
				} else {
					Fn244(m, b+12)
					a = m.M
				}
			}
			s = p + -1
			if s != 0 {
				p = s
				e = e + 4
				continue
			}
			break
			break
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
	} else {
		Fn1868(m, n)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn381(m *base.Module, l0 int32) {
	a := m.M
	var s, f, d, t, b, g, u, v, h, i, c, j, k, w, l, n int32
	var x, o, p, e, q, r, y int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = 3
	if s&f != f {
	} else {
		d = l0 + 24
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16843009
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d))) = 72340172838076673
		b = t ^ 3
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + -1
		if g != 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			if u == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn1868(m, v)
				a = m.M
			}
			Fn1868(m, b)
			a = m.M
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
	} else {
		c = h
		j = i
		for {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			w = *(*int32)(unsafe.Add(a, uint32(k)))
			l = w + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = l
			if l != 0 {
			} else {
				Fn367(m, c)
				a = m.M
			}
			n = j + -1
			if n != 0 {
				c = c + 8
				j = n
				continue
			}
			break
			break
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
	} else {
		Fn1868(m, h)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
	} else {
		e = o
		q = p
		for {
			Fn333(m, e)
			a = m.M
			r = q + -1
			if r != 0 {
				e = e + 40
				q = r
				continue
			}
			break
			break
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == 0 {
	} else {
		Fn1868(m, o)
		a = m.M
	}
	return
}
func Fn384(m *base.Module, l0 int32) {
	a := m.M
	var e, p, f, g, q, h, b, i, r, s, j, k, t, l, u, n int32
	var d, v, c, o, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
	} else {
		Fn367(m, l0)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		i = *(*int32)(unsafe.Add(a, uint32(b+12)))
		if i == 2 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(b+16)))
			Fn325(m, i, r)
			a = m.M
		}
		if b == -1 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(b)+4))
			j = s + -1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
			if j != 0 {
			} else {
				Fn1867(m, b)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	l = t + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
	} else {
		Fn367(m, l0+12)
		a = m.M
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	n = 3
	if u&n != n {
	} else {
		d = l0 + 20
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16843009
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d))) = 72340172838076673
		c = v ^ 3
		o = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + -1
		if o != 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(c)))
			if w == 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, x)
				a = m.M
			}
			Fn1868(m, c)
			a = m.M
		}
	}
	return
}
func Fn386(m *base.Module, l0 int32) {
	a := m.M
	var o, b, p, d, f, g, h, q, e, i, r, j, k, l, c, n int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p {
	case 0, 1, 2:
		goto a
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto f
	}
	f = 0
	e = f
	i = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn359(m, b+36, b)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto a
	}
h:
	j = b + 36
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = k + l*24
	n = k + l*12
	s = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if s == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+268)+4))
	Fn1867(m, t)
	a = m.M
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch u {
	case 0, 1, 2:
		goto b
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	Fn358(m, c+4)
	a = m.M
c:
	Fn359(m, b+36, b)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != 0 {
		goto h
	}
a:
	m.G0 = b + 48
	return
e:
	Fn360(m, l0+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1868(m, D)
	a = m.M
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1868(m, B)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 1
	i = q
	goto g
b:
	goto c
k:
	Fn360(m, c+4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn1867(m, y)
	a = m.M
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn1867(m, w)
	a = m.M
	goto c
}
func Fn392(m *base.Module, l0 int32) {
	a := m.M
	var y, i, h, z, c, j, A, B, C, D, k, l, n, f, g, E int32
	var o, F, d, p, G, H, q, I, r, s, t, b, u, J, v, K int32
	var e, w, L, N, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	i = 3
	if y&i != i {
	} else {
		h = l0 + 44
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
		c = z ^ 3
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -1
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(c)))
			if A == 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, B)
				a = m.M
			}
			Fn1868(m, c)
			a = m.M
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == -1 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		if D != 1 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if l == 0 {
			} else {
				n = l
				f = k + 24
				for {
					g = f + -16
					E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					o = 3
					if E&o != o {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
						F = *(*int32)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
						d = F ^ 3
						p = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + -1
						if p != 0 {
						} else {
							G = *(*int32)(unsafe.Add(a, uint32(d)))
							if G == 0 {
							} else {
								H = *(*int32)(unsafe.Add(a, uint32(d+4)))
								Fn1867(m, H)
								a = m.M
							}
							Fn1867(m, d)
							a = m.M
						}
					}
					Fn333(m, f)
					a = m.M
					q = n + -1
					if q != 0 {
						n = q
						f = f + 64
						continue
					}
					break
					break
				}
			}
			I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if I == 0 {
			} else {
				Fn1867(m, k)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == -1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if t == 0 {
		} else {
			b = s
			u = t
			for {
				J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				v = 3
				if J&v != v {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
					K = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
					e = K ^ 3
					w = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = w + -1
					if w != 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(e)))
						if L == 0 {
						} else {
							N = *(*int32)(unsafe.Add(a, uint32(e+4)))
							Fn1868(m, N)
							a = m.M
						}
						Fn1868(m, e)
						a = m.M
					}
				}
				x = u + -1
				if x != 0 {
					b = b + 12
					u = x
					continue
				}
				break
				break
			}
		}
		if r == 0 {
		} else {
			Fn1868(m, s)
			a = m.M
		}
	}
	return
}
func Fn394(m *base.Module, l0 int32) {
	a := m.M
	var y, i, h, z, c, j, A, B, C, D, k, l, n, f, g, E int32
	var o, F, d, p, G, H, q, I, r, s, t, b, u, J, v, K int32
	var e, w, L, N, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	i = 3
	if y&i != i {
	} else {
		h = l0 + 84
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
		c = z ^ 3
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -1
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(c)))
			if A == 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, B)
				a = m.M
			}
			Fn1868(m, c)
			a = m.M
		}
	}
	Fn333(m, l0+24)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == -1 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		if D != 1 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if l == 0 {
			} else {
				n = l
				f = k + 24
				for {
					g = f + -16
					E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					o = 3
					if E&o != o {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
						F = *(*int32)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
						d = F ^ 3
						p = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + -1
						if p != 0 {
						} else {
							G = *(*int32)(unsafe.Add(a, uint32(d)))
							if G == 0 {
							} else {
								H = *(*int32)(unsafe.Add(a, uint32(d+4)))
								Fn1867(m, H)
								a = m.M
							}
							Fn1867(m, d)
							a = m.M
						}
					}
					Fn333(m, f)
					a = m.M
					q = n + -1
					if q != 0 {
						n = q
						f = f + 64
						continue
					}
					break
					break
				}
			}
			I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if I == 0 {
			} else {
				Fn1867(m, k)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == -1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		if t == 0 {
		} else {
			b = s
			u = t
			for {
				J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				v = 3
				if J&v != v {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
					K = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
					e = K ^ 3
					w = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = w + -1
					if w != 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(e)))
						if L == 0 {
						} else {
							N = *(*int32)(unsafe.Add(a, uint32(e+4)))
							Fn1868(m, N)
							a = m.M
						}
						Fn1868(m, e)
						a = m.M
					}
				}
				x = u + -1
				if x != 0 {
					b = b + 12
					u = x
					continue
				}
				break
				break
			}
		}
		if r == 0 {
		} else {
			Fn1868(m, s)
			a = m.M
		}
	}
	return
}
func Fn395(m *base.Module, l0 int32) {
	a := m.M
	var j, f, g int64
	var k, l, C, n, o, b, p, q, D, r, h, E, d, s, F, G int32
	var t, H, u, I, v, w, c, x, y, J, z, i, K, e, A, L int32
	var N, B, O int32
	j = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 1 < uint64(j) {
		goto d
	}
	k = 0
e:
	switch k {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
c:
	return
h:
	Fn333(m, l0+8)
	a = m.M
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn1868(m, I+(u^-1)<<2&-8)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto i
	}
	c = v
	x = w
j:
	g = *(*int64)(unsafe.Add(a, uint32(c)))
	if g == -1 {
		goto k
	}
	if 1 < uint64(g) {
		goto l
	}
	y = 0
m:
	switch y {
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
	B = x + -1
	if B != 0 {
		c = c + 136
		x = B
		goto j
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		goto c
	}
	Fn1868(m, v)
	a = m.M
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		Fn1868(m, C+(l^-1)<<2&-8)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto r
	}
	b = n
	p = o
s:
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	if f == -1 {
		goto t
	}
	if 1 < uint64(f) {
		goto u
	}
	q = 0
v:
	switch q {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	case 4:
		goto z
	}
b:
	t = p + -1
	if t != 0 {
		b = b + 136
		p = t
		goto s
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto c
	}
	Fn1868(m, n)
	a = m.M
	return
d:
	k = base.I32_wrap_i64(j) + -1
	goto e
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	r = 3
	if D&r != r {
		goto b
	}
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
	d = E ^ 3
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + -1
	if s != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 0 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn1867(m, G)
	a = m.M
A:
	Fn1867(m, d)
	a = m.M
	goto b
z:
	Fn392(m, b+8)
	a = m.M
	goto b
y:
	Fn394(m, b+8)
	a = m.M
	goto b
x:
	Fn392(m, b+8)
	a = m.M
	goto b
w:
	Fn337(m, b)
	a = m.M
	goto b
u:
	q = base.I32_wrap_i64(f) + -1
	goto v
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	z = 3
	if J&z != z {
		goto a
	}
	i = c + 16
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16843009
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = 72340172838076673
	e = K ^ 3
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A + -1
	if A != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L == 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn1867(m, N)
	a = m.M
B:
	Fn1867(m, e)
	a = m.M
	goto a
q:
	Fn392(m, c+8)
	a = m.M
	goto a
p:
	Fn394(m, c+8)
	a = m.M
	goto a
o:
	Fn392(m, c+8)
	a = m.M
	goto a
n:
	Fn337(m, c)
	a = m.M
	goto a
l:
	y = base.I32_wrap_i64(g) + -1
	goto m
}
func Fn402(m *base.Module, l0 int32) {
	a := m.M
	var o, b, c, f, g, h, p, d, i, j, e, k, l, q, r, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		g = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = 1
		i = p
	} else {
		f = 0
		d = f
		i = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn390(m, b+36, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
	} else {
		e = j
		for {
			k = *(*int32)(unsafe.Add(a, uint32(b)+44))
			l = e + k*12
			q = *(*int32)(unsafe.Add(a, uint32(l)+180))
			if q == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(l+180)+4))
				Fn1868(m, r)
				a = m.M
			}
			Fn307(m, e+k<<4)
			a = m.M
			Fn390(m, b+36, b)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if n != 0 {
				e = n
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 48
	return
}
func Fn403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, H, d, I, J, e, f, K, r, c, s, t, g, h, L, i int32
	var u, N, j, O, v, w, x, k, P, y, l, n, o, Q, z, b int32
	var p, A, R, B, C, S, D, E, T, F, U, G int32
	q = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 1 {
		c = l1
		s = q
		t = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l1 == -1 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = K + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	if r == 0 {
		Fn1868(m, l1)
		a = m.M
	}
g:
	if f != -1 {
		goto h
	}
	c = e
	s = e
	t = f
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch g - base.B2i32(g != 0) {
	default:
	case 1:
		goto i
	case 2:
		l = 3
		n = s
		o = t
		goto d
	}
	u = 1
	if g&u != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = 0
	x = N
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	y = P + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y == 0 {
		goto c
	}
	l = w
	n = k
	o = x
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	z = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d+12)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch p - base.B2i32(p != 0) {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	if b == -1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = U + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	if G != 0 {
		goto a
	}
	Fn1867(m, b)
	a = m.M
a:
	m.G0 = d + 16
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	v = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v == 0 {
		goto c
	}
	w = u
	x = j
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto a
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	i = L + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i == 0 {
		goto c
	}
	l = 2
	n = i
	o = h
	goto d
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	F = T + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	Fn245(m, b+12)
	a = m.M
	goto b
l:
	if p == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	B = R + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	Fn250(m, b+12)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	D = S + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	Fn327(m, b+16)
	a = m.M
	goto b
}
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, O, s, P, t, p, Q, R, bt, bu, bv, u, v, w, am, an int32
	var ao, ap, c, d, aq, ar, as, e, at, au, av, S, aw, ax, ay, az int32
	var aA, x, y, q, T, U, bw, bx, by, z, A, B, aB, aC, aD, aE int32
	var f, g, aF, aG, aH, h, aI, aJ, aK, V, aL, aM, aN, aO, aP, C int32
	var D, r, W, X, bz, bA, bB, E, F, G, aQ, aR, aS, aT, i, j int32
	var aU, aV, aW, k, aX, aY, aZ, Y, a0, a1, a2, a3, a4, H, I, J int32
	var a5, a6, a7, a8, l, n, Z, aa, ab, ac, a9, ba, bb, bc, bd, K int32
	var be, o, ad, ae, af, ag, bf, bg, bh, bi, bj, L, bk, ah, ai, aj int32
	var ak, al, bl, bm, bn, bo, bp, N, bq, br, bs int32
	if uint32(l3) < 8 {
		H = l0
		I = l1
		J = l2
		goto d
	}
	b = int32(uint32(l3) >> 3)
	O = b << 7
	s = l0 + O
	P = b * 224
	t = l0 + P
	if uint32(b) < 8 {
		u = l0
		v = s
		w = t
		goto e
	}
	p = int32(uint32(b) >> 3)
	Q = p << 7
	R = p * 224
	bt = Fn423(m, l0, l0+Q, l0+R, p)
	a = m.M
	bu = Fn423(m, s, s+Q, s+R, p)
	a = m.M
	bv = Fn423(m, t, t+Q, t+R, p)
	a = m.M
	u = bt
	v = bu
	w = bv
e:
	am = 4
	an = *(*int32)(unsafe.Add(a, uint32(u+am)))
	ao = *(*int32)(unsafe.Add(a, uint32(v+am)))
	ap = 8
	c = *(*int32)(unsafe.Add(a, uint32(u+ap)))
	d = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	if uint32(c) < uint32(d) {
		goto f
	}
	aq = d
g:
	ar = Fn1848(m, an, ao, aq)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(w+4)))
	e = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if uint32(c) < uint32(e) {
		goto h
	}
	at = e
i:
	au = Fn1848(m, an, as, at)
	a = m.M
	if au != 0 {
		goto j
	}
	av = c - e
k:
	if ar != 0 {
		goto l
	}
	S = c - d
m:
	if av^S < 0 {
		aA = u
		goto n
	}
	if uint32(d) < uint32(e) {
		goto o
	}
	aw = e
p:
	ax = Fn1848(m, ao, as, aw)
	a = m.M
	if ax != 0 {
		goto q
	}
	ay = d - e
r:
	if ay^S < 0 {
		goto s
	}
	az = v
t:
	aA = az
n:
	x = l1 + O
	y = l1 + P
	if uint32(b) < 8 {
		z = l1
		A = x
		B = y
		goto u
	}
	q = int32(uint32(b) >> 3)
	T = q << 7
	U = q * 224
	bw = Fn423(m, l1, l1+T, l1+U, q)
	a = m.M
	bx = Fn423(m, x, x+T, x+U, q)
	a = m.M
	by = Fn423(m, y, y+T, y+U, q)
	a = m.M
	z = bw
	A = bx
	B = by
u:
	aB = 4
	aC = *(*int32)(unsafe.Add(a, uint32(z+aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(A+aB)))
	aE = 8
	f = *(*int32)(unsafe.Add(a, uint32(z+aE)))
	g = *(*int32)(unsafe.Add(a, uint32(A+aE)))
	if uint32(f) < uint32(g) {
		goto v
	}
	aF = g
w:
	aG = Fn1848(m, aC, aD, aF)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(B+4)))
	h = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if uint32(f) < uint32(h) {
		goto x
	}
	aI = h
y:
	aJ = Fn1848(m, aC, aH, aI)
	a = m.M
	if aJ != 0 {
		goto z
	}
	aK = f - h
A:
	if aG != 0 {
		goto B
	}
	V = f - g
C:
	if aK^V < 0 {
		aP = z
		goto D
	}
	if uint32(g) < uint32(h) {
		goto E
	}
	aL = h
F:
	aM = Fn1848(m, aD, aH, aL)
	a = m.M
	if aM != 0 {
		goto G
	}
	aN = g - h
H:
	if aN^V < 0 {
		goto I
	}
	aO = A
J:
	aP = aO
D:
	C = l2 + O
	D = l2 + P
	if uint32(b) < 8 {
		E = l2
		F = C
		G = D
		goto K
	}
	r = int32(uint32(b) >> 3)
	W = r << 7
	X = r * 224
	bz = Fn423(m, l2, l2+W, l2+X, r)
	a = m.M
	bA = Fn423(m, C, C+W, C+X, r)
	a = m.M
	bB = Fn423(m, D, D+W, D+X, r)
	a = m.M
	E = bz
	F = bA
	G = bB
K:
	aQ = 4
	aR = *(*int32)(unsafe.Add(a, uint32(E+aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(F+aQ)))
	aT = 8
	i = *(*int32)(unsafe.Add(a, uint32(E+aT)))
	j = *(*int32)(unsafe.Add(a, uint32(F+aT)))
	if uint32(i) < uint32(j) {
		goto L
	}
	aU = j
M:
	aV = Fn1848(m, aR, aS, aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(G+4)))
	k = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if uint32(i) < uint32(k) {
		goto N
	}
	aX = k
O:
	aY = Fn1848(m, aR, aW, aX)
	a = m.M
	if aY != 0 {
		goto P
	}
	aZ = i - k
Q:
	if aV != 0 {
		goto R
	}
	Y = i - j
S:
	if aZ^Y < 0 {
		a4 = E
		goto T
	}
	if uint32(j) < uint32(k) {
		goto U
	}
	a0 = k
V:
	a1 = Fn1848(m, aS, aW, a0)
	a = m.M
	if a1 != 0 {
		goto W
	}
	a2 = j - k
X:
	if a2^Y < 0 {
		goto Y
	}
	a3 = F
Z:
	a4 = a3
T:
	H = aA
	I = aP
	J = a4
d:
	a5 = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(H+a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I+a5)))
	a8 = 8
	l = *(*int32)(unsafe.Add(a, uint32(H+a8)))
	n = *(*int32)(unsafe.Add(a, uint32(I+a8)))
	if uint32(l) < uint32(n) {
		goto aa
	}
	Z = n
ab:
	aa = 0
	if Z == aa {
		K = aa
		goto a
	}
	ab = a6
	ac = a7
	a9 = Z
ac:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ba != bb {
		goto ad
	}
	bc = 1
	bd = a9 + -1
	if bd != 0 {
		ab = ab + bc
		ac = ac + bc
		a9 = bd
		goto ac
	}
	K = aa
a:
	be = *(*int32)(unsafe.Add(a, uint32(J+4)))
	o = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if uint32(l) < uint32(o) {
		goto ae
	}
	ad = o
af:
	ae = 0
	if ad == ae {
		L = ae
		goto b
	}
	af = a6
	ag = be
	bf = ad
ag:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bg != bh {
		goto ah
	}
	bi = 1
	bj = bf + -1
	if bj != 0 {
		af = af + bi
		ag = ag + bi
		bf = bj
		goto ag
	}
	L = ae
b:
	if L != 0 {
		goto ai
	}
	bk = l - o
aj:
	if K != 0 {
		goto ak
	}
	ah = l - n
al:
	if bk^ah < 0 {
		bs = H
		goto am
	}
	if uint32(n) < uint32(o) {
		goto an
	}
	ai = o
ao:
	aj = 0
	if ai == aj {
		N = aj
		goto c
	}
	ak = a7
	al = be
	bl = ai
ap:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bm != bn {
		goto aq
	}
	bo = 1
	bp = bl + -1
	if bp != 0 {
		ak = ak + bo
		al = al + bo
		bl = bp
		goto ap
	}
	N = aj
c:
	if N != 0 {
		goto ar
	}
	bq = n - o
as:
	if bq^ah < 0 {
		goto at
	}
	br = I
au:
	bs = br
am:
	return bs
f:
	aq = c
	goto g
h:
	at = c
	goto i
j:
	av = au
	goto k
l:
	S = ar
	goto m
o:
	aw = d
	goto p
q:
	ay = ax
	goto r
s:
	az = w
	goto t
v:
	aF = f
	goto w
x:
	aI = f
	goto y
z:
	aK = aJ
	goto A
B:
	V = aG
	goto C
E:
	aL = g
	goto F
G:
	aN = aM
	goto H
I:
	aO = B
	goto J
L:
	aU = i
	goto M
N:
	aX = i
	goto O
P:
	aZ = aY
	goto Q
R:
	Y = aV
	goto S
U:
	a0 = j
	goto V
W:
	a2 = a1
	goto X
Y:
	a3 = G
	goto Z
aa:
	Z = l
	goto ab
ad:
	K = ba - bb
	goto a
ae:
	ad = l
	goto af
ah:
	L = bg - bh
	goto b
ai:
	bk = L
	goto aj
ak:
	ah = K
	goto al
an:
	ai = n
	goto ao
aq:
	N = bm - bn
	goto c
ar:
	bq = N
	goto as
at:
	br = J
	goto au
}
func Fn426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, c, b, g, h, i, d, j, s, k, e, l, t, o, f int32
	var p, q int32
	var u, v, w, x, y, z, A, B int64
	r = m.G0
	n = 16
	c = r - n
	m.G0 = c
	g = l0 + n
	i = 0
	j = l0
	b = g
	h = i
	d = j
b:
	s = Fn421(m, b, d)
	a = m.M
	if -1 < base.I32_extend8_s(s) {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	if d == l0 {
		f = l0
		goto a
	}
	k = h
d:
	e = l0 + k
	l = e + -16
	t = Fn421(m, c, l)
	a = m.M
	if 0 <= base.I32_extend8_s(t) {
		f = e
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	o = k + -16
	if o != 0 {
		k = o
		goto d
	}
	f = l0
a:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = B
c:
	p = 16
	q = b + p
	if q != l0+l1<<4 {
		g = q
		i = h + p
		j = b
		b = g
		h = i
		d = j
		goto b
	}
	m.G0 = c + 16
	return
}
func Fn427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, n, c, d, h, b, i, j, k, u, o, l, e, g, v, p int32
	var q, f, r, s int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	t = m.G0
	n = 32
	c = t - n
	m.G0 = c
	h = l0
	i = l0 + n
	k = 0
	d = h
	b = i
	j = k
b:
	u = Fn421(m, b, d)
	a = m.M
	o = 255
	if u&o != o {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	if d == l0 {
		f = l0
		goto a
	}
	l = j
d:
	e = l0 + l
	g = e + -32
	v = Fn421(m, c, g)
	a = m.M
	p = 255
	if v&p != p {
		f = e
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = H
	q = l + -32
	if q != 0 {
		l = q
		goto d
	}
	f = l0
a:
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = L
c:
	r = 32
	s = b + r
	if s != l0+l1<<5 {
		h = b
		i = s
		k = j + r
		d = h
		b = i
		j = k
		goto b
	}
	m.G0 = c + 32
	return
}
func Fn428(m *base.Module, l0 int32) {
	a := m.M
	var v, j, k, l, w, n, b, d, e, f, g, h, i, o, p, q int32
	var r, s, c, t, x, u, y int32
	var z, A, B, C, D, E int64
	v = m.G0
	j = v - 32
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	l = l0 + 4
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	n = l0 + 40
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	d = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(b) < uint32(e) {
		goto b
	}
	f = e
c:
	g = 0
	if f == g {
		c = g
		goto a
	}
	h = k
	i = w
	o = f
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p != q {
		goto e
	}
	r = 1
	s = o + -1
	if s != 0 {
		h = h + r
		i = i + r
		o = s
		goto d
	}
	c = g
a:
	if c != 0 {
		goto f
	}
	t = b - e
g:
	if -1 < t {
		goto h
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = B
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = x
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n))) = E
	u = l0 + 32
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int64)(unsafe.Add(a, uint32(u))) = D
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = b
h:
	m.G0 = j + 32
	return
b:
	f = b
	goto c
e:
	c = p - q
	goto a
f:
	t = c
	goto g
}
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, i, v, b, w, d, I, j, x, y, z, J, k, f, l int32
	var n, A, K, B, e, L, o, C, D, E, N, p, g, q, O, P int32
	var h, r, F, s, t, u int32
	var G int64
	H = m.G0
	c = H - 16
	m.G0 = c
	i = 1
	v = 4
	G = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == 0 {
		goto i
	}
	s = 0
	t = i
	u = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(G)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		s = 0
		t = i
		u = v
		goto e
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = 4
	if uint32(w) < uint32(l4) {
		goto l
	}
	d = w
m:
	if d != 16 {
		goto n
	}
	I = Fn1865(m, b)
	a = m.M
	k = I
o:
	if k != 0 {
		goto p
	}
	l = 48
f:
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	A = l5 * l1
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, n, l2, A)
q:
	Fn1868(m, l2)
	a = m.M
	r = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	F = 0
r:
	s = b
	t = F
	u = 8
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	F = i
	goto r
d:
	if h != 0 {
		r = h
		goto g
	}
	goto a
j:
	if b != 0 {
		goto s
	}
	r = l4
	goto g
k:
	K = Fn1870(m, l2, b)
	a = m.M
	h = K
	goto d
l:
	d = l4
	goto m
b:
	l = f
	goto f
n:
	j = 28
	if d&3 != 0 {
		f = j
		goto b
	}
	x = int32(uint32(d) >> 2)
	if x == 0 {
		f = j
		goto b
	}
	if 1 < uint32(base.I32_popcnt(x)) {
		f = j
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		l = 48
		goto f
	}
	y = 16
	if uint32(y) < uint32(d) {
		goto t
	}
	z = y
u:
	J = Fn1873(m, z, b)
	a = m.M
	k = J
	goto o
t:
	z = d
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	f = 0
	goto b
s:
	if uint32(l4) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = 4
	if uint32(B) < uint32(l4) {
		goto w
	}
	e = B
x:
	if e != 16 {
		goto y
	}
	L = Fn1865(m, b)
	a = m.M
	p = L
z:
	if p != 0 {
		goto A
	}
	q = 48
h:
	if q != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
	goto d
v:
	P = Fn1865(m, b)
	a = m.M
	h = P
	goto d
w:
	e = l4
	goto x
c:
	q = g
	goto h
y:
	o = 28
	if e&3 != 0 {
		g = o
		goto c
	}
	C = int32(uint32(e) >> 2)
	if C == 0 {
		g = o
		goto c
	}
	if 1 < uint32(base.I32_popcnt(C)) {
		g = o
		goto c
	}
	if !(uint32(b) <= uint32(-64-e)) {
		q = 48
		goto h
	}
	D = 16
	if uint32(D) < uint32(e) {
		goto B
	}
	E = D
C:
	N = Fn1873(m, E, b)
	a = m.M
	p = N
	goto z
B:
	E = e
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	g = 0
	goto c
}
func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, f, b, D, E, i, g, F, d, j, t, u, G, v, w, k int32
	var l, H, I, J, K, L, n, N, O, P, x, Q, c, R, o, h int32
	var S, e, p, y, z, T, A, B, q, r, U, V, W, X, Y, s int32
	var Z, aa, ab int32
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C == 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if D == 1 {
		x = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != i {
		n = i
		goto b
	}
	g = 1
	F = m.G0
	d = F - 16
	m.G0 = d
	j = g + i
	if uint32(g) <= uint32(j) {
		goto e
	}
	t = 0
	Fn27(m, t, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Q)
	Fn316(m, x, l1, l2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != o {
		s = o
		goto c
	}
	h = 1
	S = m.G0
	e = S - 16
	m.G0 = e
	p = h + o
	if uint32(h) <= uint32(p) {
		goto f
	}
	y = 0
	Fn27(m, y, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = 44
	*(*uint8)(unsafe.Add(a, uint32(N+n))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	x = P
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = L
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = 8
	w = u << 1
	if uint32(j) < uint32(w) {
		goto h
	}
	k = j
i:
	if uint32(k) < uint32(v) {
		goto j
	}
	l = k
k:
	Fn433(m, d+4, u, G, l, g, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 1 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, I, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = w
	goto i
j:
	l = v
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	m.G0 = d + 16
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 58
	*(*uint8)(unsafe.Add(a, uint32(Z+s))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn316(m, ab, l3, l4)
	a = m.M
	return
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = Y
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = 8
	B = z << 1
	if uint32(p) < uint32(B) {
		goto n
	}
	q = p
o:
	if uint32(q) < uint32(A) {
		goto p
	}
	r = q
q:
	Fn433(m, e+4, z, T, r, h, h)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U != 1 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = B
	goto o
p:
	r = A
	goto q
r:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.G0 = e + 16
	goto m
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, F, k, G, H, I, e, J, c, K, L, t, N, u, O int32
	var v, P, Q, g, R, S, w, T, U, f, V, d, W, X, x, Y int32
	var y, Z, z, aa, ab, h, ac, ad, l int32
	var A, ae, i, p, n, B, q, af, ag, ah, C, ai, j, r, o, D int64
	var s, aj, ak, al int64
	_, _ = K, W
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G == 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	A = *(*int64)(unsafe.Add(a, _consts[22]))
	if A != 0 {
		q = A
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, _consts[23]))
	i = ae
e:
	if i == -1 {
		goto f
	}
	K = 0
	p = i + 1
	n = *(*int64)(unsafe.Add(a, _consts[23]))
	L = base.B2i32(n == i)
	if n == i {
		goto g
	}
	B = n
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = B
	if L == 0 {
		i = n
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = p
	q = p
d:
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	if q == af {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = q
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	Fn1703(m, b, e+8, 1088081, 1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = O + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v != 0 {
		goto l
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = e + 16
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q == 255 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
c:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return l
b:
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	w = Fn449(m, S, l1, l2)
	a = m.M
	if w != 0 {
		l = w
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	C = *(*int64)(unsafe.Add(a, _consts[22]))
	if C != 0 {
		s = C
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, _consts[23]))
	j = ai
o:
	if j == -1 {
		goto p
	}
	W = 0
	r = j + 1
	o = *(*int64)(unsafe.Add(a, _consts[23]))
	X = base.B2i32(o == j)
	if o == j {
		goto q
	}
	D = o
r:
	*(*int64)(unsafe.Add(a, _consts[23])) = D
	if X == 0 {
		j = o
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = r
	s = r
n:
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	if s == aj {
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(x)
	if x != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = s
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b, f+8, 1088096, 1)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z != 0 {
		goto v
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
v:
	m.G0 = f + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto w
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, e+15, 1063164, 1126710, 65, 1126744)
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
	B = p
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	goto k
z:
	l = g
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = r
	goto r
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	goto u
w:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = Fn449(m, ac, l3, l4)
	a = m.M
	l = ad
	goto a
B:
	l = h
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto B
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h int32
	var i, j, k, l, n, o int64
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 7:
		goto f
	case 8:
		goto g
	case 10:
		goto h
	}
b:
	b = 7
a:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if f^1953523044|(g^104) != 0 {
		goto b
	}
	b = 6
	goto a
g:
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	o = int64(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(n^7161128523421016430|(o^29541) == 0) == 0 {
		goto b
	}
	b = 5
	goto a
h:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(k^7234316411285302633|(l^1836020294) == 0) == 0 {
		goto b
	}
	b = 4
	goto a
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 1919973477 {
		goto b
	}
	b = 3
	goto a
f:
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(i^7307484473361266033|(j^114) == 0) == 0 {
		goto b
	}
	b = 2
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 1701667182 {
		goto i
	}
	b = 1
	goto a
c:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if c != 25705 {
		goto b
	}
	b = 0
	goto a
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l2
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	j = 16
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088016
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 32
	return
}
func Fn477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088180
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088196
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088164
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l2
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	j = 16
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088032
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 32
	return
}
func Fn502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088212
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088276
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088260
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088244
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088228
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn544(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, g, h, c, f, v, i, k, l, n, o, p, w, x, d int32
	var y, q, r, s, t, z, A, e, B, j int32
	var C, D int64
	u = m.G0
	b = u - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) <= uint32(h) {
		k = h
		goto b
	}
	f = h
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+f))))
	switch v + -9 {
	case 0, 1, 4, 23:
		goto d
	default:
	case 49:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6
	q = f + 1
	if uint32(c) < uint32(q) {
		goto f
	}
	r = q
g:
	Fn1543(m, b, g, c, r)
	a = m.M
	s = 20
	t = b + s
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn1864(m, s)
	a = m.M
	if e != 0 {
		goto h
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return j
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	j = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	l = k + 1
	if uint32(c) < uint32(l) {
		goto i
	}
	n = l
j:
	Fn1543(m, b+8, g, c, n)
	a = m.M
	o = 20
	p = b + o
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn1864(m, o)
	a = m.M
	if d != 0 {
		goto k
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = c
	goto b
d:
	i = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	if c != i {
		f = i
		goto c
	}
	goto l
i:
	n = c
	goto j
m:
	j = d
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	C = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	goto m
f:
	r = c
	goto g
n:
	j = e
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	B = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	D = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	goto n
}
func Fn548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088324
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b, v int32
	switch l2 + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 5:
		goto e
	}
a:
	b = 3
b:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l != 118 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if n != 101 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if o != 114 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if p != 98 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q != 111 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if r != 115 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if s != 105 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if t != 116 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 121 {
		goto a
	}
	b = 2
	goto b
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h != 115 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if i != 101 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if j != 101 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if k != 100 {
		goto a
	}
	b = 1
	goto b
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 116 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d != 97 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if e != 98 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if f != 108 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g != 101 {
		goto a
	}
	b = 0
	goto b
}
func Fn556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088436
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088420
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088404
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088388
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088372
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088356
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088340
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088452
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, F, k, G, H, I, e, J, c, K, L, t, N, u, O int32
	var v, P, Q, g, R, S, w, T, U, f, V, d, W, X, x, Y int32
	var y, Z, z, aa, ab, h, ac, ad, l int32
	var A, ae, i, p, n, B, q, af, ag, ah, C, ai, j, r, o, D int64
	var s, aj, ak, al int64
	_, _ = K, W
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G == 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	A = *(*int64)(unsafe.Add(a, _consts[22]))
	if A != 0 {
		q = A
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, _consts[23]))
	i = ae
e:
	if i == -1 {
		goto f
	}
	K = 0
	p = i + 1
	n = *(*int64)(unsafe.Add(a, _consts[23]))
	L = base.B2i32(n == i)
	if n == i {
		goto g
	}
	B = n
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = B
	if L == 0 {
		i = n
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = p
	q = p
d:
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	if q == af {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = q
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	Fn1703(m, b, e+8, 1088081, 1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = O + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v != 0 {
		goto l
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = e + 16
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q == 255 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
c:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return l
b:
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	w = Fn449(m, S, l1, l2)
	a = m.M
	if w != 0 {
		l = w
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	C = *(*int64)(unsafe.Add(a, _consts[22]))
	if C != 0 {
		s = C
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, _consts[23]))
	j = ai
o:
	if j == -1 {
		goto p
	}
	W = 0
	r = j + 1
	o = *(*int64)(unsafe.Add(a, _consts[23]))
	X = base.B2i32(o == j)
	if o == j {
		goto q
	}
	D = o
r:
	*(*int64)(unsafe.Add(a, _consts[23])) = D
	if X == 0 {
		j = o
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = r
	s = r
n:
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	if s == aj {
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(x)
	if x != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = s
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b, f+8, 1088096, 1)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z != 0 {
		goto v
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
v:
	m.G0 = f + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto w
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, e+15, 1063164, 1126710, 65, 1126744)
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
	B = p
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	goto k
z:
	l = g
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = r
	goto r
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	goto u
w:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = Fn449(m, ac, l3, l4)
	a = m.M
	l = ad
	goto a
B:
	l = h
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto B
}
func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, F, k, G, H, I, e, J, c, K, L, t, N, u, O int32
	var v, P, Q, g, R, S, w, T, U, f, V, d, W, X, x, Y int32
	var y, Z, z, aa, ab, h, ac, l int32
	var A, ad, i, p, n, B, q, ae, af, ag, C, ah, j, r, o, D int64
	var s, ai, aj, ak int64
	_, _ = K, W
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G == 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	A = *(*int64)(unsafe.Add(a, _consts[22]))
	if A != 0 {
		q = A
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, _consts[23]))
	i = ad
e:
	if i == -1 {
		goto f
	}
	K = 0
	p = i + 1
	n = *(*int64)(unsafe.Add(a, _consts[23]))
	L = base.B2i32(n == i)
	if n == i {
		goto g
	}
	B = n
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = B
	if L == 0 {
		i = n
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = p
	q = p
d:
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	if q == ae {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = q
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	Fn1703(m, b, e+8, 1088081, 1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = O + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v != 0 {
		goto l
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = e + 16
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q == 255 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
c:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return l
b:
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	w = Fn449(m, S, l1, l2)
	a = m.M
	if w != 0 {
		l = w
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	C = *(*int64)(unsafe.Add(a, _consts[22]))
	if C != 0 {
		s = C
		goto n
	}
	ah = *(*int64)(unsafe.Add(a, _consts[23]))
	j = ah
o:
	if j == -1 {
		goto p
	}
	W = 0
	r = j + 1
	o = *(*int64)(unsafe.Add(a, _consts[23]))
	X = base.B2i32(o == j)
	if o == j {
		goto q
	}
	D = o
r:
	*(*int64)(unsafe.Add(a, _consts[23])) = D
	if X == 0 {
		j = o
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = r
	s = r
n:
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	if s == ai {
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(x)
	if x != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = s
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b, f+8, 1088096, 1)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z != 0 {
		goto v
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
v:
	m.G0 = f + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto w
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, e+15, 1063164, 1126710, 65, 1126744)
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
	B = p
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	goto k
z:
	l = g
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = r
	goto r
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	goto u
w:
	ac = Fn448(m, l3, k)
	a = m.M
	l = ac
	goto a
B:
	l = h
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto B
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, d, l, n, o, p, q, r, e, s, t, u int32
	var v, w, x, y, z, f, b, A, B, C, D int32
	var g int64
	switch l2 + -3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
b:
	z = m.G0
	f = 32
	b = z - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1085392
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	A = Fn629(m, 1049341, b+16)
	a = m.M
	m.G0 = b + f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	return
a:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	return
f:
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
	goto a
g:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (x^25964|(y^116))&65535 == 0 {
		goto f
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if u^1651335532|(v^24932) != 0 {
		goto b
	}
	w = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	goto a
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	d = l1 + 2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if (k^28265|(l^116))&65535 != 0 {
		goto h
	}
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 1701667182 {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 1819242338 {
		goto b
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(j)
	goto a
h:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if (o^29811|(p^114))&65535 == 0 {
		q = 3
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = l1 + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (r^28769|(s^112))&65535 != 0 {
		goto g
	}
	t = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto a
}
func Fn616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, f, g, P, Q, R, S, T, n, U, h, b, V, i, W, u int32
	var X, j, o, v, w, x, p, y, Y, z, q, A, B, r, s, Z int32
	var aa, C, ab, ac, D, E, F, t, G, H, ad, k, l, I, J, ae int32
	var K, L, c, d int32
	var e, af, N int64
	O = m.G0
	f = O - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 2 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.T0[R].(func(*base.Module, int32, int32))(m, f+8, P)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = S
	d = T
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.G0 = f + 16
	return
f:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if g != 1 {
		goto g
	}
	n = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if U == n {
		goto h
	}
	c = g
	d = n
	goto a
i:
	L = 1
	c = base.I32_wrap_i64(e)<<3 | L
	d = L
	goto a
g:
	b = l1 + 4
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = V
j:
	if i == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 4
	H = i
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + -1
	k = H
c:
	if k != 0 {
		goto m
	}
	c = g
	d = 0
	goto a
h:
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if af < e {
		c = g
		d = n
		goto a
	}
	N = e + 1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(base.B2i32(N < e))
	if uint64(e+268435456) < 536870912 {
		goto i
	}
	h = Fn1865(m, 56)
	a = m.M
	if h == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	c = h + 8
	d = 1
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&7 == 0 {
		goto n
	}
	c = l
	d = 1
	goto a
o:
	k = 0
	goto c
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 0 {
		goto p
	}
	k = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = u
	o = X
q:
	v = j << 3
	w = o + v
	x = w + -4
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	if p == 0 {
		goto r
	}
	y = base.I32_ctz(p)
	*(*int32)(unsafe.Add(a, uint32(x))) = p & base.I32_rotl(int32(-2), y)
	Y = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	z = Y + y*12
	q = z + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 2 {
		goto s
	}
	switch A {
	default:
		H = q
		goto l
	case 1:
		goto t
	}
u:
	goto o
d:
	if t != 0 {
		j = t
		o = G
		goto q
	}
	goto u
s:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+392))
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != ac {
		goto v
	}
	Fn404(m, b)
	a = m.M
v:
	D = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = E + v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(F))) = C + 8
	t = D
	G = E
	goto d
t:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Z = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s + aa<<2
	i = s
	goto j
r:
	B = j + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	t = B
	G = o
	goto d
n:
	I = 1
	J = l + -8
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ae + I
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		c = l
		d = I
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, C, q, h, s, i, e, t, u, d, v, f, g, w, x, j int32
	var k, D, b, l, n, E, c int32
	var o, y, z, p, A, B int64
	if l2 == 0 {
		goto a
	}
	r = l2 << 2
	C = *(*int32)(unsafe.Add(a, uint32(l3)+256))
	q = C
	h = 0
b:
	if uint32(q) < 64 {
		i = q
		goto c
	}
	Fn635(m, l3+264, l3)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+256)) = s
	i = s
c:
	e = 64 - i
	t = e << 2
	u = r - h
	if uint32(t) < uint32(u) {
		goto d
	}
	d = u
e:
	v = d + 3
	f = int32(uint32(v) >> 2)
	if uint32(e) < uint32(f) {
		goto f
	}
	g = v & 1020
	if uint32(g) < uint32(d) {
		goto g
	}
	if d == 0 {
		goto h
	}
	base.MemoryCopy(m, l1+h, l3+i<<2, d)
h:
	w = i + f
	*(*int32)(unsafe.Add(a, uint32(l3)+256)) = w
	x = d + h
	if uint32(x) < uint32(r) {
		q = w
		h = x
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
g:
	l = 0
	n = 1108356
	E = m.G0
	c = E - 32
	m.G0 = c
	if uint32(g) < uint32(l) {
		goto i
	}
	if uint32(g) < uint32(d) {
		goto j
	}
	p = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(l) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 0
	k = 1108372
	D = m.G0
	b = D - 32
	m.G0 = b
	if uint32(e) < uint32(j) {
		goto l
	}
	if uint32(e) < uint32(f) {
		goto m
	}
	o = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(j) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = t
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	z = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	B = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	A = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l2
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	j = 16
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088000
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 32
	return
}
func Fn644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088116
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088148
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1088132
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, j, t, k, e, h, u, l, v, w, d, x, y, z, A int32
	var n, o, b, B, f, i, C, p, D, E, F, G, H, I, J, q int32
	var K, r, L, N, O, P, Q, g int32
	s = m.G0
	c = s - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = j * 12
	e = t
c:
	h = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = *(*int32)(unsafe.Add(a, uint32(e+h)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, c+h, u+(v+-1)&-8+h, l2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = 16
	o = d + n
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	B = m.G0
	f = B - n
	m.G0 = f
	if A != 0 {
		goto e
	}
	if b&7 != 0 {
		goto a
	}
	i = b + -8
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	p = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	if p != 0 {
		goto a
	}
	Fn244(m, f+12)
	a = m.M
a:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	q = k + -12
	if q != 0 {
		k = q
		e = e + 12
		goto c
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.T0[N].(func(*base.Module, int32, int32, int32))(m, c, K+(L+-1)&-8+8, l2)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	m.G0 = c + 16
	return
d:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(g+15)
	Fn92(m, 1050220, g, 1088500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1867(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1867(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1867(m, I)
	a = m.M
h:
	Fn1867(m, b)
	a = m.M
	goto a
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, c, A, p, e, B, C, q, n, D, g, i, r, E, F int32
	var d, G, j, H, k, f, s, t, u, o, I, J, K, l, v, h int32
	var w, L, N, O, x, P, y, Q, R, S, T int32
	var U, V, W int64
	z = m.G0
	b = z - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != 0 {
		goto f
	}
	p = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	e = b + 20
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch B&3 + p {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = U
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if I == 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if J != 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	x = 8
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(y)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.T0[R].(func(*base.Module, int32, int32, int32))(m, b+x, P+(Q+-1)&-8+x, l2)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	m.G0 = b + 32
	return
d:
	v = 3
	if o&v != v {
		goto a
	}
	h = o & -4
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w + -1
	if w != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(h+4)))
		Fn1868(m, N)
		a = m.M
	}
	Fn1868(m, h)
	a = m.M
	goto a
f:
	K = m.G0
	l = K - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(l+15)
	Fn92(m, 1050220, l, 1088724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto c
b:
	f = Fn1864(m, 16)
	a = m.M
	if f != 0 {
		goto i
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn27(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = q ^ 3
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = D
k:
	if 4294967293 < uint32(g) {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if i == g {
		goto m
	}
	r = i
n:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	if i != g {
		g = i
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = q
	t = F
	u = E
	goto e
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto o
	}
	k = 1
	goto b
m:
	r = g + 1
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = Fn1864(m, d)
	a = m.M
	if j == 0 {
		goto j
	}
	if d == 0 {
		k = j
		goto b
	}
	base.MemoryCopy(m, j, G, d)
	k = j
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	s = f | 3
	t = k
	u = d
	goto e
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, e, f, j, d, g, h, b int32
	i = 0
	if l1 < i {
		e = i
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = 1
b:
	j = 0
	if l3 < j {
		g = j
		goto c
	}
	if l3 != 0 {
		goto f
	}
	h = 1
d:
	b = Fn1865(m, 36)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	return b
h:
	if l1 == 0 {
		f = c
		goto b
	}
	base.MemoryCopy(m, c, l0, l1)
	f = c
	goto b
a:
	if e == 0 {
		goto i
	}
	Fn34(m, e, l1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = Fn1865(m, l1)
	a = m.M
	if c != 0 {
		goto h
	}
	e = 1
	goto a
i:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if l3 == 0 {
		h = d
		goto d
	}
	base.MemoryCopy(m, d, l2, l3)
	h = d
	goto d
c:
	if g == 0 {
		goto k
	}
	Fn34(m, g, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = Fn1865(m, l3)
	a = m.M
	if d != 0 {
		goto j
	}
	g = 1
	goto c
k:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1632(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn679(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, c, o, e, j, d, p, f, k, g, q, h, i, l int32
	b = Fn1865(m, 36)
	a = m.M
	if b == 0 {
		goto d
	}
	n = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		j = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn1865(m, c)
	a = m.M
	if e == 0 {
		goto e
	}
	if c == 0 {
		j = e
		goto a
	}
	base.MemoryCopy(m, e, o, c)
	j = e
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		k = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn1865(m, d)
	a = m.M
	if f == 0 {
		goto f
	}
	if d == 0 {
		k = f
		goto b
	}
	base.MemoryCopy(m, f, p, d)
	k = f
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto g
	}
	l = 8
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	return b
h:
	Fn34(m, 8, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn34(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn34(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1632(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = g << 3
	i = Fn1865(m, h)
	a = m.M
	if i == 0 {
		goto h
	}
	if h == 0 {
		l = i
		goto c
	}
	base.MemoryCopy(m, i, q, h)
	l = i
	goto c
}
func Fn687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, d, n, g, e, o, h, p, q, r, f, s, b, t, u int32
	var v, w, x, y, i, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == n {
		i = l1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, c+e, o+(p+-1)&-8+e, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 1 {
		goto b
	}
	j = f
	k = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
a:
	j = i
	k = 0
	goto c
b:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn1868(m, u)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn1868(m, w)
		a = m.M
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, y)
		a = m.M
	}
	Fn1868(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	i = f
	goto a
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, b, o, p, q, i, r, j, s, t, u, v, w, c, k int32
	var x, e, h, y, l, z, A, B, C, D, E, F, f, G, g int32
	n = m.G0
	d = n - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != 0 {
		G = m.G0
		g = G - 16
		m.G0 = g
		*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(g+15)
		Fn92(m, 1050220, g, 1088844)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
		q = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = 8
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		s = *(*int32)(unsafe.Add(a, uint32(j)+8))
		t = *(*int32)(unsafe.Add(a, uint32(j)+20))
		m.T0[t].(func(*base.Module, int32, int32, int32))(m, d+i, r+(s+-1)&-8+i, l2)
		a = m.M
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if u != 0 {
			F = m.G0
			f = F - 16
			m.G0 = f
			*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(f+15)
			Fn92(m, 1050220, f, 1088828)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(d)+12))
			w = *(*int32)(unsafe.Add(a, uint32(d)+8))
			c = *(*int32)(unsafe.Add(a, uint32(b)+16))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
			if k == 2 {
			} else {
				x = m.G0
				e = x - 16
				m.G0 = e
				if k != 0 {
					z = *(*int32)(unsafe.Add(a, uint32(c)))
					if z == 0 {
					} else {
						A = *(*int32)(unsafe.Add(a, uint32(c)+4))
						Fn1867(m, A)
						a = m.M
					}
					B = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if B == 0 {
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(c)+16))
						Fn1867(m, C)
						a = m.M
					}
					D = *(*int32)(unsafe.Add(a, uint32(c)+24))
					if D == 0 {
					} else {
						E = *(*int32)(unsafe.Add(a, uint32(c)+28))
						Fn1867(m, E)
						a = m.M
					}
					Fn1867(m, c)
					a = m.M
				} else {
					if c&7 != 0 {
					} else {
						h = c + -8
						y = *(*int32)(unsafe.Add(a, uint32(h)))
						l = y + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = l
						*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
						if l != 0 {
						} else {
							Fn244(m, e+12)
							a = m.M
						}
					}
				}
				m.G0 = e + 16
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = w
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
			m.G0 = d + 16
			return
		}
	}
}
func Fn697(m *base.Module, l0 int32) {
	a := m.M
	var Z, e, b, aa, A, B, C, ab, ac, ad, o, ae, h, af, c, p int32
	var D, ag, E, q, ah, ai, aj, ak, al, d, am, r, an, ao, ap, i int32
	var aq, j, ar, k, F, f, as, l, at, G, H, s, au, g, I, av int32
	var aw, J, K, t, u, v, L, N, w, O, P, x, Q, R, S, T int32
	var ax, U, y, ay, V, W, az int32
	var aA, aB, aC, z, aD, X, Y, n int64
	Z = m.G0
	e = Z - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	A = b + 16
	Fn733(m, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if 2147483647 <= uint32(C) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B + 2
	ab = Fn741(m, A)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac + -1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(e))) = aA
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != ae {
		d = b
		goto c
	}
	h = l0 + 20
	af = m.G0
	c = af - 16
	m.G0 = c
	p = 4
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = D << 1
	if uint32(p) < uint32(E) {
		goto g
	}
	q = p
h:
	Fn433(m, c+p, D, ag, q, 4, 16)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah != 1 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	F = 16
	f = d + F
	as = m.G0
	l = as - F
	m.G0 = l
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if at == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if G == 0 {
		goto a
	}
	H = 3
	if G&H != H {
		goto a
	}
	s = d + 48
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16843009
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = 72340172838076673
	g = au ^ 3
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I + -1
	if I != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn1867(m, aw)
	a = m.M
k:
	Fn1867(m, g)
	a = m.M
a:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == J {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int64)(unsafe.Add(a, uint32(t)))
	u = t
	v = t + 8
	L = K
	z = (aC ^ -1) & -9187201950435737472
l:
	if z != 0 {
		x = u
		Q = v
		n = z
		goto m
	}
	N = u
	w = v
n:
	O = w + 8
	P = N + -160
	aD = *(*int64)(unsafe.Add(a, uint32(w)))
	X = -9187201950435737472
	Y = aD & X
	if Y == X {
		N = P
		w = O
		goto n
	}
	x = P
	Q = O
	n = Y ^ -9187201950435737472
m:
	R = 0
	S = x + (R-int32(uint32(base.I32_wrap_i64(base.I64_ctz(n)))>>3))*20
	T = S + -8
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if ax == R {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(S+-4)))
	if U&7 != 0 {
		goto b
	}
	y = U + -8
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	V = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	if V != 0 {
		goto b
	}
	Fn244(m, l+12)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	W = L + -1
	if W != 0 {
		u = x
		v = Q
		L = W
		z = (n + -1) & n
		goto l
	}
d:
	m.G0 = l + 16
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + 1
	m.G0 = e + 16
	return
e:
	ar = m.G0
	k = ar - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(k+15)
	Fn92(m, 1050220, k, 1094092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G0
	j = aq - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(j+15)
	Fn92(m, 1050220, j, 1094060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = am + o<<4
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(r))) = aB
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao == 0 {
		goto j
	}
	ap = m.G0
	i = ap - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(i+15)
	Fn92(m, 1050220, i, 1094076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = al
	goto c
g:
	q = E
	goto h
i:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak
	m.G0 = c + 16
	goto o
}
func Fn699(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, d, j, k, s, t, f, e, g, h, u, l, v, w, b int32
	var x, y, z, A, B, C, D, n, E, c, F, o, p, q int32
	i = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		o = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = j
	e = t
c:
	g = 8
	h = f + g
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, d+g, u+(v+-1)&-8+g, s)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x&1 != 0 {
		goto d
	}
	if b&7 != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 1
	if 8 <= uint32(b) {
		goto b
	}
	p = 1
	q = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = d + 16
	return
a:
	p = i
	q = o
	goto f
e:
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1095548
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = e + 1
	if h == k {
		o = n
		goto a
	}
	f = h
	e = n
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn1868(m, z)
		a = m.M
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn1868(m, B)
		a = m.M
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, D)
		a = m.M
	}
	Fn1868(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 1
	goto b
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, d, n, f, o, g, p, c, h, q, r, s, t, i int32
	var e, u, j int32
	var v int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if l != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
		v = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
		Fn734(m, b+8, l0, b+16, 1, l2)
		a = m.M
		t = *(*int32)(unsafe.Add(a, uint32(b)+8))
		switch t {
		case 0, 2:
		default:
			i = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if i&7 != 0 {
			} else {
				e = i + -8
				u = *(*int32)(unsafe.Add(a, uint32(e)))
				j = u + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = j
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
				if j != 0 {
				} else {
					Fn244(m, b+16)
					a = m.M
				}
			}
		}
	} else {
		if l2&7 != 0 {
		} else {
			d = l2 + -8
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			f = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = f
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
			if f != 0 {
			} else {
				Fn244(m, b+16)
				a = m.M
			}
		}
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		g = 3
		if o&g != g {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			c = p ^ 3
			h = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + -1
			if h != 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				if q == 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(c+4)))
					Fn1868(m, r)
					a = m.M
				}
				Fn1868(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 32
	return
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, c, k, F, l, e, i, G, n, H, I, d, J, K, L, N int32
	var o, p, b, O, g, j, P, q, Q, R, S, T, U, V, W, r int32
	var X, s, Y, Z, t, u, v, f, w, aa, x, y, z, ab, A, B int32
	var ac, C, ad, D, ae, h int32
	var af int64
	E = m.G0
	c = E - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k * 12
	e = F
c:
	i = 8
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = *(*int32)(unsafe.Add(a, uint32(e+i)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, c+i, G+(H+-1)&-8+i, l2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = 16
	p = d + o
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	O = m.G0
	g = O - o
	m.G0 = g
	if N != 0 {
		goto e
	}
	if b&7 != 0 {
		goto a
	}
	j = b + -8
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	if q != 0 {
		goto a
	}
	Fn244(m, g+12)
	a = m.M
a:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W + 1
	r = l + -12
	if r != 0 {
		l = r
		e = e + 12
		goto c
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, c, X+(Y+-1)&-8+8, l2)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto f
	}
	v = u
	f = t
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Fn366(m, f)
	a = m.M
h:
	y = f + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ab + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto i
	}
	Fn367(m, y)
	a = m.M
i:
	B = v + -1
	if B != 0 {
		v = B
		f = f + 12
		goto g
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 0 {
		goto j
	}
	Fn1867(m, t)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto k
	}
	Fn367(m, l1+12)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = c + 16
	return
d:
	ae = m.G0
	h = ae - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(h+15)
	Fn92(m, 1050220, h, 1088500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1867(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1867(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1867(m, V)
	a = m.M
n:
	Fn1867(m, b)
	a = m.M
	goto a
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, i, c, y, r, d, J, b, z, e, K, j, s, f, L, k int32
	var t, l, N, n, o, u, A, B, O, C, P, v, w, Q, D, R int32
	var E, S, p, g, T, F, x, U, G, h, V, W, X, Y, Z, aa int32
	var ab, H, ac, q int32
	I = m.G0
	i = I - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2147483647 <= uint32(y) {
		goto g
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + r
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != r {
		goto h
	}
	b = Fn1864(m, 36)
	a = m.M
	if b == 0 {
		goto i
	}
	z = 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		s = z
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = Fn1864(m, e)
	a = m.M
	if j == 0 {
		goto j
	}
	if e == 0 {
		s = j
		goto b
	}
	base.MemoryCopy(m, j, K, e)
	s = j
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		t = z
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn1864(m, f)
	a = m.M
	if k == 0 {
		goto k
	}
	if f == 0 {
		t = k
		goto c
	}
	base.MemoryCopy(m, k, L, f)
	t = k
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if l != 0 {
		goto l
	}
	u = 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	v = b
	w = r
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + D
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	E = R + D
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto m
	}
	S = m.G0
	p = S - 16
	m.G0 = p
	g = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if F&7 != 0 {
		goto a
	}
	x = F + -8
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	G = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	if G != 0 {
		goto a
	}
	Fn244(m, p+12)
	a = m.M
a:
	if g == -1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	if H != 0 {
		goto f
	}
	Fn1867(m, g)
	a = m.M
f:
	m.G0 = p + 16
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = i + 16
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = m.G0
	q = ac - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(q+15)
	Fn92(m, 1050220, q, 1088780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = 0
	if d&7 != 0 {
		v = d
		w = A
		goto e
	}
	B = d + -8
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	C = O + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = P
	w = A
	goto e
p:
	Fn27(m, 8, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn27(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	n = l << 3
	o = Fn1864(m, n)
	a = m.M
	if o == 0 {
		goto p
	}
	if n == 0 {
		u = o
		goto d
	}
	base.MemoryCopy(m, o, N, n)
	u = o
	goto d
n:
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1867(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1867(m, Y)
	a = m.M
r:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Z == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn1867(m, aa)
	a = m.M
s:
	Fn1867(m, h)
	a = m.M
	goto a
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, e, b, u, v, w, k, i, l, x, y, z, A, B, c, n int32
	var C, f, j, D, o, E, F, G, H, I, J, K, p, d, q, L int32
	var N, r, O, s, P, g, Q, h int32
	t = m.G0
	e = t - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 0 {
		P = m.G0
		g = P - 16
		m.G0 = g
		*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(g+15)
		Fn92(m, 1050220, g, 1088844)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
		w = *(*int32)(unsafe.Add(a, uint32(b)+16))
		k = 8
		i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		x = *(*int32)(unsafe.Add(a, uint32(l)+8))
		y = *(*int32)(unsafe.Add(a, uint32(l)+20))
		m.T0[y].(func(*base.Module, int32, int32, int32))(m, e+k, i+(x+-1)&-8+k, l2)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if z != 0 {
			Q = m.G0
			h = Q - 16
			m.G0 = h
			*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(h+15)
			Fn92(m, 1050220, h, 1088828)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(e)+12))
			B = *(*int32)(unsafe.Add(a, uint32(e)+8))
			c = *(*int32)(unsafe.Add(a, uint32(b)+16))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
			n = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
			if n == 2 {
			} else {
				C = m.G0
				f = C - 16
				m.G0 = f
				if n != 0 {
					E = *(*int32)(unsafe.Add(a, uint32(c)))
					if E == 0 {
					} else {
						F = *(*int32)(unsafe.Add(a, uint32(c)+4))
						Fn1867(m, F)
						a = m.M
					}
					G = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if G == 0 {
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(c)+16))
						Fn1867(m, H)
						a = m.M
					}
					I = *(*int32)(unsafe.Add(a, uint32(c)+24))
					if I == 0 {
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(c)+28))
						Fn1867(m, J)
						a = m.M
					}
					Fn1867(m, c)
					a = m.M
				} else {
					if c&7 != 0 {
					} else {
						j = c + -8
						D = *(*int32)(unsafe.Add(a, uint32(j)))
						o = D + -1
						*(*int32)(unsafe.Add(a, uint32(j))) = o
						*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
						if o != 0 {
						} else {
							Fn244(m, f+12)
							a = m.M
						}
					}
				}
				m.G0 = f + 16
			}
			K = *(*int32)(unsafe.Add(a, uint32(b)))
			p = K + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l1)))
				q = *(*int32)(unsafe.Add(a, uint32(d+12)))
				if q == 2 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(d+16)))
					Fn325(m, q, L)
					a = m.M
				}
				if d == -1 {
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(d)+4))
					r = N + -1
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
					if r != 0 {
					} else {
						Fn1867(m, d)
						a = m.M
					}
				}
			}
			O = *(*int32)(unsafe.Add(a, uint32(i)))
			s = O + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = s
			if s != 0 {
			} else {
				Fn367(m, l1+4)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = B
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
			m.G0 = e + 16
			return
		}
	}
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, h, d, i, n, o, b, p, q, e, r, s, f, g, t int32
	var j, k int32
	var u int64
	l = m.G0
	c = l - 16
	m.G0 = c
	h = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, c+h, d+(n+-1)&-8+h, l2)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 1 {
		g = 0
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if q != 0 {
		g = 1
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = Fn1865(m, 8)
	a = m.M
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, s)
		a = m.M
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = f
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	Fn367(m, l1)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 16
	return
b:
	k = 8
	Fn1632(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, u, n, o, v, p, w, q, x, y, h, z, e, A, c int32
	var N, O, B, r, P, g, i, C, Q, R, d, S, j, T, k, f int32
	var D, E, F, U, V, G, s, W, H, I int32
	var X, t, Y, J, K, l, Z, aa, ab int64
	L = m.G0
	b = L - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(n)))
	o = n
	v = u
	p = n + 8
	t = (X ^ -1) & -9187201950435737472
f:
	if t != 0 {
		h = o
		z = p
		l = t
		goto g
	}
	w = o
	q = p
h:
	x = q + 8
	y = w + -96
	Y = *(*int64)(unsafe.Add(a, uint32(q)))
	J = -9187201950435737472
	K = Y & J
	if K == J {
		w = y
		q = x
		goto h
	}
	h = y
	z = x
	l = K ^ -9187201950435737472
g:
	e = b + 20
	A = 3
	c = h + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(l)))>>(uint(A)%32)))*12 + -12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch N&A + -1 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	ab = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn734(m, b, l0, b+8, 0, h)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	switch V {
	case 0, 2:
		goto a
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G&7 != 0 {
		goto a
	}
	s = G + -8
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	H = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if H != 0 {
		goto a
	}
	Fn244(m, b+20)
	a = m.M
a:
	I = v + -1
	if I != 0 {
		o = h
		v = I
		p = z
		t = (l + -1) & l
		goto f
	}
e:
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = D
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
i:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	aa = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	r = B ^ 3
	P = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = P
m:
	if 4294967293 < uint32(g) {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i == g {
		goto o
	}
	C = i
p:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	if i != g {
		g = i
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = B
	E = R
	F = Q
	goto d
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto q
	}
	k = 1
	goto b
o:
	C = g + 1
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = Fn1864(m, d)
	a = m.M
	if j == 0 {
		goto l
	}
	if d == 0 {
		k = j
		goto b
	}
	base.MemoryCopy(m, j, S, d)
	k = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	D = f | 3
	E = k
	F = d
	goto d
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var t, d, e, g, h, i, b, j, k, l, u, n, o int32
	var p, f, q, r, c, v, s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = 656542357
	h = (base.I32_rotl(base.I32_wrap_i64(l2)*g, int32(5)) ^ base.I32_wrap_i64(int64(uint64(l2)>>32))) * g
	p = base.I64_extend_i32_u(h)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = e & h
	j = 0
b:
	f = *(*int64)(unsafe.Add(a, uint32(i+b)))
	q = f ^ int64(uint64(p)>>25)*72340172838076673
	r = (q ^ -1) & (q + -72340172838076673) & -9187201950435737472
	if r == 0 {
		goto c
	}
	c = r
d:
	k = i - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3)+b)&e<<4
	v = *(*int64)(unsafe.Add(a, uint32(k+-16)))
	if v == l2 {
		goto e
	}
	s = (c + -1) & c
	if base.B2i32(s == 0) == 0 {
		c = s
		goto d
	}
c:
	if base.B2i32(f&(f<<1)&-9187201950435737472 == 0) == 0 {
		goto f
	}
	l = j + 8
	b = (b + l) & e
	j = l
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	m.G0 = d + 16
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto g
	}
	n = 1
	Fn277(m, d+8, l1, n, l1, n)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	o = l1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	o = 0
	goto a
}
func Fn809(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, i, p, l, c, A, B, K, f, L, N, C, O, q, r, P int32
	var j, s, n, d, D, E, Q, F, R, t, u, v, S, b, T, k int32
	var w, o, e, G, H, U, I, V, x, y, z, W, g, h int32
	var X, Y, Z, aa, ab, ac int64
	J = m.G0
	i = J - 16
	m.G0 = i
	p = l0
d:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	l = 0
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	A = c & 7
	if A == l {
		goto e
	}
	switch A + -1 {
	default:
	case 2, 3:
		h = l
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(i+4)
	K = m.G0
	f = K - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1048922
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095408
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = c + 8
	goto d
a:
	m.G0 = i + 16
	return h
h:
	T = m.G0
	k = T - 16
	m.G0 = k
	w = c + 4
i:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	o = 0
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	G = e & 7
	if G == o {
		goto j
	}
	switch G + -1 {
	default:
	case 2, 3:
		g = o
		goto b
	}
k:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(k+4)
	Fn92(m, 1048922, k+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		h = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = O
	r = C<<2 + -4
m:
	P = m.G0
	j = P - 16
	m.G0 = j
	s = q
n:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	n = 0
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	D = d & 7
	if D == n {
		goto o
	}
	switch D + -1 {
	default:
	case 2, 3:
		b = n
		goto c
	}
p:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(j+4)
	Fn92(m, 1048922, j+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = base.B2i32(Y < X)
	goto a
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = base.B2i32(N == 0)
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 13 {
		goto h
	}
	switch B {
	default:
		goto f
	case 3:
		goto r
	case 10:
		goto q
	case 11:
		goto l
	case 12:
		h = l
		goto a
	}
s:
	if b != 0 {
		h = b
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -4
		goto m
	}
	h = b
	goto a
t:
	s = d + 8
	goto n
c:
	m.G0 = j + 16
	goto s
u:
	S = Fn809(m, d+4)
	a = m.M
	if S == 0 {
		goto t
	}
	b = n
	goto c
v:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		b = n
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = R
	u = F<<2 + -4
w:
	v = Fn809(m, t)
	a = m.M
	if v != 0 {
		b = v
		goto c
	}
	if u != 0 {
		t = t + 4
		u = u + -4
		goto w
	}
	b = v
	goto c
x:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(d)+16))
	b = base.B2i32(aa < Z)
	goto c
y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = base.B2i32(Q == 0)
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 13 {
		goto u
	}
	switch E {
	default:
		goto p
	case 3:
		goto y
	case 10:
		goto x
	case 11:
		goto v
	case 12:
		b = n
		goto c
	}
z:
	if g == 0 {
		goto g
	}
	h = l
	goto a
A:
	w = e + 8
	goto i
b:
	m.G0 = k + 16
	goto z
B:
	W = Fn809(m, e+4)
	a = m.M
	if W == 0 {
		goto A
	}
	g = o
	goto b
C:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == 0 {
		g = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = V
	y = I<<2 + -4
D:
	z = Fn809(m, x)
	a = m.M
	if z != 0 {
		g = z
		goto b
	}
	if y != 0 {
		x = x + 4
		y = y + -4
		goto D
	}
	g = z
	goto b
E:
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(e)+16))
	g = base.B2i32(ac < ab)
	goto b
F:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = base.B2i32(U == 0)
	goto b
j:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H == 13 {
		goto B
	}
	switch H {
	default:
		goto k
	case 3:
		goto F
	case 10:
		goto E
	case 11:
		goto C
	case 12:
		g = o
		goto b
	}
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, q, l, r, s, f, d, h, i, j, k, g, n, t, o, u int32
	var b, v, w, p, x, c, y int32
	e = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 != 0 {
		goto c
	}
	r = Fn816(m, l2, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = Fn819(m, e)
	a = m.M
	d = s
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+256))
	i = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if h == i {
		goto e
	}
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = j
	if j == i {
		goto a
	}
	k = 2
	g = d + j<<(uint(k)%32)
	n = i<<(uint(k)%32) - h<<(uint(k)%32) + -4
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t - l3
	o = n + -4
	if o != 0 {
		g = g + 4
		n = o
		goto f
	}
a:
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)+256))
	p = *(*int32)(unsafe.Add(a, uint32(f)+260))
	if w == p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = p + -1
	return
b:
	f = Fn819(m, e)
	a = m.M
	if l1 != 0 {
		goto g
	}
	d = f
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = l - l3
	goto a
e:
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1092656
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn1631(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1092580
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1092624
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, p, c, i, j, k, e, l, q, n, r, s, h, t, o, f int32
	var g, u, b, v int32
	d = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	i = 10
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == d {
		f = d
		g = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = k
c:
	l = 8
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	s = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, c+l, q+(r+-1)&-8+l, l1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&1 == 0 {
		goto d
	}
	f = 1
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = c + 16
	return
e:
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1095548
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn1631(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = d
	g = 2
	goto a
d:
	if h&7 != 2 {
		goto e
	}
	if uint32(h) <= 7 {
		goto b
	}
	o = e + 8
	if o == k+j<<3 {
		f = d
		g = i
		goto a
	}
	e = o
	goto c
	goto b
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, o, c, i, j, d, k, p, l, q, r, h, s, n, e, f int32
	var t, b, u int32
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto c
	}
	e = g
	f = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = c + 16
	return
d:
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1095548
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn1631(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = j
e:
	k = 8
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, c+k, p+(q+-1)&-8+k, l1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s&1 == 0 {
		goto f
	}
	e = 1
	f = h
	goto a
g:
	e = g
	f = 10
	goto a
b:
	e = g
	f = 2
	goto a
f:
	if h&7 != 2 {
		goto d
	}
	if 8 <= uint32(h) {
		goto g
	}
	n = d + 8
	if n != j+i<<3 {
		d = n
		goto e
	}
	goto b
	goto b
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, k, l, f, u, n, v, w, o, g, x, y, p, z, A int32
	var B, C, h, i, q, D, c, E, d, F, j, G, e int32
	var r, s int64
	t = m.G0
	b = t - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto b
	}
	l = 8
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, b+l, u+(v+-1)&-8+l, l1)
	a = m.M
	o = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x&o != 0 {
		h = g
		i = o
		goto a
	}
	if g&7 != 2 {
		goto c
	}
	if 8 <= uint32(g) {
		goto d
	}
	h = 10
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	m.G0 = b + 16
	return
e:
	j = 1
	G = m.G0
	e = G - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	s = base.I64_extend_i32_u(j) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1089368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G0
	d = E - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095548
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	r = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1089352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, b, y+(z+-1)&-8+8, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	h = B
	i = C
	goto a
}
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, d, w, x, l, I, y, J, K, n, o, L, j, k, p, q int32
	var b, N, h, c, O, z, A, B, P, Q, R, r, S, T, i, U int32
	var s, V, W, C, X, Y, D, Z, aa, ab, ac, t, u, E, ad, e int32
	var ae, f, af, v, ag, g int32
	var ah, ai, F, G int64
	H = m.G0
	d = H - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto b
	}
	x = 8
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.T0[K].(func(*base.Module, int32, int32, int32))(m, d+x, I+(J+-1)&-8+x, l1)
	a = m.M
	n = 1
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L&n != 0 {
		t = o
		u = n
		goto a
	}
	if o&7 != 2 {
		goto c
	}
	if 7 < uint32(o) {
		goto d
	}
	j = 6
	k = 79
	p = Fn1864(m, j)
	a = m.M
	if p != 0 {
		goto e
	}
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = 1
	ag = m.G0
	g = ag - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	G = base.I64_extend_i32_u(v) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1089716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G0
	f = ae - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095548
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = 0
	ad = m.G0
	e = ad - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	F = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = F | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1089620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.G0 = d + 16
	return
d:
	N = m.G0
	h = N - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	z = c + 16
	Fn733(m, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if 2147483647 <= uint32(B) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A + 2
	P = Fn741(m, z)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + -1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(h))) = ah
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != S {
		i = c
		goto i
	}
	Fn776(m, l1+20)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = T
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = r + 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = U + r<<4
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(s))) = ai
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if W == 0 {
		goto j
	}
	Fn126(m, 1094076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = b
	u = n
	goto a
l:
	q = Fn1864(m, k)
	a = m.M
	if q != 0 {
		goto m
	}
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.MemoryCopy(m, p, int32(1088594), j)
	goto l
n:
	b = Fn1864(m, 36)
	a = m.M
	if b == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	goto k
m:
	base.MemoryCopy(m, q, int32(1089636), k)
	goto n
o:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if w == 1 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, d, Y+(Z+-1)&-8+8, l1)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	t = ab
	u = ac
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	C = 16
	Fn696(m, i+C)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X + 1
	m.G0 = h + C
	goto p
g:
	Fn126(m, 1094092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn128(m, 1094060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, x, b, o, y, p, i, q, e, j, z, r, A, B, s, C int32
	var t, k, c, f, g, u, v, D, l, n, E, w, d, F int32
	var G, H, I, J, K, L, N, O, P, Q int64
	h = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if p == h {
		goto d
	}
	i = o
	q = p << 2
h:
	e = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	switch z {
	default:
	case 1:
		goto i
	case 2:
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 5 {
		k = s
		goto f
	}
j:
	Fn748(m, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	switch C {
	default:
	case 1:
		goto a
	case 2:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) < 6 {
		k = t
		goto f
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if y != 0 {
		Fn1868(m, o)
		a = m.M
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	d = Fn1865(m, 56)
	a = m.M
	if d != 0 {
		goto k
	}
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto d
b:
	w = q + -4
	if w != 0 {
		i = i + 4
		q = w
		goto h
	}
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = j
	E = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = E + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	n = l
	goto c
m:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn749(m, b+12, j)
	a = m.M
	goto b
a:
	c = Fn746(m, b+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+260))
	g = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if g != 0 {
		goto n
	}
	if f == 64 {
		goto m
	}
n:
	if g == f {
		goto o
	}
	if f != 64 {
		n = f
		goto c
	}
	if g == 64 {
		l = 0
		goto g
	}
	u = g << 2
	v = 256 - u
	if v == 0 {
		goto p
	}
	base.MemoryCopy(m, c, c+u, v)
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)+256))
	l = 64 - D
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(e+k<<2)+12)) = j
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)+264))
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+268))
	if B != 64 {
		goto a
	}
	goto j
o:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	n = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	L = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = Q
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 96
	return
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, x, b, o, y, p, i, q, e, j, z, r, A, B, s, C int32
	var t, k, c, f, g, u, v, D, l, n, E, w, d, F int32
	var G, H, I, J, K, L, N, O, P, Q int64
	h = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if p == h {
		goto d
	}
	i = o
	q = p << 2
h:
	e = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	switch z {
	default:
	case 1:
		goto i
	case 2:
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 5 {
		k = s
		goto f
	}
j:
	Fn748(m, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	switch C {
	default:
	case 1:
		goto a
	case 2:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) < 6 {
		k = t
		goto f
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if y != 0 {
		Fn1868(m, o)
		a = m.M
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	d = Fn1865(m, 56)
	a = m.M
	if d != 0 {
		goto k
	}
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto d
b:
	w = q + -4
	if w != 0 {
		i = i + 4
		q = w
		goto h
	}
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = j
	E = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = E + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	n = l
	goto c
m:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn749(m, b+12, j)
	a = m.M
	goto b
a:
	c = Fn746(m, b+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+260))
	g = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if g != 0 {
		goto n
	}
	if f == 64 {
		goto m
	}
n:
	if g == f {
		goto o
	}
	if f != 64 {
		n = f
		goto c
	}
	if g == 64 {
		l = 0
		goto g
	}
	u = g << 2
	v = 256 - u
	if v == 0 {
		goto p
	}
	base.MemoryCopy(m, c, c+u, v)
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)+256))
	l = 64 - D
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(e+k<<2)+12)) = j
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)+264))
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+268))
	if B != 64 {
		goto a
	}
	goto j
o:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	n = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	L = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = Q
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 96
	return
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, h, e, i, s, f, j, k, g, t, l, n, o, u, b int32
	var v, p, w, c int32
	var q int64
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		p = 0
		w = m.G0
		c = w - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
		q = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1090260)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		i = *(*int32)(unsafe.Add(a, uint32(e)))
		if i&7 != 2 {
			u = m.G0
			b = u - 32
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1095548
			v = 1
			*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1095564
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
			Fn1631(m, b+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l2)))
			f = e
			j = h
			for {
				k = *(*int32)(unsafe.Add(a, uint32(f)))
				if k&7 != 0 {
				} else {
					g = k + -8
					t = *(*int32)(unsafe.Add(a, uint32(g)))
					l = t + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = l
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
					if l != 0 {
					} else {
						Fn244(m, d+12)
						a = m.M
					}
				}
				n = j + -1
				if n != 0 {
					f = f + 4
					j = n
					continue
				}
				break
				break
			}
			if s == 0 {
			} else {
				Fn1868(m, e)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			if 7 < uint32(i) {
				o = 2
			} else {
				o = 10
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			m.G0 = d + 16
			return
		}
	}
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, f, h, g, l, n, y, i, o, p, j, z, q, r, s, t int32
	var A, b, B, u, C, c, D, d, E, k, F, e int32
	var v, w int64
	x = m.G0
	f = x - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		u = 0
		C = m.G0
		c = C - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
		v = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = v | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = v | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1090276)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		l = *(*int32)(unsafe.Add(a, uint32(g)))
		if l&7 != 2 {
			A = m.G0
			b = A - 32
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1095548
			B = 1
			*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(B)
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1095564
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
			Fn1631(m, b+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if h == 1 {
				k = 1
				F = m.G0
				e = F - 32
				m.G0 = e
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
				*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
				w = base.I64_extend_i32_u(k) << 32
				*(*int64)(unsafe.Add(a, uint32(e)+24)) = w | base.I64_extend_i32_u(e+8)
				*(*int64)(unsafe.Add(a, uint32(e)+16)) = w | base.I64_extend_i32_u(e+12)
				Fn92(m, 1048832, e+16, 1090292)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(g)+4))
				if n&7 != 2 {
					D = m.G0
					d = D - 32
					m.G0 = d
					*(*int32)(unsafe.Add(a, uint32(d)+16)) = 33
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1095548
					E = 1
					*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(E)
					*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095564
					*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
					Fn1631(m, d+20)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					y = *(*int32)(unsafe.Add(a, uint32(l2)))
					i = g
					o = h
					for {
						p = *(*int32)(unsafe.Add(a, uint32(i)))
						if p&7 != 0 {
						} else {
							j = p + -8
							z = *(*int32)(unsafe.Add(a, uint32(j)))
							q = z + -1
							*(*int32)(unsafe.Add(a, uint32(j))) = q
							*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
							if q != 0 {
							} else {
								Fn244(m, f+12)
								a = m.M
							}
						}
						r = o + -1
						if r != 0 {
							i = i + 4
							o = r
							continue
						}
						break
						break
					}
					if y == 0 {
					} else {
						Fn1868(m, g)
						a = m.M
					}
					*(*int32)(unsafe.Add(a, uint32(l0))) = 0
					s = 7
					if base.B2i32(uint32(s) < uint32(l))^base.B2i32(uint32(s) < uint32(n)) != 0 {
						t = 2
					} else {
						t = 10
					}
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
					m.G0 = f + 16
					return
				}
			}
		}
	}
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, i, j, t, b, u, e, v, f, k, l, g, w, n, o int32
	var p, h, x, c int32
	var q, r int64
	s = m.G0
	d = s - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch i {
	case 0:
		j = 0
		t = m.G0
		b = t - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		q = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+12)
		Fn92(m, 1048832, b+16, 1090308)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		h = 1
		x = m.G0
		c = x - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		r = base.I64_extend_i32_u(h) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1090324)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		v = Fn269(m, e, e+4)
		a = m.M
		f = e
		k = i
		for {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if l&7 != 0 {
			} else {
				g = l + -8
				w = *(*int32)(unsafe.Add(a, uint32(g)))
				n = w + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = n
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
				if n != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			o = k + -1
			if o != 0 {
				f = f + 4
				k = o
				continue
			}
			break
			break
		}
		if u == 0 {
		} else {
			Fn1868(m, e)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		if v != 0 {
			p = 10
		} else {
			p = 2
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
		m.G0 = d + 16
		return
	}
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, i, j, t, b, u, e, v, f, k, l, g, w, n, o int32
	var p, h, x, c int32
	var q, r int64
	s = m.G0
	d = s - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch i {
	case 0:
		j = 0
		t = m.G0
		b = t - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		q = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+12)
		Fn92(m, 1048832, b+16, 1090340)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		h = 1
		x = m.G0
		c = x - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		r = base.I64_extend_i32_u(h) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1090356)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		v = Fn269(m, e, e+4)
		a = m.M
		f = e
		k = i
		for {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if l&7 != 0 {
			} else {
				g = l + -8
				w = *(*int32)(unsafe.Add(a, uint32(g)))
				n = w + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = n
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
				if n != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			o = k + -1
			if o != 0 {
				f = f + 4
				k = o
				continue
			}
			break
			break
		}
		if u == 0 {
		} else {
			Fn1868(m, e)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		if v != 0 {
			p = 2
		} else {
			p = 10
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
		m.G0 = d + 16
		return
	}
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, i, j, s, b, t, e, u, f, k, l, g, v, n, o int32
	var h, w, c int32
	var p, q int64
	r = m.G0
	d = r - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch i {
	case 0:
		j = 0
		s = m.G0
		b = s - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		p = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+12)
		Fn92(m, 1048832, b+16, 1091268)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		h = 1
		w = m.G0
		c = w - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		q = base.I64_extend_i32_u(h) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1091284)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		u = Fn913(m, e, e+4)
		a = m.M
		f = e
		k = i
		for {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if l&7 != 0 {
			} else {
				g = l + -8
				v = *(*int32)(unsafe.Add(a, uint32(g)))
				n = v + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = n
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
				if n != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			o = k + -1
			if o != 0 {
				f = f + 4
				k = o
				continue
			}
			break
			break
		}
		if t == 0 {
		} else {
			Fn1868(m, e)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32(u)>>4)&8 | 2
		m.G0 = d + 16
		return
	}
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, i, j, t, b, u, e, v, f, k, l, g, w, n, o int32
	var p, h, x, c int32
	var q, r int64
	s = m.G0
	d = s - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch i {
	case 0:
		j = 0
		t = m.G0
		b = t - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		q = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+12)
		Fn92(m, 1048832, b+16, 1091300)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		h = 1
		x = m.G0
		c = x - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		r = base.I64_extend_i32_u(h) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1091316)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		v = Fn913(m, e, e+4)
		a = m.M
		f = e
		k = i
		for {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if l&7 != 0 {
			} else {
				g = l + -8
				w = *(*int32)(unsafe.Add(a, uint32(g)))
				n = w + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = n
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
				if n != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			o = k + -1
			if o != 0 {
				f = f + 4
				k = o
				continue
			}
			break
			break
		}
		if u == 0 {
		} else {
			Fn1868(m, e)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		if base.I32_extend8_s(v) < 1 {
			p = 10
		} else {
			p = 2
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
		m.G0 = d + 16
		return
	}
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, d, i, j, u, b, v, e, w, f, k, l, g, x, n, o int32
	var p, q, h, y, c int32
	var r, s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch i {
	case 0:
		j = 0
		u = m.G0
		b = u - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		r = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+12)
		Fn92(m, 1048832, b+16, 1091332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		h = 1
		y = m.G0
		c = y - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		s = base.I64_extend_i32_u(h) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = s | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = s | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1091348)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		w = Fn913(m, e, e+4)
		a = m.M
		f = e
		k = i
		for {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if l&7 != 0 {
			} else {
				g = l + -8
				x = *(*int32)(unsafe.Add(a, uint32(g)))
				n = x + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = n
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
				if n != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			o = k + -1
			if o != 0 {
				f = f + 4
				k = o
				continue
			}
			break
			break
		}
		if v == 0 {
		} else {
			Fn1868(m, e)
			a = m.M
		}
		p = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = p
		if p < base.I32_extend8_s(w) {
			q = 10
		} else {
			q = 2
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
		m.G0 = d + 16
		return
	}
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, i, j, t, b, u, e, v, f, k, l, g, w, n, o int32
	var p, h, x, c int32
	var q, r int64
	s = m.G0
	d = s - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch i {
	case 0:
		j = 0
		t = m.G0
		b = t - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		q = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+12)
		Fn92(m, 1048832, b+16, 1091364)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		h = 1
		x = m.G0
		c = x - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		r = base.I64_extend_i32_u(h) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1091380)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		v = Fn913(m, e, e+4)
		a = m.M
		f = e
		k = i
		for {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if l&7 != 0 {
			} else {
				g = l + -8
				w = *(*int32)(unsafe.Add(a, uint32(g)))
				n = w + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = n
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
				if n != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			o = k + -1
			if o != 0 {
				f = f + 4
				k = o
				continue
			}
			break
			break
		}
		if u == 0 {
		} else {
			Fn1868(m, e)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		if -1 < base.I32_extend8_s(v) {
			p = 10
		} else {
			p = 2
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
		m.G0 = d + 16
		return
	}
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, d, i, u, e, f, j, v, k, w, l, c, g, n, o, h int32
	var x, p, q, r, y, b int32
	var s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&7 != 0 {
		l = f
		goto c
	}
	j = f + -8
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = v + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	l = w
c:
	c = Fn1865(m, 56)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	g = e
	n = i
f:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o&7 != 0 {
		goto a
	}
	h = o + -8
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	p = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if p != 0 {
		goto a
	}
	Fn244(m, d+12)
	a = m.M
a:
	q = n + -1
	if q != 0 {
		g = g + 4
		n = q
		goto f
	}
	if u != 0 {
		Fn1868(m, e)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = d + 16
	return
e:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+12)
	Fn92(m, 1048832, b+16, 1091924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, e, n, d, E, o, f, p, q, g, F, r, s, t, G int32
	var h, u, v, i, H, w, x, y, j, z, A, k, l, B, I, c int32
	var C int64
	D = m.G0
	b = D - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn810(m, b+8, d+4, d)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = d
	p = e
g:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q&7 != 0 {
		goto a
	}
	g = q + -8
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	r = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if r != 0 {
		goto a
	}
	Fn244(m, b+8)
	a = m.M
a:
	s = p + -1
	if s != 0 {
		f = f + 4
		p = s
		goto g
	}
	t = 1
	if n != 0 {
		z = t
		A = o
		goto b
	}
	k = t
	l = o
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 16
	return
e:
	B = 1
	I = m.G0
	c = I - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	C = base.I64_extend_i32_u(B) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1090436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1868(m, d)
	a = m.M
	k = z
	l = A
	goto c
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	h = d
	u = e
h:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v&7 != 0 {
		goto d
	}
	i = v + -8
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	w = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if w != 0 {
		goto d
	}
	Fn244(m, b+8)
	a = m.M
d:
	x = u + -1
	if x != 0 {
		h = h + 4
		u = x
		goto h
	}
	y = (G<<3 | 2) & 250
	j = 0
	if n == j {
		k = j
		l = y
		goto c
	}
	z = j
	A = y
	goto b
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, h, e, i, s, f, j, k, g, t, l, n, o, u, b int32
	var v, p, w, c int32
	var q int64
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		p = 0
		w = m.G0
		c = w - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
		q = base.I64_extend_i32_u(int32(1)) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+12)
		Fn92(m, 1048832, c+16, 1091072)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		i = *(*int32)(unsafe.Add(a, uint32(e)))
		if i&7 != 2 {
			u = m.G0
			b = u - 32
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1095548
			v = 1
			*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1095564
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
			Fn1631(m, b+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l2)))
			f = e
			j = h
			for {
				k = *(*int32)(unsafe.Add(a, uint32(f)))
				if k&7 != 0 {
				} else {
					g = k + -8
					t = *(*int32)(unsafe.Add(a, uint32(g)))
					l = t + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = l
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
					if l != 0 {
					} else {
						Fn244(m, d+12)
						a = m.M
					}
				}
				n = j + -1
				if n != 0 {
					f = f + 4
					j = n
					continue
				}
				break
				break
			}
			if s == 0 {
			} else {
				Fn1868(m, e)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			if 7 < uint32(i) {
				o = 2
			} else {
				o = 10
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			m.G0 = d + 16
			return
		}
	}
}
func Fn923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, e, f, q, r, s, g, h, i, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 1097499, 10)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1097512
	q = Fn102(m, b+8, 1084556, 4, e, f)
	a = m.M
	r = Fn102(m, q, 1084560, 7, e+12, f)
	a = m.M
	s = Fn102(m, r, 1097544, 5, e+24, 1097528)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1068996, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 1069373, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn924(m *base.Module, l0 int32) {
	a := m.M
	var t, b, u, h, v, i, w, x, c, y, f, j, k, l, z, g int32
	var n, A, o, B, C, D, E, F, G, d, p, H, e, q int32
	var r, I, s int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn409(m, b, h, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1136632
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	i = Fn442(m, b, b+40)
	a = m.M
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
		G = m.G0
		d = G - 32
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
		*(*int32)(unsafe.Add(a, uint32(d))) = 1097592
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1093232
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 40
		r = 32
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(r)%64) | base.I64_extend_i32_u(d+8)
		p = 16
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(p)<<(uint(r)%64) | base.I64_extend_i32_u(d)
		Fn92(m, 1050157, d+p, 1097628)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
		Fn1676(m, b+32, b+40, 1096788, 3)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if w != 255 {
			I = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
			H = m.G0
			e = H - 32
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = 27
			*(*int32)(unsafe.Add(a, uint32(e))) = 1097549
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1096996
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 40
			s = 32
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(s)%64) | base.I64_extend_i32_u(e+8)
			q = 16
			*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(q)<<(uint(s)%64) | base.I64_extend_i32_u(e)
			Fn92(m, 1050157, e+q, 1097576)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			x = m.G0
			c = x - 48
			m.G0 = c
			y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			switch y {
			case 0, 1, 2:
			case 3:
				C = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if C == 0 {
				} else {
					D = *(*int32)(unsafe.Add(a, uint32(b)+8))
					Fn1867(m, D)
					a = m.M
				}
			case 4:
				Fn360(m, b+4)
				a = m.M
				E = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if E == 0 {
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(b)+8))
					Fn1867(m, F)
					a = m.M
				}
			default:
				f = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if f != 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
					k = 0
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
					l = *(*int32)(unsafe.Add(a, uint32(b)+8))
					*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
					z = *(*int32)(unsafe.Add(a, uint32(b)+12))
					g = 1
					n = z
				} else {
					j = 0
					g = j
					n = j
				}
				*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
				*(*int32)(unsafe.Add(a, uint32(c))) = g
				Fn359(m, c+36, c)
				a = m.M
				A = *(*int32)(unsafe.Add(a, uint32(c)+36))
				if A == 0 {
				} else {
					for {
						o = c + 36
						Fn387(m, o)
						a = m.M
						Fn359(m, o, c)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(c)+36))
						if B != 0 {
							continue
						}
						break
						break
					}
				}
			}
			m.G0 = c + 48
			m.G0 = b + 48
			return
		}
	}
}
func Fn929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, o, p, q, h, i, r, e, j, B, s, C, D, t, E int32
	var u, k, c, f, g, v, w, F, l, n, G, x, d, H, y, z int32
	var I, J, K, L, N, O, P, Q, R, S int64
	A = m.G0
	b = A - 112
	m.G0 = b
	Fn930(m, b+12, l1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != -1 {
		goto h
	}
	y = 0
	z = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 112
	return
j:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if q == h {
		goto d
	}
	i = p
	r = q << 2
k:
	e = b + 24
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	switch B {
	default:
	case 1:
		goto l
	case 2:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 5 {
		k = t
		goto f
	}
m:
	Fn748(m, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	switch E {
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
d:
	if o != 0 {
		Fn1868(m, p)
		a = m.M
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	d = Fn1865(m, 56)
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	O = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = S
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = H
	y = 1
	z = d + 8
	goto i
b:
	x = r + -4
	if x != 0 {
		i = i + 4
		r = x
		goto k
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = j
	G = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = G + 1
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
		goto g
	}
	v = g << 2
	w = 256 - v
	if w == 0 {
		goto q
	}
	base.MemoryCopy(m, c, c+v, w)
q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+256))
	l = 64 - F
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(e+k<<2)+12)) = j
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if D != 64 {
		goto a
	}
	goto m
p:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	n = 0
	goto c
}
func Fn933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, g, w, T, c, h, x, y, z, A, B, C, D, U, V int32
	var E, i, F, G, H, I, J, W, j, K, X, k, Y, l, L, Z int32
	var n, aa, o, N, ab, p, ac, q int32
	var d, O, r, e, P, s, f, t, ad, u, Q, ae, v, R int64
	S = m.G0
	b = S - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	if w&67108864 != 0 {
		goto c
	}
	T = m.G0
	c = T - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	O = d >> 63
	r = d ^ O - O
	if uint64(r) < 1000 {
		i = 20
		f = r
		goto d
	}
	h = 20
	e = r
e:
	x = c + 12 + h
	y = -4
	P = 10000
	s = base.I64_div_u_s(e, P)
	z = base.I32_wrap_i64(e - s*P)
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(U)
	V = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(D)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(V)
	E = h + y
	if 9999999 < uint64(e) {
		h = E
		e = s
		goto e
	}
	i = E
	f = s
d:
	if uint64(f) <= 9 {
		j = i
		t = f
		goto f
	}
	F = i + -2
	G = base.I32_wrap_i64(f)
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	W = int32(*(*uint16)(unsafe.Add(a, uint32((G-J*I)&H<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+F))) = uint16(W)
	j = F
	t = base.I64_extend_i32_u(J)
f:
	if d == 0 {
		goto g
	}
	if t == 0 {
		k = j
		goto h
	}
g:
	K = j + -1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+K))) = uint8(X)
	k = K
h:
	Y = Fn109(m, l1, base.B2i32(-1 < d), 1, 0, c+12+k, 20-k)
	a = m.M
	m.G0 = c + 32
	q = Y
a:
	m.G0 = b + 16
	return q
c:
	ae = *(*int64)(unsafe.Add(a, uint32(g)))
	o = 0
	v = ae
i:
	N = 15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&N)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+o+N))) = uint8(ab)
	p = o + -1
	R = int64(uint64(v) >> 4)
	if R != 0 {
		o = p
		v = R
		goto i
	}
	ac = Fn109(m, l1, 1, 1074381, 2, b+p+16, 0-p)
	a = m.M
	q = ac
	goto a
b:
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	l = 0
	u = ad
j:
	L = 15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&L)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+l+L))) = uint8(Z)
	n = l + -1
	Q = int64(uint64(u) >> 4)
	if Q != 0 {
		l = n
		u = Q
		goto j
	}
	aa = Fn109(m, l1, 1, 1074381, 2, b+n+16, 0-n)
	a = m.M
	q = aa
	goto a
}
func Fn937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, g, v, S, c, h, w, x, y, z, A, B, C, T, U int32
	var D, i, E, F, G, H, I, V, j, J, W, k, K, X, l, L int32
	var Y, n, Z, o, N, aa, p, ab, q int32
	var d, e, O, r, f, s, ac, t, P, ad, u, Q int64
	R = m.G0
	b = R - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	S = m.G0
	c = S - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(d) < 1000 {
		i = 20
		f = d
		goto d
	}
	h = 20
	e = d
e:
	w = c + 12 + h
	x = -4
	O = 10000
	r = base.I64_div_u_s(e, O)
	y = base.I32_wrap_i64(e - r*O)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(U)
	D = h + x
	if 9999999 < uint64(e) {
		h = D
		e = r
		goto e
	}
	i = D
	f = r
d:
	if uint64(f) <= 9 {
		j = i
		s = f
		goto f
	}
	E = i + -2
	F = base.I32_wrap_i64(f)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	V = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+E))) = uint16(V)
	j = E
	s = base.I64_extend_i32_u(I)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		k = j
		goto h
	}
g:
	J = j + -1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+J))) = uint8(W)
	k = J
h:
	K = 1
	X = Fn109(m, l1, K, K, 0, c+12+k, 20-k)
	a = m.M
	m.G0 = c + 32
	q = X
a:
	m.G0 = b + 16
	return q
c:
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	o = 0
	u = ad
i:
	N = 15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&N)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+o+N))) = uint8(aa)
	p = o + -1
	Q = int64(uint64(u) >> 4)
	if Q != 0 {
		o = p
		u = Q
		goto i
	}
	ab = Fn109(m, l1, 1, 1074381, 2, b+p+16, 0-p)
	a = m.M
	q = ab
	goto a
b:
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	l = 0
	t = ac
j:
	L = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&L)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+l+L))) = uint8(Y)
	n = l + -1
	P = int64(uint64(t) >> 4)
	if P != 0 {
		l = n
		t = P
		goto j
	}
	Z = Fn109(m, l1, 1, 1074381, 2, b+n+16, 0-n)
	a = m.M
	q = Z
	goto a
}
func Fn941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, f, n, o, p, q, r, g, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 1084878, 20)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = Fn102(m, b+f, 1084510, 2, e, 1098768)
	a = m.M
	g = 4
	s = Fn102(m, r, 1084512, g, b+g, 1082816)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1068996, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 1069373, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, e, f, r, s, t, g, h, i int32
	var c, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 1097499, 10)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	f = 1097512
	r = Fn102(m, b+8, 1084556, 4, e, f)
	a = m.M
	s = Fn102(m, r, 1084560, 7, e+12, f)
	a = m.M
	t = Fn102(m, s, 1097544, 5, e+24, 1097528)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 1068996, 1)
				a = m.M
				d = C
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 1069373, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 1084641, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn102(m, b+8, 1084510, 2, b+4, 1082832)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 1068996, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 1069373, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, v, S, c, g, w, x, y, z, A, B, C, T, U, D int32
	var h, E, F, G, H, I, V, i, J, W, j, X, k, K, Y, l int32
	var Z, n, L, aa, o, ab, p int32
	var d, N, q, e, O, r, f, s, ac, t, P, ad, u, Q int64
	R = m.G0
	b = R - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	S = m.G0
	c = S - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	N = d >> 63
	q = d ^ N - N
	if uint64(q) < 1000 {
		h = 20
		f = q
		goto d
	}
	g = 20
	e = q
e:
	w = c + 12 + g
	x = -4
	O = 10000
	r = base.I64_div_u_s(e, O)
	y = base.I32_wrap_i64(e - r*O)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(U)
	D = g + x
	if 9999999 < uint64(e) {
		g = D
		e = r
		goto e
	}
	h = D
	f = r
d:
	if uint64(f) <= 9 {
		i = h
		s = f
		goto f
	}
	E = h + -2
	F = base.I32_wrap_i64(f)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	V = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+E))) = uint16(V)
	i = E
	s = base.I64_extend_i32_u(I)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		j = i
		goto h
	}
g:
	J = i + -1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+J))) = uint8(W)
	j = J
h:
	X = Fn109(m, l1, base.B2i32(-1 < d), 1, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = X
a:
	m.G0 = b + 16
	return p
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = 0
	u = ad
i:
	L = 15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&L)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+n+L))) = uint8(aa)
	o = n + -1
	Q = int64(uint64(u) >> 4)
	if Q != 0 {
		n = o
		u = Q
		goto i
	}
	ab = Fn109(m, l1, 1, 1074381, 2, b+o+16, 0-o)
	a = m.M
	p = ab
	goto a
b:
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = 0
	t = ac
j:
	K = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&K)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+k+K))) = uint8(Y)
	l = k + -1
	P = int64(uint64(t) >> 4)
	if P != 0 {
		k = l
		t = P
		goto j
	}
	Z = Fn109(m, l1, 1, 1074381, 2, b+l+16, 0-l)
	a = m.M
	p = Z
	goto a
}
func Fn974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, u, R, c, g, v, w, x, y, z, A, B, S, T, C int32
	var h, D, E, F, G, H, U, i, I, V, j, J, W, k, K, X int32
	var l, Y, n, L, Z, o, aa, p int32
	var d, e, N, q, f, r, ab, s, O, ac, t, P int64
	Q = m.G0
	b = Q - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(d) < 1000 {
		h = 20
		f = d
		goto d
	}
	g = 20
	e = d
e:
	v = c + 12 + g
	w = -4
	N = 10000
	q = base.I64_div_u_s(e, N)
	x = base.I32_wrap_i64(e - q*N)
	y = 65535
	z = 100
	A = base.I32_div_u_s(x&y, z)
	B = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(B)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((x-A*z)&y<<(uint(B)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(T)
	C = g + w
	if 9999999 < uint64(e) {
		g = C
		e = q
		goto e
	}
	h = C
	f = q
d:
	if uint64(f) <= 9 {
		i = h
		r = f
		goto f
	}
	D = h + -2
	E = base.I32_wrap_i64(f)
	F = 65535
	G = 100
	H = base.I32_div_u_s(E&F, G)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((E-H*G)&F<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+D))) = uint16(U)
	i = D
	r = base.I64_extend_i32_u(H)
f:
	if d == 0 {
		goto g
	}
	if r == 0 {
		j = i
		goto h
	}
g:
	I = i + -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+I))) = uint8(V)
	j = I
h:
	J = 1
	W = Fn109(m, l1, J, J, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = W
a:
	m.G0 = b + 16
	return p
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = 0
	t = ac
i:
	L = 15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&L)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+n+L))) = uint8(Z)
	o = n + -1
	P = int64(uint64(t) >> 4)
	if P != 0 {
		n = o
		t = P
		goto i
	}
	aa = Fn109(m, l1, 1, 1074381, 2, b+o+16, 0-o)
	a = m.M
	p = aa
	goto a
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = 0
	s = ab
j:
	K = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&K)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+k+K))) = uint8(X)
	l = k + -1
	O = int64(uint64(s) >> 4)
	if O != 0 {
		k = l
		s = O
		goto j
	}
	Y = Fn109(m, l1, 1, 1074381, 2, b+l+16, 0-l)
	a = m.M
	p = Y
	goto a
}
func Fn975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn27(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn433(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, C, b, h, i, l, f, j, n, u, c, D, E, v, s, F int32
	var k, o, w, G, H, d, I, p, J, q, g, x, y, z, e, A int32
	var B, r int32
	var K, L, N, O, P, Q, R, S, T, U, V int64
	t = 0
	C = m.G0
	b = C - 64
	m.G0 = b
	h = l2 << 6
	if 67108863 < uint32(l2) {
		l = t
		goto a
	}
	if 2147483640 < uint32(h) {
		l = t
		goto a
	}
	if h != 0 {
		goto f
	}
	r = 8
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.G0 = b + 64
	return
g:
	if l2 == 0 {
		r = i
		goto b
	}
	f = b + 8
	j = l1
	n = 0
	u = l2
h:
	if h == n {
		r = i
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(j)))
	c = j + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch D&3 + -1 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = L
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn279(m, b+24, j+24)
	a = m.M
	e = i + n
	O = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	A = 64
	B = u + -1
	if B != 0 {
		j = j + A
		n = n + A
		u = B
		goto h
	}
	r = i
	goto b
a:
	if l == 0 {
		goto k
	}
	Fn34(m, l, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = Fn1865(m, h)
	a = m.M
	if i != 0 {
		goto g
	}
	l = 8
	goto a
k:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	goto d
c:
	g = Fn1864(m, 16)
	a = m.M
	if g != 0 {
		goto l
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn27(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = N
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	s = v ^ 3
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = F
n:
	if 4294967293 < uint32(k) {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if o == k {
		goto p
	}
	w = o
q:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = w
	if o != k {
		k = o
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = v
	y = H
	z = G
	goto e
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto r
	}
	q = 1
	goto c
p:
	w = k + 1
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Fn1864(m, d)
	a = m.M
	if p == 0 {
		goto m
	}
	if d == 0 {
		q = p
		goto c
	}
	base.MemoryCopy(m, p, I, d)
	q = p
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	x = g | 3
	y = q
	z = d
	goto e
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, i, j, k, f, w, l, n, x, y, o, z, p int32
	var q int32
	var c, A, g, r, d, h, e, s int64
	t = m.G0
	b = t - 16
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = c
	s = A
d:
	if uint64(s) <= uint64(e) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = e + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 0 {
		goto e
	}
	o = x
f:
	z = Fn249(m, o, e)
	a = m.M
	p = z
	q = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 16
	return
a:
	p = l1
	q = 0
	goto g
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v != 0 {
		goto h
	}
	i = u
i:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(c) < uint64(g) {
		goto j
	}
	r = c
k:
	j = l2
	d = c
l:
	if r == d {
		goto a
	}
	h = d + 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = h
	k = Fn249(m, i, d)
	a = m.M
	if k&7 != 0 {
		goto b
	}
	f = k + -8
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	l = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l != 0 {
		goto b
	}
	Fn244(m, b+12)
	a = m.M
b:
	n = j + -1
	if n != 0 {
		j = n
		d = h
		goto l
	}
	e = h
	s = g
	goto d
h:
	i = l1 + 16
	goto i
j:
	r = g
	goto k
e:
	o = l1 + 16
	goto f
}
func Fn1041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, e, f, l, g, h, n, o, p, d, q, i, r, j int32
	var s int32
	var t int64
	c = l1
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c)
		d = 1
	} else {
		e = c&63 | -128
		f = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			g = int32(uint32(c) >> 12)
			h = f&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(h)
				o = g&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(o)
				p = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(h)
				n = g | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(n)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(e)
			l = f | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(l)
			d = 2
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1736(m, b+8, q, b+4, d)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i == 255 {
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if r != 3 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			s = *(*int32)(unsafe.Add(a, uint32(j)+12))
			m.T0[s].(func(*base.Module, int32))(m, j)
			a = m.M
		}
		t = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
	}
	m.G0 = b + 16
	return base.B2i32(i != 255)
}
func Fn1048(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, e, z, A, g, h, B, C, D, E, j, n, k, c, o, p int32
	var b, q, r, s, t, F, u, G, d int32
	var v, H, f, l, i, w, x int64
	_ = C
	y = m.G0
	e = y - 16
	m.G0 = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch z {
	default:
	case 1:
		d = l0
		goto a
	case 2:
		goto d
	}
	A = m.G0
	g = A - 16
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	if 2 < uint32(h) {
		goto e
	}
	if h == 2 {
		goto f
	}
	B = Fn1640(m, h)
	a = m.M
	k = B
b:
	c = Fn1864(m, 24)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1127181
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	m.G0 = g + 16
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(p)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if o == p {
		goto h
	}
	switch o {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	Fn1645(m, l0, 346)
	a = m.M
	d = l0
a:
	m.G0 = e + 16
	return d
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = 0
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = h + -8
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 1
	if n < 0 {
		goto k
	}
	k = j
	goto b
f:
	v = *(*int64)(unsafe.Add(a, _consts[22]))
	if v != 0 {
		x = v
		goto m
	}
	H = *(*int64)(unsafe.Add(a, _consts[23]))
	f = H
n:
	if f == -1 {
		goto l
	}
	C = 0
	l = f + 1
	i = *(*int64)(unsafe.Add(a, _consts[23]))
	D = base.B2i32(i == f)
	if i == f {
		goto o
	}
	w = i
p:
	*(*int64)(unsafe.Add(a, _consts[23])) = w
	if D == 0 {
		f = i
		goto n
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = l
	x = l
m:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	E = Fn1641(m, x, g+4)
	a = m.M
	k = E
	goto b
o:
	w = l
	goto p
j:
	Fn1051(m, e+8)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.T0[G].(func(*base.Module, int32))(m, u)
	a = m.M
q:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if b == 0 {
		d = l0
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q + -1
	if q != 1 {
		d = l0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
	if s != 1 {
		goto r
	}
	Fn1648(m, b+8)
	a = m.M
r:
	if b == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + -1
	if t != 1 {
		goto c
	}
	Fn1867(m, b)
	a = m.M
c:
	d = l0
	goto a
}
func Fn1051(m *base.Module, l0 int32) {
	a := m.M
	var t, e, c, g, u, f, j, n, v, d, w, k, o, x, y, z int32
	var A, p, l, q, B, h, C, b int32
	var D, i, r, s int64
	t = m.G0
	e = t - 16
	m.G0 = e
	c = 43
	g = 1100658
b:
	u = m.G0
	f = u - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	j = Fn1785(m, 2, f+8, 1, f+4)
	a = m.M
	if j == 0 {
		goto c
	}
	if j == 76 {
		goto d
	}
	n = j
e:
	*(*int32)(unsafe.Add(a, _consts[25])) = n
	d = -1
f:
	m.G0 = f + 16
	if d != -1 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if w == 1126152 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
h:
	k = 0
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z != 0 {
		l = c
		q = g
		goto a
	}
	p = e + 8
i:
	D = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
j:
	m.G0 = e + 16
	return
k:
	h = 1108172
	C = m.G0
	b = C - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto l
	}
	if uint32(c) < uint32(c) {
		goto m
	}
	i = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto j
a:
	if l != 0 {
		c = l
		g = q
		goto b
	}
	goto o
p:
	if uint32(c) < uint32(d) {
		goto k
	}
	l = c - d
	q = g + d
	goto a
g:
	A = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto p
	}
	p = 1108164
	goto i
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = v
	goto f
d:
	n = 8
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	s = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	r = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, h, o, i, A, c, p, B, q, r, j, C, D int32
	var E, F, G, H, k, s, l, I, d, t, J, u, v, n, K, L int32
	var N, O, P, g, Q, w, R, S, e, T, U, f, V int32
	var W, X, Y int64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(x)
	if z != 1 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == -1 {
		g = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != o {
		goto c
	}
	A = m.G0
	c = A - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = p << 1
	r = 8
	if uint32(r) < uint32(q) {
		goto f
	}
	j = r
g:
	Fn28(m, c+4, p, B, j)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, D, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return
i:
	X = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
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
a:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	goto b
e:
	Fn1053(m, b+24, l1+12)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch H + -254 {
	case 0:
		goto k
	case 1:
		goto m
	default:
		goto i
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(G+i))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i + 1
	g = h
	goto a
f:
	j = q
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	m.G0 = c + 16
	goto c
m:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == -1 {
		g = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != s {
		goto d
	}
	I = m.G0
	d = I - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = t << 1
	v = 8
	if uint32(v) < uint32(u) {
		goto n
	}
	n = v
o:
	Fn28(m, d+4, t, J, n)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 1 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(P+l))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l + 1
	g = k
	goto a
n:
	n = u
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	m.G0 = d + 16
	goto d
q:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	W = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	goto q
r:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto r
}
func Fn1061(m *base.Module, l0 int32) {
	a := m.M
	var p, y, z, A, B, b, q, C, D, E, F, k, G, aw, ax, ay int32
	var az, H, I, J, K, r, L, aA, f, e, s, N, O, P, Q, l int32
	var R, aB, aC, aD, aE, S, T, U, V, t, W, aF, g, X, aG, aH int32
	var aI, aJ, d, u, Y, Z, aa, ab, n, ac, aK, aL, aM, aN, ad, ae int32
	var af, ag, v, ah, aO, h, ai, aj, ak, c, w, al, am, an, ao, o int32
	var ap, aP, aQ, aR, aS, aq, ar, as, at, x, au, aT, i, av, aU, j int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < 0 {
		goto k
	}
	y = 21
l:
	switch y {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto m
	case 14:
		goto n
	case 17, 19:
		goto o
	case 20:
		goto p
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto q
	}
	B = A
	b = z
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < 0 {
		goto s
	}
	C = 21
t:
	switch C {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto u
	case 14:
		goto v
	case 17, 19:
		goto w
	case 20:
		goto x
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto y
	}
	F = E
	k = D
z:
	Fn1061(m, k)
	a = m.M
	Fn1061(m, k+16)
	a = m.M
	G = F + -1
	if G != 0 {
		F = G
		k = k + 32
		goto z
	}
y:
	if q == 0 {
		goto b
	}
	f = D
f:
	Fn1867(m, f)
	a = m.M
b:
	e = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s < 0 {
		goto A
	}
	N = 21
B:
	switch N {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto C
	case 14:
		goto D
	case 17, 19:
		goto E
	case 20:
		goto F
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto G
	}
	Q = P
	l = O
H:
	Fn1061(m, l)
	a = m.M
	Fn1061(m, l+16)
	a = m.M
	R = Q + -1
	if R != 0 {
		Q = R
		l = l + 32
		goto H
	}
G:
	if s == 0 {
		goto c
	}
	g = O
g:
	Fn1867(m, g)
	a = m.M
c:
	X = B + -1
	if X != 0 {
		B = X
		b = b + 32
		goto r
	}
q:
	if p == 0 {
		goto a
	}
	j = z
h:
	Fn1868(m, j)
	a = m.M
a:
	return
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj == 0 {
		goto I
	}
	ak = aj
	c = ai
J:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w < 0 {
		goto K
	}
	al = 21
L:
	switch al {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
	case 12:
		goto M
	case 14:
		goto N
	case 17, 19:
		goto O
	case 20:
		goto P
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an == 0 {
		goto Q
	}
	ao = an
	o = am
R:
	Fn1061(m, o)
	a = m.M
	Fn1061(m, o+16)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		o = o + 32
		goto R
	}
Q:
	if w == 0 {
		goto d
	}
	i = am
i:
	Fn1867(m, i)
	a = m.M
d:
	av = ak + -1
	if av != 0 {
		ak = av
		c = c + 16
		goto J
	}
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aU == 0 {
		goto a
	}
	j = ai
	goto h
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u < 0 {
		goto S
	}
	Y = 21
T:
	switch Y {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto U
	case 14:
		goto V
	case 17, 19:
		goto W
	case 20:
		goto X
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa == 0 {
		goto Y
	}
	ab = aa
	n = Z
Z:
	Fn1061(m, n)
	a = m.M
	Fn1061(m, n+16)
	a = m.M
	ac = ab + -1
	if ac != 0 {
		ab = ac
		n = n + 32
		goto Z
	}
Y:
	if u == 0 {
		goto e
	}
	h = Z
j:
	Fn1867(m, h)
	a = m.M
e:
	j = d
	goto h
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = aJ
	goto h
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = aH
	goto h
k:
	y = p ^ -2147483648
	goto l
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J == 0 {
		goto aa
	}
	K = J
	r = I
ab:
	Fn1061(m, r)
	a = m.M
	L = K + -1
	if L != 0 {
		K = L
		r = r + 16
		goto ab
	}
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA == 0 {
		goto b
	}
	f = I
	goto f
w:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1061(m, H)
	a = m.M
	f = H
	goto f
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = az
	goto f
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = ax
	goto f
s:
	C = q ^ -2147483648
	goto t
F:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U == 0 {
		goto ac
	}
	V = U
	t = T
ad:
	Fn1061(m, t)
	a = m.M
	W = V + -1
	if W != 0 {
		V = W
		t = t + 16
		goto ad
	}
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF == 0 {
		goto c
	}
	g = T
	goto g
E:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1061(m, S)
	a = m.M
	g = S
	goto g
D:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = aE
	goto g
C:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = aC
	goto g
A:
	N = s ^ -2147483648
	goto B
X:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af == 0 {
		goto ae
	}
	ag = af
	v = ae
af:
	Fn1061(m, v)
	a = m.M
	ah = ag + -1
	if ah != 0 {
		ag = ah
		v = v + 16
		goto af
	}
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == 0 {
		goto e
	}
	h = ae
	goto j
W:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1061(m, ad)
	a = m.M
	h = ad
	goto j
V:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = aN
	goto j
U:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = aL
	goto j
S:
	Y = u ^ -2147483648
	goto T
P:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		goto ag
	}
	at = as
	x = ar
ah:
	Fn1061(m, x)
	a = m.M
	au = at + -1
	if au != 0 {
		at = au
		x = x + 16
		goto ah
	}
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aT == 0 {
		goto d
	}
	i = ar
	goto i
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, aq)
	a = m.M
	i = aq
	goto i
N:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aS
	goto i
M:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aQ
	goto i
K:
	al = w ^ -2147483648
	goto L
}
func Fn1078(m *base.Module, l0 int32) {
	a := m.M
	var o, d, f, g, h, b, p, i, q, c, j, r, s, k, e, t int32
	var l, n, u int32
	o = m.G0
	d = o - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
	} else {
		h = g
		b = f
		for {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			i = 3
			if p&i != i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
				q = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
				c = q ^ 3
				j = *(*int32)(unsafe.Add(a, uint32(c)+12))
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -1
				if j != 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if r == 0 {
					} else {
						s = *(*int32)(unsafe.Add(a, uint32(c+4)))
						Fn1868(m, s)
						a = m.M
					}
					Fn1868(m, c)
					a = m.M
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if k&7 != 0 {
			} else {
				e = k + -8
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
				t = *(*int32)(unsafe.Add(a, uint32(e)))
				l = t + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = l
				if l != 0 {
				} else {
					Fn244(m, d+12)
					a = m.M
				}
			}
			n = h + -1
			if n != 0 {
				h = n
				b = b + 16
				continue
			}
			break
			break
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
	} else {
		Fn1868(m, f)
		a = m.M
	}
	m.G0 = d + 16
	return
}
func Fn1092(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, d, k, y, l, n, o, e, p, z, q, A, r, s int32
	var t, b, u, B, v, f, C, c, w, D, E, x, F int32
	var g int64
	Fn1077(m, l0)
	a = m.M
	Fn1077(m, l0+40)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if i == 0 {
		goto b
	}
	j = i
	d = h
c:
	Fn1077(m, d)
	a = m.M
	k = j + -1
	if k != 0 {
		j = k
		d = d + 40
		goto c
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if y != 0 {
		Fn1868(m, h)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if n == 0 {
		goto d
	}
	o = n
	e = l
e:
	Fn1077(m, e)
	a = m.M
	p = o + -1
	if p != 0 {
		o = p
		e = e + 40
		goto e
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if z != 0 {
		Fn1868(m, l)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if q != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		Fn1868(m, A+(q^-1)<<2&-8)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if s == 0 {
		goto f
	}
	t = s
	b = r
g:
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if g == -1 {
		goto h
	}
	if 1 < uint64(g) {
		goto i
	}
	u = 0
j:
	switch u {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 4:
		goto n
	}
a:
	x = t + -1
	if x != 0 {
		t = x
		b = b + 136
		goto g
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if F != 0 {
		Fn1868(m, r)
		a = m.M
	}
	return
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	v = 3
	if B&v != v {
		goto a
	}
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16843009
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = 72340172838076673
	c = C ^ 3
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + -1
	if w != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn1867(m, E)
	a = m.M
o:
	Fn1867(m, c)
	a = m.M
	goto a
n:
	Fn1101(m, b+8)
	a = m.M
	goto a
m:
	Fn1104(m, b+8)
	a = m.M
	goto a
l:
	Fn1101(m, b+8)
	a = m.M
	goto a
k:
	Fn1105(m, b)
	a = m.M
	goto a
i:
	u = base.I32_wrap_i64(g) + -1
	goto j
}
func Fn1101(m *base.Module, l0 int32) {
	a := m.M
	var y, i, h, z, c, j, A, B, C, D, k, l, n, f, g, E int32
	var o, F, d, p, G, H, q, I, r, s, t, b, u, J, v, K int32
	var e, w, L, N, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	i = 3
	if y&i != i {
	} else {
		h = l0 + 44
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
		c = z ^ 3
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -1
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(c)))
			if A == 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, B)
				a = m.M
			}
			Fn1868(m, c)
			a = m.M
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == -1 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		if D != 1 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if l == 0 {
			} else {
				n = l
				f = k + 24
				for {
					g = f + -16
					E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					o = 3
					if E&o != o {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
						F = *(*int32)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
						d = F ^ 3
						p = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + -1
						if p != 0 {
						} else {
							G = *(*int32)(unsafe.Add(a, uint32(d)))
							if G == 0 {
							} else {
								H = *(*int32)(unsafe.Add(a, uint32(d+4)))
								Fn1867(m, H)
								a = m.M
							}
							Fn1867(m, d)
							a = m.M
						}
					}
					Fn1077(m, f)
					a = m.M
					q = n + -1
					if q != 0 {
						n = q
						f = f + 64
						continue
					}
					break
					break
				}
			}
			I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if I == 0 {
			} else {
				Fn1867(m, k)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == -1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if t == 0 {
		} else {
			b = s
			u = t
			for {
				J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				v = 3
				if J&v != v {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
					K = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
					e = K ^ 3
					w = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = w + -1
					if w != 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(e)))
						if L == 0 {
						} else {
							N = *(*int32)(unsafe.Add(a, uint32(e+4)))
							Fn1868(m, N)
							a = m.M
						}
						Fn1868(m, e)
						a = m.M
					}
				}
				x = u + -1
				if x != 0 {
					b = b + 12
					u = x
					continue
				}
				break
				break
			}
		}
		if r == 0 {
		} else {
			Fn1868(m, s)
			a = m.M
		}
	}
	return
}
func Fn1104(m *base.Module, l0 int32) {
	a := m.M
	var y, i, h, z, c, j, A, B, C, D, k, l, n, f, g, E int32
	var o, F, d, p, G, H, q, I, r, s, t, b, u, J, v, K int32
	var e, w, L, N, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	i = 3
	if y&i != i {
	} else {
		h = l0 + 84
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
		c = z ^ 3
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -1
		if j != 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(c)))
			if A == 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(c+4)))
				Fn1868(m, B)
				a = m.M
			}
			Fn1868(m, c)
			a = m.M
		}
	}
	Fn1077(m, l0+24)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == -1 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		if D != 1 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if l == 0 {
			} else {
				n = l
				f = k + 24
				for {
					g = f + -16
					E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					o = 3
					if E&o != o {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
						F = *(*int32)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
						d = F ^ 3
						p = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + -1
						if p != 0 {
						} else {
							G = *(*int32)(unsafe.Add(a, uint32(d)))
							if G == 0 {
							} else {
								H = *(*int32)(unsafe.Add(a, uint32(d+4)))
								Fn1867(m, H)
								a = m.M
							}
							Fn1867(m, d)
							a = m.M
						}
					}
					Fn1077(m, f)
					a = m.M
					q = n + -1
					if q != 0 {
						n = q
						f = f + 64
						continue
					}
					break
					break
				}
			}
			I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if I == 0 {
			} else {
				Fn1867(m, k)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == -1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		if t == 0 {
		} else {
			b = s
			u = t
			for {
				J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				v = 3
				if J&v != v {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
					K = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
					e = K ^ 3
					w = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = w + -1
					if w != 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(e)))
						if L == 0 {
						} else {
							N = *(*int32)(unsafe.Add(a, uint32(e+4)))
							Fn1868(m, N)
							a = m.M
						}
						Fn1868(m, e)
						a = m.M
					}
				}
				x = u + -1
				if x != 0 {
					b = b + 12
					u = x
					continue
				}
				break
				break
			}
		}
		if r == 0 {
		} else {
			Fn1868(m, s)
			a = m.M
		}
	}
	return
}
func Fn1130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, s, d, k, l, t, u, e, f, g, h, v, n, w, x, b int32
	var y, o, z, A, B, C, D, E, i, p, q, r, F, c, G int32
	j = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == l {
		p = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = k
	f = u
c:
	g = 8
	h = e + g
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, d+g, v+(w+-1)&-8+g, t)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&1 != 0 {
		goto d
	}
	if b&7 != 2 {
		goto e
	}
	if 7 < uint32(b) {
		goto a
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + o
	q = o
	r = f
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = d + 16
	return
e:
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1095548
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = j
	r = p
	goto f
g:
	p = i
	goto b
a:
	i = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	if h != l {
		e = h
		f = i
		goto c
	}
	goto g
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn1868(m, A)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn1868(m, C)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, E)
		a = m.M
	}
	Fn1868(m, b)
	a = m.M
	goto a
	goto a
}
func Fn1143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, n, c, d, h, b, i, j, k, u, o, l, e, g, v, p int32
	var q, f, r, s int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	t = m.G0
	n = 32
	c = t - n
	m.G0 = c
	h = l0
	i = l0 + n
	k = 0
	d = h
	b = i
	j = k
b:
	u = Fn1142(m, b, d)
	a = m.M
	o = 255
	if u&o != o {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	if d == l0 {
		f = l0
		goto a
	}
	l = j
d:
	e = l0 + l
	g = e + -32
	v = Fn1142(m, c, g)
	a = m.M
	p = 255
	if v&p != p {
		f = e
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = H
	q = l + -32
	if q != 0 {
		l = q
		goto d
	}
	f = l0
a:
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = L
c:
	r = 32
	s = b + r
	if s != l0+l1<<5 {
		h = b
		i = s
		k = j + r
		d = h
		b = i
		j = k
		goto b
	}
	m.G0 = c + 32
	return
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, i, v, b, w, d, I, j, x, y, z, J, k, f, l int32
	var n, A, K, B, e, L, o, C, D, E, N, p, g, q, O, P int32
	var h, r, F, s, t, u int32
	var G int64
	H = m.G0
	c = H - 16
	m.G0 = c
	i = 1
	v = 4
	G = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == 0 {
		goto i
	}
	s = 0
	t = i
	u = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(G)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		s = 0
		t = i
		u = v
		goto e
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = 4
	if uint32(w) < uint32(l4) {
		goto l
	}
	d = w
m:
	if d != 16 {
		goto n
	}
	I = Fn1865(m, b)
	a = m.M
	k = I
o:
	if k != 0 {
		goto p
	}
	l = 48
f:
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	A = l5 * l1
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, n, l2, A)
q:
	Fn1868(m, l2)
	a = m.M
	r = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	F = 0
r:
	s = b
	t = F
	u = 8
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	F = i
	goto r
d:
	if h != 0 {
		r = h
		goto g
	}
	goto a
j:
	if b != 0 {
		goto s
	}
	r = l4
	goto g
k:
	K = Fn1870(m, l2, b)
	a = m.M
	h = K
	goto d
l:
	d = l4
	goto m
b:
	l = f
	goto f
n:
	j = 28
	if d&3 != 0 {
		f = j
		goto b
	}
	x = int32(uint32(d) >> 2)
	if x == 0 {
		f = j
		goto b
	}
	if 1 < uint32(base.I32_popcnt(x)) {
		f = j
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		l = 48
		goto f
	}
	y = 16
	if uint32(y) < uint32(d) {
		goto t
	}
	z = y
u:
	J = Fn1873(m, z, b)
	a = m.M
	k = J
	goto o
t:
	z = d
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	f = 0
	goto b
s:
	if uint32(l4) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = 4
	if uint32(B) < uint32(l4) {
		goto w
	}
	e = B
x:
	if e != 16 {
		goto y
	}
	L = Fn1865(m, b)
	a = m.M
	p = L
z:
	if p != 0 {
		goto A
	}
	q = 48
h:
	if q != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
	goto d
v:
	P = Fn1865(m, b)
	a = m.M
	h = P
	goto d
w:
	e = l4
	goto x
c:
	q = g
	goto h
y:
	o = 28
	if e&3 != 0 {
		g = o
		goto c
	}
	C = int32(uint32(e) >> 2)
	if C == 0 {
		g = o
		goto c
	}
	if 1 < uint32(base.I32_popcnt(C)) {
		g = o
		goto c
	}
	if !(uint32(b) <= uint32(-64-e)) {
		q = 48
		goto h
	}
	D = 16
	if uint32(D) < uint32(e) {
		goto B
	}
	E = D
C:
	N = Fn1873(m, E, b)
	a = m.M
	p = N
	goto z
B:
	E = e
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	g = 0
	goto c
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, b, k, c, l, n, g, o, p, q, d, r, i, s, h, t int32
	var u, v, e, w, f int32
	var x, y, z, A int64
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l == 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(n-g) < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 44
	*(*uint8)(unsafe.Add(a, uint32(o+g))) = uint8(p)
b:
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(r)
	i = Fn1151(m, c, l1, l2)
	a = m.M
	if i != 0 {
		f = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(s-h) < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 58
	*(*uint8)(unsafe.Add(a, uint32(t+h))) = uint8(u)
f:
	w = Fn1151(m, c, l3, l4)
	a = m.M
	f = w
a:
	m.G0 = b + 16
	return f
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1150(m, b, c, 1105101, 1)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q == 255 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b+8)))
	d = Fn1864(m, 20)
	a = m.M
	if d != 0 {
		goto g
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = d
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto h
e:
	Fn1150(m, b, c, 1105116, 1)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v == 255 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b+8)))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto i
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = e
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto j
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, F, k, G, H, e, I, c, J, K, t, L, u, N, v int32
	var O, P, g, Q, w, R, f, S, d, T, U, x, V, y, W, z int32
	var X, Y, h, Z, l int32
	var A, aa, i, p, n, B, q, ab, ac, ad, C, ae, j, r, o, D int64
	var s, af, ag, ah int64
	_, _ = J, T
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	H = m.G0
	e = H - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	A = *(*int64)(unsafe.Add(a, _consts[22]))
	if A != 0 {
		q = A
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, _consts[23]))
	i = aa
e:
	if i == -1 {
		goto f
	}
	J = 0
	p = i + 1
	n = *(*int64)(unsafe.Add(a, _consts[23]))
	K = base.B2i32(n == i)
	if n == i {
		goto g
	}
	B = n
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = B
	if K == 0 {
		i = n
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = p
	q = p
d:
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	if q == ab {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = q
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	Fn1703(m, b, e+8, 1105101, 1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = N + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v != 0 {
		goto l
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = e + 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P == 255 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return l
b:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Q)
	w = Fn1159(m, k, l1, l2)
	a = m.M
	if w != 0 {
		l = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	R = m.G0
	f = R - 16
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	C = *(*int64)(unsafe.Add(a, _consts[22]))
	if C != 0 {
		s = C
		goto n
	}
	ae = *(*int64)(unsafe.Add(a, _consts[23]))
	j = ae
o:
	if j == -1 {
		goto p
	}
	T = 0
	r = j + 1
	o = *(*int64)(unsafe.Add(a, _consts[23]))
	U = base.B2i32(o == j)
	if o == j {
		goto q
	}
	D = o
r:
	*(*int64)(unsafe.Add(a, _consts[23])) = D
	if U == 0 {
		j = o
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = r
	s = r
n:
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	if s == af {
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(x)
	if x != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = s
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b, f+8, 1105116, 1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = W + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z != 0 {
		goto v
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
v:
	m.G0 = f + 16
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y == 255 {
		goto w
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, e+15, 1063164, 1126710, 65, 1126744)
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
	B = p
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	goto k
z:
	l = g
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = r
	goto r
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	goto u
w:
	Z = Fn1159(m, k, l3, l4)
	a = m.M
	l = Z
	goto a
B:
	l = h
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto B
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h int32
	var i, j, k, l, n, o int64
	switch l2 + -2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 7:
		goto f
	case 8:
		goto g
	case 10:
		goto h
	}
b:
	b = 7
a:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if f^1953523044|(g^104) != 0 {
		goto b
	}
	b = 6
	goto a
g:
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	o = int64(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(n^7161128523421016430|(o^29541) == 0) == 0 {
		goto b
	}
	b = 5
	goto a
h:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(k^7234316411285302633|(l^1836020294) == 0) == 0 {
		goto b
	}
	b = 4
	goto a
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 1919973477 {
		goto b
	}
	b = 3
	goto a
f:
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(i^7307484473361266033|(j^114) == 0) == 0 {
		goto b
	}
	b = 2
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 1701667182 {
		goto i
	}
	b = 1
	goto a
c:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if c != 25705 {
		goto b
	}
	b = 0
	goto a
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l2
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	j = 16
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105052
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 32
	return
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105200
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn1205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105216
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn1210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105184
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	m.G0 = b + 32
	return
}
func Fn1217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l2
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	j = 16
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 32
	return
}
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, d, l, n, o, p, q, r, e, s, t, u int32
	var v, w, x, y, z, f, b, A, B, C, D int32
	var g int64
	switch l2 + -3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
b:
	z = m.G0
	f = 32
	b = z - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1102524
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	A = Fn1273(m, 1049341, b+16)
	a = m.M
	m.G0 = b + f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	return
a:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	return
f:
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
	goto a
g:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (x^25964|(y^116))&65535 == 0 {
		goto f
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if u^1651335532|(v^24932) != 0 {
		goto b
	}
	w = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	goto a
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	d = l1 + 2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if (k^28265|(l^116))&65535 != 0 {
		goto h
	}
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 1701667182 {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 1819242338 {
		goto b
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(j)
	goto a
h:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if (o^29811|(p^114))&65535 == 0 {
		q = 3
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = l1 + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (r^28769|(s^112))&65535 != 0 {
		goto g
	}
	t = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto a
}
func Fn1249(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, u, v, w, x, y, h, g, k, z, i, A, c, l, B int32
	var n, o, j, C, D, E, F, G, p, q, H, I, d, J, r, s int32
	var K, L, e, N, f int32
	var O, P int64
	t = m.G0
	b = t - 32
	m.G0 = b
	Fn1147(m, b+12, l0)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if u != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = v
a:
	m.G0 = b + 32
	return f
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if w != 1 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if x != 58 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(h)
	if y != 1 {
		f = h
		goto a
	}
	g = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == -1 {
		f = h
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != k {
		goto b
	}
	A = m.G0
	c = A - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = l << 1
	o = 8
	if uint32(o) < uint32(n) {
		goto f
	}
	j = o
g:
	Fn28(m, c+4, l, B, j)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, D, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	r = 20
	s = b + r
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = Fn1864(m, r)
	a = m.M
	if e != 0 {
		goto i
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6
	p = 20
	q = b + p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = Fn1864(m, p)
	a = m.M
	if d != 0 {
		goto j
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(G+i))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 1
	f = h
	goto a
f:
	j = n
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	m.G0 = c + 16
	goto b
k:
	f = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	O = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	goto k
l:
	f = e
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	N = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	P = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	goto l
}
func Fn1252(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, n, o, B, C, e, D, E, i, h, p int32
	var F, j, G, c, q, H, r, s, k, I, J, K, L, N, t, u int32
	var O, P, f, Q, v, w, R, S, g, T, d int32
	var U, V, W int64
	x = m.G0
	b = x - 32
	m.G0 = b
	Fn1147(m, b+12, l0)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if y != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = z
a:
	m.G0 = b + 32
	return d
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if A != 1 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if l == 125 {
		goto e
	}
	if l == 44 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22
	n = 20
	o = b + n
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = Fn1864(m, n)
	a = m.M
	if e != 0 {
		goto g
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	v = 20
	w = b + v
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = Fn1864(m, v)
	a = m.M
	if g != 0 {
		goto h
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21
	t = 20
	u = b + t
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = Fn1864(m, t)
	a = m.M
	if f != 0 {
		goto i
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(i)
	if E != 1 {
		d = i
		goto a
	}
	h = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == -1 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != p {
		goto b
	}
	G = m.G0
	c = G - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = q << 1
	s = 8
	if uint32(s) < uint32(r) {
		goto j
	}
	k = s
k:
	Fn28(m, c+4, q, H, k)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 1 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27(m, J, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	U = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	goto m
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(N+j))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 1
	d = i
	goto a
j:
	k = r
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	m.G0 = c + 16
	goto b
n:
	d = f
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	V = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	goto n
o:
	d = g
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	W = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(g))) = W
	goto o
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, S, j, T, U, f, V, c, W, X, A, Y, B, Z, C int32
	var aa, ab, k, ac, D, ad, g, ae, d, af, ag, E, ah, F, ai, G int32
	var aj, ak, l, al, am, an, ao, ap, h, aq, e, ar, as, H, at, I int32
	var au, J, av, aw, n, i int32
	var K, ax, o, u, r, L, v, ay, az, aA, N, aB, p, w, s, O int64
	var x, aC, aD, aE, P, aF, q, y, t, Q, z, aG, aH, aI int64
	_, _, _ = W, af, ar
	R = m.G0
	b = R - 16
	m.G0 = b
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if T == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	K = *(*int64)(unsafe.Add(a, _consts[22]))
	if K != 0 {
		v = K
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, _consts[23]))
	o = ax
e:
	if o == -1 {
		goto f
	}
	W = 0
	u = o + 1
	r = *(*int64)(unsafe.Add(a, _consts[23]))
	X = base.B2i32(r == o)
	if r == o {
		goto g
	}
	L = r
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = L
	if X == 0 {
		o = r
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = u
	v = u
d:
	ay = *(*int64)(unsafe.Add(a, uint32(c)))
	if v == ay {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(A)
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = v
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	Fn1703(m, b, f+8, 1105101, 1)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	if C != 0 {
		goto l
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = f + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b+8)))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return i
b:
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ac)
	D = Fn1159(m, j, l1, l2)
	a = m.M
	if D != 0 {
		i = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ad = m.G0
	g = ad - 16
	m.G0 = g
	ae = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = *(*int64)(unsafe.Add(a, _consts[22]))
	if N != 0 {
		x = N
		goto n
	}
	aB = *(*int64)(unsafe.Add(a, _consts[23]))
	p = aB
o:
	if p == -1 {
		goto p
	}
	af = 0
	w = p + 1
	s = *(*int64)(unsafe.Add(a, _consts[23]))
	ag = base.B2i32(s == p)
	if s == p {
		goto q
	}
	O = s
r:
	*(*int64)(unsafe.Add(a, _consts[23])) = O
	if ag == 0 {
		p = s
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = w
	x = w
n:
	aC = *(*int64)(unsafe.Add(a, uint32(d)))
	if x == aC {
		goto s
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(E)
	if E != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = x
u:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	Fn1703(m, b, g+8, 1105116, 1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	if G != 0 {
		goto v
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
v:
	m.G0 = g + 16
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ak == 255 {
		goto w
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b+8)))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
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
	L = u
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B + 1
	goto k
z:
	i = k
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, g+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = w
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	goto u
w:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al == -1 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ao = Fn1159(m, j, am, an)
	a = m.M
	i = ao
	goto a
C:
	i = l
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto C
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	P = *(*int64)(unsafe.Add(a, _consts[22]))
	if P != 0 {
		z = P
		goto D
	}
	aF = *(*int64)(unsafe.Add(a, _consts[23]))
	q = aF
E:
	if q == -1 {
		goto F
	}
	ar = 0
	y = q + 1
	t = *(*int64)(unsafe.Add(a, _consts[23]))
	as = base.B2i32(t == q)
	if t == q {
		goto G
	}
	Q = t
H:
	*(*int64)(unsafe.Add(a, _consts[23])) = Q
	if as == 0 {
		q = t
		goto E
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = y
	z = y
D:
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	if z == aG {
		goto I
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(H)
	if H != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = z
K:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	Fn1703(m, b, h+8, 1105095, 4)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = au + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	if J != 0 {
		goto L
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
L:
	m.G0 = h + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 255 {
		i = 0
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b+8)))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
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
J:
	Fn1598(m, 0, h+15, 1063164, 1126710, 65, 1126744)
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
	Q = y
	goto H
I:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I == -1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I + 1
	goto K
O:
	i = n
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto O
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var ar, b, as, k, at, au, g, av, d, aw, ax, J, ay, K, az, L int32
	var aA, aB, l, aC, N, aD, h, aE, e, aF, aG, O, aH, P, aI, Q int32
	var aJ, aK, n, aL, c, y, R, S, T, U, V, W, X, aM, aN, Y int32
	var z, Z, aa, ab, ac, ad, aO, A, ae, aP, af, aQ, B, aR, aS, ag int32
	var aT, i, aU, f, aV, aW, ah, aX, ai, aY, aj, aZ, a0, o, j int32
	var ak, a1, p, C, s, al, D, a2, a3, a4, am, a5, q, E, t, an int64
	var F, a6, a7, a8, u, ao, G, v, w, a9, ap, ba, r, H, x, aq int64
	var I, bb, bc, bd int64
	_, _, _ = aw, aF, aV
	ar = m.G0
	b = ar - 16
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if as == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if at == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	ak = *(*int64)(unsafe.Add(a, _consts[22]))
	if ak != 0 {
		D = ak
		goto d
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[23]))
	p = a1
e:
	if p == -1 {
		goto f
	}
	aw = 0
	C = p + 1
	s = *(*int64)(unsafe.Add(a, _consts[23]))
	ax = base.B2i32(s == p)
	if s == p {
		goto g
	}
	al = s
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = al
	if ax == 0 {
		p = s
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = C
	D = C
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	if D == a2 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(J)
	if J != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = D
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	Fn1703(m, b, g+8, 1105101, 1)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = az + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	if L != 0 {
		goto l
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
l:
	m.G0 = g + 16
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aB == 255 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return j
b:
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aC)
	N = Fn1159(m, k, l1, l2)
	a = m.M
	if N != 0 {
		j = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	am = *(*int64)(unsafe.Add(a, _consts[22]))
	if am != 0 {
		F = am
		goto n
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[23]))
	q = a5
o:
	if q == -1 {
		goto p
	}
	aF = 0
	E = q + 1
	t = *(*int64)(unsafe.Add(a, _consts[23]))
	aG = base.B2i32(t == q)
	if t == q {
		goto q
	}
	an = t
r:
	*(*int64)(unsafe.Add(a, _consts[23])) = an
	if aG == 0 {
		q = t
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = E
	F = E
n:
	a6 = *(*int64)(unsafe.Add(a, uint32(e)))
	if F == a6 {
		goto s
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(O)
	if O != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = F
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	Fn1703(m, b, h+8, 1105116, 1)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	if Q != 0 {
		goto v
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
v:
	m.G0 = h + 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aK == 255 {
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
y:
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
	al = C
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	goto k
z:
	j = l
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, h+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	an = E
	goto r
s:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
	goto u
w:
	if l3 != 1 {
		goto B
	}
	aL = m.G0
	c = aL - 64
	m.G0 = c
	if uint64(l4) < 10000 {
		v = l4
		z = 20
		goto C
	}
	u = l4
	y = 20
D:
	R = c + 16 + y
	S = -4
	ao = 10000
	G = base.I64_div_u_s(u, ao)
	T = base.I32_wrap_i64(u - G*ao)
	U = 65535
	V = 100
	W = base.I32_div_u_s(T&U, V)
	X = 1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(X)%32))+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(R+S))) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((T-W*V)&U<<(uint(X)%32))+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(R+-2))) = uint16(aN)
	Y = y + S
	if 99999999 < uint64(u) {
		u = G
		y = Y
		goto D
	}
	v = G
	z = Y
C:
	if uint64(v) <= 99 {
		w = v
		A = z
		goto E
	}
	Z = z + -2
	aa = base.I32_wrap_i64(v)
	ab = 65535
	ac = 100
	ad = base.I32_div_u_s(aa&ab, ac)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ad*ac)&ab<<1)+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+Z))) = uint16(aO)
	w = base.I64_extend_i32_u(ad)
	A = Z
E:
	if uint64(w) < 10 {
		goto F
	}
	ae = A + -2
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)<<1)+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+ae))) = uint16(aP)
	B = ae
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	Fn1734(m, c+8, c+60, c+16+B, 20-B)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aR == 255 {
		ag = 0
		goto H
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9
	aS = Fn1550(m, c+16)
	a = m.M
	ag = aS
H:
	m.G0 = c + 64
	j = ag
	goto a
I:
	j = n
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto I
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	aT = m.G0
	i = aT - 16
	m.G0 = i
	aU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	ap = *(*int64)(unsafe.Add(a, _consts[22]))
	if ap != 0 {
		I = ap
		goto J
	}
	ba = *(*int64)(unsafe.Add(a, _consts[23]))
	r = ba
K:
	if r == -1 {
		goto L
	}
	aV = 0
	H = r + 1
	x = *(*int64)(unsafe.Add(a, _consts[23]))
	aW = base.B2i32(x == r)
	if x == r {
		goto M
	}
	aq = x
N:
	*(*int64)(unsafe.Add(a, _consts[23])) = aq
	if aW == 0 {
		r = x
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = H
	I = H
J:
	bb = *(*int64)(unsafe.Add(a, uint32(f)))
	if I == bb {
		goto O
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(ah)
	if ah != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = I
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	Fn1703(m, b, i+8, 1105095, 4)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aj
	if aj != 0 {
		goto R
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
R:
	m.G0 = i + 16
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 == 255 {
		j = 0
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b+8)))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto S
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	af = A + -1
	aQ = base.I32_wrap_i64(w) | 48
	*(*uint8)(unsafe.Add(a, uint32(c+16+af))) = uint8(aQ)
	B = af
	goto G
T:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1598(m, 0, i+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aq = H
	goto N
O:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai == -1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai + 1
	goto Q
U:
	j = o
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto U
}
func Fn1294(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var ak, b, al, o, am, D, an, f, ao, d, ap, aq, E, ar, F, as int32
	var G, at, au, i, av, H, I, aw, g, ax, e, ay, az, J, aA, K int32
	var aB, L, aC, aD, j, aE, c, u, N, O, P, Q, R, S, T, aF int32
	var aG, U, v, V, W, X, Y, Z, aH, w, aa, aI, ab, aJ, x, aK int32
	var aL, ac, ad, ae, h, aM, k int32
	var af, aN, l, y, p, ag, z, aO, aP, aQ, ah, aR, n, A, q, ai int64
	var B, aS, aT, aU, r, aj, C, s, t, aV, aW int64
	_, _ = ap, ay
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if al != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if am == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	D = 16
	an = m.G0
	f = an - D
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, uint32(b+D)))
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	af = *(*int64)(unsafe.Add(a, _consts[22]))
	if af != 0 {
		z = af
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, _consts[23]))
	l = aN
e:
	if l == -1 {
		goto f
	}
	ap = 0
	y = l + 1
	p = *(*int64)(unsafe.Add(a, _consts[23]))
	aq = base.B2i32(p == l)
	if p == l {
		goto g
	}
	ag = p
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = ag
	if aq == 0 {
		l = p
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = y
	z = y
d:
	aO = *(*int64)(unsafe.Add(a, uint32(d)))
	if z == aO {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(E)
	if E != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = z
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b+8, f+8, 1105101, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = as + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	if G != 0 {
		goto l
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
l:
	m.G0 = f + 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if au == 255 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b+16)))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	ad = b + 16
	ae = 0
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(av)
	H = Fn1159(m, o, 1101409, 4)
	a = m.M
	if H != 0 {
		k = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	I = 16
	aw = m.G0
	g = aw - I
	m.G0 = g
	ax = *(*int32)(unsafe.Add(a, uint32(b+I)))
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ah = *(*int64)(unsafe.Add(a, _consts[22]))
	if ah != 0 {
		B = ah
		goto o
	}
	aR = *(*int64)(unsafe.Add(a, _consts[23]))
	n = aR
p:
	if n == -1 {
		goto q
	}
	ay = 0
	A = n + 1
	q = *(*int64)(unsafe.Add(a, _consts[23]))
	az = base.B2i32(q == n)
	if q == n {
		goto r
	}
	ai = q
s:
	*(*int64)(unsafe.Add(a, _consts[23])) = ai
	if az == 0 {
		n = q
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = A
	B = A
o:
	aS = *(*int64)(unsafe.Add(a, uint32(e)))
	if B == aS {
		goto t
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(J)
	if J != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = B
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	Fn1703(m, b+8, g+8, 1105116, 1)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	if L != 0 {
		goto w
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
w:
	m.G0 = g + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aD == 255 {
		goto x
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b+16)))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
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
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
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
	ag = y
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	goto k
A:
	k = i
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto A
B:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1598(m, 0, g+15, 1063164, 1126710, 65, 1126744)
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
	ai = A
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K + 1
	goto v
x:
	aE = m.G0
	c = aE - 64
	m.G0 = c
	if uint64(l1) < 10000 {
		s = l1
		v = 20
		goto C
	}
	r = l1
	u = 20
D:
	N = c + 16 + u
	O = -4
	aj = 10000
	C = base.I64_div_u_s(r, aj)
	P = base.I32_wrap_i64(r - C*aj)
	Q = 65535
	R = 100
	S = base.I32_div_u_s(P&Q, R)
	T = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(T)%32))+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(N+O))) = uint16(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((P-S*R)&Q<<(uint(T)%32))+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(N+-2))) = uint16(aG)
	U = u + O
	if 99999999 < uint64(r) {
		r = C
		u = U
		goto D
	}
	s = C
	v = U
C:
	if uint64(s) <= 99 {
		t = s
		w = v
		goto E
	}
	V = v + -2
	W = base.I32_wrap_i64(s)
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((W-Z*Y)&X<<1)+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+V))) = uint16(aH)
	t = base.I64_extend_i32_u(Z)
	w = V
E:
	if uint64(t) < 10 {
		goto F
	}
	aa = w + -2
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)<<1)+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+aa))) = uint16(aI)
	x = aa
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	Fn1734(m, c+8, c+60, c+16+x, 20-x)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aK == 255 {
		ac = 0
		goto H
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	aL = Fn1550(m, c+16)
	a = m.M
	ac = aL
H:
	m.G0 = c + 64
	k = ac
	goto a
I:
	k = j
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto I
F:
	ab = w + -1
	aJ = base.I32_wrap_i64(t) | 48
	*(*uint8)(unsafe.Add(a, uint32(c+16+ab))) = uint8(aJ)
	x = ab
	goto G
J:
	k = h
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aM
	aW = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aW
	goto J
}
func Fn1295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, aa, r, ab, B, ac, f, ad, c, ae, af, C, ag, D, ah int32
	var E, ai, aj, k, ak, F, G, al, g, am, d, an, ao, H, ap, I int32
	var aq, J, ar, as, l, K, L, N, at, h, au, e, av, aw, O, ax int32
	var P, ay, Q, az, aA, n, R, S, i, aB, j int32
	var T, aC, o, v, s, U, w, aD, aE, aF, V, aG, p, x, t, W int64
	var y, aH, aI, aJ, X, aK, q, z, u, Y, A, aL, aM, aN, aO int64
	_, _, _ = ae, an, av
	Z = m.G0
	b = Z - 32
	m.G0 = b
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ab == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	B = 16
	ac = m.G0
	f = ac - B
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(b+B)))
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	T = *(*int64)(unsafe.Add(a, _consts[22]))
	if T != 0 {
		w = T
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, _consts[23]))
	o = aC
e:
	if o == -1 {
		goto f
	}
	ae = 0
	v = o + 1
	s = *(*int64)(unsafe.Add(a, _consts[23]))
	af = base.B2i32(s == o)
	if s == o {
		goto g
	}
	U = s
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = U
	if af == 0 {
		o = s
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = v
	w = v
d:
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	if w == aD {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(C)
	if C != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = w
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	Fn1703(m, b+8, f+8, 1105101, 1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	if E != 0 {
		goto l
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = f + 16
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aj == 255 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b+16)))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	R = b + 16
	S = 0
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ak)
	F = Fn1159(m, r, 1101550, 6)
	a = m.M
	if F != 0 {
		j = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	G = 16
	al = m.G0
	g = al - G
	m.G0 = g
	am = *(*int32)(unsafe.Add(a, uint32(b+G)))
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	V = *(*int64)(unsafe.Add(a, _consts[22]))
	if V != 0 {
		y = V
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, _consts[23]))
	p = aG
p:
	if p == -1 {
		goto q
	}
	an = 0
	x = p + 1
	t = *(*int64)(unsafe.Add(a, _consts[23]))
	ao = base.B2i32(t == p)
	if t == p {
		goto r
	}
	W = t
s:
	*(*int64)(unsafe.Add(a, _consts[23])) = W
	if ao == 0 {
		p = t
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = x
	y = x
o:
	aH = *(*int64)(unsafe.Add(a, uint32(d)))
	if y == aH {
		goto t
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(H)
	if H != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = y
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	Fn1703(m, b+8, g+8, 1105116, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if J != 0 {
		goto w
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
w:
	m.G0 = g + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if as == 255 {
		goto x
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b+16)))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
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
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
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
	U = v
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D + 1
	goto k
A:
	j = k
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto A
B:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1598(m, 0, g+15, 1063164, 1126710, 65, 1126744)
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
	W = x
	goto s
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I + 1
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	K = l1 & 1
	if K != 0 {
		goto C
	}
	L = 1105086
D:
	if K != 0 {
		goto E
	}
	N = 5
F:
	at = m.G0
	h = at - 16
	m.G0 = h
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	X = *(*int64)(unsafe.Add(a, _consts[22]))
	if X != 0 {
		A = X
		goto G
	}
	aK = *(*int64)(unsafe.Add(a, _consts[23]))
	q = aK
H:
	if q == -1 {
		goto I
	}
	av = 0
	z = q + 1
	u = *(*int64)(unsafe.Add(a, _consts[23]))
	aw = base.B2i32(u == q)
	if u == q {
		goto J
	}
	Y = u
K:
	*(*int64)(unsafe.Add(a, _consts[23])) = Y
	if aw == 0 {
		q = u
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = z
	A = z
G:
	aL = *(*int64)(unsafe.Add(a, uint32(e)))
	if A == aL {
		goto L
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(O)
	if O != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = A
N:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	Fn1703(m, b+8, h+8, L, N)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	if Q != 0 {
		goto O
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
O:
	m.G0 = h + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aA == 255 {
		goto P
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b+16)))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto Q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	j = l
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto R
C:
	L = 1105091
	goto D
E:
	N = 4
	goto F
S:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1598(m, 0, h+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Y = z
	goto K
L:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == -1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
	goto N
P:
	j = 0
	goto a
T:
	j = n
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto T
U:
	j = i
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aB
	aO = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aO
	goto U
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, o, an, E, ao, f, ap, d, aq, ar, F, as, G, at int32
	var H, au, av, i, aw, I, J, ax, g, ay, e, az, aA, K, aB, L int32
	var aC, N, aD, aE, j, aF, c, u, O, P, Q, R, S, T, U, aG int32
	var aH, V, v, W, X, Y, Z, aa, aI, w, ab, aJ, ac, aK, x, aL int32
	var aM, ad, ae, af, h, aN, k int32
	var ag, aO, l, y, p, ah, z, aP, aQ, aR, ai, aS, n, A, q, aj int64
	var B, aT, aU, aV, C, r, ak, D, s, t, aW, aX int64
	_, _ = aq, az
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if am != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if an == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	E = 16
	ao = m.G0
	f = ao - E
	m.G0 = f
	ap = *(*int32)(unsafe.Add(a, uint32(b+E)))
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	ag = *(*int64)(unsafe.Add(a, _consts[22]))
	if ag != 0 {
		z = ag
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, _consts[23]))
	l = aO
e:
	if l == -1 {
		goto f
	}
	aq = 0
	y = l + 1
	p = *(*int64)(unsafe.Add(a, _consts[23]))
	ar = base.B2i32(p == l)
	if p == l {
		goto g
	}
	ah = p
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = ah
	if ar == 0 {
		l = p
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = y
	z = y
d:
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	if z == aP {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(F)
	if F != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = z
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b+8, f+8, 1105101, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = at + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	if H != 0 {
		goto l
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
l:
	m.G0 = f + 16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if av == 255 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	ae = b + 16
	af = 0
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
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
	I = Fn1159(m, o, l1, l2)
	a = m.M
	if I != 0 {
		k = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	J = 16
	ax = m.G0
	g = ax - J
	m.G0 = g
	ay = *(*int32)(unsafe.Add(a, uint32(b+J)))
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	ai = *(*int64)(unsafe.Add(a, _consts[22]))
	if ai != 0 {
		B = ai
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, _consts[23]))
	n = aS
p:
	if n == -1 {
		goto q
	}
	az = 0
	A = n + 1
	q = *(*int64)(unsafe.Add(a, _consts[23]))
	aA = base.B2i32(q == n)
	if q == n {
		goto r
	}
	aj = q
s:
	*(*int64)(unsafe.Add(a, _consts[23])) = aj
	if aA == 0 {
		n = q
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = A
	B = A
o:
	aT = *(*int64)(unsafe.Add(a, uint32(e)))
	if B == aT {
		goto t
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(K)
	if K != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = B
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	Fn1703(m, b+8, g+8, 1105116, 1)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	if N != 0 {
		goto w
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
w:
	m.G0 = g + 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aE == 255 {
		goto x
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b+16)))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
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
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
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
	ah = y
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	goto k
A:
	k = i
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto A
B:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1598(m, 0, g+15, 1063164, 1126710, 65, 1126744)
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
	aj = A
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L + 1
	goto v
x:
	C = base.I64_extend_i32_u(l3)
	aF = m.G0
	c = aF - 64
	m.G0 = c
	if uint64(C) < 10000 {
		s = C
		v = 20
		goto C
	}
	r = C
	u = 20
D:
	O = c + 16 + u
	P = -4
	ak = 10000
	D = base.I64_div_u_s(r, ak)
	Q = base.I32_wrap_i64(r - D*ak)
	R = 65535
	S = 100
	T = base.I32_div_u_s(Q&R, S)
	U = 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(O+P))) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((Q-T*S)&R<<(uint(U)%32))+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(O+-2))) = uint16(aH)
	V = u + P
	if 99999999 < uint64(r) {
		r = D
		u = V
		goto D
	}
	s = D
	v = V
C:
	if uint64(s) <= 99 {
		t = s
		w = v
		goto E
	}
	W = v + -2
	X = base.I32_wrap_i64(s)
	Y = 65535
	Z = 100
	aa = base.I32_div_u_s(X&Y, Z)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((X-aa*Z)&Y<<1)+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+W))) = uint16(aI)
	t = base.I64_extend_i32_u(aa)
	w = W
E:
	if uint64(t) < 10 {
		goto F
	}
	ab = w + -2
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)<<1)+uint32(_consts[27]))))
	*(*uint16)(unsafe.Add(a, uint32(c+16+ab))) = uint16(aJ)
	x = ab
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	Fn1734(m, c+8, c+60, c+16+x, 20-x)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aL == 255 {
		ad = 0
		goto H
	}
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aW
	aM = Fn1550(m, c+16)
	a = m.M
	ad = aM
H:
	m.G0 = c + 64
	k = ad
	goto a
I:
	k = j
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto I
F:
	ac = w + -1
	aK = base.I32_wrap_i64(t) | 48
	*(*uint8)(unsafe.Add(a, uint32(c+16+ac))) = uint8(aK)
	x = ac
	goto G
J:
	k = h
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = af
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	aX = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aX
	goto J
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l2
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	j = 16
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 32
	return
}
func Fn1304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v int32
	var w, x, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	w = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1349(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, f, g, p, h, i, q, r, s, e, t, j, k, u int32
	var l, c, v, w int32
	var x, y, n int64
	d = l1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(d) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
		e = 1
	} else {
		f = d&63 | -128
		g = int32(uint32(d) >> 6)
		if 2048 <= uint32(d) {
			h = int32(uint32(d) >> 12)
			i = g&63 | -128
			if 65535 < uint32(d) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(i)
				r = h&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(r)
				s = int32(uint32(d)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
				e = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(i)
				q = h | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
				e = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
			p = g | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
			e = 2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	j = 8
	k = b + j
	u = m.G0
	l = 48
	c = u - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	x = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	n = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(n)%64) | base.I64_extend_i32_u(c+j)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(n)%64) | base.I64_extend_i32_u(c+16)
	v = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + l
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = b + 32
	return
}
func Fn1366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, c, l, n, g, o, p, q, d, r, s, t, i, u int32
	var h, v, w, x, e, y, z, A, f int32
	var B, C, D, E int64
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l == 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(n-g) < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 44
	*(*uint8)(unsafe.Add(a, uint32(o+g))) = uint8(p)
b:
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = Fn1151(m, c, s, t)
	a = m.M
	if i != 0 {
		f = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(u-h) < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 58
	*(*uint8)(unsafe.Add(a, uint32(v+h))) = uint8(w)
f:
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	A = Fn1151(m, c, y, z)
	a = m.M
	f = A
a:
	m.G0 = b + 16
	return f
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1150(m, b, c, 1105101, 1)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q == 255 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b+8)))
	d = Fn1864(m, 20)
	a = m.M
	if d != 0 {
		goto g
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = d
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto h
e:
	Fn1150(m, b, c, 1105116, 1)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x == 255 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b+8)))
	e = Fn1864(m, 20)
	a = m.M
	if e != 0 {
		goto i
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = e
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto j
}
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, k, G, H, e, I, c, J, K, t, L, u, N, v int32
	var O, P, g, Q, R, S, w, T, f, U, d, V, W, x, X, y int32
	var Y, z, Z, aa, h, ab, ac, ad, l int32
	var A, ae, i, p, n, B, q, af, ag, ah, C, ai, j, r, o, D int64
	var s, aj, ak, al int64
	_, _ = J, V
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	H = m.G0
	e = H - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	A = *(*int64)(unsafe.Add(a, _consts[22]))
	if A != 0 {
		q = A
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, _consts[23]))
	i = ae
e:
	if i == -1 {
		goto f
	}
	J = 0
	p = i + 1
	n = *(*int64)(unsafe.Add(a, _consts[23]))
	K = base.B2i32(n == i)
	if n == i {
		goto g
	}
	B = n
h:
	*(*int64)(unsafe.Add(a, _consts[23])) = B
	if K == 0 {
		i = n
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = p
	q = p
d:
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	if q == af {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = q
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	Fn1703(m, b, e+8, 1105101, 1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = N + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v != 0 {
		goto l
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = e + 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P == 255 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b+8)))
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
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return l
b:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = Fn1159(m, k, R, S)
	a = m.M
	if w != 0 {
		l = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	T = m.G0
	f = T - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	C = *(*int64)(unsafe.Add(a, _consts[22]))
	if C != 0 {
		s = C
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, _consts[23]))
	j = ai
o:
	if j == -1 {
		goto p
	}
	V = 0
	r = j + 1
	o = *(*int64)(unsafe.Add(a, _consts[23]))
	W = base.B2i32(o == j)
	if o == j {
		goto q
	}
	D = o
r:
	*(*int64)(unsafe.Add(a, _consts[23])) = D
	if W == 0 {
		j = o
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = r
	s = r
n:
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	if s == aj {
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(x)
	if x != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = s
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b, f+8, 1105116, 1)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z != 0 {
		goto v
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
v:
	m.G0 = f + 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa == 255 {
		goto w
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, e+15, 1063164, 1126710, 65, 1126744)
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
	B = p
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	goto k
z:
	l = g
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = r
	goto r
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ad = Fn1159(m, k, ab, ac)
	a = m.M
	l = ad
	goto a
B:
	l = h
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto B
}
func Fn1382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, I, b, d, J, q, r, K, L, s, N, c, t, u, e, g int32
	var v, i, j, w, x, n, y, h, k, l, z, A, o, f, B, C int32
	var D, E, F, G, O, P, Q, R, S, T int32
	var U, H, V int64
	p = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	d = b + 32
	Fn56(m, d, 1105644)
	a = m.M
	Fn56(m, d, 1105716)
	a = m.M
	Fn56(m, d, 1105780)
	a = m.M
	Fn56(m, d, 1105852)
	a = m.M
	Fn56(m, d, 1105944)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	q = b + 20
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn1123(m, q, K, L)
	a = m.M
	H = base.I64_extend_i32_u(int32(350)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H | base.I64_extend_i32_u(q)
	s = 1062944
	N = m.G0
	c = N - 16
	m.G0 = c
	if d&1 == p {
		goto d
	}
	f = int32(uint32(d) >> 1)
a:
	if f != 0 {
		goto e
	}
f:
	E = 0
	F = 1
g:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	O = Fn91(m, c, 1063220, s, d)
	a = m.M
	if O == G {
		goto h
	}
	Fn131(m, 1063260, 86, c+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Q != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn1868(m, R)
		a = m.M
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1868(m, T)
		a = m.M
	}
	m.G0 = b + 48
	return
b:
	Fn27(m, D, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = Fn1864(m, f)
	a = m.M
	if B != 0 {
		E = f
		F = B
		goto g
	}
	C = f
	D = 1
	goto b
d:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if t == 0 {
		goto f
	}
	u = 0
	e = t
	g = u
	v = s
	i = u
j:
	j = v + 1
	if -1 < base.I32_extend8_s(e) {
		goto k
	}
	if e&255 != 128 {
		goto l
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	h = g + w
	k = j + w + 2
	l = i
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z != 0 {
		e = z
		g = h
		v = k
		i = l
		goto j
	}
	if l&base.B2i32(uint32(h) < 16) != 0 {
		f = 0
		goto a
	}
	A = 0
	o = h << 1
	if o < A {
		C = o
		D = A
		goto b
	}
	f = o
	goto a
k:
	y = e & 255
	h = g + y
	k = j + y
	l = i
	goto c
l:
	x = base.I32_rotr(e&3, int32(8))
	n = 2
	h = g
	k = j + int32(uint32(x<<5&1073741824|x<<7)>>29) + int32(uint32(e)>>1)&n + int32(uint32(e)>>(uint(n)%32))&n
	l = base.B2i32(g == 0) | i
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = c + 16
	goto i
}
func Fn1410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, i, h, q, d, e, j, r, s, b, t, f, u, g, c int32
	var k, l, n int32
	var v, w int64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch o&3 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
a:
	c = Fn1865(m, 16)
	a = m.M
	if c != 0 {
		goto e
	}
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn34(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = i ^ 3
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = q
g:
	if 4294967293 < uint32(d) {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == d {
		goto i
	}
	j = e
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	if e != d {
		d = e
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = i
	l = s
	n = r
	goto b
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 0 {
		goto k
	}
	g = 1
	goto a
i:
	j = d + 1
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn1865(m, b)
	a = m.M
	if f == 0 {
		goto f
	}
	if b == 0 {
		g = f
		goto a
	}
	base.MemoryCopy(m, f, t, b)
	g = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	k = c | 3
	l = g
	n = b
	goto b
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d, l, n int32
	var o, p, q, r, s, t int64
	_ = l
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32))(m, b+16, l2, l3, l4, l5)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
a:
	m.G0 = b + 32
	return
b:
	c = Fn1865(m, 25)
	a = m.M
	if c == 0 {
		goto d
	}
	d = 25
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	l = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(n)
	r = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	goto a
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, d, e, j, c, f, k, l int32
	var n, o, p int64
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32))(m, b+4, l2, l3, l4, l5)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
a:
	m.G0 = b + 16
	return
b:
	c = Fn1865(m, 25)
	a = m.M
	if c == 0 {
		goto d
	}
	f = 25
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(l)
	n = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	p = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, g, h, i, c, d, j, k int32
	var l, n, o, p, q int64
	_ = j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32))(m, b, l2, l3, l4, l5)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
a:
	m.G0 = b + 16
	return
b:
	c = Fn1865(m, 25)
	a = m.M
	if c == 0 {
		goto d
	}
	d = 25
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	o = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	p = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	q = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	goto a
c:
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn27(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn1145(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn1498(m *base.Module, l0 int32) {
	a := m.M
	var t, e, c, g, u, f, j, n, v, d, w, k, o, x, y, z int32
	var A, p, l, q, B, h, C, b int32
	var D, i, r, s int64
	t = m.G0
	e = t - 16
	m.G0 = e
	c = 43
	g = 1108216
b:
	u = m.G0
	f = u - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	j = Fn1785(m, 2, f+8, 1, f+4)
	a = m.M
	if j == 0 {
		goto c
	}
	if j == 76 {
		goto d
	}
	n = j
e:
	*(*int32)(unsafe.Add(a, _consts[25])) = n
	d = -1
f:
	m.G0 = f + 16
	if d != -1 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if w == 1126152 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
h:
	k = 0
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z != 0 {
		l = c
		q = g
		goto a
	}
	p = e + 8
i:
	D = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
j:
	m.G0 = e + 16
	return
k:
	h = 1108340
	C = m.G0
	b = C - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto l
	}
	if uint32(c) < uint32(c) {
		goto m
	}
	i = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto j
a:
	if l != 0 {
		c = l
		g = q
		goto b
	}
	goto o
p:
	if uint32(c) < uint32(d) {
		goto k
	}
	l = c - d
	q = g + d
	goto a
g:
	A = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto p
	}
	p = 1108332
	goto i
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = v
	goto f
d:
	n = 8
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	s = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	r = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, y, f, z, g, c, A, B, av, aw, ax, C, D, E, T, U int32
	var V, W, X, Y, Z, h, i, d, F, G, ay, az, aA, H, I, J int32
	var aa, ab, ac, ad, ae, af, ag, j, k, e, K, L, aB, aC, aD, N int32
	var O, P, ah, ai, aj, ak, al, am, an, Q, R, S, ao, ap, aq, ar int32
	var as, at, au int32
	var l, n, o, p, q, r, s, t, u, v, w, x float32
	if uint32(l3) < 8 {
		Q = l0
		R = l1
		S = l2
		goto a
	}
	b = int32(uint32(l3) >> 3)
	y = b * 48
	f = l0 + y
	z = b * 84
	g = l0 + z
	if uint32(b) < 8 {
		C = l0
		D = f
		E = g
		goto b
	}
	c = int32(uint32(b) >> 3)
	A = c * 48
	B = c * 84
	av = Fn1509(m, l0, l0+A, l0+B, c)
	a = m.M
	aw = Fn1509(m, f, f+A, f+B, c)
	a = m.M
	ax = Fn1509(m, g, g+A, g+B, c)
	a = m.M
	C = av
	D = aw
	E = ax
b:
	T = 8
	l = *(*float32)(unsafe.Add(a, uint32(D+T)))
	U = base.F32_eq(l, l)
	n = *(*float32)(unsafe.Add(a, uint32(C+T)))
	V = base.F32_eq(n, n)
	if U&V == 0 {
		goto c
	}
	o = *(*float32)(unsafe.Add(a, uint32(E+8)))
	W = base.F32_eq(o, o)
	if W&V == 0 {
		goto d
	}
	X = base.F32_lt(l, n)
	if X^base.F32_lt(o, n) != 0 {
		Z = C
		goto e
	}
	if W&U == 0 {
		goto f
	}
	if X^base.F32_lt(o, l) != 0 {
		goto g
	}
	Y = D
h:
	Z = Y
e:
	h = l1 + y
	i = l1 + z
	if uint32(b) < 8 {
		H = l1
		I = h
		J = i
		goto i
	}
	d = int32(uint32(b) >> 3)
	F = d * 48
	G = d * 84
	ay = Fn1509(m, l1, l1+F, l1+G, d)
	a = m.M
	az = Fn1509(m, h, h+F, h+G, d)
	a = m.M
	aA = Fn1509(m, i, i+F, i+G, d)
	a = m.M
	H = ay
	I = az
	J = aA
i:
	aa = 8
	p = *(*float32)(unsafe.Add(a, uint32(I+aa)))
	ab = base.F32_eq(p, p)
	q = *(*float32)(unsafe.Add(a, uint32(H+aa)))
	ac = base.F32_eq(q, q)
	if ab&ac == 0 {
		goto j
	}
	r = *(*float32)(unsafe.Add(a, uint32(J+8)))
	ad = base.F32_eq(r, r)
	if ad&ac == 0 {
		goto k
	}
	ae = base.F32_lt(p, q)
	if ae^base.F32_lt(r, q) != 0 {
		ag = H
		goto l
	}
	if ad&ab == 0 {
		goto m
	}
	if ae^base.F32_lt(r, p) != 0 {
		goto n
	}
	af = I
o:
	ag = af
l:
	j = l2 + y
	k = l2 + z
	if uint32(b) < 8 {
		N = l2
		O = j
		P = k
		goto p
	}
	e = int32(uint32(b) >> 3)
	K = e * 48
	L = e * 84
	aB = Fn1509(m, l2, l2+K, l2+L, e)
	a = m.M
	aC = Fn1509(m, j, j+K, j+L, e)
	a = m.M
	aD = Fn1509(m, k, k+K, k+L, e)
	a = m.M
	N = aB
	O = aC
	P = aD
p:
	ah = 8
	s = *(*float32)(unsafe.Add(a, uint32(O+ah)))
	ai = base.F32_eq(s, s)
	t = *(*float32)(unsafe.Add(a, uint32(N+ah)))
	aj = base.F32_eq(t, t)
	if ai&aj == 0 {
		goto q
	}
	u = *(*float32)(unsafe.Add(a, uint32(P+8)))
	ak = base.F32_eq(u, u)
	if ak&aj == 0 {
		goto r
	}
	al = base.F32_lt(s, t)
	if al^base.F32_lt(u, t) != 0 {
		an = N
		goto s
	}
	if ak&ai == 0 {
		goto t
	}
	if al^base.F32_lt(u, s) != 0 {
		goto u
	}
	am = O
v:
	an = am
s:
	Q = Z
	R = ag
	S = an
a:
	ao = 8
	v = *(*float32)(unsafe.Add(a, uint32(R+ao)))
	ap = base.F32_eq(v, v)
	w = *(*float32)(unsafe.Add(a, uint32(Q+ao)))
	aq = base.F32_eq(w, w)
	if ap&aq == 0 {
		goto w
	}
	x = *(*float32)(unsafe.Add(a, uint32(S+8)))
	ar = base.F32_eq(x, x)
	if ar&aq == 0 {
		goto x
	}
	as = base.F32_lt(v, w)
	if as^base.F32_lt(x, w) != 0 {
		au = Q
		goto y
	}
	if ar&ap == 0 {
		goto z
	}
	if as^base.F32_lt(x, v) != 0 {
		goto A
	}
	at = R
B:
	au = at
y:
	return au
f:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = E
	goto h
m:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	af = J
	goto o
t:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	am = P
	goto v
z:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	at = S
	goto B
}
func Fn1512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, e, f, b, g, h, i, t, j, w, k, c, l, n, x, o int32
	var p, u, v int32
	var q, d, r float32
	var y, z, A int64
	s = 12
	f = l0
	g = l0 + s
	i = 0
	e = f
	b = g
	h = i
d:
	q = *(*float32)(unsafe.Add(a, uint32(e+8)))
	d = *(*float32)(unsafe.Add(a, uint32(e+20)))
	t = base.F32_eq(d, d)
	if base.F32_eq(q, q)&t == 0 {
		goto e
	}
	if base.F32_lt(q, d) == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(e)+12))
	j = b + -12
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	z = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	if j == l0 {
		o = l0
		p = b
		goto a
	}
	k = h
f:
	c = l0 + k
	r = *(*float32)(unsafe.Add(a, uint32(c+-4)))
	if base.F32_eq(r, r)&t == 0 {
		goto g
	}
	if base.F32_lt(r, d) == 0 {
		goto c
	}
	l = k + -12
	n = l + l0
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	A = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	if l == 0 {
		goto h
	}
	k = l
	goto f
i:
	return
b:
	u = 12
	v = b + u
	if v != l0+l1*s {
		f = b
		g = v
		i = h + u
		e = f
		b = g
		h = i
		goto d
	}
	goto i
a:
	*(*int64)(unsafe.Add(a, uint32(o))) = y
	*(*float32)(unsafe.Add(a, uint32(p+-4))) = d
	goto b
h:
	o = l0
	p = n + 12
	goto a
g:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn80(m, 1070412, 43, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = c
	p = c + 12
	goto a
	goto c
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, j, C, b, g, d, D, E, F, G, H, I, J, R, k, l int32
	var K, n, h, o, p, L, i, q, c, r, s, t, N, u, S, v int32
	var e, w, x, T, y, z, O, P int32
	var U, A, f, B float32
	var V, W, X int64
	Q = m.G0
	j = Q - 16
	m.G0 = j
	C = l4 * 12
	if uint32(l4) <= 178956970 {
		goto f
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l4 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
a:
	m.G0 = j + 16
	return
g:
	b = Fn1865(m, C)
	a = m.M
	if b != 0 {
		goto h
	}
	Fn34(m, 4, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = l3
	d = b
	D = l4
i:
	E = 8
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = 4
	H = *(*int32)(unsafe.Add(a, uint32(g+G)))
	U = Fn1516(m, l1, l2, F, H)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(d+E))) = U
	*(*int32)(unsafe.Add(a, uint32(d+G))) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	I = D + -1
	if I != 0 {
		g = g + E
		d = d + 12
		D = I
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l4
	if l4 == 1 {
		goto a
	}
	if uint32(l4) < 21 {
		goto j
	}
	J = j + 12
	R = m.G0
	k = R - 4096
	m.G0 = k
	l = l4 - int32(uint32(l4)>>1)
	K = 666666
	if uint32(l4) < uint32(K) {
		goto k
	}
	n = K
l:
	if uint32(n) < uint32(l) {
		goto m
	}
	h = n
n:
	if uint32(h) < 342 {
		goto o
	}
	o = h * 12
	if uint32(l) <= 178956970 {
		goto p
	}
	Fn27(m, 0, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = 12
	q = b
	r = b + L
	t = 0
	i = q
	c = r
	s = t
q:
	A = *(*float32)(unsafe.Add(a, uint32(i+8)))
	f = *(*float32)(unsafe.Add(a, uint32(i+20)))
	N = base.F32_eq(f, f)
	if base.F32_eq(A, A)&N == 0 {
		goto r
	}
	if base.F32_lt(A, f) == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(i)+12))
	u = c + -12
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	W = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	if u == b {
		y = b
		z = c
		goto b
	}
	v = s
s:
	e = b + v
	B = *(*float32)(unsafe.Add(a, uint32(e+-4)))
	if base.F32_eq(B, B)&N == 0 {
		goto t
	}
	if base.F32_lt(B, f) == 0 {
		goto d
	}
	w = v + -12
	x = w + b
	T = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	X = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	if w == 0 {
		goto u
	}
	v = w
	goto s
e:
	m.G0 = k + 4096
	goto a
o:
	Fn1508(m, b, l4, k, 341, base.B2i32(uint32(l4) < 65), J)
	a = m.M
	goto e
k:
	n = l4
	goto l
m:
	h = l
	goto n
p:
	p = Fn1864(m, o)
	a = m.M
	if p != 0 {
		goto v
	}
	Fn27(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1508(m, b, l4, p, h, base.B2i32(uint32(l4) < 65), J)
	a = m.M
	Fn1867(m, p)
	a = m.M
	goto e
c:
	O = 12
	P = c + O
	if P != b+l4*L {
		q = c
		r = P
		t = s + O
		i = q
		c = r
		s = t
		goto q
	}
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(y))) = V
	*(*float32)(unsafe.Add(a, uint32(z+-4))) = f
	goto c
u:
	y = b
	z = x + 12
	goto b
t:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn125(m, 1108536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = e
	z = e + 12
	goto b
	goto d
}
func Fn1524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, c int32
	var p int64
	d = m.G0
	b = d - 16
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(p<<1) < 18437736874454810624 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(493))<<32 | base.I64_extend_i32_u(l0)
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn91(m, e, f, 1050220, b+8)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
c:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(493))<<32 | base.I64_extend_i32_u(l0)
	i = Fn91(m, b, 1119744, 1050220, b+8)
	a = m.M
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 1119768, 2)
	a = m.M
	if o != 0 {
		goto b
	}
d:
	c = 0
	goto a
b:
	c = 1
	goto a
}
func Fn1570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, d, j, k, l, n, o, p, q, r, c, e int32
	var s, f, g, h int64
	i = m.G0
	b = i - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1124856
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 48
	j = Fn1565(m, d, b+24)
	a = m.M
	if j != 0 {
		r = m.G0
		c = r - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 1124896
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1124880
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
		h = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(h)%64) | base.I64_extend_i32_u(c+8)
		e = 16
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e)<<(uint(h)%64) | base.I64_extend_i32_u(c)
		Fn92(m, 1050157, c+e, 1124952)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
		s = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
		f = 32
		g = base.I64_extend_i32_u(int32(1)) << (uint(f) % 64)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = g | base.I64_extend_i32_u(d+16)
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = g | base.I64_extend_i32_u(d+12)
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(504))<<(uint(f)%64) | base.I64_extend_i32_u(b+8)
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = Fn91(m, l, n, 1061007, b+24)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if p == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+12))
			Fn1868(m, q)
			a = m.M
		}
		m.G0 = b + 64
		return o
	}
}
func Fn1572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, f, g, h, i, j, q, r, s, t, u int32
	var v, w, d int32
	var x, y, c int64
	var k float64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch n + -3 {
	case 0:
		k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		c = base.I64_reinterpret_f64(k)
		if 18437736874454810623 < uint64(c<<1) {
			if c < 0 {
				f = 1124831
			} else {
				f = 1124828
			}
			if c&4503599627370495 == 0 {
				g = f
			} else {
				g = 1124835
			}
			if c&-9218868437227405313 == int64(-9223372036854775807-1) {
				h = 4
			} else {
				h = 3
			}
			i = g
			j = h
		} else {
			e = b + 16
			p = Fn1521(m, k, e)
			a = m.M
			i = e
			j = p
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(505))<<32 | base.I64_extend_i32_u(b+8)
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		s = Fn91(m, q, r, 1060311, b+40)
		a = m.M
		d = s
	default:
		x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
		y = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
		o = Fn1523(m, b+16, l1)
		a = m.M
		d = o
	case 4:
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 1120283, 4)
		a = m.M
		d = w
	}
	m.G0 = b + 48
	return d
}
func Fn1576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, t, u, d, g, l, n, v, o, h, p, i, w int32
	var x, y, z, A, c, j, q, B, r, s, C, D, E int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(t-f) {
		goto c
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	l = 0
	Fn27(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = A + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	q = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	B = q | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto j
	}
	h = g
k:
	p = 8
	if uint32(p) < uint32(h) {
		goto l
	}
	i = p
m:
	Fn1547(m, d+4, n, v, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = o
	goto k
l:
	i = h
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	r = int32(uint32(b) >> 12)
	s = q&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
		C = r | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	D = r&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	goto a
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, l, n, o, p, h, q, f, d, r, s, t, u int32
	var i, v, e, g int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if k&8388608 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 8
	c = Fn1548(m, l0, b+12)
	a = m.M
	if c != 0 {
		goto d
	}
	g = 0
b:
	m.G0 = b + 32
	return g
a:
	Fn1868(m, e)
	a = m.M
	g = 1
	goto b
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1124973
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 8
	d = Fn1551(m, l0, b+12)
	a = m.M
	if d == f {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	switch r {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = d
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	switch l {
	case 0:
		goto g
	case 1:
	default:
		e = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p != 3 {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.T0[q].(func(*base.Module, int32))(m, h)
	a = m.M
	e = c
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1868(m, o)
	a = m.M
	e = c
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u != 3 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.T0[v].(func(*base.Module, int32))(m, i)
	a = m.M
	e = d
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		e = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1868(m, t)
	a = m.M
	e = d
	goto a
}
func Fn1617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, i, v, b, w, d, I, j, x, y, z, J, k, f, l int32
	var n, A, K, B, e, L, o, C, D, E, N, p, g, q, O, P int32
	var h, r, F, s, t, u int32
	var G int64
	H = m.G0
	c = H - 16
	m.G0 = c
	i = 1
	v = 4
	G = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == 0 {
		goto i
	}
	s = 0
	t = i
	u = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(G)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		s = 0
		t = i
		u = v
		goto e
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = 4
	if uint32(w) < uint32(l4) {
		goto l
	}
	d = w
m:
	if d != 16 {
		goto n
	}
	I = Fn1865(m, b)
	a = m.M
	k = I
o:
	if k != 0 {
		goto p
	}
	l = 48
f:
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	A = l5 * l1
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, n, l2, A)
q:
	Fn1868(m, l2)
	a = m.M
	r = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	F = 0
r:
	s = b
	t = F
	u = 8
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	F = i
	goto r
d:
	if h != 0 {
		r = h
		goto g
	}
	goto a
j:
	if b != 0 {
		goto s
	}
	r = l4
	goto g
k:
	K = Fn1870(m, l2, b)
	a = m.M
	h = K
	goto d
l:
	d = l4
	goto m
b:
	l = f
	goto f
n:
	j = 28
	if d&3 != 0 {
		f = j
		goto b
	}
	x = int32(uint32(d) >> 2)
	if x == 0 {
		f = j
		goto b
	}
	if 1 < uint32(base.I32_popcnt(x)) {
		f = j
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		l = 48
		goto f
	}
	y = 16
	if uint32(y) < uint32(d) {
		goto t
	}
	z = y
u:
	J = Fn1873(m, z, b)
	a = m.M
	k = J
	goto o
t:
	z = d
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	f = 0
	goto b
s:
	if uint32(l4) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = 4
	if uint32(B) < uint32(l4) {
		goto w
	}
	e = B
x:
	if e != 16 {
		goto y
	}
	L = Fn1865(m, b)
	a = m.M
	p = L
z:
	if p != 0 {
		goto A
	}
	q = 48
h:
	if q != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = O
	goto d
v:
	P = Fn1865(m, b)
	a = m.M
	h = P
	goto d
w:
	e = l4
	goto x
c:
	q = g
	goto h
y:
	o = 28
	if e&3 != 0 {
		g = o
		goto c
	}
	C = int32(uint32(e) >> 2)
	if C == 0 {
		g = o
		goto c
	}
	if 1 < uint32(base.I32_popcnt(C)) {
		g = o
		goto c
	}
	if !(uint32(b) <= uint32(-64-e)) {
		q = 48
		goto h
	}
	D = 16
	if uint32(D) < uint32(e) {
		goto B
	}
	E = D
C:
	N = Fn1873(m, E, b)
	a = m.M
	p = N
	goto z
B:
	E = e
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	g = 0
	goto c
}
func Fn1634(m *base.Module, l0 int32) {
	a := m.M
	var t, d, i, f, u, e, v, j, k, l, w, x, y, b, n, o int32
	var z, c, p int32
	var q, r, s, A, B, g, h, C int64
	_ = w
	t = m.G0
	d = t - 32
	m.G0 = d
	i = 8
	f = d + i
	u = m.G0
	e = u - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	j = Fn1778(m, v, 1, e+i)
	a = m.M
	if j == 0 {
		k = 0
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
		q = *(*int64)(unsafe.Add(a, uint32(e)+8))
		r = 1000000000
		s = base.I64_div_u_s(q, r)
		*(*int64)(unsafe.Add(a, uint32(f))) = s
		A = q - s*r
		*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(A)
		l = k
	} else {
		*(*int32)(unsafe.Add(a, _consts[25])) = j
		l = -1
	}
	m.G0 = e + 16
	if l != -1 {
		o = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if uint32(o) < 1000000000 {
			C = *(*int64)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
			*(*int64)(unsafe.Add(a, uint32(l0))) = C
			m.G0 = d + 32
			return
		}
		h = 32
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(1126344))<<(uint(h)%64) | 2
		z = m.G0
		c = z - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 1126034
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1126436
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 24
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(h)%64) | base.I64_extend_i32_u(c+8)
		p = 16
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(p)<<(uint(h)%64) | base.I64_extend_i32_u(c)
		Fn92(m, 1050157, c+p, 1126452)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		w = 0
		B = int64(*(*uint32)(unsafe.Add(a, _consts[25])))
		x = *(*int32)(unsafe.Add(a, _consts[26]))
		if x == 1126152 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
		}
		g = 32
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = B << (uint(g) % 64)
		y = m.G0
		b = y - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(b))) = 1126034
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1126436
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 24
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
		n = 16
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(n)<<(uint(g)%64) | base.I64_extend_i32_u(b)
		Fn92(m, 1050157, b+n, 1126468)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, j, L, i, N, t, u, v, O, P, Q, c, w, x, R int32
	var d, y, S, e, k, l, T, f, g, h, z, U, V, A, n, B int32
	var W, C, D int32
	var E, F, G, X, Y, o, p, Z, aa, q, r, ab, ac, H, s, I int64
	var ad, J int64
	_, _ = O, V
	K = m.G0
	b = K - 64
	m.G0 = b
	j = b + 40
	L = m.G0
	i = L - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, _consts[33]))
	t = Fn1778(m, N, 1, i+8)
	a = m.M
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = t
	v = -1
b:
	m.G0 = i + 16
	if v != -1 {
		goto c
	}
	O = 0
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[25])))
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	if P == 1126152 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
d:
	o = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y << (uint(o) % 64)
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(o)%64) | base.I64_extend_i32_u(c+8)
	w = 16
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(w)<<(uint(o)%64) | base.I64_extend_i32_u(c)
	Fn92(m, 1050157, c+w, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(x) < 1000000000 {
		goto e
	}
	p = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(1126344))<<(uint(p)%64) | 2
	R = m.G0
	d = R - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(p)%64) | base.I64_extend_i32_u(d+8)
	y = 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(y)<<(uint(p)%64) | base.I64_extend_i32_u(d)
	Fn92(m, 1050157, d+y, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	E = *(*int64)(unsafe.Add(a, uint32(i)+8))
	F = 1000000000
	G = base.I64_div_u_s(E, F)
	*(*int64)(unsafe.Add(a, uint32(j))) = G
	X = E - G*F
	*(*uint32)(unsafe.Add(a, uint32(j)+8)) = uint32(X)
	v = u
	goto b
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	e = b + 40
	k = b + 8
	l = b + 24
	T = m.G0
	f = T - 32
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l)+8))
	q = *(*int64)(unsafe.Add(a, uint32(k)))
	r = *(*int64)(unsafe.Add(a, uint32(l)))
	if q == r {
		goto f
	}
	z = base.B2i32(r <= q)
g:
	if z != 0 {
		goto h
	}
	Fn1636(m, f+8, l, k)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	ab = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ac ^ 1
i:
	m.G0 = f + 32
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if C != 0 {
		goto j
	}
	D = W
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	if C != 0 {
		goto l
	}
	J = ad
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 64
	return
n:
	Fn130(m, 1126077, 25, 1126104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto o
	}
	H = 0
p:
	s = H - r + q
	if uint32(g) < uint32(h) {
		goto q
	}
	A = g
r:
	n = A - h
	if uint32(n) < 1000000000 {
		B = n
		I = s
		goto s
	}
	if s == -1 {
		goto n
	}
	B = n + -1000000000
	I = s + 1
s:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
f:
	z = base.B2i32(uint32(h) <= uint32(g))
	goto g
o:
	H = -1
	goto p
q:
	A = g + 1000000000
	goto r
j:
	D = 0
	goto k
l:
	J = 0
	goto m
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, c, h, s, d, E, e, f, i, t, F, G, u, j, v int32
	var H, I, w, k, x, J, y, g int32
	var l, n, o, p, K, L, z, q, A, N, O, B, r, C int64
	_, _ = G, I
	D = m.G0
	b = D - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	if l == n {
		goto a
	}
	s = base.B2i32(n <= l)
b:
	if s != 0 {
		goto c
	}
	d = b + 8
	E = m.G0
	e = E - 32
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	if o == p {
		goto d
	}
	t = base.B2i32(p <= o)
e:
	if t != 0 {
		goto f
	}
	Fn1636(m, e+8, l1, l2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	K = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = L ^ 1
g:
	m.G0 = e + 32
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O ^ 1
h:
	m.G0 = b + 32
	return
i:
	J = m.G0
	y = 16
	g = J - y
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(g))) = 1126077
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(y)<<32 | base.I64_extend_i32_u(g)
	Fn92(m, 1050220, g+8, 1126104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = base.B2i32(uint32(c) < uint32(h))
	if uint32(c) < uint32(h) {
		goto j
	}
	B = 0
k:
	r = B - n + l
	if uint32(c) < uint32(h) {
		goto l
	}
	w = c
m:
	k = w - h
	if uint32(k) < 1000000000 {
		x = k
		C = r
		goto n
	}
	if r == -1 {
		goto i
	}
	x = k + -1000000000
	C = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
a:
	s = base.B2i32(uint32(h) <= uint32(c))
	goto b
o:
	Fn130(m, 1126077, 25, 1126104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = base.B2i32(uint32(f) < uint32(i))
	if uint32(f) < uint32(i) {
		goto p
	}
	z = 0
q:
	q = z - p + o
	if uint32(f) < uint32(i) {
		goto r
	}
	u = f
s:
	j = u - i
	if uint32(j) < 1000000000 {
		v = j
		A = q
		goto t
	}
	if q == -1 {
		goto o
	}
	v = j + -1000000000
	A = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto g
d:
	t = base.B2i32(uint32(i) <= uint32(f))
	goto e
p:
	z = -1
	goto q
r:
	u = f + 1000000000
	goto s
j:
	B = -1
	goto k
l:
	w = c + 1000000000
	goto m
}
func Fn1637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, q, d, E, r, F, f, G, b, s, e, t, H, g, u, I int32
	var v, i, j, k, J, w, h, c, x, y, K, l, z, L, A, N int32
	var O, B, n, C, o int32
	var P, p int64
	D = m.G0
	q = 16
	d = D - q
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = d + 4
	G = m.G0
	b = G - q
	m.G0 = b
	s = 512
	e = Fn1864(m, s)
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	t = 512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	H = Fn1802(m, e, t)
	a = m.M
	if H != 0 {
		w = s
		h = e
		goto g
	}
	g = 512
	u = e
h:
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	if I == 1126152 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
i:
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	if v != 68 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	i = 1
	Fn1603(m, b+4, g, i, i, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = Fn1802(m, j, k)
	a = m.M
	if J == 0 {
		g = k
		u = j
		goto h
	}
	w = k
	h = j
g:
	c = Fn1857(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if uint32(w) <= uint32(c) {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn1867(m, h)
	a = m.M
	y = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	P = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
a:
	m.G0 = b + 16
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != -1 {
		goto b
	}
	if p&255 != 3 {
		goto b
	}
	z = base.I32_wrap_i64(int64(uint64(p) >> 32))
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.T0[L].(func(*base.Module, int32))(m, z)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(E)+12))
	N = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, r, 1127420, 17)
	a = m.M
	if N != 0 {
		goto n
	}
	if F&1 != 0 {
		goto c
	}
	O = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, r, 1127437, 88)
	a = m.M
	if O == 0 {
		goto c
	}
n:
	B = 1
	if 0 < l {
		C = B
		goto d
	}
	o = B
e:
	m.G0 = d + 16
	return o
f:
	Fn27(m, 1, 512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = base.I64_extend_i32_u(v) << 32
	if g == 0 {
		goto a
	}
	Fn1867(m, u)
	a = m.M
	goto a
l:
	x = Fn1870(m, h, c)
	a = m.M
	if x != 0 {
		y = x
		goto m
	}
	Fn27(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1868(m, base.I32_wrap_i64(p))
	a = m.M
	o = C
	goto e
c:
	n = 0
	if l <= n {
		o = n
		goto e
	}
	C = n
	goto d
}
func Fn1639(m *base.Module) int32 {
	a := m.M
	var o, d, e, p, q, r, s, g, j, h, b int32
	var k, t, c, i, f, l, n int64
	_ = q
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if 2 < uint32(e) {
		goto b
	}
	if e == 2 {
		goto c
	}
	p = Fn1640(m, e)
	a = m.M
	h = p
a:
	b = Fn1865(m, 24)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1127181
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	m.G0 = d + 16
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1632(m, 24, 4)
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
b:
	g = e + -8
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	if j < 0 {
		goto e
	}
	h = g
	goto a
c:
	k = *(*int64)(unsafe.Add(a, _consts[22]))
	if k != 0 {
		n = k
		goto g
	}
	t = *(*int64)(unsafe.Add(a, _consts[23]))
	c = t
h:
	if c == -1 {
		goto f
	}
	q = 0
	i = c + 1
	f = *(*int64)(unsafe.Add(a, _consts[23]))
	r = base.B2i32(f == c)
	if f == c {
		goto i
	}
	l = f
j:
	*(*int64)(unsafe.Add(a, _consts[23])) = l
	if r == 0 {
		c = f
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = i
	n = i
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	s = Fn1641(m, n, d+4)
	a = m.M
	h = s
	goto a
i:
	l = i
	goto j
}
func Fn1660(m *base.Module, l0 int32) {
	a := m.M
	var g, d, c, h, i, j, k, l, n, o, p, q, r, s, t, b int32
	var u, v, w, e int32
	var x, f int64
	_, _ = k, r
	g = m.G0
	d = g - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = Fn1764(m, h)
	a = m.M
	j = Fn1775(m, i)
	a = m.M
	if j == 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	if n == 1126152 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
b:
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if q != 0 {
		goto a
	}
	r = 0
	x = int64(*(*uint32)(unsafe.Add(a, _consts[25])))
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	if s == 1126152 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
c:
	f = 32
	*(*int64)(unsafe.Add(a, uint32(d))) = x << (uint(f) % 64)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(298))<<(uint(f)%64) | base.I64_extend_i32_u(d)
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1049778
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1128420
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn1631(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(c)+12))
		Fn1868(m, w)
		a = m.M
	}
	if c == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + -1
	if e == 1 {
		Fn1868(m, c)
		a = m.M
	}
d:
	m.G0 = d + 16
	return
}
func Fn1681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, e, b, n, c, o, f, g, p, q, h, r, s, t, u, d int32
	var v, i, j, w, x, k, y, z, A int32
	var B, C int64
	_, _ = r, y
	l = m.G0
	e = 144
	b = l - e
	m.G0 = b
	base.MemoryFill(m, b, int32(0), e)
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[34]))
	f = Fn1813(m, l2, c+12, 1136664, o)
	a = m.M
	g = -1
	if f != g {
		p = *(*int32)(unsafe.Add(a, _consts[35]))
		q = Fn1795(m, f, p, b, 1)
		a = m.M
		h = q
	} else {
		*(*int32)(unsafe.Add(a, _consts[25])) = 44
		h = g
	}
	m.G0 = c + 16
	if h != -1 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+24))
		if t&61440 == 40960 {
			u = m.G0
			d = u - 16
			m.G0 = d
			v = *(*int32)(unsafe.Add(a, _consts[34]))
			i = Fn1813(m, l2, d+12, 1136664, v)
			a = m.M
			j = -1
			if i != j {
				w = *(*int32)(unsafe.Add(a, _consts[35]))
				x = Fn1796(m, i, w)
				a = m.M
				k = x
			} else {
				*(*int32)(unsafe.Add(a, _consts[25])) = 44
				k = j
			}
			m.G0 = d + 16
			if k != -1 {
				A = 255
				*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
			} else {
				y = 0
				C = int64(*(*uint32)(unsafe.Add(a, _consts[25])))
				z = *(*int32)(unsafe.Add(a, _consts[26]))
				if z == 1126152 {
				} else {
					*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
				}
				*(*int64)(unsafe.Add(a, uint32(l0))) = C << 32
			}
		} else {
			Fn1682(m, l0, 0, b, l2)
			a = m.M
		}
	} else {
		r = 0
		B = int64(*(*uint32)(unsafe.Add(a, _consts[25])))
		s = *(*int32)(unsafe.Add(a, _consts[26]))
		if s == 1126152 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
		}
		*(*int64)(unsafe.Add(a, uint32(l0))) = B << 32
	}
	m.G0 = b + 144
	return
}
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, d, h, i, j, k, e, l, n, o, p, q int32
	f = m.G0
	b = f - 160
	m.G0 = b
	Fn1655(m, b+8, l1, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch d & 255 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	e = j
b:
	if e&255 != 0 {
		goto c
	}
	l = 255
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(l)
a:
	m.G0 = b + 160
	return
h:
	p = 255
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto a
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o == 0 {
		goto h
	}
	goto c
d:
	n = 511
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	goto a
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = k
	goto b
e:
	e = int32(uint32(d) >> 8)
	goto b
}
func Fn1694(m *base.Module, l0 int32) {
	a := m.M
	var r, c, s, t, g, h, u, v, w, i, x, j, e, k, b, f int32
	var l, y, z, n, o, p, A, q, B, C, D, E, d int32
	_ = t
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	if s != 0 {
		goto b
	}
d:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = -1
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	if g != 0 {
		goto e
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[39]))
	if u == h {
		i = h
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn1868(m, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[36]))
	i = w + 1
f:
	x = 0
	*(*int64)(unsafe.Add(a, _consts[39])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[36])) = i
	*(*int32)(unsafe.Add(a, _consts[37])) = x
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(j) < 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 2
	e = j + -8
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if k != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f == 0 {
		goto c
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(l)
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == l {
		goto c
	}
	Fn1867(m, f)
	a = m.M
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if z == 2 {
		goto g
	}
	if b == -1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + -1
	if n != 1 {
		goto a
	}
	Fn1867(m, b)
	a = m.M
a:
	m.G0 = c + 16
	return
b:
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(d+15)
	Fn92(m, 1050220, d, 1127948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto b
e:
	o = 0
	p = g + -1
	*(*int32)(unsafe.Add(a, _consts[37])) = p
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	q = A + p<<3
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[36])) = o
	m.T0[B].(func(*base.Module, int32))(m, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[36]))
	if D == o {
		goto d
	}
	goto h
g:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, e, g, c, y, f, k, o, z, d, A, l, p, B, C, D int32
	var E, q, n, h, F, b, r, G, s, H, i int32
	var j, t, u, v, w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	if l2 != 0 {
		goto c
	}
	i = 0
a:
	m.G0 = e + 16
	return i
c:
	g = l1
	c = l2
d:
	y = m.G0
	f = y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	k = Fn1785(m, 2, f+8, 1, f+4)
	a = m.M
	if k == 0 {
		goto e
	}
	if k == 76 {
		goto f
	}
	o = k
g:
	*(*int32)(unsafe.Add(a, _consts[25])) = o
	d = -1
h:
	m.G0 = f + 16
	if d != -1 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	if A == 1126152 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
j:
	l = 0
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(l)
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if D != 0 {
		q = g
		n = c
		goto b
	}
	r = e + 8
k:
	v = *(*int64)(unsafe.Add(a, uint32(r)))
	w = 255
	if v&w != w {
		goto l
	}
	i = 0
	goto a
m:
	h = 1128664
	F = m.G0
	b = F - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto n
	}
	if uint32(c) < uint32(c) {
		goto o
	}
	j = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i = 0
	goto a
b:
	if n != 0 {
		g = q
		c = n
		goto d
	}
	goto q
i:
	E = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto r
	}
	r = 1127384
	goto k
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = z
	goto h
f:
	o = 8
	goto g
r:
	if uint32(c) < uint32(d) {
		goto m
	}
	q = g + d
	n = c - d
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	u = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	t = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G != 3 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[H].(func(*base.Module, int32))(m, s)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	i = 1
	goto a
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, g, w, S, c, e, x, h, i, f, y, z, A, j, B int32
	var C, D, E, F, T, U, G, k, d, H, I, J, K, V, l, n int32
	var L, W, o, X, Y, p, q, Z, r, N, O, aa, ab, s, t, ac int32
	var u, P, Q, ad, v int32
	R = m.G0
	b = R - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	if w&67108864 != 0 {
		goto c
	}
	S = m.G0
	c = S - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	x = e >> 31
	h = e ^ x - x
	if uint32(h) < 1000 {
		k = 10
		d = h
		goto d
	}
	i = 10
	f = h
e:
	y = c + 6 + i
	z = -4
	A = 10000
	j = base.I32_div_u_s(f, A)
	B = f - j*A
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	F = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(F)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((B-E*D)&C<<(uint(F)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(y+-2))) = uint16(U)
	G = i + z
	if 9999999 < uint32(f) {
		i = G
		f = j
		goto e
	}
	k = G
	d = j
d:
	if 9 < uint32(d) {
		goto f
	}
	l = d
	n = k
g:
	if e == 0 {
		goto h
	}
	if l == 0 {
		o = n
		goto i
	}
h:
	L = n + -1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+L))) = uint8(W)
	o = L
i:
	X = Fn109(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+o, 10-o)
	a = m.M
	m.G0 = c + 16
	v = X
a:
	m.G0 = b + 16
	return v
c:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	s = 0
	t = ab
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+7))) = uint8(ac)
	u = s + -1
	P = int32(uint32(t) >> 4)
	if P != 0 {
		s = u
		t = P
		goto j
	}
	Q = 8
	ad = Fn109(m, l1, 1, 1074381, 2, b+Q+u+Q, 0-u)
	a = m.M
	v = ad
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 0
	q = Y
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+p+7))) = uint8(Z)
	r = p + -1
	N = int32(uint32(q) >> 4)
	if N != 0 {
		p = r
		q = N
		goto k
	}
	O = 8
	aa = Fn109(m, l1, 1, 1074381, 2, b+O+r+O, 0-r)
	a = m.M
	v = aa
	goto a
f:
	H = k + -2
	I = 65535
	J = 100
	K = base.I32_div_u_s(d&I, J)
	V = int32(*(*uint16)(unsafe.Add(a, uint32((d-K*J)&I<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+H))) = uint16(V)
	l = K
	n = H
	goto g
}
func Fn1727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn27(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn1617(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn1729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, u, Q, c, e, g, f, v, w, x, h, y, z, A, B int32
	var C, R, S, D, i, d, E, F, G, H, T, j, k, I, U, l int32
	var J, V, W, n, o, X, p, K, L, Y, Z, q, r, aa, s, N int32
	var O, ab, t int32
	P = m.G0
	b = P - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 1000 {
		i = 10
		d = e
		goto d
	}
	g = 10
	f = e
e:
	v = c + 6 + g
	w = -4
	x = 10000
	h = base.I32_div_u_s(f, x)
	y = f - h*x
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(S)
	D = g + w
	if 9999999 < uint32(f) {
		g = D
		f = h
		goto e
	}
	i = D
	d = h
d:
	if 9 < uint32(d) {
		goto f
	}
	j = d
	k = i
g:
	if e == 0 {
		goto h
	}
	if j == 0 {
		l = k
		goto i
	}
h:
	I = k + -1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+I))) = uint8(U)
	l = I
i:
	J = 1
	V = Fn109(m, l1, J, J, 0, c+6+l, 10-l)
	a = m.M
	m.G0 = c + 16
	t = V
a:
	m.G0 = b + 16
	return t
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 0
	r = Z
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+q+7))) = uint8(aa)
	s = q + -1
	N = int32(uint32(r) >> 4)
	if N != 0 {
		q = s
		r = N
		goto j
	}
	O = 8
	ab = Fn109(m, l1, 1, 1074381, 2, b+O+s+O, 0-s)
	a = m.M
	t = ab
	goto a
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 0
	o = W
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+n+7))) = uint8(X)
	p = n + -1
	K = int32(uint32(o) >> 4)
	if K != 0 {
		n = p
		o = K
		goto k
	}
	L = 8
	Y = Fn109(m, l1, 1, 1074381, 2, b+L+p+L, 0-p)
	a = m.M
	t = Y
	goto a
f:
	E = i + -2
	F = 65535
	G = 100
	H = base.I32_div_u_s(d&F, G)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((d-H*G)&F<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+E))) = uint16(T)
	j = H
	k = E
	goto g
}
func Fn1732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, j, k, l, e, n, c, o int32
	var f, p, q int64
	_ = l
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != -1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(d)+4))
		l = Fn91(m, b+16, 1125788, j, k)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		f = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b))) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l1))) = f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	c = Fn1865(m, 12)
	a = m.M
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		q = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1128404
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		m.G0 = b + 32
		return
	}
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, c, s, b, t, u, j, v, k, w, l, x, y, e, n, z int32
	var o, d int32
	var p, A, f, h, g, q, i, B int64
	_ = t
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	p = *(*int64)(unsafe.Add(a, _consts[22]))
	if p != 0 {
		i = p
		goto a
	}
	A = *(*int64)(unsafe.Add(a, _consts[23]))
	f = A
b:
	if f == -1 {
		goto c
	}
	t = 0
	h = f + 1
	g = *(*int64)(unsafe.Add(a, _consts[23]))
	u = base.B2i32(g == f)
	if g == f {
		goto d
	}
	q = g
e:
	*(*int64)(unsafe.Add(a, _consts[23])) = q
	if u == 0 {
		f = g
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[22])) = h
	i = h
a:
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	if i == B {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(j)
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = i
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	Fn1703(m, l0, c+8, l2, l3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = w + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l != 0 {
		goto i
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
i:
	m.G0 = c + 16
	return
j:
	z = m.G0
	o = 16
	d = z - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(d))) = 1126760
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(o)<<32 | base.I64_extend_i32_u(d)
	Fn92(m, 1050220, d+8, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 15
	n = 1125320
	Fn77(m, 0, e+8, n, e+12, n, 1126710, 65, 1126744)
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
	q = h
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k + 1
	goto h
}
func Fn1741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, v, b, g, n, w, o, p, x, y, z, c, d, A, h, q int32
	var B, f, i, r, s, C, t, u, j, k, D, E, F, G, H, l int32
	var I int32
	e = l1
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(e) < 128 {
		goto c
	}
	g = e&63 | -128
	n = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(g)
	w = n | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(w)
	c = 2
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(c) <= uint32(A-h) {
		l = h
		goto b
	}
	q = 1
	B = m.G0
	f = B - 16
	m.G0 = f
	i = c + h
	if uint32(c) <= uint32(i) {
		goto e
	}
	r = 0
	Fn27(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	c = 1
	goto a
d:
	o = int32(uint32(e) >> 12)
	p = n&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(g)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
		x = o | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
		c = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	y = o&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(y)
	z = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	c = 4
	goto a
b:
	if c == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, I+l, b+12, c)
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l + c
	m.G0 = b + 16
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = H
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 8
	u = s << 1
	if uint32(i) < uint32(u) {
		goto h
	}
	j = i
i:
	if uint32(j) < uint32(t) {
		goto j
	}
	k = j
k:
	Fn1617(m, f+4, s, C, k, q, q)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D != 1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = u
	goto i
j:
	k = t
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	m.G0 = f + 16
	goto g
}
func Fn1745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, e, f, l, g, h, n, o, p, d, q, i, r, j int32
	var s int32
	var t int64
	c = l1
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c)
		d = 1
	} else {
		e = c&63 | -128
		f = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			g = int32(uint32(c) >> 12)
			h = f&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(h)
				o = g&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(o)
				p = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(h)
				n = g | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(n)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(e)
			l = f | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(l)
			d = 2
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1703(m, b+8, q, b+4, d)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i == 255 {
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if r != 3 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			s = *(*int32)(unsafe.Add(a, uint32(j)+12))
			m.T0[s].(func(*base.Module, int32))(m, j)
			a = m.M
		}
		t = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
	}
	m.G0 = b + 16
	return base.B2i32(i != 255)
}
func Fn1751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, e, g, c, u, f, j, n, v, d, w, k, o, x, y, z int32
	var A, p, q, l, B, h, C, b int32
	var D, i, r, s int64
	t = m.G0
	e = t - 16
	m.G0 = e
	if l3 == 0 {
		goto a
	}
	g = l2
	c = l3
c:
	u = m.G0
	f = u - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	j = Fn1785(m, 2, f+8, 1, f+4)
	a = m.M
	if j == 0 {
		goto d
	}
	if j == 76 {
		goto e
	}
	n = j
f:
	*(*int32)(unsafe.Add(a, _consts[25])) = n
	d = -1
g:
	m.G0 = f + 16
	if d != -1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if w == 1126152 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 1126152
i:
	k = 0
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z != 0 {
		q = g
		l = c
		goto b
	}
	p = e + 8
j:
	D = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
k:
	m.G0 = e + 16
	return
l:
	h = 1128664
	C = m.G0
	b = C - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto m
	}
	if uint32(c) < uint32(c) {
		goto n
	}
	i = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(c) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto k
b:
	if l != 0 {
		g = q
		c = l
		goto c
	}
	goto a
p:
	if uint32(c) < uint32(d) {
		goto l
	}
	q = g + d
	l = c - d
	goto b
h:
	A = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto p
	}
	p = 1127384
	goto j
d:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = v
	goto g
e:
	n = 8
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	s = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	r = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, q, E, c, b, g, r, s, t, u, v, w, F, G, x int32
	var y, H, e, f, z, I, h, A, J, K, i, j, L, k, B, N int32
	var O, l, n, P, o, C, Q, p int32
	D = m.G0
	d = D - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q&33554432 != 0 {
		goto c
	}
	if q&67108864 != 0 {
		goto d
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto e
	}
	g = 1
	r = 10000
	s = base.I32_div_u_s(b, r)
	t = b - s*r
	u = 65535
	v = 100
	w = base.I32_div_u_s(t&u, v)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(g)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32((t-w*v)&u<<(uint(g)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(G)
	e = g
	f = s
a:
	if b == 0 {
		goto f
	}
	if f == 0 {
		h = e
		goto g
	}
f:
	z = e + -1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+z))) = uint8(I)
	h = z
g:
	A = 1
	J = Fn109(m, l1, A, A, 0, c+11+h, 5-h)
	a = m.M
	m.G0 = c + 16
	p = J
b:
	m.G0 = d + 16
	return p
d:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	l = 0
	n = O
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(d+12+l+3))) = uint8(P)
	o = l + -1
	C = int32(uint32(n)>>4) & 4095
	if C != 0 {
		l = o
		n = C
		goto h
	}
	Q = Fn109(m, l1, 1, 1074381, 2, d+12+o+4, 0-o)
	a = m.M
	p = Q
	goto b
c:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	i = 0
	j = K
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+i+3))) = uint8(L)
	k = i + -1
	B = int32(uint32(j)>>4) & 4095
	if B != 0 {
		i = k
		j = B
		goto i
	}
	N = Fn109(m, l1, 1, 1074381, 2, d+8+k+4, 0-k)
	a = m.M
	p = N
	goto b
e:
	if uint32(b) < 10 {
		e = 5
		f = b
		goto a
	}
	x = 100
	y = base.I32_div_u_s(b, x)
	H = int32(*(*uint16)(unsafe.Add(a, uint32((b-y*x)&65535<<1)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(H)
	e = 3
	f = y
	goto a
}
func Fn1770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, p, q, G, e, g, H, I, J, r, h int32
	var c, i, d, j, s, k, l, t, u, v, n, w, x, y, z, A int64
	var B, C, D, f int64
	o = l1
	E = m.G0
	b = E - 112
	m.G0 = b
	if 1 < uint32(o) {
		h = 28
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
		*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(o)
		F = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
		p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		if 999999999 < uint32(p) {
			h = 28
		} else {
			i = *(*int64)(unsafe.Add(a, uint32(l2)))
			if i < 0 {
				f = c
			} else {
				q = 0
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
				d = 0
				G = m.G0
				e = G - 96
				m.G0 = e
				if i|d == d {
					k = d
					l = d
					g = q
				} else {
					Fn1874(m, e, 1000000000, d, i, d)
					a = m.M
					j = *(*int64)(unsafe.Add(a, uint32(e)+8))
					s = *(*int64)(unsafe.Add(a, uint32(e)))
					if 0 <= j^0 {
						k = j
						l = s
						g = 0
					} else {
						k = j
						l = s
						g = 1
					}
				}
				*(*int64)(unsafe.Add(a, uint32(b))) = l
				*(*int32)(unsafe.Add(a, uint32(b+20))) = g
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
				m.G0 = e + 96
				t = -1
				u = 0
				v = *(*int64)(unsafe.Add(a, uint32(b)+8))
				n = u - v&1
				H = *(*int32)(unsafe.Add(a, uint32(b)+20))
				if base.B2i32(n^v != u)|base.B2i32(H != 0) != 0 {
					f = t
				} else {
					if n < 0 {
						f = t
					} else {
						w = -1
						x = *(*int64)(unsafe.Add(a, uint32(b)))
						y = x + base.I64_extend_i32_u(p)
						z = 0
						A = base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(x))) + n
						B = z - A&1
						if B < z {
							C = w
						} else {
							C = y
						}
						if B^A != 0 {
							D = w
						} else {
							D = C
						}
						f = D
					}
				}
			}
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
			I = Fn1790(m, b+64, b+24, 1, b+60)
			a = m.M
			J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
			if (I|J)&65535 != 0 {
				r = 58
			} else {
				r = 0
			}
			h = r
		}
	}
	m.G0 = b + 112
	return h
}
func Fn1794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, j, p, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2)>>25) & 15
	if 10 < uint32(e) {
		goto c
	}
	f = int32(1) << (uint(e) % 32)
	if f&1284 != 0 {
		goto d
	}
	if f&18 != 0 {
		l = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn1780(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = g
	c = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	d = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	k = d
i:
	l = k
	goto b
f:
	d = -4194626
	goto g
h:
	k = d | 4194625
	goto i
e:
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = Fn1787(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[25])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn1811(m *base.Module) {
	a := m.M
	var r, c, s, t, e, j, u, v, k, f, w, x, y, d, z, l int32
	var g, h, n, A, b, B, o, p, C, D, q, i int32
	_ = A
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if s&1 != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if t&1 != 0 {
		goto b
	}
	e = 3
g:
	j = Fn1781(m, e, c+8)
	a = m.M
	if j == 0 {
		goto h
	}
	if j != 8 {
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(u)
b:
	m.G0 = c + 16
	return
d:
	Fn1791(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1791(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn1865(m, k+1)
	a = m.M
	if f == 0 {
		goto d
	}
	w = Fn1782(m, e, f, k)
	a = m.M
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(y)
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	if d != z {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto j
	}
	g = 4
k:
	h = Fn1869(m, 8, g)
	a = m.M
	if h != 0 {
		goto l
	}
	i = -1
f:
	Fn1868(m, f)
	a = m.M
	if i != 0 {
		goto d
	}
i:
	e = e + 1
	goto g
e:
	b = f
a:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch B + -46 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	p = Fn1852(m, b)
	a = m.M
	if p != 0 {
		goto p
	}
	i = -1
	goto f
l:
	n = d << 3
	if n == 0 {
		goto q
	}
	base.MemoryCopy(m, h, l, n)
q:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	*(*int32)(unsafe.Add(a, _consts[43])) = h
	Fn1867(m, l)
	a = m.M
	goto e
j:
	g = d << 1
	goto k
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 0 {
		b = b + 1
		goto a
	}
	if o != 47 {
		goto o
	}
	b = b + 2
	goto a
n:
	b = b + 1
	goto a
p:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = d + 1
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	q = D + d<<3
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	i = C
	goto f
}
func Fn1812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, i, j, e, k, l, f, d, t, n, u, b, v, o int32
	var w, h, g, x, y, p int32
	var q int64
	_, _ = r, u
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	if c != s {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	j = 8
	if c != 0 {
		goto e
	}
	e = 4
f:
	q = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(e)
	k = base.I32_wrap_i64(q)
	if uint32(e|j) < 65536 {
		f = k
		goto g
	}
	if base.I32_wrap_i64(int64(uint64(q)>>32)) != 0 {
		goto h
	}
	l = k
i:
	f = l
g:
	d = Fn1865(m, f)
	a = m.M
	if d == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if t&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), f)
a:
	if d != 0 {
		goto j
	}
	return -1
c:
	b = l1
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch v + -46 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	w = Fn1857(m, b)
	a = m.M
	h = w + 1
	g = Fn1864(m, h)
	a = m.M
	if g == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, g, b, h)
d:
	if g != 0 {
		goto n
	}
	return -1
j:
	n = c << 3
	if n == 0 {
		goto o
	}
	base.MemoryCopy(m, d, i, n)
o:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = e
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	Fn1868(m, i)
	a = m.M
	goto c
e:
	e = c << 1
	goto f
h:
	l = -1
	goto i
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 0 {
		b = b + 1
		goto b
	}
	if o != 47 {
		goto m
	}
	b = b + 2
	goto b
l:
	b = b + 1
	goto b
n:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = c + 1
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	p = y + c<<3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	return x
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, d, ai, aj, h, B, ak, al, C, i, am, an, ao, ap, D, e int32
	var aq, E, F, ar, j, s, k, G, H, b, as, o, at, p, au, I int32
	var q, av, t, f, J, K, L, N, u, O, P, Q, v, R, S, aw int32
	var l, c, T, w, x, y, U, V, W, X, Y, z, r, ax, Z, aa int32
	var ay, ab, ac, az, n, g, ad, ae, A, af, ag int32
	ah = m.G0
	d = ah - 16
	m.G0 = d
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ai&1 != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if aj&1 != 0 {
		goto d
	}
	h = 3
i:
	B = Fn1781(m, h, d+8)
	a = m.M
	if B == 0 {
		goto j
	}
	if B != 8 {
		goto e
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(ak)
d:
	m.G0 = d + 16
	D = l0 + -1
k:
	e = D + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq == 47 {
		D = e
		goto k
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	if F == E {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	j = E
	s = F
	k = -1
m:
	G = 3
	H = ar + s<<(uint(G)%32)
	b = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	if b&G == 0 {
		f = b
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 0 {
		goto n
	}
	c = b - b
o:
	if k == -1 {
		goto p
	}
	if uint32(c) <= uint32(j) {
		n = j
		g = k
		goto c
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c != 0 {
		goto q
	}
	if T&255 != 47 {
		goto f
	}
q:
	w = 0
	if c == w {
		z = w
		goto g
	}
	x = e
	y = b
	U = c
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if V != W {
		goto s
	}
	X = 1
	Y = U + -1
	if Y != 0 {
		x = x + X
		y = y + X
		U = Y
		goto r
	}
	z = w
g:
	if z != 0 {
		n = j
		g = k
		goto c
	}
	if c == 0 {
		ab = T
		goto t
	}
	r = c
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+r))))
	if ax != 47 {
		aa = r
		goto v
	}
	Z = r + -1
	if Z != 0 {
		r = Z
		goto u
	}
	aa = 0
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e+aa))))
	ab = ay
t:
	ac = ab & 255
	if ac == 47 {
		goto f
	}
	if ac != 0 {
		n = j
		g = k
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	az = *(*int32)(unsafe.Add(a, uint32(H+-4)))
	n = c
	g = az
c:
	ad = s + -1
	if ad != 0 {
		j = n
		s = ad
		k = g
		goto m
	}
	if g != -1 {
		goto w
	}
l:
	*(*int32)(unsafe.Add(a, _consts[25])) = 44
	return -1
h:
	Fn1810(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1810(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if al != 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Fn1864(m, C+1)
	a = m.M
	if i == 0 {
		goto h
	}
	am = Fn1782(m, h, i, C)
	a = m.M
	if am != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(i+an))) = uint8(ao)
	ap = Fn1812(m, h, i)
	a = m.M
	Fn1867(m, i)
	a = m.M
	if ap != 0 {
		goto h
	}
x:
	h = h + 1
	goto i
w:
	ae = e + n + -1
y:
	A = ae + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if af == 47 {
		ae = A
		goto y
	}
	if af != 0 {
		goto z
	}
	ag = 1060555
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	return g
b:
	c = l - b
	goto o
a:
	J = f + -5
	K = f + -4
B:
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto B
	}
	Q = N
	v = u
C:
	R = 1
	S = Q + R
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		Q = S
		v = v + R
		goto C
	}
	l = S
	goto b
n:
	o = b + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 0 {
		l = o
		goto b
	}
	p = b + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		l = p
		goto b
	}
	I = 3
	q = b + I
	if q&I == 0 {
		f = q
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av == 0 {
		l = q
		goto b
	}
	t = b + 4
	if t&3 != 0 {
		l = t
		goto b
	}
	f = t
	goto a
s:
	z = V - W
	goto g
z:
	ag = A
	goto A
}
func Fn1833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, e, k, N, s, t, l, u, O, P, v, Q, R, w, f int32
	var n, S, x, y, o, z, A, b, B, C, D, T, g, U, V, E int32
	var p, F, G, H, h, W, X, c, I, i, q, Y, J, K, r, j int32
	_, _ = U, X
	L = m.G0
	d = L - 16
	m.G0 = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch e&2147483647 + -2147483646 {
	case 0:
		t = 6
		goto d
	case 1:
		goto h
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = base.B2i32(k == e)
	if k == e {
		goto i
	}
	s = k
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if N == 0 {
		goto g
	}
	l = 0
k:
	if l != 10 {
		j = l
		goto b
	}
	u = -100
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == v {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	w = u + 2
	if w != 0 {
		u = w
		goto l
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch f&2147483647 + -2147483646 {
	case 0:
		y = 6
		goto e
	case 1:
		goto m
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = base.B2i32(n == f)
	if n == f {
		goto n
	}
	x = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if S == 0 {
		goto a
	}
	o = 0
p:
	if o != 10 {
		j = o
		goto b
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 2147483647
	if z&A != A {
		goto c
	}
r:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == b {
		goto s
	}
	B = b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	if b != b {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == z {
		goto u
	}
	D = C
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	T = m.G0
	g = T - 16
	m.G0 = g
	U = Fn1831(m, 1, g+12)
	a = m.M
	if l1 == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 999999999 < uint32(V) {
		h = 28
		goto x
	}
w:
	E = 0
	p = Fn1859(m, l0, -1, 1131880, l1, 2)
	a = m.M
	F = E - p
	if p&-17 != -27 {
		goto y
	}
	G = F
z:
	if p != -73 {
		goto A
	}
	H = F
B:
	h = H
x:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = Fn1831(m, W, 0)
	a = m.M
	m.G0 = g + 16
C:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == c {
		goto D
	}
	I = c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	if c != c {
		goto C
	}
	if h == 0 {
		goto c
	}
	if h != 27 {
		j = h
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch i&2147483647 + -2147483646 {
	case 0:
		K = 6
		goto f
	case 1:
		goto F
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = base.B2i32(q == i)
	if q == i {
		goto G
	}
	J = q
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	if Y == 0 {
		goto c
	}
	r = 0
I:
	if r == 10 {
		goto q
	}
	j = r
b:
	m.G0 = d + 16
	return j
d:
	l = t
	goto k
h:
	t = 10
	goto d
i:
	s = e + 1
	goto j
e:
	o = y
	goto p
m:
	y = 10
	goto e
n:
	x = f + 1
	goto o
s:
	B = b + 1
	goto t
u:
	D = -1
	goto v
y:
	G = E
	goto z
A:
	H = G
	goto B
D:
	I = c + -1
	goto E
f:
	r = K
	goto I
F:
	K = 10
	goto f
G:
	J = i + 1
	goto H
}
func Fn1838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, h, q, i, r, G, H, s, I, J, t, j, u, k, l int32
	var b, v, w, x, y, K, e, L, N, z, n, A, B, C, f, O int32
	var P, c, D, o, E, p, g int32
	_, _ = L, P
	F = m.G0
	d = F - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto d
	}
	q = 2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if h != 0 {
		goto f
	}
	i = 0
g:
	if i != 10 {
		g = i
		goto b
	}
	r = -100
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == s {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	t = r + 2
	if t != 0 {
		r = t
		goto h
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto i
	}
	u = 2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if j != 0 {
		goto k
	}
	k = 0
l:
	if k != 10 {
		g = k
		goto b
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto c
	}
n:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == b {
		goto o
	}
	v = b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if b != b {
		goto n
	}
	w = l | -2147483648
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == l {
		goto q
	}
	y = x
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	K = m.G0
	e = K - 16
	m.G0 = e
	L = Fn1831(m, 1, e+12)
	a = m.M
	if l1 == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 999999999 < uint32(N) {
		f = 28
		goto t
	}
s:
	z = 0
	n = Fn1859(m, l0, w, 1131880, l1, 2)
	a = m.M
	A = z - n
	if n&-17 != -27 {
		goto u
	}
	B = A
v:
	if n != -73 {
		goto w
	}
	C = A
x:
	f = C
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = Fn1831(m, O, 0)
	a = m.M
	m.G0 = e + 16
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == c {
		goto z
	}
	D = c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	if c != c {
		goto y
	}
	if f == 0 {
		goto c
	}
	if f != 27 {
		g = f
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto B
	}
	E = 2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if o != 0 {
		goto D
	}
	p = 0
E:
	if p == 10 {
		goto m
	}
	g = p
b:
	m.G0 = d + 16
	return g
d:
	q = h
	goto e
f:
	i = 10
	goto g
i:
	u = j
	goto j
k:
	k = 10
	goto l
o:
	v = b + 1
	goto p
q:
	y = w
	goto r
u:
	B = z
	goto v
w:
	C = B
	goto x
z:
	D = c + -1
	goto A
B:
	E = o
	goto C
D:
	p = 10
	goto E
}

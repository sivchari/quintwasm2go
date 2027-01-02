package p12

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p11"
	"math"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, n, e, o, t, u, b, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, i, v, j, c, k, w, x, p, y int32
	var z, A, B, C, D, E, F, G, q, l, H, I, J, r, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, au int32
	var f, av, aw, g, ax int32
	var s, d, ac, h int64
	ad = m.G0
	n = 16
	e = ad - n
	m.G0 = e
	o = int32(uint32(l0) >> 24)
	t = int32(uint32(l0) >> (uint(n) % 32))
	u = int32(uint32(l0) >> 8)
	if l0&255 != n {
		X = l0
		Y = o
		Z = t
		aa = u
		goto d
	}
	b = Fn1865(m, 64)
	a = m.M
	if b == 0 {
		goto e
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ae)
	af = 15
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(af)
	ag = 14
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ag)
	ah = 13
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ah)
	ai = 12
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ai)
	aj = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aj)
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(ak)
	al = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(al)
	am = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(am)
	an = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(an)
	ao = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ao)
	ap = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ap)
	aq = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aq)
	ar = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ar)
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(as)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(at)
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	v = 255
	j = i & v
	if j == v {
		goto f
	}
	switch j {
	default:
		c = 16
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
a:
	k = 255
	w = t & k
	x = int32(uint32(c)>>16)&k - w
	p = 31
	y = x >> (uint(p) % 32)
	z = x ^ y - y
	A = u & k
	B = int32(uint32(c)>>8)&k - A
	C = B >> (uint(p) % 32)
	D = B ^ C - C
	E = int32(uint32(c)>>24) - o
	F = E >> (uint(p) % 32)
	G = E ^ F - F
	q = 4
	s = base.I64_extend_i32_u(z*z+D*D+G*G)<<32 | base.I64_extend_i32_u(i&-256) | base.I64_extend_i32_u(j)
w:
	l = *(*int32)(unsafe.Add(a, uint32(b+q)))
	H = l & 255
	switch H {
	default:
		d = 68719476736
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 12:
		goto I
	case 13:
		goto J
	case 14:
		goto K
	case 15:
		goto L
	case 16:
		goto M
	}
b:
	I = 255
	J = base.I32_wrap_i64(int64(uint64(d)>>48))&I - w
	r = 31
	K = J >> (uint(r) % 32)
	L = J ^ K - K
	N = base.I32_wrap_i64(int64(uint64(d)>>40))&I - A
	O = N >> (uint(r) % 32)
	P = N ^ O - O
	Q = base.I32_wrap_i64(int64(uint64(d)>>56)) - o
	R = Q >> (uint(r) % 32)
	S = Q ^ R - R
	T = L*L + P*P + S*S
	ac = 32
	if uint32(T) < uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(ac)%64)))) {
		goto N
	}
	h = s
O:
	U = q + 4
	if U != 64 {
		q = U
		s = h
		goto w
	}
	Fn1868(m, b)
	a = m.M
	V = base.I32_wrap_i64(h)
	W = 255
	if V&W == W {
		goto c
	}
	X = V
	Y = int32(uint32(base.I32_wrap_i64(h)) >> 24)
	Z = base.I32_wrap_i64(int64(uint64(h) >> 16))
	aa = base.I32_wrap_i64(int64(uint64(h) >> 8))
d:
	ab = 16
	m.G0 = e + ab
	return Y<<24 | Z<<(uint(ab)%32)&16711680 | aa<<8&65280 | X&255
P:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(10))<<32 | base.I64_extend_i32_u(e+4)
	aw = m.G0
	g = aw - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1059443
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1065784
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1632(m, 64, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn80(m, 1070412, 43, 1065844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1868(m, b)
	a = m.M
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(10))<<32 | base.I64_extend_i32_u(e+4)
	au = m.G0
	f = au - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1059443
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1065784
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	if j != 16 {
		goto P
	}
	c = i
	goto a
u:
	c = -240
	goto a
t:
	c = -65520
	goto a
s:
	c = -16711920
	goto a
r:
	c = -10724336
	goto a
q:
	c = 16776976
	goto a
p:
	c = 16711696
	goto a
o:
	c = 65296
	goto a
n:
	c = 2139062032
	goto a
m:
	c = -437918448
	goto a
l:
	c = -842203120
	goto a
k:
	c = -855585520
	goto a
j:
	c = -301989872
	goto a
i:
	c = 13487376
	goto a
h:
	c = 13434896
	goto a
g:
	c = 52496
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	if H != 16 {
		goto Q
	}
	d = base.I64_extend_i32_u(l) << 32
	goto b
L:
	d = -1030792151040
	goto b
K:
	d = -281406257233920
	goto b
J:
	d = -71777149853368320
	goto b
I:
	d = -46060672391315456
	goto b
H:
	d = 72056563245776896
	goto b
G:
	d = 71776187780694016
	goto b
F:
	d = 280444184559616
	goto b
E:
	d = 9187201471555305472
	goto b
D:
	d = -1880845412475076608
	goto b
C:
	d = -3617234856989163520
	goto b
B:
	d = -3674711827331153920
	goto b
A:
	d = -1297036623963226112
	goto b
z:
	d = 57927838828855296
	goto b
y:
	d = 57702438945161216
	goto b
x:
	d = 225468603170816
	goto b
N:
	h = base.I64_extend_i32_u(T)<<(uint(ac)%64) | base.I64_extend_i32_u(l)
	goto O
}
func Fn69(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, d, f, aE, aF, aG, g, h, i int32
	var e, aH, aI, aJ, aK, aL, aM, aN, aO, aP, b int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch k {
	default:
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = *(*int32)(unsafe.Add(a, uint32(n)+12))
		p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 1066040, 5)
		a = m.M
		b = p
	case 1:
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		s = *(*int32)(unsafe.Add(a, uint32(r)+12))
		t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 1066045, 3)
		a = m.M
		b = t
	case 2:
		u = *(*int32)(unsafe.Add(a, uint32(l1)))
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		w = *(*int32)(unsafe.Add(a, uint32(v)+12))
		x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 1066048, 5)
		a = m.M
		b = x
	case 3:
		y = *(*int32)(unsafe.Add(a, uint32(l1)))
		z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		A = *(*int32)(unsafe.Add(a, uint32(z)+12))
		B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 1066053, 6)
		a = m.M
		b = B
	case 4:
		C = *(*int32)(unsafe.Add(a, uint32(l1)))
		D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		E = *(*int32)(unsafe.Add(a, uint32(D)+12))
		F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 1066059, 4)
		a = m.M
		b = F
	case 5:
		G = *(*int32)(unsafe.Add(a, uint32(l1)))
		H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		I = *(*int32)(unsafe.Add(a, uint32(H)+12))
		J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 1066063, 7)
		a = m.M
		b = J
	case 6:
		K = *(*int32)(unsafe.Add(a, uint32(l1)))
		L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		N = *(*int32)(unsafe.Add(a, uint32(L)+12))
		O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 1066070, 4)
		a = m.M
		b = O
	case 7:
		P = *(*int32)(unsafe.Add(a, uint32(l1)))
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
		S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 1066074, 5)
		a = m.M
		b = S
	case 8:
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 1066079, 11)
		a = m.M
		b = W
	case 9:
		X = *(*int32)(unsafe.Add(a, uint32(l1)))
		Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 1066090, 9)
		a = m.M
		b = aa
	case 10:
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 1066099, 11)
		a = m.M
		b = ae
	case 11:
		af = *(*int32)(unsafe.Add(a, uint32(l1)))
		ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 1066110, 12)
		a = m.M
		b = ai
	case 12:
		aj = *(*int32)(unsafe.Add(a, uint32(l1)))
		ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
		am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 1066122, 10)
		a = m.M
		b = am
	case 13:
		an = *(*int32)(unsafe.Add(a, uint32(l1)))
		ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
		aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 1066132, 13)
		a = m.M
		b = aq
	case 14:
		ar = *(*int32)(unsafe.Add(a, uint32(l1)))
		as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		at = *(*int32)(unsafe.Add(a, uint32(as)+12))
		au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, 1066145, 10)
		a = m.M
		b = au
	case 15:
		av = *(*int32)(unsafe.Add(a, uint32(l1)))
		aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
		ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, 1066155, 11)
		a = m.M
		b = ay
	case 16:
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 3
		az = *(*int32)(unsafe.Add(a, uint32(l1)))
		aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
		aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, 1066200, 9)
		a = m.M
		aD = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aD)
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aC)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		d = 1
		f = 1066168
		aE = Fn102(m, c+8, 1066209, d, l0+d, f)
		a = m.M
		aF = Fn102(m, aE, 1066210, d, l0+2, f)
		a = m.M
		aG = Fn102(m, aF, 1066211, d, c+4, 1066184)
		a = m.M
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		i = g | h
		if g != d {
			b = i
		} else {
			if h&1 != 0 {
				b = i
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(aG)))
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
				if aH&128 != 0 {
					aM = *(*int32)(unsafe.Add(a, uint32(e)))
					aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
					aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
					aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, 1068996, 1)
					a = m.M
					b = aP
				} else {
					aI = *(*int32)(unsafe.Add(a, uint32(e)))
					aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
					aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
					aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, 1069373, 2)
					a = m.M
					b = aL
				}
			}
		}
	}
	m.G0 = c + 16
	return b & 1
}
func Fn79(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, y, G, an, H, I, J, ao, K, h, n, f, L, N int32
	var O, P, ap, Q, R, s, t, aq, S, ar, T, as, at, U, au, V int32
	var W, X, z, Y, av, aw, u, v, A, Z, w, g, c, ax, ay, B int32
	var o, az, aa, ab, ac, ad, ae, aA, af, C, D, aB, p, aC, aD, ag int32
	var ah, aE, i, j, k, l, aF int32
	var E, d, F, e, ai, aj, ak, al, q, r, aG int64
	_, _, _ = ao, ap, au
	x = 0
	E = 0
	am = m.G0
	b = am - 1136
	m.G0 = b
	d = base.I64_reinterpret_f64(l1)
	F = d & 4503599627370495
	y = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if y != 0 {
		goto e
	}
	e = d << 1 & 9007199254740990
f:
	ai = e & 1
	G = 2
	an = base.B2i32(F == 0)
	if F == 0 {
		goto g
	}
	H = 3
h:
	aj = d & 9218868437227405312
	if aj == 0 {
		goto i
	}
	I = 4
j:
	if aj == 9218868437227405312 {
		goto k
	}
	J = I
l:
	switch J {
	default:
		q = e
		h = G
		n = x
		r = E
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	}
b:
	f = l3 & 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+1128)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1130)) = uint8(h)
	if 1 < uint32(h&255) {
		goto q
	}
	L = base.I32_extend16_s(n)
	if L < 0 {
		goto r
	}
	N = 5
s:
	O = N * L
	if uint32(O) < 16064 {
		goto t
	}
	Fn92(m, 1068942, 75, 1068980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = F | 4503599627370496
	goto f
p:
	ao = base.B2i32(e == 4503599627370496)
	if e == 4503599627370496 {
		goto u
	}
	ak = e << 1
v:
	if e == 4503599627370496 {
		goto w
	}
	al = 1
x:
	if e == 4503599627370496 {
		goto y
	}
	K = -1076
z:
	q = ak
	h = base.I32_wrap_i64(ai) ^ 1
	n = K + y
	r = al
	goto b
o:
	q = e
	h = base.I32_wrap_i64(ai) ^ 1
	n = y + -1075
	r = 1
	goto b
n:
	q = e
	h = 4
	n = x
	r = E
	goto b
m:
	q = e
	h = 3
	n = x
	r = E
	goto b
g:
	H = G
	goto h
i:
	I = H
	goto j
k:
	J = an
	goto l
u:
	ak = 18014398509481984
	goto v
w:
	al = 2
	goto x
y:
	K = -1077
	goto z
a:
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = l
	aF = Fn84(m, l0, b+1088)
	a = m.M
	m.G0 = b + 1136
	return aF
t:
	au = base.B2i32(d < 0)
	if d < 0 {
		goto A
	}
	V = 1
B:
	if d < 0 {
		goto C
	}
	W = 1068932
D:
	X = int32(uint32(O)>>4) + 21
	if -1 < base.I32_extend16_s(l3) {
		goto E
	}
	z = -32768
F:
	Fn81(m, b+1040, b+1104, b+16, X, z)
	a = m.M
	Y = base.I32_extend16_s(z)
	av = *(*int32)(unsafe.Add(a, uint32(b)+1040))
	if av == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = aw
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aG
H:
	if l2 != 0 {
		goto I
	}
	u = V
J:
	if l2 != 0 {
		goto K
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 63))
L:
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+1096)))
	if A <= Y {
		goto M
	}
	Z = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(b)+1088))
	g = *(*int32)(unsafe.Add(a, uint32(b)+1092))
	c = b + 1040
	if g == 0 {
		goto N
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(ax) <= 48 {
		goto O
	}
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ay)
	B = base.I32_extend16_s(A)
	if B < 1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	o = A & 65535
	if uint32(o) < uint32(g) {
		goto Q
	}
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o - g
	if f != 0 {
		goto R
	}
	p = 2
c:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = v
	j = aD
	k = aC
	l = u
	goto a
q:
	P = h + -2
	if P&255 == 0 {
		goto S
	}
	ap = base.B2i32(d < 0)
	if d < 0 {
		goto T
	}
	Q = 1068932
U:
	if d < 0 {
		goto V
	}
	R = 1
W:
	if l2 != 0 {
		goto X
	}
	s = R
Y:
	if l2 != 0 {
		goto Z
	}
	t = base.I32_wrap_i64(int64(uint64(d) >> 63))
aa:
	if P&255 != 2 {
		goto ab
	}
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1040)) = uint16(aq)
	if l3&65535 != 0 {
		goto ac
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 1068939
	i = t
	j = b + 1040
	k = S
	l = s
	goto a
r:
	N = -12
	goto s
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = f
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1052)) = uint16(at)
	U = 2
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 1068940
	i = t
	j = b + 1040
	k = U
	l = s
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 1068936
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1040)) = uint16(as)
	i = t
	j = b + 1040
	k = 1
	l = s
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 1068933
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1040)) = uint16(ar)
	T = 1
	i = 0
	j = b + 1040
	k = T
	l = T
	goto a
T:
	Q = 1068931
	goto U
V:
	R = 1068931
	goto W
X:
	s = Q
	goto Y
Z:
	t = 1
	goto aa
A:
	V = 1068931
	goto B
C:
	W = 1068931
	goto D
E:
	z = 0 - l3
	goto F
G:
	Fn82(m, b+1088, b+1104, b+16, X, Y)
	a = m.M
	goto H
I:
	u = W
	goto J
K:
	v = 1
	goto L
M:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1040)) = uint16(ag)
	if l3&65535 != 0 {
		goto ad
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 1068939
	i = v
	j = b + 1040
	k = ah
	l = u
	goto a
O:
	Fn80(m, 1071108, 31, 1071140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn80(m, 1071056, 33, 1071092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(aB)
	p = 4
	goto c
Q:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1070666
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	C = g - o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w + o
	if uint32(C) < uint32(f) {
		goto ae
	}
	p = 3
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1070666
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aA)
	D = f
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aa)
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1068940
	ac = ab - B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	ad = 3
	if uint32(f) <= uint32(g) {
		p = ad
		goto c
	}
	ae = f - g
	if uint32(ae) <= uint32(ac) {
		p = ad
		goto c
	}
	D = ae + B
	goto d
ae:
	D = f - C
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = f
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1052)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 1068940
	i = v
	j = b + 1040
	k = ag
	l = u
	goto a
}
func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ba, o, bb, ab, ac, J, K, bc, L, c, bd, be, bf, ad, ae, bg int32
	var af, ag, bh, ah, ai, bi, aj, bj, g, bk, ak, al, j, p, e, am int32
	var b, bl, f, bm, an, s, ao, ap, q, N, t, O, aq, P, C, Q int32
	var bn, bo, ar, bp, as, u, bq, at, au, D, R, br, av, aw, bs, bt int32
	var ax, ay, bu, az, aA, S, E, k, v, aB, aC, bv, h, aD, F, T int32
	var bw, aE, aF, bx, by, aG, aH, bz, aI, aJ, U, G, l, w, aK, aL int32
	var bA, i int32
	var H, aM, V, aN, W, aO, aP, aQ, aR, x, aS, aT, aU, X, aV, bB int64
	var bC, Y, aW, d, aX, Z, aY, I, y, z, aZ, a0, aa, a1, a2, a3 int64
	var n, r, a4, a5, a6, A, B, a7, a8, a9 int64
	_, _, _, _ = bf, bg, bh, bk
	ba = m.G0
	o = ba - 16
	m.G0 = o
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto r
	}
	if 2305843009213693952 <= uint64(H) {
		goto s
	}
	if l3 == 0 {
		goto t
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	aM = base.I64_clz(H)
	ab = bb - base.I32_wrap_i64(aM)
	ac = 80
	J = base.I32_div_s(base.I32_extend16_s(-96-ab)*ac+86960, int32(2126))
	if uint32(ac) < uint32(J) {
		goto u
	}
	K = J << 4
	V = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	aN = 0
	W = H << (uint(aM) % 64)
	aO = 4294967295
	aP = W & aO
	aQ = V & aO
	aR = aP * aQ
	x = 32
	aS = int64(uint64(W) >> (uint(x) % 64))
	aT = aS * aQ
	aU = int64(uint64(V) >> (uint(x) % 64))
	X = aT + aP*aU
	aV = aR + X<<(uint(x)%64)
	*(*int64)(unsafe.Add(a, uint32(o))) = aV
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aS*aU + (base.I64_extend_i32_u(base.B2i32(uint64(X) < uint64(aT)))<<(uint(x)%64) | int64(uint64(X)>>(uint(x)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aR))) + (aN*V + W*aN)
	bB = *(*int64)(unsafe.Add(a, uint32(o)))
	bC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	Y = int64(uint64(bB)>>63) + bC
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(K)+uint32(_consts[1]))))
	L = -64 - (ab + bc)
	aW = base.I64_extend_i32_u(L)
	c = base.I32_wrap_i64(int64(uint64(Y) >> (uint(aW) % 64)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(K)+uint32(_consts[2]))))
	d = int64(1) << (uint(aW) % 64)
	aX = d + -1
	Z = aX & Y
	if base.B2i32(Z == 0) == 0 {
		goto v
	}
	if 10 < uint32(l3) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[3])))
	if uint32(c) < uint32(be) {
		goto h
	}
v:
	if uint32(c) < 10000 {
		goto w
	}
	if uint32(c) < 1000000 {
		goto x
	}
	if uint32(c) < 100000000 {
		goto y
	}
	bf = base.B2i32(uint32(c) < 1000000000)
	if uint32(c) < 1000000000 {
		goto z
	}
	ad = 9
A:
	if uint32(c) < 1000000000 {
		goto B
	}
	ae = 1000000000
C:
	j = ae
	p = ad
b:
	I = base.I64_extend_i32_u(L & 63)
	e = base.I32_extend16_s(p - bd + 1)
	am = base.I32_extend16_s(l4)
	if e <= am {
		goto D
	}
	if uint32(e-am) < uint32(l3) {
		goto E
	}
	b = l3
F:
	bl = base.I32_rem_u_s(c, j)
	N = 0
	O = j
	P = c
	Q = bl
	q = N
	t = O
	aq = P
	C = Q
G:
	bn = base.I32_div_u_s(aq, t)
	bo = bn + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+q))) = uint8(bo)
	if b+-1 == q {
		goto H
	}
	if p == q {
		goto I
	}
	if uint32(t) < 10 {
		goto J
	}
	ar = base.I32_div_u_s(t, int32(10))
	bp = base.I32_rem_u_s(C, ar)
	as = q + 1
	if l3 == as {
		goto K
	}
	N = as
	O = ar
	P = C
	Q = bp
	q = N
	t = O
	aq = P
	C = Q
	goto G
a:
	m.G0 = o + 16
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
x:
	bk = base.B2i32(uint32(c) < 100000)
	if uint32(c) < 100000 {
		goto L
	}
	ak = 5
M:
	if uint32(c) < 100000 {
		goto N
	}
	al = 100000
O:
	j = al
	p = ak
	goto b
u:
	bj = m.G0
	g = bj - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	aY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aY | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1073136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn92(m, 1071056, 67, 1073120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn92(m, 1073068, 73, 1073104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn92(m, 1073024, 57, 1073052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if uint32(c) < 100 {
		goto P
	}
	bh = base.B2i32(uint32(c) < 1000)
	if uint32(c) < 1000 {
		goto Q
	}
	ah = 3
R:
	if uint32(c) < 1000 {
		goto S
	}
	ai = 1000
T:
	j = ai
	p = ah
	goto b
y:
	bg = base.B2i32(uint32(c) < 10000000)
	if uint32(c) < 10000000 {
		goto U
	}
	af = 7
V:
	if uint32(c) < 10000000 {
		goto W
	}
	ag = 10000000
X:
	j = ag
	p = af
	goto b
z:
	ad = 8
	goto A
B:
	ae = 100000000
	goto C
U:
	af = 6
	goto V
W:
	ag = 1000000
	goto X
P:
	bi = base.B2i32(9 < uint32(c))
	if 9 < uint32(c) {
		goto Y
	}
	aj = 1
Z:
	j = aj
	p = bi
	goto b
Q:
	ah = 2
	goto R
S:
	ai = 100
	goto T
Y:
	aj = 10
	goto Z
L:
	ak = 4
	goto M
N:
	al = 10000
	goto O
D:
	f = 0
	y = base.I64_div_u_s(Y, int64(10))
	z = base.I64_extend_i32_u(j) << (uint(I) % 64)
	if uint64(z) <= uint64(d) {
		goto aa
	}
	if uint64(z-d) <= uint64(d) {
		goto ab
	}
	if uint64(z-y) <= uint64(y) {
		goto ac
	}
	aZ = 1
	if uint64(d<<(uint(aZ)%64)) <= uint64(z-y<<(uint(aZ)%64)) {
		goto ad
	}
ac:
	if uint64(y) <= uint64(d) {
		goto i
	}
	a0 = y - d
	if uint64(a0) < uint64(z-a0) {
		goto i
	}
	if uint32(l3) < uint32(f) {
		goto ae
	}
	bm = 49
	an = base.I32_extend16_s(e + 1)
	if an <= base.I32_extend16_s(l4) {
		s = f
		goto j
	}
	if uint32(l3) <= uint32(f) {
		s = f
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(bm)
	s = 1
j:
	if uint32(s) <= uint32(l3) {
		ao = s
		ap = an
		goto k
	}
	Fn93(m, 0, s, l3, 1074080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b = base.I32_extend16_s(e - l4)
	goto F
c:
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
k:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	goto c
ae:
	Fn93(m, 0, f, l3, 1074096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ad:
	if uint32(f) <= uint32(l3) {
		ao = f
		ap = e
		goto k
	}
	Fn93(m, 0, f, l3, 1074112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
af:
	bA = m.G0
	i = bA - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	a9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a9 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a9 | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1073184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	A = base.I64_extend_i32_u(C)<<(uint(I)%64) + Z
	B = base.I64_extend_i32_u(t) << (uint(I) % 64)
	if uint64(B) <= uint64(d) {
		goto ag
	}
	if uint64(B-d) <= uint64(d) {
		goto ah
	}
	if uint64(B-A) <= uint64(A) {
		goto ai
	}
	a7 = 1
	if uint64(d<<(uint(a7)%64)) <= uint64(B-A<<(uint(a7)%64)) {
		goto aj
	}
ai:
	if uint64(A) <= uint64(d) {
		goto l
	}
	a8 = A - d
	if uint64(a8) < uint64(B-a8) {
		goto l
	}
	if uint32(l3) < uint32(b) {
		goto ak
	}
	aD = l2 + b
	if b != 0 {
		goto al
	}
	U = 49
m:
	G = base.I32_extend16_s(e + 1)
	if G <= base.I32_extend16_s(l4) {
		l = b
		w = G
		goto d
	}
	if uint32(l3) <= uint32(b) {
		l = b
		w = G
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(U)
	l = b + 1
	w = G
d:
	if uint32(l) <= uint32(l3) {
		aK = l
		aL = w
		goto n
	}
	Fn93(m, 0, l, l3, 1074080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bv = m.G0
	h = bv - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	a6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a6 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a6 | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1073168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	u = q + 1
	aa = 1
	a1 = Z
am:
	if int64(uint64(aa)>>(uint(base.I64_extend_i32_u((L&65535+-1)&63))%64)) == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ao:
	Fn92(m, 1070960, 51, 1073152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto ao
ap:
	if uint64(d) <= uint64(n) {
		goto aq
	}
	if uint64(d-n) <= uint64(n) {
		goto ar
	}
	if uint64(d-r) <= uint64(r) {
		goto as
	}
	a4 = 1
	if uint64(n<<(uint(a4)%64)) <= uint64(d-r<<(uint(a4)%64)) {
		goto at
	}
as:
	if uint64(r) <= uint64(n) {
		goto o
	}
	a5 = r - n
	if uint64(a5) < uint64(d-a5) {
		goto o
	}
	if uint32(l3) < uint32(b) {
		goto au
	}
	au = l2 + b
	if b != 0 {
		goto av
	}
	S = 49
p:
	E = base.I32_extend16_s(e + 1)
	if E <= base.I32_extend16_s(l4) {
		k = b
		v = E
		goto e
	}
	if uint32(l3) <= uint32(b) {
		k = b
		v = E
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(S)
	k = b + 1
	v = E
e:
	if uint32(k) <= uint32(l3) {
		aB = k
		aC = v
		goto q
	}
	Fn93(m, 0, k, l3, 1074080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if uint32(l3) <= uint32(u) {
		goto af
	}
	a2 = 10
	a3 = a1 * a2
	bq = base.I32_wrap_i64(int64(uint64(a3)>>(uint(I)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+u))) = uint8(bq)
	n = aa * a2
	r = a3 & aX
	at = u + 1
	if b != at {
		u = at
		aa = n
		a1 = r
		goto am
	}
	goto ap
f:
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
q:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	goto f
au:
	Fn93(m, 0, b, l3, 1074096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
at:
	if uint32(b) <= uint32(l3) {
		aB = b
		aC = e
		goto q
	}
	Fn93(m, 0, b, l3, 1074112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	D = 0
aw:
	R = au + D
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R+-1))))
	if br != 57 {
		goto ax
	}
	av = D + -1
	if b+av == 0 {
		goto ay
	}
	D = av
	goto aw
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
ay:
	bu = 49
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bu)
	az = 48
	aA = b + -1
	if aA == 0 {
		S = az
		goto p
	}
	base.MemoryFill(m, l2+1, int32(48), aA)
	S = az
	goto p
ax:
	aw = R + -1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bt = bs + 1
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bt)
	ax = 0
	ay = ax - D
	if ay == ax {
		k = b
		v = e
		goto e
	}
	base.MemoryFill(m, R, int32(48), ay)
	k = b
	v = e
	goto e
g:
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	goto g
ak:
	Fn93(m, 0, b, l3, 1074096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
aj:
	if uint32(b) <= uint32(l3) {
		aK = b
		aL = e
		goto n
	}
	Fn93(m, 0, b, l3, 1074112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	F = 0
az:
	T = aD + F
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(T+-1))))
	if bw != 57 {
		goto aA
	}
	aE = F + -1
	if b+aE == 0 {
		goto aB
	}
	F = aE
	goto az
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
aB:
	bz = 49
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bz)
	aI = 48
	aJ = b + -1
	if aJ == 0 {
		U = aI
		goto m
	}
	base.MemoryFill(m, l2+1, int32(48), aJ)
	U = aI
	goto m
aA:
	aF = T + -1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	by = bx + 1
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(by)
	aG = 0
	aH = aG - F
	if aH == aG {
		l = b
		w = e
		goto d
	}
	base.MemoryFill(m, T, int32(48), aH)
	l = b
	w = e
	goto d
}
func Fn110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, H, u, I, J, K, L, N, v, f, aB, g, aC, aD int32
	var aE, O, w, P, Q, R, x, S, aF, T, U, V, W, X, y, aG int32
	var Y, aH, Z, aI, h, c, z, d, aa, e, A, ab, ac, b, ad, ae int32
	var i, j, k, l, af, ag, ah, ai, aj, B, ak, al, C, am, an, ao int32
	var ap, aq, n, ar, as, at, au, D, o, aJ, p, aK, aL, aM, E, F int32
	var av, aw, G, ax, ay, aN, az, aA, q int32
	r = (l0 + 3) & -4
	s = r - l0
	if uint32(l1) < uint32(s) {
		goto c
	}
	t = l1 - s
	H = int32(uint32(t) >> 2)
	if H == 0 {
		goto c
	}
	u = t & 3
	I = 0
	if r == l0 {
		W = I
		goto e
	}
	J = 0
	K = l0 - r
	if 4294967292 < uint32(K) {
		P = J
		Q = J
		goto f
	}
	L = 0
	N = L
	v = L
g:
	f = l0 + v
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	g = -65
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	O = N + base.B2i32(g < aB) + base.B2i32(g < aC) + base.B2i32(g < aD) + base.B2i32(g < aE)
	w = v + 4
	if w != 0 {
		N = O
		v = w
		goto g
	}
	P = O
	Q = w
f:
	R = P
	x = l0 + Q
	S = K
h:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	T = R + base.B2i32(-65 < aF)
	U = 1
	V = S + U
	if V != 0 {
		R = T
		x = x + U
		S = V
		goto h
	}
	W = T
e:
	X = l0 + s
	if u == 0 {
		h = I
		goto a
	}
	y = X + t&2147483644
	aG = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	Y = base.B2i32(-65 < aG)
	if u == 1 {
		h = Y
		goto a
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	Z = Y + base.B2i32(-65 < aH)
	if u == 2 {
		h = Z
		goto a
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	h = Z + base.B2i32(-65 < aI)
a:
	c = H
	z = h + W
	d = X
i:
	if c == 0 {
		q = z
		goto b
	}
	aa = 192
	if uint32(c) < uint32(aa) {
		goto j
	}
	e = aa
k:
	A = e & 3
	ab = e << 2
	ac = ab & 1008
	if ac != 0 {
		goto l
	}
	B = 0
m:
	ak = 16711935
	al = int32(uint32((int32(uint32(B)>>8)&ak+B&ak)*65537)>>16) + z
	if A == 0 {
		c = c - e
		z = al
		d = d + ab
		goto i
	}
	C = d + e&252<<2
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	an = (int32(uint32(am^-1)>>7) | int32(uint32(am)>>6)) & 16843009
	if A == 1 {
		n = an
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ap = (int32(uint32(ao^-1)>>7)|int32(uint32(ao)>>6))&16843009 + an
	if A == 2 {
		n = ap
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	n = (int32(uint32(aq^-1)>>7)|int32(uint32(aq)>>6))&16843009 + ap
d:
	q = int32(uint32((int32(uint32(n)>>8)&459007+n&16711935)*65537)>>16) + al
b:
	return q
c:
	if l1 != 0 {
		goto n
	}
	return 0
j:
	e = c
	goto k
l:
	b = d
	ad = 0
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	i = -1
	j = 7
	k = 6
	l = 16843009
	af = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ai = (int32(uint32(ae^i)>>(uint(j)%32))|int32(uint32(ae)>>(uint(k)%32)))&l + ad + (int32(uint32(af^i)>>(uint(j)%32))|int32(uint32(af)>>(uint(k)%32)))&l + (int32(uint32(ag^i)>>(uint(j)%32))|int32(uint32(ag)>>(uint(k)%32)))&l + (int32(uint32(ah^i)>>(uint(j)%32))|int32(uint32(ah)>>(uint(k)%32)))&l
	aj = b + 16
	if aj != d+ac {
		b = aj
		ad = ai
		goto o
	}
	B = ai
	goto m
n:
	ar = l1 & 3
	as = 0
	if uint32(l1) < 4 {
		av = as
		aw = as
		goto p
	}
	at = 0
	au = at
	D = at
q:
	o = l0 + D
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = -65
	aK = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	E = au + base.B2i32(p < aJ) + base.B2i32(p < aK) + base.B2i32(p < aL) + base.B2i32(p < aM)
	F = D + 4
	if l1&-4 != F {
		au = E
		D = F
		goto q
	}
	if ar == 0 {
		q = E
		goto b
	}
	av = E
	aw = F
p:
	G = l0 + aw
	ax = ar
	ay = av
r:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	az = ay + base.B2i32(-65 < aN)
	aA = ax + -1
	if aA != 0 {
		G = G + 1
		ax = aA
		ay = az
		goto r
	}
	q = az
	goto b
}
func Fn142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, v, w, x, y, z, A, i, j, B, C, D, E, F int32
	var G, H, k, l, n, d, I, J, K, L, N, O, P, Q, R, f int32
	var o, S, T, U, V, W, g, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, h, al, am, an, ao, ap, aq, ar, as, p, at int32
	var au, av, aw, ax, ay, az, q, r, s, e, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, c int32
	var aL int64
	t = m.G0
	b = t - 32
	m.G0 = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch u {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 1074154, 2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(A)
	i = 4
	j = b + 8
	B = Fn102(m, b+20, 1074172, i, j, 1074156)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(F)
	G = Fn102(m, B, 1074192, i, b+15, 1074176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	H = Fn102(m, G, 1074212, 7, b+16, 1074196)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	n = k | l
	if k != 1 {
		c = n
		goto a
	}
	if l&1 != 0 {
		c = n
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if I&128 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 1069373, 2)
	a = m.M
	c = N
a:
	m.G0 = b + 32
	return c & 1
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = Fn150(m, aJ, l1)
	a = m.M
	c = aK
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 1074223, 5)
	a = m.M
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	ay = Fn102(m, b+20, 1074192, 4, p+8, 1074176)
	a = m.M
	az = Fn102(m, ay, 1074212, 7, p, 1074228)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	s = q | r
	if q != 1 {
		c = s
		goto a
	}
	if r&1 != 0 {
		c = s
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aA&128 != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 1069373, 2)
	a = m.M
	c = aE
	goto a
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	o = 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 1074219, 4)
	a = m.M
	if V != 0 {
		c = o
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if W&128 != 0 {
		goto h
	}
	g = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 1069010, g)
	a = m.M
	if aa != 0 {
		c = g
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[5])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ab, ac, ad)
	a = m.M
	if ag == 0 {
		goto b
	}
	c = g
	goto a
f:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 1068996, 1)
	a = m.M
	c = R
	goto a
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 1069009, 1)
	a = m.M
	c = as
	goto a
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 1069011, 2)
	a = m.M
	if ak != 0 {
		c = o
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(h)
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aL
	al = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))))
	an = Fn103(m, b+20, al, am)
	a = m.M
	if an != 0 {
		c = h
		goto a
	}
	ao = Fn103(m, b+20, 1069007, 2)
	a = m.M
	if ao != 0 {
		c = h
		goto a
	}
	goto b
g:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 1068996, 1)
	a = m.M
	c = aI
	goto a
}
func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ai, l, E, e, w, c, b, F, f, n, h, i, j, d, g int32
	var o, aj, G, H, I, p, q, ak, J, K, L, N, r, O, P, Q int32
	var R, S, T, x, s, t, al, U, V, W, y, u, k, am, X, Y int32
	var z, A, B, C, Z, an, aa, ao, ap, aq, ar, as, at, ab, au, av int32
	var aw, ax, ay, ac, az, aA, aB, aC, ad, aD, aE, aF, ae, aG, aH, aI int32
	var aJ, af, aK, aL, aM, ag int32
	var D, ah, aN, aO, aP int64
	v = 0
	ai = m.G0
	l = ai - 32
	m.G0 = l
	E = 12
	D = 32
	ah = base.I64_extend_i32_u(l + 20)
	e = l0
	w = l1
	c = l2
	b = l
	F = l0 + 4
	f = l0 + E
	aN = base.I64_extend_i32_u(int32(38))<<(uint(D)%64) | base.I64_extend_i32_u(l+E)
	aO = base.I64_extend_i32_u(int32(36))<<(uint(D)%64) | ah
	aP = base.I64_extend_i32_u(int32(37))<<(uint(D)%64) | ah
	n = v
	h = v
	i = v
k:
	if uint32(c) < uint32(n) {
		X = n
		goto d
	}
	j = n
l:
	d = w + j
	g = c - j
	if 7 < uint32(g) {
		goto m
	}
	if c == j {
		goto e
	}
	o = 0
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	if aj == 10 {
		y = o
		goto c
	}
	G = 1
	H = o + G
	if g != H {
		o = H
		goto n
	}
	W = G
o:
	z = c
	A = h
	B = W
	C = c
f:
	Z = C - h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + h
	if i != 0 {
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if an != 0 {
		ab = Z
		goto g
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	aL = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aM = Fn91(m, aK, aL, 1050220, b+24)
	a = m.M
	if aM != 0 {
		goto a
	}
r:
	if B == 0 {
		n = z
		h = A
		i = i + 1
		goto k
	}
	ag = 0
s:
	m.G0 = b + 32
	return ag
a:
	ag = 1
	goto s
h:
	z = Y
	A = h
	B = 1
	C = c
	goto f
d:
	Y = X
	goto h
t:
	X = k
	goto d
c:
	u = y + j
	k = u + 1
	if uint32(c) <= uint32(u) {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w+u))))
	if am != 10 {
		goto i
	}
	z = k
	A = k
	B = 0
	C = u
	goto f
u:
	t = s
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	if al != 10 {
		goto w
	}
	y = t
	goto c
e:
	Y = c
	goto h
m:
	I = (d + 3) & -4
	if I == d {
		goto x
	}
	p = I - d
	q = 0
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	if ak == 10 {
		y = q
		goto c
	}
	J = q + 1
	if p != J {
		q = J
		goto y
	}
	K = g + -8
	if uint32(K) < uint32(p) {
		s = p
		goto j
	}
	L = p
	N = K
z:
	r = L
A:
	O = 16843008
	P = d + r
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 168430090
	S = *(*int32)(unsafe.Add(a, uint32(P+4)))
	T = -2139062144
	if (O-(Q^R)|Q)&(O-(S^R)|S)&T != T {
		s = r
		goto j
	}
	x = r + 8
	if uint32(x) <= uint32(N) {
		r = x
		goto A
	}
	s = x
j:
	if g != s {
		goto u
	}
	goto e
x:
	L = 0
	N = g + -8
	goto z
B:
	W = U
	goto o
w:
	U = 1
	V = t + U
	if g != V {
		t = V
		goto v
	}
	goto B
i:
	if uint32(k) <= uint32(c) {
		j = k
		goto l
	}
	goto t
g:
	if ab == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	switch au {
	default:
	case 1:
		goto C
	case 2:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	aF = Fn91(m, aD, aE, 1050220, b+24)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto a
p:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(aa)))
	ap = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, ao, 10)
	a = m.M
	if ar != 0 {
		goto a
	}
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = at
	goto g
b:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aJ)
	goto q
E:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aI = Fn91(m, aG, aH, 1076572, b+24)
	a = m.M
	if aI != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if i == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, 1076583, 6)
	a = m.M
	if aC != 0 {
		goto a
	}
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, i, f, 1075636)
	a = m.M
	if ay == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, e, f, h, aa, i, j, x, N, O, c, d, P, k, y int32
	var z, Q, R, l, n, A, S, T, ab, o, p, B, C, D, E, U int32
	var V, W, F, G, H, I, g, q, ac, r, J, ad, s, t, K, X int32
	var Y, u, ae, v, w, L int32
	var af, ag, ah, ai int64
	_ = ab
	Z = m.G0
	b = Z - 32
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if f != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto k
	}
	x = 4
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
a:
	m.G0 = b + 32
	return
j:
	switch e {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	if f != 0 {
		goto d
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(q) <= uint32(g) {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = q << 2
	J = Fn1865(m, r)
	a = m.M
	if J == 0 {
		goto p
	}
	if r == 0 {
		goto q
	}
	base.MemoryCopy(m, J, ac, r)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn223(m, b+8, b+20, l1)
	a = m.M
r:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	if X != 0 {
		goto s
	}
	Y = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Y)
	goto a
u:
	Fn34(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = h << 2
	j = Fn1865(m, i)
	a = m.M
	if j == 0 {
		goto u
	}
	if i == 0 {
		x = j
		goto c
	}
	base.MemoryCopy(m, j, aa, i)
	x = j
	goto c
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 0 {
		goto v
	}
	L = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	goto a
w:
	Fn34(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn34(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn34(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn34(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c == d {
		goto z
	}
	R = base.B2i32(uint32(d) < uint32(c)) - base.B2i32(uint32(c) < uint32(d))
A:
	switch R & 255 {
	case 0:
		goto b
	case 1:
		goto B
	default:
	}
	if d != 0 {
		goto C
	}
	A = 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn224(m, b+20, l1)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	if S != 0 {
		goto D
	}
	T = 1
E:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(T)
	goto a
m:
	if f != 0 {
		goto n
	}
	goto d
B:
	if c != 0 {
		goto F
	}
	B = 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn224(m, b+20, l2)
	a = m.M
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == C {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != 0 {
		goto H
	}
	V = 1
I:
	F = E
	G = D
	H = U
	I = V
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(I)
	goto a
b:
	ab = 0
	ag = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto a
z:
	if c == 0 {
		goto b
	}
	P = -4
	k = c << 2
J:
	y = *(*int32)(unsafe.Add(a, uint32(O+P+k)))
	z = *(*int32)(unsafe.Add(a, uint32(N+P+k)))
	if y != z {
		goto K
	}
	Q = k + -4
	if Q == 0 {
		goto b
	}
	k = Q
	goto J
K:
	R = base.B2i32(uint32(z) < uint32(y)) - base.B2i32(uint32(y) < uint32(z))
	goto A
C:
	l = d << 2
	n = Fn1865(m, l)
	a = m.M
	if n == 0 {
		goto y
	}
	if l == 0 {
		A = n
		goto f
	}
	base.MemoryCopy(m, n, N, l)
	A = n
	goto f
D:
	T = f
	goto E
F:
	o = c << 2
	p = Fn1865(m, o)
	a = m.M
	if p == 0 {
		goto x
	}
	if o == 0 {
		B = p
		goto g
	}
	base.MemoryCopy(m, p, O, o)
	B = p
	goto g
G:
	if uint32(E) < 4 {
		F = E
		G = D
		H = 0
		I = C
		goto h
	}
	Fn1868(m, D)
	a = m.M
	W = 0
	F = W
	G = 4
	H = W
	I = C
	goto h
H:
	V = e
	goto I
o:
	if g != 0 {
		goto L
	}
	K = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn223(m, b+8, b+20, l2)
	a = m.M
	goto r
L:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = g << 2
	t = Fn1865(m, s)
	a = m.M
	if t == 0 {
		goto w
	}
	if s == 0 {
		K = t
		goto i
	}
	base.MemoryCopy(m, t, ad, s)
	K = t
	goto i
s:
	Y = e
	goto t
M:
	Fn34(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = u << 2
	w = Fn1865(m, v)
	a = m.M
	if w == 0 {
		goto M
	}
	if v == 0 {
		L = w
		goto e
	}
	base.MemoryCopy(m, w, ae, v)
	L = w
	goto e
}
func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, f, T, U, c, V, W, g, h, d, i, z, e, j, k int32
	var A, B, C, D, X, Y, E, Z, l, aa, F, ab, ac, n, ad, ae int32
	var af, ag, G, o, p, ah, q, H, ai, aj, I, J, K, L, N, O int32
	var ak, al, P, am, an, Q, r, s, t, u, R, v, w, x, y, ao int32
	var ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	S = m.G0
	b = S - 32
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if f != 1 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn1868(m, U)
		a = m.M
	}
a:
	m.G0 = b + 32
	return
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch c {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	if f == 0 {
		goto f
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(D) <= uint32(C) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn223(m, b+4, b+16, l1)
	a = m.M
	if C != 0 {
		E = l1
		goto g
	}
h:
	l = 1
	if c == l {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa != 0 {
		goto q
	}
	F = 1
r:
	n = F
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	goto a
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1868(m, ap)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(w)
	goto a
s:
	if uint32(p) < 4 {
		v = 0
		w = q
		x = p
		y = o
		goto c
	}
	Fn1868(m, o)
	a = m.M
	R = 0
	v = R
	w = q
	x = R
	y = 4
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn224(m, b+16, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al != 0 {
		Fn1868(m, h)
		a = m.M
	}
	if P != 0 {
		goto t
	}
	Q = 1
u:
	r = an
	s = P
	t = am
	u = Q
	goto d
v:
	O = 0
	goto j
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn224(m, b+16, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aj != 0 {
		Fn1868(m, h)
		a = m.M
	}
	K = 4
	L = 1
	if uint32(K) <= uint32(J) {
		goto x
	}
	r = J
	s = 0
	t = I
	u = L
	goto d
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn224(m, b+16, l2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah != 0 {
		Fn1868(m, g)
		a = m.M
	}
	q = 1
	if c == q {
		goto s
	}
	if G != 0 {
		goto z
	}
	H = 1
A:
	v = G
	w = H
	x = p
	y = o
	goto c
e:
	ae = 0
	ax = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af == ae {
		goto b
	}
	Fn1868(m, g)
	a = m.M
	goto b
B:
	switch c {
	default:
		O = 2
		goto j
	case 1:
		goto w
	case 2:
		goto v
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == i {
		goto C
	}
	B = base.B2i32(uint32(i) < uint32(d)) - base.B2i32(uint32(d) < uint32(i))
D:
	switch B & 255 {
	case 0:
		goto e
	case 1:
		goto y
	default:
		goto B
	}
m:
	if f == 0 {
		goto n
	}
	goto f
l:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	W = 2 - V
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	goto b
C:
	if d == 0 {
		goto e
	}
	z = -4
	e = d << 2
E:
	j = *(*int32)(unsafe.Add(a, uint32(h+z+e)))
	k = *(*int32)(unsafe.Add(a, uint32(g+z+e)))
	if j != k {
		goto F
	}
	A = e + -4
	if A == 0 {
		goto e
	}
	e = A
	goto E
F:
	B = base.B2i32(uint32(k) < uint32(j)) - base.B2i32(uint32(j) < uint32(k))
	goto D
g:
	Z = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1868(m, Z)
	a = m.M
	goto h
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	Fn223(m, b+4, b+16, l2)
	a = m.M
	if D == 0 {
		goto h
	}
	E = l2
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ab) < 4 {
		n = l
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1868(m, ac)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	n = l
	goto i
q:
	F = c
	goto r
z:
	H = c
	goto A
x:
	Fn1868(m, I)
	a = m.M
	N = 0
	r = N
	s = N
	t = K
	u = L
	goto d
t:
	Q = O
	goto u
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, p, h, c, V, W, q, E, X, t, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, F, ah, G, H, ai, aj, ak, al, am, an, ao, ap, I int32
	var a4, aq, a5, j, a6, ar, as, r, J, at, u, au, av, aw, ax, ay int32
	var az, aA, aB, aC, K, aD, L, N, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var s, a7, a8, n, O, aM, aN, a9, aO, P, aP, Q, ba, bb, bc, bd int32
	var be, bf, o, v, aQ, aR, d, R, aS, aT, aU, w, aV, aW, aX, bg int32
	var k, bh, x, bi, b, e, f, y, z, S, bj, T, A, bk, aY, aZ int32
	var g, U, a0, a1, B, C, bl, l, bm int32
	var D, a2, a3 int64
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) < uint32(h) {
		goto g
	}
	if h == 0 {
		goto h
	}
	V = 0
	if h == 1 {
		H = V
		ai = V
		goto i
	}
	W = 0
	q = i
	E = W
	X = W
	t = p
j:
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = Y - Z
	*(*int32)(unsafe.Add(a, uint32(q))) = aa - E
	ab = 4
	ac = q + ab
	ad = *(*int32)(unsafe.Add(a, uint32(t+ab)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = ad - ae
	ag = base.B2i32(uint32(Y) < uint32(Z)) | base.B2i32(uint32(aa) < uint32(E))
	*(*int32)(unsafe.Add(a, uint32(ac))) = af - ag
	F = base.B2i32(uint32(ad) < uint32(ae)) | base.B2i32(uint32(af) < uint32(ag))
	ah = 8
	G = X + 2
	if h&536870910 != G {
		q = q + ah
		E = F
		X = G
		t = t + ah
		goto j
	}
	if h&1 == 0 {
		ao = F
		goto k
	}
	H = F
	ai = G
i:
	aj = ai << 2
	ak = i + aj
	al = *(*int32)(unsafe.Add(a, uint32(p+aj)))
	am = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = al - am
	*(*int32)(unsafe.Add(a, uint32(ak))) = an - H
	ao = base.B2i32(uint32(al) < uint32(am)) | base.B2i32(uint32(an) < uint32(H))
k:
	if ao != 0 {
		goto e
	}
h:
	if h == c {
		e = i
		f = c
		goto a
	}
	ap = 2
	I = h << (uint(ap) % 32)
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+I)))
	if a4 != 0 {
		goto e
	}
	aq = I + 4
	if c<<(uint(ap)%32) == aq {
		e = i
		f = c
		goto a
	}
	I = aq
	goto l
a:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = 0
	if f == z {
		g = z
		goto b
	}
	S = f << 2
	bj = *(*int32)(unsafe.Add(a, uint32(e+S+-4)))
	if bj == 0 {
		goto m
	}
	g = f
b:
	if uint32(g) < uint32(int32(uint32(y)>>2)) {
		goto n
	}
	B = y
	C = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	return
g:
	if c != 0 {
		goto o
	}
	aL = 1
p:
	s = h - c
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(s) <= uint32(a7-c) {
		o = i
		v = c
		goto f
	}
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	O = s + c
	if uint32(s) <= uint32(O) {
		goto q
	}
	aM = 0
	Fn27(m, aM, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G0
	j = a5 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1076812
	a6 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1076932
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = 0
	if c == 1 {
		N = ar
		aE = ar
		goto r
	}
	as = 0
	r = i
	J = as
	at = as
	u = p
s:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = au - av
	*(*int32)(unsafe.Add(a, uint32(r))) = aw - J
	ax = 4
	ay = r + ax
	az = *(*int32)(unsafe.Add(a, uint32(u+ax)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)))
	aB = az - aA
	aC = base.B2i32(uint32(au) < uint32(av)) | base.B2i32(uint32(aw) < uint32(J))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aB - aC
	K = base.B2i32(uint32(az) < uint32(aA)) | base.B2i32(uint32(aB) < uint32(aC))
	aD = 8
	L = at + 2
	if c&536870910 != L {
		r = r + aD
		J = K
		at = L
		u = u + aD
		goto s
	}
	if c&1 == 0 {
		aK = K
		goto t
	}
	N = K
	aE = L
r:
	aF = aE << 2
	aG = i + aF
	aH = *(*int32)(unsafe.Add(a, uint32(p+aF)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = aH - aI
	*(*int32)(unsafe.Add(a, uint32(aG))) = aJ - N
	aK = base.B2i32(uint32(aH) < uint32(aI)) | base.B2i32(uint32(aJ) < uint32(N))
t:
	aL = aK ^ 1
	goto p
f:
	aQ = s << 2
	if aQ == 0 {
		goto u
	}
	aR = 2
	base.MemoryCopy(m, o+v<<(uint(aR)%32), p+c<<(uint(aR)%32), aQ)
u:
	d = v + s
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	if aL == 0 {
		goto v
	}
	e = o
	f = d
	goto a
w:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = be
	v = bf
	goto f
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aO = aN << 1
	if uint32(O) < uint32(aO) {
		goto x
	}
	P = O
y:
	aP = 4
	if uint32(aP) < uint32(P) {
		goto z
	}
	Q = aP
A:
	Fn202(m, n+4, aN, a9, Q)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ba != 1 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	P = aO
	goto y
z:
	Q = P
	goto A
B:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	m.G0 = n + 16
	goto w
v:
	if uint32(d) < uint32(c) {
		goto C
	}
	if d == c {
		goto d
	}
	R = o + c<<2
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aS + -1
	if aS == 0 {
		goto D
	}
	e = o
	f = d
	goto a
C:
	x = 1081784
	bi = m.G0
	b = bi - 32
	m.G0 = b
	if uint32(d) < uint32(c) {
		goto E
	}
	if uint32(d) < uint32(d) {
		goto F
	}
	D = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(c) <= uint32(d) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G0
	k = bg - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1076812
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1076864
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(d-c) < 2 {
		goto d
	}
	aT = 2
	aU = base.B2i32(d != c) << (uint(aT) % 32)
	w = R + aU
	aV = (v+h)<<(uint(aT)%32) - aU - c<<3
H:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + -1
	if aW != 0 {
		goto I
	}
	aX = aV + -4
	if aX == 0 {
		goto d
	}
	w = w + 4
	aV = aX
	goto H
I:
	e = o
	f = d
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a3 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3 | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2 | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if S == 0 {
		g = z
		goto b
	}
	T = S
	A = f
J:
	bk = *(*int32)(unsafe.Add(a, uint32(e+-4+T)))
	if bk != 0 {
		goto K
	}
	aY = T + -4
	if aY == 0 {
		g = z
		goto b
	}
	T = aY
	A = A + -1
	goto J
K:
	if uint32(A) < uint32(f) {
		goto L
	}
	aZ = f
M:
	g = aZ
	goto b
L:
	aZ = A
	goto M
N:
	Fn34(m, 4, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bl = m.G0
	l = bl - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1076713
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(y) < uint32(g) {
		goto O
	}
	U = 0
	if y == U {
		B = U
		C = e
		goto c
	}
	if g == 0 {
		Fn1868(m, e)
		a = m.M
		B = U
		C = 4
		goto c
	}
	a0 = g << 2
	a1 = Fn1870(m, e, a0)
	a = m.M
	if a1 == 0 {
		goto N
	}
	B = g
	C = a1
	goto c
}
func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, d, c, C, V, W, g, n, o, p, D, h, q, r, E int32
	var F, X, i, s, Y, Z, aa, ab, ac, G, j, ad, f, t, H, ae int32
	var I, u, af, ag, ah, ai, aj, ak, al, k, v, am, an, w, x, ao int32
	var ap, J, K, l, y, L, N, O, P, z, A, Q, aq, ar, B, as int32
	var at, au, av, aw, ax, ay, az, e, aA, aB, R, S int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, T int64
	_, _, _, _ = Y, am, ao, aB
	U = m.G0
	b = U - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto g
	}
	if d != 1 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V == 1 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c << 2
	n = Fn1865(m, g)
	a = m.M
	if n != 0 {
		goto j
	}
	Fn34(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
k:
	Fn34(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	S = 4
	Fn1632(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn34(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn34(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	T = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	goto a
f:
	az = m.G0
	e = az - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1077532
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1077560
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(o+d<<2+-4)))
	K = base.I32_clz(J)
	if K != 0 {
		goto p
	}
	l = c << 2
	y = Fn1865(m, l)
	a = m.M
	if y == 0 {
		goto k
	}
	if l == 0 {
		goto q
	}
	base.MemoryCopy(m, y, p, l)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Fn233(m, l0, b+56, o, d)
	a = m.M
	goto a
b:
	w = Fn1865(m, 4)
	a = m.M
	if w == 0 {
		goto l
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	ao = 0
	aH = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aH
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	goto a
r:
	k = c << 2
	v = Fn1865(m, k)
	a = m.M
	if v == 0 {
		goto m
	}
	if k == 0 {
		goto s
	}
	base.MemoryCopy(m, v, p, k)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	aG = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto a
j:
	if g == 0 {
		goto t
	}
	base.MemoryCopy(m, n, W, g)
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn221(m, b, b+56, aa)
	a = m.M
	ab = 0
	aD = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == ab {
		goto c
	}
	j = b + 40
	ad = m.G0
	f = ad - 16
	m.G0 = f
	t = 4
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = H << 1
	if uint32(t) < uint32(I) {
		goto u
	}
	u = t
v:
	Fn202(m, f+t, H, ae, u)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = c << 2
	s = Fn1865(m, i)
	a = m.M
	if s == 0 {
		goto n
	}
	if i == 0 {
		goto x
	}
	base.MemoryCopy(m, s, X, i)
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Y = 0
	aC = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aC
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == d {
		goto y
	}
	F = base.B2i32(uint32(d) < uint32(c)) - base.B2i32(uint32(c) < uint32(d))
z:
	switch F & 255 {
	case 0:
		goto b
	case 1:
		goto o
	default:
		goto r
	}
y:
	D = -4
	h = d << 2
A:
	q = *(*int32)(unsafe.Add(a, uint32(p+D+h)))
	r = *(*int32)(unsafe.Add(a, uint32(o+D+h)))
	if q != r {
		goto B
	}
	E = h + -4
	if E == 0 {
		goto b
	}
	h = E
	goto A
B:
	F = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
	goto z
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	aE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aF
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	goto a
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	goto c
u:
	u = I
	goto v
w:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai
	m.G0 = f + 16
	goto C
p:
	L = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	N = b + 16
	O = b + 56
	P = 0
	z = base.B2i32(J == P)
	A = K & 31
	Fn210(m, N, O, z, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	Fn210(m, b+28, O, z, A)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn233(m, b+72, N, Q, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar != P {
		Fn1868(m, Q)
		a = m.M
	}
	B = b + 84
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == -1 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aK
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay
	goto a
d:
	Fn227(m, b+56, B, z, A)
	a = m.M
	goto e
D:
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 17179869184
	goto e
}
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bo, b, I, ah, k, f, l, bp, bq, e, br, bs, i, bt, q, bu int32
	var ai, A, v, aj, J, ak, bv, al, am, K, bw, an, w, bx, ao, by int32
	var B, ap, n, r, aq, ar, L, N, as, at, au, av, s, aw, ax, ay int32
	var az, O, bz, aA, aB, bA, P, Q, aC, aD, bB, bC, bD, bE, t, aE int32
	var o, bF, R, aF, aG, bG, bH, j, aH, C, S, aI, aJ, aK, bI, D int32
	var aL, x, aM, bJ, aN, aO, T, bK, aP, aQ, bL, aR, bM, U, aS, g int32
	var h, V, bN, bO, bP, aT, aU, aV, bQ, aW, bR, E, u, W, aX, X int32
	var aY, y, bS, aZ, bT, a0, a1, Y, bU, a2, a3, bV, a4, a5, bW, a6 int32
	var a7, Z, bX, a8, a9, bY, ba, bZ, F, p, bb, bc, aa, bd, be, ab int32
	var b0, bf, bg, b1, b2, bh, bi, ac, bj, b3, ad, ae, G, H, af, ag int32
	var b4, bk, c, d, b5, z int32
	var b6, b7, bl, b8, bm, b9, bn, ca int64
	bo = m.G0
	b = bo - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	ah = int32(uint32(l2) >> (uint(l3) % 32))
	k = int32(1) << (uint(ah) % 32)
	if I&k != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = I & int32(int64(k)^int64(int32(-1)))
	c = l2
	d = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 48
	return
p:
	b5 = m.G0
	z = b5 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1093516
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 55
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1093460
	Fn1601(m, z+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f = l1 + ah&31*12
	l = f + 4
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bp {
	default:
	case 1:
		goto q
	case 2:
		goto r
	}
	bq = Fn269(m, l4, l)
	a = m.M
	if bq != 0 {
		goto s
	}
t:
	c = l2
	d = 0
	goto a
f:
	if af&7 != 0 {
		c = G
		d = H
		goto a
	}
	ag = af + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bk = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bk
	if bk != 0 {
		c = G
		d = H
		goto a
	}
	Fn244(m, b+32)
	a = m.M
	c = G
	d = H
	goto a
g:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj != -1 {
		goto u
	}
	ad = ac
	ae = 0
v:
	if bi != 0 {
		c = ad
		d = ae
		goto a
	}
	G = ad
	H = ae
	af = ac
	goto f
w:
	G = o
	H = aS
	af = o
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = int32(int64(V) | int64(k))
	if V&k != 0 {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = b9
	c = g
	d = h
	goto a
y:
	aH = b + 32
	C = *(*int32)(unsafe.Add(a, uint32(t)+384))
	if C == 0 {
		goto d
	}
	S = base.I32_ctz(C)
	*(*int32)(unsafe.Add(a, uint32(t)+384)) = C & base.I32_rotl(int32(-2), S)
	if int32(uint32(C)>>(uint(S)%32))&1 == 0 {
		goto d
	}
	aI = t + S*12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	b8 = *(*int64)(unsafe.Add(a, uint32(aI)+4))
	*(*int64)(unsafe.Add(a, uint32(aH)+4)) = b8
	aK = 16
	bI = m.G0
	D = bI - aK
	m.G0 = D
	aL = *(*int32)(unsafe.Add(a, uint32(b+aK)))
	if aL == -1 {
		goto b
	}
	x = b + 20
	switch aL {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto b
	}
	Fn251(m, x)
	a = m.M
b:
	m.G0 = D + 16
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bM
	bm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	U = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	if base.I32_wrap_i64(bm) != -1 {
		g = o
		h = 1
		V = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = U & int32(int64(k)^int64(int32(-1)))
	aS = 0
	if U&k == aS {
		goto w
	}
	bi = 0
	ac = o
	goto g
B:
	bH = m.G0
	j = bH - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	bl = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bl | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bl | base.I64_extend_i32_u(j+8)
	Fn92(m, 1060943, j+16, 1082800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = I & int32(int64(k)^int64(int32(-1)))
	bi = 1
	ac = l
	goto g
r:
	t = Fn291(m, l)
	a = m.M
	Fn289(m, b+8, t, l2, l3+5, l4)
	a = m.M
	aE = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bF&1 == aE {
		c = o
		d = aE
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+384))
	if base.I32_popcnt(R) == 1 {
		goto C
	}
	c = o
	d = 1
	goto a
q:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br != 1 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bs != 1 {
		goto E
	}
	ap = e
F:
	n = ap + 8
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if r == 0 {
		goto t
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = ar
	N = aq
	as = aq
	at = l
	au = r << 2
G:
	av = Fn269(m, l4, L)
	a = m.M
	if av != 0 {
		goto H
	}
	s = at
I:
	aw = L + 4
	ax = av | as
	ay = au + -4
	if ay != 0 {
		L = aw
		N = N + 1
		as = ax
		at = s
		au = ay
		goto G
	}
	if ax&1 == 0 {
		goto J
	}
	if uint32(r) <= uint32(s) {
		goto B
	}
	az = 2
	O = ar + s<<(uint(az)%32)
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	aA = (r + (s ^ -1)) << (uint(az) % 32)
	if aA == 0 {
		goto K
	}
	base.MemoryCopy(m, O, O+4, aA)
K:
	aB = r + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aB
	P = bz
	Q = 1
	aC = aB
L:
	if aC != 1 {
		c = P
		d = Q
		goto a
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	bB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	g = P
	h = Q
	V = bE
	goto h
M:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn27(m, 4, ai)
	a = m.M
	goto i
O:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	ap = B
	goto F
E:
	w = Fn1864(m, 24)
	a = m.M
	if w == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = b7
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + ao
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = by + ao
	B = w
	goto e
D:
	i = Fn1864(m, 24)
	a = m.M
	if i == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q != 0 {
		goto P
	}
	K = 4
j:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	an = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		B = i
		goto e
	}
	Fn294(m, l)
	a = m.M
	B = i
	goto e
P:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = q << 2
	A = Fn1864(m, ai)
	a = m.M
	if A == 0 {
		goto N
	}
	v = 0
	aj = q
Q:
	if q<<2 == v {
		K = A
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(bu+v)))
	if J&7 != 0 {
		goto R
	}
	ak = J + -8
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bv + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al == 0 {
		goto i
	}
R:
	*(*int32)(unsafe.Add(a, uint32(A+v))) = J
	am = aj + -1
	if am != 0 {
		v = v + 4
		aj = am
		goto Q
	}
	K = A
	goto j
H:
	s = N
	goto I
J:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	P = aw
	Q = 0
	aC = bA
	goto L
C:
	aF = 1
	aG = base.I32_ctz(R)
	if int32(uint32(R)>>(uint(aG)%32))&aF == 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t+aG*12)))
	if bG == 0 {
		goto y
	}
	c = o
	d = aF
	goto a
S:
	Fn80(m, 1070412, 43, 1082768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn125(m, 1094892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	bL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto b
	}
	Fn294(m, x)
	a = m.M
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if aO&7 != 0 {
		goto b
	}
	T = aO + -8
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	aP = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aP
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = T
	if aP != 0 {
		goto b
	}
	Fn244(m, D+12)
	a = m.M
	goto b
x:
	bn = *(*int64)(unsafe.Add(a, uint32(f)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = ca
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	aT = base.I32_wrap_i64(bn)
	if aT == -1 {
		c = g
		d = h
		goto a
	}
	aU = b + 32 | 4
	switch aT {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		c = g
		d = h
		goto a
	}
	bR = m.G0
	E = bR - 16
	m.G0 = E
	u = *(*int32)(unsafe.Add(a, uint32(aU)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+392))
	if W == 0 {
		goto k
	}
	aX = W
V:
	X = base.I32_ctz(aX)
	aY = u + 8 + X*12
	y = aY + 4
	bS = *(*int32)(unsafe.Add(a, uint32(aY)))
	switch bS {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto c
	}
	Fn251(m, y)
	a = m.M
c:
	if X == 31 {
		goto k
	}
	a5 = int32(-2) << (uint(X) % 32) & W
	if a5 != 0 {
		aX = a5
		goto V
	}
k:
	if u == -1 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a6
	if a6 != 0 {
		goto l
	}
	Fn1867(m, u)
	a = m.M
l:
	m.G0 = E + 16
	c = g
	d = h
	goto a
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = bY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		c = g
		d = h
		goto a
	}
	bZ = m.G0
	F = bZ - 16
	m.G0 = F
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bc == 0 {
		goto Y
	}
	aa = bb
	bd = bc
Z:
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if be&7 != 0 {
		goto m
	}
	ab = be + -8
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	bf = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ab
	if bf != 0 {
		goto m
	}
	Fn244(m, F+12)
	a = m.M
m:
	bg = bd + -1
	if bg != 0 {
		aa = aa + 4
		bd = bg
		goto Z
	}
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b1 == 0 {
		goto aa
	}
	Fn1867(m, bb)
	a = m.M
aa:
	if p == -1 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bh
	if bh != 0 {
		goto n
	}
	Fn1867(m, p)
	a = m.M
n:
	m.G0 = F + 16
	c = g
	d = h
	goto a
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a7&7 != 0 {
		c = g
		d = h
		goto a
	}
	Z = a7 + -8
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	a8 = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	if a8 != 0 {
		c = g
		d = h
		goto a
	}
	Fn244(m, b+44)
	a = m.M
	c = g
	d = h
	goto a
X:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = bV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto c
	}
	Fn294(m, y)
	a = m.M
	goto c
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a1&7 != 0 {
		goto c
	}
	Y = a1 + -8
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	a2 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	if a2 != 0 {
		goto c
	}
	Fn244(m, E+12)
	a = m.M
	goto c
u:
	if bj != 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = b3
	ae = 1
	goto v
}
func Fn291(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, a0, b, c, a1, a2, h, i, j, W, X, k, Y, A, a3, Z int32
	var B, a4, aa, C, ab, a5, ac, a6, D, q, E, ad, r, ae, F, af int32
	var s, G, ag, l, H, I, ah, a7, ai, a8, J, a9, aj, K, ba, ak int32
	var t, n, d, bb, al, am, bc, an, bd, u, f, L, ao, N, ap, o int32
	var be, aq, bf, ar, as, O, bg, at, au, bh, av, aw, bi, ax, ay, P int32
	var bj, az, aA, bk, aB, bl, v, e, aC, aD, Q, aE, aF, R, bm, aG int32
	var aH, bn, bo, aI, aJ, w, aK, bp, aL, bq, x, g, S, aM, T, aN int32
	var p, br, aO, bs, aP, aQ, U, bt, aR, aS, bu, aT, aU, bv, aV, y int32
	var aW, bw, aX, bx, z, aY int32
	var aZ int64
	V = 0
	a0 = m.G0
	b = a0 - 784
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 != 1 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a2 != 1 {
		goto q
	}
	aY = c
r:
	m.G0 = b + 784
	return aY + 8
b:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn80(m, 1070412, 43, 1098964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	aY = z
	goto r
q:
	y = Fn1865(m, 396)
	a = m.M
	if y == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	aW = 8
	base.MemoryCopy(m, y+aW, c+aW, int32(388))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + aX
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bx + aX
	z = y
	goto e
p:
	h = Fn1865(m, 396)
	a = m.M
	if h == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	i = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if i != 0 {
		goto u
	}
	w = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = w
	aK = 388
	base.MemoryCopy(m, b, b+392, aK)
	base.MemoryCopy(m, h+8, b, aK)
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		z = h
		goto e
	}
	bq = m.G0
	x = bq - 16
	m.G0 = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+392))
	if S == 0 {
		goto h
	}
	aM = S
v:
	T = base.I32_ctz(aM)
	aN = g + 8 + T*12
	p = aN + 4
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	switch br {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto c
	}
	Fn251(m, p)
	a = m.M
c:
	if T == 31 {
		goto h
	}
	aU = int32(-2) << (uint(T) % 32) & S
	if aU != 0 {
		aM = aU
		goto v
	}
h:
	if g == -1 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aV
	if aV != 0 {
		goto i
	}
	Fn1867(m, g)
	a = m.M
i:
	m.G0 = x + 16
	z = h
	goto e
u:
	j = base.I32_ctz(i)
	W = int32(1) << (uint(j) % 32)
	if W&i == 0 {
		goto g
	}
	X = c + 8
	k = X + j*12
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	switch Y {
	default:
	case 1:
		goto y
	case 2:
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C&7 != 0 {
		goto A
	}
	ab = C + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac == 0 {
		goto b
	}
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = C
	q = a6
j:
	E = b + 392 + j*12
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	if j != 31 {
		goto B
	}
	w = -2147483648
	goto f
y:
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if aa != 0 {
		D = B
		q = V
		goto j
	}
	goto b
z:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if Z == 0 {
		goto b
	}
	D = A
	q = V
	goto j
B:
	ad = b + 4
	r = W
	ae = j
	F = q
C:
	af = int32(-2) << (uint(ae) % 32) & i
	if af == 0 {
		w = r
		goto f
	}
	s = base.I32_ctz(af)
	G = int32(1) << (uint(s) % 32)
	if G&i == 0 {
		goto g
	}
	ag = s * 12
	l = X + ag
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	switch H {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if I&7 != 0 {
		goto F
	}
	ah = I + -8
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai == 0 {
		goto b
	}
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = I
	n = a8
k:
	d = b + 392 + ag
	if G&r != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = H
a:
	aJ = int32(int64(G) | int64(r))
	if s != 31 {
		r = aJ
		ae = s
		F = n
		goto C
	}
	w = aJ
	goto f
E:
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = ba + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	if ak == 0 {
		goto b
	}
	t = K
	n = F
	goto k
D:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	aj = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aj
	if aj == 0 {
		goto b
	}
	t = J
	n = F
	goto k
G:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	aZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	al = base.I32_wrap_i64(aZ)
	if al == -1 {
		goto a
	}
	switch al {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto a
	}
	bd = m.G0
	u = bd - 16
	m.G0 = u
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+392))
	if L == 0 {
		goto l
	}
	ao = L
J:
	N = base.I32_ctz(ao)
	ap = f + 8 + N*12
	o = ap + 4
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch be {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto d
	}
	Fn251(m, o)
	a = m.M
d:
	if N == 31 {
		goto l
	}
	aw = int32(-2) << (uint(N) % 32) & L
	if aw != 0 {
		ao = aw
		goto J
	}
l:
	if f == -1 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ax
	if ax != 0 {
		goto m
	}
	Fn1867(m, f)
	a = m.M
m:
	m.G0 = u + 16
	goto a
I:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto a
	}
	bl = m.G0
	v = bl - 16
	m.G0 = v
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aD == 0 {
		goto M
	}
	Q = aC
	aE = aD
N:
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aF&7 != 0 {
		goto n
	}
	R = aF + -8
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	if aG != 0 {
		goto n
	}
	Fn244(m, v+12)
	a = m.M
n:
	aH = aE + -1
	if aH != 0 {
		Q = Q + 4
		aE = aH
		goto N
	}
M:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == 0 {
		goto O
	}
	Fn1867(m, aC)
	a = m.M
O:
	if e == -1 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aI
	if aI != 0 {
		goto o
	}
	Fn1867(m, e)
	a = m.M
o:
	m.G0 = v + 16
	goto a
H:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay&7 != 0 {
		goto a
	}
	P = ay + -8
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	az = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = P
	if az != 0 {
		goto a
	}
	Fn244(m, b+780)
	a = m.M
	goto a
L:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto d
	}
	Fn294(m, o)
	a = m.M
	goto d
K:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if as&7 != 0 {
		goto d
	}
	O = as + -8
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	at = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = at
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	if at != 0 {
		goto d
	}
	Fn244(m, u+12)
	a = m.M
	goto d
x:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto c
	}
	Fn294(m, p)
	a = m.M
	goto c
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aQ&7 != 0 {
		goto c
	}
	U = aQ + -8
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = bt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aR
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	if aR != 0 {
		goto c
	}
	Fn244(m, x+12)
	a = m.M
	goto c
}
func Fn333(m *base.Module, l0 int32) {
	a := m.M
	var ab, b, ac, v, p, ad, h, w, ae, af, ag, x, y, n, z, o int32
	var ah, A, ai, i, B, aj, ak, C, al, D, E, F, d, G, am, H int32
	var an, j, I, ao, ap, J, aq, ar, K, q, as, e, L, at, au, av int32
	var aw, ax, N, r, ay, f, O, az, aA, aB, P, s, aC, k, Q, aD int32
	var aE, R, S, t, T, U, aF, V, W, g, X, aG, Y, aH, l, Z int32
	var aI, aJ, aa, aK, aL, u, c int32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch ab {
	case 0:
		goto j
	case 1:
		goto a
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	v = 3
	if ac&v != v {
		goto c
	}
	p = b + 100
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16843009
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = 72340172838076673
	h = ad ^ 3
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w + -1
	if w != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn1867(m, af)
	a = m.M
o:
	Fn1867(m, h)
	a = m.M
c:
	Fn333(m, b+40)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag != 1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto p
	}
	n = x + 24
	z = y
q:
	o = n + -16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = 3
	if ah&A != A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16843009
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = 72340172838076673
	i = ai ^ 3
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B + -1
	if B != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn1867(m, ak)
	a = m.M
r:
	Fn1867(m, i)
	a = m.M
e:
	Fn333(m, n)
	a = m.M
	C = z + -1
	if C != 0 {
		n = n + 64
		z = C
		goto q
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al == 0 {
		goto d
	}
	Fn1867(m, x)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == -1 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto s
	}
	d = E
	G = F
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = 3
	if am&H != H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16843009
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 72340172838076673
	j = an ^ 3
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I + -1
	if I != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if ao == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn1867(m, ap)
	a = m.M
u:
	Fn1867(m, j)
	a = m.M
g:
	J = G + -1
	if J != 0 {
		d = d + 12
		G = J
		goto t
	}
s:
	if D == 0 {
		goto f
	}
	Fn1867(m, E)
	a = m.M
f:
	Fn1868(m, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = aq
v:
	Fn333(m, u)
	a = m.M
	c = u
b:
	Fn1868(m, c)
	a = m.M
a:
	return
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto w
	}
	g = V + 8
	X = W
x:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = 3
	if aG&Y != Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	l = aH ^ 3
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z + -1
	if Z != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn1868(m, aJ)
		a = m.M
	}
	Fn1868(m, l)
	a = m.M
h:
	aa = X + -1
	if aa != 0 {
		g = g + 24
		X = aa
		goto x
	}
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK != 0 {
		Fn1868(m, V)
		a = m.M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aL
	goto v
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	P = 3
	if aB&P != P {
		goto i
	}
	s = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16843009
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = 72340172838076673
	k = aC ^ 3
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q + -1
	if Q != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if aD != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(k+4)))
		Fn1868(m, aE)
		a = m.M
	}
	Fn1868(m, k)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S == 0 {
		goto y
	}
	t = R
	T = S
z:
	Fn333(m, t)
	a = m.M
	U = T + -1
	if U != 0 {
		t = t + 40
		T = U
		goto z
	}
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF != 0 {
		c = R
		goto b
	}
	goto a
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	N = 3
	if ax&N != N {
		goto a
	}
	r = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16843009
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = 72340172838076673
	f = ay ^ 3
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O + -1
	if O != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 0 {
		c = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1868(m, aA)
	a = m.M
	c = f
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = aw
	goto b
j:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	K = 3
	if ar&K != K {
		goto a
	}
	q = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16843009
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = 72340172838076673
	e = as ^ 3
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L + -1
	if L != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at == 0 {
		c = e
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn1868(m, au)
	a = m.M
	c = e
	goto b
}
func Fn337(m *base.Module, l0 int32) {
	a := m.M
	var y, i, h, z, c, j, A, B, C, k, l, f, n, g, D, o int32
	var E, d, p, F, G, q, H, r, s, t, b, u, I, v, J, e int32
	var w, K, L, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	i = 3
	if y&i != i {
	} else {
		h = l0 + 100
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
	Fn333(m, l0+40)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if l == 0 {
		} else {
			f = k + 24
			n = l
			for {
				g = f + -16
				D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				o = 3
				if D&o != o {
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
					E = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
					d = E ^ 3
					p = *(*int32)(unsafe.Add(a, uint32(d)+12))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + -1
					if p != 0 {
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
				Fn333(m, f)
				a = m.M
				q = n + -1
				if q != 0 {
					f = f + 64
					n = q
					continue
				}
				break
				break
			}
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if H == 0 {
		} else {
			Fn1868(m, k)
			a = m.M
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r == -1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		if t == 0 {
		} else {
			b = s
			u = t
			for {
				I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				v = 3
				if I&v != v {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
					J = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
					e = J ^ 3
					w = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = w + -1
					if w != 0 {
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(e)))
						if K == 0 {
						} else {
							L = *(*int32)(unsafe.Add(a, uint32(e+4)))
							Fn1868(m, L)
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
func Fn411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, K, b, L, aB, aC, r, s, N, aD, O, P, t, l, n, Q int32
	var i, R, S, T, U, V, g, W, aE, aF, j, aG, aH, X, u, B int32
	var Y, v, C, aI, Z, h, D, aJ, aa, ab, ac, aK, aL, c, aM, o int32
	var ad, w, E, aN, ae, af, ag, ah, ai, aj, aO, d, F, aP, aQ, x int32
	var aR, aS, G, aT, aU, y, aV, ak, aW, e, z, al, H, am, an, ao int32
	var ap, aX, aY, aq, aZ, p, I, a0, k, q, A, ar, J, a1, as, at int32
	var au, av, a2, f int32
	var aw, ax, ay, az int64
	_ = aG
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aA-K) <= uint32(l1) {
		av = 0
		goto f
	}
	b = K + l1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(b) < uint32(L) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aB) <= uint32(b) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = aC
	ar = L
g:
	J = b - ar
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+260))
	as = *(*int32)(unsafe.Add(a, uint32(A)+256))
	at = a1 - as
	if uint32(at) <= uint32(J) {
		goto h
	}
	au = 2
	av = A + as<<(uint(au)%32) + J<<(uint(au)%32)
f:
	return av
h:
	a2 = m.G0
	f = a2 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	az = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = az | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = az | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1094924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b) < uint32(r) {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(s) <= uint32(b) {
		goto j
	}
	N = 8
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = aD + N
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P != 0 {
		goto k
	}
	z = O
	al = 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	switch H - base.B2i32(H != 0) {
	default:
		am = 776
		an = 780
		ao = N
	case 1:
		goto m
	case 2:
		aq = 0
		goto n
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(z+ao)))
	aX = *(*int32)(unsafe.Add(a, uint32(ap+an)))
	aY = *(*int32)(unsafe.Add(a, uint32(ap+am)))
	aq = aX - aY
n:
	if H == 2 {
		goto p
	}
	aZ = m.G0
	p = aZ - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1094012
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 55
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1093956
	Fn1601(m, p+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	A = k
	ar = q
	goto g
q:
	aW = m.G0
	e = aW - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	ay = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ay | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ay | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1095772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+268))
	aU = *(*int32)(unsafe.Add(a, uint32(G)+264))
	y = aT - aU
	if uint32(b) < uint32(y) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = aV + 8
	q = y
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+268))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+264))
	x = aP - aQ + s
	if uint32(b) < uint32(x) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = aS + 8
	q = x
	goto a
k:
	t = b - r
	l = O
	n = P
	Q = 0
t:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	switch i - base.B2i32(i != 0) {
	default:
		R = 776
		S = 780
		T = 8
	case 1:
		goto u
	case 2:
		goto c
	}
v:
	U = 6
	V = n * U
	if uint32(n) < uint32(U) {
		goto w
	}
	g = 0
x:
	W = *(*int32)(unsafe.Add(a, uint32(l+T)))
	aE = *(*int32)(unsafe.Add(a, uint32(W+S)))
	aF = *(*int32)(unsafe.Add(a, uint32(W+R)))
	if uint32(aE-aF) <= uint32(g) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aG = base.B2i32(i != 1)
	if i != 1 {
		h = g
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+268))
	X = *(*int32)(unsafe.Add(a, uint32(j)+264))
	u = aH - X
	if uint32(u) < uint32(g) {
		goto y
	}
	B = u
z:
	Y = 2
	v = g
	C = j + (g<<(uint(Y)%32) + X<<(uint(Y)%32)) + 8
A:
	if B == v {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(t) < uint32(aI) {
		h = v
		goto d
	}
	Z = v + 1
	if uint32(Z) < uint32(u) {
		v = Z
		C = C + 4
		goto A
	}
c:
	Fn80(m, 1070412, 43, 1095692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aO = m.G0
	d = aO - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	ax = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1095708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 1 < uint32(i) {
		goto C
	}
	if h != 0 {
		goto D
	}
	w = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+780))
	ae = *(*int32)(unsafe.Add(a, uint32(E)+776))
	af = aN - ae
	if uint32(af) <= uint32(h) {
		goto B
	}
	ag = 12
	ah = E + ae*ag + h*ag + 8
	ai = w + Q
	aj = n + -1
	if aj == 0 {
		z = ah
		al = ai
		goto l
	}
	t = t - w
	l = ah
	n = aj
	Q = ai
	goto t
u:
	R = 264
	S = 268
	T = 4
	goto v
w:
	g = int32(uint32(t) >> (uint(V) % 32))
	goto x
y:
	B = g
	goto z
E:
	if 5 < uint32(n) {
		goto F
	}
	ad = int32(1) << (uint(V) % 32)
G:
	w = h * ad
	goto e
C:
	aM = m.G0
	o = aM - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1093940
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 54
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1093884
	Fn1601(m, o+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if i != 1 {
		goto E
	}
	D = h + -1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+268))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+264))
	ab = aJ - aa
	if !(uint32(ab) <= uint32(D)) {
		ac = 2
		aK = *(*int32)(unsafe.Add(a, uint32(j+aa<<(uint(ac)%32)+D<<(uint(ac)%32))+8))
		w = aK
		goto e
	}
	aL = m.G0
	c = aL - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aw = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1095660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ad = 0
	goto G
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	k = F + 8
	q = s
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ak
	k = G + 8
	q = ak
	goto a
m:
	am = 264
	an = 268
	ao = 4
	goto o
p:
	I = al + r
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aq + I
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = a0 + 8
	q = I
	goto a
}
func Fn457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aT, b, ak, al, aU, am, D, aV, aW, E, an, r, s, aX, aY, k int32
	var ao, F, t, aZ, T, w, f, c, ap, U, g, G, H, I, aq, a0 int32
	var a1, V, a2, W, ar, as, a3, J, X, at, a4, Y, a5, Z, a6, aa int32
	var x, K, a7, au, y, a8, a9, av, ba, aw, n, bb, ax, u, bc, bd int32
	var z, j, h, ay, ab, i, L, N, O, az, be, bf, ac, bg, ad, aA int32
	var aB, bh, P, ae, aC, bi, af, bj, ag, bk, ah, A, Q, bl, aD, B int32
	var bm, bn, aE, bo, aF, o, bp, bq, l, aG, R, v, br, ai, aH, aI int32
	var aJ, aK, S, aL, bs, bt, bu, bv, aM, aN, aO, aP, aj, aQ, bw, C int32
	var bx, p, d, by, bz, aR, bA, q, e, bB, bC, aS int64
	aT = m.G0
	b = aT - 48
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak < 0 {
		goto u
	}
	al = 21
v:
	switch al + -12 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	aU = m.G0
	am = 16
	D = aU - am
	m.G0 = D
	Fn628(m, D, l1)
	a = m.M
	aV = Fn1556(m, D, b+47, 1086828)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = D + am
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV
d:
	m.G0 = b + 48
	return
A:
	Fn1632(m, 16, 4)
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
C:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn34(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai < 0 {
		goto G
	}
	aH = 21
H:
	switch aH {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto I
	case 14:
		goto J
	case 17, 19:
		goto K
	case 20:
		goto L
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 0 {
		goto M
	}
	aK = aJ
	S = aI
N:
	Fn324(m, S)
	a = m.M
	Fn324(m, S+16)
	a = m.M
	aL = aK + -1
	if aL != 0 {
		aK = aL
		S = S + 32
		goto N
	}
M:
	if ai == 0 {
		goto e
	}
	C = aI
f:
	Fn1867(m, C)
	a = m.M
e:
	goto d
z:
	z = b + 12
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto o
	}
	ay = h + -7
	if uint32(h) < uint32(ay) {
		goto O
	}
	ab = ay
P:
	i = 0
Q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	N = base.I32_extend8_s(L)
	if N < 0 {
		goto R
	}
	if ((j+3)&-4-j-i)&3 != 0 {
		goto S
	}
	if uint32(ab) <= uint32(i) {
		A = i
		goto p
	}
	O = i
T:
	az = j + O
	be = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	if (be|bf)&-2139062144 != 0 {
		A = O
		goto p
	}
	ac = O + 8
	if uint32(ac) < uint32(ab) {
		O = ac
		goto T
	}
	A = ac
p:
	if uint32(h) <= uint32(A) {
		B = A
		goto g
	}
	Q = A
U:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(j+Q))))
	if bl < 0 {
		B = Q
		goto g
	}
	aD = Q + 1
	if h != aD {
		Q = aD
		goto U
	}
o:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
V:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bm != 1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	bn = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bn)
	aE = b + 24
	bo = m.G0
	aF = 48
	o = bo - aF
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1086828
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 47
	bB = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bC
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aS)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aS)%64) | base.I64_extend_i32_u(o+16)
	bp = Fn1553(m, 1049406, o+32)
	a = m.M
	m.G0 = o + aF
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp
	goto c
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = b + 24
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto q
	}
	ap = c + -7
	if uint32(c) < uint32(ap) {
		goto X
	}
	U = ap
Y:
	g = 0
Z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	H = base.I32_extend8_s(G)
	if H < 0 {
		goto aa
	}
	if ((f+3)&-4-f-g)&3 != 0 {
		goto ab
	}
	if uint32(U) <= uint32(g) {
		x = g
		goto r
	}
	I = g
ac:
	aq = f + I
	a0 = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if (a0|a1)&-2139062144 != 0 {
		x = I
		goto r
	}
	V = I + 8
	if uint32(V) < uint32(U) {
		I = V
		goto ac
	}
	x = V
r:
	if uint32(c) <= uint32(x) {
		y = x
		goto h
	}
	K = x
ad:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f+K))))
	if a7 < 0 {
		y = K
		goto h
	}
	au = K + 1
	if c != au {
		K = au
		goto ad
	}
q:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a8 != 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	a9 = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a9)
	av = b + 24
	ba = m.G0
	aw = 48
	n = ba - aw
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1086828
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 47
	by = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bz
	aR = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aR)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aR)%64) | base.I64_extend_i32_u(n+16)
	bb = Fn1553(m, 1049406, n+32)
	a = m.M
	m.G0 = n + aw
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	if T == ax {
		goto d
	}
	Fn1868(m, f)
	a = m.M
	goto d
x:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
	goto c
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(r) < 12 {
		goto ah
	}
	s = Fn1865(m, 16)
	a = m.M
	if s == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s | 3
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto d
u:
	al = ak ^ -2147483648
	goto v
ah:
	if r == 0 {
		goto ai
	}
	base.MemoryCopy(m, b+24|1, E, r)
ai:
	aX = r<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aX)
	if an == 0 {
		goto s
	}
	Fn1868(m, E)
	a = m.M
	goto s
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < 12 {
		goto aj
	}
	F = Fn1865(m, k)
	a = m.M
	if F == 0 {
		goto E
	}
	if k == 0 {
		goto ak
	}
	base.MemoryCopy(m, F, ao, k)
ak:
	t = Fn1865(m, 16)
	a = m.M
	if t == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | 3
	goto c
aj:
	if k == 0 {
		goto al
	}
	base.MemoryCopy(m, l0+1, ao, k)
al:
	aZ = k<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aZ)
	goto c
X:
	U = 0
	goto Y
h:
	if uint32(y) < uint32(c) {
		g = y
		goto Z
	}
	goto q
ab:
	y = g + 1
	goto h
aa:
	p = 1103806595072
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	switch a2 + -2 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		d = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = d | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto ae
k:
	y = aa + 1
	goto h
i:
	Z = g + 2
	if uint32(c) <= uint32(Z) {
		d = 0
		goto a
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(f+Z))))
	if a6 <= -65 {
		aa = Z
		goto k
	}
	d = 2203318222848
	goto a
ap:
	X = int32(*(*int8)(unsafe.Add(a, uint32(f+as))))
	switch G + -240 {
	case 0:
		goto aq
	default:
	case 4:
		goto ar
	}
	if 2 < uint32((H+15)&255) {
		d = p
		goto a
	}
	if X < -64 {
		goto l
	}
	d = p
	goto a
as:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f+ar))))
	switch G + -224 {
	case 0:
		goto at
	default:
	case 13:
		goto au
	}
	if uint32((H+31)&255) < 12 {
		goto av
	}
	if H&-2 != -18 {
		d = p
		goto a
	}
	if J < -64 {
		goto i
	}
	d = p
	goto a
aw:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f+W))))
	if -65 < a3 {
		d = p
		goto a
	}
	aa = W
	goto k
ao:
	as = g + 1
	if uint32(as) < uint32(c) {
		goto ap
	}
	d = 0
	goto a
an:
	ar = g + 1
	if uint32(ar) < uint32(c) {
		goto as
	}
	d = 0
	goto a
am:
	W = g + 1
	if uint32(W) < uint32(c) {
		goto aw
	}
	d = 0
	goto a
au:
	if -97 < J {
		d = p
		goto a
	}
	goto i
at:
	if J&-32 == -96 {
		goto i
	}
	d = p
	goto a
av:
	if J < -64 {
		goto i
	}
	d = p
	goto a
l:
	at = g + 2
	if uint32(at) < uint32(c) {
		goto ax
	}
	d = 0
	goto a
ar:
	if -113 < X {
		d = p
		goto a
	}
	goto l
aq:
	if uint32((X+112)&255) < 48 {
		goto l
	}
	d = p
	goto a
ax:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f+at))))
	if !(a4 <= -65) {
		d = 2203318222848
		goto a
	}
	Y = g + 3
	if uint32(c) <= uint32(Y) {
		d = 0
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+Y))))
	if a5 < -64 {
		aa = Y
		goto k
	}
	d = 3302829850624
	goto a
af:
	if uint32(c) < 12 {
		goto ay
	}
	u = Fn1865(m, 16)
	a = m.M
	if u == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u | 3
t:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
	bA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto d
ay:
	if c == 0 {
		goto az
	}
	base.MemoryCopy(m, b+24|1, f, c)
az:
	bc = c<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bc)
	if T == 0 {
		goto t
	}
	Fn1868(m, f)
	a = m.M
	goto t
O:
	ab = 0
	goto P
g:
	if uint32(B) < uint32(h) {
		i = B
		goto Q
	}
	goto o
S:
	B = i + 1
	goto g
R:
	q = 1103806595072
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
	switch bg + -2 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
		e = q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = e | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto V
m:
	B = ah + 1
	goto g
j:
	ag = i + 2
	if uint32(h) <= uint32(ag) {
		e = 0
		goto b
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(j+ag))))
	if bk <= -65 {
		ah = ag
		goto m
	}
	e = 2203318222848
	goto b
aD:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(j+aB))))
	switch L + -240 {
	case 0:
		goto aE
	default:
	case 4:
		goto aF
	}
	if 2 < uint32((N+15)&255) {
		e = q
		goto b
	}
	if ae < -64 {
		goto n
	}
	e = q
	goto b
aG:
	P = int32(*(*int8)(unsafe.Add(a, uint32(j+aA))))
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
		e = q
		goto b
	}
	if P < -64 {
		goto j
	}
	e = q
	goto b
aK:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(j+ad))))
	if -65 < bh {
		e = q
		goto b
	}
	ah = ad
	goto m
aC:
	aB = i + 1
	if uint32(aB) < uint32(h) {
		goto aD
	}
	e = 0
	goto b
aB:
	aA = i + 1
	if uint32(aA) < uint32(h) {
		goto aG
	}
	e = 0
	goto b
aA:
	ad = i + 1
	if uint32(ad) < uint32(h) {
		goto aK
	}
	e = 0
	goto b
aI:
	if -97 < P {
		e = q
		goto b
	}
	goto j
aH:
	if P&-32 == -96 {
		goto j
	}
	e = q
	goto b
aJ:
	if P < -64 {
		goto j
	}
	e = q
	goto b
n:
	aC = i + 2
	if uint32(aC) < uint32(h) {
		goto aL
	}
	e = 0
	goto b
aF:
	if -113 < ae {
		e = q
		goto b
	}
	goto n
aE:
	if uint32((ae+112)&255) < 48 {
		goto n
	}
	e = q
	goto b
aL:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(j+aC))))
	if !(bi <= -65) {
		e = 2203318222848
		goto b
	}
	af = i + 3
	if uint32(h) <= uint32(af) {
		e = 0
		goto b
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(j+af))))
	if bj < -64 {
		ah = af
		goto m
	}
	e = 3302829850624
	goto b
W:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
		*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(l) < 12 {
		goto aM
	}
	R = Fn1865(m, l)
	a = m.M
	if R == 0 {
		goto B
	}
	if l == 0 {
		goto aN
	}
	base.MemoryCopy(m, R, aG, l)
aN:
	v = Fn1865(m, 16)
	a = m.M
	if v == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = v | 3
	goto c
aM:
	if l == 0 {
		goto aO
	}
	base.MemoryCopy(m, l0+1, aG, l)
aO:
	br = l<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(br)
	goto c
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aO == 0 {
		goto aP
	}
	aP = aO
	aj = aN
aQ:
	Fn324(m, aj)
	a = m.M
	aQ = aP + -1
	if aQ != 0 {
		aP = aQ
		aj = aj + 16
		goto aQ
	}
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bw == 0 {
		goto e
	}
	C = aN
	goto f
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, aM)
	a = m.M
	C = aM
	goto f
J:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bu == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = bv
	goto f
I:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = bt
	goto f
G:
	aH = ai ^ -2147483648
	goto H
}
func Fn462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, b, aW, o, v, S, F, T, U, V, G, W, g, X, Y, f int32
	var H, j, Z, w, I, aa, k, ab, ac, ad, aX, aY, aZ, h, x, ae int32
	var y, z, a0, i, J, af, a1, ag, K, a2, a3, a4, a5, a6, L, ah int32
	var ai, aj, l, a7, ak, a8, p, al, a9, ba, am, bb, A, q, B, an int32
	var c, N, ao, ap, aq, ar, C, as, bc, bd, be, bf, at, au, av, aw int32
	var O, ax, bg, r, ay, az, bh, d, aA, P, aB, aC, aD, aE, D, aF int32
	var bi, bj, bk, bl, aG, aH, aI, aJ, Q, aK, bm, s, aL, bn, aM, e int32
	var aN, aO, n, bo, aP, bp, t, aQ, bq, br, aR, bs, aS, E, bt, u int32
	var aT, bu, bv, R, aU int64
	_ = bh
	aV = m.G0
	b = aV - 48
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aW != -2147483628 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = 87381
	if uint32(v) < uint32(S) {
		goto l
	}
	F = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		G = 4
		goto n
	}
	U = F * 12
	V = Fn1865(m, U)
	a = m.M
	if V == 0 {
		goto o
	}
	G = V
n:
	W = 4
	g = o + v<<(uint(W)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	X = b + 24 | W
	Y = 0
	f = Y
	H = 4
	j = o
	Z = o
	w = G
	I = Y
	aa = 0
	aT = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if j == g {
		ac = Z
		ad = g
		goto q
	}
	k = j + 16
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != -1 {
		goto r
	}
	ac = k
	ad = k
q:
	h = ac
	x = I
	ae = ad
	y = aa & -256
	R = aT
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&255 == 0 {
		goto t
	}
	if f != z {
		L = w
		goto g
	}
	a0 = m.G0
	i = a0 - 16
	m.G0 = i
	J = 4
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = af << 1
	if uint32(J) < uint32(ag) {
		goto u
	}
	K = J
v:
	Fn433(m, i+J, af, a1, K, 4, 12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a2 != 1 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, a3, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn34(m, 4, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 48
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto h
k:
	bs = m.G0
	aS = 16
	E = bs - aS
	m.G0 = E
	Fn628(m, E, l1)
	a = m.M
	bt = Fn1556(m, E, b+47, 1086928)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = E + aS
	u = bt
	goto a
l:
	F = v
	goto m
y:
	az = int32(uint32(g-h) >> 4)
	bh = base.B2i32(g == h)
	if g == h {
		goto z
	}
	d = h
	aA = az
A:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P < 0 {
		goto B
	}
	aB = 21
C:
	switch aB {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto D
	case 14:
		goto E
	case 17, 19:
		goto F
	case 20:
		goto G
	default:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD == 0 {
		goto H
	}
	aE = aD
	D = aC
I:
	Fn324(m, D)
	a = m.M
	Fn324(m, D+16)
	a = m.M
	aF = aE + -1
	if aF != 0 {
		aE = aF
		D = D + 32
		goto I
	}
H:
	if P == 0 {
		goto b
	}
	s = aC
d:
	Fn1867(m, s)
	a = m.M
b:
	aL = aA + -1
	if aL != 0 {
		d = d + 16
		aA = aL
		goto A
	}
z:
	if T != 0 {
		Fn1868(m, o)
		a = m.M
	}
	if g == h {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	bn = m.G0
	aM = 32
	e = bn - aM
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1096492
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az + x
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(aU)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(aU)%64) | base.I64_extend_i32_u(e+4)
	aN = Fn629(m, 1049375, e+16)
	a = m.M
	m.G0 = e + aM
	if f == 0 {
		goto J
	}
	aO = f
	n = A
K:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aP = 3
	if bo&aP != aP {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16843009
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = 72340172838076673
	t = bp ^ 3
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aQ + -1
	if aQ != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if bq != 0 {
		br = *(*int32)(unsafe.Add(a, uint32(t+4)))
		Fn1868(m, br)
		a = m.M
	}
	Fn1868(m, t)
	a = m.M
i:
	aR = aO + -1
	if aR != 0 {
		aO = aR
		n = n + 12
		goto K
	}
J:
	if z == 0 {
		u = aN
		goto a
	}
	Fn1868(m, A)
	a = m.M
	u = aN
	goto a
f:
	if g == q {
		goto L
	}
	an = int32(uint32(g-q) >> 4)
	c = q
M:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N < 0 {
		goto N
	}
	ao = 21
O:
	switch ao {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto P
	case 14:
		goto Q
	case 17, 19:
		goto R
	case 20:
		goto S
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq == 0 {
		goto T
	}
	ar = aq
	C = ap
U:
	Fn324(m, C)
	a = m.M
	Fn324(m, C+16)
	a = m.M
	as = ar + -1
	if as != 0 {
		ar = as
		C = C + 32
		goto U
	}
T:
	if N == 0 {
		goto c
	}
	r = ap
e:
	Fn1867(m, r)
	a = m.M
c:
	ay = an + -1
	if ay != 0 {
		an = ay
		c = c + 16
		goto M
	}
L:
	if T == 0 {
		u = B
		goto a
	}
	Fn1868(m, o)
	a = m.M
	u = B
	goto a
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != -1 {
		goto y
	}
	q = h
	B = A
	goto f
V:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f == 0 {
		goto W
	}
	aj = f
	l = w
X:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ak = 3
	if a7&ak != ak {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16843009
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = 72340172838076673
	p = a8 ^ 3
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al + -1
	if al != 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a9 != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(p+4)))
		Fn1868(m, ba)
		a = m.M
	}
	Fn1868(m, p)
	a = m.M
j:
	am = aj + -1
	if am != 0 {
		aj = am
		l = l + 12
		goto X
	}
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if bb == 0 {
		q = k
		B = ai
		goto f
	}
	Fn1868(m, w)
	a = m.M
	q = k
	B = ai
	goto f
r:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aX
	bu = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(X))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	Fn457(m, b+12, b+24)
	a = m.M
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aY == 0 {
		goto V
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = k
	x = I + 1
	ae = k
	y = aZ
	R = bv
	goto s
g:
	ah = L + H
	*(*int64)(unsafe.Add(a, uint32(ah))) = R
	*(*int32)(unsafe.Add(a, uint32(ah+-4))) = y
	f = f + 1
	H = H + 12
	j = ae
	Z = h
	w = L
	I = x
	aa = y
	aT = R
	goto p
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = a6
	goto g
u:
	K = ag
	goto v
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	m.G0 = i + 16
	goto Y
S:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av == 0 {
		goto Z
	}
	aw = av
	O = au
aa:
	Fn324(m, O)
	a = m.M
	ax = aw + -1
	if ax != 0 {
		aw = ax
		O = O + 16
		goto aa
	}
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bg == 0 {
		goto c
	}
	r = au
	goto e
R:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn324(m, at)
	a = m.M
	r = at
	goto e
Q:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = bf
	goto e
P:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bc == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = bd
	goto e
N:
	ao = N ^ -2147483648
	goto O
G:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aI == 0 {
		goto ab
	}
	aJ = aI
	Q = aH
ac:
	Fn324(m, Q)
	a = m.M
	aK = aJ + -1
	if aK != 0 {
		aJ = aK
		Q = Q + 16
		goto ac
	}
ab:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bm == 0 {
		goto b
	}
	s = aH
	goto d
F:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn324(m, aG)
	a = m.M
	s = aG
	goto d
E:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = bl
	goto d
D:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bi == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = bj
	goto d
B:
	aB = P ^ -2147483648
	goto C
}
func Fn517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, aN, o, x, aO, N, y, O, P, p, aP, Q, z, A, R int32
	var S, aQ, q, aR, f, B, T, aS, U, C, aT, aU, aV, aW, aX, D int32
	var r, s, aY, aZ, E, V, g, a0, W, a1, i, X, a2, a3, Y, a4 int32
	var Z, aa, ab, ac, ad, a5, t, j, ae, a6, c, af, F, ag, ah, ai int32
	var aj, u, ak, a7, a8, a9, ba, al, am, an, ao, G, ap, bb, k, aq int32
	var H, bc, e, bd, h, ar, be, as, bf, l, at, bg, bh, au, bi, av int32
	var v, bj, bk, I, bl, aw, ax, J, d, ay, K, az, aA, aB, aC, w int32
	var aD, bm, bn, bo, bp, aE, aF, aG, aH, L, aI, bq, n, aJ, br int32
	var bs, bt, bu, bv, bw, aK, aL int64
	_ = a6
	aM = m.G0
	b = aM - 80
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN != -2147483628 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + o<<4
	N = 43690
	if uint32(o) < uint32(N) {
		goto l
	}
	y = N
m:
	if o != 0 {
		goto n
	}
	p = 8
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	Fn618(m, b+32, b)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP != 0 {
		goto p
	}
	Q = b + 49
	z = 0
	A = 9
	R = p
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if S == 0 {
		goto r
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int64)(unsafe.Add(a, uint32(Q)+7))
	*(*int64)(unsafe.Add(a, uint32(b)+71)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z != aQ {
		D = R
		goto h
	}
	q = b + 20
	aR = m.G0
	f = aR - 16
	m.G0 = f
	B = 4
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = T << 1
	if uint32(B) < uint32(U) {
		goto s
	}
	C = B
t:
	Fn433(m, f+B, T, aS, C, 8, 24)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT != 1 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aU, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax == J {
		goto v
	}
	d = J
	ay = int32(uint32(ax-J) >> 4)
w:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K < 0 {
		goto x
	}
	az = 21
y:
	switch az {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto z
	case 14:
		goto A
	case 17, 19:
		goto B
	case 20:
		goto C
	default:
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB == 0 {
		goto D
	}
	aC = aB
	w = aA
E:
	Fn324(m, w)
	a = m.M
	Fn324(m, w+16)
	a = m.M
	aD = aC + -1
	if aD != 0 {
		aC = aD
		w = w + 32
		goto E
	}
D:
	if K == 0 {
		goto b
	}
	n = aA
d:
	Fn1867(m, n)
	a = m.M
b:
	aJ = ay + -1
	if aJ != 0 {
		d = d + 16
		ay = aJ
		goto w
	}
v:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br == 0 {
		goto a
	}
	Fn1868(m, aw)
	a = m.M
	goto a
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bl == 0 {
		goto f
	}
	Fn1868(m, I)
	a = m.M
	goto f
p:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	I = p
	goto g
F:
	Fn34(m, 8, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G0
	av = 16
	v = bi - av
	m.G0 = v
	Fn628(m, v, l1)
	a = m.M
	bj = Fn1556(m, v, b+79, 1086944)
	a = m.M
	Fn324(m, l1)
	a = m.M
	m.G0 = v + av
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	goto a
l:
	y = o
	goto m
n:
	O = y * 24
	P = Fn1865(m, O)
	a = m.M
	if P == 0 {
		goto F
	}
	p = P
	goto o
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	aK = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	Z = base.I32_wrap_i64(aK)
	if Z == -1 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = int32(uint32(t-j) >> 4)
	a6 = base.B2i32(t == j)
	if t == j {
		goto G
	}
	c = j
	af = ae
H:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F < 0 {
		goto I
	}
	ag = 21
J:
	switch ag {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto K
	case 14:
		goto L
	case 17, 19:
		goto M
	case 20:
		goto N
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai == 0 {
		goto O
	}
	aj = ai
	u = ah
P:
	Fn324(m, u)
	a = m.M
	Fn324(m, u+16)
	a = m.M
	ak = aj + -1
	if ak != 0 {
		aj = ak
		u = u + 32
		goto P
	}
O:
	if F == 0 {
		goto c
	}
	k = ah
e:
	Fn1867(m, k)
	a = m.M
c:
	aq = af + -1
	if aq != 0 {
		c = c + 16
		af = aq
		goto H
	}
G:
	if a5 != 0 {
		Fn1868(m, aa)
		a = m.M
	}
	if t == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	H = 32
	bc = m.G0
	e = bc - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1096492
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae + ad
	aL = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(aL)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(aL)%64) | base.I64_extend_i32_u(e+4)
	bd = Fn629(m, 1049375, e+16)
	a = m.M
	m.G0 = e + H
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	if ab == 0 {
		goto Q
	}
	h = ac + 8
	ar = ab
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	as = 3
	if be&as != as {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
	l = bf ^ 3
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at + -1
	if at != 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if bg != 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn1868(m, bh)
		a = m.M
	}
	Fn1868(m, l)
	a = m.M
i:
	au = ar + -1
	if au != 0 {
		h = h + 24
		ar = au
		goto R
	}
Q:
	if Z == 0 {
		goto a
	}
	Fn1868(m, ac)
	a = m.M
	goto a
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		I = E
		goto g
	}
	V = s
	g = E + 8
T:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	W = 3
	if a0&W != W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	i = a1 ^ 3
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X + -1
	if X != 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2 != 0 {
		a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn1868(m, a3)
		a = m.M
	}
	Fn1868(m, i)
	a = m.M
j:
	Y = V + -1
	if Y != 0 {
		V = Y
		g = g + 24
		goto T
	}
	I = E
	goto g
h:
	r = D + A
	*(*uint8)(unsafe.Add(a, uint32(r+-1))) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(r+-9))) = bs
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(r))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+71))
	*(*int64)(unsafe.Add(a, uint32(r)+7)) = bw
	s = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn618(m, b+32, b)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY == 0 {
		z = s
		A = A + 24
		R = D
		goto q
	}
	goto S
U:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = aX
	goto h
s:
	C = U
	goto t
u:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aW
	m.G0 = f + 16
	goto U
N:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an == 0 {
		goto V
	}
	ao = an
	G = am
W:
	Fn324(m, G)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		G = G + 16
		goto W
	}
V:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb == 0 {
		goto c
	}
	k = am
	goto e
M:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn324(m, al)
	a = m.M
	k = al
	goto e
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a9 == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ba
	goto e
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = a8
	goto e
I:
	ag = F ^ -2147483648
	goto J
C:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aG == 0 {
		goto X
	}
	aH = aG
	L = aF
Y:
	Fn324(m, L)
	a = m.M
	aI = aH + -1
	if aI != 0 {
		aH = aI
		L = L + 16
		goto Y
	}
X:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bq == 0 {
		goto b
	}
	n = aF
	goto d
B:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn324(m, aE)
	a = m.M
	n = aE
	goto d
A:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bo == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = bp
	goto d
z:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = bn
	goto d
x:
	az = K ^ -2147483648
	goto y
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, d, ay, az, e, b, aA, f int32
	var g int64
	h = m.G0
	c = h - 16
	m.G0 = c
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
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = m.G0
	e = 32
	b = az - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1084768
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(61))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	aA = Fn629(m, 1049341, b+16)
	a = m.M
	m.G0 = b + e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	if !(ax < f) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al != 111 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if am != 98 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if an != 115 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ao != 101 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ap != 114 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aq != 118 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ar != 97 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if as != 116 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if at != 105 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if au != 111 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if av != 110 {
		goto a
	}
	aw = 2304
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aw)
	goto b
g:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ab != 105 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ac != 110 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ad != 118 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ae != 97 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if af != 114 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ag != 105 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ah != 97 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ai != 110 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aj != 116 {
		goto a
	}
	ak = 2048
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ak)
	goto b
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if S != 116 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if T != 101 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if U != 109 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if V != 112 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if W != 111 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if X != 114 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if Y != 97 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if Z != 108 {
		goto a
	}
	aa = 1792
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aa)
	goto b
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E + -97 {
	case 0:
		goto i
	default:
		goto a
	case 13:
		goto j
	}
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u + -100 {
	case 0:
		goto k
	default:
		goto a
	case 14:
		goto l
	case 18:
		goto m
	}
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 112 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 117 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 114 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 101 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch n + -100 {
	case 0:
		goto n
	default:
		goto a
	case 18:
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if r != 97 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if s != 108 {
		goto a
	}
	t = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(t)
	goto b
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 101 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 102 {
		goto a
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	goto b
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if B != 117 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if C != 110 {
		goto a
	}
	D = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
	goto b
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if y != 97 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if z != 108 {
		goto a
	}
	A = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	goto b
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v != 101 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if w != 102 {
		goto a
	}
	x = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L != 99 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if N != 116 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if O != 105 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if P != 111 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if Q != 110 {
		goto a
	}
	R = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(R)
	goto b
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 111 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 110 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 100 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 101 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J != 116 {
		goto a
	}
	K = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(K)
	goto b
}
func Fn622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, b, ah, ai, aH, aj, D, aI, aJ, k, ak, E, t, aK, l, al int32
	var F, u, aL, x, i, e, am, T, f, G, H, I, an, aM, aN, U int32
	var aO, V, ao, ap, aP, J, W, aq, aQ, X, aR, Y, aS, Z, y, K int32
	var aT, ar, z, aU, aV, as, aW, at, p, aX, aY, n, au, L, v, aZ int32
	var A, j, g, av, aa, h, N, O, P, aw, a0, a1, ab, a2, ac, ax int32
	var ay, a3, Q, ad, az, a4, ae, a5, af, a6, ag, B, R, a7, aA, C int32
	var a8, a9, aB, ba, aC, q, bb, bc, o, aD, S, w, bd int32
	var r, c, be, bf, aE, s, d, bg, bh, aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah < 0 {
		goto p
	}
	ai = 21
q:
	switch ai + -12 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
	aH = m.G0
	aj = 16
	D = aH - aj
	m.G0 = D
	Fn628(m, D, l1)
	a = m.M
	aI = Fn1556(m, D, b+47, 1086828)
	a = m.M
	m.G0 = D + aj
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
c:
	m.G0 = b + 48
	return
v:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn34(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn34(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn34(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn34(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = b + 12
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto l
	}
	av = g + -7
	if uint32(g) < uint32(av) {
		goto D
	}
	aa = av
E:
	h = 0
F:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	O = base.I32_extend8_s(N)
	if O < 0 {
		goto G
	}
	if ((j+3)&-4-j-h)&3 != 0 {
		goto H
	}
	if uint32(aa) <= uint32(h) {
		B = h
		goto m
	}
	P = h
I:
	aw = j + P
	a0 = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if (a0|a1)&-2139062144 != 0 {
		B = P
		goto m
	}
	ab = P + 8
	if uint32(ab) < uint32(aa) {
		P = ab
		goto I
	}
	B = ab
m:
	if uint32(g) <= uint32(B) {
		C = B
		goto d
	}
	R = B
J:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(j+R))))
	if a7 < 0 {
		C = R
		goto d
	}
	aA = R + 1
	if g != aA {
		R = aA
		goto J
	}
l:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 != 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	a9 = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a9)
	aB = b + 24
	ba = m.G0
	aC = 48
	q = ba - aC
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1086828
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 47
	bg = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bh
	aF = 32
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aF)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aF)%64) | base.I64_extend_i32_u(q+16)
	bb = Fn1553(m, 1049406, q+32)
	a = m.M
	m.G0 = q + aC
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	goto c
t:
	x = b + 12
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto n
	}
	am = e + -7
	if uint32(e) < uint32(am) {
		goto M
	}
	T = am
N:
	f = 0
O:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+f))))
	H = base.I32_extend8_s(G)
	if H < 0 {
		goto P
	}
	if ((i+3)&-4-i-f)&3 != 0 {
		goto Q
	}
	if uint32(T) <= uint32(f) {
		y = f
		goto o
	}
	I = f
R:
	an = i + I
	aM = *(*int32)(unsafe.Add(a, uint32(an+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if (aM|aN)&-2139062144 != 0 {
		y = I
		goto o
	}
	U = I + 8
	if uint32(U) < uint32(T) {
		I = U
		goto R
	}
	y = U
o:
	if uint32(e) <= uint32(y) {
		z = y
		goto e
	}
	K = y
S:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(i+K))))
	if aT < 0 {
		z = K
		goto e
	}
	ar = K + 1
	if e != ar {
		K = ar
		goto S
	}
n:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
T:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU != 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aV = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aV)
	as = b + 24
	aW = m.G0
	at = 48
	p = aW - at
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1086828
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 47
	be = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bf
	aE = 32
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aE)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aE)%64) | base.I64_extend_i32_u(p+16)
	aX = Fn1553(m, 1049406, p+32)
	a = m.M
	m.G0 = p + at
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	goto c
s:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
	goto c
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
	goto c
p:
	ai = ah ^ -2147483648
	goto q
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(k) < 12 {
		goto X
	}
	E = Fn1865(m, k)
	a = m.M
	if E == 0 {
		goto C
	}
	if k == 0 {
		goto Y
	}
	base.MemoryCopy(m, E, ak, k)
Y:
	t = Fn1865(m, 16)
	a = m.M
	if t == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | 3
	goto c
X:
	if k == 0 {
		goto Z
	}
	base.MemoryCopy(m, l0+1, ak, k)
Z:
	aK = k<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aK)
	goto c
V:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l) < 12 {
		goto aa
	}
	F = Fn1865(m, l)
	a = m.M
	if F == 0 {
		goto A
	}
	if l == 0 {
		goto ab
	}
	base.MemoryCopy(m, F, al, l)
ab:
	u = Fn1865(m, 16)
	a = m.M
	if u == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = u | 3
	goto c
aa:
	if l == 0 {
		goto ac
	}
	base.MemoryCopy(m, l0+1, al, l)
ac:
	aL = l<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	goto c
M:
	T = 0
	goto N
e:
	if uint32(z) < uint32(e) {
		f = z
		goto O
	}
	goto n
Q:
	z = f + 1
	goto e
P:
	r = 1103806595072
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	switch aO + -2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		c = r
	}
a:
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto T
h:
	z = Z + 1
	goto e
f:
	Y = f + 2
	if uint32(e) <= uint32(Y) {
		c = 0
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(i+Y))))
	if aS <= -65 {
		Z = Y
		goto h
	}
	c = 2203318222848
	goto a
ag:
	W = int32(*(*int8)(unsafe.Add(a, uint32(i+ap))))
	switch G + -240 {
	case 0:
		goto ah
	default:
	case 4:
		goto ai
	}
	if 2 < uint32((H+15)&255) {
		c = r
		goto a
	}
	if W < -64 {
		goto i
	}
	c = r
	goto a
aj:
	J = int32(*(*int8)(unsafe.Add(a, uint32(i+ao))))
	switch G + -224 {
	case 0:
		goto ak
	default:
	case 13:
		goto al
	}
	if uint32((H+31)&255) < 12 {
		goto am
	}
	if H&-2 != -18 {
		c = r
		goto a
	}
	if J < -64 {
		goto f
	}
	c = r
	goto a
an:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(i+V))))
	if -65 < aP {
		c = r
		goto a
	}
	Z = V
	goto h
af:
	ap = f + 1
	if uint32(ap) < uint32(e) {
		goto ag
	}
	c = 0
	goto a
ae:
	ao = f + 1
	if uint32(ao) < uint32(e) {
		goto aj
	}
	c = 0
	goto a
ad:
	V = f + 1
	if uint32(V) < uint32(e) {
		goto an
	}
	c = 0
	goto a
al:
	if -97 < J {
		c = r
		goto a
	}
	goto f
ak:
	if J&-32 == -96 {
		goto f
	}
	c = r
	goto a
am:
	if J < -64 {
		goto f
	}
	c = r
	goto a
i:
	aq = f + 2
	if uint32(aq) < uint32(e) {
		goto ao
	}
	c = 0
	goto a
ai:
	if -113 < W {
		c = r
		goto a
	}
	goto i
ah:
	if uint32((W+112)&255) < 48 {
		goto i
	}
	c = r
	goto a
ao:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(i+aq))))
	if !(aQ <= -65) {
		c = 2203318222848
		goto a
	}
	X = f + 3
	if uint32(e) <= uint32(X) {
		c = 0
		goto a
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(i+X))))
	if aR < -64 {
		Z = X
		goto h
	}
	c = 3302829850624
	goto a
U:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
		*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(n) < 12 {
		goto ap
	}
	L = Fn1865(m, n)
	a = m.M
	if L == 0 {
		goto y
	}
	if n == 0 {
		goto aq
	}
	base.MemoryCopy(m, L, au, n)
aq:
	v = Fn1865(m, 16)
	a = m.M
	if v == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = v | 3
	goto c
ap:
	if n == 0 {
		goto ar
	}
	base.MemoryCopy(m, l0+1, au, n)
ar:
	aZ = n<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aZ)
	goto c
D:
	aa = 0
	goto E
d:
	if uint32(C) < uint32(g) {
		h = C
		goto F
	}
	goto l
H:
	C = h + 1
	goto d
G:
	s = 1103806595072
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))))
	switch a2 + -2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
		d = s
	}
b:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = d | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto K
j:
	C = ag + 1
	goto d
g:
	af = h + 2
	if uint32(g) <= uint32(af) {
		d = 0
		goto b
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(j+af))))
	if a6 <= -65 {
		ag = af
		goto j
	}
	d = 2203318222848
	goto b
av:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(j+ay))))
	switch N + -240 {
	case 0:
		goto aw
	default:
	case 4:
		goto ax
	}
	if 2 < uint32((O+15)&255) {
		d = s
		goto b
	}
	if ad < -64 {
		goto k
	}
	d = s
	goto b
ay:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(j+ax))))
	switch N + -224 {
	case 0:
		goto az
	default:
	case 13:
		goto aA
	}
	if uint32((O+31)&255) < 12 {
		goto aB
	}
	if O&-2 != -18 {
		d = s
		goto b
	}
	if Q < -64 {
		goto g
	}
	d = s
	goto b
aC:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(j+ac))))
	if -65 < a3 {
		d = s
		goto b
	}
	ag = ac
	goto j
au:
	ay = h + 1
	if uint32(ay) < uint32(g) {
		goto av
	}
	d = 0
	goto b
at:
	ax = h + 1
	if uint32(ax) < uint32(g) {
		goto ay
	}
	d = 0
	goto b
as:
	ac = h + 1
	if uint32(ac) < uint32(g) {
		goto aC
	}
	d = 0
	goto b
aA:
	if -97 < Q {
		d = s
		goto b
	}
	goto g
az:
	if Q&-32 == -96 {
		goto g
	}
	d = s
	goto b
aB:
	if Q < -64 {
		goto g
	}
	d = s
	goto b
k:
	az = h + 2
	if uint32(az) < uint32(g) {
		goto aD
	}
	d = 0
	goto b
ax:
	if -113 < ad {
		d = s
		goto b
	}
	goto k
aw:
	if uint32((ad+112)&255) < 48 {
		goto k
	}
	d = s
	goto b
aD:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(j+az))))
	if !(a4 <= -65) {
		d = 2203318222848
		goto b
	}
	ae = h + 3
	if uint32(g) <= uint32(ae) {
		d = 0
		goto b
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(j+ae))))
	if a5 < -64 {
		ag = ae
		goto j
	}
	d = 3302829850624
	goto b
L:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
		*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(o) < 12 {
		goto aE
	}
	S = Fn1865(m, o)
	a = m.M
	if S == 0 {
		goto w
	}
	if o == 0 {
		goto aF
	}
	base.MemoryCopy(m, S, aD, o)
aF:
	w = Fn1865(m, 16)
	a = m.M
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = w | 3
	goto c
aE:
	if o == 0 {
		goto aG
	}
	base.MemoryCopy(m, l0+1, aD, o)
aG:
	bd = o<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bd)
	goto c
}
func Fn691(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var ap, b, t, F, G, H, I, J, K, L, aq, ar, N, u, O, P int32
	var Q, R, S, as, k, T, at, U, V, W, h, l, n, v, X, Y int32
	var au, f, Z, aa, av, aw, ax, ay, w, x, az, aA, aB, y, o, p int32
	var aC, g, z, ab, ac, aD, ad, ae, A, B, aE, aF, aG, aH, aI, C int32
	var aJ, aK, aL, aM, aN, af, i, q, ag, aO, aP, j, aQ, aR, aS, c int32
	var ah, aT, d, ai, aU, e, aj int32
	var r, ak, D, s, E, al, aV, aW, am, an, ao int64
	ap = m.G0
	b = ap - 80
	m.G0 = b
	if uint64(l1) < 1000 {
		u = 20
		s = l1
		goto f
	}
	t = 20
	r = l1
g:
	F = b + 8 + t
	G = -4
	ak = 10000
	D = base.I64_div_u_s(r, ak)
	H = base.I32_wrap_i64(r - D*ak)
	I = 65535
	J = 100
	K = base.I32_div_u_s(H&I, J)
	L = 1
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(L)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(F+G))) = uint16(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32((H-K*J)&I<<(uint(L)%32))+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(F+-2))) = uint16(ar)
	N = t + G
	if 9999999 < uint64(r) {
		t = N
		r = D
		goto g
	}
	u = N
	s = D
f:
	if uint64(s) <= 9 {
		k = u
		E = s
		goto h
	}
	O = u + -2
	P = base.I32_wrap_i64(s)
	Q = 65535
	R = 100
	S = base.I32_div_u_s(P&Q, R)
	as = int32(*(*uint16)(unsafe.Add(a, uint32((P-S*R)&Q<<1)+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+O))) = uint16(as)
	k = O
	E = base.I64_extend_i32_u(S)
h:
	if l1 == 0 {
		goto i
	}
	if E == 0 {
		goto j
	}
i:
	T = k + -1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)<<1)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+T))) = uint8(at)
	V = 21
	W = T
k:
	h = V - k
	l = Fn1865(m, h)
	a = m.M
	if l != 0 {
		goto l
	}
	Fn34(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l3 != 0 {
		goto m
	}
	Y = 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	al = base.I64_extend_i32_u(int32(79)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al | base.I64_extend_i32_u(b+28)
	au = Fn91(m, b+40, 1091972, 1050220, b+8)
	a = m.M
	if au != 0 {
		goto o
	}
	if l3 == 0 {
		goto c
	}
	f = l2
	Z = l3 * 12
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	switch aa&3 + -1 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	}
	w = int32(uint32(aa) >> 2)
	x = f + 1
d:
	az = Fn117(m, b+8, x, w)
	a = m.M
	if az != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aV = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aB != y {
		C = y
		goto e
	}
	o = b + 40
	p = 1
	aC = m.G0
	g = aC - 16
	m.G0 = g
	z = p + y
	if uint32(p) <= uint32(z) {
		goto t
	}
	ab = 0
	Fn27(m, ab, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	U = 20
	if k != U {
		V = U
		W = k
		goto k
	}
	n = 0
	v = 1
	goto a
l:
	if h == 0 {
		n = h
		v = l
		goto a
	}
	base.MemoryCopy(m, l, b+8+W, h)
	n = h
	v = l
	goto a
u:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aU = m.G0
	e = aU - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 1092012
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 79
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(ao)%64) | base.I64_extend_i32_u(e+8)
	aj = 16
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(aj)<<(uint(ao)%64) | base.I64_extend_i32_u(e)
	Fn92(m, 1050157, e+aj, 1100164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aT = m.G0
	d = aT - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 1092012
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	an = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(an)%64) | base.I64_extend_i32_u(d+8)
	ai = 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ai)<<(uint(an)%64) | base.I64_extend_i32_u(d)
	Fn92(m, 1050157, d+ai, 1092056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aS = m.G0
	c = aS - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 1098632
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	am = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(am)%64) | base.I64_extend_i32_u(c+8)
	ah = 16
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ah)<<(uint(am)%64) | base.I64_extend_i32_u(c)
	Fn92(m, 1050157, c+ah, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn34(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	X = Fn1865(m, l3)
	a = m.M
	if X == 0 {
		goto w
	}
	Y = X
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
		Fn1868(m, aP)
		a = m.M
	}
	if uint32(i) < 12 {
		goto x
	}
	j = Fn1865(m, 16)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j | 3
b:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	m.G0 = b + 80
	return
q:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(f+4)))
	w = ax
	x = ay
	goto d
r:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	w = av
	x = aw
	goto d
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = 35
	*(*uint8)(unsafe.Add(a, uint32(aJ+C))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al | base.I64_extend_i32_u(b+64)
	aL = Fn91(m, b+40, 1091972, 1050220, b+8)
	a = m.M
	if aL != 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
		Fn1868(m, aN)
		a = m.M
	}
	af = Z + -12
	if af != 0 {
		f = f + 12
		Z = af
		goto p
	}
	goto c
y:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = aI
	goto e
t:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = 8
	ae = ac << 1
	if uint32(z) < uint32(ae) {
		goto z
	}
	A = z
A:
	if uint32(A) < uint32(ad) {
		goto B
	}
	B = A
C:
	Fn433(m, g+4, ac, aD, B, p, p)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aE != 1 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, aF, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	A = ae
	goto A
B:
	B = ad
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aH
	m.G0 = g + 16
	goto y
x:
	if i == 0 {
		goto E
	}
	base.MemoryCopy(m, b+8|1, q, i)
E:
	aQ = i<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aQ)
	if ag == 0 {
		goto b
	}
	Fn1868(m, q)
	a = m.M
	goto b
	goto b
}
func Fn771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aP, u, N, O, aQ, aR, d, l, P, Q, R, S, T, e, U, aS int32
	var aT, aU, aV, n, o, v, w, x, V, W, X, Y, Z, aa, y, ab int32
	var ac, ad, aW, ae, af, h, f, c, ag, ah, ai, z, aj, aX, ak, al int32
	var A, am, an, ao, g, p, aY, q, aZ, a0, a1, ap, aq, B, C, ar int32
	var a2, as, i, D, b, at, E, au, j, av, aw, ax, F, ay, az, a3 int32
	var G, aA, aB, a4, aC, a5, H, a6, I, a7, J, r, aD, aE, a8, s int32
	var aF, a9, aG, ba, aH, bb, bc, k, aI, bd, be, aJ, aK, aL int32
	var K, aM, aN, t, aO, L, bf, bg int64
	aP = m.G0
	u = aP - 16
	m.G0 = u
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = N & 3
	switch O + -1 {
	default:
	case 1, 2:
		goto e
	}
	d = int32(uint32(N) >> 2)
	l = l1 + 1
f:
	if uint32(d) < 4 {
		h = 0
		f = d
		c = l
		goto b
	}
	P = d + -4
	Q = int32(uint32(P)>>2) + 1
	R = Q & 3
	if uint32(P) < 12 {
		W = 0
		X = d
		Y = l
		goto g
	}
	S = 0
	T = d
	e = l
	U = Q & 2147483644
h:
	aS = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 5
	o = 656542357
	v = (aS ^ base.I32_rotl((aT^base.I32_rotl((aU^base.I32_rotl((aV^base.I32_rotl(S, n))*o, n))*o, n))*o, n)) * o
	w = T + -16
	x = e + 16
	V = U + -4
	if V != 0 {
		S = v
		T = w
		e = x
		U = V
		goto h
	}
	if R == 0 {
		h = v
		f = w
		c = x
		goto b
	}
	W = v
	X = w
	Y = x
g:
	Z = W
	aa = X
	y = Y
	ab = R
i:
	ac = aa + -4
	ad = y + 4
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = (aW ^ base.I32_rotl(Z, int32(5))) * 656542357
	af = ab + -1
	if af != 0 {
		Z = ae
		aa = ac
		y = ad
		ab = af
		goto i
	}
	h = ae
	f = ac
	c = ad
b:
	if f == 0 {
		B = h
		C = c
		goto c
	}
	ag = f & 3
	if ag != 0 {
		goto j
	}
	A = h
	am = c
k:
	if uint32(f) < 4 {
		B = A
		C = c
		goto c
	}
	an = c + f
	ao = A
	g = am
l:
	p = 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = 656542357
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	ap = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(ao, p)^aY)*q, p)^aZ)*q, p)^a0)*q, p) ^ a1) * q
	aq = g + 4
	if aq != an {
		ao = ap
		g = aq
		goto l
	}
	B = ap
	C = an
c:
	ar = (base.I32_rotl(B, int32(5)) ^ 255) * 656542357
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 != 0 {
		goto m
	}
	as = 1
	Fn300(m, u+8, l0, as, l0+16, as)
	a = m.M
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(uint32(ar) >> 25)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = 0
	E = C
	au = at
	j = i & ar
	av = at
n:
	K = *(*int64)(unsafe.Add(a, uint32(b+j)))
	aM = K ^ base.I64_extend_i32_u(D)*72340172838076673
	aN = (aM ^ -1) & (aM + -72340172838076673) & -9187201950435737472
	if aN == 0 {
		goto o
	}
	t = aN
p:
	aw = 3
	ax = b + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(t)))>>(uint(aw)%32))+j)&i)*12
	F = ax + -12
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	az = ay & aw
	switch az + -1 {
	default:
	case 1, 2:
		goto q
	}
	G = int32(uint32(ay) >> 2)
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aB = aA & 3
	switch aB + -1 {
	default:
	case 1, 2:
		goto s
	}
	aC = int32(uint32(aA) >> 2)
t:
	if G == aC {
		goto u
	}
	J = 0
d:
	if J != 0 {
		goto v
	}
	aO = (t + -1) & t
	if base.B2i32(aO == 0) == 0 {
		t = aO
		goto p
	}
o:
	L = K & -9187201950435737472
	if au == 1 {
		r = E
		goto w
	}
	if L == 0 {
		goto x
	}
	r = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(L)))>>3) + j) & i
w:
	if L&(K<<1) != 0 {
		goto y
	}
	aJ = r
	aK = 1
z:
	aL = av + 8
	E = aJ
	au = aK
	j = (aL + j) & i
	av = aL
	goto n
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = aQ
	l = aR
	goto f
j:
	ah = h
	ai = ag
	z = c
A:
	aj = z + 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ak = (base.I32_rotl(ah, int32(5)) ^ aX) * 656542357
	al = ai + -1
	if al != 0 {
		ah = ak
		ai = al
		z = aj
		goto A
	}
	A = ak
	am = aj
	goto k
x:
	aJ = E
	aK = 0
	goto z
a:
	m.G0 = u + 16
	return
v:
	if O != 3 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = bc ^ 3
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI + -1
	if aI != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(k+4)))
		Fn1868(m, be)
		a = m.M
	}
	Fn1868(m, k)
	a = m.M
	goto a
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = a3
	goto r
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = a4
	goto t
u:
	switch az + -1 {
	default:
	case 1, 2:
		goto B
	}
	H = l1 + 1
C:
	switch aB + -1 {
	default:
	case 1, 2:
		goto D
	}
	I = ax + -11
E:
	if H != I {
		goto F
	}
	J = 1
	goto d
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = a5
	goto C
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	I = a6
	goto E
F:
	a7 = Fn1848(m, H, I, G)
	a = m.M
	J = base.B2i32(a7 == 0)
	goto d
y:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(b+r))))
	if aD < 0 {
		s = r
		aF = aD
		goto G
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)))
	aE = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bf&-9187201950435737472))) >> 3)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aE))))
	s = aE
	aF = a8
G:
	*(*uint8)(unsafe.Add(a, uint32(b+s))) = uint8(D)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a9 - aF&aG
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + aG
	*(*uint8)(unsafe.Add(a, uint32(b+(s+-8)&i+8))) = uint8(D)
	aH = b + (0-s)*12 + -12
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bb
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = bg
	goto a
}
func Fn778(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, b, c, aQ, aR, q, r, s, Z, aa, k, ab, K, aS, ac, L int32
	var aT, ad, i, e, aU, aV, ae, N, aW, t, x, af, aX, aY, g, aZ int32
	var y, a0, z, l, ag, ah, ai, O, a1, aj, a2, P, A, B, ak, al int32
	var C, Q, am, n, R, j, f, a3, a4, an, S, a5, u, D, ao, a6 int32
	var a7, h, a8, E, a9, F, o, ap, aq, ar, T, ba, as, bb, U, bc int32
	var at, V, bd, au, G, d, v, be, av, bf, aw, bg, ax, W, bh, w int32
	var ay, bi, bj, az, bk, aA, aB, bl, aC, aD, H, aE, aF, aG, bm, aH int32
	var p, X, aI, Y, aJ, bn, aK, I, aL, bo, aM, bp, J, aN int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, aO, bC, bD, bE int64
	var bF int64
	aP = m.G0
	b = aP - 1584
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ != 1 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR != 1 {
		goto t
	}
	aN = c
u:
	m.G0 = b + 1584
	return aN + 8
a:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn80(m, 1070412, 43, 1098964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	aN = J
	goto u
t:
	I = Fn1865(m, 780)
	a = m.M
	if I == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	aL = 8
	base.MemoryCopy(m, I+aL, c+aL, int32(772))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + aM
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp + aM
	J = I
	goto c
s:
	q = Fn1865(m, 780)
	a = m.M
	if q == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	r = *(*int32)(unsafe.Add(a, uint32(c)+776))
	if r != 0 {
		goto x
	}
	H = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = H
	aE = 8
	aF = b + aE
	aG = 772
	base.MemoryCopy(m, aF, b+780, aG)
	base.MemoryCopy(m, q+aE, aF, aG)
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		J = q
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+776))
	if X == 0 {
		goto h
	}
	aI = X
y:
	Y = base.I32_ctz(aI)
	Fn344(m, p+8+Y*24)
	a = m.M
	if Y == 31 {
		goto h
	}
	aJ = int32(-2) << (uint(Y) % 32) & X
	if aJ != 0 {
		aI = aJ
		goto y
	}
h:
	if p == -1 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aK
	if aK != 0 {
		goto i
	}
	Fn1867(m, p)
	a = m.M
i:
	J = q
	goto c
x:
	s = base.I32_ctz(r)
	Z = int32(1) << (uint(s) % 32)
	if Z&r == 0 {
		goto g
	}
	aa = c + 8
	k = aa + s*24
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	switch ab {
	default:
	case 1:
		goto z
	case 2:
		goto A
	}
	i = b + 1568
	e = k + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aU&3 + -1 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aV
	bq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bq
j:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	aj = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	if aj == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1580)) = O
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bt
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = a2
k:
	A = b + 780 + s*24
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bv
	if s != 31 {
		goto D
	}
	H = -2147483648
	goto d
z:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = aT + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ad
	if ad != 0 {
		P = L
		goto k
	}
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	ac = aS + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	if ac == 0 {
		goto a
	}
	P = K
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	goto j
e:
	l = Fn1864(m, 16)
	a = m.M
	if l != 0 {
		goto E
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a0
	br = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = br
	goto j
C:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	N = ae ^ 3
	aW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	t = aW
G:
	if 4294967293 < uint32(t) {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if x == t {
		goto I
	}
	af = x
J:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	if x != t {
		t = x
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = ae
	ah = aY
	ai = aX
	goto l
H:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto K
	}
	z = 1
	goto e
I:
	af = t + 1
	goto J
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = Fn1864(m, g)
	a = m.M
	if y == 0 {
		goto F
	}
	if g == 0 {
		z = y
		goto e
	}
	base.MemoryCopy(m, y, aZ, g)
	z = y
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	ag = l | 3
	ah = z
	ai = g
	goto l
D:
	B = Z
	ak = s
L:
	al = int32(-2) << (uint(ak) % 32) & r
	if al == 0 {
		H = B
		goto d
	}
	C = base.I32_ctz(al)
	Q = int32(1) << (uint(C) % 32)
	if Q&r == 0 {
		goto g
	}
	am = C * 24
	n = aa + am
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	switch R {
	default:
	case 1:
		goto M
	case 2:
		goto N
	}
	j = b + 1568
	f = n + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch a3&3 + -1 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a4
	bw = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bw
m:
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	as = ba + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = as
	if as == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1580)) = T
	by = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bz
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	G = bb
n:
	d = b + 780 + am
	if Q&B != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bB
o:
	aD = int32(int64(Q) | int64(B))
	if C != 31 {
		B = aD
		ak = C
		goto L
	}
	H = aD
	goto d
N:
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	au = bd + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	if au == 0 {
		goto a
	}
	G = V
	goto n
M:
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	at = bc + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	if at == 0 {
		goto a
	}
	G = U
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	goto m
f:
	o = Fn1864(m, 16)
	a = m.M
	if o != 0 {
		goto R
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a9
	bx = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bx
	goto m
P:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	S = an ^ 3
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = a5
T:
	if 4294967293 < uint32(u) {
		goto U
	}
	D = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if D == u {
		goto V
	}
	ao = D
W:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ao
	if D != u {
		u = D
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = an
	aq = a7
	ar = a6
	goto p
U:
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h != 0 {
		goto X
	}
	F = 1
	goto f
V:
	ao = u + 1
	goto W
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = Fn1864(m, h)
	a = m.M
	if E == 0 {
		goto S
	}
	if h == 0 {
		F = E
		goto f
	}
	base.MemoryCopy(m, E, a8, h)
	F = E
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	ap = o | 3
	aq = F
	ar = h
	goto p
Q:
	aO = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	bC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	if base.I32_wrap_i64(aO) == -1 {
		goto o
	}
	v = b + 8
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	switch be {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto b
	}
	Fn345(m, b+12)
	a = m.M
q:
	goto o
b:
	goto q
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto b
	}
	Fn347(m, b+12)
	a = m.M
	goto b
Y:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	ax = 3
	if bg&ax != ax {
		goto r
	}
	W = b + 16
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16843009
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = 72340172838076673
	w = bh ^ 3
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ay + -1
	if ay != 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if bi == 0 {
		goto aa
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Fn1867(m, bj)
	a = m.M
aa:
	Fn1867(m, w)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto b
	}
	Fn346(m, b+28)
	a = m.M
	goto q
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aR, b, W, c, F, G, aS, X, d, aT, aU, g, aV, p, aW, Y int32
	var x, e, Z, y, j, aX, aY, aa, H, aZ, s, z, ab, a0, a1, h int32
	var a2, A, a3, B, q, ac, ad, ae, I, a4, af, ag, ah, ai, J, a5 int32
	var aj, k, ak, al, t, am, C, a6, an, a7, u, ao, a8, a9, ap, ba int32
	var aq, ar, bb, bc, as, v, bd, at, be, D, l, au, w, av, f, K int32
	var aw, ax, bf, L, ay, az, bg, aA, bh, N, bi, O, bj, P, aB, bk int32
	var E, bl, n, Q, aC, bm, aD, R, bn, bo, bp, bq, br, aE, bs, aF int32
	var bt, i, aG, aH, bu, S, aI, aJ, bv, aK, bw, T, bx, U, by, V int32
	var aL, r, o, aM, bz, bA, aN, aO, bB, bC, aP, aQ int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	aR = m.G0
	b = aR - 48
	m.G0 = b
	W = int32(uint32(l2) >> (uint(l3) % 32))
	c = l1 + W&31*24
	F = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	G = int32(1) << (uint(W) % 32)
	if F&G == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aS {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	i = c + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aH = aG & 3
	switch aH + -1 {
	default:
	case 1, 2:
		goto o
	}
	S = int32(uint32(aG) >> 2)
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aJ = aI & 3
	switch aJ + -1 {
	default:
	case 1, 2:
		goto q
	}
	aK = int32(uint32(aI) >> 2)
r:
	if S == aK {
		goto s
	}
	V = 0
d:
	if V != 0 {
		goto t
	}
	aL = l3 + 5
	if uint32(aL) < 32 {
		goto u
	}
	r = Fn1865(m, 32)
	a = m.M
	if r == 0 {
		goto v
	}
	bP = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bS
	o = Fn1865(m, 24)
	a = m.M
	if o == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l2
	aM = 2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	aN = o
	aO = 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bB)
a:
	m.G0 = b + 48
	return
w:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1632(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b4
	goto a
z:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn34(m, 4, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = int32(int64(F) | int64(G))
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b0
	goto a
n:
	bt = Fn778(m, c+4)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	Fn779(m, l0, bt, l2, l3+5, b+32)
	a = m.M
	goto a
m:
	X = c + 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT != 1 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU != 1 {
		goto E
	}
	l = d
F:
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w == 0 {
		goto G
	}
	av = w << 4
	f = au
H:
	K = b + 32
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ax = aw & 3
	switch ax + -1 {
	default:
	case 1, 2:
		goto I
	}
	L = int32(uint32(aw) >> 2)
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	az = ay & 3
	switch az + -1 {
	default:
	case 1, 2:
		goto K
	}
	aA = int32(uint32(ay) >> 2)
L:
	if L == aA {
		goto M
	}
	P = 0
e:
	if P != 0 {
		goto y
	}
	aB = av + -16
	if aB != 0 {
		av = aB
		f = f + 16
		goto H
	}
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if w != bk {
		aE = au
		goto f
	}
	E = l + 8
	bl = m.G0
	n = bl - 16
	m.G0 = n
	Q = 4
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aD = aC << 1
	if uint32(Q) < uint32(aD) {
		goto N
	}
	R = Q
O:
	Fn433(m, n+Q, aC, bm, R, 4, 16)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bn != 1 {
		goto P
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, bo, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(X))) = D
	l = D
	goto F
E:
	v = Fn1865(m, 24)
	a = m.M
	if v == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	bH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bI
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	at = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + at
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = be + at
	D = v
	goto b
D:
	g = Fn1865(m, 24)
	a = m.M
	if g == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p == 0 {
		J = 4
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = p << 4
	x = Fn1865(m, Y)
	a = m.M
	if x == 0 {
		goto B
	}
	e = aW
	Z = p
	y = 0
Q:
	if p<<4 == y {
		J = x
		goto g
	}
	j = b + 32
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aX&3 + -1 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aY
	bD = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bD
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	af = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	if af == 0 {
		goto A
	}
	ag = x + y
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(ag))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = bG
	ah = 16
	ai = Z + -1
	if ai != 0 {
		e = e + ah
		Z = ai
		y = y + ah
		goto Q
	}
	J = x
g:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		D = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al == 0 {
		goto T
	}
	t = ak + 12
	am = al
U:
	C = t + -12
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	an = 3
	if a6&an != an {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16843009
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = 72340172838076673
	u = a7 ^ 3
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao + -1
	if ao != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 == 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Fn1867(m, a9)
	a = m.M
V:
	Fn1867(m, u)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto W
	}
	Fn346(m, t)
	a = m.M
W:
	ar = am + -1
	if ar != 0 {
		t = t + 16
		am = ar
		goto U
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bb == 0 {
		goto X
	}
	Fn1867(m, ak)
	a = m.M
X:
	if k == -1 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = as
	if as != 0 {
		goto j
	}
	Fn1867(m, k)
	a = m.M
j:
	D = g
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	goto h
c:
	q = Fn1864(m, 16)
	a = m.M
	if q != 0 {
		goto Y
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	bE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bE
	goto h
S:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	H = aa ^ 3
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = aZ
aa:
	if 4294967293 < uint32(s) {
		goto ab
	}
	z = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if z == s {
		goto ac
	}
	ab = z
ad:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ab
	if z != s {
		s = z
		goto aa
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = aa
	ad = a1
	ae = a0
	goto k
ab:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto ae
	}
	B = 1
	goto c
ac:
	ab = s + 1
	goto ad
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = Fn1864(m, h)
	a = m.M
	if A == 0 {
		goto Z
	}
	if h == 0 {
		B = A
		goto c
	}
	base.MemoryCopy(m, A, a2, h)
	B = A
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	ac = q | 3
	ad = B
	ae = h
	goto k
I:
	bf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = bf
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = bg
	goto L
M:
	switch ax + -1 {
	default:
	case 1, 2:
		goto af
	}
	N = b + 33
ag:
	switch az + -1 {
	default:
	case 1, 2:
		goto ah
	}
	O = f + 1
ai:
	if N != O {
		goto aj
	}
	P = 1
	goto e
af:
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = bh
	goto ag
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = bi
	goto ai
aj:
	bj = Fn1848(m, N, O, L)
	a = m.M
	P = base.B2i32(bj == 0)
	goto e
f:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w + 1
	aF = aE + w<<4
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bM
	goto a
ak:
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aE = br
	goto f
N:
	R = aD
	goto O
P:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bq
	m.G0 = n + 16
	goto ak
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = int32(int64(F) | int64(G))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+12))
	bU = *(*int64)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	aP = b + 12
	bX = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	goto a
o:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = bu
	goto p
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aK = bv
	goto r
s:
	switch aH + -1 {
	default:
	case 1, 2:
		goto al
	}
	T = c + 9
am:
	switch aJ + -1 {
	default:
	case 1, 2:
		goto an
	}
	U = l4 + 1
ao:
	if T != U {
		goto ap
	}
	V = 1
	goto d
al:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = bw
	goto am
an:
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	U = bx
	goto ao
ap:
	by = Fn1848(m, T, U, S)
	a = m.M
	V = base.B2i32(by == 0)
	goto d
u:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = Fn801(m, i, bz, l4, l2, aL)
	a = m.M
	aN = bA
	aO = 2
	goto x
}
func Fn780(m *base.Module, l0 int32) int32 {
	a := m.M
	var aT, b, c, aU, aV, q, r, s, ab, ac, k, ad, L, aW, ae, N int32
	var aX, af, i, e, aY, aZ, ag, O, a0, t, x, ah, a1, a2, g, a3 int32
	var y, a4, z, l, ai, aj, ak, P, al, a5, am, a6, Q, A, B, an int32
	var ao, C, R, ap, n, S, j, f, a7, a8, aq, T, a9, u, D, ar int32
	var ba, bb, h, bc, E, bd, F, o, as, at, au, U, av, be, aw, bf int32
	var V, bg, ax, W, bh, ay, G, d, v, bi, H, bj, az, bk, aA, bl int32
	var aB, X, bm, w, aC, bn, bo, aD, Y, bp, aE, aF, bq, aG, aH, I int32
	var aI, aJ, aK, br, aL, p, Z, aM, aa, aN, bs, aO, J, aP, bt, aQ int32
	var bu, K, aR int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, aS, bH, bI, bJ int64
	var bK int64
	aT = m.G0
	b = aT - 1584
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU != 1 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aV != 1 {
		goto s
	}
	aR = c
t:
	m.G0 = b + 1584
	return aR + 8
a:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn80(m, 1070412, 43, 1098964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	aR = K
	goto t
s:
	J = Fn1865(m, 780)
	a = m.M
	if J == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 4294967297
	aP = 8
	base.MemoryCopy(m, J+aP, c+aP, int32(772))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + aQ
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu + aQ
	K = J
	goto c
r:
	q = Fn1865(m, 780)
	a = m.M
	if q == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	r = *(*int32)(unsafe.Add(a, uint32(c)+776))
	if r != 0 {
		goto w
	}
	I = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = I
	aI = 8
	aJ = b + aI
	aK = 772
	base.MemoryCopy(m, aJ, b+780, aK)
	base.MemoryCopy(m, q+aI, aJ, aK)
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		K = q
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+776))
	if Z == 0 {
		goto h
	}
	aM = Z
x:
	aa = base.I32_ctz(aM)
	Fn348(m, p+8+aa*24)
	a = m.M
	if aa == 31 {
		goto h
	}
	aN = int32(-2) << (uint(aa) % 32) & Z
	if aN != 0 {
		aM = aN
		goto x
	}
h:
	if p == -1 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aO
	if aO != 0 {
		goto i
	}
	Fn1867(m, p)
	a = m.M
i:
	K = q
	goto c
w:
	s = base.I32_ctz(r)
	ab = int32(1) << (uint(s) % 32)
	if ab&r == 0 {
		goto g
	}
	ac = c + 8
	k = ac + s*24
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	switch ad {
	default:
	case 1:
		goto y
	case 2:
		goto z
	}
	i = b + 1568
	e = k + 8
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aY&3 + -1 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	bv = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bv
j:
	P = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if P&7 != 0 {
		goto C
	}
	al = P + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am == 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1580)) = P
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = by
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = a6
k:
	A = b + 780 + s*24
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bA
	if s != 31 {
		goto D
	}
	I = -2147483648
	goto d
y:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	af = aX + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = af
	if af != 0 {
		Q = N
		goto k
	}
	goto a
z:
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	ae = aW + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ae
	if ae == 0 {
		goto a
	}
	Q = L
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	goto j
e:
	l = Fn1864(m, 16)
	a = m.M
	if l != 0 {
		goto E
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a4
	bw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bw
	goto j
B:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	O = ag ^ 3
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = a0
G:
	if 4294967293 < uint32(t) {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if x == t {
		goto I
	}
	ah = x
J:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ah
	if x != t {
		t = x
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = ag
	aj = a2
	ak = a1
	goto l
H:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto K
	}
	z = 1
	goto e
I:
	ah = t + 1
	goto J
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = Fn1864(m, g)
	a = m.M
	if y == 0 {
		goto F
	}
	if g == 0 {
		z = y
		goto e
	}
	base.MemoryCopy(m, y, a3, g)
	z = y
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	ai = l | 3
	aj = z
	ak = g
	goto l
D:
	B = ab
	an = s
L:
	ao = int32(-2) << (uint(an) % 32) & r
	if ao == 0 {
		I = B
		goto d
	}
	C = base.I32_ctz(ao)
	R = int32(1) << (uint(C) % 32)
	if R&r == 0 {
		goto g
	}
	ap = C * 24
	n = ac + ap
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	switch S {
	default:
	case 1:
		goto M
	case 2:
		goto N
	}
	j = b + 1568
	f = n + 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch a7&3 + -1 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a8
	bB = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bB
m:
	U = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if U&7 != 0 {
		goto Q
	}
	av = U + -8
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = be + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw == 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+1580)) = U
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bE
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	G = bf
n:
	d = b + 780 + ap
	if R&B != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bG
o:
	aH = int32(int64(R) | int64(B))
	if C != 31 {
		B = aH
		an = C
		goto L
	}
	I = aH
	goto d
N:
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	ay = bh + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ay
	if ay == 0 {
		goto a
	}
	G = W
	goto n
M:
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	ax = bg + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = ax
	if ax == 0 {
		goto a
	}
	G = V
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	goto m
f:
	o = Fn1864(m, 16)
	a = m.M
	if o != 0 {
		goto S
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bd
	bC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bC
	goto m
P:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	T = aq ^ 3
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = a9
U:
	if 4294967293 < uint32(u) {
		goto V
	}
	D = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if D == u {
		goto W
	}
	ar = D
X:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ar
	if D != u {
		u = D
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = aq
	at = bb
	au = ba
	goto p
V:
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h != 0 {
		goto Y
	}
	F = 1
	goto f
W:
	ar = u + 1
	goto X
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = Fn1864(m, h)
	a = m.M
	if E == 0 {
		goto T
	}
	if h == 0 {
		F = E
		goto f
	}
	base.MemoryCopy(m, E, bc, h)
	F = E
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	as = o | 3
	at = F
	au = h
	goto p
R:
	aS = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	bH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	if base.I32_wrap_i64(aS) == -1 {
		goto o
	}
	v = b + 8
	bi = m.G0
	H = bi - 16
	m.G0 = H
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	switch bj {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto b
	}
	Fn349(m, b+12)
	a = m.M
b:
	m.G0 = H + 16
	goto o
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto b
	}
	Fn350(m, b+12)
	a = m.M
	goto b
Z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	aB = 3
	if bl&aB != aB {
		goto q
	}
	X = b + 16
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 16843009
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = 72340172838076673
	w = bm ^ 3
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aC + -1
	if aC != 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if bn == 0 {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Fn1867(m, bo)
	a = m.M
ab:
	Fn1867(m, w)
	a = m.M
q:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aD&7 != 0 {
		goto b
	}
	Y = aD + -8
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	aE = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Y
	if aE != 0 {
		goto b
	}
	Fn244(m, H+12)
	a = m.M
	goto b
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aS, b, X, c, F, G, aT, Y, d, aU, aV, g, aW, q, aX, Z int32
	var x, e, aa, y, k, aY, aZ, ab, H, a0, t, z, ac, a1, a2, h int32
	var a3, A, a4, B, r, ad, ae, af, I, ag, a5, ah, ai, aj, ak, J int32
	var a6, al, a7, C, i, am, a8, l, an, a9, ao, ba, u, ap, bb, bc int32
	var aq, K, bd, ar, as, be, bf, bg, at, v, bh, au, bi, D, n, av int32
	var w, aw, f, L, ax, ay, bj, N, az, aA, bk, aB, bl, O, bm, P int32
	var bn, Q, aC, bo, E, bp, o, R, aD, bq, aE, S, br, bs, bt, bu int32
	var bv, aF, bw, aG, bx, j, aH, aI, by, T, aJ, aK, bz, aL, bA, U int32
	var bB, V, bC, W, aM, s, p, aN, bD, bE, aO, aP, bF, bG, aQ, aR int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	aS = m.G0
	b = aS - 48
	m.G0 = b
	X = int32(uint32(l2) >> (uint(l3) % 32))
	c = l1 + X&31*24
	F = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	G = int32(1) << (uint(X) % 32)
	if F&G == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aT {
	default:
	case 1:
		goto n
	case 2:
		goto o
	}
	j = c + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aI = aH & 3
	switch aI + -1 {
	default:
	case 1, 2:
		goto p
	}
	T = int32(uint32(aH) >> 2)
q:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aK = aJ & 3
	switch aK + -1 {
	default:
	case 1, 2:
		goto r
	}
	aL = int32(uint32(aJ) >> 2)
s:
	if T == aL {
		goto t
	}
	W = 0
d:
	if W != 0 {
		goto u
	}
	aM = l3 + 5
	if uint32(aM) < 32 {
		goto v
	}
	s = Fn1865(m, 32)
	a = m.M
	if s == 0 {
		goto w
	}
	bT = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bW
	p = Fn1865(m, 24)
	a = m.M
	if p == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l2
	aN = 2
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	aO = p
	aP = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bF)
a:
	m.G0 = b + 48
	return
x:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1632(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b8
	goto a
A:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn34(m, 4, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = int32(int64(F) | int64(G))
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b4
	goto a
o:
	bx = Fn780(m, c+4)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	Fn781(m, l0, bx, l2, l3+5, b+32)
	a = m.M
	goto a
n:
	Y = c + 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 1 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV != 1 {
		goto F
	}
	n = d
G:
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if w == 0 {
		goto H
	}
	aw = w << 4
	f = av
I:
	L = b + 32
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ay = ax & 3
	switch ay + -1 {
	default:
	case 1, 2:
		goto J
	}
	N = int32(uint32(ax) >> 2)
K:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aA = az & 3
	switch aA + -1 {
	default:
	case 1, 2:
		goto L
	}
	aB = int32(uint32(az) >> 2)
M:
	if N == aB {
		goto N
	}
	Q = 0
e:
	if Q != 0 {
		goto z
	}
	aC = aw + -16
	if aC != 0 {
		aw = aC
		f = f + 16
		goto I
	}
H:
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if w != bo {
		aF = av
		goto f
	}
	E = n + 8
	bp = m.G0
	o = bp - 16
	m.G0 = o
	R = 4
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aE = aD << 1
	if uint32(R) < uint32(aE) {
		goto O
	}
	S = R
P:
	Fn433(m, o+R, aD, bq, S, 4, 16)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if br != 1 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, bs, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = D
	n = D
	goto G
F:
	v = Fn1865(m, 24)
	a = m.M
	if v == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	bL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bM
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	au = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + au
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi + au
	D = v
	goto b
E:
	g = Fn1865(m, 24)
	a = m.M
	if g == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q == 0 {
		J = 4
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = q << 4
	x = Fn1865(m, Z)
	a = m.M
	if x == 0 {
		goto C
	}
	e = aX
	aa = q
	y = 0
R:
	if q<<4 == y {
		J = x
		goto g
	}
	k = b + 32
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aY&3 + -1 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aZ
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bH
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I&7 != 0 {
		goto U
	}
	ag = I + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah == 0 {
		goto B
	}
U:
	ai = 16
	aj = x + y
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = bK
	ak = aa + -1
	if ak != 0 {
		e = e + ai
		aa = ak
		y = y + ai
		goto R
	}
	J = x
g:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	al = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		D = g
		goto b
	}
	a7 = m.G0
	C = a7 - 16
	m.G0 = C
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if am == 0 {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = a8
	an = am
W:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ao = 3
	if a9&ao != ao {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16843009
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = 72340172838076673
	u = ba ^ 3
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ap + -1
	if ap != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if bb == 0 {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Fn1867(m, bc)
	a = m.M
X:
	Fn1867(m, u)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aq&7 != 0 {
		goto j
	}
	K = aq + -8
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	ar = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = K
	if ar != 0 {
		goto j
	}
	Fn244(m, C+12)
	a = m.M
j:
	as = an + -1
	if as != 0 {
		l = l + 16
		an = as
		goto W
	}
V:
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if be == 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn1867(m, bf)
	a = m.M
Y:
	if i == -1 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	if at != 0 {
		goto k
	}
	Fn1867(m, i)
	a = m.M
k:
	m.G0 = C + 16
	D = g
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	goto h
c:
	r = Fn1864(m, 16)
	a = m.M
	if r != 0 {
		goto Z
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a4
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bI
	goto h
T:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	H = ab ^ 3
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	t = a0
ab:
	if 4294967293 < uint32(t) {
		goto ac
	}
	z = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if z == t {
		goto ad
	}
	ac = z
ae:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	if z != t {
		t = z
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = ab
	ae = a2
	af = a1
	goto l
ac:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto af
	}
	B = 1
	goto c
ad:
	ac = t + 1
	goto ae
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = Fn1864(m, h)
	a = m.M
	if A == 0 {
		goto aa
	}
	if h == 0 {
		B = A
		goto c
	}
	base.MemoryCopy(m, A, a3, h)
	B = A
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	ad = r | 3
	ae = B
	af = h
	goto l
J:
	bj = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = bj
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = bk
	goto M
N:
	switch ay + -1 {
	default:
	case 1, 2:
		goto ag
	}
	O = b + 33
ah:
	switch aA + -1 {
	default:
	case 1, 2:
		goto ai
	}
	P = f + 1
aj:
	if O != P {
		goto ak
	}
	Q = 1
	goto e
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = bl
	goto ah
ai:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = bm
	goto aj
ak:
	bn = Fn1848(m, O, P, N)
	a = m.M
	Q = base.B2i32(bn == 0)
	goto e
f:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w + 1
	aG = aF + w<<4
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bQ
	goto a
al:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aF = bv
	goto f
O:
	S = aE
	goto P
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = S
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bu
	m.G0 = o + 16
	goto al
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = int32(int64(F) | int64(G))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	aQ = b + 12
	b1 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	goto a
p:
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = by
	goto q
r:
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aL = bz
	goto s
t:
	switch aI + -1 {
	default:
	case 1, 2:
		goto am
	}
	U = c + 9
an:
	switch aK + -1 {
	default:
	case 1, 2:
		goto ao
	}
	V = l4 + 1
ap:
	if U != V {
		goto aq
	}
	W = 1
	goto d
am:
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = bA
	goto an
ao:
	bB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	V = bB
	goto ap
aq:
	bC = Fn1848(m, U, V, T)
	a = m.M
	W = base.B2i32(bC == 0)
	goto d
v:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = Fn802(m, j, bD, l4, l2, aM)
	a = m.M
	aO = bE
	aP = 2
	goto y
}
func Fn782(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, aE, b, c, aF, aG, i, j, k, Q, R, e, S, w, aH, T int32
	var x, aI, U, y, z, V, aJ, W, X, aK, Y, aL, p, Z, aM, aa int32
	var aN, ab, ac, A, B, q, r, ad, C, D, ae, s, E, af, f, F int32
	var G, H, ag, aO, ah, ai, aP, aj, aQ, I, aR, ak, J, aS, al, t int32
	var l, n, d, o, aT, g, aU, am, aV, an, ao, K, aW, ap, aq, L int32
	var aX, ar, as, aY, at, au, u, av, aw, ax, aZ, ay, h, N, az, O int32
	var aA, a0, aB, v, aC int32
	var a1, aD int64
	P = 0
	aE = m.G0
	b = aE - 1040
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF != 1 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG != 1 {
		goto n
	}
	aC = c
o:
	m.G0 = b + 1040
	return aC + 8
a:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn80(m, 1070412, 43, 1098964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	aC = v
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = u
	av = 8
	aw = b + av
	ax = 516
	base.MemoryCopy(m, aw, b+524, ax)
	base.MemoryCopy(m, i+av, aw, ax)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		v = i
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+520))
	if N == 0 {
		goto f
	}
	az = N
p:
	O = base.I32_ctz(az)
	Fn351(m, h+8+O<<4)
	a = m.M
	if O == 31 {
		goto f
	}
	aA = int32(-2) << (uint(O) % 32) & N
	if aA != 0 {
		az = aA
		goto p
	}
f:
	if h == -1 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	if aB != 0 {
		goto g
	}
	Fn1867(m, h)
	a = m.M
g:
	v = i
	goto d
h:
	q = b + 524 + k<<4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if k != 31 {
		goto q
	}
	u = -2147483648
	goto c
i:
	ac = ab
	A = P
	B = P
	goto h
r:
	Fn1632(m, 524, 4)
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
n:
	p = Fn1865(m, 524)
	a = m.M
	if p == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	Z = 8
	base.MemoryCopy(m, p+Z, c+Z, int32(516))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + aa
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN + aa
	v = p
	goto d
m:
	i = Fn1865(m, 524)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	j = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if j == 0 {
		u = 0
		goto c
	}
	k = base.I32_ctz(j)
	Q = int32(1) << (uint(k) % 32)
	if Q&j == 0 {
		goto e
	}
	R = c + 8
	e = R + k<<4
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	switch S {
	default:
	case 1:
		goto t
	case 2:
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z&7 != 0 {
		goto v
	}
	V = z + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W == 0 {
		goto a
	}
v:
	if y&7 != 0 {
		goto w
	}
	X = y + -8
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aK + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y == 0 {
		goto a
	}
w:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = aL
	A = y
	B = z
	goto h
t:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	U = aI + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	if U != 0 {
		ab = x
		goto i
	}
	goto a
u:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	T = aH + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	if T == 0 {
		goto a
	}
	ab = w
	goto i
q:
	r = Q
	ad = k
	C = A
	D = B
x:
	ae = int32(-2) << (uint(ad) % 32) & j
	if ae == 0 {
		u = r
		goto c
	}
	s = base.I32_ctz(ae)
	E = int32(1) << (uint(s) % 32)
	if E&j == 0 {
		goto e
	}
	af = s << 4
	f = R + af
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	switch F {
	default:
	case 1:
		goto y
	case 2:
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H&7 != 0 {
		goto A
	}
	ag = H + -8
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aO + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah == 0 {
		goto a
	}
A:
	if G&7 != 0 {
		goto B
	}
	ai = G + -8
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aP + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj == 0 {
		goto a
	}
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = aQ
	l = G
	n = H
j:
	d = b + 524 + af
	if E&r != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = F
k:
	au = int32(int64(E) | int64(r))
	if s != 31 {
		r = au
		ad = s
		C = l
		D = n
		goto x
	}
	u = au
	goto c
z:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	al = aS + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	if al == 0 {
		goto a
	}
	t = J
	l = C
	n = D
	goto j
y:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = aR + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	if ak == 0 {
		goto a
	}
	t = I
	l = C
	n = D
	goto j
C:
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	aD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	if base.I32_wrap_i64(aD) == -1 {
		goto k
	}
	o = b + 8
	aT = m.G0
	g = aT - 16
	m.G0 = g
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	switch aU {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	an = aV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto b
	}
	Fn352(m, b+12)
	a = m.M
b:
	m.G0 = g + 16
	goto k
E:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	at = aY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto b
	}
	Fn353(m, b+12)
	a = m.M
	goto b
D:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ao&7 != 0 {
		goto l
	}
	K = ao + -8
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	ap = aW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	if ap != 0 {
		goto l
	}
	Fn244(m, g+12)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aq&7 != 0 {
		goto b
	}
	L = aq + -8
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = aX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	if ar != 0 {
		goto b
	}
	Fn244(m, g+8)
	a = m.M
	goto b
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, as, b, N, O, P, n, g, d, Q, R, o, h, c, p, S int32
	var at, au, q, r, s, T, i, U, V, av, aw, ax, t, u, v, W int32
	var X, ay, f, az, Y, w, Z, aa, aA, aB, x, y, z, ab, ac, ad int32
	var aC, A, ae, B, C, af, aD, aE, aF, D, E, F, ag, ah, aG, j int32
	var ai, e, aj, aH, aI, ak, G, aJ, al, aK, aL, H, I, J, am, an int32
	var aM, k, ao, ap, K, aN, aq, ar, l int32
	L = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l2)+768))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+772))
	if N == O {
		aq = L
		ar = L
	} else {
		P = 12
		n = O * P
		g = N * P
		d = l2 + g
		if 5 < uint32(l1) {
			B = 0
			C = *(*int32)(unsafe.Add(a, uint32(d)))
			switch C - base.B2i32(C != B) {
			default:
				if C&1 != 0 {
					D = *(*int32)(unsafe.Add(a, uint32(d)+4))
					E = *(*int32)(unsafe.Add(a, uint32(D)+264))
					F = 2
					ag = *(*int32)(unsafe.Add(a, uint32(D)+268))
					if ag == E {
						ah = 1092152
					} else {
						ah = D + E<<(uint(F)%32) + ag<<(uint(F)%32) + (E^-1)<<(uint(F)%32) + 8
					}
					aG = *(*int32)(unsafe.Add(a, uint32(ah)))
					j = aG
				} else {
					aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
					j = aF
				}
			case 1:
				af = *(*int32)(unsafe.Add(a, uint32(d)+4))
				aD = *(*int32)(unsafe.Add(a, uint32(af)+268))
				aE = *(*int32)(unsafe.Add(a, uint32(af)+264))
				j = aD - aE
			case 2:
				j = B
			}
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
			if g+12 == n {
				K = B
			} else {
				ai = 0
				e = d + 16
				aj = n - g + -12
				for {
					if ai != 0 {
					} else {
						aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
						aI = Fn816(m, l1, aH)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
					}
					ak = 0
					G = *(*int32)(unsafe.Add(a, uint32(e+-4)))
					switch G - base.B2i32(G != ak) {
					default:
						if G&1 != 0 {
							H = *(*int32)(unsafe.Add(a, uint32(e)))
							I = *(*int32)(unsafe.Add(a, uint32(H)+264))
							J = 2
							am = *(*int32)(unsafe.Add(a, uint32(H)+268))
							if am == I {
								an = 1092152
							} else {
								an = H + I<<(uint(J)%32) + am<<(uint(J)%32) + (I^-1)<<(uint(J)%32) + 8
							}
							aM = *(*int32)(unsafe.Add(a, uint32(an)))
							k = aM
						} else {
							aJ = *(*int32)(unsafe.Add(a, uint32(e)))
							k = aJ
						}
					case 1:
						al = *(*int32)(unsafe.Add(a, uint32(e)))
						aK = *(*int32)(unsafe.Add(a, uint32(al)+268))
						aL = *(*int32)(unsafe.Add(a, uint32(al)+264))
						k = aK - aL
					case 2:
						k = ak
					}
					Fn817(m, b+8, 1, l1, k)
					a = m.M
					ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
					ap = aj + -12
					if ap != 0 {
						ai = ao
						e = e + 12
						aj = ap
						continue
					}
					break
					break
				}
				K = ao
			}
		} else {
			Q = 1
			R = 0
			o = R
			h = R
			c = d + 4
			p = Q
			S = n - g
			for {
				if p&1 != 0 {
					r = o
					s = h
				} else {
					if h != 0 {
						r = o
						s = h
					} else {
						at = *(*int32)(unsafe.Add(a, uint32(b)+12))
						au = Fn816(m, l1, at)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
						q = 1
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
						r = q
						s = q
					}
				}
				T = 0
				i = *(*int32)(unsafe.Add(a, uint32(c+-4)))
				U = i - base.B2i32(i != T)
				switch U {
				default:
					if i&1 != 0 {
						t = *(*int32)(unsafe.Add(a, uint32(c)))
						u = *(*int32)(unsafe.Add(a, uint32(t)+264))
						v = 2
						W = *(*int32)(unsafe.Add(a, uint32(t)+268))
						if W == u {
							X = 1092152
						} else {
							X = t + u<<(uint(v)%32) + W<<(uint(v)%32) + (u^-1)<<(uint(v)%32) + 8
						}
						ay = *(*int32)(unsafe.Add(a, uint32(X)))
						f = ay
					} else {
						ax = *(*int32)(unsafe.Add(a, uint32(c)))
						f = ax
					}
				case 1:
					V = *(*int32)(unsafe.Add(a, uint32(c)))
					av = *(*int32)(unsafe.Add(a, uint32(V)+268))
					aw = *(*int32)(unsafe.Add(a, uint32(V)+264))
					f = av - aw
				case 2:
					f = T
				}
				if s&1 != 0 {
					Fn817(m, b+8, 1, l1, f)
					a = m.M
					Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
					w = Y
					Z = Y
				} else {
					az = *(*int32)(unsafe.Add(a, uint32(b)+12))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + f
					w = r
					Z = 0
				}
				switch U {
				default:
					if i != 1 {
						ad = c
					} else {
						x = *(*int32)(unsafe.Add(a, uint32(c)))
						y = *(*int32)(unsafe.Add(a, uint32(x)+264))
						z = 2
						ab = *(*int32)(unsafe.Add(a, uint32(x)+268))
						if ab == y {
							ac = 1092152
						} else {
							ac = x + y<<(uint(z)%32) + ab<<(uint(z)%32) + (y^-1)<<(uint(z)%32) + 8
						}
						ad = ac
					}
					aC = *(*int32)(unsafe.Add(a, uint32(ad)))
					A = aC
				case 1:
					aa = *(*int32)(unsafe.Add(a, uint32(c)))
					aA = *(*int32)(unsafe.Add(a, uint32(aa)+268))
					aB = *(*int32)(unsafe.Add(a, uint32(aa)+264))
					A = aA - aB
				case 2:
					A = 0
				}
				ae = S + -12
				if ae != 0 {
					o = w
					h = Z
					c = c + 12
					p = p & base.B2i32(Q<<(uint(l1*6)%32) == A)
					S = ae
					continue
				}
				break
				break
			}
			K = w
		}
		aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aq = K
		ar = aN
	}
	l = Fn1865(m, 784)
	a = m.M
	if l != 0 {
		*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
		base.MemoryCopy(m, l+8, l2, int32(776))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
		*(*int32)(unsafe.Add(a, uint32(l0))) = aq
		m.G0 = b + 16
		return
	}
	Fn1632(m, 784, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, b, k, X, c, aX, aY, s, i, Y, d, e, Z, aa, C, D int32
	var E, F, ab, ac, ad, t, G, aZ, ae, a0, af, H, j, a1, a2, u int32
	var I, ag, l, a3, v, a4, ah, ai, J, a5, n, aj, a6, a7, ak, al int32
	var K, L, N, am, an, O, ao, ap, P, aq, ar, as, at, a8, au, Q int32
	var a9, av, aw, ba, ax, bb, ay, bc, bd, az, R, be, aA, o, bf, bg int32
	var aB, bh, w, bi, f, bj, bk, x, bl, g, S, T, aC, aD, y, aE int32
	var bm, aF, aG, bn, aH, aI, aJ, U, bo, p, aK, bp, bq, br, h int32
	var bs, bt, z, V, q, aL, aM, A, r, aN, aO, aP, aQ, aR, bu, bv int64
	var W, bw, aS, aT, B, aU, aV int64
	aW = m.G0
	b = aW - 64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2147483647 <= uint32(X) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X + 1
	Fn735(m, b+8, k+16)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aY + -1
	if c != 0 {
		goto h
	}
	aC = 0
	aD = 2
i:
	y = b + 8
	aE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto j
	}
	Fn285(m, b+40)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(y)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto k
	}
	Fn250(m, b+44)
	a = m.M
k:
	Fn361(m, y)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+44)))
	if aI == 0 {
		goto a
	}
	aJ = 3
	if aI&aJ != aJ {
		goto a
	}
	U = b + 52
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16843009
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = 72340172838076673
	p = bo ^ 3
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aK + -1
	if aK != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	Fn1867(m, bq)
	a = m.M
l:
	Fn1867(m, p)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 64
	return
m:
	br = m.G0
	h = br - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	aV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aV | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aV | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1089400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1868(m, i)
	a = m.M
	aC = S
	aD = T
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	bl = m.G0
	g = bl - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	aU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aU | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aU | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1089448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = m.G0
	x = bk - 16
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(x+15)
	Fn92(m, 1050220, x, 1089384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = c << 2
	i = Fn1865(m, s)
	a = m.M
	if i == 0 {
		goto o
	}
	Y = c & 7
	if uint32(c) < 8 {
		D = 0
		goto p
	}
	d = i
	e = 0
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d+28))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = e + 5
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e + Z
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e + 3
	aa = 8
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = e + 1
	C = e + aa
	if C != c&268435448 {
		d = d + 32
		e = C
		goto q
	}
	if Y == 0 {
		goto r
	}
	D = C
p:
	E = i + D<<2
	F = D
	ab = Y
s:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	ac = ab + -1
	if ac != 0 {
		E = E + 4
		F = F + 1
		ab = ac
		goto s
	}
r:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = c
	t = s + i + -4
	z = bs
	V = base.I64_extend_i32_u(c)
t:
	q = z * bt
	aL = q + z
	aM = z + 1
	if aM == 0 {
		goto u
	}
	A = aM
v:
	r = 32
	aN = base.I64_rotl(q*(q+1), r)
	aO = base.I64_rotl(aL+aN*aN, r)
	aP = base.I64_rotl(q+aO*aO, r)
	aQ = aL + aP*aP
	aR = base.I64_rotl(aQ, r)
	bu = base.I64_rem_u_s(int64(uint64(q+aR*aR)>>(uint(r)%64))^aQ, V)
	G = base.I32_wrap_i64(bu)
	if uint32(c) <= uint32(G) {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = i + G<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ
	af = ad + -1
	if af != 0 {
		ad = af
		t = t + -4
		z = A
		V = V + -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	H = 0
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a1 == 0 {
		goto x
	}
	a2 = m.G0
	u = a2 - 16
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(u+15)
	Fn92(m, 1050220, u, 1089432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn34(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = -1
	goto v
y:
	bi = m.G0
	f = bi - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095548
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bh = m.G0
	w = bh - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(w+15)
	Fn92(m, 1050220, w, 1089416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = aA
	T = 2
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(i+H)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	ag = 16
	l = j + ag
	a3 = m.G0
	v = a3 - ag
	m.G0 = v
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	if a4 == 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	if ah == 0 {
		goto c
	}
	ai = 3
	if ah&ai != ai {
		goto c
	}
	J = j + 48
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 16843009
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = 72340172838076673
	n = a5 ^ 3
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aj + -1
	if aj != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a6 == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn1867(m, a7)
	a = m.M
A:
	Fn1867(m, n)
	a = m.M
c:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if al == ak {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	bv = *(*int64)(unsafe.Add(a, uint32(K)))
	L = K
	N = K + 8
	am = al
	W = (bv ^ -1) & -9187201950435737472
B:
	if W != 0 {
		P = L
		aq = N
		B = W
		goto C
	}
	an = L
	O = N
D:
	ao = O + 8
	ap = an + -160
	bw = *(*int64)(unsafe.Add(a, uint32(O)))
	aS = -9187201950435737472
	aT = bw & aS
	if aT == aS {
		an = ap
		O = ao
		goto D
	}
	P = ap
	aq = ao
	B = aT ^ -9187201950435737472
C:
	ar = 0
	as = P + (ar-int32(uint32(base.I32_wrap_i64(base.I64_ctz(B)))>>3))*20
	at = as + -8
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 == ar {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(as+-4)))
	if au&7 != 0 {
		goto d
	}
	Q = au + -8
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	av = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = av
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	if av != 0 {
		goto d
	}
	Fn244(m, v+12)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	aw = am + -1
	if aw != 0 {
		L = P
		N = aq
		am = aw
		W = (B + -1) & B
		goto B
	}
f:
	m.G0 = v + 16
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ba + 1
	if uint32(c) <= uint32(I) {
		goto m
	}
	ax = aX + I<<3
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	m.T0[bd].(func(*base.Module, int32, int32, int32))(m, b, bb+(bc+-1)&-8+8, l1)
	a = m.M
	az = 1
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if be&az != 0 {
		S = az
		T = R
		goto b
	}
	if R&7 != 2 {
		goto y
	}
	aA = 0
	if !(uint32(R) <= 7) {
		S = aA
		T = 10
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bf != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn740(m, o+16, b+8)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bg + 1
	aB = H + 4
	if s != aB {
		H = aB
		goto w
	}
	goto e
	goto e
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, au, b, o, P, i, d, Q, av, aw, e, ax, k, l, r, s int32
	var c, t, R, S, u, ay, T, U, V, j, az, aA, f, aB, aC, aD int32
	var W, X, Y, Z, aa, aE, aF, g, aG, aH, aI, ab, ac, n, ad, aJ int32
	var h, ae, v, w, x, y, af, z, A, ag, ah, ai, aj, p, B, C int32
	var D, E, F, aK, ak, aL, aM, aN, aO, aP, q, G, al, am, H, aQ int32
	var an, ao, I, ap, aq, J, K int32
	var aR, ar, L, as, N, at, aS, aT int64
	O = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(o) < 2 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = d & 7
	switch Q {
	default:
	case 1:
		goto l
	case 2, 3, 4:
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	switch av {
	default:
	case 1:
		goto e
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	}
	aR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ar = aR
m:
	if base.B2i32(ar == 0) == 0 {
		goto e
	}
	k = 6
	l = 16
	r = Fn1864(m, k)
	a = m.M
	if r != 0 {
		goto n
	}
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 80
	return
f:
	Fn1868(m, i)
	a = m.M
	J = ap
	K = aq
	goto b
c:
	G = i
	al = o
o:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if am&7 != 0 {
		goto g
	}
	H = am + -8
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	an = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	if an != 0 {
		goto g
	}
	Fn244(m, b+8)
	a = m.M
g:
	ao = al + -1
	if ao != 0 {
		G = G + 4
		al = ao
		goto o
	}
	I = 0
	if P == I {
		J = I
		K = q
		goto b
	}
	ap = I
	aq = q
	goto f
a:
	Fn812(m, b+8, i)
	a = m.M
	ae = b + 24
	Fn812(m, ae, i+4)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn230(m, b+56, b+40, ae)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if af != 1 {
		goto p
	}
	if uint32(y) < 4 {
		z = y
		A = x
		goto q
	}
	Fn1868(m, x)
	a = m.M
	z = 0
	A = 4
q:
	ag = 1
	if uint32(w) < 4 {
		p = ag
		B = z
		C = A
		D = w
		E = 0
		F = v
		goto h
	}
	Fn1868(m, v)
	a = m.M
	ah = 0
	p = ag
	B = z
	C = A
	D = ah
	E = ah
	F = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aK != 0 {
		goto r
	}
	ak = 2 - p
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ak)
	if D != 0 {
		Fn1868(m, F)
		a = m.M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn1868(m, aM)
		a = m.M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aN != 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, aO)
		a = m.M
	}
	aP = Fn768(m, b+56)
	a = m.M
	q = aP
	goto c
t:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ad = 1
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	at = base.I64_extend_i32_u(ad) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = at | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = at | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1091120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	switch j & 7 {
	default:
	case 1:
		goto u
	case 2, 3, 4:
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	switch az {
	default:
	case 1:
		Y = 0
		Z = O
		aa = O
		goto v
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = aC
	X = aD
w:
	Y = 1
	Z = W
	aa = X
v:
	if Q == 1 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aE {
	default:
	case 1:
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = aI
	ac = aH
z:
	if Y == 0 {
		goto a
	}
	L = base.I64_extend_i32_u(ac)<<32 | base.I64_extend_i32_u(ab)
	if L == 0 {
		goto a
	}
	as = base.I64_extend_i32_u(Z)<<32 | base.I64_extend_i32_u(aa)
	if as != int64(-9223372036854775807-1) {
		goto A
	}
	if L == -1 {
		goto a
	}
A:
	N = base.I64_div_s(as, L)
	if uint64(N+268435456) < 536870912 {
		goto B
	}
	n = Fn1865(m, 56)
	a = m.M
	if n == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	q = n + 8
	goto c
d:
	aw = m.G0
	e = aw - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1095456
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ar = base.I64_extend_i32_s(d >> 3)
	goto m
C:
	t = i
	R = o
D:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S&7 != 0 {
		goto j
	}
	u = S + -8
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	T = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if T != 0 {
		goto j
	}
	Fn244(m, b+8)
	a = m.M
j:
	U = R + -1
	if U != 0 {
		t = t + 4
		R = U
		goto D
	}
	V = 1
	if P != 0 {
		ap = V
		aq = c
		goto f
	}
	J = V
	K = c
	goto b
E:
	s = Fn1864(m, l)
	a = m.M
	if s != 0 {
		goto F
	}
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.MemoryCopy(m, r, int32(1091136), k)
	goto E
G:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto C
F:
	base.MemoryCopy(m, s, int32(1091142), l)
	goto G
H:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G0
	f = aA - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095456
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	W = j >> 31
	X = j >> 3
	goto w
y:
	aF = m.G0
	g = aF - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1095456
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ab = d >> 3
	ac = d >> 31
	goto z
B:
	q = base.I32_wrap_i64(N)<<3 | 1
	goto c
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai != 0 {
		goto I
	}
	aj = 1
J:
	p = aj
	B = y
	C = x
	D = w
	E = ai
	F = v
	goto h
I:
	aj = af
	goto J
r:
	ak = p
	goto s
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b0, b, X, b1, q, v, b2, h, d, b3, j, aI, r, aJ, A, B int32
	var Y, aK, b4, aL, Z, aM, b5, aN, aO, aP, aa, aQ, aR, C, aS, b6 int32
	var aT, aU, b7, b8, b9, ca, cb, ab, cc, ac, ad, cd, aV, ce, cf, ae int32
	var cg, aW, af, ch, aX, ag, ci, aY, ah, cj, aZ, D, E, F, G, H int32
	var I, J, K, ck, c, e, L, cl, a0, w, x, p, ai, a1, cm, cn int32
	var co, cp, N, cq, a2, a3, a4, aj, ak, al, am, a5, a6, cr, O, cs int32
	var ct, cu, cv, cw, a7, cx, cy, cz, a8, cA, a9, an, cB, ba, ao, cC int32
	var bb, bc, bd, be, bf, bg, bh, P, bi, bj, bk, Q, s, bl, t, ap int32
	var bm, cD, bn, cE, bo, cF, bp, aq, ar, as, bq, br, y, bs, cG, bt int32
	var cH, bu, cI, cJ, bv, cK, bw, at, f, R, S, bx, by, cL, au, av int32
	var cM, cN, cO, k, cP, bz, cQ, l, cR, n, cS, aw, cT, o, bA, ax int32
	var cU, ay, az, z, bB, cV, bC, cW, bD, cX, cY, bE, cZ, bF, aA, g int32
	var T, U, bG, bH, c0, aB, aC, c1, bI, aD, aE, V, u, bJ, c2, bK int32
	var bL, c3, bM, bN, c4, bO, bP, c5, bQ, bR, c6, bS, i, c7, aF, bT int32
	var bU, aG, c8, bV, bW int32
	var aH, c9, W, bX, bY, bZ, da, db, dc, dd, de, df, dg, dh, di, dj int64
	b0 = m.G0
	b = b0 - 112
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v&7 != 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if int32(1)<<(uint(b2)%32)&144 == 0 {
		goto n
	}
	h = v + 8
	d = 0
	aH = 0
	b3 = m.G0
	j = b3 - 32
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	switch aI {
	default:
	case 1:
		goto y
	case 2:
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != 0 {
		goto A
	}
	D = r
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	W = aH
e:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if X == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 4
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if K&7 != 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if int32(1)<<(uint(ck)%32)&144 == 0 {
		goto o
	}
	c = b + 48
	e = K + 8
	L = 0
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	switch cl {
	default:
	case 1:
		goto C
	case 2:
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = e
	a4 = K + 20
	aj = cp
E:
	bd = a3
	be = L
	bf = a4
	bg = 0
	bh = aj
	P = aj
	bi = L
	bj = L
	bk = L
F:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(bl) <= uint32(s) {
		V = Q
		goto c
	}
	if Q == 0 {
		goto G
	}
	t = s
	ap = Q
	bm = Q
H:
	if bm != 0 {
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(cD) <= uint32(t) {
		aD = t
		aE = ap
		goto f
	}
	bn = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	cE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ar = bn
	as = ap
	bq = cE + t<<2
	br = 0
J:
	y = *(*int32)(unsafe.Add(a, uint32(bq)))
	if y&7 != 0 {
		goto K
	}
	bs = y + -8
	cG = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cG + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt == 0 {
		goto p
	}
K:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	switch cH {
	default:
	case 1:
		goto L
	case 2:
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bv) <= 5 {
		at = bv
		goto r
	}
M:
	Fn748(m, b)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	switch cK {
	default:
	case 1:
		goto g
	case 2:
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bw) < 6 {
		at = bw
		goto r
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	da = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = de
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	df = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = dj
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = c7
	aF = q
	bT = X
O:
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bU&7 != 0 {
		goto s
	}
	aG = bU + -8
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	bV = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if bV != 0 {
		goto s
	}
	Fn244(m, b+48)
	a = m.M
s:
	bW = bT + -1
	if bW != 0 {
		aF = aF + 4
		bT = bW
		goto O
	}
	if b1 != 0 {
		Fn1868(m, q)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 112
	return
c:
	if V == 0 {
		goto h
	}
	u = b + 48
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if bK != 0 {
		goto P
	}
	Fn245(m, u)
	a = m.M
P:
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto Q
	}
	Fn245(m, b+52)
	a = m.M
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO != 0 {
		goto R
	}
	Fn338(m, b+56)
	a = m.M
R:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto S
	}
	Fn245(m, b+60)
	a = m.M
S:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto T
	}
	Fn245(m, b+64)
	a = m.M
T:
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD + 1
	V = aE
	goto c
G:
	bA = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(ax) <= uint32(s) {
		aD = s
		aE = bA
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ay = s
	az = cU + s<<2
U:
	z = *(*int32)(unsafe.Add(a, uint32(az)))
	if z&7 != 0 {
		goto V
	}
	bB = z + -8
	cV = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = cV + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bC == 0 {
		goto p
	}
V:
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	switch cW {
	default:
	case 1:
		goto W
	case 2:
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bE) <= 5 {
		aA = bE
		goto u
	}
X:
	Fn748(m, b)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	switch cZ {
	default:
	case 1:
		goto i
	case 2:
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bF) < 6 {
		aA = bF
		goto u
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aw = 1
	cT = m.G0
	o = cT - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aw
	bZ = base.I64_extend_i32_u(aw) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bZ | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bZ | base.I64_extend_i32_u(o+12)
	Fn92(m, 1048832, o+16, 1091780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+44)
	cR = m.G0
	n = cR - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1048681
	cS = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bz = 0
	cQ = m.G0
	l = cQ - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bz
	bY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bY | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bY | base.I64_extend_i32_u(l+12)
	Fn92(m, 1048832, l+16, 1091764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b)
	cO = m.G0
	k = cO - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1048681
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	aV = cd + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	if aV == 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = cg + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW
	if aW == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	aX = ch + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = aX
	if aX == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	aY = ci + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY
	if aY == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	aZ = cj + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aZ
	if aZ == 0 {
		goto a
	}
	D = ae
	E = ah
	F = ad
	G = ce
	H = af
	I = ag
	J = cf
	W = aH
	goto e
y:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = cc + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac == 0 {
		goto a
	}
	D = d
	E = d
	F = ab
	G = d
	H = ac
	I = d
	J = d
	W = aH
	goto e
A:
	if r == 1 {
		aQ = 0
		goto Y
	}
	aJ = 0
	A = v + 24
	B = j + 8
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(A+-4)))
	if Y&7 != 0 {
		goto aa
	}
	aK = Y + -8
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL == 0 {
		goto a
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(B+-4))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if Z&7 != 0 {
		goto ab
	}
	aM = Z + -8
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN == 0 {
		goto a
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	aO = 8
	aP = A + aO
	aa = aJ + 2
	if r&-2 != aa {
		aJ = aa
		A = aP
		B = B + aO
		goto Z
	}
	if r&1 == 0 {
		aU = aP
		goto ac
	}
	aQ = aa
Y:
	aR = aQ << 2
	C = *(*int32)(unsafe.Add(a, uint32(v+20+aR)))
	if C&7 != 0 {
		goto ad
	}
	aS = C + -8
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT == 0 {
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(j|4+aR))) = C
	aU = C
ac:
	c9 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = r
	E = b9
	F = aU
	G = b7
	H = cb
	I = ca
	J = b8
	W = c9
	goto e
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cs = *(*int32)(unsafe.Add(a, uint32(w)+264))
	ct = *(*int32)(unsafe.Add(a, uint32(w)+268))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+264))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+268))
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = cw + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	a8 = cz + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = cA + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	ba = cB + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ba
	if ba == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	bb = cC + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb
	if bb == 0 {
		goto b
	}
	bc = ct - cs + (cv - cu)
	bd = ao
	be = O + bc
	bf = w
	bg = x
	bh = p
	P = cy
	bi = an
	bj = bc
	bk = cx
	goto F
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+264))
	am = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+268))
	if a5 == al {
		goto af
	}
	a6 = ak + al<<(uint(am)%32) + a5<<(uint(am)%32) + (al^-1)<<(uint(am)%32) + 8
ag:
	cr = *(*int32)(unsafe.Add(a, uint32(a6)))
	O = cr
	goto d
C:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(N)+268))
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+264))
	a3 = N
	a4 = N + a2<<2 + 8
	aj = cq - a2
	goto E
D:
	a0 = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch ai - base.B2i32(ai != a0) {
	default:
	case 1:
		goto ah
	case 2:
		O = a0
		goto d
	}
	if ai&1 != 0 {
		goto ae
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)+12))
	O = co
	goto d
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(a1)+268))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+264))
	O = cm - cn
	goto d
af:
	a6 = 1092152
	goto ag
I:
	bo = Fn411(m, b+48, t)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bp = cF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bo == 0 {
		V = aq
		goto c
	}
	ar = bp
	as = aq
	bq = bo
	br = aq
	goto J
j:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(ar) < uint32(cN) {
		t = ar
		ap = as
		bm = br
		goto H
	}
	V = as
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(f+av<<2))) = y
	cM = *(*int32)(unsafe.Add(a, uint32(f)+260))
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = cM + 1
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = au
	av = au
	goto k
ai:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn749(m, b+4, y)
	a = m.M
	goto j
g:
	f = Fn746(m, b+4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)+260))
	S = *(*int32)(unsafe.Add(a, uint32(f)+256))
	if S != 0 {
		goto aj
	}
	if R == 64 {
		goto ai
	}
aj:
	if S == R {
		goto ak
	}
	if R != 64 {
		av = R
		goto k
	}
	if S == 64 {
		au = 0
		goto v
	}
	bx = S << 2
	by = 256 - bx
	if by == 0 {
		goto al
	}
	base.MemoryCopy(m, f, f+bx, by)
al:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+256))
	au = 64 - cL
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at + 1
	*(*int32)(unsafe.Add(a, uint32(b+at<<2)+12)) = y
	goto j
L:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bu)+264))
	if cI != 0 {
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bu)+268))
	if cJ != 64 {
		goto g
	}
	goto M
ak:
	*(*int64)(unsafe.Add(a, uint32(f)+256)) = 0
	av = 0
	goto k
am:
	aD = ax
	aE = bA
	goto f
l:
	if bl+-1 == ay {
		goto h
	}
	bI = ay + 1
	if ax != bI {
		ay = bI
		az = az + 4
		goto U
	}
	goto am
m:
	*(*int32)(unsafe.Add(a, uint32(g+aC<<2))) = z
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+260))
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = c1 + 1
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = aB
	aC = aB
	goto m
an:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn749(m, b+4, z)
	a = m.M
	goto l
i:
	g = Fn746(m, b+4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)+260))
	U = *(*int32)(unsafe.Add(a, uint32(g)+256))
	if U != 0 {
		goto ao
	}
	if T == 64 {
		goto an
	}
ao:
	if U == T {
		goto ap
	}
	if T != 64 {
		aC = T
		goto m
	}
	if U == 64 {
		aB = 0
		goto w
	}
	bG = U << 2
	bH = 256 - bG
	if bH == 0 {
		goto aq
	}
	base.MemoryCopy(m, g, g+bG, bH)
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+256))
	aB = 64 - c0
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b+aA<<2)+12)) = z
	goto l
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bD)+264))
	if cX != 0 {
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bD)+268))
	if cY != 64 {
		goto i
	}
	goto X
ap:
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = 0
	aC = 0
	goto m
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a4, b, l, S, h, n, a5, i, T, a6, U, V, W, a7, X, a8 int32
	var Y, v, w, o, a9, ba, Z, p, bb, aa, bc, ab, bd, q, e, x int32
	var ac, y, ad, j, be, ae, bf, af, ag, z, bg, ah, ai, bh, aj, ak int32
	var bi, al, A, B, am, an, C, bj, ao, ap, aq, k, ar, bk, as, at int32
	var au, bl, av, aw, ax, D, ay, az, E, bm, aA, r, bn, aB, bo, F int32
	var bp, aC, aD, bq, br, aE, bs, G, bt, aF, H, bu, aG, bv, f, bw int32
	var s, aH, aI, aJ, t, aK, bx, aL, aM, by, aN, aO, aP, aQ, I, aR int32
	var J, bz, aS, aT, bA, g, bB, aU, K, aV, aW, L, bC, aX, aY, N int32
	var aZ, a0, O, P, a1, bD, c, Q, bE, d int32
	var R, u, bF, bG, a2, a3 int64
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn248(m, b+48, h)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a5 != 0 {
		A = n
		goto p
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = R
	v = n
	w = base.I32_wrap_i64(R)
r:
	if l == 1 {
		goto s
	}
	Fn248(m, b+48, h+4)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a9 == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if p == -1 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aa
	if aa != 0 {
		goto c
	}
	Fn1867(m, p)
	a = m.M
c:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		goto u
	}
	bd = m.G0
	q = bd - 16
	m.G0 = q
	e = *(*int32)(unsafe.Add(a, uint32(b+28)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+392))
	if x == 0 {
		goto f
	}
	ac = x
v:
	y = base.I32_ctz(ac)
	ad = e + 8 + y*12
	j = ad + 4
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch be {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto a
	}
	Fn251(m, j)
	a = m.M
a:
	if y == 31 {
		goto f
	}
	ak = int32(-2) << (uint(y) % 32) & x
	if ak != 0 {
		ac = ak
		goto v
	}
f:
	if e == -1 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	if al != 0 {
		goto g
	}
	Fn1867(m, e)
	a = m.M
g:
	m.G0 = q + 16
u:
	A = o
p:
	B = h
	am = l
y:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if an&7 != 0 {
		goto h
	}
	C = an + -8
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	if ao != 0 {
		goto h
	}
	Fn244(m, b+48)
	a = m.M
h:
	ap = am + -1
	if ap != 0 {
		B = B + 4
		am = ap
		goto y
	}
	aq = 1
	if S != 0 {
		aZ = aq
		a0 = A
		goto i
	}
	O = aq
	P = A
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 96
	return
z:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn34(m, 4, 28)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = 1
	bE = m.G0
	d = bE - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	a3 = base.I64_extend_i32_u(Q) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a3 | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3 | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1090500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a1 = 0
	bD = m.G0
	c = bD - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	a2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a2 | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2 | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1090484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1868(m, h)
	a = m.M
	O = aZ
	P = a0
	goto j
t:
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	D = o
	ay = base.I32_wrap_i64(u)
	az = base.I32_wrap_i64(int64(uint64(u) >> 32))
C:
	E = Fn1865(m, 28)
	a = m.M
	if E == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	aA = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if r == -1 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aB = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aB
	if aB != 0 {
		goto d
	}
	Fn1867(m, r)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 7
	Fn1022(m, b+84, b+48)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo != 1 {
		goto D
	}
E:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	bp = Fn291(m, b+28)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = b + 80
	Fn268(m, aD, b+84)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn289(m, b, bp, bq, aC, aD)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if br != 1 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + -1
	if aE&7 != 0 {
		goto e
	}
	G = aE + -8
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	if aF != 0 {
		goto e
	}
	Fn244(m, b+84)
	a = m.M
e:
	if F&7 != 0 {
		goto k
	}
	H = F + -8
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	aG = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	if aG != 0 {
		goto k
	}
	Fn244(m, b+84)
	a = m.M
k:
	Fn1022(m, b+84, b+48)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv != 0 {
		goto E
	}
D:
	f = b + 48
	bw = m.G0
	s = bw - 16
	m.G0 = s
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI == 0 {
		goto F
	}
	aJ = aI
	t = aH
G:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto H
	}
	Fn251(m, t)
	a = m.M
H:
	aM = aJ + -1
	if aM != 0 {
		aJ = aM
		t = t + 4
		goto G
	}
F:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if by == 0 {
		goto I
	}
	Fn1867(m, aH)
	a = m.M
I:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN == -1 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aP == 0 {
		goto J
	}
	aQ = aP
	I = aO
K:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR&7 != 0 {
		goto m
	}
	J = aR + -8
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	aS = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = J
	if aS != 0 {
		goto m
	}
	Fn244(m, s+12)
	a = m.M
m:
	aT = aQ + -1
	if aT != 0 {
		aQ = aT
		I = I + 4
		goto K
	}
J:
	if aN == 0 {
		goto l
	}
	Fn1867(m, aO)
	a = m.M
l:
	m.G0 = s + 16
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bA
	g = Fn1865(m, 56)
	a = m.M
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bG
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bB
	aU = g + 8
	K = h
	aV = l
L:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	if aW&7 != 0 {
		goto n
	}
	L = aW + -8
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	aX = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	if aX != 0 {
		goto n
	}
	Fn244(m, b+48)
	a = m.M
n:
	aY = aV + -1
	if aY != 0 {
		K = K + 4
		aV = aY
		goto L
	}
	N = 0
	if S == N {
		O = N
		P = aU
		goto j
	}
	aZ = N
	a0 = aU
	goto i
q:
	i = base.I32_wrap_i64(R)
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	v = V
	w = Y
	goto r
x:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto a
	}
	Fn294(m, j)
	a = m.M
	goto a
w:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag&7 != 0 {
		goto a
	}
	z = ag + -8
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	if ah != 0 {
		goto a
	}
	Fn244(m, q+12)
	a = m.M
	goto a
B:
	k = base.I32_wrap_i64(u)
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bk + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bl + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	D = at
	ay = ax
	az = aw
	goto C
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, aN, b, C, U, aO, e, D, aP, f, V, j, E, aQ, n, aR int32
	var aS, g, aT, aU, aV, W, X, Y, Z, aa, o, aW, aX, h, aY, aZ int32
	var a0, ab, ac, ad, ae, af, F, a1, d, ag, ah, k, r, ai, u, v int32
	var aj, ak, G, al, s, w, x, am, an, H, p, ao, ap, aq, ar, as int32
	var at, a2, a3, a4, au, t, av, i, I, aw, y, ax, J, c, q, z int32
	var A, K, ay, az, L, a5, aA, aB, B, N, l, aC, O, aD, aE, P int32
	var a6, aF, aG, Q, aH, aI, R, S int32
	var aJ, aK, aL, a7, aM int64
	T = 0
	aN = m.G0
	b = aN - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch C {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = j + 4
	aQ = Fn913(m, j, E)
	a = m.M
	if 0 < base.I32_extend8_s(aQ) {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	switch n & 7 {
	default:
	case 1:
		goto p
	case 2, 3, 4:
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	switch aR {
	default:
	case 1:
		Y = 0
		Z = T
		aa = T
		goto q
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = aU
	X = aV
r:
	Y = 1
	Z = W
	aa = X
q:
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	switch o & 7 {
	default:
	case 1:
		goto s
	case 2, 3, 4:
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	switch aW {
	default:
	case 1:
		goto t
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ab = a0
	ac = aZ
u:
	if Y != 0 {
		goto v
	}
t:
	aL = base.I64_extend_i32_u(int32(80)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL | base.I64_extend_i32_u(E)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL | base.I64_extend_i32_u(j)
	ad = b + 4
	ae = 1060749
	af = 16
	F = b + af
	a1 = m.G0
	d = a1 - af
	m.G0 = d
	if F&1 == 0 {
		goto w
	}
	p = int32(uint32(F) >> 1)
e:
	if p != 0 {
		goto x
	}
y:
	ar = 0
	as = 1
z:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	a2 = Fn91(m, d, 1063220, ae, F)
	a = m.M
	if a2 == at {
		goto A
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = 1
	aP = m.G0
	f = aP - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	aK = base.I64_extend_i32_u(D) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aK | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aK | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1090612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	U = 0
	aO = m.G0
	e = aO - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	aJ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aJ | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aJ | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 32
	return
f:
	Fn1868(m, j)
	a = m.M
	R = aH
	S = aI
	goto a
o:
	B = Fn1865(m, 396)
	a = m.M
	if B == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 4294967297
	N = Fn1865(m, 8)
	a = m.M
	if N == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = 4294967297
	l = Fn1865(m, 56)
	a = m.M
	if l == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	aC = l + 8
	O = j
	aD = C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if aE&7 != 0 {
		goto g
	}
	P = aE + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	if aF != 0 {
		goto g
	}
	Fn244(m, b+16)
	a = m.M
g:
	aG = aD + -1
	if aG != 0 {
		O = O + 4
		aD = aG
		goto E
	}
	Q = 0
	if V == Q {
		R = Q
		S = aC
		goto a
	}
	aH = Q
	aI = aC
	goto f
c:
	aS = m.G0
	g = aS - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1095456
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	W = n >> 31
	X = n >> 3
	goto r
F:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = j
	ay = C
G:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if az&7 != 0 {
		goto h
	}
	L = az + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if aA != 0 {
		goto h
	}
	Fn244(m, b+16)
	a = m.M
h:
	aB = ay + -1
	if aB != 0 {
		K = K + 4
		ay = aB
		goto G
	}
	if V == 0 {
		R = z
		S = A
		goto a
	}
	aH = z
	aI = A
	goto f
v:
	q = Fn1865(m, 56)
	a = m.M
	if q == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	aM = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(ac)<<(uint(aM)%64) | base.I64_extend_i32_u(ab)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(Z)<<(uint(aM)%64) | base.I64_extend_i32_u(aa)
	z = 0
	A = q + 8
	goto b
d:
	aX = m.G0
	h = aX - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1095456
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = o >> 3
	ac = o >> 31
	goto u
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = 1
	t = 6
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn1864(m, t)
	a = m.M
	if I != 0 {
		goto I
	}
	Fn27(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn27(m, aq, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ao = Fn1864(m, p)
	a = m.M
	if ao != 0 {
		ar = p
		as = ao
		goto z
	}
	ap = p
	aq = 1
	goto i
w:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if ag == 0 {
		goto y
	}
	ah = 0
	k = ag
	r = ah
	ai = ae
	u = ah
J:
	v = ai + 1
	if -1 < base.I32_extend8_s(k) {
		goto K
	}
	if k&255 != 128 {
		goto L
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	s = r + aj
	w = v + aj + 2
	x = u
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if am != 0 {
		k = am
		r = s
		ai = w
		u = x
		goto J
	}
	if x&base.B2i32(uint32(s) < 16) != 0 {
		p = 0
		goto e
	}
	an = 0
	H = s << 1
	if H < an {
		ap = H
		aq = an
		goto i
	}
	p = H
	goto e
K:
	al = k & 255
	s = r + al
	w = v + al
	x = u
	goto j
L:
	ak = base.I32_rotr(k&3, int32(8))
	G = 2
	s = r
	w = v + int32(uint32(ak<<5&1073741824|ak<<7)>>29) + int32(uint32(k)>>1)&G + int32(uint32(k)>>(uint(G)%32))&G
	x = base.B2i32(r == 0) | u
	goto j
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a3
	a7 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = a7
	m.G0 = d + 16
	goto H
M:
	if a4 == 0 {
		z = au
		A = c
		goto b
	}
	Fn1868(m, av)
	a = m.M
	z = au
	A = c
	goto b
N:
	aw = 0
	if i < aw {
		ax = aw
		goto k
	}
	if i != 0 {
		goto O
	}
	J = 1
l:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto M
I:
	base.MemoryCopy(m, I, int32(1088664), t)
	goto N
Q:
	if i == 0 {
		J = y
		goto l
	}
	base.MemoryCopy(m, y, av, i)
	J = y
	goto l
k:
	Fn27(m, ax, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	y = Fn1864(m, i)
	a = m.M
	if y != 0 {
		goto Q
	}
	ax = 1
	goto k
P:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, r, i, n, au, av, f, aw, ax, g, L, w, x, y, N int32
	var z, O, P, A, ay, Q, R, S, B, T, az, U, aA, o, aB, aC int32
	var j, aD, aE, V, W, c, aF, s, C, aG, X, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, h, D, aP, k, aQ, aR, aS, Y, Z, d, aT, t, E int32
	var aU, aa, aV, aW, aX, aY, aZ, a0, a1, l, a2, a3, ab, ac, e, a4 int32
	var u, F, a5, ad, a6, a7, a8, a9, ba, bb, G, bc, bd, ae, be, bf int32
	var af, bg, p, q, ag, bh, bi, ah, ai, aj, bj, ak, H, al, am, I int32
	var bk, an, ao, ap, aq, J, K, bl, v int32
	var ar, bm, bn, bo, as int64
	at = m.G0
	b = at - 96
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(r) < 3 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if n&7 != 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if au == 8 {
		goto n
	}
m:
	av = m.G0
	f = av - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1094992
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Fn254(m, b+64, i)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N != -1 {
		goto o
	}
	z = i
	O = r
p:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P&7 != 0 {
		goto g
	}
	A = P + -8
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = ay + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	if Q != 0 {
		goto g
	}
	Fn244(m, b+64)
	a = m.M
g:
	R = O + -1
	if R != 0 {
		z = z + 4
		O = R
		goto p
	}
	S = 1
	if L != 0 {
		ap = S
		aq = y
		goto h
	}
	J = S
	K = y
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 96
	return
l:
	ax = m.G0
	g = ax - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	ar = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ar | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ar | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1090628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bl = m.G0
	v = bl - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(v+15)
	Fn92(m, 1050220, v, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1868(m, i)
	a = m.M
	J = ap
	K = aq
	goto i
o:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if B&7 != 0 {
		o = B
		goto r
	}
	T = B + -8
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	U = az + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = aA
r:
	switch w {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	D = o
u:
	Fn616(m, b+8, b+32)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 1 {
		goto v
	}
	p = 0
	q = D
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 2 {
		goto w
	}
	if ag != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bh == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = bi
x:
	Fn1868(m, ak)
	a = m.M
c:
	H = i
	al = r
y:
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am&7 != 0 {
		goto j
	}
	I = am + -8
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	an = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if an != 0 {
		goto j
	}
	Fn244(m, b+64)
	a = m.M
j:
	ao = al + -1
	if ao != 0 {
		H = H + 4
		al = ao
		goto y
	}
	if L == 0 {
		J = p
		K = q
		goto i
	}
	ap = p
	aq = q
	goto h
k:
	aO = m.G0
	h = aO - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	as = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = as | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = as | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn616(m, b+24, b+32)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aC == 1 {
		goto z
	}
	p = 0
	q = o
	goto b
s:
	Fn616(m, b+16, b+32)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB&1 != 0 {
		goto k
	}
	p = 0
	q = o
	goto b
z:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = 16
	W = j + V
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	aF = m.G0
	s = aF - V
	m.G0 = s
	if aE != 0 {
		goto A
	}
	if c&7 != 0 {
		goto d
	}
	C = c + -8
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	X = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = C
	if X != 0 {
		goto d
	}
	Fn244(m, s+12)
	a = m.M
d:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(W))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aN + 1
	goto k
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH == 0 {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1867(m, aI)
	a = m.M
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aJ == 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn1867(m, aK)
	a = m.M
C:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aL == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn1867(m, aM)
	a = m.M
D:
	Fn1867(m, c)
	a = m.M
	goto d
E:
	p = G
	q = af
	goto b
v:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = -1
	aS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Y = 16
	Z = k + Y
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aT = m.G0
	t = aT - Y
	m.G0 = t
	if aS != 0 {
		goto F
	}
	if d&7 != 0 {
		goto e
	}
	E = d + -8
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	aa = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	if aa != 0 {
		goto e
	}
	Fn244(m, t+12)
	a = m.M
e:
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a1 + 1
	l = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ab = 16
	ac = l + ab
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	a4 = m.G0
	u = a4 - ab
	m.G0 = u
	if a3 != 0 {
		goto G
	}
	if e&7 != 0 {
		goto f
	}
	F = e + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	ad = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	if ad != 0 {
		goto f
	}
	Fn244(m, u+12)
	a = m.M
f:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	G = 1
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bc + G
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.T0[bf].(func(*base.Module, int32, int32, int32))(m, b, bd+(be+-1)&-8+8, l1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if bg != G {
		D = af
		goto u
	}
	goto E
F:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV == 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1867(m, aW)
	a = m.M
H:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aX == 0 {
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn1867(m, aY)
	a = m.M
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aZ == 0 {
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Fn1867(m, a0)
	a = m.M
J:
	Fn1867(m, d)
	a = m.M
	goto e
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1867(m, a7)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a8 == 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn1867(m, a9)
	a = m.M
L:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ba == 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn1867(m, bb)
	a = m.M
M:
	Fn1867(m, e)
	a = m.M
	goto f
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto N
	}
	m.T0[aj].(func(*base.Module, int32))(m, ah)
	a = m.M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bj == 0 {
		goto c
	}
	ak = ah
	goto x
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bo, b, K, q, w, bp, bq, j, br, bs, k, bt, L, N, B, bu int32
	var af, c, d, C, bv, ag, y, z, r, O, ah, bw, bx, by, bz, D int32
	var bA, ai, aj, ak, P, Q, R, S, al, am, bB, E, bC, bD, bE, bF int32
	var bG, an, bH, bI, bJ, ao, bK, ap, T, bL, aq, U, bM, ar, as, at int32
	var au, av, aw, ax, F, ay, az, aA, V, aB, bN, aC, bO, f, e, aD int32
	var bP, bQ, aE, bR, bS, bT, aF, aG, aH, bU, aI, s, bV, bW, aJ, aK int32
	var g, bX, G, W, bY, aL, bZ, b0, b1, b2, b3, b4, b5, aM, b6, b7 int32
	var aN, b8, b9, ca, aO, aP, aQ, cb, aR, A, t, cc, cd, ce, aS, cf int32
	var aT, aU, cg, aV, aW, X, aX, ch, aY, u, ci, cj, aZ, a0, h, ck int32
	var H, Y, cl, a1, cm, cn, co, cp, cq, cr, cs, v, ct, cu, a2, a3 int32
	var i, cv, I, Z, cw, a4, cx, cy, cz, cA, cB, cC, aa, cD, cE, a5 int32
	var cF, cG, a6, cH, cI, l, cJ, cK, J, ab, ac, n, o, cL, x, a7 int32
	var cM, a8, a9, cN, ba, bb, cO, bc, bd, cP, be, bf, cQ, bg, ad, bh int32
	var bi, ae, cR, bj, bk, cS, p int32
	var bl, bm, bn int64
	bo = m.G0
	b = bo - 80
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(K) < 3 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if w&7 != 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if bp == 8 {
		goto s
	}
r:
	bq = m.G0
	j = bq - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1094992
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&7 != 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if int32(1)<<(uint(bu)%32)&144 == 0 {
		goto k
	}
	af = 8
	c = b + af
	d = B + af
	C = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bv {
	default:
	case 1:
		goto t
	case 2:
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = d
	ak = B + 20
	P = bz
v:
	at = aj
	au = C
	av = ak
	aw = 0
	ax = P
	F = P
	ay = C
	az = C
	aA = C
w:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	V = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if V&7 != 0 {
		f = V
		goto x
	}
	aB = V + -8
	bN = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bN + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = bO
x:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch L {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	A = f
	t = e
A:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(t) < uint32(cc) {
		goto B
	}
	n = A
	o = 0
a:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cL == 0 {
		goto l
	}
	x = b + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	cM = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a8 != 0 {
		goto C
	}
	Fn245(m, x)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto D
	}
	Fn245(m, b+12)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	if bc != 0 {
		goto E
	}
	Fn338(m, b+16)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto F
	}
	Fn245(m, b+20)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if bg != 0 {
		goto l
	}
	Fn245(m, b+24)
	a = m.M
l:
	ad = q
	bh = K
G:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bi&7 != 0 {
		goto m
	}
	ae = bi + -8
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	bj = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if bj != 0 {
		goto m
	}
	Fn244(m, b+8)
	a = m.M
m:
	bk = bh + -1
	if bk != 0 {
		ad = ad + 4
		bh = bk
		goto G
	}
	if bt != 0 {
		Fn1868(m, q)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 80
	return
q:
	bs = m.G0
	k = bs - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 2
	bl = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bl | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bl | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1090644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G0
	p = cS - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	bn = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bn | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bn | base.I64_extend_i32_u(p+12)
	Fn92(m, 1048832, p+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 1
	n = ab
	o = 0
	goto a
g:
	cK = m.G0
	J = cK - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(J+15)
	Fn92(m, 1050220, J, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+76)
	cI = m.G0
	l = cI - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1048681
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = *(*int32)(unsafe.Add(a, uint32(y)+264))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+268))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+264))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+268))
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	an = bG + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = bK + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	aq = bL + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	if aq == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	ar = bM + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = ar
	if ar == 0 {
		goto b
	}
	as = bD - bC + (bF - bE)
	at = U
	au = E + as
	av = y
	aw = z
	ax = r
	F = bI
	ay = T
	az = as
	aA = bH
	goto w
H:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+264))
	S = 2
	al = *(*int32)(unsafe.Add(a, uint32(Q)+268))
	if al == R {
		goto I
	}
	am = Q + R<<(uint(S)%32) + al<<(uint(S)%32) + (R^-1)<<(uint(S)%32) + 8
J:
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bB
	goto d
t:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+268))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+264))
	aj = D
	ak = D + ai<<2 + 8
	P = bA - ai
	goto v
u:
	ag = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	switch O - base.B2i32(O != ag) {
	default:
	case 1:
		goto K
	case 2:
		E = ag
		goto d
	}
	if O&1 != 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = by
	goto d
K:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+268))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+264))
	E = bw - bx
	goto d
I:
	am = 1092152
	goto J
y:
	aM = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(b6) <= uint32(e) {
		n = f
		o = aM
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b7 == 0 {
		goto L
	}
	aN = Fn411(m, b+8, e)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8 + 1
	if aN != 0 {
		aO = aN
		goto n
	}
	n = f
	o = aM
	goto a
z:
	aD = 0
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(bP) <= uint32(e) {
		n = f
		o = aD
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bQ == 0 {
		goto M
	}
	aE = Fn411(m, b+8, e)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR + 1
	if aE != 0 {
		aF = aE
		goto o
	}
	n = f
	o = aD
	goto a
o:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG&7 != 0 {
		goto N
	}
	aH = aG + -8
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bU + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI == 0 {
		goto c
	}
N:
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bV != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = -1
	bW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aJ = 16
	aK = s + aJ
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	bX = m.G0
	G = bX - aJ
	m.G0 = G
	if bW != 0 {
		goto O
	}
	if g&7 != 0 {
		goto h
	}
	W = g + -8
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = W
	if aL != 0 {
		goto h
	}
	Fn244(m, G+12)
	a = m.M
h:
	m.G0 = G + 16
	*(*int32)(unsafe.Add(a, uint32(aK))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b5 + 1
	goto e
M:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(bS) <= uint32(e) {
		ab = f
		ac = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = bT + e<<2
	goto o
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if bZ == 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1867(m, b0)
	a = m.M
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b1 == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn1867(m, b2)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Fn1867(m, b4)
	a = m.M
R:
	Fn1867(m, g)
	a = m.M
	goto h
n:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP&7 != 0 {
		goto e
	}
	aQ = aP + -8
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto e
	}
	goto c
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(b9) <= uint32(e) {
		ab = f
		ac = e
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aO = ca + e<<2
	goto n
B:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cd != 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(t) < uint32(ce) {
		goto T
	}
	ab = A
	ac = t
	goto f
p:
	X = *(*int32)(unsafe.Add(a, uint32(aV)))
	if X&7 != 0 {
		goto U
	}
	aX = X + -8
	ch = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = ch + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY == 0 {
		goto c
	}
U:
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ci != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aZ = 16
	a0 = u + aZ
	h = *(*int32)(unsafe.Add(a, uint32(a0)))
	ck = m.G0
	H = ck - aZ
	m.G0 = H
	if cj != 0 {
		goto V
	}
	if h&7 != 0 {
		goto i
	}
	Y = h + -8
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Y
	if a1 != 0 {
		goto i
	}
	Fn244(m, H+12)
	a = m.M
i:
	m.G0 = H + 16
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cs + 1
	v = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ct != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = -1
	cu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a2 = 16
	a3 = v + a2
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	cv = m.G0
	I = cv - a2
	m.G0 = I
	if cu != 0 {
		goto W
	}
	if i&7 != 0 {
		goto j
	}
	Z = i + -8
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	a4 = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Z
	if a4 != 0 {
		goto j
	}
	Fn244(m, I+12)
	a = m.M
j:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(a3))) = X
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	aa = 1
	cD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cD + aa
	cE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	m.T0[cG].(func(*base.Module, int32, int32, int32))(m, b, cE+(cF+-1)&-8+8, l1)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	if cH != aa {
		A = a6
		t = aW
		goto A
	}
	n = a6
	o = aa
	goto a
T:
	aU = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = cg + t<<2
	aW = aU
	goto p
S:
	aS = Fn411(m, b+8, t)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = cf + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	if aS != 0 {
		aV = aS
		aW = aT
		goto p
	}
	n = A
	o = 0
	goto a
V:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if cm == 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1867(m, cn)
	a = m.M
X:
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if co == 0 {
		goto Y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1867(m, cp)
	a = m.M
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cq == 0 {
		goto Z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn1867(m, cr)
	a = m.M
Z:
	Fn1867(m, h)
	a = m.M
	goto i
W:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if cx == 0 {
		goto aa
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1867(m, cy)
	a = m.M
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cz == 0 {
		goto ab
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn1867(m, cA)
	a = m.M
ab:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if cB == 0 {
		goto ac
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Fn1867(m, cC)
	a = m.M
ac:
	Fn1867(m, i)
	a = m.M
	goto j
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, p, l, i, ai, aj, d, ak, B, al, e, C, am, an, D int32
	var E, ao, h, ap, aq, F, c, ar, r, as, G, at, au, av, aw, ax int32
	var ay, s, az, aA, H, aB, aC, t, aD, n, o, I, aE, aF, J, K int32
	var L, aG, N, j, k, u, O, P, v, aH, Q, R, aI, q, aJ, f int32
	var aK, aL, S, aM, g, T, aN, aO, U, V, W, aP, X, w, Y, Z int32
	var x, aQ, aa, ab, y, ac, ad, ae, z, A int32
	var af, aR, aS, aT, ag int64
	ah = m.G0
	b = ah - 96
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(p) < 2 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if i&7 != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == 8 {
		goto k
	}
j:
	aj = m.G0
	d = aj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1094992
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn254(m, b+32, l)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != -1 {
		goto l
	}
	j = D
	k = 1
a:
	u = l
	O = p
m:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P&7 != 0 {
		goto d
	}
	v = P + -8
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	if Q != 0 {
		goto d
	}
	Fn244(m, b+64)
	a = m.M
d:
	R = O + -1
	if R != 0 {
		u = u + 4
		O = R
		goto m
	}
	if C != 0 {
		ad = j
		ae = k
		goto e
	}
	z = j
	A = k
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 96
	return
i:
	B = 1
	al = m.G0
	e = al - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	af = base.I64_extend_i32_u(B) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = af | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1868(m, l)
	a = m.M
	z = ad
	A = ae
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 2 {
		goto n
	}
	if T != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = aO
o:
	Fn1868(m, X)
	a = m.M
b:
	w = l
	Y = p
p:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if Z&7 != 0 {
		goto h
	}
	x = Z + -8
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if aa != 0 {
		goto h
	}
	Fn244(m, b+64)
	a = m.M
h:
	ab = Y + -1
	if ab != 0 {
		w = w + 4
		Y = ab
		goto p
	}
	y = 0
	ac = 2
	if C == y {
		z = ac
		A = y
		goto f
	}
	ad = ac
	ae = y
	goto e
q:
	Fn616(m, b+8, b+64)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != 1 {
		goto g
	}
	S = 0
	aM = m.G0
	g = aM - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	ag = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ag | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ag | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aJ = m.G0
	f = aJ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095548
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = m.G0
	q = aI - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(q+15)
	Fn92(m, 1050220, q, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	if am == 0 {
		goto q
	}
t:
	Fn616(m, b+24, b+64)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap != 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	F = h + 16
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ar != 0 {
		goto u
	}
	if c&7 != 0 {
		goto c
	}
	r = c + -8
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	G = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if G != 0 {
		goto c
	}
	Fn244(m, b+32)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	s = 1
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az + s
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+20))
	m.T0[aC].(func(*base.Module, int32, int32, int32))(m, b+16, aA+(aB+-1)&-8+8, l1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aD&s != 0 {
		n = t
		o = s
		goto v
	}
	if t&7 != 2 {
		goto r
	}
	if uint32(t) < 8 {
		goto t
	}
	n = 10
	o = 0
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 2 {
		goto w
	}
	if I != 0 {
		j = n
		k = o
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		j = n
		k = o
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = aF
x:
	Fn1868(m, N)
	a = m.M
	j = n
	k = o
	goto a
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(c)+4))
		Fn1868(m, au)
		a = m.M
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Fn1868(m, aw)
		a = m.M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ax != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
		Fn1868(m, ay)
		a = m.M
	}
	Fn1868(m, c)
	a = m.M
	goto c
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto y
	}
	m.T0[L].(func(*base.Module, int32))(m, J)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aG == 0 {
		j = n
		k = o
		goto a
	}
	N = J
	goto x
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		goto z
	}
	m.T0[W].(func(*base.Module, int32))(m, U)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aP == 0 {
		goto b
	}
	X = U
	goto o
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, p, l, i, ai, aj, d, ak, B, al, e, C, am, an, D int32
	var E, ao, h, ap, aq, F, c, ar, r, as, G, at, au, av, aw, ax int32
	var ay, s, az, aA, H, aB, aC, t, aD, n, o, I, aE, aF, J, K int32
	var L, aG, N, j, k, u, O, P, v, aH, Q, R, aI, q, aJ, f int32
	var aK, aL, S, aM, g, T, aN, aO, U, V, W, aP, X, w, Y, Z int32
	var x, aQ, aa, ab, y, ac, ad, ae, z, A int32
	var af, aR, aS, aT, ag int64
	ah = m.G0
	b = ah - 96
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(p) < 2 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if i&7 != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == 8 {
		goto k
	}
j:
	aj = m.G0
	d = aj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1094992
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn254(m, b+32, l)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != -1 {
		goto l
	}
	j = D
	k = 1
a:
	u = l
	O = p
m:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P&7 != 0 {
		goto d
	}
	v = P + -8
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	if Q != 0 {
		goto d
	}
	Fn244(m, b+64)
	a = m.M
d:
	R = O + -1
	if R != 0 {
		u = u + 4
		O = R
		goto m
	}
	if C != 0 {
		ad = j
		ae = k
		goto e
	}
	z = j
	A = k
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 96
	return
i:
	B = 1
	al = m.G0
	e = al - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	af = base.I64_extend_i32_u(B) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = af | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1868(m, l)
	a = m.M
	z = ad
	A = ae
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 2 {
		goto n
	}
	if T != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = aO
o:
	Fn1868(m, X)
	a = m.M
b:
	w = l
	Y = p
p:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if Z&7 != 0 {
		goto h
	}
	x = Z + -8
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if aa != 0 {
		goto h
	}
	Fn244(m, b+64)
	a = m.M
h:
	ab = Y + -1
	if ab != 0 {
		w = w + 4
		Y = ab
		goto p
	}
	y = 0
	ac = 10
	if C == y {
		z = ac
		A = y
		goto f
	}
	ad = ac
	ae = y
	goto e
q:
	Fn616(m, b+8, b+64)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != 1 {
		goto g
	}
	S = 0
	aM = m.G0
	g = aM - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	ag = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ag | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ag | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aJ = m.G0
	f = aJ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095548
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = m.G0
	q = aI - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(q+15)
	Fn92(m, 1050220, q, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	if am == 0 {
		goto q
	}
t:
	Fn616(m, b+24, b+64)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap != 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	F = h + 16
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ar != 0 {
		goto u
	}
	if c&7 != 0 {
		goto c
	}
	r = c + -8
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	G = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if G != 0 {
		goto c
	}
	Fn244(m, b+32)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	s = 1
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az + s
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+20))
	m.T0[aC].(func(*base.Module, int32, int32, int32))(m, b+16, aA+(aB+-1)&-8+8, l1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aD&s != 0 {
		n = t
		o = s
		goto v
	}
	if t&7 != 2 {
		goto r
	}
	if 7 < uint32(t) {
		goto t
	}
	n = 2
	o = 0
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 2 {
		goto w
	}
	if I != 0 {
		j = n
		k = o
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		j = n
		k = o
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = aF
x:
	Fn1868(m, N)
	a = m.M
	j = n
	k = o
	goto a
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(c)+4))
		Fn1868(m, au)
		a = m.M
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Fn1868(m, aw)
		a = m.M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ax != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
		Fn1868(m, ay)
		a = m.M
	}
	Fn1868(m, c)
	a = m.M
	goto c
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto y
	}
	m.T0[L].(func(*base.Module, int32))(m, J)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aG == 0 {
		j = n
		k = o
		goto a
	}
	N = J
	goto x
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		goto z
	}
	m.T0[W].(func(*base.Module, int32))(m, U)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aP == 0 {
		goto b
	}
	X = U
	goto o
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, k, C, h, l, D, n, E, F, o, ap, G, H, I, i int32
	var p, aq, ar, j, J, K, as, c, q, at, L, g, au, av, aw, N int32
	var ax, O, ay, P, e, r, s, Q, az, R, aA, S, aB, aC, aD, aE int32
	var T, aF, t, u, U, aG, V, aH, W, aI, aJ, aK, v, aL, X, aM int32
	var Y, w, aN, Z, aO, aP, aa, aQ, aR, ab, ac, ad, aS, ae, f, aT int32
	var af, x, ag, ah, y, aU, ai, aj, z, ak, al, A, B, am, aV, d int32
	var aW, aX, aY, aZ, a0, a1, a2, an int64
	ao = m.G0
	b = ao - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn254(m, b+72, h)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D != -1 {
		goto m
	}
	n = h
	E = k
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F&7 != 0 {
		goto f
	}
	o = F + -8
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if G != 0 {
		goto f
	}
	Fn244(m, b+72)
	a = m.M
f:
	H = E + -1
	if H != 0 {
		n = n + 4
		E = H
		goto n
	}
	I = 1
	if C != 0 {
		ak = I
		al = l
		goto g
	}
	A = I
	B = l
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 112
	return
o:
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
q:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	am = 0
	aV = m.G0
	d = aV - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	an = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1091024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1868(m, h)
	a = m.M
	A = ak
	B = al
	goto h
m:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	i = Fn1865(m, 524)
	a = m.M
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	p = Fn1865(m, 8)
	a = m.M
	if p == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	Fn616(m, b+24, b+72)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq != 1 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = ar
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	J = b + 16
	K = b + 104
	as = m.G0
	c = as - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if q&7 != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if int32(1)<<(uint(at)%32)&144 == 0 {
		goto i
	}
	L = 8
	Fn615(m, c+L, q+L)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	au = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(au) <= uint32(g) {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av != 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aw) <= uint32(g) {
		goto a
	}
	N = g + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = N
	r = ax + g<<2
u:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s&7 != 0 {
		S = s
		goto v
	}
	Q = s + -8
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = az + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	S = aA
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(aB) <= uint32(e) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aC != 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aD) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aE + e<<2
x:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u&7 != 0 {
		W = u
		goto y
	}
	U = u + -8
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aG + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	W = aH
y:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI == 0 {
		goto z
	}
	Fn243(m, c+8)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(J))) = S
	m.G0 = c + 80
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j&7 != 0 {
		goto j
	}
	v = j + -8
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	X = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if X != 0 {
		goto j
	}
	Fn244(m, b+108)
	a = m.M
j:
	Fn405(m, b+8, b+60, aK, aJ)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y&7 != 0 {
		goto d
	}
	w = Y + -8
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if Z != 0 {
		goto d
	}
	Fn244(m, b+108)
	a = m.M
d:
	Fn616(m, b, b+72)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP&1 != 0 {
		j = aO
		goto s
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 2 {
		goto A
	}
	if aa != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = aR
B:
	Fn1868(m, ae)
	a = m.M
e:
	f = Fn1865(m, 56)
	a = m.M
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = a2
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT
	af = f + 8
	x = h
	ag = k
C:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if ah&7 != 0 {
		goto k
	}
	y = ah + -8
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if ai != 0 {
		goto k
	}
	Fn244(m, b+72)
	a = m.M
k:
	aj = ag + -1
	if aj != 0 {
		x = x + 4
		ag = aj
		goto C
	}
	z = 0
	if C == z {
		A = z
		B = af
		goto h
	}
	ak = z
	al = af
	goto g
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
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(c+76)
	Fn92(m, 1048681, c+8, 1095580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	O = Fn411(m, c+8, g)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)+64))
	P = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = P
	if O == 0 {
		goto a
	}
	e = P
	r = O
	goto u
w:
	T = Fn411(m, c+8, e)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aF + 1
	if T == 0 {
		goto c
	}
	t = T
	goto x
A:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto D
	}
	m.T0[ad].(func(*base.Module, int32))(m, ab)
	a = m.M
D:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aS == 0 {
		goto e
	}
	ae = ab
	goto B
}
func Fn961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, n, J, o, K, L, N, p, q, r, f, k, l, g, h int32
	var O, P, Q, R, S, s, t, i, T, U, V, u, W, v, X, Y int32
	var Z, aa, w, x, ab, j, ac, ad, y, ae, af, z, ag, A, B, C int32
	var d, ah, ai, aj, ak, al, am, an, ao, ap, aq, D, ar, E, as, e int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, c, F, G int32
	var aG, aH, aI, aJ, H int32
	var aK int64
	_, _, _, _ = W, ae, af, aq
	I = m.G0
	b = I - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 1070668, o)
	a = m.M
	if n == 0 {
		G = p
		goto e
	}
	q = p
	r = n << 2
	f = J
	k = 0
f:
	l = 1
	if q&l != 0 {
		c = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&128 != 0 {
		goto g
	}
	if k&1 == 0 {
		s = g
		t = h
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, h, 1069000, 2)
	a = m.M
	if Q != 0 {
		c = 1
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = R
	t = S
h:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, t, 1100113, 7)
	a = m.M
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(u) < 2147483647 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1100120
	W = Fn102(m, b, 1084421, 5, b+16, 1100132)
	a = m.M
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	C = A | B
	if A != 1 {
		c = C
		goto a
	}
	if B&1 != 0 {
		c = C
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ah&128 != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 1069373, 2)
	a = m.M
	c = al
a:
	F = r + -4
	if F != 0 {
		q = c
		r = F
		f = f + 4
		k = l
		goto f
	}
	G = c
e:
	if G&1 != 0 {
		H = o
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, 1069015, 1)
	a = m.M
	H = aJ
l:
	m.G0 = b + 48
	return H
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if as != 1 {
		goto m
	}
	if E&1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if at&128 != 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, 1069373, 2)
	a = m.M
	if ax != 0 {
		goto b
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, 1069007, 2)
	a = m.M
	c = aF
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j + 12
	aq = Fn102(m, b+32, 1084421, 5, b+40, 1100148)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ar + -1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 12
	af = Fn102(m, b, 1084421, 5, b+16, 1100148)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + -1
	goto j
g:
	if k&1 != 0 {
		w = g
		x = h
		goto p
	}
	v = 1
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, h, 1069014, v)
	a = m.M
	if Y != 0 {
		c = v
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = Z
	x = aa
p:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1069424
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = Fn103(m, b, 1100113, 7)
	a = m.M
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ac)
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	if uint32(y) < 2147483647 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 21
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1100120
	ae = Fn102(m, b+32, 1084421, 5, b+40, 1100132)
	a = m.M
	goto c
k:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 1068996, 1)
	a = m.M
	c = ap
	goto a
b:
	c = 1
	goto a
n:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 1068996, 1)
	a = m.M
	if aB != 0 {
		goto b
	}
	goto d
m:
	if E&1 == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, b, f, aQ, c, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, w, a6, a7, a8, a9, ba, X, bb, bc, bd, be, bf int32
	var bg, bh, h, Y, Z, bi, bj, o, bk, bl, bm, bn, u, aa, bo, bp int32
	var p, bq, ab, br, ac, bs, ad, z, bt, i, ae, bu, af, ag, A, bv int32
	var bw, bx, by, bz, bA, ah, bB, bC, bD, v, ai, bE, bF, q, bG, bH int32
	var bI, aj, bJ, B, bK, ak, bL, bM, r, bN, al, bO, am, bP, an, C int32
	var bQ, j, ao, bR, ap, aq, D, bS, bT, bU, bV, bW, bX, g, bY, d int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, x int32
	var ce, cf, cg, ch, ci, ar, cj, ck, cl, cm, cn, co, cp, E, as, at int32
	var au, cq, F, av, aw, cr, k, G, ax, ay, cs, az, aA, H, I, ct int32
	var cu, cv, cw, cx, J, cy, y, cz, K, L, cA, cB, cC, aB, aC, cD int32
	var cE, s, cF, cG, N, aD, aE, cH, l, O, aF, aG, cI, aH, aI, P int32
	var Q, cJ, cK, cL, cM, cN, R, cO, S, cP, T, aJ, cQ, U, cR, cS int32
	var n, aK, cT, aL, aM, V, cU, cV, cW, cX, cY, cZ, c0, aN, c1, W int32
	var c2, aO, c3, c4, t, c5, e int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df int64
	aP = m.G0
	b = aP - 32
	m.G0 = b
	f = b + 8
	aQ = m.G0
	c = aQ - 16
	m.G0 = c
	Fn1052(m, c+4, l0)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR != 1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aS
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aT)
b:
	m.G0 = c + 16
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if bg != 1 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = bh
a:
	m.G0 = b + 32
	return e
n:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Fn1052(m, c+4, l0)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aV == 1 {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = aW
		aX = 1
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aX)
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Fn1052(m, c+4, l0)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ == 1 {
		a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = a0
		a1 = 1
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a1)
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Fn1052(m, c+4, l0)
	a = m.M
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a3 == 1 {
		a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = a4
		a5 = 1
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a5)
		goto b
	}
	w = 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(w)%32))+uint32(_consts[15]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(w)%32))+uint32(_consts[16]))))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(a2<<(uint(w)%32))+uint32(_consts[16]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(a9<<(uint(w)%32))+uint32(_consts[15]))))
	X = base.I32_extend16_s(a6|a7)<<8 | a8 | ba
	if !(X < 0) {
		bb = 0
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bb)
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(X)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 12
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	be = Fn1544(m, c+4, bc, bd)
	a = m.M
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = be
	goto b
o:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if h&64512 != 56320 {
		goto p
	}
	Y = 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = b + 8
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = Fn1864(m, Y)
	a = m.M
	if o != 0 {
		goto q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if uint32((h+9216)&65535) < 64512 {
		goto r
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bl != 1 {
		goto s
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	ac = bm
t:
	if ac&255 != 92 {
		goto u
	}
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bs)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == -1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != ad {
		goto e
	}
	bt = m.G0
	i = bt - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = ae << 1
	ag = 8
	if uint32(ag) < uint32(af) {
		goto v
	}
	A = ag
w:
	Fn28(m, i+4, ae, bu, A)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bv != 1 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e = o
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bi
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bk
	c6 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(o))) = c6
	goto y
z:
	cZ = 0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(cZ)
	if c0 != 1 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN == -1 {
		goto f
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W != aN {
		goto A
	}
	Fn32(m, l0)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(c2+W))) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23
	aO = b + 8
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if uint32(h) < 128 {
		goto C
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(cG-N) {
		R = N
		goto g
	}
	aD = 4
	aE = 1
	cH = m.G0
	l = cH - 16
	m.G0 = l
	O = aD + N
	if uint32(aD) <= uint32(O) {
		goto D
	}
	aF = 0
	Fn27(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1053(m, b+24, l0+12)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch bn + -254 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto G
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(ab)
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(br)
	ac = ab
	goto t
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aa = b + 8
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = Fn1864(m, 20)
	a = m.M
	if p != 0 {
		goto H
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	e = u
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto I
J:
	e = p
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bo
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bq
	c9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(p))) = c9
	goto J
h:
	if am&255 != 117 {
		goto z
	}
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bP)
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an == -1 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != an {
		goto j
	}
	bQ = m.G0
	j = bQ - 16
	m.G0 = j
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = ao << 1
	aq = 8
	if uint32(aq) < uint32(ap) {
		goto K
	}
	D = aq
L:
	Fn28(m, j+4, ao, bR, D)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bS != 1 {
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, bT, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(al)
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bO)
	am = al
	goto h
u:
	bH = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bH)
	if bI != 1 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == -1 {
		goto k
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != aj {
		goto O
	}
	Fn32(m, l0)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bK+B))) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23
	ak = b + 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto P
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1053(m, b+24, l0+12)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch bD + -254 {
	case 0:
		goto Q
	case 1:
		goto N
	default:
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b+8)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto R
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = 92
	*(*uint8)(unsafe.Add(a, uint32(bz+z))) = uint8(bA)
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z + ah
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bB != ah {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	am = bC
	goto h
v:
	A = af
	goto w
x:
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
	m.G0 = i + 16
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	ai = b + 8
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto S
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e = v
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto T
U:
	e = q
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bE
	bG = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bG
	dc = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dc
	goto U
V:
	e = r
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bL
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bN
	dd = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(r))) = dd
	goto V
i:
	g = b + 8
	bY = m.G0
	d = bY - 16
	m.G0 = d
	Fn1052(m, d+4, l0)
	a = m.M
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bZ != 1 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b0
	b1 = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(b1)
c:
	m.G0 = d + 16
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if co == 0 {
		goto X
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = cp
	goto a
j:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = 117
	*(*uint8)(unsafe.Add(a, uint32(bW+C))) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C + 1
	goto i
K:
	D = ap
	goto L
M:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bV
	m.G0 = j + 16
	goto j
W:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Fn1052(m, d+4, l0)
	a = m.M
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b3 == 1 {
		b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = b4
		b5 = 1
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(b5)
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Fn1052(m, d+4, l0)
	a = m.M
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b7 == 1 {
		b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = b8
		b9 = 1
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(b9)
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Fn1052(m, d+4, l0)
	a = m.M
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cb == 1 {
		cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = cc
		cd = 1
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cd)
		goto c
	}
	x = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<(uint(x)%32))+uint32(_consts[15]))))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<(uint(x)%32))+uint32(_consts[16]))))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(ca<<(uint(x)%32))+uint32(_consts[16]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(ch<<(uint(x)%32))+uint32(_consts[15]))))
	ar = base.I32_extend16_s(ce|cf)<<8 | cg | ci
	if !(ar < 0) {
		cj = 0
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cj)
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ar)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 12
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cm = Fn1544(m, d+4, ck, cl)
	a = m.M
	cn = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cm
	goto c
X:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32((E+8192)&65535) < 64512 {
		goto Y
	}
	as = 65535
	at = (h+10240)&as<<10 | (E+9216)&as
	au = at + 65536
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(cq-F) {
		J = F
		goto l
	}
	av = 4
	aw = 1
	cr = m.G0
	k = cr - 16
	m.G0 = k
	G = av + F
	if uint32(av) <= uint32(G) {
		goto Z
	}
	ax = 0
	Fn27(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aB = 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = b + 8
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = Fn1864(m, aB)
	a = m.M
	if s != 0 {
		goto aa
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + 4
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = cy + J
	cz = int32(uint32(au)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cz)
	K = 63
	L = 128
	cA = E&K | L
	*(*uint8)(unsafe.Add(a, uint32(y+3))) = uint8(cA)
	cB = int32(uint32(at)>>6)&K | L
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(cB)
	cC = int32(uint32(au)>>12)&K | L
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(cC)
	e = 0
	goto a
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = cx
	goto l
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = 8
	aA = ay << 1
	if uint32(G) < uint32(aA) {
		goto ac
	}
	H = G
ad:
	if uint32(H) < uint32(az) {
		goto ae
	}
	I = H
af:
	Fn1145(m, k+4, ay, cs, I, aw, aw)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ct != 1 {
		goto ag
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, cu, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	H = aA
	goto ad
ae:
	I = az
	goto af
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cw
	m.G0 = k + 16
	goto ab
ah:
	e = s
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cD
	cF = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cF
	de = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(s))) = de
	goto ah
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != cR {
		goto m
	}
	cS = m.G0
	n = cS - 16
	m.G0 = n
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = aK << 1
	aM = 8
	if uint32(aM) < uint32(aL) {
		goto ai
	}
	V = aM
aj:
	Fn28(m, n+4, aK, cT, V)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cU != 1 {
		goto ak
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, cV, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = cO + R
	if 2048 <= uint32(h) {
		goto al
	}
	T = 2
	aJ = int32(uint32(h)>>6) | -64
am:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T + R
	cQ = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(S+T+-1))) = uint8(cQ)
	e = 0
	goto a
an:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = cN
	goto g
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = 8
	aI = aG << 1
	if uint32(O) < uint32(aI) {
		goto ao
	}
	P = O
ap:
	if uint32(P) < uint32(aH) {
		goto aq
	}
	Q = P
ar:
	Fn1145(m, l+4, aG, cI, Q, aE, aE)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cJ != 1 {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, cK, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	P = aI
	goto ap
aq:
	Q = aH
	goto ar
as:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cM
	m.G0 = l + 16
	goto an
al:
	cP = int32(uint32(h)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(cP)
	T = 3
	aJ = int32(uint32(h)>>12) | -32
	goto am
m:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(cY+U))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U + 1
	e = 0
	goto a
ai:
	V = aL
	goto aj
ak:
	cX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cX
	m.G0 = n + 16
	goto m
at:
	e = t
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c3
	c5 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c5
	df = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(t))) = df
	goto at
}
func Fn1077(m *base.Module, l0 int32) {
	a := m.M
	var ab, b, ac, v, p, ad, h, w, ae, af, ag, x, y, n, z, o int32
	var ah, A, ai, i, B, aj, ak, C, al, D, E, F, d, G, am, H int32
	var an, j, I, ao, ap, J, aq, ar, K, q, as, e, L, at, au, av int32
	var aw, ax, N, r, ay, f, O, az, aA, aB, P, s, aC, k, Q, aD int32
	var aE, R, S, t, T, U, aF, V, W, g, X, aG, Y, aH, l, Z int32
	var aI, aJ, aa, aK, aL, u, c int32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch ab {
	case 0:
		goto j
	case 1:
		goto a
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	v = 3
	if ac&v != v {
		goto c
	}
	p = b + 100
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16843009
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = 72340172838076673
	h = ad ^ 3
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w + -1
	if w != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn1867(m, af)
	a = m.M
o:
	Fn1867(m, h)
	a = m.M
c:
	Fn1077(m, b+40)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag != 1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto p
	}
	n = x + 24
	z = y
q:
	o = n + -16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = 3
	if ah&A != A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16843009
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = 72340172838076673
	i = ai ^ 3
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B + -1
	if B != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn1867(m, ak)
	a = m.M
r:
	Fn1867(m, i)
	a = m.M
e:
	Fn1077(m, n)
	a = m.M
	C = z + -1
	if C != 0 {
		n = n + 64
		z = C
		goto q
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al == 0 {
		goto d
	}
	Fn1867(m, x)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == -1 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto s
	}
	d = E
	G = F
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = 3
	if am&H != H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16843009
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 72340172838076673
	j = an ^ 3
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I + -1
	if I != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if ao == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn1867(m, ap)
	a = m.M
u:
	Fn1867(m, j)
	a = m.M
g:
	J = G + -1
	if J != 0 {
		d = d + 12
		G = J
		goto t
	}
s:
	if D == 0 {
		goto f
	}
	Fn1867(m, E)
	a = m.M
f:
	Fn1868(m, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = aq
v:
	Fn1077(m, u)
	a = m.M
	c = u
b:
	Fn1868(m, c)
	a = m.M
a:
	return
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto w
	}
	g = V + 8
	X = W
x:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = 3
	if aG&Y != Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	l = aH ^ 3
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z + -1
	if Z != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn1868(m, aJ)
		a = m.M
	}
	Fn1868(m, l)
	a = m.M
h:
	aa = X + -1
	if aa != 0 {
		g = g + 24
		X = aa
		goto x
	}
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK != 0 {
		Fn1868(m, V)
		a = m.M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aL
	goto v
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	P = 3
	if aB&P != P {
		goto i
	}
	s = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16843009
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = 72340172838076673
	k = aC ^ 3
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q + -1
	if Q != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if aD != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(k+4)))
		Fn1868(m, aE)
		a = m.M
	}
	Fn1868(m, k)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S == 0 {
		goto y
	}
	t = R
	T = S
z:
	Fn1077(m, t)
	a = m.M
	U = T + -1
	if U != 0 {
		t = t + 40
		T = U
		goto z
	}
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF != 0 {
		c = R
		goto b
	}
	goto a
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	N = 3
	if ax&N != N {
		goto a
	}
	r = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16843009
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = 72340172838076673
	f = ay ^ 3
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O + -1
	if O != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 0 {
		c = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1868(m, aA)
	a = m.M
	c = f
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = aw
	goto b
j:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	K = 3
	if ar&K != K {
		goto a
	}
	q = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16843009
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = 72340172838076673
	e = as ^ 3
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L + -1
	if L != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at == 0 {
		c = e
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn1868(m, au)
	a = m.M
	c = e
	goto b
}
func Fn1105(m *base.Module, l0 int32) {
	a := m.M
	var y, i, h, z, c, j, A, B, C, k, l, f, n, g, D, o int32
	var E, d, p, F, G, q, H, r, s, t, b, u, I, v, J, e int32
	var w, K, L, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	i = 3
	if y&i != i {
	} else {
		h = l0 + 100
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
	Fn1077(m, l0+40)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if l == 0 {
		} else {
			f = k + 24
			n = l
			for {
				g = f + -16
				D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				o = 3
				if D&o != o {
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
					E = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
					d = E ^ 3
					p = *(*int32)(unsafe.Add(a, uint32(d)+12))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + -1
					if p != 0 {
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
				Fn1077(m, f)
				a = m.M
				q = n + -1
				if q != 0 {
					f = f + 64
					n = q
					continue
				}
				break
				break
			}
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if H == 0 {
		} else {
			Fn1868(m, k)
			a = m.M
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r == -1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		if t == 0 {
		} else {
			b = s
			u = t
			for {
				I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				v = 3
				if I&v != v {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
					J = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
					e = J ^ 3
					w = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = w + -1
					if w != 0 {
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(e)))
						if K == 0 {
						} else {
							L = *(*int32)(unsafe.Add(a, uint32(e+4)))
							Fn1868(m, L)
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
func Fn1133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, c, Q, b, R, S, T, w, aJ, r, aK, h, x, U, aL, V int32
	var y, aM, aN, aO, aP, W, aQ, z, X, aR, Y, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, o, Z, aa, ab, ac, A, ad, ae, B, a0, s, a1, af int32
	var ag, ah, a2, a3, a4, e, ai, C, aj, j, D, E, a5, k, l, p int32
	var ak, a6, a7, al, F, am, t, an, a8, f, ao, ap, aq, i, a9, u int32
	var n, v, ba, ar, as, at, G, d, H, bb, au, av, aw, ax, ay, az int32
	var bc, q, aA, aB, bd, g int32
	var I, aC, aD, aE, be, bf, J, K, L, N, bg, bh, aF, O, aG, P int64
	var aH int64
	_, _ = a2, a7
	aI = m.G0
	c = aI - 64
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(R)
	if R == S {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
	if T < 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w != aJ {
		goto c
	}
	r = b + 132
	aK = m.G0
	h = aK - 16
	m.G0 = h
	x = 4
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = U << 1
	if uint32(x) < uint32(V) {
		goto l
	}
	y = x
m:
	Fn1145(m, h+x, U, aL, y, 4, 12)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aM != 1 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if A == -1 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(ac)))
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ae == 0 {
		goto p
	}
	if uint32(ae+-1) < 2 {
		goto a
	}
b:
	m.G0 = c + 64
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != 0 {
		goto q
	}
	ab = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ab
	goto d
k:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G0
	o = aZ - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c + 40
	Z = 1125320
	Fn77(m, 0, o+8, Z, o+12, Z, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	z = aQ + w*12
	X = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z))) = l1
	if W != 0 {
		Y = X
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Y = base.B2i32(aR == 0)
s:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(Y)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aT+aU != aV&(aW^-1) {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX&aY != 0 {
		goto f
	}
	goto d
l:
	y = V
	goto m
n:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aP
	m.G0 = h + 16
	goto c
q:
	ab = aa
	goto r
a:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ap)
	if ap == aq {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i != 0 {
		goto u
	}
	d = 0
	H = i
g:
	if H != 0 {
		au = 0
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	au = base.B2i32(bb == 0)
v:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(au)
	if d == av {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + -1
	if aw != 1 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay + -1
	if ay != 1 {
		goto x
	}
	Fn1648(m, d+8)
	a = m.M
x:
	if d == -1 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az + -1
	if az != 1 {
		goto h
	}
	Fn1867(m, d)
	a = m.M
h:
	goto b
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad == 0 {
		goto e
	}
	if 2 <= uint32(ad+-1) {
		goto b
	}
	goto a
y:
	P = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(1126344))<<(uint(P)%64) | 2
	a8 = m.G0
	f = a8 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 24
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(P)%64) | base.I64_extend_i32_u(f+8)
	ao = 16
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ao)<<(uint(P)%64) | base.I64_extend_i32_u(f)
	Fn92(m, 1050157, f+ao, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != 0 {
		goto A
	}
	an = 1
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = an
	if t == 0 {
		goto a
	}
	switch t {
	case 0:
		goto C
	case 1, 2:
		goto a
	default:
		goto b
	}
p:
	B = c + 40
	a0 = m.G0
	s = a0 - 16
	m.G0 = s
	a1 = *(*int32)(unsafe.Add(a, _consts[17]))
	af = Fn1778(m, a1, 1, s+8)
	a = m.M
	if af == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = af
	ah = -1
E:
	m.G0 = s + 16
	if ah != -1 {
		goto F
	}
	a2 = 0
	bf = int64(*(*uint32)(unsafe.Add(a, _consts[18])))
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a3 == 1126152 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 1126152
G:
	J = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf << (uint(J) % 64)
	a4 = m.G0
	e = a4 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 24
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(J)%64) | base.I64_extend_i32_u(e+8)
	ai = 16
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ai)<<(uint(J)%64) | base.I64_extend_i32_u(e)
	Fn92(m, 1050157, e+ai, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 1000000000 <= uint32(C) {
		goto y
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if K == I {
		goto H
	}
	aj = base.B2i32(K < I)
I:
	if aj == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	j = c + 40
	D = c + 8
	E = c + 24
	a5 = m.G0
	k = a5 - 32
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	p = *(*int32)(unsafe.Add(a, uint32(E)+8))
	L = *(*int64)(unsafe.Add(a, uint32(D)))
	N = *(*int64)(unsafe.Add(a, uint32(E)))
	if L == N {
		goto J
	}
	ak = base.B2i32(N <= L)
K:
	if ak != 0 {
		goto L
	}
	Fn1636(m, k+8, E, D)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a6
	bg = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = bh ^ 1
M:
	m.G0 = k + 32
	goto o
D:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aD = 1000000000
	aE = base.I64_div_u_s(aC, aD)
	*(*int64)(unsafe.Add(a, uint32(B))) = aE
	be = aC - aE*aD
	*(*uint32)(unsafe.Add(a, uint32(B)+8)) = uint32(be)
	ah = ag
	goto E
H:
	aj = base.B2i32(uint32(C) < uint32(A))
	goto I
N:
	Fn130(m, 1126077, 25, 1126104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a7 = base.B2i32(uint32(l) < uint32(p))
	if uint32(l) < uint32(p) {
		goto O
	}
	aF = 0
P:
	O = aF - N + L
	if uint32(l) < uint32(p) {
		goto Q
	}
	al = l
R:
	F = al - p
	if uint32(F) < 1000000000 {
		am = F
		aG = O
		goto S
	}
	if O == -1 {
		goto N
	}
	am = F + -1000000000
	aG = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto M
J:
	ak = base.B2i32(uint32(p) <= uint32(l))
	goto K
O:
	aF = -1
	goto P
Q:
	al = l + 1000000000
	goto R
A:
	an = t
	goto B
C:
	Fn92(m, 1100864, 81, 1105552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bd = m.G0
	g = bd - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	aH = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aH | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aH | base.I64_extend_i32_u(g+8)
	Fn92(m, 1060943, g+16, 1106436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bc = m.G0
	q = bc - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c + 40
	aA = 1125320
	Fn77(m, 0, q+8, aA, q+12, aA, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u = i*12 + -12
	n = a9
	v = 0
T:
	ba = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ba == Q {
		goto U
	}
	ar = -12
	as = u + ar
	if as != ar {
		u = as
		n = n + 12
		v = v + 1
		goto T
	}
	d = 0
	H = i
	goto g
U:
	if uint32(i) <= uint32(v) {
		aB = i
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if u == 0 {
		goto V
	}
	base.MemoryCopy(m, n, n+12, u)
V:
	G = i + -1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	if at == 0 {
		aB = G
		goto i
	}
	d = at
	H = G
	goto g
w:
	Fn80(m, 1070412, 43, 1105568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, j, F, G, H, I, u, v, d, k, c, w, l, n int32
	var x, g, J, K, y, L, o, N, O, P, Q, R, S, p, f, T int32
	var q, U, V, W, X, z, Y, Z, aa, ab, A, B, e, ac, C, h int32
	var ad, r, ae, af, ag, ah, s, ai, aj, ak, i, t int32
	var al, am int64
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E-j) < 2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = 34
	*(*uint8)(unsafe.Add(a, uint32(F+j))) = uint8(G)
	H = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
m:
	if l2 != 0 {
		goto n
	}
	e = 0
e:
	if l2 == e {
		goto f
	}
	if e == 0 {
		goto g
	}
	if uint32(l2) <= uint32(e) {
		goto o
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l1+e))))
	if -64 <= ac {
		goto g
	}
o:
	Fn121(m, l1, l2, e, l2, 1100920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return t
b:
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b+8)))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto p
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1150(m, b, l0, 1105085, 1)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if I != 255 {
		goto b
	}
	goto m
n:
	u = l1 + l2
	v = 0
	d = v
	k = l1
q:
	c = 0
r:
	w = k + c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))))
	if n != 0 {
		goto s
	}
	x = c + 1
	if k+x == u {
		e = d
		goto e
	}
	c = x
	goto r
t:
	e = g + 1
	goto e
u:
	Fn92(m, 1100864, 81, 1100904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g = d + c
	if uint32(g) <= uint32(d) {
		goto h
	}
	if uint32(l2) < uint32(g) {
		goto d
	}
	if d == 0 {
		goto v
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(l1+d))))
	if J <= -65 {
		goto d
	}
v:
	if g+(v-l2) == 0 {
		goto w
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(l1+d+c))))
	if K <= -65 {
		goto d
	}
w:
	y = l1 + d
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L-o) <= uint32(c) {
		goto x
	}
	if c == 0 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+o, y, c)
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + c
	O = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
h:
	switch n + -92 {
	case 0:
		goto z
	case 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23:
		goto i
	case 6:
		goto A
	case 10:
		goto B
	case 18:
		goto C
	case 22:
		goto D
	case 24:
		goto E
	case 25:
		goto F
	default:
	}
	if n != 34 {
		goto i
	}
	f = 1105102
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(T-q) {
		goto G
	}
	Fn1150(m, b, l0, f, 2)
	a = m.M
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab != 255 {
		goto b
	}
H:
	A = 1
	B = w + A
	if B == u {
		goto t
	}
	d = g + A
	k = B
	goto q
x:
	Fn1150(m, b, l0, y, c)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P != 255 {
		goto b
	}
	goto h
d:
	Fn121(m, l1, l2, d, g, 1100848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto u
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + 6
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = X + p
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(Z)
	aa = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aa)
	goto j
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 808482140
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 6 < uint32(S-p) {
		goto I
	}
	Fn1150(m, b, l0, b+8, 6)
	a = m.M
	goto j
E:
	f = 1105114
	goto a
D:
	f = 1105112
	goto a
C:
	f = 1105110
	goto a
B:
	f = 1105108
	goto a
A:
	f = 1105106
	goto a
z:
	f = 1105104
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + 2
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(U+q))) = uint16(V)
	W = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
	goto H
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ah-s) < 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = 34
	*(*uint8)(unsafe.Add(a, uint32(ai+s))) = uint8(aj)
	t = 0
	goto c
K:
	Fn1150(m, b, l0, C, h)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag != 255 {
		goto b
	}
	goto k
f:
	af = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(af)
	goto k
g:
	C = l1 + e
	h = l2 - e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ad-r) <= uint32(h) {
		goto K
	}
	if h == 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ae+r, C, h)
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + h
	goto f
J:
	Fn1150(m, b, l0, 1105085, 1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ak == 255 {
		t = 0
		goto c
	}
	goto b
M:
	t = i
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto M
}
func Fn1168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ar, h, G, H, as, I, u, at, A, au, B, C, av, D, aw int32
	var J, k, K, L, ax, i, N, b, g, d, O, P, ay, Q, az, aA int32
	var aB, R, aC, aD, aE, p, aF, aG, aH, aI, aJ, aK, aL, aM, q, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, S, T, aV, c, e, f, U, aW, V int32
	var r, aX, aY, W, v, X, aZ, Y, l, a0, a1, Z, s, aa, ab, n int32
	var E, t, o, ac, a2, ad, ae, F, a3, af, ag, w, x, ah, ai, a4 int32
	var j, aj, ak, a5, a6, a7, a8 int32
	var al, a9, am, an, ao, y, ba, ap, aq int64
	_ = a3
	z = 0
	ar = m.G0
	h = ar - 16
	m.G0 = h
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < z {
		goto j
	}
	H = 21
k:
	switch H + -20 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	as = m.G0
	I = 16
	u = as - I
	m.G0 = u
	Fn1266(m, u, l1)
	a = m.M
	at = Fn1556(m, u, h+15, 1104852)
	a = m.M
	m.G0 = u + I
	n = at
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
d:
	m.G0 = h + 16
	return
f:
	ac = 0
	an = 8589934592
	if t != 0 {
		goto n
	}
	w = ac
	x = o
	y = an
e:
	Fn238(m, h, x, w, 10)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah != -1 {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	a4 = m.G0
	j = a4 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = j + 16
	if ai != 0 {
		goto p
	}
	aj = 1081800
q:
	if ai != 0 {
		goto r
	}
	ak = 38
s:
	a5 = Fn117(m, j+28, aj, ak)
	a = m.M
	if a5 == 0 {
		goto t
	}
	Fn131(m, 1107644, 55, j+47, 1107628, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1868(m, d)
	a = m.M
	n = ab
	goto b
u:
	a1 = m.G0
	Z = 16
	s = a1 - Z
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(s))) = 1102612
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(s)
	aa = Fn1273(m, 1060410, s+8)
	a = m.M
	m.G0 = s + Z
	if b == 0 {
		n = aa
		goto b
	}
	ab = aa
	goto g
v:
	aZ = m.G0
	Y = 32
	l = aZ - Y
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1103160
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	am = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(am)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(am)%64) | base.I64_extend_i32_u(l+4)
	a0 = Fn1273(m, 1049375, l+16)
	a = m.M
	m.G0 = l + Y
	n = a0
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = ax
	N = L << 5
	b = -1
	g = z
	d = z
w:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O < 0 {
		goto x
	}
	P = 21
y:
	switch P + -1 {
	case 0:
		goto z
	default:
	case 3:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	}
	aY = m.G0
	W = 16
	v = aY - W
	m.G0 = v
	Fn1266(m, v, i)
	a = m.M
	X = Fn1556(m, v, h+15, 1104900)
	a = m.M
	m.G0 = v + W
	if b < 1 {
		n = X
		goto b
	}
	ab = X
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1167(m, h, au)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C == -1 {
		n = B
		goto b
	}
	if A != 1 {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = C
	t = av
	o = B
	goto f
j:
	H = G ^ -2147483648
	goto k
F:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	aw = m.G0
	J = 32
	k = aw - J
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = (A+-1)&268435455 + D
	al = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(al)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(D)<<(uint(al)%64) | base.I64_extend_i32_u(k+4)
	K = Fn1273(m, 1049375, k+16)
	a = m.M
	m.G0 = k + J
	if C == 0 {
		n = K
		goto b
	}
	Fn1868(m, B)
	a = m.M
	n = K
	goto b
h:
	aW = m.G0
	V = 16
	r = aW - V
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(r))) = 1102612
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(r)
	aX = Fn1273(m, 1060390, r+8)
	a = m.M
	m.G0 = r + V
	n = aX
	goto b
G:
	if c != -1 {
		E = c
		t = e
		o = f
		goto f
	}
	goto h
a:
	U = N + -32
	if U != 0 {
		i = i + 32
		N = U
		b = c
		g = e
		d = f
		goto w
	}
	goto G
c:
	if b != -1 {
		goto u
	}
	Fn1167(m, h, i+16)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != -1 {
		goto H
	}
	n = S
	goto b
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if aU != 0 {
		c = b
		e = g
		f = d
		goto a
	}
	goto c
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM != 7 {
		c = b
		e = g
		f = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN != 35 {
		c = b
		e = g
		f = d
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aO != 98 {
		c = b
		e = g
		f = d
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if aP != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if aQ != 103 {
		c = b
		e = g
		f = d
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aR != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aS != 110 {
		c = b
		e = g
		f = d
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if aT == 116 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
D:
	aE = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aE != 7 {
		c = b
		e = g
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aF != 35 {
		c = b
		e = g
		f = d
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aG != 98 {
		c = b
		e = g
		f = d
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aH != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if aI != 103 {
		c = b
		e = g
		f = d
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aJ != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if aK != 110 {
		c = b
		e = g
		f = d
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if aL == 116 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
C:
	aB = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aB != 7 {
		c = b
		e = g
		f = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	aD = *(*int32)(unsafe.Add(a, uint32(R+3)))
	if aC^1734959651|(aD^1953392999) == 0 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
B:
	ay = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if ay != 7 {
		c = b
		e = g
		f = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+8)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q+3)))
	if az^1734959651|(aA^1953392999) == 0 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
A:
	a9 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	if a9 == 0 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
x:
	P = O ^ -2147483648
	goto y
H:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = T
	e = aV
	f = S
	goto a
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a2 != 45 {
		w = t
		x = o
		y = an
		goto e
	}
	ad = o + 1
	ao = 0
	ae = t + -1
	if ae == 0 {
		w = ac
		x = ad
		y = ao
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	a3 = base.B2i32(F == 43)
	if F == 43 {
		goto I
	}
	af = ad
J:
	if F == 43 {
		goto K
	}
	ag = ae
L:
	w = ag
	x = af
	y = ao
	goto e
I:
	af = o
	goto J
K:
	ag = t
	goto L
i:
	Fn1868(m, o)
	a = m.M
	goto d
o:
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	if ap == 0 {
		goto M
	}
	aq = y
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap | aq
	if E == 0 {
		goto d
	}
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	if E != 0 {
		goto i
	}
	goto d
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a6
	ba = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = ba
	a7 = Fn1554(m, j)
	a = m.M
	m.G0 = j + 48
	goto O
p:
	aj = 1081838
	goto q
r:
	ak = 29
	goto s
M:
	aq = 4294967296
	goto N
}
func Fn1174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, Z, k, y, z, aa, A, r, ab, u, ac, v, w, ad, x, ae int32
	var B, l, C, D, af, h, E, b, g, d, F, G, ag, ah, H, ai int32
	var I, aj, i, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, j, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, J, K, aP, c, e, f, L, aQ, N, p, aR, aS, O int32
	var s, P, aT, Q, n, aU, aV, R, q, S, T, o, U, V, W int32
	var X, aW, aX, aY, aZ, a0, Y int64
	t = 0
	Z = m.G0
	k = Z - 16
	m.G0 = k
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y < t {
		goto g
	}
	z = 21
h:
	switch z + -20 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	aa = m.G0
	A = 16
	r = aa - A
	m.G0 = r
	Fn1266(m, r, l1)
	a = m.M
	ab = Fn1556(m, r, k+15, 1104868)
	a = m.M
	m.G0 = r + A
	o = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
k:
	m.G0 = k + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto k
e:
	Fn1868(m, d)
	a = m.M
	o = T
	goto b
l:
	aV = m.G0
	R = 16
	q = aV - R
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(q))) = 1101356
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(q)
	S = Fn1273(m, 1060410, q+8)
	a = m.M
	m.G0 = q + R
	if b == 0 {
		o = S
		goto b
	}
	T = S
	goto e
m:
	aT = m.G0
	Q = 32
	n = aT - Q
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1103316
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(Y)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(Y)%64) | base.I64_extend_i32_u(n+4)
	aU = Fn1273(m, 1049375, n+16)
	a = m.M
	m.G0 = n + Q
	o = aU
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = af
	E = D << 5
	b = -1
	g = t
	d = t
n:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F < 0 {
		goto o
	}
	G = 21
p:
	switch G + -1 {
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
	aS = m.G0
	O = 16
	s = aS - O
	m.G0 = s
	Fn1266(m, s, h)
	a = m.M
	P = Fn1556(m, s, k+15, 1104964)
	a = m.M
	m.G0 = s + O
	if b < 1 {
		o = P
		goto b
	}
	T = P
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1167(m, k, ac)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == -1 {
		o = v
		goto b
	}
	if u != 1 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = w
	V = ad
	W = v
	goto d
g:
	z = y ^ -2147483648
	goto h
w:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	ae = m.G0
	B = 32
	l = ae - B
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = (u+-1)&268435455 + x
	X = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(X)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(x)<<(uint(X)%64) | base.I64_extend_i32_u(l+4)
	C = Fn1273(m, 1049375, l+16)
	a = m.M
	m.G0 = l + B
	if w == 0 {
		o = C
		goto b
	}
	Fn1868(m, v)
	a = m.M
	o = C
	goto b
f:
	aQ = m.G0
	N = 16
	p = aQ - N
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(p))) = 1101356
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(p)
	aR = Fn1273(m, 1060390, p+8)
	a = m.M
	m.G0 = p + N
	o = aR
	goto b
x:
	if c != -1 {
		U = c
		V = e
		W = f
		goto d
	}
	goto f
a:
	L = E + -32
	if L != 0 {
		h = h + 32
		E = L
		b = c
		g = e
		d = f
		goto n
	}
	goto x
c:
	if b != -1 {
		goto l
	}
	Fn1167(m, k, h+16)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K != -1 {
		goto y
	}
	o = J
	goto b
v:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az != 15 {
		c = b
		e = g
		f = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aA != 35 {
		c = b
		e = g
		f = d
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aB != 117 {
		c = b
		e = g
		f = d
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if aC != 110 {
		c = b
		e = g
		f = d
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if aD != 115 {
		c = b
		e = g
		f = d
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aE != 101 {
		c = b
		e = g
		f = d
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if aF != 114 {
		c = b
		e = g
		f = d
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if aG != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if aH != 97 {
		c = b
		e = g
		f = d
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aI != 108 {
		c = b
		e = g
		f = d
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aJ != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if aK != 122 {
		c = b
		e = g
		f = d
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	if aL != 97 {
		c = b
		e = g
		f = d
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if aM != 98 {
		c = b
		e = g
		f = d
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	if aN != 108 {
		c = b
		e = g
		f = d
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if aO != 101 {
		c = b
		e = g
		f = d
		goto a
	}
	goto c
u:
	aj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aj != 15 {
		c = b
		e = g
		f = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ak != 35 {
		c = b
		e = g
		f = d
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if al != 117 {
		c = b
		e = g
		f = d
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if am != 110 {
		c = b
		e = g
		f = d
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if an != 115 {
		c = b
		e = g
		f = d
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ao != 101 {
		c = b
		e = g
		f = d
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if ap != 114 {
		c = b
		e = g
		f = d
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if aq != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if ar != 97 {
		c = b
		e = g
		f = d
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if as != 108 {
		c = b
		e = g
		f = d
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if at != 105 {
		c = b
		e = g
		f = d
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if au != 122 {
		c = b
		e = g
		f = d
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	if av != 97 {
		c = b
		e = g
		f = d
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if aw != 98 {
		c = b
		e = g
		f = d
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	if ax != 108 {
		c = b
		e = g
		f = d
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if ay == 101 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
t:
	ai = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ai != 15 {
		c = b
		e = g
		f = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aZ = *(*int64)(unsafe.Add(a, uint32(I)))
	a0 = *(*int64)(unsafe.Add(a, uint32(I+7)))
	if aZ^7019267274287510819|(a0^7308324466120551521) == 0 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ah != 15 {
		c = b
		e = g
		f = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aX = *(*int64)(unsafe.Add(a, uint32(H)))
	aY = *(*int64)(unsafe.Add(a, uint32(H+7)))
	if aX^7019267274287510819|(aY^7308324466120551521) == 0 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
r:
	aW = *(*int64)(unsafe.Add(a, uint32(h+8)))
	if aW == 0 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if ag == 0 {
		goto c
	}
	c = b
	e = g
	f = d
	goto a
o:
	G = F ^ -2147483648
	goto p
y:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = K
	e = aP
	f = J
	goto a
}
func Fn1176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ck, b, aR, cl, r, cm, h, cn, co, aS, cp, aT, cq, aU, cr, cs int32
	var B, ct, cu, cv, cw, d, cx, U, cy, cz, cA, cB, aV, cC, cD, cE int32
	var C, cF, aW, aX, s, cG, cH, cI, cJ, e, cK, V, cL, cM, cN, cO int32
	var aY, cP, cQ, cR, D, cS, ak, aZ, q, cT, a0, cU, t, cV, i, cW int32
	var cX, a1, cY, a2, cZ, a3, c0, c1, E, c2, a4, a5, c3, u, c4, j int32
	var c5, c6, a6, c7, a7, c8, a8, c9, da, F, a9, db, v, dc, k, dd int32
	var de, ba, df, bb, dg, bc, dh, di, G, bd, dj, w, dk, l, dl, dm int32
	var be, dn, bf, do, bg, dp, dq, H, dr, f, al, bh, bi, bj, bk, bl int32
	var bm, bn, ds, dt, bo, am, bp, bq, br, bs, bt, du, an, bu, dv, bv int32
	var dw, ao, dx, dy, ap, aq, bw, bx, dz, x, dA, n, dB, dC, by, dD int32
	var bz, dE, bA, dF, dG, dH, g, ar, bB, bC, bD, bE, bF, bG, bH, dI int32
	var dJ, bI, as, bJ, bK, bL, bM, bN, dK, at, bO, dL, bP, dM, au, dN int32
	var dO, av, bQ, I, bR, dP, y, dQ, o, dR, dS, bS, dT, bT, dU, bU int32
	var dV, dW, J, bV, bW, z, dX, aw, bX, bY, dY, A, dZ, p, d0, d1 int32
	var bZ, d2, b0, d3, b1, d4, d5, K, c int32
	var b2, d6, L, ax, W, b3, ay, d7, d8, d9, ea, eb, ec, ed, ee, b4 int64
	var ef, N, az, X, b5, aA, eg, eh, ei, b6, ej, O, aB, Y, b7, aC int64
	var ek, el, em, b8, en, P, aD, Z, b9, aE, eo, ep, eq, ca, er, Q int64
	var aF, aa, cb, aG, es, et, eu, aH, ab, cc, aI, ac, ad, ev, aJ, cd int64
	var ew, R, aK, ae, ce, aL, ex, af, cf, aM, ag, ah, ey, ez, eA, cg int64
	var eB, S, aN, ai, ch, aO, eC, eD, eE, eF, ci, eG, T, aP, aj, cj int64
	var aQ, eH, eI, eJ int64
	_, _, _, _, _, _, _, _ = cn, cW, c5, dd, dl, dB, dR, d0
	ck = m.G0
	b = ck - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aR = 16
	cl = m.G0
	r = cl - aR
	m.G0 = r
	cm = *(*int32)(unsafe.Add(a, uint32(b+aR)))
	h = *(*int32)(unsafe.Add(a, uint32(cm)))
	b2 = *(*int64)(unsafe.Add(a, _consts[21]))
	if b2 != 0 {
		ay = b2
		goto i
	}
	d6 = *(*int64)(unsafe.Add(a, _consts[22]))
	L = d6
j:
	if L == -1 {
		goto k
	}
	cn = 0
	ax = L + 1
	W = *(*int64)(unsafe.Add(a, _consts[22]))
	co = base.B2i32(W == L)
	if W == L {
		goto l
	}
	b3 = W
m:
	*(*int64)(unsafe.Add(a, _consts[22])) = b3
	if co == 0 {
		L = W
		goto j
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = ax
	ay = ax
i:
	d7 = *(*int64)(unsafe.Add(a, uint32(h)))
	if ay == d7 {
		goto n
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(aS)
	if aS != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = ay
p:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	Fn1703(m, b+8, r+8, 1105100, 1)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aU
	if aU != 0 {
		goto q
	}
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
q:
	m.G0 = r + 16
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cs == 255 {
		goto r
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	B = Fn1864(m, 20)
	a = m.M
	if B != 0 {
		goto s
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b3 = ax
	goto m
n:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aT == -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT + 1
	goto p
a:
	m.G0 = b + 32
	return c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	ct = 256
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = m.G0
	d = cw - 16
	m.G0 = d
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cx == 1 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cy == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	Fn1734(m, d, d+8, 1105101, 1)
	a = m.M
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cz == 255 {
		goto d
	}
	ea = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ea
	cA = Fn1550(m, d+8)
	a = m.M
	C = cA
b:
	m.G0 = d + 16
	if C != 0 {
		c = C
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cF != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	aW = b + 16
	aX = 0
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto w
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c = B
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto x
u:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cB)
	aV = Fn1159(m, U, 1101884, 4)
	a = m.M
	if aV != 0 {
		C = aV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	Fn1734(m, d, d+8, 1105116, 1)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cC != 255 {
		eb = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = eb
		cD = Fn1550(m, d+8)
		a = m.M
		C = cD
		goto b
	}
	cE = Fn1159(m, U, cu, cv)
	a = m.M
	C = cE
	goto b
v:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cJ = m.G0
	e = cJ - 16
	m.G0 = e
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cK == 1 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cL == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	Fn1734(m, e, e+8, 1105101, 1)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cM == 255 {
		goto e
	}
	ed = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ed
	cN = Fn1550(m, e+8)
	a = m.M
	D = cN
c:
	m.G0 = e + 16
	if D != 0 {
		c = D
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cS != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cT == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	a0 = 16
	cU = m.G0
	t = cU - a0
	m.G0 = t
	cV = *(*int32)(unsafe.Add(a, uint32(b+a0)))
	i = *(*int32)(unsafe.Add(a, uint32(cV)))
	b4 = *(*int64)(unsafe.Add(a, _consts[21]))
	if b4 != 0 {
		aA = b4
		goto A
	}
	ef = *(*int64)(unsafe.Add(a, _consts[22]))
	N = ef
B:
	if N == -1 {
		goto C
	}
	cW = 0
	az = N + 1
	X = *(*int64)(unsafe.Add(a, _consts[22]))
	cX = base.B2i32(X == N)
	if X == N {
		goto D
	}
	b5 = X
E:
	*(*int64)(unsafe.Add(a, _consts[22])) = b5
	if cX == 0 {
		N = X
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = az
	aA = az
A:
	eg = *(*int64)(unsafe.Add(a, uint32(i)))
	if aA == eg {
		goto F
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(a1)
	if a1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = aA
H:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	Fn1703(m, b+8, t+8, 1105101, 1)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a3
	if a3 != 0 {
		goto I
	}
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
I:
	m.G0 = t + 16
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c1 == 255 {
		goto f
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b+16)))
	E = Fn1864(m, 20)
	a = m.M
	if E != 0 {
		goto J
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c = s
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aX
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cG
	ec = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(s))) = ec
	goto K
y:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cO)
	aY = Fn1159(m, V, 1101888, 7)
	a = m.M
	if aY != 0 {
		D = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	Fn1734(m, e, e+8, 1105116, 1)
	a = m.M
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cP != 255 {
		ee = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ee
		cQ = Fn1550(m, e+8)
		a = m.M
		D = cQ
		goto c
	}
	cR = Fn1159(m, V, cH, cI)
	a = m.M
	D = cR
	goto c
g:
	aw = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if bX&65280 == aw {
		c = aw
		goto a
	}
	if bX&1 != 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bY = 16
	dY = m.G0
	A = dY - bY
	m.G0 = A
	dZ = *(*int32)(unsafe.Add(a, uint32(b+bY)))
	p = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ci = *(*int64)(unsafe.Add(a, _consts[21]))
	if ci != 0 {
		aQ = ci
		goto L
	}
	eG = *(*int64)(unsafe.Add(a, _consts[22]))
	T = eG
M:
	if T == -1 {
		goto N
	}
	d0 = 0
	aP = T + 1
	aj = *(*int64)(unsafe.Add(a, _consts[22]))
	d1 = base.B2i32(aj == T)
	if aj == T {
		goto O
	}
	cj = aj
P:
	*(*int64)(unsafe.Add(a, _consts[22])) = cj
	if d1 == 0 {
		T = aj
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = aP
	aQ = aP
L:
	eH = *(*int64)(unsafe.Add(a, uint32(p)))
	if aQ == eH {
		goto Q
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(d2)
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(bZ)
	if bZ != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	Fn1703(m, b+8, A+8, 1105084, 1)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b1 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b1
	if b1 != 0 {
		goto T
	}
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(d4)
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
T:
	m.G0 = A + 16
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d5 == 255 {
		c = 0
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b+16)))
	K = Fn1864(m, 20)
	a = m.M
	if K != 0 {
		goto U
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	bV = b + 16
	bW = 0
	z = Fn1864(m, 20)
	a = m.M
	if z != 0 {
		goto V
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c2 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c2)
	a4 = Fn1159(m, q, 1101895, 6)
	a = m.M
	if a4 != 0 {
		c = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	a5 = 16
	c3 = m.G0
	u = c3 - a5
	m.G0 = u
	c4 = *(*int32)(unsafe.Add(a, uint32(b+a5)))
	j = *(*int32)(unsafe.Add(a, uint32(c4)))
	b6 = *(*int64)(unsafe.Add(a, _consts[21]))
	if b6 != 0 {
		aC = b6
		goto W
	}
	ej = *(*int64)(unsafe.Add(a, _consts[22]))
	O = ej
X:
	if O == -1 {
		goto Y
	}
	c5 = 0
	aB = O + 1
	Y = *(*int64)(unsafe.Add(a, _consts[22]))
	c6 = base.B2i32(Y == O)
	if Y == O {
		goto Z
	}
	b7 = Y
aa:
	*(*int64)(unsafe.Add(a, _consts[22])) = b7
	if c6 == 0 {
		O = Y
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = aB
	aC = aB
W:
	ek = *(*int64)(unsafe.Add(a, uint32(j)))
	if aC == ek {
		goto ab
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(a6)
	if a6 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = aC
ad:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	Fn1703(m, b+8, u+8, 1105116, 1)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a8
	if a8 != 0 {
		goto ae
	}
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(c9)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
ae:
	m.G0 = u + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if da == 255 {
		goto af
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b+16)))
	F = Fn1864(m, 20)
	a = m.M
	if F != 0 {
		goto ag
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1598(m, 0, t+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b5 = az
	goto E
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a2 == -1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a2 + 1
	goto H
ai:
	c = E
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	goto ai
aj:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1598(m, 0, u+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	b7 = aB
	goto aa
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a7 == -1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7 + 1
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	a9 = 16
	db = m.G0
	v = db - a9
	m.G0 = v
	dc = *(*int32)(unsafe.Add(a, uint32(b+a9)))
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	b8 = *(*int64)(unsafe.Add(a, _consts[21]))
	if b8 != 0 {
		aE = b8
		goto ak
	}
	en = *(*int64)(unsafe.Add(a, _consts[22]))
	P = en
al:
	if P == -1 {
		goto am
	}
	dd = 0
	aD = P + 1
	Z = *(*int64)(unsafe.Add(a, _consts[22]))
	de = base.B2i32(Z == P)
	if Z == P {
		goto an
	}
	b9 = Z
ao:
	*(*int64)(unsafe.Add(a, _consts[22])) = b9
	if de == 0 {
		P = Z
		goto al
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = aD
	aE = aD
ak:
	eo = *(*int64)(unsafe.Add(a, uint32(k)))
	if aE == eo {
		goto ap
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(ba)
	if ba != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = aE
ar:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	Fn1703(m, b+8, v+8, 1105099, 1)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bc
	if bc != 0 {
		goto as
	}
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
as:
	m.G0 = v + 16
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if di == 255 {
		goto at
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b+16)))
	G = Fn1864(m, 20)
	a = m.M
	if G != 0 {
		goto au
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	c = F
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto av
aw:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1598(m, 0, v+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	b9 = aD
	goto ao
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bb == -1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bb + 1
	goto ar
at:
	if ak != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bd = 16
	dj = m.G0
	w = dj - bd
	m.G0 = w
	dk = *(*int32)(unsafe.Add(a, uint32(b+bd)))
	l = *(*int32)(unsafe.Add(a, uint32(dk)))
	ca = *(*int64)(unsafe.Add(a, _consts[21]))
	if ca != 0 {
		aG = ca
		goto ay
	}
	er = *(*int64)(unsafe.Add(a, _consts[22]))
	Q = er
az:
	if Q == -1 {
		goto aA
	}
	dl = 0
	aF = Q + 1
	aa = *(*int64)(unsafe.Add(a, _consts[22]))
	dm = base.B2i32(aa == Q)
	if aa == Q {
		goto aB
	}
	cb = aa
aC:
	*(*int64)(unsafe.Add(a, _consts[22])) = cb
	if dm == 0 {
		Q = aa
		goto az
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = aF
	aG = aF
ay:
	es = *(*int64)(unsafe.Add(a, uint32(l)))
	if aG == es {
		goto aD
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(be)
	if be != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = aG
aF:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	Fn1703(m, b+8, w+8, 1105117, 1)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = do + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bg
	if bg != 0 {
		goto aG
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(dp)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
aG:
	m.G0 = w + 16
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dq == 255 {
		goto g
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b+16)))
	H = Fn1864(m, 20)
	a = m.M
	if H != 0 {
		goto aH
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	c = G
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto aI
ax:
	aH = *(*int64)(unsafe.Add(a, uint32(aZ)))
	dr = m.G0
	f = dr - 64
	m.G0 = f
	if uint64(aH) < 10000 {
		ac = aH
		am = 20
		goto aJ
	}
	ab = aH
	al = 20
aK:
	bh = f + 16 + al
	bi = -4
	cc = 10000
	aI = base.I64_div_u_s(ab, cc)
	bj = base.I32_wrap_i64(ab - aI*cc)
	bk = 65535
	bl = 100
	bm = base.I32_div_u_s(bj&bk, bl)
	bn = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<(uint(bn)%32))+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(bh+bi))) = uint16(ds)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32((bj-bm*bl)&bk<<(uint(bn)%32))+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(bh+-2))) = uint16(dt)
	bo = al + bi
	if 99999999 < uint64(ab) {
		ab = aI
		al = bo
		goto aK
	}
	ac = aI
	am = bo
aJ:
	if uint64(ac) <= 99 {
		ad = ac
		an = am
		goto aL
	}
	bp = am + -2
	bq = base.I32_wrap_i64(ac)
	br = 65535
	bs = 100
	bt = base.I32_div_u_s(bq&br, bs)
	du = int32(*(*uint16)(unsafe.Add(a, uint32((bq-bt*bs)&br<<1)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(f+16+bp))) = uint16(du)
	ad = base.I64_extend_i32_u(bt)
	an = bp
aL:
	if uint64(ad) < 10 {
		goto aM
	}
	bu = an + -2
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)<<1)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(f+16+bu))) = uint16(dv)
	ao = bu
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = q
	Fn1734(m, f+8, f+60, f+16+ao, 20-ao)
	a = m.M
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dx == 255 {
		ap = 0
		goto aO
	}
	ev = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ev
	dy = Fn1550(m, f+16)
	a = m.M
	ap = dy
aO:
	m.G0 = f + 64
	if ap != 0 {
		c = ap
		goto a
	}
	if ak == 1 {
		goto h
	}
	aq = aZ + 8
	bw = ak<<3 + -8
aP:
	aJ = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bx = 16
	dz = m.G0
	x = dz - bx
	m.G0 = x
	dA = *(*int32)(unsafe.Add(a, uint32(b+bx)))
	n = *(*int32)(unsafe.Add(a, uint32(dA)))
	cd = *(*int64)(unsafe.Add(a, _consts[21]))
	if cd != 0 {
		aL = cd
		goto aQ
	}
	ew = *(*int64)(unsafe.Add(a, _consts[22]))
	R = ew
aR:
	if R == -1 {
		goto aS
	}
	dB = 0
	aK = R + 1
	ae = *(*int64)(unsafe.Add(a, _consts[22]))
	dC = base.B2i32(ae == R)
	if ae == R {
		goto aT
	}
	ce = ae
aU:
	*(*int64)(unsafe.Add(a, _consts[22])) = ce
	if dC == 0 {
		R = ae
		goto aR
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = aK
	aL = aK
aQ:
	ex = *(*int64)(unsafe.Add(a, uint32(n)))
	if aL == ex {
		goto aV
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(dD)
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(by)
	if by != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = aL
aX:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	Fn1703(m, b+8, x+8, 1105101, 1)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = dE + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bA
	if bA != 0 {
		goto aY
	}
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(dF)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
aY:
	m.G0 = x + 16
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dG != 255 {
		goto aZ
	}
	dH = m.G0
	g = dH - 64
	m.G0 = g
	if uint64(aJ) < 10000 {
		ag = aJ
		as = 20
		goto a0
	}
	af = aJ
	ar = 20
a1:
	bB = g + 16 + ar
	bC = -4
	cf = 10000
	aM = base.I64_div_u_s(af, cf)
	bD = base.I32_wrap_i64(af - aM*cf)
	bE = 65535
	bF = 100
	bG = base.I32_div_u_s(bD&bE, bF)
	bH = 1
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<(uint(bH)%32))+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(bB+bC))) = uint16(dI)
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32((bD-bG*bF)&bE<<(uint(bH)%32))+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(bB+-2))) = uint16(dJ)
	bI = ar + bC
	if 99999999 < uint64(af) {
		af = aM
		ar = bI
		goto a1
	}
	ag = aM
	as = bI
a0:
	if uint64(ag) <= 99 {
		ah = ag
		at = as
		goto a2
	}
	bJ = as + -2
	bK = base.I32_wrap_i64(ag)
	bL = 65535
	bM = 100
	bN = base.I32_div_u_s(bK&bL, bM)
	dK = int32(*(*uint16)(unsafe.Add(a, uint32((bK-bN*bM)&bL<<1)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(g+16+bJ))) = uint16(dK)
	ah = base.I64_extend_i32_u(bN)
	at = bJ
a2:
	if uint64(ah) < 10 {
		goto a3
	}
	bO = at + -2
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ah)<<1)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(g+16+bO))) = uint16(dL)
	au = bO
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = q
	Fn1734(m, g+8, g+60, g+16+au, 20-au)
	a = m.M
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dN == 255 {
		av = 0
		goto a5
	}
	ey = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ey
	dO = Fn1550(m, g+16)
	a = m.M
	av = dO
a5:
	m.G0 = g + 64
	if av != 0 {
		c = av
		goto a
	}
	bQ = bw + -8
	if bQ == 0 {
		goto h
	}
	aq = aq + 8
	bw = bQ
	goto aP
a6:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn1598(m, 0, w+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cb = aF
	goto aC
aD:
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bf == -1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bf + 1
	goto aF
a7:
	c = H
	goto a
aH:
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto a7
aM:
	bv = an + -1
	dw = base.I32_wrap_i64(ad) | 48
	*(*uint8)(unsafe.Add(a, uint32(f+16+bv))) = uint8(dw)
	ao = bv
	goto aN
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bR = 16
	dP = m.G0
	y = dP - bR
	m.G0 = y
	dQ = *(*int32)(unsafe.Add(a, uint32(b+bR)))
	o = *(*int32)(unsafe.Add(a, uint32(dQ)))
	cg = *(*int64)(unsafe.Add(a, _consts[21]))
	if cg != 0 {
		aO = cg
		goto a8
	}
	eB = *(*int64)(unsafe.Add(a, _consts[22]))
	S = eB
a9:
	if S == -1 {
		goto ba
	}
	dR = 0
	aN = S + 1
	ai = *(*int64)(unsafe.Add(a, _consts[22]))
	dS = base.B2i32(ai == S)
	if ai == S {
		goto bb
	}
	ch = ai
bc:
	*(*int64)(unsafe.Add(a, _consts[22])) = ch
	if dS == 0 {
		S = ai
		goto a9
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = aN
	aO = aN
a8:
	eC = *(*int64)(unsafe.Add(a, uint32(o)))
	if aO == eC {
		goto bd
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(bS)
	if bS != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = aO
bf:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	Fn1703(m, b+8, y+8, 1105117, 1)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bU = dU + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
	if bU != 0 {
		goto bg
	}
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(dV)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
bg:
	m.G0 = y + 16
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dW == 255 {
		goto g
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	J = Fn1864(m, 20)
	a = m.M
	if J != 0 {
		goto bh
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b+16)))
	I = Fn1864(m, 20)
	a = m.M
	if I != 0 {
		goto bi
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn1598(m, 0, x+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ce = aK
	goto aU
aV:
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bz == -1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bz + 1
	goto aX
a3:
	bP = at + -1
	dM = base.I32_wrap_i64(ah) | 48
	*(*uint8)(unsafe.Add(a, uint32(g+16+bP))) = uint8(dM)
	au = bP
	goto a4
bk:
	c = I
	goto a
bi:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto bk
bl:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn1598(m, 0, y+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ch = aN
	goto bc
bd:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bT == -1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bT + 1
	goto bf
bm:
	c = J
	goto a
bh:
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	goto bm
bn:
	c = z
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bW
	dX = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dX
	eF = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(z))) = eF
	goto bn
bo:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn1598(m, 0, A+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cj = aP
	goto P
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b0 == -1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b0 + 1
	goto S
bp:
	c = K
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	goto bp
}
func Fn1181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aT, b, ak, al, aU, am, D, aV, aW, E, an, r, s, aX, aY, k int32
	var ao, F, t, aZ, T, w, f, c, ap, U, g, G, H, I, aq, a0 int32
	var a1, V, a2, W, ar, as, a3, J, X, at, a4, Y, a5, Z, a6, aa int32
	var x, K, a7, au, y, a8, a9, av, ba, aw, n, bb, ax, u, bc, bd int32
	var z, j, h, ay, ab, i, L, N, O, az, be, bf, ac, bg, ad, aA int32
	var aB, bh, P, ae, aC, bi, af, bj, ag, bk, ah, A, Q, bl, aD, B int32
	var bm, bn, aE, bo, aF, o, bp, bq, l, aG, R, v, br, ai, aH, aI int32
	var aJ, aK, S, aL, bs, bt, bu, bv, aM, aN, aO, aP, aj, aQ, bw, C int32
	var bx, p, d, by, bz, aR, bA, q, e, bB, bC, aS int64
	aT = m.G0
	b = aT - 48
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak < 0 {
		goto u
	}
	al = 21
v:
	switch al + -12 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	aU = m.G0
	am = 16
	D = aU - am
	m.G0 = D
	Fn1266(m, D, l1)
	a = m.M
	aV = Fn1556(m, D, b+47, 1103980)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = D + am
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV
d:
	m.G0 = b + 48
	return
A:
	Fn1632(m, 16, 4)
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
C:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn34(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai < 0 {
		goto G
	}
	aH = 21
H:
	switch aH {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto I
	case 14:
		goto J
	case 17, 19:
		goto K
	case 20:
		goto L
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 0 {
		goto M
	}
	aK = aJ
	S = aI
N:
	Fn1061(m, S)
	a = m.M
	Fn1061(m, S+16)
	a = m.M
	aL = aK + -1
	if aL != 0 {
		aK = aL
		S = S + 32
		goto N
	}
M:
	if ai == 0 {
		goto e
	}
	C = aI
f:
	Fn1867(m, C)
	a = m.M
e:
	goto d
z:
	z = b + 12
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto o
	}
	ay = h + -7
	if uint32(h) < uint32(ay) {
		goto O
	}
	ab = ay
P:
	i = 0
Q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	N = base.I32_extend8_s(L)
	if N < 0 {
		goto R
	}
	if ((j+3)&-4-j-i)&3 != 0 {
		goto S
	}
	if uint32(ab) <= uint32(i) {
		A = i
		goto p
	}
	O = i
T:
	az = j + O
	be = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	if (be|bf)&-2139062144 != 0 {
		A = O
		goto p
	}
	ac = O + 8
	if uint32(ac) < uint32(ab) {
		O = ac
		goto T
	}
	A = ac
p:
	if uint32(h) <= uint32(A) {
		B = A
		goto g
	}
	Q = A
U:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(j+Q))))
	if bl < 0 {
		B = Q
		goto g
	}
	aD = Q + 1
	if h != aD {
		Q = aD
		goto U
	}
o:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
V:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bm != 1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	bn = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bn)
	aE = b + 24
	bo = m.G0
	aF = 48
	o = bo - aF
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1103980
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 47
	bB = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bC
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aS)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aS)%64) | base.I64_extend_i32_u(o+16)
	bp = Fn1553(m, 1049406, o+32)
	a = m.M
	m.G0 = o + aF
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp
	goto c
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = b + 24
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto q
	}
	ap = c + -7
	if uint32(c) < uint32(ap) {
		goto X
	}
	U = ap
Y:
	g = 0
Z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	H = base.I32_extend8_s(G)
	if H < 0 {
		goto aa
	}
	if ((f+3)&-4-f-g)&3 != 0 {
		goto ab
	}
	if uint32(U) <= uint32(g) {
		x = g
		goto r
	}
	I = g
ac:
	aq = f + I
	a0 = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if (a0|a1)&-2139062144 != 0 {
		x = I
		goto r
	}
	V = I + 8
	if uint32(V) < uint32(U) {
		I = V
		goto ac
	}
	x = V
r:
	if uint32(c) <= uint32(x) {
		y = x
		goto h
	}
	K = x
ad:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f+K))))
	if a7 < 0 {
		y = K
		goto h
	}
	au = K + 1
	if c != au {
		K = au
		goto ad
	}
q:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a8 != 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	a9 = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a9)
	av = b + 24
	ba = m.G0
	aw = 48
	n = ba - aw
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1103980
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 47
	by = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bz
	aR = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aR)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aR)%64) | base.I64_extend_i32_u(n+16)
	bb = Fn1553(m, 1049406, n+32)
	a = m.M
	m.G0 = n + aw
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	if T == ax {
		goto d
	}
	Fn1868(m, f)
	a = m.M
	goto d
x:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
	goto c
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(r) < 12 {
		goto ah
	}
	s = Fn1865(m, 16)
	a = m.M
	if s == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s | 3
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto d
u:
	al = ak ^ -2147483648
	goto v
ah:
	if r == 0 {
		goto ai
	}
	base.MemoryCopy(m, b+24|1, E, r)
ai:
	aX = r<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aX)
	if an == 0 {
		goto s
	}
	Fn1868(m, E)
	a = m.M
	goto s
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < 12 {
		goto aj
	}
	F = Fn1865(m, k)
	a = m.M
	if F == 0 {
		goto E
	}
	if k == 0 {
		goto ak
	}
	base.MemoryCopy(m, F, ao, k)
ak:
	t = Fn1865(m, 16)
	a = m.M
	if t == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | 3
	goto c
aj:
	if k == 0 {
		goto al
	}
	base.MemoryCopy(m, l0+1, ao, k)
al:
	aZ = k<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aZ)
	goto c
X:
	U = 0
	goto Y
h:
	if uint32(y) < uint32(c) {
		g = y
		goto Z
	}
	goto q
ab:
	y = g + 1
	goto h
aa:
	p = 1103806595072
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	switch a2 + -2 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		d = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = d | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto ae
k:
	y = aa + 1
	goto h
i:
	Z = g + 2
	if uint32(c) <= uint32(Z) {
		d = 0
		goto a
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(f+Z))))
	if a6 <= -65 {
		aa = Z
		goto k
	}
	d = 2203318222848
	goto a
ap:
	X = int32(*(*int8)(unsafe.Add(a, uint32(f+as))))
	switch G + -240 {
	case 0:
		goto aq
	default:
	case 4:
		goto ar
	}
	if 2 < uint32((H+15)&255) {
		d = p
		goto a
	}
	if X < -64 {
		goto l
	}
	d = p
	goto a
as:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f+ar))))
	switch G + -224 {
	case 0:
		goto at
	default:
	case 13:
		goto au
	}
	if uint32((H+31)&255) < 12 {
		goto av
	}
	if H&-2 != -18 {
		d = p
		goto a
	}
	if J < -64 {
		goto i
	}
	d = p
	goto a
aw:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f+W))))
	if -65 < a3 {
		d = p
		goto a
	}
	aa = W
	goto k
ao:
	as = g + 1
	if uint32(as) < uint32(c) {
		goto ap
	}
	d = 0
	goto a
an:
	ar = g + 1
	if uint32(ar) < uint32(c) {
		goto as
	}
	d = 0
	goto a
am:
	W = g + 1
	if uint32(W) < uint32(c) {
		goto aw
	}
	d = 0
	goto a
au:
	if -97 < J {
		d = p
		goto a
	}
	goto i
at:
	if J&-32 == -96 {
		goto i
	}
	d = p
	goto a
av:
	if J < -64 {
		goto i
	}
	d = p
	goto a
l:
	at = g + 2
	if uint32(at) < uint32(c) {
		goto ax
	}
	d = 0
	goto a
ar:
	if -113 < X {
		d = p
		goto a
	}
	goto l
aq:
	if uint32((X+112)&255) < 48 {
		goto l
	}
	d = p
	goto a
ax:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f+at))))
	if !(a4 <= -65) {
		d = 2203318222848
		goto a
	}
	Y = g + 3
	if uint32(c) <= uint32(Y) {
		d = 0
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+Y))))
	if a5 < -64 {
		aa = Y
		goto k
	}
	d = 3302829850624
	goto a
af:
	if uint32(c) < 12 {
		goto ay
	}
	u = Fn1865(m, 16)
	a = m.M
	if u == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u | 3
t:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
	bA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto d
ay:
	if c == 0 {
		goto az
	}
	base.MemoryCopy(m, b+24|1, f, c)
az:
	bc = c<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bc)
	if T == 0 {
		goto t
	}
	Fn1868(m, f)
	a = m.M
	goto t
O:
	ab = 0
	goto P
g:
	if uint32(B) < uint32(h) {
		i = B
		goto Q
	}
	goto o
S:
	B = i + 1
	goto g
R:
	q = 1103806595072
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
	switch bg + -2 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
		e = q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = e | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto V
m:
	B = ah + 1
	goto g
j:
	ag = i + 2
	if uint32(h) <= uint32(ag) {
		e = 0
		goto b
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(j+ag))))
	if bk <= -65 {
		ah = ag
		goto m
	}
	e = 2203318222848
	goto b
aD:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(j+aB))))
	switch L + -240 {
	case 0:
		goto aE
	default:
	case 4:
		goto aF
	}
	if 2 < uint32((N+15)&255) {
		e = q
		goto b
	}
	if ae < -64 {
		goto n
	}
	e = q
	goto b
aG:
	P = int32(*(*int8)(unsafe.Add(a, uint32(j+aA))))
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
		e = q
		goto b
	}
	if P < -64 {
		goto j
	}
	e = q
	goto b
aK:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(j+ad))))
	if -65 < bh {
		e = q
		goto b
	}
	ah = ad
	goto m
aC:
	aB = i + 1
	if uint32(aB) < uint32(h) {
		goto aD
	}
	e = 0
	goto b
aB:
	aA = i + 1
	if uint32(aA) < uint32(h) {
		goto aG
	}
	e = 0
	goto b
aA:
	ad = i + 1
	if uint32(ad) < uint32(h) {
		goto aK
	}
	e = 0
	goto b
aI:
	if -97 < P {
		e = q
		goto b
	}
	goto j
aH:
	if P&-32 == -96 {
		goto j
	}
	e = q
	goto b
aJ:
	if P < -64 {
		goto j
	}
	e = q
	goto b
n:
	aC = i + 2
	if uint32(aC) < uint32(h) {
		goto aL
	}
	e = 0
	goto b
aF:
	if -113 < ae {
		e = q
		goto b
	}
	goto n
aE:
	if uint32((ae+112)&255) < 48 {
		goto n
	}
	e = q
	goto b
aL:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(j+aC))))
	if !(bi <= -65) {
		e = 2203318222848
		goto b
	}
	af = i + 3
	if uint32(h) <= uint32(af) {
		e = 0
		goto b
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(j+af))))
	if bj < -64 {
		ah = af
		goto m
	}
	e = 3302829850624
	goto b
W:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
		*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(l) < 12 {
		goto aM
	}
	R = Fn1865(m, l)
	a = m.M
	if R == 0 {
		goto B
	}
	if l == 0 {
		goto aN
	}
	base.MemoryCopy(m, R, aG, l)
aN:
	v = Fn1865(m, 16)
	a = m.M
	if v == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = v | 3
	goto c
aM:
	if l == 0 {
		goto aO
	}
	base.MemoryCopy(m, l0+1, aG, l)
aO:
	br = l<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(br)
	goto c
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aO == 0 {
		goto aP
	}
	aP = aO
	aj = aN
aQ:
	Fn1061(m, aj)
	a = m.M
	aQ = aP + -1
	if aQ != 0 {
		aP = aQ
		aj = aj + 16
		goto aQ
	}
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bw == 0 {
		goto e
	}
	C = aN
	goto f
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, aM)
	a = m.M
	C = aM
	goto f
J:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bu == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = bv
	goto f
I:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = bt
	goto f
G:
	aH = ai ^ -2147483648
	goto H
}
func Fn1186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, b, aX, n, u, P, v, Q, R, S, T, U, f, V, W, i int32
	var X, Y, D, Z, j, aa, ab, ac, aY, aZ, a0, g, w, ad, x, E int32
	var a1, a2, h, F, ae, a3, af, G, a4, a5, a6, a7, a8, ag, ah, ai int32
	var aj, k, ak, a9, al, ba, o, am, bb, bc, an, bd, y, H, p, z int32
	var ao, c, I, ap, aq, ar, as, A, at, be, bf, bg, bh, au, av, aw int32
	var ax, J, ay, bi, q, az, K, aA, bj, aB, d, L, aC, aD, aE, aF int32
	var B, aG, bk, bl, bm, bn, aH, aI, aJ, aK, N, aL, bo, r, aM, bp int32
	var aN, e, aO, l, aP, bq, aQ, br, s, aR, bs, bt, aS, bu, aT, C int32
	var bv, t int32
	var aU, bw, bx, O, aV int64
	_ = bj
	aW = m.G0
	b = aW - 48
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aX != -2147483628 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = 87381
	if uint32(u) < uint32(P) {
		goto l
	}
	v = P
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		T = 4
		goto n
	}
	R = v * 12
	S = Fn1865(m, R)
	a = m.M
	if S == 0 {
		goto o
	}
	T = S
n:
	U = 4
	f = n + u<<(uint(U)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	V = b + 24 | U
	W = 0
	i = n
	X = n
	Y = v
	D = W
	Z = W
	aU = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if i == f {
		ab = X
		ac = f
		goto q
	}
	j = i + 16
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa != -1 {
		goto r
	}
	ab = j
	ac = j
q:
	g = ab
	w = Y & -256
	ad = ac
	x = D
	O = aU
s:
	if w&255 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != a1 {
		goto g
	}
	a2 = m.G0
	h = a2 - 16
	m.G0 = h
	F = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = ae << 1
	if uint32(F) < uint32(af) {
		goto u
	}
	G = F
v:
	Fn433(m, h+F, ae, a3, G, 4, 12)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a4 != 1 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn34(m, 4, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 48
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto h
k:
	bu = m.G0
	aT = 16
	C = bu - aT
	m.G0 = C
	Fn1266(m, C, l1)
	a = m.M
	bv = Fn1556(m, C, b+47, 1104064)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = C + aT
	t = bv
	goto a
l:
	v = u
	goto m
y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = int32(uint32(f-g) >> 4)
	bj = base.B2i32(f == g)
	if f == g {
		goto z
	}
	aB = aA
	d = g
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L < 0 {
		goto B
	}
	aC = 21
C:
	switch aC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto D
	case 14:
		goto E
	case 17, 19:
		goto F
	case 20:
		goto G
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE == 0 {
		goto H
	}
	aF = aE
	B = aD
I:
	Fn1061(m, B)
	a = m.M
	Fn1061(m, B+16)
	a = m.M
	aG = aF + -1
	if aG != 0 {
		aF = aG
		B = B + 32
		goto I
	}
H:
	if L == 0 {
		goto b
	}
	r = aD
d:
	Fn1867(m, r)
	a = m.M
b:
	aM = aB + -1
	if aM != 0 {
		aB = aM
		d = d + 16
		goto A
	}
z:
	if Q != 0 {
		Fn1868(m, n)
		a = m.M
	}
	if f == g {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	bp = m.G0
	aN = 32
	e = bp - aN
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aA + x
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(aV)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(aV)%64) | base.I64_extend_i32_u(e+4)
	aO = Fn1273(m, 1049375, e+16)
	a = m.M
	m.G0 = e + aN
	if K == 0 {
		goto J
	}
	l = y
	aP = K
K:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aQ = 3
	if bq&aQ != aQ {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16843009
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = 72340172838076673
	s = br ^ 3
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aR + -1
	if aR != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if bs != 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(s+4)))
		Fn1868(m, bt)
		a = m.M
	}
	Fn1868(m, s)
	a = m.M
i:
	aS = aP + -1
	if aS != 0 {
		l = l + 12
		aP = aS
		goto K
	}
J:
	if H == 0 {
		t = aO
		goto a
	}
	Fn1868(m, y)
	a = m.M
	t = aO
	goto a
f:
	if f == p {
		goto L
	}
	ao = int32(uint32(f-p) >> 4)
	c = p
M:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I < 0 {
		goto N
	}
	ap = 21
O:
	switch ap {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto P
	case 14:
		goto Q
	case 17, 19:
		goto R
	case 20:
		goto S
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == 0 {
		goto T
	}
	as = ar
	A = aq
U:
	Fn1061(m, A)
	a = m.M
	Fn1061(m, A+16)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		A = A + 32
		goto U
	}
T:
	if I == 0 {
		goto c
	}
	q = aq
e:
	Fn1867(m, q)
	a = m.M
c:
	az = ao + -1
	if az != 0 {
		ao = az
		c = c + 16
		goto M
	}
L:
	if Q == 0 {
		t = z
		goto a
	}
	Fn1868(m, n)
	a = m.M
	t = z
	goto a
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != -1 {
		goto y
	}
	p = g
	z = y
	goto f
V:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		goto W
	}
	k = ai
	ak = aj
X:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = 3
	if a9&al != al {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16843009
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = 72340172838076673
	o = ba ^ 3
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am + -1
	if am != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if bb != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(o+4)))
		Fn1868(m, bc)
		a = m.M
	}
	Fn1868(m, o)
	a = m.M
j:
	an = ak + -1
	if an != 0 {
		k = k + 12
		ak = an
		goto X
	}
W:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd == 0 {
		p = j
		z = ah
		goto f
	}
	Fn1868(m, ai)
	a = m.M
	p = j
	z = ah
	goto f
r:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aY
	bw = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(V))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Fn1181(m, b+12, b+24)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aZ == 0 {
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = j
	w = a0
	ad = j
	x = D + 1
	O = bx
	goto s
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = a8 + E*12
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	i = ad
	X = g
	Y = w
	D = x
	Z = E + 1
	aU = O
	goto p
u:
	G = af
	goto v
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	m.G0 = h + 16
	goto g
S:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw == 0 {
		goto Y
	}
	ax = aw
	J = av
Z:
	Fn1061(m, J)
	a = m.M
	ay = ax + -1
	if ay != 0 {
		ax = ay
		J = J + 16
		goto Z
	}
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bi == 0 {
		goto c
	}
	q = av
	goto e
R:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, au)
	a = m.M
	q = au
	goto e
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bg == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = bh
	goto e
P:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = bf
	goto e
N:
	ap = I ^ -2147483648
	goto O
G:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ == 0 {
		goto aa
	}
	aK = aJ
	N = aI
ab:
	Fn1061(m, N)
	a = m.M
	aL = aK + -1
	if aL != 0 {
		aK = aL
		N = N + 16
		goto ab
	}
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bo == 0 {
		goto b
	}
	r = aI
	goto d
F:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1061(m, aH)
	a = m.M
	r = aH
	goto d
E:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = bn
	goto d
D:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = bl
	goto d
B:
	aC = L ^ -2147483648
	goto C
}
func Fn1236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, d, ay, az, e, b, aA, f int32
	var g int64
	h = m.G0
	c = h - 16
	m.G0 = c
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
a:
	Fn31(m, c+4, l1, l2)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = m.G0
	e = 32
	b = az - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1102052
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(66))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(348))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	aA = Fn1273(m, 1049341, b+16)
	a = m.M
	m.G0 = b + e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	if !(ax < f) {
		Fn1868(m, d)
		a = m.M
	}
b:
	m.G0 = c + 16
	return
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al != 111 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if am != 98 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if an != 115 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ao != 101 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ap != 114 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aq != 118 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ar != 97 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if as != 116 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if at != 105 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if au != 111 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if av != 110 {
		goto a
	}
	aw = 2304
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aw)
	goto b
g:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ab != 105 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ac != 110 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ad != 118 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ae != 97 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if af != 114 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ag != 105 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ah != 97 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ai != 110 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aj != 116 {
		goto a
	}
	ak = 2048
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ak)
	goto b
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if S != 116 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if T != 101 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if U != 109 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if V != 112 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if W != 111 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if X != 114 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if Y != 97 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if Z != 108 {
		goto a
	}
	aa = 1792
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aa)
	goto b
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E + -97 {
	case 0:
		goto i
	default:
		goto a
	case 13:
		goto j
	}
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u + -100 {
	case 0:
		goto k
	default:
		goto a
	case 14:
		goto l
	case 18:
		goto m
	}
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 112 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if j != 117 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if k != 114 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if l != 101 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch n + -100 {
	case 0:
		goto n
	default:
		goto a
	case 18:
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if r != 97 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if s != 108 {
		goto a
	}
	t = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(t)
	goto b
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if o != 101 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if p != 102 {
		goto a
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	goto b
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if B != 117 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if C != 110 {
		goto a
	}
	D = 1536
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
	goto b
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if y != 97 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if z != 108 {
		goto a
	}
	A = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	goto b
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v != 101 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if w != 102 {
		goto a
	}
	x = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L != 99 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if N != 116 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if O != 105 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if P != 111 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if Q != 110 {
		goto a
	}
	R = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(R)
	goto b
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 111 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 110 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 100 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 101 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J != 116 {
		goto a
	}
	K = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(K)
	goto b
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, au, b, av, c, y, P, r, aw, g, Q, ax, R, S, z, ay int32
	var az, aA, aB, aC, T, aD, A, U, s, aE, h, V, aF, W, X, B int32
	var aG, aH, aI, aJ, aK, j, t, Y, aL, aM, k, aN, Z, aO, aP, l int32
	var aQ, aa, aR, aS, ab, aT, ac, ad, C, D, aU, d, aV, aW, ae, aX int32
	var af, aY, E, F, aZ, ag, a0, a1, a2, a3, ah, a4, a5, n, a6, o int32
	var a7, a8, a9, ai, ba, G, aj, ak, bb, e, bc, bd, al, be, am, bf int32
	var H, I, bg, an, bh, bi, bj, bk, bl, bm, ao, bn, J, bo, i, ap int32
	var bp, aq, ar, K, bq, br, bs, bt, bu, bv, bw, p, q, as int32
	var bx, by, u, bz, bA, L, N, bB, bC, bD, f, O, at, bE, bF, v int64
	var w, bG, bH, bI, bJ int64
	var bK float64
	x = 0
	au = m.G0
	b = au - 32
	m.G0 = b
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(x)
	c = l1 + 12
	if av != 1 {
		goto u
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == -1 {
		j = y
		t = x
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != P {
		goto g
	}
	aw = m.G0
	g = aw - 16
	m.G0 = g
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = Q << 1
	S = 8
	if uint32(S) < uint32(R) {
		goto v
	}
	z = S
w:
	Fn28(m, g+4, Q, ax, z)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ay != 1 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	goto a
y:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b+8)))
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b+8)))
	p = Fn1864(m, 20)
	a = m.M
	if p != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	f = base.I64_extend_i32_u(j+-48) & 255
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if a7 != 1 {
		goto E
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	G = a8
i:
	aj = G + -48
	ak = aj & 255
	if uint32(ak) < 10 {
		goto F
	}
	bb = m.G0
	e = bb - 32
	m.G0 = e
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bc != 1 {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	H = bd
j:
	I = H & 255
	if I == 46 {
		goto H
	}
	if I == 69 {
		goto k
	}
	if I == 101 {
		goto k
	}
	if l2 == 0 {
		goto I
	}
	v = f
	w = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
d:
	m.G0 = e + 32
	goto a
J:
	aa = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if aR != aa {
		goto K
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	C = aa
	D = aS
l:
	if C == 0 {
		goto L
	}
	if uint32((D+-48)&255) < 10 {
		goto M
	}
L:
	u = 0
	aU = m.G0
	d = aU - 32
	m.G0 = d
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if aV != 1 {
		goto N
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	E = aW
m:
	F = E & 255
	if F == 46 {
		goto O
	}
	if F == 69 {
		goto n
	}
	if F == 101 {
		goto n
	}
	if l2 == 0 {
		goto P
	}
	L = u
	N = 1
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
e:
	m.G0 = d + 32
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	Z = b + 8
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto R
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if j&255 == 48 {
		goto J
	}
	if uint32((j+-49)&255) < 9 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	Y = b + 8
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto S
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	T = 24
	Fn1053(m, b+T, l1+T)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch aD + -254 {
	case 0:
		goto Q
	case 1:
		goto T
	default:
		goto A
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aC+r))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r + 1
	j = y
	t = r
	goto b
v:
	z = R
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	m.G0 = g + 16
	goto g
T:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == -1 {
		j = A
		t = x
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s != U {
		goto p
	}
	aE = m.G0
	h = aE - 16
	m.G0 = h
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = V << 1
	X = 8
	if uint32(X) < uint32(W) {
		goto U
	}
	B = X
V:
	Fn28(m, h+4, V, aF, B)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aG != 1 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, aH, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aK+s))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s + 1
	j = A
	t = s
	goto b
U:
	B = W
	goto V
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	m.G0 = h + 16
	goto p
X:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aN
	bx = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bx
	goto X
Y:
	as = l
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aQ
	by = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l))) = by
	goto Y
Z:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b+8)))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto aa
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ab = 24
	Fn1053(m, b+ab, l1+ab)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch aT + -254 {
	case 0:
		C = 0
		D = t
		goto l
	case 1:
	default:
		goto Z
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(ac)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ad)
	C = ad
	D = ac
	goto l
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	ah = b + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto ab
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto e
q:
	bA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	L = bA
	N = 0
	goto o
ad:
	bz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bz
	a2 = Fn1550(m, d+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	goto e
N:
	ae = 24
	Fn1053(m, d+ae, l1+ae)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch aX + -254 {
	case 0:
		E = 0
		goto m
	case 1:
	default:
		goto ad
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(af)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aY)
	E = af
	goto m
P:
	L = base.I64_reinterpret_f64(base.F64_convert_i64_u(u)) | int64(-9223372036854775807-1)
	N = 0
	goto o
n:
	ag = 0
	Fn1405(m, d+8, l1, l2, u, ag)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a0 == ag {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto e
O:
	Fn1404(m, d+8, l1, l2, u, 0)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 0 {
		goto ac
	}
	goto q
ae:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	bB = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bB
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto af
ag:
	Fn1407(m, b+8, l1, l2, f)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bv != 1 {
		goto ah
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto a
E:
	Fn1053(m, b+24, l1+24)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch a9 + -254 {
	case 0:
		G = 0
		goto i
	case 1:
	default:
		goto y
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(ai)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ba)
	G = ai
	goto i
F:
	if uint64(f) < 1844674407370955161 {
		goto ai
	}
	if f != 1844674407370955161 {
		goto r
	}
	if 5 < uint32(ak) {
		goto r
	}
ai:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bm)
	if bl != 1 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == -1 {
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if J != ao {
		goto s
	}
	bo = m.G0
	i = bo - 16
	m.G0 = i
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = ap << 1
	ar = 8
	if uint32(ar) < uint32(aq) {
		goto aj
	}
	K = ar
ak:
	Fn28(m, i+4, ap, bp, K)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bq != 1 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, br, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto d
t:
	bF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	v = bF
	w = 0
	goto c
an:
	bE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bE
	bj = Fn1550(m, e+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	goto d
G:
	al = 24
	Fn1053(m, e+al, l1+al)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	switch be + -254 {
	case 0:
		H = 0
		goto j
	case 1:
	default:
		goto an
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(am)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bf)
	H = am
	goto j
I:
	O = 0
	at = O - f
	if O <= at {
		goto ao
	}
	v = at
	w = 2
	goto c
k:
	an = 0
	Fn1405(m, e+8, l1, l2, f, an)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh == an {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto d
H:
	Fn1404(m, e+8, l1, l2, f, 0)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bg != 0 {
		goto am
	}
	goto t
ao:
	v = base.I64_reinterpret_f64(base.F64_convert_i64_u(f)) | int64(-9223372036854775807-1)
	w = O
	goto c
r:
	goto ag
f:
	f = f*10 + base.I64_extend_i32_u(aj)&255
	goto D
s:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bu+J))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J + 1
	goto f
aj:
	K = aq
	goto ak
al:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bt
	m.G0 = i + 16
	goto s
ah:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ap:
	as = p
	goto h
B:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto ap
aq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto aq
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, b, bf, bg, bh, ap, bi, h, bj, bk, bl, bm, aq, bn, B, c int32
	var ar, bo, bp, as, bq, J, br, r, at, bs, au, av, K, bt, bu, bv int32
	var bw, bx, by, d, C, L, aw, bz, bA, N, ax, O, bB, bC, P, ay int32
	var Q, bD, D, bE, bF, bG, bH, bI, bJ, bK, bL, az, y, bM, R, aA int32
	var bN, i, bO, bP, bQ, aB, bR, S, bS, s, aC, bT, aD, aE, T, bU int32
	var bV, bW, bX, bY, bZ, e, E, U, aF, b0, b1, V, aG, W, b2, b3 int32
	var X, aH, Y, b4, F, b5, b6, b7, b8, b9, ca, cb, cc, aI, z, cd int32
	var Z, aJ, ce, j, cf, cg, ch, aK, ci, aa, cj, t, aL, ck, aM, aN int32
	var ab, cl, cm, cn, co, cp, cq, f, G, ac, aO, cr, cs, ad, aP, ae int32
	var ct, cu, af, aQ, ag, cv, H, cw, cx, cy, cz, cA, cB, cC, cD, aR int32
	var A, cE, ah, aS, cF, k, cG, cH, cI, aT, cJ, ai, cK, u, aU, cL int32
	var aV, aW, aj, cM, cN, cO, cP, cQ, cR, cS, cT, aX, cU, ak, cV, v int32
	var aY, cW, aZ, a0, al, cX, cY, cZ, c0, c1, a1, c2, c3, c4, am, a2 int32
	var c5, l, c6, c7, an, a3, c8, n, c9, da, ao, a4, db, o, dc, dd int32
	var p, de, df, dg, dh, di, a5, dj, dk, x, dl, dm, a6, I, dn, q int32
	var do, dp, dq, dr, ds, g, dt, du, dv, dw, a7, w int32
	var dx, dy, dz, dA, dB, a8, dC, dD, dE, a9, dF, dG, dH, ba, dI, dJ int64
	var dK, bb, dL, dM, bc, dN, dO, bd, dP, dQ, dR, dS, dT, dU int64
	var dV, dW float64
	be = m.G0
	b = be - 64
	m.G0 = b
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bf != 1 {
		goto x
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	B = bg
o:
	c = l0 + 12
	ar = B & 255
	switch ar + -91 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto z
	case 11:
		goto A
	case 19:
		goto B
	case 25:
		goto C
	case 32:
		goto D
	default:
	}
	switch ar + -34 {
	case 0:
		goto E
	default:
	case 11:
		goto F
	}
z:
	if uint32((B+-48)&255) < 10 {
		goto G
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 10
	a5 = b + 48
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto H
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 64
	return w
a:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dv == 0 {
		goto I
	}
	a7 = g
J:
	w = a7
	goto b
G:
	Fn1244(m, b+16, l0, 1)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if dS != -1 {
		goto K
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = dm
	goto b
x:
	Fn1053(m, b+32, l0+24)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	switch bh + -254 {
	case 0:
		B = 0
		goto o
	case 1:
		goto L
	default:
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b+48)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(ap)
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bi)
	B = ap
	goto o
c:
	Fn1868(m, h)
	a = m.M
	goto p
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bm != 3 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.T0[bn].(func(*base.Module, int32))(m, aq)
	a = m.M
	goto c
O:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bk == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1868(m, bl)
	a = m.M
	Fn1868(m, h)
	a = m.M
	goto p
P:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bj {
	case 0:
		goto O
	case 1:
		goto N
	default:
		goto c
	}
M:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto P
Q:
	dd = m.G0
	p = dd - 16
	m.G0 = p
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	switch de {
	default:
	case 1:
		goto R
	case 2:
		goto S
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	df = 3
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(df)
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = dV
q:
	di = Fn1556(m, p, l1, l2)
	a = m.M
	m.G0 = p + 16
	g = di
	goto a
D:
	da = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(da)
	ao = 48
	a4 = b + ao
	db = m.G0
	o = db - ao
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l1
	dN = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dO
	bd = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bd)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bd)%64) | base.I64_extend_i32_u(o+16)
	dc = Fn1553(m, 1049437, o+32)
	a = m.M
	m.G0 = o + ao
	g = dc
	goto a
y:
	c7 = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(c7)
	an = 48
	a3 = b + an
	c8 = m.G0
	n = c8 - an
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	dL = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dM
	bc = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bc)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bc)%64) | base.I64_extend_i32_u(n+16)
	c9 = Fn1553(m, 1049437, n+32)
	a = m.M
	m.G0 = n + an
	g = c9
	goto a
E:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cT)
	if cS != 1 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX == -1 {
		goto d
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ak != aX {
		goto r
	}
	cV = m.G0
	v = cV - 16
	m.G0 = v
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = aY << 1
	a0 = 8
	if uint32(a0) < uint32(aZ) {
		goto T
	}
	al = a0
U:
	Fn28(m, v+4, aY, cW, al)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cX != 1 {
		goto V
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, cY, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cI)
	if cH != 1 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT == -1 {
		goto e
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != aT {
		goto s
	}
	cK = m.G0
	u = cK - 16
	m.G0 = u
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = aU << 1
	aW = 8
	if uint32(aW) < uint32(aV) {
		goto W
	}
	aj = aW
X:
	Fn28(m, u+4, aU, cL, aj)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cM != 1 {
		goto Y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, cN, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ch)
	if cg != 1 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK == -1 {
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa != aK {
		goto t
	}
	cj = m.G0
	t = cj - 16
	m.G0 = t
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = aL << 1
	aN = 8
	if uint32(aN) < uint32(aM) {
		goto Z
	}
	ab = aN
aa:
	Fn28(m, t+4, aL, ck, ab)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cl != 1 {
		goto ab
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, cm, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bQ)
	if bP != 1 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB == -1 {
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S != aB {
		goto u
	}
	bS = m.G0
	s = bS - 16
	m.G0 = s
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = aC << 1
	aE = 8
	if uint32(aE) < uint32(aD) {
		goto ac
	}
	T = aE
ad:
	Fn28(m, s+4, aC, bT, T)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bU != 1 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, bV, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bp)
	if bo != 1 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as == -1 {
		goto h
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if J != as {
		goto v
	}
	br = m.G0
	r = br - 16
	m.G0 = r
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = at << 1
	av = 8
	if uint32(av) < uint32(au) {
		goto af
	}
	K = av
ag:
	Fn28(m, r+4, at, bs, K)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bt != 1 {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, bu, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = m.G0
	d = by - 32
	m.G0 = d
	C = l0 + 12
	L = 1103532
	aw = 3
ai:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bA)
	if bz != 1 {
		goto aj
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == -1 {
		D = N
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O != ax {
		goto ak
	}
	Fn32(m, C)
	a = m.M
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bB+O))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O + 1
	D = N
i:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if D&255 == bE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 9
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bH = Fn1544(m, d+8, bF, bG)
	a = m.M
	y = bH
j:
	m.G0 = d + 32
	if y != 0 {
		w = y
		goto b
	}
	bM = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bM)
	R = 48
	aA = b + R
	bN = m.G0
	i = bN - R
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	dA = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dB
	a8 = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(a8)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(a8)%64) | base.I64_extend_i32_u(i+16)
	bO = Fn1553(m, 1049437, i+32)
	a = m.M
	m.G0 = i + R
	g = bO
	goto a
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bx+J))) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + 1
	goto h
af:
	K = au
	goto ag
ah:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	m.G0 = r + 16
	goto v
am:
	y = 0
	goto j
al:
	az = aw + -1
	if az != 0 {
		L = L + 1
		aw = az
		goto ai
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = Fn1544(m, d+8, bJ, bK)
	a = m.M
	y = bL
	goto j
ao:
	dz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dz
	bI = Fn1550(m, d+8)
	a = m.M
	y = bI
	goto j
aj:
	Fn1053(m, d+24, l0+24)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch bC + -254 {
	case 0:
		goto an
	case 1:
	default:
		goto ao
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if ay == -1 {
		D = P
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q != ay {
		goto ap
	}
	Fn32(m, C)
	a = m.M
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bD+Q))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + 1
	D = P
	goto i
g:
	bZ = m.G0
	e = bZ - 32
	m.G0 = e
	E = l0 + 12
	U = 1103535
	aF = 3
aq:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b1)
	if b0 != 1 {
		goto ar
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if aG == -1 {
		F = V
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W != aG {
		goto as
	}
	Fn32(m, E)
	a = m.M
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b2+W))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + 1
	F = V
k:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if F&255 == b5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 9
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b8 = Fn1544(m, e+8, b6, b7)
	a = m.M
	z = b8
l:
	m.G0 = e + 32
	if z != 0 {
		w = z
		goto b
	}
	cd = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cd)
	Z = 48
	aJ = b + Z
	ce = m.G0
	j = ce - Z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	dD = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dE
	a9 = 32
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(a9)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(a9)%64) | base.I64_extend_i32_u(j+16)
	cf = Fn1553(m, 1049437, j+32)
	a = m.M
	m.G0 = j + Z
	g = cf
	goto a
u:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bY+S))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + 1
	goto g
ac:
	T = aD
	goto ad
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bX
	m.G0 = s + 16
	goto u
au:
	z = 0
	goto l
at:
	aI = aF + -1
	if aI != 0 {
		U = U + 1
		aF = aI
		goto aq
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 5
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cc = Fn1544(m, e+8, ca, cb)
	a = m.M
	z = cc
	goto l
aw:
	dC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dC
	b9 = Fn1550(m, e+8)
	a = m.M
	z = b9
	goto l
ar:
	Fn1053(m, e+24, l0+24)
	a = m.M
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	switch b3 + -254 {
	case 0:
		goto av
	case 1:
	default:
		goto aw
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if aH == -1 {
		F = X
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Y != aH {
		goto ax
	}
	Fn32(m, E)
	a = m.M
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b4+Y))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + 1
	F = X
	goto k
f:
	cq = m.G0
	f = cq - 32
	m.G0 = f
	G = l0 + 12
	ac = 1103538
	aO = 4
ay:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cs)
	if cr != 1 {
		goto az
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if aP == -1 {
		H = ad
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != aP {
		goto aA
	}
	Fn32(m, G)
	a = m.M
aA:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ct+ae))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae + 1
	H = ad
m:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if H&255 == cw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 9
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cz = Fn1544(m, f+8, cx, cy)
	a = m.M
	A = cz
n:
	m.G0 = f + 32
	if A != 0 {
		w = A
		goto b
	}
	cE = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cE)
	ah = 48
	aS = b + ah
	cF = m.G0
	k = cF - ah
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	dG = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dH
	ba = 32
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ba)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ba)%64) | base.I64_extend_i32_u(k+16)
	cG = Fn1553(m, 1049437, k+32)
	a = m.M
	m.G0 = k + ah
	g = cG
	goto a
t:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cp+aa))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa + 1
	goto f
Z:
	ab = aM
	goto aa
ab:
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = co
	m.G0 = t + 16
	goto t
aC:
	A = 0
	goto n
aB:
	aR = aO + -1
	if aR != 0 {
		ac = ac + 1
		aO = aR
		goto ay
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 5
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cD = Fn1544(m, f+8, cB, cC)
	a = m.M
	A = cD
	goto n
aE:
	dF = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dF
	cA = Fn1550(m, f+8)
	a = m.M
	A = cA
	goto n
az:
	Fn1053(m, f+24, l0+24)
	a = m.M
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch cu + -254 {
	case 0:
		goto aD
	case 1:
	default:
		goto aE
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == -1 {
		H = af
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag != aQ {
		goto aF
	}
	Fn32(m, G)
	a = m.M
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cv+ag))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + 1
	H = af
	goto m
e:
	Fn1244(m, b, l0, 0)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)))
	if dI != -1 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = cR
	goto b
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cQ+ai))) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai + 1
	goto e
W:
	aj = aV
	goto X
Y:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP
	m.G0 = u + 16
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	Fn1248(m, b+32, c, l0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c2 == 2 {
		w = a1
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	c4 = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(c4)
	am = 48
	a2 = b + am
	c5 = m.G0
	l = c5 - am
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l1
	dJ = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dK
	bb = 32
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(bb)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(bb)%64) | base.I64_extend_i32_u(l+16)
	c6 = Fn1553(m, 1049437, l+32)
	a = m.M
	m.G0 = l + am
	g = c6
	goto a
r:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(c1+ak))) = uint8(cU)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + 1
	goto d
T:
	al = aZ
	goto U
V:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c0
	m.G0 = v + 16
	goto r
S:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dh = 2
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dQ
	goto q
R:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dP
	goto q
aG:
	g = x
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dk
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dj
	dl = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dl
	dR = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(x))) = dR
	goto aG
K:
	a6 = 16
	I = b + a6
	dn = m.G0
	q = dn - a6
	m.G0 = q
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	switch do {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	}
	dW = *(*float64)(unsafe.Add(a, uint32(I)+8))
	dp = 3
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dp)
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = dW
w:
	ds = Fn1556(m, q, l1, l2)
	a = m.M
	m.G0 = q + 16
	g = ds
	goto a
aI:
	dU = *(*int64)(unsafe.Add(a, uint32(I)+8))
	dr = 2
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dr)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dU
	goto w
aH:
	dT = *(*int64)(unsafe.Add(a, uint32(I)+8))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dq)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dT
	goto w
I:
	dw = Fn1544(m, g, dt, du)
	a = m.M
	Fn1867(m, g)
	a = m.M
	a7 = dw
	goto J
}
func Fn1253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, aK, o, v, aL, F, w, G, H, I, aM, J, K, x, aN int32
	var p, aO, f, y, L, aP, N, z, aQ, aR, aS, aT, aU, q, aV, aW int32
	var O, P, g, Q, aX, R, aY, i, S, aZ, a0, T, a1, a2, U, V int32
	var W, A, c, X, B, Y, Z, aa, ab, r, ac, a3, a4, a5, a6, ad int32
	var ae, af, ag, C, ah, a7, j, ai, a8, aj, ak, al, am, a9, s, k int32
	var an, ba, d, ao, D, ap, aq, ar, as, t, at, bb, bc, bd, be, au int32
	var av, aw, ax, E, ay, bf, l, az, bg, aA, e, bh, h, aB, bi, aC int32
	var bj, n, aD, bk, bl, aE, aF, bm, aG, u, bn int32
	var bo, bp, bq, aH, aI int64
	_ = ba
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK != -2147483628 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + o<<4
	F = 43690
	if uint32(o) < uint32(F) {
		goto m
	}
	w = F
n:
	if o != 0 {
		goto o
	}
	I = 8
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	Fn1254(m, b+40, b+8)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aM != 0 {
		goto g
	}
	J = b + 57
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if K == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x != aN {
		goto h
	}
	p = b + 28
	aO = m.G0
	f = aO - 16
	m.G0 = f
	y = 4
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N = L << 1
	if uint32(y) < uint32(N) {
		goto s
	}
	z = y
t:
	Fn433(m, f+y, L, aP, z, 8, 24)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aQ != 1 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn34(m, 8, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
l:
	bm = m.G0
	aG = 16
	u = bm - aG
	m.G0 = u
	Fn1266(m, u, l1)
	a = m.M
	bn = Fn1556(m, u, b+79, 1104080)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = u + aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	goto a
m:
	w = o
	goto n
o:
	G = w * 24
	H = Fn1865(m, G)
	a = m.M
	if H == 0 {
		goto v
	}
	I = H
	goto p
i:
	Fn1868(m, aF)
	a = m.M
	goto a
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = int32(uint32(s-k) >> 4)
	ba = base.B2i32(s == k)
	if s == k {
		goto x
	}
	d = k
	ao = an
y:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D < 0 {
		goto z
	}
	ap = 21
A:
	switch ap {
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
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar == 0 {
		goto F
	}
	as = ar
	t = aq
G:
	Fn1061(m, t)
	a = m.M
	Fn1061(m, t+16)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		t = t + 32
		goto G
	}
F:
	if D == 0 {
		goto b
	}
	l = aq
d:
	Fn1867(m, l)
	a = m.M
b:
	az = ao + -1
	if az != 0 {
		d = d + 16
		ao = az
		goto y
	}
x:
	if a9 != 0 {
		Fn1868(m, aj)
		a = m.M
	}
	if s == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	bg = m.G0
	aA = 32
	e = bg - aA
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an + am
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(aI)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(aI)%64) | base.I64_extend_i32_u(e+4)
	bh = Fn1273(m, 1049375, e+16)
	a = m.M
	m.G0 = e + aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	if ak == 0 {
		goto H
	}
	h = al + 8
	aB = ak
I:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aC = 3
	if bi&aC != aC {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16843009
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = 72340172838076673
	n = bj ^ 3
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD + -1
	if aD != 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if bk != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(n+4)))
		Fn1868(m, bl)
		a = m.M
	}
	Fn1868(m, n)
	a = m.M
j:
	aE = aB + -1
	if aE != 0 {
		h = h + 24
		aB = aE
		goto I
	}
H:
	if U == 0 {
		goto a
	}
	aF = al
	goto i
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W == A {
		goto J
	}
	c = A
	X = int32(uint32(W-A) >> 4)
K:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B < 0 {
		goto L
	}
	Y = 21
M:
	switch Y {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 0 {
		goto R
	}
	ab = aa
	r = Z
S:
	Fn1061(m, r)
	a = m.M
	Fn1061(m, r+16)
	a = m.M
	ac = ab + -1
	if ac != 0 {
		ab = ac
		r = r + 32
		goto S
	}
R:
	if B == 0 {
		goto c
	}
	j = Z
e:
	Fn1867(m, j)
	a = m.M
c:
	ai = X + -1
	if ai != 0 {
		c = c + 16
		X = ai
		goto K
	}
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a8 != 0 {
		aF = V
		goto i
	}
	goto a
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	aH = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	U = base.I32_wrap_i64(aH)
	if U != -1 {
		goto w
	}
	goto f
g:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 0 {
		goto T
	}
	g = O + 8
	Q = P
U:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	R = 3
	if aX&R != R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	i = aY ^ 3
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S + -1
	if S != 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn1868(m, a0)
		a = m.M
	}
	Fn1868(m, i)
	a = m.M
k:
	T = Q + -1
	if T != 0 {
		g = g + 24
		Q = T
		goto U
	}
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a1 == 0 {
		goto f
	}
	Fn1868(m, O)
	a = m.M
	goto f
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = aU + x*24
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(q))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(q)+9)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(J)+7))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 1
	Fn1254(m, b+40, b+8)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == 0 {
		goto q
	}
	goto g
s:
	z = N
	goto t
u:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aT
	m.G0 = f + 16
	goto h
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af == 0 {
		goto V
	}
	ag = af
	C = ae
W:
	Fn1061(m, C)
	a = m.M
	ah = ag + -1
	if ah != 0 {
		ag = ah
		C = C + 16
		goto W
	}
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 == 0 {
		goto c
	}
	j = ae
	goto e
P:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, ad)
	a = m.M
	j = ad
	goto e
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a5 == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = a6
	goto e
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3 == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = a4
	goto e
L:
	Y = B ^ -2147483648
	goto M
E:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aw == 0 {
		goto X
	}
	ax = aw
	E = av
Y:
	Fn1061(m, E)
	a = m.M
	ay = ax + -1
	if ay != 0 {
		ax = ay
		E = E + 16
		goto Y
	}
X:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf == 0 {
		goto b
	}
	l = av
	goto d
D:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1061(m, au)
	a = m.M
	l = au
	goto d
C:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = be
	goto d
B:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = bc
	goto d
z:
	ap = D ^ -2147483648
	goto A
}
func Fn1255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, b, ai, aj, ak, al, am, F, G, an, ao, i, ap, H, aq, ar int32
	var j, as, I, n, at, au, av, aw, J, ax, ay, l, K, az, t, aA int32
	var f, L, aB, N, O, u, aC, aD, aE, aF, aG, aH, aI, o, P, aJ int32
	var aK, Q, aL, aM, aN, aO, aP, aQ, v, aR, p, aS, g, w, R, aT int32
	var S, x, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, T, y, z, U int32
	var A, V, a3, q, r, h, a4, W, a5, a6, c, a7, a8, a9, X, ba int32
	var bb, bc, bd, s, Y, Z, be, B, bf, aa, ab, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, ac, br, d, C, ad, ae, bs, bt, bu, bv int32
	var af, bw, D, E, k, bx, by, bz, bA, ag int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	ah = m.G0
	b = ah - 112
	m.G0 = b
	Fn1147(m, b+24, l1)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ai != 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = aj
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
b:
	m.G0 = b + 112
	return
n:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ay)
	if ax != 1 {
		goto d
	}
	l = l1 + 12
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K == -1 {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if t != K {
		goto g
	}
	aA = m.G0
	f = aA - 16
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = L << 1
	O = 8
	if uint32(O) < uint32(N) {
		goto o
	}
	u = O
p:
	Fn28(m, f+4, L, aB, u)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != 1 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n = Fn1245(m, l1, b+111, 1103592)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if av == 0 {
		goto s
	}
	J = n
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto b
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ak != 1 {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if al != 91 {
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	F = am + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(F)
	if F&255 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24
	G = b + 64
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto v
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	H = b + 64
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto w
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	bB = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bB
	goto x
y:
	I = j
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	as = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	bC = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bC
	goto y
s:
	aw = Fn1544(m, n, at, au)
	a = m.M
	Fn1867(m, n)
	a = m.M
	J = aw
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	Fn1146(m, b+64, b+4)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aI != 0 {
		goto h
	}
	o = b + 72
	P = b + 64 | 1
z:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if aJ != 1 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1256(m, b+64, aK)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if Q != 255 {
		goto B
	}
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		V = y
		goto C
	}
	z = T
	U = y
D:
	Fn1077(m, z)
	a = m.M
	A = U + -1
	if A != 0 {
		z = z + 40
		U = A
		goto D
	}
	V = A
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a3 != 0 {
		Fn1868(m, T)
		a = m.M
	}
	q = -1
	r = V
	h = a2
E:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	W = 1
	a5 = a4 + W
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(a5)
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	Fn1147(m, c+4, l1)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a7 != W {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = a8
a:
	m.G0 = c + 32
	if q == -1 {
		goto G
	}
	if d == 0 {
		goto H
	}
	if r == 0 {
		goto I
	}
	C = h
	ad = r
J:
	Fn1077(m, C)
	a = m.M
	ae = ad + -1
	if ae != 0 {
		C = C + 40
		ad = ae
		goto J
	}
I:
	if q != 0 {
		D = h
		E = d
		goto e
	}
	k = d
i:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bz == 0 {
		goto K
	}
	ag = k
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	goto b
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aG+t))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = t + 1
	goto d
o:
	u = N
	goto p
q:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aF
	m.G0 = f + 16
	goto g
B:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(aP)
	bD = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != aR {
		goto j
	}
	p = b + 12
	aS = m.G0
	g = aS - 16
	m.G0 = g
	w = 4
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = R << 1
	if uint32(w) < uint32(S) {
		goto M
	}
	x = w
N:
	Fn433(m, g+w, R, aT, x, 8, 40)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aU != 1 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = aN
	r = aL
	h = aM
	goto E
j:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = aY + v*40
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(aZ)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 1
	Fn1146(m, b+64, b+4)
	a = m.M
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if a1 == 0 {
		goto z
	}
	goto h
M:
	x = S
	goto N
O:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aX
	m.G0 = g + 16
	goto j
F:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if a9 != 1 {
		goto P
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if X == 93 {
		goto Q
	}
	if X == 44 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 22
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bc = Fn1544(m, c+20, ba, bb)
	a = m.M
	d = bc
	goto a
k:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn1062(m, ab, br)
	a = m.M
	d = ac
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 22
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bq = Fn1544(m, c+20, bo, bp)
	a = m.M
	ac = bq
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bn = Fn1544(m, c+20, bl, bm)
	a = m.M
	d = bn
	goto a
R:
	aa = 12
	Fn1056(m, l1+aa)
	a = m.M
	Fn1147(m, c+aa, l1)
	a = m.M
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ab == 1 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if bg != 1 {
		goto f
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if bh&255 != 93 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bk = Fn1544(m, c+20, bi, bj)
	a = m.M
	ac = bk
	goto k
Q:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(s)
	if bd != 1 {
		d = s
		goto a
	}
	Y = l1 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		d = s
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B != Z {
		goto S
	}
	Fn32(m, Y)
	a = m.M
S:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bf+B))) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	d = s
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto b
e:
	Fn1868(m, D)
	a = m.M
	k = E
	goto i
G:
	if d == 0 {
		k = h
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bs {
	case 0:
		goto T
	case 1:
		goto U
	default:
		D = d
		E = h
		goto e
	}
c:
	D = d
	E = h
	goto e
U:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bv != 3 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.T0[bw].(func(*base.Module, int32))(m, af)
	a = m.M
	goto c
T:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1868(m, bu)
	a = m.M
	goto c
K:
	bA = Fn1544(m, k, bx, by)
	a = m.M
	Fn1867(m, k)
	a = m.M
	ag = bA
	goto L
}
func Fn1261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, b, ah, ai, aH, aj, D, aI, aJ, k, ak, E, t, aK, l, al int32
	var F, u, aL, x, i, e, am, T, f, G, H, I, an, aM, aN, U int32
	var aO, V, ao, ap, aP, J, W, aq, aQ, X, aR, Y, aS, Z, y, K int32
	var aT, ar, z, aU, aV, as, aW, at, p, aX, aY, n, au, L, v, aZ int32
	var A, j, g, av, aa, h, N, O, P, aw, a0, a1, ab, a2, ac, ax int32
	var ay, a3, Q, ad, az, a4, ae, a5, af, a6, ag, B, R, a7, aA, C int32
	var a8, a9, aB, ba, aC, q, bb, bc, o, aD, S, w, bd int32
	var r, c, be, bf, aE, s, d, bg, bh, aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah < 0 {
		goto p
	}
	ai = 21
q:
	switch ai + -12 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
	aH = m.G0
	aj = 16
	D = aH - aj
	m.G0 = D
	Fn1266(m, D, l1)
	a = m.M
	aI = Fn1556(m, D, b+47, 1103980)
	a = m.M
	m.G0 = D + aj
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
c:
	m.G0 = b + 48
	return
v:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn34(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn34(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn34(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn34(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = b + 12
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto l
	}
	av = g + -7
	if uint32(g) < uint32(av) {
		goto D
	}
	aa = av
E:
	h = 0
F:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	O = base.I32_extend8_s(N)
	if O < 0 {
		goto G
	}
	if ((j+3)&-4-j-h)&3 != 0 {
		goto H
	}
	if uint32(aa) <= uint32(h) {
		B = h
		goto m
	}
	P = h
I:
	aw = j + P
	a0 = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if (a0|a1)&-2139062144 != 0 {
		B = P
		goto m
	}
	ab = P + 8
	if uint32(ab) < uint32(aa) {
		P = ab
		goto I
	}
	B = ab
m:
	if uint32(g) <= uint32(B) {
		C = B
		goto d
	}
	R = B
J:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(j+R))))
	if a7 < 0 {
		C = R
		goto d
	}
	aA = R + 1
	if g != aA {
		R = aA
		goto J
	}
l:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 != 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	a9 = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a9)
	aB = b + 24
	ba = m.G0
	aC = 48
	q = ba - aC
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1103980
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 47
	bg = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bh
	aF = 32
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aF)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aF)%64) | base.I64_extend_i32_u(q+16)
	bb = Fn1553(m, 1049406, q+32)
	a = m.M
	m.G0 = q + aC
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	goto c
t:
	x = b + 12
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto n
	}
	am = e + -7
	if uint32(e) < uint32(am) {
		goto M
	}
	T = am
N:
	f = 0
O:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+f))))
	H = base.I32_extend8_s(G)
	if H < 0 {
		goto P
	}
	if ((i+3)&-4-i-f)&3 != 0 {
		goto Q
	}
	if uint32(T) <= uint32(f) {
		y = f
		goto o
	}
	I = f
R:
	an = i + I
	aM = *(*int32)(unsafe.Add(a, uint32(an+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if (aM|aN)&-2139062144 != 0 {
		y = I
		goto o
	}
	U = I + 8
	if uint32(U) < uint32(T) {
		I = U
		goto R
	}
	y = U
o:
	if uint32(e) <= uint32(y) {
		z = y
		goto e
	}
	K = y
S:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(i+K))))
	if aT < 0 {
		z = K
		goto e
	}
	ar = K + 1
	if e != ar {
		K = ar
		goto S
	}
n:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
T:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU != 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aV = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aV)
	as = b + 24
	aW = m.G0
	at = 48
	p = aW - at
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1103980
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 47
	be = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bf
	aE = 32
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aE)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aE)%64) | base.I64_extend_i32_u(p+16)
	aX = Fn1553(m, 1049406, p+32)
	a = m.M
	m.G0 = p + at
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	goto c
s:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
	goto c
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
	goto c
p:
	ai = ah ^ -2147483648
	goto q
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(k) < 12 {
		goto X
	}
	E = Fn1865(m, k)
	a = m.M
	if E == 0 {
		goto C
	}
	if k == 0 {
		goto Y
	}
	base.MemoryCopy(m, E, ak, k)
Y:
	t = Fn1865(m, 16)
	a = m.M
	if t == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | 3
	goto c
X:
	if k == 0 {
		goto Z
	}
	base.MemoryCopy(m, l0+1, ak, k)
Z:
	aK = k<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aK)
	goto c
V:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l) < 12 {
		goto aa
	}
	F = Fn1865(m, l)
	a = m.M
	if F == 0 {
		goto A
	}
	if l == 0 {
		goto ab
	}
	base.MemoryCopy(m, F, al, l)
ab:
	u = Fn1865(m, 16)
	a = m.M
	if u == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = u | 3
	goto c
aa:
	if l == 0 {
		goto ac
	}
	base.MemoryCopy(m, l0+1, al, l)
ac:
	aL = l<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	goto c
M:
	T = 0
	goto N
e:
	if uint32(z) < uint32(e) {
		f = z
		goto O
	}
	goto n
Q:
	z = f + 1
	goto e
P:
	r = 1103806595072
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	switch aO + -2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		c = r
	}
a:
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto T
h:
	z = Z + 1
	goto e
f:
	Y = f + 2
	if uint32(e) <= uint32(Y) {
		c = 0
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(i+Y))))
	if aS <= -65 {
		Z = Y
		goto h
	}
	c = 2203318222848
	goto a
ag:
	W = int32(*(*int8)(unsafe.Add(a, uint32(i+ap))))
	switch G + -240 {
	case 0:
		goto ah
	default:
	case 4:
		goto ai
	}
	if 2 < uint32((H+15)&255) {
		c = r
		goto a
	}
	if W < -64 {
		goto i
	}
	c = r
	goto a
aj:
	J = int32(*(*int8)(unsafe.Add(a, uint32(i+ao))))
	switch G + -224 {
	case 0:
		goto ak
	default:
	case 13:
		goto al
	}
	if uint32((H+31)&255) < 12 {
		goto am
	}
	if H&-2 != -18 {
		c = r
		goto a
	}
	if J < -64 {
		goto f
	}
	c = r
	goto a
an:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(i+V))))
	if -65 < aP {
		c = r
		goto a
	}
	Z = V
	goto h
af:
	ap = f + 1
	if uint32(ap) < uint32(e) {
		goto ag
	}
	c = 0
	goto a
ae:
	ao = f + 1
	if uint32(ao) < uint32(e) {
		goto aj
	}
	c = 0
	goto a
ad:
	V = f + 1
	if uint32(V) < uint32(e) {
		goto an
	}
	c = 0
	goto a
al:
	if -97 < J {
		c = r
		goto a
	}
	goto f
ak:
	if J&-32 == -96 {
		goto f
	}
	c = r
	goto a
am:
	if J < -64 {
		goto f
	}
	c = r
	goto a
i:
	aq = f + 2
	if uint32(aq) < uint32(e) {
		goto ao
	}
	c = 0
	goto a
ai:
	if -113 < W {
		c = r
		goto a
	}
	goto i
ah:
	if uint32((W+112)&255) < 48 {
		goto i
	}
	c = r
	goto a
ao:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(i+aq))))
	if !(aQ <= -65) {
		c = 2203318222848
		goto a
	}
	X = f + 3
	if uint32(e) <= uint32(X) {
		c = 0
		goto a
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(i+X))))
	if aR < -64 {
		Z = X
		goto h
	}
	c = 3302829850624
	goto a
U:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
		*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(n) < 12 {
		goto ap
	}
	L = Fn1865(m, n)
	a = m.M
	if L == 0 {
		goto y
	}
	if n == 0 {
		goto aq
	}
	base.MemoryCopy(m, L, au, n)
aq:
	v = Fn1865(m, 16)
	a = m.M
	if v == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = v | 3
	goto c
ap:
	if n == 0 {
		goto ar
	}
	base.MemoryCopy(m, l0+1, au, n)
ar:
	aZ = n<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aZ)
	goto c
D:
	aa = 0
	goto E
d:
	if uint32(C) < uint32(g) {
		h = C
		goto F
	}
	goto l
H:
	C = h + 1
	goto d
G:
	s = 1103806595072
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))))
	switch a2 + -2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
		d = s
	}
b:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = d | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto K
j:
	C = ag + 1
	goto d
g:
	af = h + 2
	if uint32(g) <= uint32(af) {
		d = 0
		goto b
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(j+af))))
	if a6 <= -65 {
		ag = af
		goto j
	}
	d = 2203318222848
	goto b
av:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(j+ay))))
	switch N + -240 {
	case 0:
		goto aw
	default:
	case 4:
		goto ax
	}
	if 2 < uint32((O+15)&255) {
		d = s
		goto b
	}
	if ad < -64 {
		goto k
	}
	d = s
	goto b
ay:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(j+ax))))
	switch N + -224 {
	case 0:
		goto az
	default:
	case 13:
		goto aA
	}
	if uint32((O+31)&255) < 12 {
		goto aB
	}
	if O&-2 != -18 {
		d = s
		goto b
	}
	if Q < -64 {
		goto g
	}
	d = s
	goto b
aC:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(j+ac))))
	if -65 < a3 {
		d = s
		goto b
	}
	ag = ac
	goto j
au:
	ay = h + 1
	if uint32(ay) < uint32(g) {
		goto av
	}
	d = 0
	goto b
at:
	ax = h + 1
	if uint32(ax) < uint32(g) {
		goto ay
	}
	d = 0
	goto b
as:
	ac = h + 1
	if uint32(ac) < uint32(g) {
		goto aC
	}
	d = 0
	goto b
aA:
	if -97 < Q {
		d = s
		goto b
	}
	goto g
az:
	if Q&-32 == -96 {
		goto g
	}
	d = s
	goto b
aB:
	if Q < -64 {
		goto g
	}
	d = s
	goto b
k:
	az = h + 2
	if uint32(az) < uint32(g) {
		goto aD
	}
	d = 0
	goto b
ax:
	if -113 < ad {
		d = s
		goto b
	}
	goto k
aw:
	if uint32((ad+112)&255) < 48 {
		goto k
	}
	d = s
	goto b
aD:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(j+az))))
	if !(a4 <= -65) {
		d = 2203318222848
		goto b
	}
	ae = h + 3
	if uint32(g) <= uint32(ae) {
		d = 0
		goto b
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(j+ae))))
	if a5 < -64 {
		ag = ae
		goto j
	}
	d = 3302829850624
	goto b
L:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843009
		*(*int64)(unsafe.Add(a, uint32(l0))) = 72340172838076673
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(o) < 12 {
		goto aE
	}
	S = Fn1865(m, o)
	a = m.M
	if S == 0 {
		goto w
	}
	if o == 0 {
		goto aF
	}
	base.MemoryCopy(m, S, aD, o)
aF:
	w = Fn1865(m, 16)
	a = m.M
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = w | 3
	goto c
aE:
	if o == 0 {
		goto aG
	}
	base.MemoryCopy(m, l0+1, aD, o)
aG:
	bd = o<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bd)
	goto c
}
func Fn1272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, ab, z, ac, ad, s, A, ae, w, af, j, B, ag int32
	var C, D, x, ah, ai, aj, ak, al, am, an, ao, E, c, ap, aq, ar int32
	var F, d, as, at, au, G, e, av, u, aw, ax, ay, az, H, aA, aB int32
	var aC, I, f, aD, aE, aF, J, g, aG, aH, aI, K, h, aJ, i, aK int32
	var aL, aM, aN, L, N, O, aO, k, P, l, v, y, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, q, aZ, r, a0 int32
	var Q, n, a1, a2, R, a3, a4, S, a5, a6, T, U, o, a7, a8, V int64
	var a9, ba, W, bb, bc, X, t, p, bd int64
	Y = m.G0
	b = Y - 80
	m.G0 = b
	Fn1147(m, b+56, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if Z != 1 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = aa
c:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
a:
	m.G0 = b + 80
	return
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if ab != 1 {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if z&255 != 45 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ad)
	if ac != 1 {
		goto e
	}
	s = l1 + 12
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A == -1 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != A {
		goto f
	}
	af = m.G0
	j = af - 16
	m.G0 = j
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	C = B << 1
	D = 8
	if uint32(D) < uint32(C) {
		goto k
	}
	x = D
l:
	Fn28(m, j+4, B, ag, x)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah != 1 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = base.I32_wrap_i64(t)
	if 5 < uint64(t) {
		goto o
	}
	switch N {
	default:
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
	}
	aR = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aR)
	goto a
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aM == 0 {
		goto u
	}
	L = i
v:
	r = L
	goto c
j:
	if uint32((z+-48)&255) < 10 {
		goto w
	}
	u = Fn1245(m, l1, b+79, 1100736)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ay == 0 {
		goto x
	}
	H = u
y:
	r = H
	goto c
e:
	Fn1244(m, b+56, l1, 0)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if Q != -1 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	r = am
	goto c
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(al+w))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w + 1
	goto e
k:
	x = C
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ak
	m.G0 = j + 16
	goto f
z:
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	switch base.I32_wrap_i64(Q) {
	default:
	case 1:
		goto A
	case 2:
		goto B
	}
	an = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ao = m.G0
	E = 48
	c = ao - E
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1100736
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	R = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(R)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(R)%64) | base.I64_extend_i32_u(c+16)
	ap = Fn1553(m, 1049437, c+32)
	a = m.M
	m.G0 = c + E
	i = ap
	goto b
B:
	if uint64(n) < 256 {
		t = n
		goto d
	}
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	au = m.G0
	G = 48
	e = au - G
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1100736
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 79
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a6
	T = 32
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(T)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(T)%64) | base.I64_extend_i32_u(e+16)
	av = Fn1553(m, 1049406, e+32)
	a = m.M
	m.G0 = e + G
	i = av
	goto b
A:
	if uint64(n) < 256 {
		t = n
		goto d
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ar = m.G0
	F = 48
	d = ar - F
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1100736
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a4
	S = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(S)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(S)%64) | base.I64_extend_i32_u(d+16)
	as = Fn1553(m, 1049406, d+32)
	a = m.M
	m.G0 = d + F
	i = as
	goto b
w:
	Fn1244(m, b+56, l1, 1)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if U != -1 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	r = aA
	goto c
x:
	az = Fn1544(m, u, aw, ax)
	a = m.M
	Fn1867(m, u)
	a = m.M
	H = az
	goto y
C:
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	switch base.I32_wrap_i64(U) {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	aB = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aC = m.G0
	I = 48
	f = aC - I
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1100736
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 79
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a8
	V = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(V)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(V)%64) | base.I64_extend_i32_u(f+16)
	aD = Fn1553(m, 1049437, f+32)
	a = m.M
	m.G0 = f + I
	i = aD
	goto b
E:
	if uint64(o) < 256 {
		t = o
		goto d
	}
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aI = m.G0
	K = 48
	h = aI - K
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1100736
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 79
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bc
	X = 32
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(X)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(X)%64) | base.I64_extend_i32_u(h+16)
	aJ = Fn1553(m, 1049406, h+32)
	a = m.M
	m.G0 = h + K
	i = aJ
	goto b
D:
	if uint64(o) < 256 {
		t = o
		goto d
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aF = m.G0
	J = 48
	g = aF - J
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1100736
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 79
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ba
	W = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(W)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(W)%64) | base.I64_extend_i32_u(g+16)
	aG = Fn1553(m, 1049406, g+32)
	a = m.M
	m.G0 = g + J
	i = aG
	goto b
u:
	aN = Fn1544(m, i, aK, aL)
	a = m.M
	Fn1867(m, i)
	a = m.M
	L = aN
	goto v
t:
	aW = 1280
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aW)
	goto a
s:
	aV = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aV)
	goto a
r:
	aU = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aU)
	goto a
q:
	aT = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aT)
	goto a
p:
	aS = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aS)
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(N)
	p = base.I64_extend_i32_u(int32(9)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p | base.I64_extend_i32_u(int32(1103864))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p | base.I64_extend_i32_u(int32(1103863))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p | base.I64_extend_i32_u(int32(1103862))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(int32(1103861))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(int32(1103860))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p | base.I64_extend_i32_u(int32(1063164))
	*(*int64)(unsafe.Add(a, uint32(b))) = p | base.I64_extend_i32_u(b+56)
	O = 1050163
	aO = m.G0
	k = aO - 16
	m.G0 = k
	P = 1
	if b&P == 0 {
		goto F
	}
	l = int32(uint32(b) >> 1)
	if l == 0 {
		y = P
		goto g
	}
	v = Fn1864(m, l)
	a = m.M
	if v == 0 {
		goto G
	}
	if l == 0 {
		y = v
		goto g
	}
	base.MemoryCopy(m, v, O, l)
	y = v
g:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
H:
	aP = Fn1554(m, k+4)
	a = m.M
	m.G0 = k + 16
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	goto a
G:
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn38(m, k+4, O, b)
	a = m.M
	goto H
I:
	r = q
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aX
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aZ
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bd
	goto I
}
func Fn1286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bw, b, bx, k, by, al, bz, l, bA, d, bB, bC, am, bD, an, bE int32
	var ao, bF, bG, s, bH, ap, aq, bI, n, bJ, e, bK, bL, ar, bM, as int32
	var bN, at, bO, bP, t, bQ, bR, T, au, bS, o, bT, f, bU, bV, av int32
	var bW, aw, bX, ax, bY, bZ, u, E, ay, b0, p, b1, g, b2, b3, az int32
	var b4, aA, b5, aB, b6, b7, v, aC, aD, w, aE, j, aF, F, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, U, aP, aQ, aR, b8, b9, ca, cb, cc int32
	var cd, ce, aS, aT, V, G, W, X, cf, Y, aU, H, aV, aW, cg, I int32
	var J, q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, ch, ci, cj, ck, cl, cm, cn, bd, be, Z, aa, K, L, co int32
	var c, cp, N, cq, cr, cs, ct, cu, cv, bf, cw, cx, cy, cz, cA, x int32
	var bg, bh, cB, bi, cC, r, cD, h, cE, cF, bj, cG, bk, cH, bl, cI int32
	var cJ, y, i int32
	var bm, cK, z, ab, O, bn, ac, cL, cM, cN, bo, cO, A, ad, P, bp int64
	var ae, cP, cQ, cR, bq, cS, B, af, Q, br, ag, cT, cU, cV, bs, cW int64
	var C, ah, R, bt, ai, cX, cY, cZ, c0, c1, bu, c2, D, aj, S, bv int64
	var ak, c3, c4, c5 int64
	_, _, _, _, _ = bB, bK, bU, b2, cE
	bw = m.G0
	b = bw - 32
	m.G0 = b
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bx == 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if by == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	al = 16
	bz = m.G0
	l = bz - al
	m.G0 = l
	bA = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(bA)))
	bm = *(*int64)(unsafe.Add(a, _consts[21]))
	if bm != 0 {
		ac = bm
		goto i
	}
	cK = *(*int64)(unsafe.Add(a, _consts[22]))
	z = cK
j:
	if z == -1 {
		goto k
	}
	bB = 0
	ab = z + 1
	O = *(*int64)(unsafe.Add(a, _consts[22]))
	bC = base.B2i32(O == z)
	if O == z {
		goto l
	}
	bn = O
m:
	*(*int64)(unsafe.Add(a, _consts[22])) = bn
	if bC == 0 {
		z = O
		goto j
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = ab
	ac = ab
i:
	cL = *(*int64)(unsafe.Add(a, uint32(d)))
	if ac == cL {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(am)
	if am != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
p:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	Fn1703(m, b+al, l+8, 1105101, 1)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	if ao != 0 {
		goto q
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
q:
	m.G0 = l + 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bG == 255 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b+24)))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto r
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return i
c:
	bH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bH)
	ap = Fn1159(m, k, 1101689, 8)
	a = m.M
	if ap != 0 {
		i = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	aq = 16
	bI = m.G0
	n = bI - aq
	m.G0 = n
	bJ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bo = *(*int64)(unsafe.Add(a, _consts[21]))
	if bo != 0 {
		ae = bo
		goto v
	}
	cO = *(*int64)(unsafe.Add(a, _consts[22]))
	A = cO
w:
	if A == -1 {
		goto x
	}
	bK = 0
	ad = A + 1
	P = *(*int64)(unsafe.Add(a, _consts[22]))
	bL = base.B2i32(P == A)
	if P == A {
		goto y
	}
	bp = P
z:
	*(*int64)(unsafe.Add(a, _consts[22])) = bp
	if bL == 0 {
		A = P
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = ad
	ae = ad
v:
	cP = *(*int64)(unsafe.Add(a, uint32(e)))
	if ae == cP {
		goto A
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(ar)
	if ar != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
C:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b+aq, n+8, 1105116, 1)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	if at != 0 {
		goto D
	}
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
D:
	m.G0 = n + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bP == 255 {
		goto E
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b+24)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto F
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1598(m, 0, l+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = ab
	goto m
n:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an == -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an + 1
	goto p
H:
	i = s
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto H
I:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bp = ad
	goto z
A:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as == -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as + 1
	goto C
E:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	au = 16
	bS = m.G0
	o = bS - au
	m.G0 = o
	bT = *(*int32)(unsafe.Add(a, uint32(b+24)))
	f = *(*int32)(unsafe.Add(a, uint32(bT)))
	bq = *(*int64)(unsafe.Add(a, _consts[21]))
	if bq != 0 {
		ag = bq
		goto J
	}
	cS = *(*int64)(unsafe.Add(a, _consts[22]))
	B = cS
K:
	if B == -1 {
		goto L
	}
	bU = 0
	af = B + 1
	Q = *(*int64)(unsafe.Add(a, _consts[22]))
	bV = base.B2i32(Q == B)
	if Q == B {
		goto M
	}
	br = Q
N:
	*(*int64)(unsafe.Add(a, _consts[22])) = br
	if bV == 0 {
		B = Q
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = af
	ag = af
J:
	cT = *(*int64)(unsafe.Add(a, uint32(f)))
	if ag == cT {
		goto O
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(av)
	if av != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = ag
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b+au, o+8, 1105100, 1)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	if ax != 0 {
		goto R
	}
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
R:
	m.G0 = o + 16
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bZ == 255 {
		goto S
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b+24)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto T
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	i = t
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto U
V:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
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
	br = af
	goto N
O:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aw == -1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw + 1
	goto Q
S:
	if T != 0 {
		goto W
	}
	E = 0
X:
	if E != 0 {
		aC = 256
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ay = 16
	b0 = m.G0
	p = b0 - ay
	m.G0 = p
	b1 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	bs = *(*int64)(unsafe.Add(a, _consts[21]))
	if bs != 0 {
		ai = bs
		goto Y
	}
	cW = *(*int64)(unsafe.Add(a, _consts[22]))
	C = cW
Z:
	if C == -1 {
		goto aa
	}
	b2 = 0
	ah = C + 1
	R = *(*int64)(unsafe.Add(a, _consts[22]))
	b3 = base.B2i32(R == C)
	if R == C {
		goto ab
	}
	bt = R
ac:
	*(*int64)(unsafe.Add(a, _consts[22])) = bt
	if b3 == 0 {
		C = R
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = ah
	ai = ah
Y:
	cX = *(*int64)(unsafe.Add(a, uint32(g)))
	if ai == cX {
		goto ad
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(az)
	if az != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = ai
af:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b+ay, p+8, 1105084, 1)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	if aB != 0 {
		goto ag
	}
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
ag:
	m.G0 = p + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if b7 == 255 {
		goto ah
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b+24)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto ai
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	i = u
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto aj
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if E == 0 {
		goto ak
	}
	aD = 0
	w = T
	aE = base.B2i32(T != aD)
	j = bQ
	aF = E
	F = aD
al:
	if aE&1 == 0 {
		goto t
	}
	if F == 0 {
		goto am
	}
	G = F
	W = j
	X = w
an:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(G)+270)))
	if uint32(cf) <= uint32(W) {
		goto ao
	}
	I = G
	J = W
	q = X
ap:
	if q != 0 {
		goto aq
	}
	Z = J + 1
	aa = I
e:
	K = b + 8
	L = I + J*12
	co = m.G0
	c = co - 16
	m.G0 = c
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cp == 1 {
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if cq == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	Fn1734(m, c, c+8, 1105101, 1)
	a = m.M
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cr == 255 {
		goto f
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c0
	cs = Fn1550(m, c+8)
	a = m.M
	x = cs
b:
	m.G0 = c + 16
	if x != 0 {
		i = x
		goto a
	}
	bg = aF + -1
	if bg != 0 {
		w = 0
		aE = 1
		j = Z
		aF = bg
		F = aa
		goto al
	}
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh&1 != 0 {
		goto s
	}
	if bh&65280 != 0 {
		goto as
	}
	i = 0
	goto a
W:
	E = bR
	goto X
at:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bt = ah
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aA == -1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aA + 1
	goto af
ah:
	aC = 0
	goto d
au:
	i = v
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto au
am:
	aG = 0
	if j == aG {
		V = w
		goto g
	}
	aH = j & 7
	if aH == 0 {
		U = w
		aP = j
		goto av
	}
	aI = w
	aJ = aH
	aK = j
aw:
	aL = -1
	aM = aK + aL
	aN = *(*int32)(unsafe.Add(a, uint32(aI)+272))
	aO = aJ + aL
	if aO != 0 {
		aI = aN
		aJ = aO
		aK = aM
		goto aw
	}
	U = aN
	aP = aM
av:
	if uint32(j) < 8 {
		V = U
		goto g
	}
	aQ = U
	aR = aP
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)+272))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+272))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+272))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+272))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+272))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+272))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+272))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+272))
	aT = aR + -8
	if aT != 0 {
		aQ = aS
		aR = aT
		goto ax
	}
	V = aS
g:
	G = V
	W = aG
	X = 0
	goto an
ao:
	Y = G
	aU = X
ay:
	H = *(*int32)(unsafe.Add(a, uint32(Y)))
	if H == 0 {
		goto u
	}
	aV = aU + 1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+268)))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(H)+270)))
	if uint32(cg) <= uint32(aW) {
		Y = H
		aU = aV
		goto ay
	}
	I = H
	J = aW
	q = aV
	goto ap
aq:
	aX = I + J<<2 + 276
	aY = q & 7
	if aY != 0 {
		goto az
	}
	a7 = aX
	a8 = q
	a9 = F
aA:
	ba = 0
	if uint32(q) < 8 {
		Z = ba
		aa = a9
		goto e
	}
	bb = a7
	bc = a8
aB:
	ch = *(*int32)(unsafe.Add(a, uint32(bb)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+272))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+272))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+272))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+272))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+272))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+272))
	bd = *(*int32)(unsafe.Add(a, uint32(cn)+272))
	be = bc + -8
	if be != 0 {
		bb = bd + 272
		bc = be
		goto aB
	}
	Z = ba
	aa = bd
	goto e
az:
	aZ = aX
	a0 = q
	a1 = aY
aC:
	a2 = -1
	a3 = a0 + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a5 = a4 + 272
	a6 = a1 + a2
	if a6 != 0 {
		aZ = a5
		a0 = a3
		a1 = a6
		goto aC
	}
	a7 = a5
	a8 = a3
	a9 = a4
	goto aA
ar:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = 2
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(L+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bf = Fn1159(m, N, cu, cv)
	a = m.M
	if bf != 0 {
		x = bf
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	Fn1734(m, c, c+8, 1105116, 1)
	a = m.M
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cw != 255 {
		c1 = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = c1
		cx = Fn1550(m, c+8)
		a = m.M
		x = cx
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(L+140)))
	cz = *(*int32)(unsafe.Add(a, uint32(L+144)))
	cA = Fn1159(m, N, cy, cz)
	a = m.M
	x = cA
	goto b
as:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	bi = 16
	cC = m.G0
	r = cC - bi
	m.G0 = r
	cD = *(*int32)(unsafe.Add(a, uint32(b+24)))
	h = *(*int32)(unsafe.Add(a, uint32(cD)))
	bu = *(*int64)(unsafe.Add(a, _consts[21]))
	if bu != 0 {
		ak = bu
		goto aD
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[22]))
	D = c2
aE:
	if D == -1 {
		goto aF
	}
	cE = 0
	aj = D + 1
	S = *(*int64)(unsafe.Add(a, _consts[22]))
	cF = base.B2i32(S == D)
	if S == D {
		goto aG
	}
	bv = S
aH:
	*(*int64)(unsafe.Add(a, _consts[22])) = bv
	if cF == 0 {
		D = S
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[21])) = aj
	ak = aj
aD:
	c3 = *(*int64)(unsafe.Add(a, uint32(h)))
	if ak == c3 {
		goto aI
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(bj)
	if bj != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = ak
aK:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	Fn1703(m, b+bi, r+8, 1105084, 1)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bl
	if bl != 0 {
		goto aL
	}
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
aL:
	m.G0 = r + 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cJ != 255 {
		goto aM
	}
	i = 0
	goto a
aN:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	bv = aj
	goto aH
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bk == -1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bk + 1
	goto aK
aM:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	y = Fn1864(m, 20)
	a = m.M
	if y != 0 {
		goto aO
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	i = y
	goto a
aO:
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	goto aP
}
func Fn1371(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, c, Q, b, R, S, T, w, aJ, r, aK, h, x, U, aL, V int32
	var y, aM, aN, aO, aP, W, aQ, z, X, aR, Y, aS, aT, aU, aV, aW int32
	var o, Z, aa, ab, ac, A, ad, ae, B, aX, s, aY, af, ag, ah, aZ int32
	var a0, a1, e, ai, C, aj, j, D, E, a2, k, l, p, ak, a3, a4 int32
	var al, F, am, t, an, a5, f, ao, ap, aq, i, a6, u, n, v, a7 int32
	var ar, as, at, G, d, H, a8, au, av, aw, ax, ay, az, a9, q, aA int32
	var aB, ba, g int32
	var I, aC, aD, aE, bb, bc, J, K, L, N, bd, be, aF, O, aG, P int64
	var aH int64
	_, _ = aZ, a4
	aI = m.G0
	c = aI - 64
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(R)
	if R == S {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
	if T < 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w != aJ {
		goto c
	}
	r = b + 132
	aK = m.G0
	h = aK - 16
	m.G0 = h
	x = 4
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = U << 1
	if uint32(x) < uint32(V) {
		goto l
	}
	y = x
m:
	Fn1145(m, h+x, U, aL, y, 4, 12)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aM != 1 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if A == -1 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(ac)))
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ae == 0 {
		goto p
	}
	if uint32(ae+-1) < 2 {
		goto a
	}
b:
	m.G0 = c + 64
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != 0 {
		goto q
	}
	ab = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ab
	goto d
k:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aW = m.G0
	o = aW - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c + 40
	Z = 1125320
	Fn77(m, 0, o+8, Z, o+12, Z, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	z = aQ + w*12
	X = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z))) = l1
	if W != 0 {
		Y = X
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Y = base.B2i32(aR == 0)
s:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(Y)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 <= uint32(aT^aU) {
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aV&1 != 0 {
		goto f
	}
	goto d
l:
	y = V
	goto m
n:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aP
	m.G0 = h + 16
	goto c
q:
	ab = aa
	goto r
a:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ap)
	if ap == aq {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i != 0 {
		goto u
	}
	d = 0
	H = i
g:
	if H != 0 {
		au = 0
		goto v
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	au = base.B2i32(a8 == 0)
v:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(au)
	if d == av {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + -1
	if aw != 1 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay + -1
	if ay != 1 {
		goto x
	}
	Fn1648(m, d+8)
	a = m.M
x:
	if d == -1 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az + -1
	if az != 1 {
		goto h
	}
	Fn1867(m, d)
	a = m.M
h:
	goto b
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad == 0 {
		goto e
	}
	if 2 <= uint32(ad+-1) {
		goto b
	}
	goto a
y:
	P = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(1126344))<<(uint(P)%64) | 2
	a5 = m.G0
	f = a5 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 24
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(P)%64) | base.I64_extend_i32_u(f+8)
	ao = 16
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ao)<<(uint(P)%64) | base.I64_extend_i32_u(f)
	Fn92(m, 1050157, f+ao, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != 0 {
		goto A
	}
	an = 1
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = an
	if t == 0 {
		goto a
	}
	switch t {
	case 0:
		goto C
	case 1, 2:
		goto a
	default:
		goto b
	}
p:
	B = c + 40
	aX = m.G0
	s = aX - 16
	m.G0 = s
	aY = *(*int32)(unsafe.Add(a, _consts[17]))
	af = Fn1778(m, aY, 1, s+8)
	a = m.M
	if af == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = af
	ah = -1
E:
	m.G0 = s + 16
	if ah != -1 {
		goto F
	}
	aZ = 0
	bc = int64(*(*uint32)(unsafe.Add(a, _consts[18])))
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a0 == 1126152 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 1126152
G:
	J = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc << (uint(J) % 64)
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 24
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(J)%64) | base.I64_extend_i32_u(e+8)
	ai = 16
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ai)<<(uint(J)%64) | base.I64_extend_i32_u(e)
	Fn92(m, 1050157, e+ai, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 1000000000 <= uint32(C) {
		goto y
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if K == I {
		goto H
	}
	aj = base.B2i32(K < I)
I:
	if aj == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	j = c + 40
	D = c + 8
	E = c + 24
	a2 = m.G0
	k = a2 - 32
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	p = *(*int32)(unsafe.Add(a, uint32(E)+8))
	L = *(*int64)(unsafe.Add(a, uint32(D)))
	N = *(*int64)(unsafe.Add(a, uint32(E)))
	if L == N {
		goto J
	}
	ak = base.B2i32(N <= L)
K:
	if ak != 0 {
		goto L
	}
	Fn1636(m, k+8, E, D)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a3
	bd = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = be ^ 1
M:
	m.G0 = k + 32
	goto o
D:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aD = 1000000000
	aE = base.I64_div_u_s(aC, aD)
	*(*int64)(unsafe.Add(a, uint32(B))) = aE
	bb = aC - aE*aD
	*(*uint32)(unsafe.Add(a, uint32(B)+8)) = uint32(bb)
	ah = ag
	goto E
H:
	aj = base.B2i32(uint32(C) < uint32(A))
	goto I
N:
	Fn130(m, 1126077, 25, 1126104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a4 = base.B2i32(uint32(l) < uint32(p))
	if uint32(l) < uint32(p) {
		goto O
	}
	aF = 0
P:
	O = aF - N + L
	if uint32(l) < uint32(p) {
		goto Q
	}
	al = l
R:
	F = al - p
	if uint32(F) < 1000000000 {
		am = F
		aG = O
		goto S
	}
	if O == -1 {
		goto N
	}
	am = F + -1000000000
	aG = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto M
J:
	ak = base.B2i32(uint32(p) <= uint32(l))
	goto K
O:
	aF = -1
	goto P
Q:
	al = l + 1000000000
	goto R
A:
	an = t
	goto B
C:
	Fn92(m, 1100864, 81, 1105440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G0
	g = ba - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	aH = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aH | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aH | base.I64_extend_i32_u(g+8)
	Fn92(m, 1060943, g+16, 1106436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c + 40
	aA = 1125320
	Fn77(m, 0, q+8, aA, q+12, aA, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u = i*12 + -12
	n = a6
	v = 0
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a7 == Q {
		goto U
	}
	ar = -12
	as = u + ar
	if as != ar {
		u = as
		n = n + 12
		v = v + 1
		goto T
	}
	d = 0
	H = i
	goto g
U:
	if uint32(i) <= uint32(v) {
		aB = i
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if u == 0 {
		goto V
	}
	base.MemoryCopy(m, n, n+12, u)
V:
	G = i + -1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	if at == 0 {
		aB = G
		goto i
	}
	d = at
	H = G
	goto g
w:
	Fn80(m, 1070412, 43, 1105456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var ag, ah, b, ai, c, C, aj, t, ak, d, D, al, E, F, u, am int32
	var an, ao, ap, aq, v, k, ar, as, at, G, au, w, H, I, av, aw int32
	var ax, ay, az, l, aA, aB, J, aC, aD, g, aE, K, aF, aG, h, aH int32
	var n, L, aI, x, o, N, O, P, Q, y, q, R, S, T, U, V int32
	var i, aJ, W, j, aK, aL, aM, X, aN, z, aO, e, Y, aP, Z, aa int32
	var A, aQ, aR, aS, aT, aU, p int32
	var f, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var ab, r, ac, B, ad, ae, s, af float64
	ag = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ag)
	c = l1 + 12
	if ai != 1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == -1 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if t != C {
		goto f
	}
	ak = m.G0
	d = ak - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = D << 1
	F = 8
	if uint32(F) < uint32(E) {
		goto k
	}
	u = F
l:
	Fn28(m, d+4, D, al, u)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if am != 1 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = l1 + 24
	f = l3
	k = 0
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ar != 1 {
		goto o
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	w = as
g:
	H = w + -48
	I = H & 255
	if uint32(I) < 10 {
		goto p
	}
	if k != 0 {
		goto q
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if av != 0 {
		goto h
	}
	Fn1053(m, b+8, v)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aw + -254 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b+16)))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto t
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aq+t))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = t + 1
	goto b
k:
	u = E
	goto l
m:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	m.G0 = d + 16
	goto f
a:
	m.G0 = b + 32
	return
c:
	if l2 != 0 {
		goto u
	}
	af = base.F64_neg(s)
v:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	p = Fn1864(m, 20)
	a = m.M
	if p != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1406(m, l0, l1, l2, f, l4-k)
	a = m.M
	goto a
o:
	Fn1053(m, b+8, v)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch at + -254 {
	case 0:
		w = 0
		goto g
	case 1:
	default:
		goto w
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(G)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(au)
	w = G
	goto g
p:
	if uint64(f) <= 1844674407370955160 {
		goto z
	}
	if f != 1844674407370955161 {
		goto i
	}
	if 5 < uint32(I) {
		goto i
	}
z:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aM)
	if aL != 1 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X == -1 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z != X {
		goto j
	}
	aO = m.G0
	e = aO - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = Y << 1
	aa = 8
	if uint32(aa) < uint32(Z) {
		goto A
	}
	A = aa
B:
	Fn28(m, e+4, Y, aP, A)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aQ != 1 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = l4 - k
	if (x|32)&255 == 101 {
		goto D
	}
	ab = base.F64_convert_i64_u(f)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	P = o >> 31
	Q = o ^ P - P
	if uint32(Q) < 309 {
		T = Q
		U = o
		B = ab
		goto E
	}
	y = o
	r = ab
F:
	if base.F64_eq(r, float64(0)) != 0 {
		s = r
		goto c
	}
	if -1 < y {
		goto G
	}
	ac = base.F64_div(r, float64(1e+308))
	q = y + 308
	R = q >> 31
	S = q ^ R - R
	if 309 <= uint32(S) {
		y = q
		r = ac
		goto F
	}
	T = S
	U = q
	B = ac
E:
	ad = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[24])))
	if -1 < U {
		goto H
	}
	s = base.F64_div(B, ad)
	goto c
I:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(L)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aI)
	x = L
	goto e
J:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto K
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	K = b + 16
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13
	J = b + 16
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(aA)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aB)
	goto h
q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ax == 1 {
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
		x = ay
		goto e
	}
	Fn1053(m, b+8, v)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch az + -254 {
	case 0:
		x = 0
		goto e
	case 1:
		goto I
	default:
		goto J
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	aX = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aX
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	aH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aH
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aY
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto Q
D:
	Fn1405(m, l0, l1, l2, f, o)
	a = m.M
	goto a
H:
	ae = base.F64_mul(B, ad)
	if base.F64_ne(base.F64_abs(ae), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		s = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14
	W = b + 16
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto R
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14
	V = b + 16
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto S
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aJ
	a1 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(i))) = a1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	aK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aK
	a2 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(j))) = a2
	goto U
i:
	goto y
d:
	f = f*10 + base.I64_extend_i32_u(H)&255
	k = k + 1
	goto n
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(aU+z))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z + 1
	goto d
A:
	A = Z
	goto B
C:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	m.G0 = e + 16
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto V
u:
	af = s
	goto v
}
func Fn1483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var aU, b, g, h, Q, R, c, s, t, S, T, U, e, V, W, E int32
	var u, X, Y, Z, aa, aV, ab, i, aW, aX, aY, aZ, a0, a1, a2, ac int32
	var j, a3, a4, a5, a6, a7, a8, F, v, k, ad, ae, af, a9, l, ba int32
	var G, bb, ag, ah, bc, bd, be, ai, aj, n, bf, f, ak, al, bg, H int32
	var am, I, an, ao, J, w, ap, aq, ar, as, bh, bi, o, at, au, K int32
	var x, av, aw, ax, ay, bj, az, p, bk, bl, bm, bn, bo, bp, bq, aA int32
	var q, br, bs, bt, bu, bv, bw, bx, r, by, L, bz, aB, aC, bA, bB int32
	var bC int32
	var aD, y, aE, N, aF, aG, aH, z, aI, O, aJ, aK, A, aL, aM, B float64
	var aN, P, aO, aP, C, aQ, D, aR float64
	var d, aS, aT int64
	aU = m.G0
	b = aU - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(g) <= uint32(h) {
		e = 0
		goto b
	}
	Q = g - h
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = 0
	s = h
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+s))))
	if uint32((t+-48)&255) < 10 {
		goto k
	}
	if t == 46 {
		goto l
	}
	if t == 69 {
		goto m
	}
	if t != 101 {
		e = c
		goto b
	}
m:
	Fn1558(m, l0, l1, l2, l3, c)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	if l2 != 0 {
		goto n
	}
	aR = base.F64_neg(D)
o:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	F = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = F
	if uint32(g) <= uint32(F) {
		goto p
	}
	d = l3
	v = h
	k = 0
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(R+c+v+1))))
	ae = ad + -48
	af = ae & 255
	if uint32(af) < 10 {
		goto r
	}
	if k != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	a9 = m.G0
	l = a9 - 16
	m.G0 = l
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = bb + 1
	if uint32(G) < uint32(ag) {
		goto t
	}
	ah = ag
u:
	Fn1543(m, l+8, ba, G, ah)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = Fn1544(m, b+4, bc, bd)
	a = m.M
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	goto a
b:
	aD = base.F64_convert_i64_u(l3)
	V = e >> 31
	W = e ^ V - V
	if uint32(W) < 309 {
		Z = e
		aa = W
		N = aD
		goto v
	}
	E = e
	y = aD
w:
	if base.F64_eq(y, float64(0)) != 0 {
		D = y
		goto c
	}
	if -1 < E {
		goto x
	}
	aE = base.F64_div(y, float64(1e+308))
	u = E + 308
	X = u >> 31
	Y = u ^ X - X
	if 309 <= uint32(Y) {
		E = u
		y = aE
		goto w
	}
	Z = u
	aa = Y
	N = aE
v:
	aF = *(*float64)(unsafe.Add(a, uint32(aa<<3)+uint32(_consts[24])))
	if -1 < Z {
		goto y
	}
	D = base.F64_div(N, aF)
	goto c
z:
	e = Q
	goto b
k:
	S = 1
	T = s + S
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T
	U = c + S
	if U != Q {
		c = U
		s = T
		goto j
	}
	goto z
y:
	aG = base.F64_mul(N, aF)
	if base.F64_ne(base.F64_abs(aG), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	a2 = m.G0
	ac = 16
	j = a2 - ac
	m.G0 = j
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, j+8, a3, a4, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = Fn1544(m, b+4, a6, a7)
	a = m.M
	m.G0 = j + ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	aV = m.G0
	ab = 16
	i = aV - ab
	m.G0 = i
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, i+8, aW, aX, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a1 = Fn1544(m, b+4, aZ, a0)
	a = m.M
	m.G0 = i + ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	bx = m.G0
	r = bx - 16
	m.G0 = r
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = bz + 1
	if uint32(L) < uint32(aB) {
		goto A
	}
	aC = aB
B:
	Fn1543(m, r+8, by, L, aC)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bC = Fn1544(m, b+4, bA, bB)
	a = m.M
	m.G0 = r + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	goto a
e:
	aM = base.F64_convert_i64_u(aT)
	at = o >> 31
	au = o ^ at - at
	if uint32(au) < 309 {
		ax = o
		ay = au
		P = aM
		goto C
	}
	K = o
	B = aM
D:
	if base.F64_eq(B, float64(0)) != 0 {
		C = B
		goto f
	}
	if -1 < K {
		goto E
	}
	aN = base.F64_div(B, float64(1e+308))
	x = K + 308
	av = x >> 31
	aw = x ^ av - av
	if 309 <= uint32(aw) {
		K = x
		B = aN
		goto D
	}
	ax = x
	ay = aw
	P = aN
C:
	aO = *(*float64)(unsafe.Add(a, uint32(ay<<3)+uint32(_consts[24])))
	if -1 < ax {
		goto F
	}
	C = base.F64_div(P, aO)
f:
	if l2 != 0 {
		goto G
	}
	aQ = base.F64_neg(C)
H:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	n = c + k
	bf = m.G0
	f = bf - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(ak) {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = ak
I:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bg+H))))
	if 9 < uint32((am+-48)&255) {
		goto J
	}
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I
	if al != I {
		H = I
		goto I
	}
h:
	aH = base.F64_convert_i64_u(d)
	an = n >> 31
	ao = n ^ an - an
	if uint32(ao) < 309 {
		ar = n
		as = ao
		O = aH
		goto K
	}
	J = n
	z = aH
L:
	if base.F64_eq(z, float64(0)) != 0 {
		A = z
		goto i
	}
	if -1 < J {
		goto M
	}
	aI = base.F64_div(z, float64(1e+308))
	w = J + 308
	ap = w >> 31
	aq = w ^ ap - ap
	if 309 <= uint32(aq) {
		J = w
		z = aI
		goto L
	}
	ar = w
	as = aq
	O = aI
K:
	aJ = *(*float64)(unsafe.Add(a, uint32(as<<3)+uint32(_consts[24])))
	if -1 < ar {
		goto N
	}
	A = base.F64_div(O, aJ)
i:
	if l2 != 0 {
		goto O
	}
	aL = base.F64_neg(A)
P:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = f + 16
	goto a
Q:
	aT = aS
	o = c - g + F
	goto e
r:
	if uint64(d) <= 1844674407370955160 {
		goto R
	}
	if d != 1844674407370955161 {
		goto g
	}
	if 5 < uint32(af) {
		goto g
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + v + 2
	aS = d*10 + base.I64_extend_i32_u(ae)&255
	aj = k + -1
	if h-g+c+1 != aj {
		d = aS
		v = v + 1
		k = aj
		goto q
	}
	goto Q
s:
	ai = c + k
	if ad|32 != 101 {
		aT = d
		o = ai
		goto e
	}
	Fn1558(m, l0, l1, l2, d, ai)
	a = m.M
	goto a
t:
	ah = G
	goto u
S:
	Fn1558(m, l0, l1, l2, d, n)
	a = m.M
	goto d
J:
	if am|32 == 101 {
		goto S
	}
	goto h
N:
	aK = base.F64_mul(O, aJ)
	if base.F64_ne(base.F64_abs(aK), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		A = aK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 14
	bi = Fn1559(m, l1, f+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 14
	bh = Fn1559(m, l1, f+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
O:
	aL = A
	goto P
F:
	aP = base.F64_mul(P, aO)
	if base.F64_ne(base.F64_abs(aP), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		C = aP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	bq = m.G0
	aA = 16
	q = bq - aA
	m.G0 = q
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, q+8, br, bs, bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bw = Fn1544(m, b+4, bu, bv)
	a = m.M
	m.G0 = q + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	bj = m.G0
	az = 16
	p = bj - az
	m.G0 = p
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, p+8, bk, bl, bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = Fn1544(m, b+4, bn, bo)
	a = m.M
	m.G0 = p + az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
G:
	aQ = C
	goto H
A:
	aC = L
	goto B
n:
	aR = D
	goto o
}
func Fn1650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ck, b, i, X, G, al, R, g, d, s, H, ba, bb, am, bc, cl int32
	var cm, cn, u, v, j, bd, be, an, bf, ao, bg, co, bh, bi, ap, aq int32
	var ar, I, bj, as, cp, cq, cr, Y, cs, bk, at, ct, t, cu, bl, cv int32
	var cw, S, bm, bn, au, bo, cx, cy, cz, w, x, k, bp, bq, av, br int32
	var aw, bs, cA, bt, bu, ax, ay, az, J, bv, aA, cB, cC, cD, Z, cE int32
	var bw, aB, cF, aa, cG, cH, cI, bx, by, aC, bz, cJ, cK, cL, y, z int32
	var l, bA, bB, aD, bC, aE, bD, cM, bE, bF, aF, aG, aH, K, bG, aI int32
	var cN, cO, cP, ab, cQ, bH, aJ, cR, T, bI, bJ, aK, bK, cS, cT, cU int32
	var A, B, n, bL, bM, aL, bN, aM, bO, cV, bP, bQ, aN, aO, aP, L int32
	var bR, aQ, cW, cX, cY, ac, cZ, bS, aR, c0, c1, c2, c3, c4, c5, bT int32
	var bU, aS, bV, c6, c7, c8, C, D, o, bW, bX, aT, bY, aU, bZ, c9 int32
	var b0, b1, aV, aW, aX, N, b2, aY, da, db, dc, ad, dd, b3, aZ, de int32
	var U, b4, b5, a0, b6, df, dg, dh, E, F, p, b7, b8, a1, b9, a2 int32
	var ca, di, cb, cc, a3, a4, a5, O, cd, a6, dj, dk, dl, ae, dm, ce int32
	var a7, dn, af, do, P, V, a8, dp, e, q, r, ag, ah, dq, c, dr int32
	var Q, W, a9, ds, f, cf, h int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, ai, cg, aj, ch, ci, ak, cj int64
	ck = m.G0
	b = ck - 32
	m.G0 = b
	i = 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if X == 3 {
		h = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if G == 3 {
		h = i
		goto a
	}
	if uint32(G) < uint32(X) {
		h = i
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	R = base.B2i32(uint32(X) < 2) & al
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = b + 4
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(X) {
		goto P
	}
	if al&1 == 0 {
		goto Q
	}
	switch G + -1 {
	case 0:
		af = g
		goto l
	case 1:
		goto R
	default:
	}
m:
	Fn92(m, 1126656, 81, 1128632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cf
	h = 7
	goto a
A:
	Q = aa + -1
	if aa != 0 {
		cf = Q
		goto z
	}
	W = 0
	a9 = 1128584
	ds = m.G0
	f = ds - 32
	m.G0 = f
	if uint32(W) < uint32(Q) {
		goto S
	}
	ak = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(W) <= uint32(Q) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ak | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(dr)
	h = i
	goto a
c:
	ag = 0
	ah = 1128616
	dq = m.G0
	c = dq - 32
	m.G0 = c
	if uint32(r) < uint32(ag) {
		goto U
	}
	if uint32(r) < uint32(q) {
		goto V
	}
	aj = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ag) <= uint32(q) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	do = 3
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(do)
	P = af + -1
	if af == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	h = 6
	goto a
Y:
	switch G + -1 {
	case 0:
		af = g
		goto l
	case 1:
		goto Z
	default:
		goto m
	}
aa:
	c2 = 3
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(c2)
	switch g {
	case 0:
		h = i
		goto a
	case 1:
		goto ab
	default:
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if c3 != 46 {
		h = i
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if c4 == 47 {
		goto B
	}
	h = i
	goto a
ac:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if c1 == 46 {
		goto A
	}
	h = i
	goto a
P:
	if al&1 != 0 {
		goto Y
	}
	switch G + -1 {
	case 0:
		goto aa
	case 1:
		goto ad
	default:
		goto m
	}
Q:
	switch G + -1 {
	case 0:
		aa = g
		goto C
	case 1:
		goto ae
	default:
		goto m
	}
R:
	H = g
af:
	if uint32(H) <= uint32(R) {
		af = H
		goto l
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(ba) <= 1 {
		goto ag
	}
	u = 0
d:
	v = u + base.B2i32(uint32(ba) < 2)&bb
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(j) < uint32(v) {
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = bd + v
	if v != j {
		goto ai
	}
	aq = 0
	ar = v
	I = be
D:
	bj = 255
	as = j - ar
	switch as {
	case 0:
		Y = bj
		goto n
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
o:
	Y = 9
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + as
	dt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dv
	cs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cs
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	at = H - bk
	if uint32(H) < uint32(bk) {
		q = at
		r = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = at
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ct == 255 {
		H = at
		goto af
	}
	goto b
ag:
	if bb&1 != 0 {
		u = 0
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch bc {
	case 0:
		u = bc
		goto d
	case 1:
		goto al
	default:
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cl == 46 {
		goto am
	}
	u = 0
	goto d
E:
	u = 1
	goto d
al:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cn != 46 {
		u = 0
		goto d
	}
	goto E
am:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if cm == 47 {
		goto E
	}
	u = 0
	goto d
ah:
	Fn93(m, v, j, j, 1126956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cq != 46 {
		goto o
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if cr != 46 {
		goto o
	}
	Y = 8
	goto n
aj:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cp == 46 {
		Y = bj
		goto n
	}
	goto o
an:
	Fn93(m, ap, j, j, 1126940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	an = bd
	bf = v
	ao = 0
ao:
	bg = an + j
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bg+-1))))
	if co == 47 {
		goto ap
	}
	bh = 1
	bi = bf + bh
	if j != bi {
		an = an + -1
		bf = bi
		ao = ao + bh
		goto ao
	}
	aq = 0
	ar = v
	I = be
	goto D
ap:
	ap = j - ao
	if uint32(j) < uint32(ap) {
		goto an
	}
	aq = 1
	ar = ap
	I = bg
	goto D
C:
	cG = 3
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(cG)
	switch aa {
	case 0:
		h = i
		goto a
	case 1:
		goto ac
	default:
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cH != 46 {
		h = i
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cI != 47 {
		h = i
		goto a
	}
	goto A
ae:
	t = g
aq:
	switch t {
	case 0:
		S = t
		goto k
	case 1:
		goto ar
	default:
	}
	bl = 0
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cv != 46 {
		S = bl
		goto k
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cw != 47 {
		S = bl
		goto k
	}
as:
	S = 1
k:
	if uint32(t) <= uint32(S) {
		aa = t
		goto C
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(bm) <= 1 {
		goto at
	}
	w = 0
e:
	x = w + base.B2i32(uint32(bm) < 2)&bn
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < uint32(x) {
		goto au
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = bp + x
	if x != k {
		goto av
	}
	ay = 0
	az = x
	J = bq
F:
	bv = 255
	aA = k - az
	switch aA {
	case 0:
		Z = bv
		goto p
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
q:
	Z = 9
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + aA
	dw = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dy
	cE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cE
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = t - bw
	if uint32(t) < uint32(bw) {
		q = aB
		r = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cF == 255 {
		t = aB
		goto aq
	}
	goto b
ar:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cu == 46 {
		goto as
	}
	S = 0
	goto k
at:
	if bn&1 != 0 {
		w = 0
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch bo {
	case 0:
		w = bo
		goto e
	case 1:
		goto ay
	default:
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cx == 46 {
		goto az
	}
	w = 0
	goto e
G:
	w = 1
	goto e
ay:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cz != 46 {
		w = 0
		goto e
	}
	goto G
az:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if cy == 47 {
		goto G
	}
	w = 0
	goto e
au:
	Fn93(m, x, k, k, 1126956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cC != 46 {
		goto q
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cD != 46 {
		goto q
	}
	Z = 8
	goto p
aw:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cB == 46 {
		Z = bv
		goto p
	}
	goto q
aA:
	Fn93(m, ax, k, k, 1126940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	av = bp
	br = x
	aw = 0
aB:
	bs = av + k
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bs+-1))))
	if cA == 47 {
		goto aC
	}
	bt = 1
	bu = br + bt
	if k != bu {
		av = av + -1
		br = bu
		aw = aw + bt
		goto aB
	}
	ay = 0
	az = x
	J = bq
	goto F
aC:
	ax = k - aw
	if uint32(k) < uint32(ax) {
		goto aA
	}
	ay = 1
	az = ax
	J = bs
	goto F
ad:
	if uint32(g) <= uint32(R) {
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(bx) <= 1 {
		goto aD
	}
	y = 0
f:
	z = y + base.B2i32(uint32(bx) < 2)&by
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l) < uint32(z) {
		goto aE
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = bA + z
	if z != l {
		goto aF
	}
	aG = 0
	aH = z
	K = bB
H:
	bG = 255
	aI = l - aH
	switch aI {
	case 0:
		ab = bG
		goto r
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
s:
	ab = 9
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + aI
	dz = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dB
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cQ
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = g - bH
	if uint32(bH) <= uint32(g) {
		goto aI
	}
	q = aJ
	r = g
	goto c
aD:
	if by&1 != 0 {
		y = 0
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch bz {
	case 0:
		y = bz
		goto f
	case 1:
		goto aJ
	default:
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cJ == 46 {
		goto aK
	}
	y = 0
	goto f
I:
	y = 1
	goto f
aJ:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cL != 46 {
		y = 0
		goto f
	}
	goto I
aK:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if cK == 47 {
		goto I
	}
	y = 0
	goto f
aE:
	Fn93(m, z, l, l, 1126956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cO != 46 {
		goto s
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if cP != 46 {
		goto s
	}
	ab = 8
	goto r
aG:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cN == 46 {
		ab = bG
		goto r
	}
	goto s
aL:
	Fn93(m, aF, l, l, 1126940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aD = bA
	bC = z
	aE = 0
aM:
	bD = aD + l
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bD+-1))))
	if cM == 47 {
		goto aN
	}
	bE = 1
	bF = bC + bE
	if l != bF {
		aD = aD + -1
		bC = bF
		aE = aE + bE
		goto aM
	}
	aG = 0
	aH = z
	K = bB
	goto H
aN:
	aF = l - aE
	if uint32(l) < uint32(aF) {
		goto aL
	}
	aG = 1
	aH = aF
	K = bD
	goto H
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aJ
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cR != 255 {
		goto b
	}
	T = aJ
aO:
	if uint32(T) <= uint32(R) {
		goto j
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(bI) <= 1 {
		goto aP
	}
	A = 0
g:
	B = A + base.B2i32(uint32(bI) < 2)&bJ
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(n) < uint32(B) {
		goto aQ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = bL + B
	if B != n {
		goto aR
	}
	aO = 0
	aP = B
	L = bM
J:
	bR = 255
	aQ = n - aP
	switch aQ {
	case 0:
		ac = bR
		goto t
	case 1:
		goto aS
	case 2:
		goto aT
	default:
	}
u:
	ac = 9
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + aQ
	dC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dE
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cZ
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = T - bS
	if uint32(bS) <= uint32(T) {
		goto aU
	}
	q = aR
	r = T
	goto c
aP:
	if bJ&1 != 0 {
		A = 0
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch bK {
	case 0:
		A = bK
		goto g
	case 1:
		goto aV
	default:
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cS == 46 {
		goto aW
	}
	A = 0
	goto g
K:
	A = 1
	goto g
aV:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cU != 46 {
		A = 0
		goto g
	}
	goto K
aW:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if cT == 47 {
		goto K
	}
	A = 0
	goto g
aQ:
	Fn93(m, B, n, n, 1126956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cX != 46 {
		goto u
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if cY != 46 {
		goto u
	}
	ac = 8
	goto t
aS:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cW == 46 {
		ac = bR
		goto t
	}
	goto u
aX:
	Fn93(m, aN, n, n, 1126940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aL = bL
	bN = B
	aM = 0
aY:
	bO = aL + n
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bO+-1))))
	if cV == 47 {
		goto aZ
	}
	bP = 1
	bQ = bN + bP
	if n != bQ {
		aL = aL + -1
		bN = bQ
		aM = aM + bP
		goto aY
	}
	aO = 0
	aP = B
	L = bM
	goto J
aZ:
	aN = n - aM
	if uint32(n) < uint32(aN) {
		goto aX
	}
	aO = 1
	aP = aN
	L = bO
	goto J
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aR
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c0 == 255 {
		T = aR
		goto aO
	}
	goto b
B:
	cf = g + -1
	goto z
ab:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if c5 != 46 {
		h = i
		goto a
	}
	goto B
Z:
	if uint32(g) <= uint32(R) {
		goto j
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(bT) <= 1 {
		goto a0
	}
	C = 0
h:
	D = C + base.B2i32(uint32(bT) < 2)&bU
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(o) < uint32(D) {
		goto a1
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = bW + D
	if D != o {
		goto a2
	}
	aW = 0
	aX = D
	N = bX
L:
	b2 = 255
	aY = o - aX
	switch aY {
	case 0:
		ad = b2
		goto v
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
w:
	ad = 9
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + aY
	dF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dH
	dd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dd
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = g - b3
	if uint32(b3) <= uint32(g) {
		goto a5
	}
	q = aZ
	r = g
	goto c
a0:
	if bU&1 != 0 {
		C = 0
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch bV {
	case 0:
		C = bV
		goto h
	case 1:
		goto a6
	default:
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if c6 == 46 {
		goto a7
	}
	C = 0
	goto h
M:
	C = 1
	goto h
a6:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if c8 != 46 {
		C = 0
		goto h
	}
	goto M
a7:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if c7 == 47 {
		goto M
	}
	C = 0
	goto h
a1:
	Fn93(m, D, o, o, 1126956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if db != 46 {
		goto w
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if dc != 46 {
		goto w
	}
	ad = 8
	goto v
a3:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if da == 46 {
		ad = b2
		goto v
	}
	goto w
a8:
	Fn93(m, aV, o, o, 1126940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	aT = bW
	bY = D
	aU = 0
a9:
	bZ = aT + o
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+-1))))
	if c9 == 47 {
		goto ba
	}
	b0 = 1
	b1 = bY + b0
	if o != b1 {
		aT = aT + -1
		bY = b1
		aU = aU + b0
		goto a9
	}
	aW = 0
	aX = D
	N = bX
	goto L
ba:
	aV = o - aU
	if uint32(o) < uint32(aV) {
		goto a8
	}
	aW = 1
	aX = aV
	N = bZ
	goto L
a5:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if de != 255 {
		goto b
	}
	U = aZ
bb:
	if uint32(U) <= uint32(R) {
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(b4) <= 1 {
		goto bc
	}
	E = 0
i:
	F = E + base.B2i32(uint32(b4) < 2)&b5
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(p) < uint32(F) {
		goto bd
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = b7 + F
	if F != p {
		goto be
	}
	a4 = 0
	a5 = F
	O = b8
N:
	cd = 255
	a6 = p - a5
	switch a6 {
	case 0:
		ae = cd
		goto x
	case 1:
		goto bf
	case 2:
		goto bg
	default:
	}
y:
	ae = 9
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + a6
	dI = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dK
	dm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dm
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = U - ce
	if uint32(ce) <= uint32(U) {
		goto bh
	}
	q = a7
	r = U
	goto c
bc:
	if b5&1 != 0 {
		E = 0
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch b6 {
	case 0:
		E = b6
		goto i
	case 1:
		goto bi
	default:
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if df == 46 {
		goto bj
	}
	E = 0
	goto i
O:
	E = 1
	goto i
bi:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if dh != 46 {
		E = 0
		goto i
	}
	goto O
bj:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	if dg == 47 {
		goto O
	}
	E = 0
	goto i
bd:
	Fn93(m, F, p, p, 1126956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dk != 46 {
		goto y
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if dl != 46 {
		goto y
	}
	ae = 8
	goto x
bf:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dj == 46 {
		ae = cd
		goto x
	}
	goto y
bk:
	Fn93(m, a3, p, p, 1126940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	a1 = b7
	b9 = F
	a2 = 0
bl:
	ca = a1 + p
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ca+-1))))
	if di == 47 {
		goto bm
	}
	cb = 1
	cc = b9 + cb
	if p != cc {
		a1 = a1 + -1
		b9 = cc
		a2 = a2 + cb
		goto bl
	}
	a4 = 0
	a5 = F
	O = b8
	goto N
bm:
	a3 = p - a2
	if uint32(p) < uint32(a3) {
		goto bk
	}
	a4 = 1
	a5 = a3
	O = ca
	goto N
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a7
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dn == 255 {
		U = a7
		goto bb
	}
	goto b
X:
	V = 0
	a8 = 1128600
	dp = m.G0
	e = dp - 32
	m.G0 = e
	if uint32(V) < uint32(P) {
		goto bn
	}
	ai = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(V) <= uint32(P) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	cg = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cg | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cg | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	ci = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ci | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	ch = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ch | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ch | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ak | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	cj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cj | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cj | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, q, c, b, o, ab, ac, ad, B, ae, af, ag, p, j, C int32
	var f, r, ah, ai, k, D, E, F, G, H, g, l, s, n, I, J int32
	var d, K, L, aj, ak, al, am, t, u, N, an, e, O, P, v, Q int32
	var R, S, ao, w, T, U, i, x, V, W, X, ap, y, h, aq, Y int32
	var Z, aa int32
	_, _, _, _ = ac, af, ah, ak
	z = -8
	A = 15
	q = l0 + (z-l0)&A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2 | 3
	c = l1 + (z-l1)&A
	b = q + l2
	o = c - b
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	if c != ab {
		goto f
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	B = ad + o
	*(*int32)(unsafe.Add(a, _consts[26])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
b:
	return q + 8
f:
	ae = *(*int32)(unsafe.Add(a, _consts[27]))
	if c == ae {
		af = 0
		*(*int32)(unsafe.Add(a, _consts[27])) = b
		ag = *(*int32)(unsafe.Add(a, _consts[28]))
		p = ag + o
		*(*int32)(unsafe.Add(a, _consts[28])) = p
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p | 1
		*(*int32)(unsafe.Add(a, uint32(b+p))) = p
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&3 != 1 {
		e = o
		O = j
		P = c
		goto g
	}
	C = j & -8
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(j) {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != r {
		goto i
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ai & base.I32_rotl(int32(-2), int32(uint32(j)>>3))
a:
	N = c + C
	an = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = C + o
	O = an
	P = N
g:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	if 255 < uint32(e) {
		goto j
	}
	v = e & 248
	Q = v + 1137988
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	S = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	if R&S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = int32(int64(R) | int64(S))
	w = Q
l:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == c {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	d = f
c:
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = K << 2
	aj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	if c != aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31]))) = d
	if d != 0 {
		goto d
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = al & base.I32_rotl(int32(-2), K)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		goto o
	}
	G = E
	H = c + 20
p:
	l = G
	n = H
	g = l
	s = n
e:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if I != 0 {
		l = I
		n = g + 20
		g = l
		s = n
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != 0 {
		l = J
		n = g + 16
		g = l
		s = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	d = g
	goto c
q:
	d = 0
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto q
	}
	G = F
	H = c + 16
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = d
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = d
	goto a
n:
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am != c {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
t:
	if d == 0 {
		goto a
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	goto t
j:
	if 16777215 < uint32(e) {
		i = 31
		goto u
	}
	T = base.I32_clz(int32(uint32(e) >> 8))
	U = 1
	i = int32(uint32(e)>>(uint(38-T)%32))&U | T<<(uint(U)%32) ^ 62
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	x = i << 2
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	W = int32(1) << (uint(i) % 32)
	if V&W != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31]))) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(V) | int64(W))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x + 1138252
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto b
k:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	w = ao
	goto l
v:
	if i == 31 {
		goto w
	}
	X = 25 - int32(uint32(i)>>1)
x:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	y = e << (uint(X) % 32)
	h = ap
y:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq&-8 == e {
		goto z
	}
	Y = h + int32(uint32(y)>>29)&4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Z != 0 {
		y = y << 1
		h = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Y+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto b
w:
	X = 0
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto b
}
func Fn1870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dW, dX, k, E, F, G, dY, A, l, af, aS, Z, dZ, i, bE, aJ int32
	var x, f, d0, H, aT, d1, d2, ag, bF, bG, bH, bI, bJ, I, ah, aU int32
	var ai, bK, bL, bM, bN, q, bO, bP, d3, d4, d5, d6, aV, aW, b, n int32
	var aj, d7, d8, d9, bQ, ea, bR, bS, eb, ec, aK, ak, J, aX, ed, ee int32
	var al, bT, bU, bV, bW, bX, K, am, aY, an, bY, bZ, r, b0, b1, ef int32
	var eg, eh, ei, aZ, a0, B, a1, b2, b3, b4, ej, a2, b5, b6, aa, a3 int32
	var b7, b8, b9, ek, a4, L, el, ca, cb, cc, em, en, cd, ce, eo, cf int32
	var cg, ep, eq, ao, aL, ch, ci, a5, er, cj, ck, es, cl, cm, cn, et int32
	var aM, ap, aq, N, a6, eu, ev, ar, co, cp, cq, cr, cs, O, as, a7 int32
	var at, ct, cu, s, cv, cw, ew, ex, ey, ez, a8, a9, cx, cy, eA, ba int32
	var ab, cz, eB, j, cA, aN, y, g, eC, P, bb, eD, eE, au, cB, cC int32
	var cD, cE, cF, Q, av, bc, aw, cG, cH, cI, cJ, t, cK, cL, eF, eG int32
	var eH, eI, bd, be, c, o, ax, eJ, eK, eL, cM, eM, cN, cO, eN, eO int32
	var aO, ay, R, bf, eP, eQ, az, cP, cQ, cR, cS, cT, S, aA, bg, aB int32
	var cU, cV, u, cW, cX, eR, eS, eT, eU, bh, bi, C, bj, cY, cZ, c0 int32
	var eV, bk, c1, c2, ac, bl, c3, c4, c5, eW, bm, T, eX, c6, c7, c8 int32
	var bn, c9, da, db, bo, dc, aP, bp, bq, h, aQ, e, eY, z, eZ, U int32
	var br, e0, e1, aC, dd, de, df, dg, dh, V, aD, bs, aE, di, dj, dk int32
	var dl, v, dm, dn, e2, e3, e4, e5, bt, bu, p, d, ad, e6, e7, e8 int32
	var do, e9, dp, dq, fa, fb, aR, aF, W, bv, fc, fd, aG, dr, ds, dt int32
	var du, dv, X, aH, bw, aI, dw, dx, w, dy, dz, fe, ff, fg, fh, bx int32
	var by, D, bz, dA, dB, dC, fi, bA, dD, dE, ae, bB, dF, dG, dH, fj int32
	var bC, Y, fk, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, fl, fm int32
	var dT, dU, dV, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d1, d4, d8, eb, ed, eg, eo, et, eu, ex, eD, eG, eK, eN, eP, eS
	_, _, _, _, _, _, _ = e0, e3, e7, fa, fc, ff, fl
	if l0 == 0 {
		dW = Fn1865(m, l1)
		a = m.M
		return dW
	}
	if !(uint32(l1) < 4294967232) {
		dX = 0
		*(*int32)(unsafe.Add(a, _consts[18])) = 48
		return dX
	}
	if uint32(l1) < 11 {
		goto N
	}
	k = (l1 + 19) & -16
O:
	E = l0 + -4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = F & -8
	if F&3 != 0 {
		goto P
	}
	if uint32(k) < 256 {
		goto j
	}
	if uint32(G) <= uint32(k) {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(G-k) <= uint32(dY<<1) {
		bD = l0
		goto m
	}
j:
	bn = Fn1865(m, l1)
	a = m.M
	if bn != 0 {
		goto Q
	}
	return 0
N:
	k = 16
	goto O
m:
	return bD
P:
	A = l0 + -8
	l = A + G
	if uint32(G) < uint32(k) {
		goto R
	}
	af = G - k
	if uint32(af) < 16 {
		bD = l0
		goto m
	}
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&aS | 2
	Z = A + k
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = af | 3
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dZ | aS
	i = Z + af
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bE&aS != 0 {
		b = Z
		n = af
		goto a
	}
	if bE&2 == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aJ + af
	f = Z - aJ
	d0 = *(*int32)(unsafe.Add(a, _consts[27]))
	if f == d0 {
		goto S
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 255 < uint32(aJ) {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != aT {
		goto U
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = d2 & base.I32_rotl(int32(-2), int32(uint32(aJ)>>3))
	b = f
	n = x
a:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aj&2 != 0 {
		goto V
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if i != d7 {
		goto W
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	d9 = *(*int32)(unsafe.Add(a, _consts[26]))
	bQ = d9 + n
	*(*int32)(unsafe.Add(a, _consts[26])) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ | 1
	ea = *(*int32)(unsafe.Add(a, _consts[27]))
	if b != ea {
		goto n
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = bR
	*(*int32)(unsafe.Add(a, _consts[27])) = bR
d:
	return l0
R:
	em = *(*int32)(unsafe.Add(a, _consts[25]))
	if l != em {
		goto X
	}
	en = *(*int32)(unsafe.Add(a, _consts[26]))
	cd = en + G
	if uint32(cd) <= uint32(k) {
		goto j
	}
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&ce | 2
	eo = 0
	cf = A + k
	*(*int32)(unsafe.Add(a, _consts[25])) = cf
	cg = cd - k
	*(*int32)(unsafe.Add(a, _consts[26])) = cg
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cg | ce
	return l0
n:
	goto d
o:
	if ag == 0 {
		b = f
		n = x
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bP = bO << 2
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31])))
	if f != d3 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31]))) = q
	if q != 0 {
		goto v
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = d5 & base.I32_rotl(int32(-2), bO)
	b = f
	n = x
	goto a
Z:
	q = 0
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = H
	b = f
	n = x
	goto a
S:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = 3
	if bM&bN != bN {
		b = f
		n = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bM & -2
	*(*int32)(unsafe.Add(a, _consts[28])) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x | 1
	goto d
T:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if H != f {
		bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(bF)+12)) = H
		*(*int32)(unsafe.Add(a, uint32(H)+8)) = bF
		q = H
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bG == 0 {
		goto aa
	}
	bI = bG
	bJ = f + 20
ab:
	ah = bI
	ai = bJ
	I = ah
	aU = ai
w:
	bK = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if bK != 0 {
		ah = bK
		ai = I + 20
		I = ah
		aU = ai
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bL != 0 {
		ah = bL
		ai = I + 16
		I = ah
		aU = ai
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	q = I
	goto o
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bH == 0 {
		goto Z
	}
	bI = bH
	bJ = f + 16
	goto ab
v:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aV == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = q
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aW == 0 {
		b = f
		n = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = q
	b = f
	n = x
	goto a
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if d6 != f {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
ae:
	if q == 0 {
		b = f
		n = x
		goto a
	}
	goto v
ad:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = q
	goto ae
x:
	if 255 < uint32(B) {
		goto af
	}
	a1 = B & 248
	b2 = a1 + 1137988
	b3 = *(*int32)(unsafe.Add(a, _consts[29]))
	b4 = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if b3&b4 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = int32(int64(b3) | int64(b4))
	a2 = b2
ah:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+ak))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak | 1
	if b != bS {
		B = ak
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ak
	goto d
p:
	if al == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b1 = b0 << 2
	ef = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	if i != ef {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31]))) = r
	if r != 0 {
		goto y
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = eh & base.I32_rotl(int32(-2), b0)
	goto e
aj:
	r = 0
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj & -2
	*(*int32)(unsafe.Add(a, uint32(b+n))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n | 1
	B = n
	goto x
W:
	bS = *(*int32)(unsafe.Add(a, _consts[27]))
	if i == bS {
		eb = 0
		*(*int32)(unsafe.Add(a, _consts[27])) = b
		ec = *(*int32)(unsafe.Add(a, _consts[28]))
		aK = ec + n
		*(*int32)(unsafe.Add(a, _consts[28])) = aK
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK | 1
		*(*int32)(unsafe.Add(a, uint32(b+aK))) = aK
		goto d
	}
	ak = aj&-8 + n
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 255 < uint32(aj) {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J != aX {
		goto al
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ee & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	goto e
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if J == i {
		goto am
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bT
	r = J
	goto p
al:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = J
	goto e
am:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bU == 0 {
		goto an
	}
	bW = bU
	bX = i + 20
ao:
	am = bW
	an = bX
	K = am
	aY = an
z:
	bY = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bY != 0 {
		am = bY
		an = K + 20
		K = am
		aY = an
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bZ != 0 {
		am = bZ
		an = K + 16
		K = am
		aY = an
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	r = K
	goto p
an:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bV == 0 {
		goto aj
	}
	bW = bV
	bX = i + 16
	goto ao
y:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = al
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aZ == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = r
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if a0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = r
	goto e
ai:
	ei = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if ei != i {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = r
ar:
	if r == 0 {
		goto e
	}
	goto y
aq:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = r
	goto ar
af:
	if 16777215 < uint32(B) {
		aa = 31
		goto as
	}
	b5 = base.I32_clz(int32(uint32(B) >> 8))
	b6 = 1
	aa = int32(uint32(B)>>(uint(38-b5)%32))&b6 | b5<<(uint(b6)%32) ^ 62
as:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	a3 = aa << 2
	b7 = *(*int32)(unsafe.Add(a, _consts[32]))
	b8 = int32(1) << (uint(aa) % 32)
	if b7&b8 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[31]))) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(b7) | int64(b8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3 + 1138252
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
ag:
	ej = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	a2 = ej
	goto ah
at:
	if aa == 31 {
		goto au
	}
	b9 = 25 - int32(uint32(aa)>>1)
av:
	ek = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
	a4 = B << (uint(b9) % 32)
	L = ek
aw:
	el = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if el&-8 == B {
		goto ax
	}
	ca = L + int32(uint32(a4)>>29)&4
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if cb != 0 {
		a4 = a4 << 1
		L = cb
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ca+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
au:
	b9 = 0
	goto av
ax:
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	goto n
X:
	ep = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != ep {
		goto ay
	}
	eq = *(*int32)(unsafe.Add(a, _consts[28]))
	ao = eq + G
	if uint32(ao) < uint32(k) {
		goto j
	}
	aL = ao - k
	if uint32(aL) < 16 {
		goto az
	}
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&ch | 2
	ci = A + k
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = aL | ch
	a5 = A + ao
	*(*int32)(unsafe.Add(a, uint32(a5))) = aL
	er = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = er & -2
	cm = aL
	cn = ci
aA:
	et = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = cn
	*(*int32)(unsafe.Add(a, _consts[28])) = cm
	return l0
ay:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aM&2 != 0 {
		goto j
	}
	ap = aM&-8 + G
	if uint32(ap) < uint32(k) {
		goto j
	}
	aq = ap - k
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 255 < uint32(aM) {
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if N != a6 {
		goto aC
	}
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ev & base.I32_rotl(int32(-2), int32(uint32(aM)>>3))
k:
	if 15 < uint32(aq) {
		goto aD
	}
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F&cx | ap | 2
	cy = A + ap
	eA = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = eA | cx
	return l0
az:
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F&cj | ao | 2
	ck = A + ao
	es = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = es | cj
	cl = 0
	cm = cl
	cn = cl
	goto aA
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if N == l {
		goto aE
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = co
	s = N
A:
	if ar == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cw = cv << 2
	ew = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[31])))
	if l != ew {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[31]))) = s
	if s != 0 {
		goto B
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ey & base.I32_rotl(int32(-2), cv)
	goto k
aC:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = N
	goto k
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cp == 0 {
		goto aG
	}
	cr = cp
	cs = l + 20
aH:
	as = cr
	at = cs
	O = as
	a7 = at
C:
	ct = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ct != 0 {
		as = ct
		at = O + 20
		O = as
		a7 = at
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if cu != 0 {
		as = cu
		at = O + 16
		O = as
		a7 = at
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	s = O
	goto A
aI:
	s = 0
	goto A
aG:
	cq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cq == 0 {
		goto aI
	}
	cr = cq
	cs = l + 16
	goto aH
B:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ar
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a8 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = s
aJ:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if a9 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = s
	goto k
aF:
	ez = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if ez != l {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = s
aL:
	if s == 0 {
		goto k
	}
	goto B
aK:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = s
	goto aL
aD:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&ba | 2
	ab = A + k
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aq | 3
	cz = A + ap
	eB = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eB | ba
	j = ab + aq
	cA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if cA&ba != 0 {
		c = ab
		o = aq
		goto b
	}
	if cA&2 == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = aN + aq
	g = ab - aN
	eC = *(*int32)(unsafe.Add(a, _consts[27]))
	if g == eC {
		goto aM
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 255 < uint32(aN) {
		goto aN
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if P != bb {
		goto aO
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = eE & base.I32_rotl(int32(-2), int32(uint32(aN)>>3))
	c = g
	o = y
b:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ax&2 != 0 {
		goto aP
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if j != eJ {
		goto aQ
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	eL = *(*int32)(unsafe.Add(a, _consts[26]))
	cM = eL + o
	*(*int32)(unsafe.Add(a, _consts[26])) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cM | 1
	eM = *(*int32)(unsafe.Add(a, _consts[27]))
	if c != eM {
		goto q
	}
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = cN
	*(*int32)(unsafe.Add(a, _consts[27])) = cN
f:
	return l0
q:
	goto f
r:
	if au == 0 {
		c = g
		o = y
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cL = cK << 2
	eF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[31])))
	if g != eF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[31]))) = t
	if t != 0 {
		goto D
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = eH & base.I32_rotl(int32(-2), cK)
	c = g
	o = y
	goto b
aS:
	t = 0
	goto r
aO:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = P
	c = g
	o = y
	goto b
aM:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cJ = 3
	if cI&cJ != cJ {
		c = g
		o = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cI & -2
	*(*int32)(unsafe.Add(a, _consts[28])) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | 1
	goto f
aN:
	au = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if P != g {
		cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(cB)+12)) = P
		*(*int32)(unsafe.Add(a, uint32(P)+8)) = cB
		t = P
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cC == 0 {
		goto aT
	}
	cE = cC
	cF = g + 20
aU:
	av = cE
	aw = cF
	Q = av
	bc = aw
E:
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if cG != 0 {
		av = cG
		aw = Q + 20
		Q = av
		bc = aw
		goto E
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if cH != 0 {
		av = cH
		aw = Q + 16
		Q = av
		bc = aw
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	t = Q
	goto r
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cD == 0 {
		goto aS
	}
	cE = cD
	cF = g + 16
	goto aU
D:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = au
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bd == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+24)) = t
aV:
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if be == 0 {
		c = g
		o = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = t
	c = g
	o = y
	goto b
aR:
	eI = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if eI != g {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = t
aX:
	if t == 0 {
		c = g
		o = y
		goto b
	}
	goto D
aW:
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = t
	goto aX
F:
	if 255 < uint32(C) {
		goto aY
	}
	bj = C & 248
	cY = bj + 1137988
	cZ = *(*int32)(unsafe.Add(a, _consts[29]))
	c0 = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if cZ&c0 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = int32(int64(cZ) | int64(c0))
	bk = cY
a0:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+ay))) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay | 1
	if c != cO {
		C = ay
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ay
	goto f
s:
	if az == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cX = cW << 2
	eR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31])))
	if j != eR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31]))) = u
	if u != 0 {
		goto G
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = eT & base.I32_rotl(int32(-2), cW)
	goto g
a2:
	u = 0
	goto s
aP:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ax & -2
	*(*int32)(unsafe.Add(a, uint32(c+o))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o | 1
	C = o
	goto F
aQ:
	cO = *(*int32)(unsafe.Add(a, _consts[27]))
	if j == cO {
		eN = 0
		*(*int32)(unsafe.Add(a, _consts[27])) = c
		eO = *(*int32)(unsafe.Add(a, _consts[28]))
		aO = eO + o
		*(*int32)(unsafe.Add(a, _consts[28])) = aO
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO | 1
		*(*int32)(unsafe.Add(a, uint32(c+aO))) = aO
		goto f
	}
	ay = ax&-8 + o
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 255 < uint32(ax) {
		goto a3
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R != bf {
		goto a4
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = eQ & base.I32_rotl(int32(-2), int32(uint32(ax)>>3))
	goto g
a3:
	az = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if R == j {
		goto a5
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cP
	u = R
	goto s
a4:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = R
	goto g
a5:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cQ == 0 {
		goto a6
	}
	cS = cQ
	cT = j + 20
a7:
	aA = cS
	aB = cT
	S = aA
	bg = aB
H:
	cU = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if cU != 0 {
		aA = cU
		aB = S + 20
		S = aA
		bg = aB
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if cV != 0 {
		aA = cV
		aB = S + 16
		S = aA
		bg = aB
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	u = S
	goto s
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cR == 0 {
		goto a2
	}
	cS = cR
	cT = j + 16
	goto a7
G:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = az
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bh == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+24)) = u
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bi == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = u
	goto g
a1:
	eU = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if eU != j {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = u
ba:
	if u == 0 {
		goto g
	}
	goto G
a9:
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = u
	goto ba
aY:
	if 16777215 < uint32(C) {
		ac = 31
		goto bb
	}
	c1 = base.I32_clz(int32(uint32(C) >> 8))
	c2 = 1
	ac = int32(uint32(C)>>(uint(38-c1)%32))&c2 | c1<<(uint(c2)%32) ^ 62
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bl = ac << 2
	c3 = *(*int32)(unsafe.Add(a, _consts[32]))
	c4 = int32(1) << (uint(ac) % 32)
	if c3&c4 != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31]))) = c
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(c3) | int64(c4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bl + 1138252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto f
aZ:
	eV = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
	bk = eV
	goto a0
bc:
	if ac == 31 {
		goto bd
	}
	c5 = 25 - int32(uint32(ac)>>1)
be:
	eW = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	bm = C << (uint(c5) % 32)
	T = eW
bf:
	eX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eX&-8 == C {
		goto bg
	}
	c6 = T + int32(uint32(bm)>>29)&4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	if c7 != 0 {
		bm = bm << 1
		T = c7
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c6+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto f
bd:
	c5 = 0
	goto be
bg:
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c8
	goto q
Q:
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c9&3 != 0 {
		goto bh
	}
	da = -8
bi:
	db = da + c9&-8
	if uint32(db) < uint32(l1) {
		goto bj
	}
	bo = l1
bk:
	if bo == 0 {
		goto bl
	}
	base.MemoryCopy(m, bn, l0, bo)
bl:
	if l0 == 0 {
		goto h
	}
	dc = -8
	aP = l0 + dc
	bp = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	bq = bp & dc
	h = aP + bq
	if bp&1 != 0 {
		p = bq
		d = aP
		goto c
	}
	if bp&2 == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	e = aP - aQ
	eY = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(e) < uint32(eY) {
		goto h
	}
	z = aQ + bq
	eZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if e == eZ {
		goto bm
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 255 < uint32(aQ) {
		goto bn
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U != br {
		goto bo
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = e1 & base.I32_rotl(int32(-2), int32(uint32(aQ)>>3))
	p = z
	d = e
c:
	if uint32(h) <= uint32(d) {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad&1 == 0 {
		goto h
	}
	if ad&2 != 0 {
		goto bp
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if h != e6 {
		goto bq
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d
	e8 = *(*int32)(unsafe.Add(a, _consts[26]))
	do = e8 + p
	*(*int32)(unsafe.Add(a, _consts[26])) = do
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = do | 1
	e9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if d != e9 {
		goto h
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = dp
	*(*int32)(unsafe.Add(a, _consts[27])) = dp
l:
	bD = bn
	goto m
bh:
	da = -4
	goto bi
bj:
	bo = db
	goto bk
h:
	goto l
t:
	if aC == 0 {
		p = z
		d = e
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dn = dm << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[31])))
	if e != e2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[31]))) = v
	if v != 0 {
		goto I
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = e4 & base.I32_rotl(int32(-2), dm)
	p = z
	d = e
	goto c
bs:
	v = 0
	goto t
bo:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = U
	p = z
	d = e
	goto c
bm:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = 3
	if dk&dl != dl {
		p = z
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dk & -2
	*(*int32)(unsafe.Add(a, _consts[28])) = z
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z | 1
	goto l
bn:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if U != e {
		dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(dd)+12)) = U
		*(*int32)(unsafe.Add(a, uint32(U)+8)) = dd
		v = U
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if de == 0 {
		goto bt
	}
	dg = de
	dh = e + 20
bu:
	aD = dg
	aE = dh
	V = aD
	bs = aE
J:
	di = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if di != 0 {
		aD = di
		aE = V + 20
		V = aD
		bs = aE
		goto J
	}
	dj = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dj != 0 {
		aD = dj
		aE = V + 16
		V = aD
		bs = aE
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	v = V
	goto t
bt:
	df = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if df == 0 {
		goto bs
	}
	dg = df
	dh = e + 16
	goto bu
I:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aC
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bt == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = v
bv:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bu == 0 {
		p = z
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = v
	p = z
	d = e
	goto c
br:
	e5 = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if e5 != e {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = v
bx:
	if v == 0 {
		p = z
		d = e
		goto c
	}
	goto I
bw:
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = v
	goto bx
K:
	if 255 < uint32(D) {
		goto by
	}
	bz = D & 248
	dA = bz + 1137988
	dB = *(*int32)(unsafe.Add(a, _consts[29]))
	dC = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if dB&dC != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = int32(int64(dB) | int64(dC))
	bA = dA
bA:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bA
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(d+aF))) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF | 1
	if d != dq {
		D = aF
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aF
	goto l
u:
	if aG == 0 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dz = dy << 2
	fe = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[31])))
	if h != fe {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[31]))) = w
	if w != 0 {
		goto L
	}
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = fg & base.I32_rotl(int32(-2), dy)
	goto i
bC:
	w = 0
	goto u
bp:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad & -2
	*(*int32)(unsafe.Add(a, uint32(d+p))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 1
	D = p
	goto K
bq:
	dq = *(*int32)(unsafe.Add(a, _consts[27]))
	if h == dq {
		fa = 0
		*(*int32)(unsafe.Add(a, _consts[27])) = d
		fb = *(*int32)(unsafe.Add(a, _consts[28]))
		aR = fb + p
		*(*int32)(unsafe.Add(a, _consts[28])) = aR
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR | 1
		*(*int32)(unsafe.Add(a, uint32(d+aR))) = aR
		goto l
	}
	aF = ad&-8 + p
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 255 < uint32(ad) {
		goto bD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W != bv {
		goto bE
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = fd & base.I32_rotl(int32(-2), int32(uint32(ad)>>3))
	goto i
bD:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if W == h {
		goto bF
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dr
	w = W
	goto u
bE:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = W
	goto i
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ds == 0 {
		goto bG
	}
	du = ds
	dv = h + 20
bH:
	aH = du
	aI = dv
	X = aH
	bw = aI
M:
	dw = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if dw != 0 {
		aH = dw
		aI = X + 20
		X = aH
		bw = aI
		goto M
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if dx != 0 {
		aH = dx
		aI = X + 16
		X = aH
		bw = aI
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	w = X
	goto u
bG:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dt == 0 {
		goto bC
	}
	du = dt
	dv = h + 16
	goto bH
L:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aG
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bx == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = w
bI:
	by = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if by == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = w
	goto i
bB:
	fh = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if fh != h {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = w
bK:
	if w == 0 {
		goto i
	}
	goto L
bJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = w
	goto bK
by:
	if 16777215 < uint32(D) {
		ae = 31
		goto bL
	}
	dD = base.I32_clz(int32(uint32(D) >> 8))
	dE = 1
	ae = int32(uint32(D)>>(uint(38-dD)%32))&dE | dD<<(uint(dE)%32) ^ 62
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bB = ae << 2
	dF = *(*int32)(unsafe.Add(a, _consts[32]))
	dG = int32(1) << (uint(ae) % 32)
	if dF&dG != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31]))) = d
	*(*int32)(unsafe.Add(a, _consts[32])) = int32(int64(dF) | int64(dG))
	dK = 8
	dL = 24
	dM = bB + 1138252
bN:
	dO = dK
	dP = dL
	dQ = d
	dR = d
	dS = dM
bO:
	*(*int32)(unsafe.Add(a, uint32(d+dP))) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(d+dO))) = dQ
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[35]))
	dT = -1
	dU = fm + dT
	if dU != 0 {
		goto bP
	}
	dV = dT
bQ:
	*(*int32)(unsafe.Add(a, _consts[35])) = dV
	goto h
bz:
	fi = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[30])))
	bA = fi
	goto bA
bR:
	dN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = d
	dO = 24
	dP = 8
	dQ = 0
	dR = Y
	dS = dN
	goto bO
bM:
	if ae == 31 {
		goto bS
	}
	dH = 25 - int32(uint32(ae)>>1)
bT:
	fj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31])))
	bC = D << (uint(dH) % 32)
	Y = fj
bU:
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fk&-8 == D {
		goto bR
	}
	dI = Y + int32(uint32(bC)>>29)&4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if dJ != 0 {
		bC = bC << 1
		Y = dJ
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dI+16))) = d
	dK = 8
	dL = 24
	dM = Y
	goto bN
bS:
	dH = 0
	goto bT
bP:
	dV = dU
	goto bQ
}

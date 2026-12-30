//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p83"
	"unsafe"
)

func Fn548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, ct, b, ah, w, cu, ai, r, cv, aE, aj, aF, ak, aG, cw, N int32
	var c, d, aH, aI, cx, al, cy, C, aJ, aK, cz, cA, cB, aL, h, cC int32
	var aM, cD, aN, cE, cF, e, aO, aP, cG, cH, x, y, aQ, aR, am, an int32
	var aS, aT, O, l, s, P, aU, z, aV, aW, aX, aY, aZ, a0, Q, a1 int32
	var a2, a3, a4, a5, a6, D, R, a7, a8, f, a9, S, ba, bb, bc, bd int32
	var be, T, bf, bg, n, bh, cI, U, t, o, cJ, bi, cK, cL, cM, cN int32
	var cO, ao, bj, ap, bk, cP, bl, aq, bm, cQ, cR, ar, V, cS, as, cT int32
	var E, bn, bo, cU, cV, cW, bp, i, cX, cY, F, G, bq, br, at, au int32
	var bs, bt, W, X, p, u, bu, g, bv, bw, bx, by, Y, bz, cZ, av int32
	var c0, H, bA, bB, c1, c2, c3, bC, j, c4, bD, c5, bE, c6, c7, k int32
	var bF, bG, bH, c8, c9, aw, ax, bI, bJ, bK, bL, bM, bN, A, I, Z int32
	var bO, bP, bQ, bR, bS, bT, bU, ay, bV, bW, az, bX, bY, aA, bZ, b0 int32
	var b1, aa, b2, b3, b4, b5, b6, b7, b8, aB, J, K, q, B, L, b9 int32
	var ab, ca, cb, cc, cd, ce, cf, ac, cg, ch, ad, ci, cj, ae, ck, cl int32
	var cm, cn, co, aC, af, ag, cp, cq, cr, cs, v int32
	aD = 0
	ct = m.G0
	b = ct - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	ah = b + 16
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ai = cu
S:
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	if r == 0 {
		goto T
	}
	cv = m.G5
	if r != cv {
		goto U
	}
T:
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aE != 0 {
		ai = aE
		goto S
	}
	aj = 0
	N = aj
	c = aj
	d = aj
V:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	al = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	cy = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cx, al, cy)
	a = m.M
	if C == aH {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		h = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ + 1
	h = C
B:
	cC = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aN == 0 {
		goto X
	}
	cE = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	e = cE
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		f = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G43
	if cG == cH {
		goto Z
	}
	O = ah
	l = 0
	s = e
	P = -2147483648
f:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	z = Fn399(m, s, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if l == aU {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	if z == aZ {
		goto aa
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = N
	if Q == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		v = z
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		v = z
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 == 0 {
		cr = c
		cs = z
		goto E
	}
	v = z
b:
	m.G0 = b + 32
	return v
U:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
ac:
	cw = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	N = r
	c = cw
	d = ak
	goto V
E:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	v = cs
	goto b
a:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == a9 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	if f == bc {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bh = *(*int32)(unsafe.Add(a, uint32(w)+88))
	cI = m.G48
	U = 366
	if bh == n {
		J = n
		K = U
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cI)))
	if t == o {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	if bi&67108864 == 0 {
		goto ad
	}
	cK = Fn411(m, t, o)
	a = m.M
	ar = cK
F:
	if ar == 0 {
		J = n
		K = U
		goto c
	}
m:
	V = m.G1
	Fn388(m, V+4908, 366, V+2351)
	a = m.M
	Fn389(m, w, b+28, b+20, b+24)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	as = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cS, as, cT)
	a = m.M
	if E == 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		i = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bn + 1
	i = E
G:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cY = m.G43
	if cX == cY {
		goto af
	}
	W = -2147483648
	X = ah
	p = 0
	u = i
n:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = Fn399(m, u, X, W)
	a = m.M
	if p == bu {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	Y = 0
	if g == Y {
		aB = Y
		goto p
	}
	bz = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[0])))
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	c0 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, av, c0)
	a = m.M
	if H == 0 {
		goto ag
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		j = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
	j = H
I:
	c4 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[4])))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bE == 0 {
		goto ah
	}
	c6 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	k = c6
ai:
	bF = 369
	if k != 0 {
		goto aj
	}
	q = j
	B = g
	L = bF
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = N
	if ab == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto u
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	co = m.G1
	Fn388(m, co+4908, L, co+2351)
	a = m.M
	aC = 0
	if B == aC {
		v = aC
		goto b
	}
	af = B
	ag = aC
ak:
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		v = ag
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		v = ag
		goto b
	}
	cr = af
	cs = ag
	goto E
W:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto J
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aK, cA)
	a = m.M
	if cB != 0 {
		goto al
	}
	f = 0
	goto a
J:
	aL = Fn410(m, al)
	a = m.M
	if aL != 0 {
		h = aL
		goto B
	}
	f = 0
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
X:
	cF = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	e = cF
	goto Y
Z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	am = 1
	an = b + 12
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		O = an
		l = x
		s = y
		P = am
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		O = an
		l = x
		s = y
		P = am
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	O = an
	l = x
	s = y
	P = am
	goto f
aa:
	D = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R == D {
		f = D
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		f = D
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	if a8 != 0 {
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = D
	goto a
c:
	q = J
	B = 0
	L = K
	goto d
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+84))
	if -1 < cM {
		goto e
	}
	if -1 < bi {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cN&1073741824 == 0 {
		goto e
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cO&64 == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ao == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bj < 1 {
		J = n
		K = U
		goto c
	}
	ap = ao + 16
	bk = bj
ap:
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cP == o {
		goto m
	}
	bl = bk + -1
	if bl == 0 {
		J = n
		K = U
		goto c
	}
	ap = ap + 4
	bk = bl
	goto ap
e:
	cR = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	ar = cR
	goto F
ao:
	aq = t
aq:
	if aq == 0 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if bm != o {
		aq = bm
		goto aq
	}
	goto m
ar:
	cQ = m.G14
	ar = base.B2i32(o == cQ)
	goto F
p:
	J = aB
	K = 368
	goto c
ae:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto as
	}
	cU = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bo, cV)
	a = m.M
	if cW == 0 {
		aB = n
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bp = Fn410(m, as)
	a = m.M
	if bp == 0 {
		aB = n
		goto p
	}
	i = bp
	goto G
af:
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bq + 1
at:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
au:
	at = 1
	au = b + 12
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		W = at
		X = au
		p = G
		u = F
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		W = at
		X = au
		p = G
		u = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = at
	X = au
	p = G
	u = F
	goto n
ag:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto K
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bB, c2)
	a = m.M
	if c3 != 0 {
		goto av
	}
	q = Y
	B = g
	L = 369
	goto d
K:
	bC = Fn410(m, av)
	a = m.M
	if bC != 0 {
		j = bC
		goto I
	}
	q = Y
	B = g
	L = 369
	goto d
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ah:
	c7 = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	k = c7
	goto ai
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c9 = m.G43
	if c8 == c9 {
		goto aw
	}
	bM = -2147483647
	bN = ah
	A = 0
	I = k
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	Z = Fn399(m, I, bN, bM)
	a = m.M
	if A == 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	if Z != 0 {
		goto ay
	}
	q = 0
	B = g
	L = bF
	goto d
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aA:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	bM = 2
	bN = b + 12
	A = ax
	I = aw
	goto ax
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
aB:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = N
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	if aa == b2 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	af = g
	ag = g
	goto ak
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b9, b, aC, ak, al, aD, am, aE, an, aF, ao, ca, cb, cc, cd int32
	var aG, ce, cf, cg, ap, ch, aq, aH, aI, ar, aJ, as, aK, ci, aL, cj int32
	var ck, v, cl, aM, aN, cm, cn, co, d, aO, g, aP, cp, at, cq, w int32
	var aQ, aR, cr, cs, ct, aS, e, cu, cv, Q, x, aT, aU, aV, aW, cw int32
	var cx, aX, cy, au, cz, aY, y, l, aZ, z, a0, a1, f, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, cA, av, cB, A, bb, bc, cC, cD, cE, bd int32
	var c, cF, be, cG, bf, cH, cI, h, bg, cJ, bh, cK, bi, cL, cM, i int32
	var aw, bj, cN, bk, cO, bl, cP, cQ, n, bm, cR, bn, cS, bo, cT, cU int32
	var s, cV, cW, ax, ay, bp, bq, br, bs, t, B, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, az, u, C, D, E, F int32
	var G, H, bI, bJ, aA, R, S, T, U, V, W, bK, bL, I, J, K int32
	var L, N, X, Y, Z, aa, ab, bM, bN, o, p, q, r, bO, bP, bQ int32
	var bR, j, k, bS, ac, O, bT, bU, ad, bV, bW, ae, bX, bY, af, bZ int32
	var b0, b1, ag, cX, cY, cZ, ah, b2, b3, ai, b4, b5, aj, b6, b7, b8 int32
	var P int32
	var c0, c1 int64
	_, _, _ = cl, co, cZ
	aB = 0
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	if l3 == aB {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto h
	}
	if ak == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 51116
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	cl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	aM = v + 6181
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 2 {
		goto R
	}
	aN = 3
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, v+122397, b)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	b8 = m.G1
	Fn388(m, b8+51097, 3095, b8+2351)
	a = m.M
	P = 0
d:
	m.G0 = b + 112
	return P
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 51116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 30144
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, ag+122397, b+32)
	a = m.M
	goto h
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
T:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	at = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	cq = *(*int32)(unsafe.Add(a, uint32(at)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cp, at, cq)
	a = m.M
	if w == 0 {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		e = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	e = w
v:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G43
	if cu != cv {
		goto V
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
W:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
X:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cw = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cx = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[8])))
	if aX == 0 {
		goto Y
	}
	y = x
	l = aX
	aZ = b + 80
	z = Q
	a0 = 2
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
aa:
	f = m.Env.PyObject_Vectorcall(m, z, aZ, a0, l)
	a = m.M
	if y == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if f != 0 {
		goto ab
	}
	j = d
	k = 3097
a:
	bS = m.G1
	Fn388(m, bS+51097, k, bS+2351)
	a = m.M
	ac = j
	O = 0
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto z
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		P = O
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		P = O
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	if b0 != 0 {
		P = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	P = O
	goto d
q:
	switch l2 + -2 {
	case 0:
		aI = 1
		goto A
	case 1:
		goto ad
	default:
		goto O
	}
r:
	ao = 0
	ca = m.G1
	cb = Fn524(m, l3, l1+l2<<2, b+80, ao, b+64, l2, ak, ca+51116, ao)
	a = m.M
	if cb < ao {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cc != 0 {
		goto ae
	}
	cd = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aG {
		goto af
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aG + 1
af:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
ae:
	if 1 < uint32(l2) {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg == 0 {
		b1 = l2
		goto u
	}
	ap = l2 + 1
	if ap == 2 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+ap<<2)))
	if ch == 0 {
		b1 = ap
		goto u
	}
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto r
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto s
N:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	goto t
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	if aI == 0 {
		goto b
	}
	ci = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aL {
		goto al
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aL + 1
al:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	goto b
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	aI = 0
	goto A
P:
	aM = v + 7131
	goto Q
R:
	aN = 2
	goto S
U:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto B
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aR, cs)
	a = m.M
	if ct != 0 {
		goto an
	}
	j = d
	k = 3097
	goto a
B:
	aS = Fn410(m, at)
	a = m.M
	if aS != 0 {
		e = aS
		goto v
	}
	j = d
	k = 3097
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
n:
	j = f
	k = 3098
	goto a
e:
	if q == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		j = o
		k = p
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		j = o
		k = p
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		j = o
		k = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = o
	k = p
	goto a
C:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		o = X
		p = Z
		q = aa
		r = ab
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		o = X
		p = Z
		q = aa
		r = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = X
	p = Z
	q = aa
	r = ab
	goto e
f:
	if J == 0 {
		o = I
		p = K
		q = L
		r = N
		goto e
	}
	X = I
	Y = J
	Z = K
	aa = L
	ab = N
	goto C
D:
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		I = R
		J = S
		K = U
		L = V
		N = W
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		I = R
		J = S
		K = U
		L = V
		N = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	I = R
	J = S
	K = U
	L = V
	N = W
	goto f
ao:
	aA = 0
	R = d
	S = aA
	T = e
	U = 3097
	V = aA
	W = aA
	goto D
g:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if E == 0 {
		I = C
		J = D
		K = F
		L = G
		N = H
		goto f
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	goto D
Y:
	az = 0
	u = x
	C = d
	D = az
	E = Q
	F = 3097
	G = az
	H = az
	goto g
V:
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	cz = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[8])))
	if aY == au {
		goto ao
	}
	y = au
	l = aY
	aZ = b + 84
	z = e
	a0 = -2147483647
	goto Z
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	ba = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[0])))
	av = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[9])))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, av, cB)
	a = m.M
	if A == 0 {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		c = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	c = A
G:
	cF = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[10])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bf == 0 {
		goto aq
	}
	cH = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	h = cH
ar:
	if h != 0 {
		goto as
	}
	bg = 0
	X = f
	Y = c
	Z = 3098
	aa = bg
	ab = bg
	goto C
ap:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto at
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bc, cD)
	a = m.M
	if cE == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bd = Fn410(m, av)
	a = m.M
	if bd == 0 {
		goto n
	}
	c = bd
	goto G
aq:
	cI = m.Env.PyObject_GetAttr(m, f, be)
	a = m.M
	h = cI
	goto ar
as:
	cJ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bi == 0 {
		goto au
	}
	cL = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	i = cL
av:
	aw = 0
	if i != 0 {
		goto aw
	}
	bj = 0
	u = h
	C = f
	D = c
	E = aw
	F = 3098
	G = bj
	H = bj
	goto g
au:
	cM = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	i = cM
	goto av
aw:
	cN = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[12])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bl == 0 {
		goto ax
	}
	cP = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, g, bk)
	a = m.M
	n = cP
ay:
	bm = 3099
	if n != 0 {
		goto az
	}
	u = h
	C = f
	D = c
	E = aw
	F = bm
	G = i
	H = 0
	goto g
ax:
	cQ = m.Env.PyObject_GetAttr(m, g, bk)
	a = m.M
	n = cQ
	goto ay
az:
	cR = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[13])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bo == 0 {
		goto aA
	}
	cT = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, g, bn)
	a = m.M
	s = cT
aB:
	if s != 0 {
		goto aC
	}
	u = h
	C = f
	D = c
	E = aw
	F = bm
	G = i
	H = n
	goto g
aA:
	cU = m.Env.PyObject_GetAttr(m, g, bn)
	a = m.M
	s = cU
	goto aB
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G43
	if cV == cW {
		goto aD
	}
	t = 0
	B = c
	bt = b + 80 | 4
	bu = -2147483644
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bv = Fn399(m, B, bt, bu)
	a = m.M
	if t == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bv == 0 {
		goto n
	}
	ac = f
	O = bv
	goto ac
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aF:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aG:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	t = ay
	B = ax
	bt = b + 80
	bu = 5
	goto aE
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, J, aF, o, K, x, L, y, N, z, aG, aH, A, O, B int32
	var P, p, aI, aJ, aK, C, aL, aM, Q, D, E, R, aN, S, T, F int32
	var g, h, aO, aP, aQ, aR, U, V, aS, aT, aU, G, aV, j, W, X int32
	var aW, aX, aY, Y, c, aZ, Z, a0, aa, a1, a2, e, q, ab, a3, a4 int32
	var H, I, ac, ad, ae, af, k, ag, i, ah, d, ai, aj, ak, al, am int32
	var a5, a6, r, an, ao, ap, aq, ar, as, at, au, f, s, av, aw, t int32
	var ax, ay, l, u, a7, a8, a9, v, az, aA, w, aB, aC, aD, n int32
	var ba int64
	_, _ = aK, a9
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	ba = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 19717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aD = m.G1
	Fn388(m, aD+19698, 4192, aD+2351)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 19717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+122397, b+32)
	a = m.M
	goto b
x:
	l = g + 2
	goto a
y:
	l = g + 3
	goto a
e:
	V = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aU, G, aV)
	a = m.M
	if j == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
m:
	aZ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[17])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aa == 0 {
		goto A
	}
	a1 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	e = a1
B:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto C
	}
	if 1073741823 < q {
		goto n
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G43
	if a3 == a4 {
		goto D
	}
	k = e
	ag = b + 60
	i = 0
	ah = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = Fn399(m, k, ag, ah)
	a = m.M
	if i == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if d == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	r = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if r != 0 {
		goto G
	}
	ap = m.G1
	Fn388(m, ap+19698, 4207, ap+2351)
	a = m.M
G:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		f = r
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		f = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		n = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = f
	goto d
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
I:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		l = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto I
	}
	F = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 72 + F<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		l = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	l = g + 1
	goto a
u:
	C = 0
	aL = m.G1
	aM = Fn524(m, l3, K, b+56, C, b+72, l2, o, aL+19717, C)
	a = m.M
	if aM < C {
		goto b
	}
	goto q
k:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aG = m.G1
	aH = Fn524(m, l3, K, b+56, z, b+72, l2, o, aG+19717, z)
	a = m.M
	if aH < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto y
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto J
	}
	goto e
r:
	f = 0
	goto i
h:
	au = m.G1
	Fn388(m, au+19698, 4206, au+2351)
	a = m.M
	goto r
z:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, X, aX)
	a = m.M
	if aY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn410(m, G)
	a = m.M
	if Y == 0 {
		goto h
	}
	c = Y
	goto m
A:
	a2 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	e = a2
	goto B
C:
	if 1073741823 < q {
		goto s
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	at = m.G1
	Fn388(m, at+19698, 4206, at+2351)
	a = m.M
	goto r
D:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	k = H
	ag = b + 56
	i = I
	ah = 2
	goto E
}
func Fn2149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, cr, b, k, ag, aB, cs, ah, ct, A, aC, aD, cu, cv, cw, aE int32
	var o, cx, cy, I, ai, aF, aG, aH, aI, aJ, aK, B, aL, aM, cz, J int32
	var aN, aO, aP, aQ, aR, n, aS, cA, cB, aT, aU, aV, aW, aX, K, cC int32
	var aY, cD, aj, L, N, O, aZ, c, P, C, a0, e, l, cE, cF, a1 int32
	var cG, ak, a2, al, a3, a4, am, Q, an, a5, cH, cI, cJ, a6, a7, a8 int32
	var d, s, a9, ba, D, cK, ao, t, cL, bb, ap, bc, aq, bd, cM, u int32
	var f, g, be, bf, cN, ar, cO, E, bg, bh, cP, cQ, cR, as, q, cS int32
	var cT, R, S, bi, bj, bk, bl, F, y, bm, bn, G, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, T, bD, cU, U, bE int32
	var bF, at, V, bG, bH, bI, bJ, cV, v, r, cW, bK, cX, cY, cZ, c0 int32
	var c1, au, bL, av, bM, c2, bN, aw, bO, c3, c4, ax, bP, ay, bQ, bR int32
	var az, bS, bT, bU, W, bV, bW, bX, X, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, Y, b6, b7, b8, b9, Z, ca, cb, c5, cc, h, i, j, aa, cd int32
	var ce, w, z, p, ab, cf, cg, ch, ci, ac, cj, ck, cl, aA, ad, ae int32
	var cm, cn, x, af, co, cp, cq int32
	H = 0
	cr = m.G0
	b = cr - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	k = m.Env.PyList_New(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		goto P
	}
	w = H
	z = 154
	p = 0
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ab == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	if p == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	cl = m.G1
	Fn2018(m, cl+28810, z, cl+2120)
	a = m.M
	aA = 0
	if k == aA {
		x = w
		af = aA
		goto k
	}
	ad = w
	ae = aA
Q:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		x = ad
		af = ae
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		x = ad
		af = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	x = ad
	af = ae
k:
	if x == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	m.G0 = b + 32
	return af
P:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	aB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[20])))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ah, ct)
	a = m.M
	if A == ag {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		o = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	o = A
A:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = m.G43
	if cx == cy {
		goto S
	}
	aJ = 0
	aK = b + 16
	B = o
	aL = -2147483648
T:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	cz = Fn2021(m, B, aK, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cz
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == aM {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n != 0 {
		goto U
	}
	w = aP
	z = 155
	p = 0
	goto d
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aa == 0 {
		w = h
		z = i
		p = j
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		w = h
		z = i
		p = j
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		w = h
		z = i
		p = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = h
	z = i
	p = j
	goto d
C:
	cc = 0
	h = cc
	i = 155
	j = cc
	goto a
R:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto V
	}
	cu = m.G11
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aD, cv)
	a = m.M
	if cw == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aE = Fn2025(m, ah)
	a = m.M
	if aE == 0 {
		goto C
	}
	o = aE
	goto A
S:
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
W:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
X:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	aJ = I
	aK = b + 12
	B = ai
	aL = 1
	goto T
U:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cA = m.G20
	if aS == cA {
		goto Y
	}
	cB = m.G21
	if aS != cB {
		goto Z
	}
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if aT <= 1073741823 {
		goto aa
	}
	c = n
	P = 0
	C = 0
n:
	cq = 16
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	e = a0
	l = P
b:
	if C != 0 {
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE != cF {
		goto ac
	}
	if a1 <= l {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cG+l<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if a2 < 1073741824 {
		a4 = a2
		am = ak
		goto E
	}
	Q = ak
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	d = Q
	s = l + 1
ad:
	if e == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ao = cK
ae:
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	if t == 0 {
		goto af
	}
	cL = m.G5
	if t != cL {
		goto ag
	}
af:
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bb != 0 {
		ao = bb
		goto ae
	}
	ap = 0
	u = ap
	f = ap
	g = ap
ah:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	bf = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	ar = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[21])))
	cO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ar, cO)
	a = m.M
	if E == be {
		goto ai
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bg + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	q = E
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cT = m.G43
	if cS == cT {
		goto al
	}
	F = q
	y = 0
	bm = -2147483647
	bn = b + cq
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	G = Fn2021(m, F, bn, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	if y == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	if G == bs {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	if f == bv {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bC <= T {
		goto I
	}
	if T <= bC>>1 {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T + 1
	cU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(cU+T<<2))) = d
	e = d
	l = s
	goto b
J:
	if 1073741823 < aj {
		c = L
		P = N
		C = O
		goto n
	}
	aZ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		c = L
		P = N
		C = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = L
	P = N
	C = O
	goto n
Z:
	aW = 0
	aX = 155
	K = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if K != 0 {
		goto ap
	}
	h = aW
	i = aX
	j = 0
	goto a
aa:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	aV = 0
	aj = aU
	L = n
	N = aV
	O = aV
	goto J
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	if aY == 0 {
		h = aW
		i = aX
		j = K
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = cD
	L = K
	N = -1
	O = aY
	goto J
aq:
	h = d
	i = 161
	j = c
	goto a
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a8 = m.Env.PyList_AsTuple(m, k)
	a = m.M
	if a8 != 0 {
		ad = e
		ae = a8
		goto Q
	}
	h = e
	i = 163
	j = 0
	goto a
ab:
	an = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	if an != 0 {
		d = an
		s = l
		goto ad
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto e
	}
	cH = m.G22
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn2056(m, a5, cI)
	a = m.M
	if cJ != 0 {
		goto ar
	}
	h = e
	i = 155
	j = c
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(am))) = a4 + 1
	Q = am
	goto F
ac:
	if a1 <= l {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+cq+l<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a3 {
		Q = al
		goto F
	}
	a4 = a3
	am = al
	goto E
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bc + 1
as:
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + 1
at:
	cM = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	f = aq
	g = cM
	goto ah
I:
	c5 = m.Env.PyList_Append(m, k, d)
	a = m.M
	if c5 != -1 {
		e = d
		l = s
		goto b
	}
	goto aq
c:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == at {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+88))
	cV = m.G3
	if bJ == bI {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	r = *(*int32)(unsafe.Add(a, uint32(cV)))
	if v == r {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(cW)+84))
	if bK&67108864 == 0 {
		goto au
	}
	cX = Fn2026(m, v, r)
	a = m.M
	ax = cX
L:
	if ax == 0 {
		goto f
	}
u:
	bP = m.G1
	Fn2018(m, bP+28810, 157, bP+2120)
	a = m.M
	Fn2019(m, D, b+28, b+20, b+24)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == bU {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	bX = *(*int32)(unsafe.Add(a, uint32(D)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = u
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	if X == bY {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if g == 0 {
		e = d
		l = s
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		e = d
		l = s
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		e = d
		l = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = d
	l = s
	goto b
ai:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto av
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bh, cQ)
	a = m.M
	if cR == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	as = Fn2025(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	if as == 0 {
		goto c
	}
	q = as
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bj + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	F = S
	y = R
	bm = 2
	bn = b + 12
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = u
	if Y == 0 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	Z = 157
	if g != 0 {
		goto ay
	}
	h = d
	i = Z
	j = c
	goto a
au:
	cY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+84))
	if -1 < cZ {
		goto g
	}
	if -1 < bK {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if c0&1073741824 == 0 {
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if c1&64 == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if au == 0 {
		goto az
	}
	bL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bL < 1 {
		goto f
	}
	av = au + 16
	bM = bL
aA:
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c2 == r {
		goto u
	}
	bN = bM + -1
	if bN == 0 {
		goto f
	}
	av = av + 4
	bM = bN
	goto aA
g:
	c4 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	ax = c4
	goto L
az:
	aw = v
aB:
	if aw == 0 {
		goto aC
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bO != r {
		aw = bO
		goto aB
	}
	goto u
aC:
	c3 = m.G14
	ax = base.B2i32(r == c3)
	goto L
ay:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(ca <= 1073741823) {
		h = d
		i = Z
		j = c
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		h = d
		i = Z
		j = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = Z
	j = c
	goto a
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, cy, b, cz, aF, aG, a5, cA, cB, o, ad, cC, cD, cE, ae, a6 int32
	var d, cF, cG, cH, af, cI, cJ, cK, a7, a8, a9, cL, cM, ba, bb, ag int32
	var bc, cN, aH, ah, bd, cO, aI, ai, be, cP, bf, aj, bg, bh, B, cQ int32
	var cR, cS, cT, bi, bj, bk, cU, cV, cW, ak, bl, al, bm, am, bn, an int32
	var bo, g, cX, cY, C, u, aJ, cZ, bp, D, c0, ao, c1, aK, c2, c3 int32
	var bq, br, e, c, f, i, c4, c5, c6, c7, bs, bt, bu, bv, bw, c8 int32
	var c9, v, bx, by, aL, h, bz, bA, bB, bC, aM, da, bD, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, ap, aq, bE, bF, j, aN, dm, bG int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, ar, bH, l, dy, dz int32
	var bI, dA, dB, bJ, bK, bL, bM, bN, aO, bO, bP, bQ, bR, as, aP, bS int32
	var aQ, bT, bU, bV, at, au, E, F, bW, bX, dC, dD, dE, dF, dG, G int32
	var bY, bZ, b0, b1, b2, b3, aR, aS, aT, aU, n, b4, b5, b6, b7, b8 int32
	var av, b9, ca, cb, cc, cd, ce, aV, aW, aX, aY, aZ, a0, a1, a2, H int32
	var I, J, K, L, N, O, P, cf, cg, Q, R, S, T, U, V, W int32
	var aw, ax, ay, az, aA, aB, aC, ch, ci, X, Y, Z, aa, p, aD, cj int32
	var ck, cl, a3, w, x, y, z, A, cm, cn, q, r, s, t, co, cp int32
	var cq, cr, cs, ct, ab, cu, k, aE, cv, cw, cx, ac int32
	var dH int64
	_, _, _, _, _ = cE, cK, cT, cW, dG
	a4 = 0
	cy = m.G0
	b = cy - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	cz = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	if l3 == a4 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 41511
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 122975
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, af+122397, b+48)
	a = m.M
b:
	cx = m.G1
	Fn3437(m, cx+41490, 846, cx+976)
	a = m.M
	ac = 0
d:
	m.G0 = b + 128
	return ac
a:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		ac = k
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cv {
		ac = k
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cw
	if cw != 0 {
		ac = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ac = k
	goto d
c:
	cu = m.G1
	Fn3437(m, cu+41490, ab, cu+976)
	a = m.M
	k = 0
	goto a
e:
	if s == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if q == 0 {
		k = r
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		k = r
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = r
	goto a
f:
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		q = w
		r = x
		s = y
		t = A
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		q = w
		r = x
		s = y
		t = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = w
	r = x
	s = y
	t = A
	goto e
g:
	if p == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	cl = m.G1
	Fn3437(m, cl+41490, aD, cl+976)
	a = m.M
	a3 = 0
	if Z == a3 {
		q = X
		r = a3
		s = Y
		t = aa
		goto e
	}
	w = X
	x = a3
	y = Y
	z = Z
	A = aa
	goto f
t:
	ch = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ch {
		X = aw
		Y = ay
		Z = az
		aa = aA
		p = aB
		aD = aC
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ci
	if ci != 0 {
		X = aw
		Y = ay
		Z = az
		aa = aA
		p = aB
		aD = aC
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	X = aw
	Y = ay
	Z = az
	aa = aA
	p = aB
	aD = aC
	goto g
h:
	if R == 0 {
		X = Q
		Y = S
		Z = T
		aa = U
		p = V
		aD = W
		goto g
	}
	aw = Q
	ax = R
	ay = S
	az = T
	aA = U
	aB = V
	aC = W
	goto t
n:
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cf {
		Q = H
		R = I
		S = J
		T = K
		U = L
		V = N
		W = P
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cg
	if cg != 0 {
		Q = H
		R = I
		S = J
		T = K
		U = L
		V = N
		W = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	Q = H
	R = I
	S = J
	T = K
	U = L
	V = N
	W = P
	goto h
u:
	if a1 == 0 {
		Q = aV
		R = aW
		S = aX
		T = aY
		U = aZ
		V = a0
		W = a2
		goto h
	}
	H = aV
	I = aW
	J = aX
	K = aY
	L = aZ
	N = a0
	O = a1
	P = a2
	goto n
v:
	cd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	aV = b6
	aW = b7
	aX = cb
	aY = cc
	aZ = b5
	a0 = b8
	a1 = b9
	a2 = ca
	goto u
x:
	n = 0
	b4 = 862
	if aT == n {
		aV = n
		aW = aR
		aX = n
		aY = n
		aZ = n
		a0 = aS
		a1 = aU
		a2 = b4
		goto u
	}
	b5 = n
	b6 = n
	b7 = aR
	b8 = aS
	av = aT
	b9 = aU
	ca = b4
	cb = n
	cc = n
	goto v
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	aR = bY
	aS = bZ
	aT = b0
	aU = b1
	goto x
i:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	dC = Fn3657(m)
	a = m.M
	if dC != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	dD = m.G1
	dE = m.G25
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+59132, b+32)
	a = m.M
R:
	G = 0
	if u == G {
		aR = G
		aS = G
		aT = E
		aU = F
		goto x
	}
	bY = G
	bZ = G
	b0 = E
	b1 = F
	goto y
B:
	bV = m.G1
	Fn3437(m, bV+41490, bT, bV+976)
	a = m.M
	w = c
	x = 0
	y = f
	z = bU
	A = i
	goto f
o:
	bT = aQ
	bU = e
	goto B
C:
	if bu == 0 {
		goto S
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
T:
	bw = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	v = m.Env.PyObject_VectorcallMethod(m, c9, b+112, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if v != 0 {
		goto U
	}
	aQ = 867
	goto o
E:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bt + 1
	k = d
	goto a
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G21
	if a9 == cL {
		goto W
	}
	cM = m.G20
	if a9 != cM {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != 4 {
		B = ba
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bc {
		aH = bb
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bc + 1
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = cN
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		aI = aH
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = cO
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		bf = aI
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
	cP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = cP
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bg {
		e = ag
		c = aj
		f = ah
		i = ai
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg + 1
	e = ag
	c = aj
	f = ah
	i = ai
j:
	c4 = m.G31
	if c == c4 {
		goto G
	}
	c5 = m.G30
	if c == c5 {
		goto G
	}
	c6 = m.G5
	if c != c6 {
		goto ab
	}
G:
	c7 = m.G31
	bu = base.B2i32(c == c7)
	goto C
ac:
	if o == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+87)))
	if cG&4 == 0 {
		goto E
	}
	cH = m.Env.PyObject_Size(m, d)
	a = m.M
	switch cH + 1 {
	case 0:
		ab = 861
		goto c
	default:
		goto E
	case 5:
		goto V
	}
r:
	if l2 != 1 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a6 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a6 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	d = ae
	goto p
s:
	cA = m.G1
	cB = Fn3632(m, l3, l1+l2<<2, b+112, b+108, l2, aF, cA+41511)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cB < 0 {
		goto ac
	}
	if l2 != 0 {
		d = o
		goto p
	}
	if o != 0 {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad + 41511
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad + 122975
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, ad+122397, b+80)
	a = m.M
	goto b
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto s
X:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto af
	}
	ab = 862
	goto c
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl + 1
ah:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
ai:
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bn + 1
aj:
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bo {
		e = ak
		c = an
		f = al
		i = am
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bo + 1
	e = ak
	c = an
	f = al
	i = am
	goto j
F:
	if B < 5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	cQ = m.G1
	cR = m.G25
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, cQ+122481, b)
	a = m.M
	ab = 862
	goto c
W:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh == 4 {
		goto ag
	}
	B = bh
	goto F
ak:
	bi = 862
	if B < 0 {
		ab = bi
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	bj = m.G1
	if B == 1 {
		goto al
	}
	bk = 30144
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj + bk
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, bj+59132, b+16)
	a = m.M
	ab = bi
	goto c
al:
	bk = 122975
	goto am
af:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	u = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if u == 0 {
		aJ = 0
		at = cX + 30144
		au = aJ
		E = aJ
		F = aJ
		goto i
	}
	cZ = m.G1
	bp = 0
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if D == 0 {
		at = cZ + 122975
		au = 1
		E = 0
		F = bp
		goto i
	}
	c0 = m.G1
	ao = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ao == 0 {
		at = c0 + 30144
		au = 2
		E = D
		F = bp
		goto i
	}
	c1 = m.G1
	aK = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aK == 0 {
		at = c1 + 30144
		au = 3
		E = D
		F = ao
		goto i
	}
	c2 = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c3 = Fn3658(m, c2, 4)
	a = m.M
	if !(0 <= c3) {
		bY = aK
		bZ = g
		b0 = D
		b1 = ao
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	e = u
	c = aK
	f = D
	i = ao
	goto j
ab:
	bs = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bs {
		bu = bs
		goto C
	}
	aQ = 863
	goto o
q:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = m.G17
	if aN != dm {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		l = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
	l = c
I:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	bI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	dA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bK = 25
	bL = 31
	bM = 2
	bN = 7
	aO = Fn3679(m, b+112, 3, dA+dB+1, bJ<<(uint(bK)%32)>>(uint(bL)%32)+int32(uint32(bJ)>>(uint(bM)%32))&bN|(bI<<(uint(bK)%32)>>(uint(bL)%32)+int32(uint32(bI)>>(uint(bM)%32))&bN))
	a = m.M
	if aO != 0 {
		goto ao
	}
	H = c
	I = l
	J = f
	K = h
	L = i
	N = 0
	O = j
	P = 870
	goto n
S:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aq != 0 {
		goto ap
	}
	aQ = 872
	goto o
U:
	aL = 0
	h = Fn3627(m, v, aL, aL)
	a = m.M
	if h == 0 {
		aw = c
		ax = v
		ay = f
		az = e
		aA = i
		aB = aL
		aC = 867
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = m.G17
	if aM != da {
		goto aq
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		j = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bD + 1
	j = h
	goto q
aq:
	db = m.G36
	if aM != db {
		goto ar
	}
	dc = m.G36
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+44))
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ap = de
L:
	if ap != 0 {
		j = ap
		goto q
	}
	bT = 870
	bU = h
	goto B
ar:
	df = m.G35
	if aM == df {
		dg = m.G35
		dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
		di = m.T0[dh].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ap = di
		goto L
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[25])))
	dl = m.Env.PyObject_Format(m, h, dk)
	a = m.M
	ap = dl
	goto L
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = e
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = f
	w = c
	x = aq
	y = f
	z = e
	A = i
	goto f
an:
	dn = m.G36
	if aN != dn {
		goto au
	}
	do = m.G36
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ar = dq
M:
	if ar != 0 {
		l = ar
		goto I
	}
	bH = 0
	H = c
	I = bH
	J = f
	K = h
	L = i
	N = bH
	O = j
	P = 870
	goto n
au:
	dr = m.G35
	if aN == dr {
		ds = m.G35
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ar = du
		goto M
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[25])))
	dx = m.Env.PyObject_Format(m, c, dw)
	a = m.M
	ar = dx
	goto M
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	as = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if as == 0 {
		aP = 0
		b5 = i
		b6 = c
		b7 = aP
		b8 = aP
		av = aO
		b9 = aP
		ca = 870
		cb = f
		cc = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = aO
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = f
	w = c
	x = as
	y = f
	z = h
	A = i
	goto f
}
func Fn3941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, d, bi, f, j, x, y, aa, bj, bk, bl, z, ab, bm, A int32
	var ac, bn, B, ad, bo, bp, ae, bq, br, bs, bt, af, bu, bv, bw, bx int32
	var ag, by, bz, bA, bB, C, ah, bC, bD, ai, bE, bF, bG, bH, D, aj int32
	var bI, bJ, ak, bK, bL, bM, bN, al, bO, bP, bQ, bR, am, bS, bT, an int32
	var bU, k, ao, E, bV, l, bW, bX, bY, n, ap, bZ, F, aq, b0, G int32
	var ar, b1, H, as, b2, b3, at, b4, b5, b6, b7, au, b8, b9, ca, cb int32
	var av, cc, cd, ce, cf, I, aw, cg, ch, ax, ci, cj, ck, cl, J, ay int32
	var cm, cn, az, co, cp, cq, cr, aA, cs, ct, cu, cv, aB, cw, cx, aC int32
	var cy, o, aD, g, aE, p, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, aF, cz, aG, aH, q, cA, r, cB, cC, cD, s, Y, t int32
	var aI, aJ, aK, aL, cE, aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, cF, u, cG, cH, a4, cI, v, a5 int32
	var a6, h, a7, a8, a9, ba, bb, bc, i, Z, w, bd, be, bf, bg int32
	var e, cJ, cK, cL, cM, cN, cO, cP int64
	_, _, _ = bY, cA, cD
	bh = m.G0
	b = bh - 192
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	d = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < j {
		s = j
		goto c
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 23216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, r+122397, b)
	a = m.M
	s = 0
c:
	Y = s
o:
	t = *(*int32)(unsafe.Add(a, uint32(b+128+Y)))
	if t == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	aK = Y + 4
	if aK != 56 {
		Y = aK
		goto o
	}
	aL = m.G1
	Fn3808(m, aL+23143, 122, aL+1758)
	a = m.M
	bg = 0
p:
	m.G0 = b + 192
	return bg
a:
	Z = 0
q:
	w = *(*int32)(unsafe.Add(a, uint32(b+128+Z)))
	if w == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	bf = Z + 4
	if bf != 56 {
		Z = bf
		goto q
	}
	bg = i
	goto p
i:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	i = bb
	goto a
f:
	a7 = m.G1
	Fn3808(m, a7+23143, 122, a7+1758)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		i = 0
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 0
	if a9 != 0 {
		i = ba
		goto a
	}
	bb = ba
	bc = h
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aQ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = W
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aT + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aU {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aU + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a1 + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a2 + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + 1
E:
	cF = m.G2
	u = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	v = Fn3929(m, cG, cF+2310, cH, c, a4, a4, cI)
	a = m.M
	if v == 0 {
		h = c
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		i = v
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 == 0 {
		bb = v
		bc = c
		goto i
	}
	i = v
	goto a
k:
	cE = *(*int32)(unsafe.Add(a, uint32(p)+152))
	aM = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if aM != 0 {
		c = aM
		goto j
	}
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		h = aN
		goto f
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	h = aP
	goto f
b:
	aE = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[38])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+176))
	L = *(*int32)(unsafe.Add(a, uint32(b)+172))
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	O = *(*int32)(unsafe.Add(a, uint32(b)+164))
	P = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[39])))
	if aF < 1 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cz != 68 {
		goto k
	}
	aG = m.G1
	aH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[39]))) = aH
	q = *(*int32)(unsafe.Add(a, uint32(aG+917092+aH<<2)+700))
	base.MemoryFill(m, q, int32(0), int32(68))
	cA = m.Env.PyObject_Init(m, q, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto j
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if ap < 1073741824 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
l:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
H:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b0 != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 != 0 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		goto M
	}
	b3 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < at {
		goto N
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = at + 1
N:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b6 != 0 {
		goto O
	}
	b7 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < au {
		goto P
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = au + 1
P:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
O:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		goto Q
	}
	cb = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < av {
		goto R
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = av + 1
R:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cd
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ce != 0 {
		goto S
	}
	cf = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[40])))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
S:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cg != 0 {
		goto U
	}
	ch = m.G30
	ax = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ax {
		goto V
	}
	ci = m.G30
	*(*int32)(unsafe.Add(a, uint32(ci))) = ax + 1
V:
	cj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
U:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ck != 0 {
		goto W
	}
	cl = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[41])))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
W:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cm != 0 {
		goto Y
	}
	cn = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < az {
		goto Z
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = az + 1
Z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cq != 0 {
		goto aa
	}
	cr = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aA {
		goto ab
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aA + 1
ab:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cu != 0 {
		goto ac
	}
	cv = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aB {
		goto ad
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aB + 1
ad:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aC != 0 {
		g = aC
		goto b
	}
	cy = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[42])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	g = o
	goto b
h:
	bj = m.G1
	bk = Fn3927(m, l3, l1+l2<<2, b+64, b+128, l2, x, bj+23216)
	a = m.M
	if bk < 0 {
		s = j
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bl != 0 {
		goto af
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
af:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm != 0 {
		goto ah
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bn != 0 {
		goto aj
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bo != 0 {
		goto al
	}
	bp = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ae {
		goto am
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae + 1
am:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
al:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bs != 0 {
		goto an
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto ao
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
ao:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
an:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw != 0 {
		goto ap
	}
	bx = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ag {
		goto aq
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ag + 1
aq:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA != 0 {
		goto ar
	}
	bB = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[40])))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bC != 0 {
		goto at
	}
	bD = m.G30
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ai {
		goto au
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = ai + 1
au:
	bF = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
at:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bG != 0 {
		goto av
	}
	bH = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
av:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI != 0 {
		goto ax
	}
	bJ = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ak {
		goto ay
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ak + 1
ay:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bM != 0 {
		goto az
	}
	bN = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < al {
		goto aA
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = al + 1
aA:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bQ != 0 {
		goto aB
	}
	bR = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < am {
		goto aC
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = am + 1
aC:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bT
aB:
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if an != 0 {
		E = an
		goto aD
	}
	bU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[42])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	E = k
aD:
	if l2 != 0 {
		g = E
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV != 0 {
		g = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 23216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, l+122397, b+32)
	a = m.M
	s = j
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bZ != 0 {
		goto H
	}
	goto l
	goto l
}
func Fn6535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, bX, b, A, v, bY, Q, o, bZ, af, R, ag, S, ah, b0, p int32
	var e, f, B, ai, b1, b2, b3, b4, aj, b5, ak, b6, b7, c, al, am int32
	var b8, b9, C, an, T, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, ca, cb, cc, aB, U, aC, aD, aE, aF, aG, cd, D, w, q int32
	var l, ce, aH, cf, cg, ch, ci, cj, V, aI, W, aJ, ck, aK, X, aL int32
	var cl, cm, Y, aM, d, aN, r, aO, aP, cn, co, g, aQ, aR, cp, cq int32
	var cr, cs, ct, aS, aT, aU, aV, s, aW, cu, cv, E, aX, aY, cw, aZ int32
	var a0, a1, a2, F, a3, a4, a5, a6, G, a7, a8, a9, H, ba, bb, bc int32
	var bd, be, bf, Z, aa, bg, bh, bi, bj, cx, cy, cz, cA, i, j, bk int32
	var k, ab, cB, bl, bm, ac, bn, x, bo, ad, bp, y, z, bq, br, bs int32
	var bt, I, bu, bv, bw, bx, by, bz, t, J, K, cC, cD, L, bA, bB int32
	var bC, bD, bE, bF, n, h, bG, N, bH, bI, bJ, bK, bL, bM, O, bN int32
	var bO, P, bP, bQ, bR, bS, bT, bU, bV, bW, ae int32
	_, _, _, _ = b3, cc, cz, cD
	u = 0
	bX = m.G0
	b = bX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Q = bY
O:
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	if o == 0 {
		goto P
	}
	bZ = m.G5
	if o != bZ {
		goto Q
	}
P:
	af = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if af != 0 {
		Q = af
		goto O
	}
	R = 0
	p = R
	e = R
	f = R
R:
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if B != 0 {
		goto S
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 66154
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, ai+76502, b+16)
	a = m.M
A:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
d:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cd = m.G70
	D = 419
	w = 0
	if aG == w {
		n = D
		h = w
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cd)))
	if q == l {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if aH&67108864 == 0 {
		goto T
	}
	cf = Fn6484(m, q, l)
	a = m.M
	Y = cf
B:
	if Y == 0 {
		n = D
		h = w
		goto a
	}
g:
	aM = m.G1
	Fn6319(m, aM+57499, 419, aM+2662)
	a = m.M
	Fn6478(m, v, b+76, b+68, b+72)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
U:
	r = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if r != 0 {
		goto V
	}
	bi = 421
W:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 74687
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, bj+76502, b)
	a = m.M
	cA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i = cA
	j = bi
c:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	if k == ab {
		goto X
	}
	cB = m.G5
	if k != cB {
		goto Y
	}
X:
	if k == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bp = 0
	y = bp
	z = bp
	bq = ab
Z:
	Fn6478(m, i, b+64, b+60, b+56)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bq
	if I == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if cC == t {
		goto D
	}
	cD = m.Env.PyException_SetTraceback(m, K, t)
	a = m.M
D:
	L = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = K
	if L == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if t == 0 {
		n = j
		h = d
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		n = j
		h = d
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		n = j
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	h = d
a:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = p
	if N == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bT = m.G1
	Fn6319(m, bT+57499, n, bT+2662)
	a = m.M
	ae = 0
E:
	m.G0 = b + 80
	return ae
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
aa:
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
ab:
	b0 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	e = S
	f = b0
	goto R
b:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		ae = bU
		goto E
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	ae = bW
	goto E
F:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
S:
	b4 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[43])))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ak == 0 {
		goto ac
	}
	b6 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, B, aj)
	a = m.M
	c = b6
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	if c == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
ae:
	am = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if am == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	C = m.Env.PyObject_VectorcallMethod(m, b9, b+48, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an < 1073741824 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
t:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if C == ar {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto G
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto b
	}
	goto F
ac:
	b7 = m.Env.PyObject_GetAttr(m, B, aj)
	a = m.M
	c = b7
	goto ad
af:
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 54816
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aA+76502, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB < 1073741824 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto d
ag:
	T = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = T
aj:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto t
ai:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao
	goto aj
ah:
	U = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aD = U
al:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
ak:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC
	goto al
T:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if -1 < ch {
		goto e
	}
	if -1 < aH {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ci&1073741824 == 0 {
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if cj&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if V == 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aI < 1 {
		n = D
		h = w
		goto a
	}
	W = V + 16
	aJ = aI
an:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if ck == l {
		goto g
	}
	aK = aJ + -1
	if aK == 0 {
		n = D
		h = w
		goto a
	}
	W = W + 4
	aJ = aK
	goto an
e:
	cm = m.Env.PyErr_GivenExceptionMatches(m, q, l)
	a = m.M
	Y = cm
	goto B
am:
	X = q
ao:
	if X == 0 {
		goto ap
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if aL != l {
		X = aL
		goto ao
	}
	goto g
ap:
	cl = m.G14
	Y = base.B2i32(l == cl)
	goto B
V:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
aq:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	g = m.Env.PyObject_VectorcallMethod(m, co, b+48, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto H
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if g == 0 {
		cp = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		i = cp
		j = 421
		goto c
	}
	cq = m.G31
	if g == cq {
		goto I
	}
	cr = m.G30
	if g == cr {
		goto I
	}
	cs = m.G5
	if g != cs {
		goto ar
	}
I:
	ct = m.G31
	aT = base.B2i32(g == ct)
as:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if aT != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if s != 0 {
		goto at
	}
	bi = 422
	goto W
au:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 421
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		i = Z
		j = aa
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		i = Z
		j = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = Z
	j = aa
	goto c
ar:
	aS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aS < 0 {
		goto au
	}
	aT = aS
	goto as
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = p
	if H == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if f == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf == 0 {
		goto F
	}
	goto b
at:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	E = m.Env.PyObject_VectorcallMethod(m, cv, b+48, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if E == 0 {
		cw = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		i = cw
		j = 422
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn + 1
aw:
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x != 0 {
		goto ax
	}
	ad = 0
N:
	y = ad
	z = ac
	bq = k
	goto Z
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		ad = x
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
	ad = x
	goto N
}
func Fn7085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, bZ, b, c, b0, b1, ap, b2, b3, b4, aq, ar, b5, W, b6, A int32
	var as, at, b7, b8, b9, X, ca, cb, au, cc, av, aw, k, cd, ce, I int32
	var J, ax, ay, az, aA, aB, B, t, aC, aD, u, aE, aF, aG, aH, aI int32
	var aJ, aK, K, aL, aM, Y, aN, aO, aP, cf, Z, q, cg, aQ, aa, aR int32
	var ab, aS, ch, e, f, g, ci, aT, ac, cj, aU, ck, cl, l, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, cm, ad, cn, C int32
	var a9, ba, co, cp, cq, ae, cr, cs, ct, cu, cv, L, cw, cx, cy, cz int32
	var af, ag, cA, n, cB, cC, D, E, bb, bc, ah, ai, bd, be, r, F int32
	var N, O, G, bf, bg, bh, bi, bj, aj, bk, bl, bm, bn, bo, cD, cE int32
	var bp, cF, cG, cH, cI, h, i, v, j, bq, P, br, bs, bt, bu, bv int32
	var bw, o, cJ, cK, w, x, bx, by, ak, al, bz, bA, s, p, Q, R int32
	var bB, y, bC, bD, bE, bF, bG, bH, bI, bJ, bK, am, bL, bM, an, bN int32
	var cL, bO, S, bP, bQ, d, T, bR, bS, H, U, bT, bU, V, bV, bW int32
	var cM, bX, cN, bY int32
	var ao int64
	_ = cv
	z = 0
	bZ = m.G0
	b = bZ - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b0 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
		bY = z
	}
P:
	m.G0 = b + 32
	return bY
d:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bY = cN
	goto P
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto d
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM == 0 {
		goto f
	}
	Fn7095(m, 0)
	a = m.M
	bX = m.G1
	Fn6832(m, bX+94887, H, bX+1435)
	a = m.M
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T == 0 {
		H = d
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		H = d
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		H = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = d
	goto c
Q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto d
e:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bN {
		bO = an
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bN + 1
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = cL
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO
	goto f
u:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cK = m.G43
	if cJ == cK {
		goto S
	}
	s = o
	p = 0
	Q = aP
	R = -2147483648
j:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	y = Fn6824(m, s, Q, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if p == bB {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = 65
	if y == bG {
		d = bH
		goto a
	}
	bI = Fn7091(m, l0, y, b+28)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bI == 1 {
		goto Q
	}
	if bI != 0 {
		d = bH
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bL {
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bM
	if bM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
l:
	d = 65
	goto a
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = v
	if P == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if j == 0 {
		d = i
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		d = i
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = i
	goto a
T:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	cI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
x:
	cD = m.G63
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bp = 0
	cF = m.G5
	Fn6868(m, cE, bp, bp, cF)
	a = m.M
	h = bm
	i = 63
	v = bn
	j = bo
	goto b
y:
	aP = b + 12
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = cf
U:
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	if q == 0 {
		goto V
	}
	cg = m.G5
	if q != cg {
		goto W
	}
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aQ != 0 {
		Z = aQ
		goto U
	}
	aa = 0
	e = aa
	f = aa
	g = aa
X:
	ci = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[47])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aU == 0 {
		goto Y
	}
	ck = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, ac, aT)
	a = m.M
	l = ck
Z:
	if l == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	if aW == 0 {
		goto aa
	}
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aX != 0 {
		goto ab
	}
	Fn7092(m)
	a = m.M
z:
	Fn6787(m, l)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6787(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	Fn6787(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cx = m.G22
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = Fn7093(m, l1, cy)
	a = m.M
	if cz != 0 {
		goto ac
	}
	h = e
	i = 60
	v = f
	j = g
	goto b
A:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ce = m.G43
	if cd == ce {
		goto ad
	}
	aB = b + 12
	B = k
	t = 0
	aC = -2147483648
ae:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = Fn6824(m, B, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if t == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if u != 0 {
		goto af
	}
	d = 58
	goto a
O:
	if l2 != 0 {
		goto e
	}
	goto l
N:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	if l2 != 0 {
		bm = au
		bn = aw
		bo = av
		goto x
	}
	h = au
	i = 62
	v = aw
	j = av
	goto b
M:
	if l2 != 0 {
		goto y
	}
	d = 58
	goto a
L:
	b1 = m.G5
	if l2 == b1 {
		goto ag
	}
	ap = 57
	if l2 == 0 {
		d = ap
		goto a
	}
	b2 = m.G1
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+77816)
	a = m.M
	d = ap
	goto a
ag:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[48])))
	W = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b5, W, b6)
	a = m.M
	if A == aq {
		goto ah
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	k = A
	goto A
ah:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto C
	}
	b7 = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, at, b8)
	a = m.M
	if b9 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = 58
	goto a
C:
	X = Fn6835(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	if X != 0 {
		k = X
		goto A
	}
	d = 58
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ad:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto D
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aB = b + 8
	B = J
	t = I
	aC = 1
	goto ae
af:
	aI = Fn7091(m, l0, u, b+28)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aI == 1 {
		goto am
	}
	if aI != 0 {
		H = 58
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto y
am:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
W:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
an:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
ao:
	ch = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	e = ab
	f = q
	g = ch
	goto X
Y:
	cl = m.Env.PyObject_GetAttr(m, ac, aT)
	a = m.M
	l = cl
	goto Z
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = m.G1
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, cs+33861, b)
	a = m.M
	goto z
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	if e == a0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[48])))
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[50])))
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ad, cn)
	a = m.M
	if C == a7 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	o = C
	goto u
ap:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto H
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, ba, cp)
	a = m.M
	if cq != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto l
H:
	ae = Fn6835(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	if ae != 0 {
		o = ae
		goto u
	}
	goto l
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ac:
	af = m.G1
	Fn6832(m, af+94698, 60, af+1435)
	a = m.M
	Fn7094(m, l1, b+16, b+24, b+20)
	a = m.M
	ag = 62
	cA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[50])))
	n = Fn6822(m, cA)
	a = m.M
	if n == 0 {
		h = e
		i = ag
		v = f
		j = g
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cC = m.G43
	if cB == cC {
		goto as
	}
	r = n
	F = 0
	N = aP
	O = -2147483648
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = Fn6824(m, r, N, O)
	a = m.M
	Fn6787(m, F)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if G == 0 {
		h = e
		i = ag
		v = f
		j = g
		goto b
	}
	bh = Fn7091(m, l0, G, b+28)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	if bh == 1 {
		goto T
	}
	if bh != 0 {
		h = e
		i = ag
		v = f
		j = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bm = e
	bn = f
	bo = g
	goto x
as:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
at:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
au:
	ah = 1
	ai = b + 8
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		r = D
		F = E
		N = ai
		O = ah
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		r = D
		F = E
		N = ai
		O = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = D
	F = E
	N = ai
	O = ah
	goto t
S:
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bx + 1
av:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = by + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	ak = 1
	al = b + 8
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		s = x
		p = w
		Q = al
		R = ak
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		s = x
		p = w
		Q = al
		R = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = x
	p = w
	Q = al
	R = ak
	goto j
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, aq, bK, J, ar, Z, as, aa, at, bL, bM, ab, au, ac, av int32
	var K, bN, bO, bP, bQ, bR, aw, ad, ae, ax, bS, ay, az, af, l, n int32
	var bT, bU, bV, bW, aA, bX, o, d, L, bY, ag, h, bZ, aB, ah, aC int32
	var ai, aD, b0, p, q, r, b1, aE, b2, aF, b3, b4, e, b5, aG, b6 int32
	var aH, b7, b8, c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b9 int32
	var ca, aj, cb, cc, cd, aT, s, aU, ce, aV, cf, aW, cg, ch, f, ak int32
	var i, al, ci, aX, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var A, t, aY, aZ, cv, cw, B, a0, a1, a2, cx, cy, C, a3, a4, N int32
	var D, a5, a6, u, v, a7, a8, a9, O, w, ba, bb, cz, cA, cB, cC int32
	var cD, cE, x, bc, y, z, bd, be, am, an, bf, bg, g, P, j, Q int32
	var E, bh, bi, bj, bk, bl, bm, bn, bo, bp, ao, bq, R, br, bs, S int32
	var bt, bu, T, bv, bw, bx, ap, F, G, by, bz, k, U, bA, bB, V int32
	var bC, bD, H, W, cF, cG, cH, X, bE, bF, Y, bG, bH, bI, I int32
	var cI int64
	_, _ = bP, cH
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cI = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto t
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 13017
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30144
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+122397, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	bI = m.G1
	Fn7739(m, bI+12919, 88, bI+2604)
	a = m.M
	I = 0
e:
	m.G0 = b + 128
	return I
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 13017
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 30144
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, W+122397, b+32)
	a = m.M
	goto c
H:
	H = l + 2
	goto a
I:
	H = l + 3
	goto a
f:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ag = bY
J:
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	if h == 0 {
		goto K
	}
	bZ = m.G5
	if h != bZ {
		goto L
	}
K:
	aB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aB != 0 {
		ag = aB
		goto J
	}
	ah = 0
	p = ah
	q = ah
	r = ah
M:
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[53])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto N
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, o, aE)
	a = m.M
	e = b3
O:
	if e == 0 {
		goto u
	}
	b5 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aH == 0 {
		goto P
	}
	b7 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	c = b7
Q:
	if c == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if q == aK {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if p == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G43
	if b9 == ca {
		goto S
	}
	g = aR
	P = -2147483647
	j = c
	Q = b + 68
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	E = Fn7732(m, j, Q, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	if g == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto w
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if E != 0 {
		goto T
	}
	ao = c
	bq = 96
U:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if T == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	bx = m.G1
	Fn7739(m, bx+12919, bq, bx+2604)
	a = m.M
	ap = 0
	if ao == ap {
		k = ap
		goto p
	}
	F = ap
	G = ao
x:
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		k = F
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		k = F
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = F
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		I = k
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bC {
		I = k
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	I = k
	goto e
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		af = l2
		goto V
	}
	ad = l2
	ae = b + 80 + l2<<2
	ax = aw
W:
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bS == 0 {
		H = ad
		goto a
	}
	ay = ad + 1
	az = ax + -1
	if az != 0 {
		ad = ay
		ae = ae + 4
		ax = az
		goto W
	}
	af = ay
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = af
	n = b + 80 + af<<2
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT == 0 {
		H = l
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bU != 0 {
		goto Y
	}
	H = l + 1
	goto a
E:
	bQ = m.G1
	bR = Fn7877(m, l3, ar, b+64, b+80, l2, J, bQ+13017)
	a = m.M
	if bR < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto f
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	bL = m.G1
	bM = Fn7877(m, l3, ar, b+64, b+80, l2, J, bL+13017)
	a = m.M
	if bM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	goto t
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bV == 0 {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bW == 0 {
		goto I
	}
	aA = l + 4
	if aA != 2 {
		l = aA
		n = n + 16
		goto X
	}
	goto f
L:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
ae:
	b0 = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	p = h
	q = ai
	r = b0
	goto M
N:
	b4 = m.Env.PyObject_GetAttr(m, o, aE)
	a = m.M
	e = b4
	goto O
S:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
af:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	am = 2
	an = b + 64
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		g = y
		P = am
		j = z
		Q = an
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		g = y
		P = am
		j = z
		Q = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = y
	P = am
	j = z
	Q = an
	goto k
u:
	Fn7712(m, e)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	cb = m.G4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn7904(m, L, cc)
	a = m.M
	if cd != 0 {
		goto ah
	}
	bc = 90
ai:
	Fn7906(m, L, q, p, r)
	a = m.M
	ao = aj
	bq = bc
	goto U
P:
	b8 = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	c = b8
	goto Q
ah:
	aT = m.G1
	Fn7739(m, aT+12919, 90, aT+2604)
	a = m.M
	Fn7888(m, L, b+120, b+124, b+116)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
aj:
	ce = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[53])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aW == 0 {
		goto ak
	}
	cg = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, o, aV)
	a = m.M
	f = cg
al:
	ak = 93
	if f != 0 {
		goto am
	}
	u = ak
	v = 0
b:
	a7 = u
	a8 = 0
	a9 = v
an:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	Fn7712(m, a9)
	a = m.M
	Fn7712(m, a8)
	a = m.M
	Fn7905(m, O, b+100, b+96, b+92)
	a = m.M
	Fn7888(m, O, b+112, b+108, b+104)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7906(m, O, cz, cA, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7769(m, O, cC, cD, cE)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bc = a7
	goto ai
ak:
	ch = m.Env.PyObject_GetAttr(m, o, aV)
	a = m.M
	f = ch
	goto al
am:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = m.G17
	if al != ci {
		goto ao
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		t = i
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aX + 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = cj
r:
	if A == 0 {
		u = ak
		v = f
		goto b
	}
	t = A
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[55])))
	B = m.Env.PyUnicode_Concat(m, cw, t)
	a = m.M
	if B != 0 {
		goto aq
	}
	a7 = ak
	a8 = t
	a9 = 0
	goto an
ao:
	ck = m.G36
	if al == ck {
		cl = m.G36
		cm = *(*int32)(unsafe.Add(a, uint32(cl)+44))
		cn = m.T0[cm].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		A = cn
		goto r
	}
	co = m.G35
	if al == co {
		cp = m.G35
		cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
		cr = m.T0[cq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		A = cr
		goto r
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[56])))
	cu = m.Env.PyObject_Format(m, i, ct)
	a = m.M
	A = cu
	goto r
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	cx = m.G57
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	C = Fn7732(m, cy, b+68, -2147483647)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	N = 92
	if C == 0 {
		u = N
		v = a2
		goto b
	}
	D = 0
	Fn7774(m, C, D, D, s)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		u = N
		v = D
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		u = N
		v = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = N
	v = D
	goto b
T:
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		F = bn
		G = c
		goto x
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	F = bp
	G = c
	goto x
}
func Fn9449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b1, b, c, b2, b3, Q, aj, b4, b5, b6, ak, R, al, b7, h int32
	var b8, b9, z, A, am, an, ao, ap, aq, s, o, ar, S, T, as, at int32
	var au, av, aw, j, ax, U, ca, cb, B, ay, az, k, aA, cc, aB, cd int32
	var ce, aC, V, aD, aE, cf, W, l, cg, aF, X, aG, Y, aH, ch, C int32
	var D, E, ci, aI, cj, F, aJ, aK, Z, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, G, aX, aY, ck, cl, H, aZ, a0, cm, cn, co int32
	var cp, aa, a1, t, u, v, a2, a3, a4, a5, a6, a7, cq, a8, ab, cr int32
	var a9, cs, ct, f, ba, cu, cv, cw, cx, bb, bc, bd, be, bf, bg, bh int32
	var bi, cy, ac, cz, w, bj, bk, cA, cB, cC, bl, ad, n, cD, bm, cE int32
	var bn, cF, cG, g, bo, bp, bq, p, br, bs, cH, cI, ae, bt, bu, cJ int32
	var cK, I, af, bv, bw, bx, by, bz, x, bA, bB, cL, cM, cN, cO, bC int32
	var cP, J, bD, bE, ag, bF, bG, bH, bI, K, bJ, bK, y, ah, bL, cQ int32
	var bM, ai, bN, cR, bO, L, bP, bQ, d, e, N, bR, bS, i, q, O int32
	var bT, bU, P, bV, bW, bX, bY, cS, bZ, cT, b0 int32
	var cU int64
	r = 0
	b1 = m.G0
	b = b1 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		b0 = r
	}
G:
	m.G0 = b + 48
	return b0
n:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b0 = cT
	goto G
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto n
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto b
	}
	bZ = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, bZ+76935, q, bZ+918)
	a = m.M
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		i = d
		q = e
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bR {
		i = d
		q = e
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	if bS != 0 {
		i = d
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	i = d
	q = e
	goto c
o:
	if t == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if u == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[57])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a9 == 0 {
		goto H
	}
	cs = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ab, a8)
	a = m.M
	f = cs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ba = 1725
	if f != 0 {
		goto J
	}
	d = 0
	e = ba
	goto a
p:
	aV = 0
	Fn8899(m, aV)
	a = m.M
	Fn8899(m, aT)
	a = m.M
	Fn8899(m, aV)
	a = m.M
	aW = m.G1
	Fn8947(m, aW+76901, 1720, aW+918)
	a = m.M
	Fn8948(m, l1, b+40, b+32, b+36)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
K:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[58])))
	H = m.Env.PyObject_VectorcallMethod(m, cl, b, int32(-2147483647), aY)
	a = m.M
	Fn8899(m, G)
	a = m.M
	if H != 0 {
		goto L
	}
	a1 = 1722
M:
	Fn8949(m, l1, aR, aS, aU)
	a = m.M
	d = 0
	e = a1
	goto a
F:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	if l2 != 0 {
		t = aO
		u = aN
		v = aP
		goto o
	}
	aR = aO
	aS = aN
	aT = aQ
	aU = aP
	goto p
E:
	b3 = m.G5
	if l2 == b3 {
		goto N
	}
	Q = 0
	aj = 1714
	if l2 == Q {
		d = Q
		e = aj
		goto a
	}
	b4 = m.G1
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+77816)
	a = m.M
	d = Q
	e = aj
	goto a
N:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		h = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = b7
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G43
	if b8 == b9 {
		goto P
	}
	aq = b + 4
	s = h
	o = ak
	ar = -2147483648
Q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	T = Fn8957(m, s, aq, ar, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if o == S {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if T != 0 {
		goto R
	}
	d = aw
	e = 1715
	goto a
P:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
S:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aq = b
	s = A
	o = z
	ar = 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
U:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = m.Env.PyObject_VectorcallMethod(m, cb, b, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if B == 0 {
		d = U
		e = 1716
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		aB = B
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = cc
V:
	cU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cU
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aC = 0
	V = m.Env.PyObject_VectorcallMethod(m, ce, b, int32(-2147483644), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if V == 0 {
		d = aC
		e = 1717
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	W = cf
W:
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto X
	}
	cg = m.G5
	if l != cg {
		goto Y
	}
X:
	aF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aF != 0 {
		W = aF
		goto W
	}
	X = 0
	C = X
	D = X
	E = X
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = Fn9287(m, l0, ci, b+44)
	a = m.M
	if aI == 1 {
		goto aa
	}
	if aI == 0 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = C
	aS = D
	aT = cj
	aU = E
	goto p
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ad:
	ch = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	C = Y
	D = l
	E = ch
	goto Z
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = C
	u = D
	v = E
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cm = m.Env.PyThreadState_Get(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8992(m, cm, cn, co, cp)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	a1 = 1723
	goto M
H:
	ct = m.Env.PyObject_GetAttr(m, ab, a8)
	a = m.M
	f = ct
	goto I
J:
	cu = m.G31
	if f == cu {
		goto w
	}
	cv = m.G30
	if f == cv {
		goto w
	}
	cw = m.G5
	if f != cw {
		goto ae
	}
w:
	cx = m.G31
	bd = base.B2i32(f == cx)
af:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg
	if bd == bg {
		goto d
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ac, cz)
	a = m.M
	if w == bh {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	n = w
ai:
	cD = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[63])))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if bn == 0 {
		goto aj
	}
	cF = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	g = cF
ak:
	bo = 1726
	if g != 0 {
		goto al
	}
	d = 0
	e = bo
	goto a
ae:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bc < bb {
		d = bb
		e = ba
		goto a
	}
	bd = bc
	goto af
d:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y != 0 {
		goto am
	}
	d = 0
	e = 1728
	goto a
ag:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto y
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, bk, cB)
	a = m.M
	if cC != 0 {
		goto an
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	i = bl
	q = 1726
	goto c
y:
	ad = Fn8967(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad != 0 {
		n = ad
		goto ai
	}
	i = 0
	q = 1726
	goto c
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aj:
	cG = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	g = cG
	goto ak
al:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
ao:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ae = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if ae == 0 {
		d = g
		e = 1727
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cK = m.G43
	if cJ == cK {
		goto ap
	}
	bz = 0
	x = g
	bA = b | 4
	bB = -2147483644
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	bC = 0
	cP = Fn8957(m, x, bA, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == bC {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto ar
	}
	d = 0
	e = bo
	goto a
ap:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
at:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bz = I
	x = af
	bA = b
	bB = 5
	goto aq
ar:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
am:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		bM = ah
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = cQ
au:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bM
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		bO = ai
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = cR
av:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bO
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	if L == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b1, b, c, b2, b3, Q, aj, b4, b5, b6, ak, R, al, b7, h int32
	var b8, b9, z, A, am, an, ao, ap, aq, s, o, ar, S, T, as, at int32
	var au, av, aw, j, ax, U, ca, cb, B, ay, az, k, aA, cc, aB, cd int32
	var ce, aC, V, aD, aE, cf, W, l, cg, aF, X, aG, Y, aH, ch, C int32
	var D, E, ci, aI, cj, F, aJ, aK, Z, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, G, aX, aY, ck, cl, H, aZ, a0, cm, cn, co int32
	var cp, aa, a1, t, u, v, a2, a3, a4, a5, a6, a7, cq, a8, ab, cr int32
	var a9, cs, ct, f, ba, cu, cv, cw, cx, bb, bc, bd, be, bf, bg, bh int32
	var bi, cy, ac, cz, w, bj, bk, cA, cB, cC, bl, ad, n, cD, bm, cE int32
	var bn, cF, cG, g, bo, bp, bq, p, br, bs, cH, cI, ae, bt, bu, cJ int32
	var cK, I, af, bv, bw, bx, by, bz, x, bA, bB, cL, cM, cN, cO, bC int32
	var cP, J, bD, bE, ag, bF, bG, bH, bI, K, bJ, bK, y, ah, bL, cQ int32
	var bM, ai, bN, cR, bO, L, bP, bQ, d, e, N, bR, bS, i, q, O int32
	var bT, bU, P, bV, bW, bX, bY, cS, bZ, cT, b0 int32
	var cU int64
	r = 0
	b1 = m.G0
	b = b1 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		b0 = r
	}
G:
	m.G0 = b + 48
	return b0
n:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b0 = cT
	goto G
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto n
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto b
	}
	bZ = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, bZ+76822, q, bZ+918)
	a = m.M
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		i = d
		q = e
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bR {
		i = d
		q = e
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	if bS != 0 {
		i = d
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	i = d
	q = e
	goto c
o:
	if t == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if u == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[57])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a9 == 0 {
		goto H
	}
	cs = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ab, a8)
	a = m.M
	f = cs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ba = 1741
	if f != 0 {
		goto J
	}
	d = 0
	e = ba
	goto a
p:
	aV = 0
	Fn8899(m, aV)
	a = m.M
	Fn8899(m, aT)
	a = m.M
	Fn8899(m, aV)
	a = m.M
	aW = m.G1
	Fn8947(m, aW+76788, 1736, aW+918)
	a = m.M
	Fn8948(m, l1, b+40, b+32, b+36)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
K:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[58])))
	H = m.Env.PyObject_VectorcallMethod(m, cl, b, int32(-2147483647), aY)
	a = m.M
	Fn8899(m, G)
	a = m.M
	if H != 0 {
		goto L
	}
	a1 = 1738
M:
	Fn8949(m, l1, aR, aS, aU)
	a = m.M
	d = 0
	e = a1
	goto a
F:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	if l2 != 0 {
		t = aO
		u = aN
		v = aP
		goto o
	}
	aR = aO
	aS = aN
	aT = aQ
	aU = aP
	goto p
E:
	b3 = m.G5
	if l2 == b3 {
		goto N
	}
	Q = 0
	aj = 1730
	if l2 == Q {
		d = Q
		e = aj
		goto a
	}
	b4 = m.G1
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+77816)
	a = m.M
	d = Q
	e = aj
	goto a
N:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		h = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = b7
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G43
	if b8 == b9 {
		goto P
	}
	aq = b + 4
	s = h
	o = ak
	ar = -2147483648
Q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	T = Fn8957(m, s, aq, ar, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if o == S {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if T != 0 {
		goto R
	}
	d = aw
	e = 1731
	goto a
P:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
S:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aq = b
	s = A
	o = z
	ar = 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
U:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = m.Env.PyObject_VectorcallMethod(m, cb, b, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if B == 0 {
		d = U
		e = 1732
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		aB = B
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = cc
V:
	cU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cU
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aC = 0
	V = m.Env.PyObject_VectorcallMethod(m, ce, b, int32(-2147483644), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if V == 0 {
		d = aC
		e = 1733
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	W = cf
W:
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto X
	}
	cg = m.G5
	if l != cg {
		goto Y
	}
X:
	aF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aF != 0 {
		W = aF
		goto W
	}
	X = 0
	C = X
	D = X
	E = X
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = Fn9287(m, l0, ci, b+44)
	a = m.M
	if aI == 1 {
		goto aa
	}
	if aI == 0 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = C
	aS = D
	aT = cj
	aU = E
	goto p
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ad:
	ch = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	C = Y
	D = l
	E = ch
	goto Z
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = C
	u = D
	v = E
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cm = m.Env.PyThreadState_Get(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8992(m, cm, cn, co, cp)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	a1 = 1739
	goto M
H:
	ct = m.Env.PyObject_GetAttr(m, ab, a8)
	a = m.M
	f = ct
	goto I
J:
	cu = m.G31
	if f == cu {
		goto w
	}
	cv = m.G30
	if f == cv {
		goto w
	}
	cw = m.G5
	if f != cw {
		goto ae
	}
w:
	cx = m.G31
	bd = base.B2i32(f == cx)
af:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg
	if bd == bg {
		goto d
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ac, cz)
	a = m.M
	if w == bh {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	n = w
ai:
	cD = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[63])))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if bn == 0 {
		goto aj
	}
	cF = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	g = cF
ak:
	bo = 1742
	if g != 0 {
		goto al
	}
	d = 0
	e = bo
	goto a
ae:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bc < bb {
		d = bb
		e = ba
		goto a
	}
	bd = bc
	goto af
d:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y != 0 {
		goto am
	}
	d = 0
	e = 1744
	goto a
ag:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto y
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, bk, cB)
	a = m.M
	if cC != 0 {
		goto an
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	i = bl
	q = 1742
	goto c
y:
	ad = Fn8967(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad != 0 {
		n = ad
		goto ai
	}
	i = 0
	q = 1742
	goto c
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aj:
	cG = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	g = cG
	goto ak
al:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
ao:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ae = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if ae == 0 {
		d = g
		e = 1743
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cK = m.G43
	if cJ == cK {
		goto ap
	}
	bz = 0
	x = g
	bA = b | 4
	bB = -2147483644
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	bC = 0
	cP = Fn8957(m, x, bA, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == bC {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto ar
	}
	d = 0
	e = bo
	goto a
ap:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
at:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bz = I
	x = af
	bA = b
	bB = 5
	goto aq
ar:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
am:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		bM = ah
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = cQ
au:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bM
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		bO = ai
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = cR
av:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bO
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	if L == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn9455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, bY, b, d, au, av, e, aw, ax, f, bZ, j, B, ae, af, ay int32
	var ag, az, ah, aA, aB, aC, b0, b1, aD, C, aE, D, aF, E, aG, F int32
	var aH, G, aI, H, aJ, b2, aK, b3, aL, I, aM, b4, aN, b5, aO, J int32
	var aP, b6, K, aQ, L, aR, b7, aS, b8, aT, N, aU, b9, aV, ca, aW int32
	var O, aX, cb, aY, cc, aZ, P, a0, a1, ai, aj, cd, ak, al, k, l int32
	var ce, cf, cg, ch, a2, am, a3, an, a4, ao, a5, Q, a6, R, a7, S int32
	var a8, ci, T, cj, a9, ck, cl, cm, U, ba, cn, n, co, bb, cp, bc int32
	var cq, V, bd, o, p, q, r, s, t, u, v, w, be, W, ap, aq int32
	var ar, bf, cr, bg, bh, X, cs, Y, ct, cu, cv, cw, bi, bj, bk, bl int32
	var c, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cx int32
	var y, cy, cz, cA, cB, cC, Z, bA, bB, z, bC, bD, bE, bF, bG, bH int32
	var g, as, aa, bI, bJ, bK, bL, bM, bN, bO, bP, A, ab, cD, cE, cF int32
	var ac, at, ad, bQ, bR, bS, bT, bU, bV, bW, bX, h int32
	var x, cG, cH, cI, cJ, cK, cL int64
	_, _, _ = cs, cv, cF
	i = 0
	bY = m.G0
	b = bY - 176
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		h = i
		goto a
	}
	au = 3
	if au < l2 {
		goto t
	}
	av = au
u:
	e = m.Env.PyTuple_FromArray(m, l1+12, av+-3)
	a = m.M
	if e != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		h = i
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax == 0 {
		bP = i
		goto i
	}
	h = i
a:
	m.G0 = b + 176
	return h
d:
	at = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b+128+at)))
	if ad == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bQ {
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bR
	if bR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
f:
	bS = at + 4
	if bS != 48 {
		at = bS
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	bX = m.G1
	Fn8947(m, bX+91852, 1795, bX+918)
	a = m.M
	h = i
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 91886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 30144
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, ab+122397, b+32)
	a = m.M
	ac = B
	goto d
x:
	A = k + 2
	goto b
y:
	A = k + 3
	goto b
z:
	A = l2 + aj
	goto b
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = bP
	goto a
v:
	f = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
	cG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	B = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < B {
		ac = B
		goto d
	}
	if ae == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
A:
	aB = 3
	if l2 < aB {
		goto G
	}
	aC = aB
H:
	b0 = m.G1
	b1 = Fn9245(m, l3, l1+l2<<2, b+64, d, b+128, aC, ae, b0+91886, 1)
	a = m.M
	if b1 < 0 {
		ac = B
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aD != 0 {
		D = aD
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	D = C
I:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aF != 0 {
		F = aF
		goto K
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	F = E
K:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aH != 0 {
		H = aH
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	H = G
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ != 0 {
		I = aJ
		goto O
	}
	b2 = m.G30
	aK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aK {
		goto P
	}
	b3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b3))) = aK + 1
P:
	aL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	I = aL
O:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aM != 0 {
		J = aM
		goto Q
	}
	b4 = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aN {
		goto R
	}
	b5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b5))) = aN + 1
R:
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	J = aO
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aP != 0 {
		L = aP
		goto S
	}
	b6 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[75])))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	L = K
S:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR != 0 {
		N = aR
		goto U
	}
	b7 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aS {
		goto V
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aS + 1
V:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	N = aT
U:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aU != 0 {
		O = aU
		goto W
	}
	b9 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aV {
		goto X
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aV + 1
X:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW
	O = aW
W:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aX != 0 {
		P = aX
		goto Y
	}
	cb = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aY {
		goto Z
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY + 1
Z:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	P = aZ
Y:
	if 2 < l2 {
		o = P
		p = D
		q = F
		r = H
		s = L
		t = I
		u = J
		v = N
		w = O
		goto e
	}
	a0 = 3
	a1 = l2 & a0
	if a1 == a0 {
		al = l2
		goto aa
	}
	ai = b + 128 + l2<<2
	aj = 0
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cd == 0 {
		goto z
	}
	ak = aj + 1
	if a1^ak != 3 {
		ai = ai + 4
		aj = ak
		goto ab
	}
	al = l2 + ak
aa:
	if uint32(l2) < 3 {
		o = P
		p = D
		q = F
		r = H
		s = L
		t = I
		u = J
		v = N
		w = O
		goto e
	}
	k = al
	l = b + 128 + al<<2
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if ce == 0 {
		A = k
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cf != 0 {
		goto ad
	}
	A = k + 1
	goto b
t:
	av = l2
	goto u
c:
	as = 0
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b+128+as)))
	if aa == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ
	if bJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	bK = as + 4
	if bK != 48 {
		as = bK
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		h = g
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		h = g
		goto a
	}
	bP = g
	goto i
n:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	g = bG
	goto c
h:
	bC = m.G1
	Fn8947(m, bC+91852, 1795, bC+918)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		g = 0
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	bF = 0
	if bE != 0 {
		g = bF
		goto c
	}
	bG = bF
	bH = z
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bo {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bo + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = br + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bt + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bv + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bx + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = by + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
as:
	cx = m.G2
	y = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	Z = Fn9271(m, cy, cx+5639, cz, c, cA, cB, cC)
	a = m.M
	if Z == 0 {
		z = c
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		g = Z
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB == 0 {
		bG = Z
		bH = c
		goto n
	}
	g = Z
	goto c
p:
	cw = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bi = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bi != 0 {
		c = bi
		goto o
	}
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = bj
		goto h
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = bl
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 91886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 30144
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Y+122397, b)
	a = m.M
	ac = 0
	goto d
e:
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[82])))
	if bf < 1 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cr != 80 {
		goto p
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82]))) = bh
	X = *(*int32)(unsafe.Add(a, uint32(bg+952004+bh<<2)+uint32(_consts[83])))
	base.MemoryFill(m, X, int32(0), int32(80))
	cs = m.Env.PyObject_Init(m, X, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, X)
	a = m.M
	c = X
	goto o
l:
	if l2 < 3 {
		goto at
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	ci = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(ci)))
	if T < 1073741824 {
		goto aA
	}
	cj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
q:
	cl = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	cm = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[75])))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	cn = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(cn)))
	if n < 1073741824 {
		goto aC
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
r:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
s:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	bd = m.G30
	o = V
	p = Q
	q = R
	r = S
	s = U
	t = bd
	u = bd
	v = V
	w = V
	goto e
G:
	aC = l2
	goto H
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cg == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ch == 0 {
		goto y
	}
	a2 = k + 4
	if a2 != 3 {
		k = a2
		l = l + 16
		goto ac
	}
	o = P
	p = D
	q = F
	r = H
	s = L
	t = I
	u = J
	v = N
	w = O
	goto e
aA:
	a9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a9))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	if T == 1073741823 {
		goto q
	}
	ck = m.G30
	*(*int32)(unsafe.Add(a, uint32(ck))) = T + 2
	goto q
aD:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	if 1073741821 < n {
		goto s
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = n + 3
	goto s
aC:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	if n != 1073741823 {
		goto aD
	}
	goto r
	goto r
}
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, aj, bW, A, ak, Q, al, R, am, S, bX, bY, T, an, U int32
	var ao, B, bZ, b0, b1, V, b2, b3, ap, W, X, aq, b4, ar, as, Y int32
	var p, q, b5, b6, b7, b8, at, e, au, b9, av, ca, cb, C, aw, ax int32
	var ay, az, cc, aA, cd, aB, ce, cf, r, aC, aD, cg, aE, aF, aG, k int32
	var ch, Z, l, ci, aH, aa, aI, ab, aJ, cj, n, c, f, aK, ck, ac int32
	var cl, v, aL, aM, cm, cn, co, aN, g, cp, aO, cq, aP, cr, cs, d int32
	var aQ, aR, ct, aS, cu, aT, cv, cw, h, cx, aU, cy, aV, cz, cA, s int32
	var aW, aX, cB, cC, ad, ae, aY, aZ, a0, a1, w, t, a2, a3, D, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, E, bi, bj int32
	var bk, bl, x, cD, o, i, cE, bm, cF, cG, cH, cI, cJ, af, bn, ag int32
	var bo, cK, bp, ah, bq, cL, cM, ai, cN, F, br, G, bs, bt, bu, H int32
	var bv, bw, bx, by, bz, bA, bB, I, bC, bD, bE, bF, J, bG, bH, u int32
	var bI, bJ, bK, bL, j, K, bM, bN, L, bO, bP, y, N, cO, cP, cQ int32
	var O, bQ, bR, P, bS, bT, bU, z int32
	var cR int64
	_, _ = b1, cQ
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	cR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto v
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto w
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 56636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, B+122397, b)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bU = m.G1
	Fn9575(m, bU+56454, 166, bU+1036)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 56636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30144
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, N+122397, b+32)
	a = m.M
	goto e
R:
	y = p + 2
	goto c
S:
	y = p + 3
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if C != 0 {
		goto U
	}
	u = 167
d:
	bI = m.G1
	Fn9575(m, bI+56454, u, bI+1036)
	a = m.M
	j = 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		z = j
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		z = j
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		z = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	z = j
	goto g
y:
	ap = (2 - l2) & 3
	if ap == 0 {
		Y = l2
		goto V
	}
	W = l2
	X = b + 56 + l2<<2
	aq = ap
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b4 == 0 {
		y = W
		goto c
	}
	ar = W + 1
	as = aq + -1
	if as != 0 {
		W = ar
		X = X + 4
		aq = as
		goto W
	}
	Y = ar
V:
	if uint32(l2+1) < 3 {
		goto h
	}
	p = Y
	q = b + 56 + Y<<2
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b5 == 0 {
		y = p
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b6 != 0 {
		goto Y
	}
	y = p + 1
	goto c
O:
	V = 0
	b2 = m.G1
	b3 = Fn9685(m, l3, ak, b+64, V, b+56, l2, A, b2+56636, V)
	a = m.M
	if b3 < V {
		goto e
	}
	goto y
v:
	if l2 != 2 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto h
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = 0
	bX = m.G1
	bY = Fn9685(m, l3, ak, b+64, S, b+56, l2, A, bX+56636, S)
	a = m.M
	if bY < S {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto y
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto w
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b7 == 0 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b8 == 0 {
		goto S
	}
	at = p + 4
	if at != 2 {
		p = at
		q = q + 16
		goto X
	}
	goto h
a:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		j = bJ
		goto i
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	j = bL
	goto i
z:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
U:
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	cc = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[87])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aB == 0 {
		goto ad
	}
	ce = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	r = ce
ae:
	if r != 0 {
		goto af
	}
	u = 168
	goto d
ad:
	cf = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	r = cf
	goto ae
af:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cg = m.G5
	if r == cg {
		goto ag
	}
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		j = aE
		goto i
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	j = aG
	goto i
ag:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(k)+92))
	Z = ch
ah:
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l == 0 {
		goto ai
	}
	ci = m.G5
	if l != ci {
		goto aj
	}
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aH != 0 {
		Z = aH
		goto ah
	}
	aa = 0
	n = aa
	c = aa
	f = aa
ak:
	aK = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	ac = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[89])))
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ac, cl)
	a = m.M
	if v == 0 {
		goto al
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		g = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	g = v
C:
	cp = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[90])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aP == 0 {
		goto am
	}
	cr = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	d = cr
an:
	if d == 0 {
		E = g
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ct = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[91])))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aT == 0 {
		goto ao
	}
	cv = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, aS)
	a = m.M
	h = cv
ap:
	if h == 0 {
		goto F
	}
	cx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[92])))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aV == 0 {
		goto aq
	}
	cz = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	s = cz
ar:
	if s == 0 {
		E = h
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = m.G43
	if cB == cC {
		goto as
	}
	w = d
	t = 0
	a2 = b + 68
	a3 = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	D = Fn9579(m, w, a2, a3)
	a = m.M
	if t == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if D == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if c == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto a
	}
	goto z
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
au:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
av:
	cj = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	c = ab
	f = cj
	goto ak
b:
	x = *(*int32)(unsafe.Add(a, uint32(k)+88))
	cD = m.G72
	if x == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int32)(unsafe.Add(a, uint32(cD)))
	if o != i {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	G = x
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = n
	if H == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if f == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA == 0 {
		goto z
	}
	goto a
al:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ay
	}
	cm = m.G11
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aM, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aN = Fn9578(m, ac)
	a = m.M
	if aN == 0 {
		goto b
	}
	g = aN
	goto C
am:
	cs = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	d = cs
	goto an
F:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
D:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if d == 0 {
		goto b
	}
	goto F
ao:
	cw = m.Env.PyObject_GetAttr(m, e, aS)
	a = m.M
	h = cw
	goto ap
aq:
	cA = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	s = cA
	goto ar
as:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto L
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	w = ad
	t = ae
	a2 = b + 64
	a3 = 3
	goto at
j:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = n
	if I == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	J = 172
	if f == 0 {
		u = J
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		u = J
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		u = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = J
	goto d
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cE)+84))
	if bm&67108864 == 0 {
		goto aB
	}
	cF = Fn9732(m, o, i)
	a = m.M
	ai = cF
M:
	if ai == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+88))
	F = cN
N:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = br
	if F == br {
		goto q
	}
	G = F
	goto ax
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+84))
	if -1 < cH {
		goto k
	}
	if -1 < bm {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cI&1073741824 == 0 {
		goto k
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if cJ&64 == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if af == 0 {
		goto aC
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bn < 1 {
		goto j
	}
	ag = af + 16
	bo = bn
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cK == i {
		F = x
		goto N
	}
	bp = bo + -1
	if bp == 0 {
		goto j
	}
	ag = ag + 4
	bo = bp
	goto aD
k:
	cM = m.Env.PyErr_GivenExceptionMatches(m, o, i)
	a = m.M
	ai = cM
	goto M
aC:
	ah = o
aE:
	if ah == 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if bq != i {
		ah = bq
		goto aE
	}
	F = x
	goto N
aF:
	cL = m.G14
	ai = base.B2i32(i == cL)
	goto M
}
func Fn10965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bS, b, bT, J, K, ag, bU, bV, o, w, bW, bX, bY, x, ah int32
	var g, L, f, i, bZ, N, p, b0, ai, O, aj, P, ak, b1, j, c int32
	var d, b2, al, b3, am, b4, b5, h, an, ao, ap, b6, b7, e, aq, Q int32
	var ar, as, at, au, av, aw, b8, b9, ca, cb, ax, ay, az, cc, cd, y int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k, u, aM, z int32
	var aN, aO, aP, A, aQ, aR, aS, B, ce, q, l, cf, aT, cg, ch, ci int32
	var cj, ck, R, aU, aV, S, cl, aW, T, aX, cm, cn, U, co, V, aY int32
	var cp, r, n, cq, aZ, cr, cs, ct, cu, cv, W, a0, a1, X, cw, a2 int32
	var Y, a3, cx, cy, Z, a4, aa, a5, a6, ab, a7, a8, a9, C, ba, bb int32
	var ac, bc, D, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, E, bn, bo int32
	var bp, bq, br, bs, bt, s, t, bu, bv, F, bw, bx, by, ad, bz, bA int32
	var ae, bB, bC, bD, G, bE, bF, bG, H, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, I, cz, cA, cB, bR, v int32
	var cC int64
	_, _ = bY, cB
	af = 0
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bT = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == af {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 66143
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122975
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, I+122397, b)
	a = m.M
b:
	bR = m.G1
	Fn10781(m, bR+66097, 130, bR+884)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
R:
	if o == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	f = L
a:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	N = bZ
S:
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if p == 0 {
		goto T
	}
	b0 = m.G5
	if p != b0 {
		goto U
	}
T:
	ai = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ai != 0 {
		N = ai
		goto S
	}
	O = 0
	j = O
	c = O
	d = O
V:
	b2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[94])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if am == 0 {
		goto W
	}
	b4 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	h = b4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	an = 133
	if h == 0 {
		k = f
		u = an
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + 1
Y:
	ap = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = m.Env.PyObject_VectorcallMethod(m, b7, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq < 1073741824 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
j:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if e == au {
		k = f
		u = an
		goto i
	}
	if f == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b8 = m.G31
	if e == b8 {
		goto D
	}
	b9 = m.G30
	if e == b9 {
		goto D
	}
	ca = m.G5
	if e != ca {
		goto aa
	}
D:
	cb = m.G31
	ay = base.B2i32(e == cb)
ab:
	if ay != 0 {
		goto ac
	}
	ac = e
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+92))
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = j
	if D == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		s = bj
		t = ac
		goto E
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	s = bl
	t = ac
E:
	if t == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		v = s
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		v = s
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		v = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = s
	goto d
B:
	if l2 != 1 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	g = x
	goto h
C:
	bU = m.G1
	bV = Fn10947(m, l3, l1+l2<<2, b+56, b+52, l2, J, bU+66143)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bV < 0 {
		goto R
	}
	if l2 != 0 {
		g = o
		goto h
	}
	if o != 0 {
		g = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 66143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, w+122397, b+32)
	a = m.M
	goto b
P:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto C
U:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
ag:
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ah:
	b1 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	j = p
	c = P
	d = b1
	goto V
W:
	b5 = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	h = b5
	goto X
F:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = bO
	goto a
e:
	by = m.G1
	Fn10781(m, by+66097, u, by+884)
	a = m.M
	Fn10782(m, i, b+76, b+68, b+72)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == bD {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = j
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	if H == bH {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d == 0 {
		f = k
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		f = k
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		f = k
		goto a
	}
	bO = k
	goto F
c:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = j
	if E == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bt = m.G1
	Fn10781(m, bt+66097, u, bt+884)
	a = m.M
	s = 0
	t = k
	goto E
i:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == aM {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == aP {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	B = *(*int32)(unsafe.Add(a, uint32(i)+88))
	ce = m.G79
	if B == aS {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int32)(unsafe.Add(a, uint32(ce)))
	if q == l {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if aT&67108864 == 0 {
		goto ai
	}
	cg = Fn10800(m, q, l)
	a = m.M
	U = cg
I:
	if U != 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+88))
	V = co
aj:
	if V == 0 {
		goto c
	}
	aY = V
ak:
	cp = m.G80
	r = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	if r == n {
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	if aZ&67108864 == 0 {
		goto al
	}
	cr = Fn10800(m, r, n)
	a = m.M
	Z = cr
J:
	if Z == 0 {
		goto c
	}
x:
	a4 = m.G1
	Fn10781(m, a4+66097, u, a4+884)
	a = m.M
	Fn10782(m, i, b+72, b+68, b+76)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == a9 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ac = k
	goto ad
Z:
	Q = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	as = Q
an:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
am:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto j
	}
	as = ar
	goto an
M:
	k = e
	u = aL
	goto i
aa:
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ax {
		ay = ax
		goto ab
	}
	aL = 134
	goto M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	y = m.Env.PyObject_VectorcallMethod(m, cd, b+56, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto N
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if y == 0 {
		aL = 136
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto O
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if c == aE {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if d == 0 {
		f = e
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		f = e
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		f = e
		goto a
	}
	bO = e
	goto F
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+84))
	if -1 < ci {
		goto f
	}
	if -1 < aT {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cj&1073741824 == 0 {
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if ck&64 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if R == 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aU < 1 {
		aY = B
		goto ak
	}
	aV = aU
	S = R + 16
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if cl == l {
		goto e
	}
	aW = aV + -1
	if aW == 0 {
		V = B
		goto aj
	}
	aV = aW
	S = S + 4
	goto aq
f:
	cn = m.Env.PyErr_GivenExceptionMatches(m, q, l)
	a = m.M
	U = cn
	goto I
ap:
	T = q
ar:
	if T == 0 {
		goto as
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+128))
	if aX == l {
		goto e
	}
	T = aX
	goto ar
as:
	cm = m.G14
	U = base.B2i32(l == cm)
	goto I
al:
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+84))
	if -1 < ct {
		goto g
	}
	if -1 < aZ {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if cu&1073741824 == 0 {
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if cv&64 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if W == 0 {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a0 < 1 {
		goto c
	}
	a1 = a0
	X = W + 16
au:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if cw == n {
		goto x
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto c
	}
	a1 = a2
	X = X + 4
	goto au
g:
	cy = m.Env.PyErr_GivenExceptionMatches(m, r, n)
	a = m.M
	Z = cy
	goto J
at:
	Y = r
av:
	if Y == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if a3 != n {
		Y = a3
		goto av
	}
	goto x
aw:
	cx = m.G14
	Z = base.B2i32(n == cx)
	goto J
}
func Fn11510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, b4, b, d, b5, b6, an, b7, b8, b9, ao, ca, U, cb, D, ap int32
	var aq, cc, cd, ce, ar, as, p, cf, at, cg, au, ch, ci, q, av, aw int32
	var cj, ck, V, W, ax, ay, az, aA, A, E, aB, aC, X, aD, aE, aF int32
	var aG, aH, F, cl, cm, cn, co, aI, cp, aJ, Y, cq, aK, cr, cs, f int32
	var w, Z, u, aL, aa, aM, ct, aN, ab, aO, cu, aP, cv, h, aQ, aR int32
	var e, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, ac, ad, cI int32
	var cJ, cK, cL, cM, cN, aS, B, cO, aT, cP, cQ, aU, cR, cS, cT, cU int32
	var aV, G, aW, aX, aY, aZ, a0, a1, a2, a3, a4, Q, a5, a6, cV, c int32
	var a7, cW, cX, a8, a9, R, ba, cY, bb, ae, bc, bd, H, cZ, c0, c1 int32
	var c2, af, be, bf, bg, c3, c4, c5, S, bh, ag, bi, bj, bk, ah, I int32
	var J, bl, bm, i, bn, bo, c6, ai, v, K, bp, c7, c8, bq, br, bs int32
	var bt, bu, L, N, bv, c9, aj, da, O, bw, bx, db, dc, dd, by, r int32
	var de, df, ak, al, bz, bA, bB, bC, P, C, bD, bE, dg, dh, di, bF int32
	var bG, bH, bI, bJ, bK, T, bL, bM, bN, bO, bP, bQ, dj, bR, bS, dk int32
	var dl, dm, bT, l, n, o, j, k, bU, bV, bW, bX, x, y, z, bY int32
	var bZ, s, t, b0, b1, g, dn, b2, do, b3 int32
	_, _, _ = c2, c5, dm
	am = 0
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b5 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		b3 = am
	}
P:
	m.G0 = b + 80
	return b3
n:
	do = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = do
	goto P
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11344(m, l0)
	a = m.M
	goto n
a:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dn == 0 {
		goto c
	}
	b2 = m.G1
	Fn11484(m)
	a = m.M
	Fn11333(m, b2+91771, g, b2+1070)
	a = m.M
	goto c
d:
	if s == 0 {
		g = t
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		g = t
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = t
	goto a
e:
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		s = y
		t = z
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		s = y
		t = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = y
	t = z
	goto d
b:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if l == 0 {
		s = n
		t = o
		goto d
	}
	x = l
	y = n
	z = o
	goto e
p:
	l = bT
	n = 0
	o = 227
	j = h
	k = f
	goto b
h:
	bT = e
	goto p
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G21
	if a7 == cW {
		goto Q
	}
	cX = m.G20
	if a7 != cX {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 != 2 {
		H = a8
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		bb = a9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cY
S:
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bc <= 1073741823 {
		bj = R
		bk = bc
		ah = ae
		goto r
	}
	I = R
	J = ae
s:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		L = I
		N = J
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm == 0 {
		bs = c
		bt = I
		bu = J
		goto t
	}
	L = I
	N = J
f:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	bv = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98])))
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[105])))
	da = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aj, da)
	a = m.M
	if O == 0 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		r = O
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bw + 1
	r = O
u:
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = m.G43
	if de == df {
		goto U
	}
	P = r
	C = 0
	bD = -2147483645
	bE = b + 48 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	dg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = di
	bF = 0
	bG = Fn11330(m, P, bE, bD, bF)
	a = m.M
	if C == bF {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if bG != 0 {
		goto W
	}
	g = 229
	goto a
k:
	cf = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[100])))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if au == 0 {
		goto X
	}
	ch = m.T0[au].(func(*base.Module, int32, int32) int32)(m, p, at)
	a = m.M
	q = ch
Y:
	if q != 0 {
		goto Z
	}
	x = p
	y = 0
	z = 221
	goto e
O:
	if l2 != 0 {
		goto aa
	}
	g = 224
	goto a
N:
	b6 = m.G5
	if l2 == b6 {
		goto ab
	}
	an = 218
	if l2 == 0 {
		g = an
		goto a
	}
	b7 = m.G1
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+77816)
	a = m.M
	g = an
	goto a
ab:
	ao = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[98])))
	U = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	cb = *(*int32)(unsafe.Add(a, uint32(U)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ca, U, cb)
	a = m.M
	if D == 0 {
		goto ac
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		p = D
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
	p = D
	goto k
ac:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto w
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aq, cd)
	a = m.M
	if ce != 0 {
		goto ad
	}
	g = 221
	goto a
w:
	ar = Fn11336(m, U)
	a = m.M
	if ar != 0 {
		p = ar
		goto k
	}
	g = 221
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aa:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < as {
		c = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 1
	c = l2
	goto i
X:
	ci = m.Env.PyObject_GetAttr(m, p, at)
	a = m.M
	q = ci
	goto Y
Z:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ck = m.G43
	if cj == ck {
		goto ae
	}
	A = 0
	E = q
	aB = -2147483648
	aC = b + 52
af:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	aD = Fn11330(m, E, aC, aB, X)
	a = m.M
	if A == X {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	if aD != 0 {
		goto ag
	}
	g = 221
	goto a
ae:
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	A = W
	E = V
	aB = 1
	aC = b + 48
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD
	F = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	aI = Fn11327(m, F+841000, 0, cl, d, cm, cn, co)
	a = m.M
	if aI == 0 {
		g = 222
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aI
	cp = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[104])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aK == 0 {
		goto aj
	}
	cr = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, Y, aJ)
	a = m.M
	f = cr
ak:
	w = 224
	if f == 0 {
		g = w
		goto a
	}
	Z = 0
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto al
	}
	aL = 0
	l = Z
	n = aL
	o = w
	j = aL
	k = f
	goto b
aj:
	cs = m.Env.PyObject_GetAttr(m, Y, aJ)
	a = m.M
	f = cs
	goto ak
al:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		aN = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
	ct = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = ct
am:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aN
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		aP = ab
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = cu
an:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aP
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = m.Env.PyNumber_Add(m, u, cv)
	a = m.M
	if h == 0 {
		l = Z
		n = u
		o = w
		j = 0
		k = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		bT = Z
		goto p
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[106])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = m.Env.PyDict_SetItem(m, e, cx, cy)
	a = m.M
	if cz < 0 {
		goto h
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cD = m.Env.PyDict_SetItem(m, e, cB, cC)
	a = m.M
	if cD < 0 {
		goto h
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[108])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cH = m.Env.PyDict_SetItem(m, e, cF, cG)
	a = m.M
	if cH < 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	cJ = m.G28
	if ad == cJ {
		goto B
	}
	if cI&536870912 != 0 {
		goto B
	}
	cK = m.G28
	cL = m.Env.PyType_IsSubtype(m, ad, cK)
	a = m.M
	if cL == 0 {
		goto ao
	}
B:
	cM = Fn11504(m, e, ac)
	a = m.M
	aS = cM
ap:
	B = 0
	if B <= aS {
		goto aq
	}
	l = B
	n = e
	o = 228
	j = h
	k = f
	goto b
ao:
	cN = Fn11505(m, e, ac)
	a = m.M
	aS = cN
	goto ap
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	if aT == 0 {
		goto ar
	}
	cP = m.G1
	cQ = m.Env.Py_EnterRecursiveCall(m, cP+19140)
	a = m.M
	if cQ != 0 {
		l = B
		n = e
		o = w
		j = h
		k = f
		goto b
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, f, h, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aU != 0 {
		G = aU
		goto C
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		l = B
		n = e
		o = w
		j = h
		k = f
		goto b
	}
	cS = m.G1
	cT = m.G12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+55227)
	a = m.M
	l = B
	n = e
	o = w
	j = h
	k = f
	goto b
C:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	a2 = Fn11483(m, l0, G, b+76)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if a2 == 1 {
		goto as
	}
	if a2 == 0 {
		goto at
	}
	g = 224
	goto a
ar:
	aV = m.Env.PyObject_Call(m, f, h, e)
	a = m.M
	if aV == 0 {
		l = B
		n = e
		o = w
		j = h
		k = f
		goto b
	}
	G = aV
	goto C
at:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = cV
	goto i
as:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
H:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bQ = 224
	dj = Fn11501(m)
	a = m.M
	if dj != 0 {
		s = v
		t = bQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	bR = m.G1
	if v != 0 {
		goto au
	}
	bS = 30144
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + bS
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bR+59132, b+32)
	a = m.M
	s = v
	t = bQ
	goto d
t:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	L = bt
	N = bu
	goto f
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	v = m.T0[ai].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if v != 0 {
		goto ax
	}
	bN = 0
	goto H
K:
	x = c
	y = 0
	z = 224
	goto e
R:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i != 0 {
		goto aw
	}
	goto K
r:
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk + 1
	I = bj
	J = ah
	goto s
ay:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bh + 1
az:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= bi {
		I = S
		J = ag
		goto s
	}
	bj = S
	bk = bi
	ah = ag
	goto r
q:
	if H < 3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+122481, b)
	a = m.M
	goto K
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 2 {
		goto ay
	}
	H = bd
	goto q
aA:
	af = 0
	be = 224
	if H < af {
		x = c
		y = af
		z = be
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bf = m.G1
	if H == 1 {
		goto aB
	}
	bg = 30144
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + bg
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bf+59132, b+16)
	a = m.M
	x = c
	y = af
	z = be
	goto e
aB:
	bg = 122975
	goto aC
ax:
	K = m.T0[ai].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		bN = 1
		goto H
	}
	bp = 0
	c7 = m.T0[ai].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c8 = Fn11500(m, c7, 2)
	a = m.M
	if !(bp <= c8) {
		l = bp
		n = v
		o = 224
		j = K
		k = i
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		L = v
		N = K
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		L = v
		N = K
		goto f
	}
	bs = i
	bt = v
	bu = K
	goto t
T:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto L
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bx, dc)
	a = m.M
	if dd != 0 {
		goto aD
	}
	g = 229
	goto a
L:
	by = Fn11336(m, aj)
	a = m.M
	if by != 0 {
		r = by
		goto u
	}
	g = 229
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
U:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bA + 1
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	P = ak
	C = al
	bD = 4
	bE = b + 48
	goto V
W:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	if T == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
au:
	bS = 122975
	goto av
}
func Fn12218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bt, b, bu, D, E, R, bv, bw, k, u, bx, by, bz, v, S int32
	var d, T, bA, F, bB, p, U, w, bC, bD, bE, V, W, X, bF, bG int32
	var bH, Y, h, bI, Z, bJ, aa, bK, bL, j, x, ab, bM, bN, G, H int32
	var ac, ad, ae, af, n, q, ag, ah, ai, i, aj, ak, al, am, an, bO int32
	var I, bP, r, ao, ap, bQ, bR, bS, aq, f, bT, ar, as, bU, bV, c int32
	var at, au, av, bW, y, bX, bY, bZ, aw, b0, ax, ay, b1, b2, b3, b4 int32
	var az, aA, b5, aB, aC, b6, aD, b7, aE, b8, aF, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, J, cj, aG, ck, aH, aI, aJ, cl, aK, aL, cm int32
	var cn, aM, co, aN, aO, cp, cq, aP, cr, aQ, aR, cs, ct, aS, aT, cu int32
	var aU, cv, aV, cw, aW, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, e int32
	var cH, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, z, K, A, a7, g int32
	var cI, cJ, L, N, a8, a9, ba, bb, bc, s, o, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, B, bm, bn, l, C, bo, bp, bq, t int32
	var cK int64
	var cL, cM, br, O, cN, bs, P, cO float64
	_, _, _, _ = bz, bE, ch, cF
	Q = 0
	bt = m.G0
	b = bt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	bu = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	if l3 == Q {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 6100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, w+122397, b+32)
	a = m.M
d:
	bq = m.G1
	Fn12095(m, bq+6083, 144, bq+798)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		t = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		t = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		t = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = l
	goto f
v:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		l = B
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		l = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = B
	goto g
c:
	bl = m.G1
	Fn12095(m, bl+6083, 161, bl+798)
	a = m.M
	B = 0
	goto v
b:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = m.G43
	if cI == cJ {
		goto L
	}
	bc = b + 92
	s = f
	o = 0
	bd = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	be = Fn12094(m, s, bc, bd)
	a = m.M
	if o == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if be != 0 {
		B = be
		goto v
	}
	goto c
y:
	if 1073741823 < K {
		g = A
		goto b
	}
	a7 = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		g = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = A
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	K = z
	A = c
	goto y
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if c == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
A:
	l = 0
	goto g
l:
	a2 = m.G1
	Fn12095(m, a2+6083, 160, a2+798)
	a = m.M
	goto A
m:
	bI = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[112])))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aa == 0 {
		goto N
	}
	bK = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, h, Z)
	a = m.M
	j = bK
O:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto P
	}
	if 1073741823 < x {
		goto B
	}
	ab = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = m.G43
	if bM == bN {
		goto Q
	}
	n = 0
	q = j
	ag = b + 92
	ah = -2147483648
R:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	i = Fn12094(m, q, ag, ah)
	a = m.M
	if n == ai {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto C
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if i == 0 {
		goto l
	}
	an = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[113])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bO, I, bP)
	a = m.M
	if r == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		f = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	f = r
D:
	bT = m.G5
	if d == bT {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
U:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bV, b+88, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto E
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if c == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G35
	if av != bW {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G35
	if y != bX {
		goto W
	}
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bY = m.Env.PyFloat_FromDouble(m, base.F64_add(cL, cM))
	a = m.M
	e = bY
a:
	if e == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	K = cH
	A = e
	goto y
X:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Y
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, X, bG)
	a = m.M
	if bH == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	Y = Fn12098(m, F)
	a = m.M
	if Y == 0 {
		goto l
	}
	h = Y
	goto m
Z:
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
o:
	T = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[110])))
	F = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[111])))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, F, bB)
	a = m.M
	if p == 0 {
		goto X
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		h = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	h = p
	goto m
t:
	if l2 != 1 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	d = v
	goto o
u:
	bv = m.G1
	bw = Fn12189(m, l3, l1+l2<<2, b+88, b+84, l2, D, bv+6100)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bw < 0 {
		goto Z
	}
	if l2 != 0 {
		d = k
		goto o
	}
	if k != 0 {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 6100
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 122975
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, u+122397, b+64)
	a = m.M
	goto d
J:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto u
N:
	bL = m.Env.PyObject_GetAttr(m, h, Z)
	a = m.M
	j = bL
	goto O
P:
	if 1073741823 < x {
		goto F
	}
	a0 = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	a1 = m.G1
	Fn12095(m, a1+6083, 160, a1+798)
	a = m.M
	goto A
Q:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto G
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	n = H
	q = G
	ag = b + 88
	ah = 1
	goto R
S:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ae
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ap, bR)
	a = m.M
	if bS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aq = Fn12098(m, I)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto D
T:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		g = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	g = aZ
	goto b
V:
	ci = m.G36
	if av != ci {
		goto af
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = m.G36
	if J != cj {
		goto ag
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aG) {
		goto ah
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = ck * (1 - aG&3)
	if aH != 0 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI <= 1073741823 {
		goto aj
	}
	e = d
	goto a
W:
	bZ = m.G36
	if y != bZ {
		goto ak
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aw) {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = b0 * (1 - aw&3)
	if ax != 0 {
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto an
	}
	g = c
	goto b
ak:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if b3&1 == 0 {
		goto p
	}
	b4 = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	if az == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto p
	}
	b5 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	e = b5
	goto a
q:
	cN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b2 = m.Env.PyFloat_FromDouble(m, base.F64_add(O, cN))
	a = m.M
	e = b2
	goto a
al:
	br = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(br, float64(-1)) != 0 {
		O = br
		goto q
	}
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 != 0 {
		goto e
	}
	O = float64(-1)
	goto q
am:
	O = base.F64_convert_i32_s(ax)
	goto q
an:
	z = ay + 1
	goto k
p:
	aB = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if aB == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto h
	}
	b6 = m.G41
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b6 != aD {
		e = aD
		goto a
	}
	b7 = m.G41
	aE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aE {
		goto h
	}
	b8 = m.G41
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = aF
	if aF != 0 {
		goto h
	}
	b9 = m.G41
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, ce+122758, b)
	a = m.M
	goto e
af:
	cG = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	e = cG
	goto a
r:
	aS = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if aS == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto i
	}
	cu = m.G41
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cu != aU {
		e = aU
		goto a
	}
	cv = m.G41
	aV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aV {
		goto i
	}
	cw = m.G41
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = aW
	if aW != 0 {
		goto i
	}
	cx = m.G41
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, cC+122758, b+16)
	a = m.M
	goto e
ag:
	cq = m.G35
	if J != cq {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aP) {
		goto ao
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = cr * (1 - aP&3)
	if aQ != 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR <= 1073741823 {
		goto aq
	}
	e = d
	goto a
H:
	co = m.G36
	aN = *(*int32)(unsafe.Add(a, uint32(co)+48))
	if aN == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto r
	}
	cp = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	e = cp
	goto a
ah:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cn&1 == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto ar
	}
	g = c
	goto b
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aJ) {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = cl * (1 - aJ&3)
	if aK != 0 {
		goto as
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 1073741823 {
		goto at
	}
	g = c
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	e = d
	goto a
as:
	cm = m.Env.PyLong_FromSsize_t(m, aK+aH)
	a = m.M
	e = cm
	goto a
at:
	z = aL + 1
	goto k
ar:
	z = aM + 1
	goto k
s:
	cO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ct = m.Env.PyFloat_FromDouble(m, base.F64_add(P, cO))
	a = m.M
	e = ct
	goto a
ao:
	bs = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bs, float64(-1)) != 0 {
		P = bs
		goto s
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs != 0 {
		goto e
	}
	P = float64(-1)
	goto s
ap:
	P = base.F64_convert_i32_s(aQ)
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
	e = d
	goto a
L:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
au:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bc = b + 88
	s = L
	o = N
	bd = 2
	goto M
}
func Fn12701(m *base.Module) int32 {
	a := m.M
	var am, b, G, c, y, an, ao, ap, aq, ar, H, h, as, at, au, av int32
	var aw, ax, ay, az, aA, I, e, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, J, z, aQ, aR, aS, aT, aU, K, A, aV int32
	var aW, aX, aY, aZ, L, w, a0, a1, a2, a3, a4, a5, N, f, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, O, q, bg, bh, bi, bj, bk, bl int32
	var bm, P, g, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, Q, r, bx int32
	var by, bz, bA, bB, bC, bD, R, i, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, S, x, bN, bO, bP, bQ, bR, bS, T, n, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, U, j, b1, b2, b3, b4, b5, b6, b7, b8, b9, V, k int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, W, s, cj, ck, cl, cm, cn int32
	var co, cp, X, t, cq, cr, cs, ct, cu, cv, cw, Y, u, cx, cy, cz int32
	var cA, cB, cC, cD, Z, v, cE, cF, cG, cH, cI, cJ, cK, aa, l, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, ab, o, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, ac, p, c2, c3, c4, c5, c6, c7, c8, c9, ad, B, da, db int32
	var dc, dd, ae, C, de, df, dg, dh, di, af, d, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ag, ah, ai, E int32
	var aj, F, ak, al, D int32
	var dA int64
	am = m.G0
	b = am - 176
	m.G0 = b
	G = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		D = G
		goto b
	}
	y = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	H = Fn12715(m, b+108, b+112, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	I = Fn12715(m, b+104, b+112, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	J = Fn12715(m, b+100, b+112, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	K = Fn12715(m, b+96, b+112, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143]))) = K
	if K == 0 {
		goto a
	}
	A = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	L = Fn12715(m, b+92, b+112, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147]))) = L
	if L == 0 {
		goto a
	}
	w = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	N = Fn12715(m, b+88, b+112, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151]))) = N
	if N == 0 {
		goto a
	}
	f = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	O = Fn12715(m, b+84, b+112, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	P = Fn12715(m, b+80, b+112, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	Q = Fn12715(m, b+76, b+112, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165]))) = Q
	if Q == 0 {
		goto a
	}
	r = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	R = Fn12715(m, b+72, b+112, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	S = Fn12715(m, b+68, b+112, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	T = Fn12715(m, b+64, b+112, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177]))) = T
	if T == 0 {
		goto a
	}
	n = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	U = Fn12715(m, b+60, b+112, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	V = Fn12715(m, b+56, b+112, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188]))) = V
	if V == 0 {
		goto a
	}
	k = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	W = Fn12715(m, b+52, b+112, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192]))) = W
	if W == 0 {
		goto a
	}
	s = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	X = Fn12715(m, b+48, b+112, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	Y = Fn12715(m, b+44, b+112, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	Z = Fn12715(m, b+40, b+112, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	aa = Fn12715(m, b+36, b+112, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208]))) = aa
	if aa == 0 {
		goto a
	}
	l = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	ab = Fn12715(m, b+32, b+112, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	ac = Fn12715(m, b+28, b+112, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220]))) = ac
	if ac == 0 {
		goto a
	}
	p = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	ad = Fn12715(m, b+24, b+112, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227]))) = ad
	if ad == 0 {
		goto a
	}
	B = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	dA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(dA, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	dc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[229])))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[230])))
	ae = Fn12715(m, b+20, b+112, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[231]))) = ae
	if ae == 0 {
		goto a
	}
	C = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[233])))
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[234])))
	af = Fn12715(m, b+16, b+112, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[235]))) = af
	if af == 0 {
		goto a
	}
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	ag = Fn12715(m, b+12, b+112, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		D = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	E = 0
	if ai == E {
		al = E
		goto c
	}
	D = E
b:
	m.G0 = b + 176
	return D
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		D = G
		goto b
	}
	F = -1
	ak = aj + F
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		D = F
		goto b
	}
	al = F
	goto c
}
func Fn13398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bS, b, bT, T, U, aj, bU, ak, bV, k, G, bW, bX, bY, H int32
	var al, g, V, bZ, am, b0, an, b1, I, b2, b3, b4, ao, ap, b5, d int32
	var b6, aq, ar, l, b7, as, at, au, c, b8, av, aw, n, ax, ay, az int32
	var J, b9, o, aA, ca, K, W, aB, aC, aD, aE, z, s, aF, aG, aH int32
	var A, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, B, cb, X, p, cc, aR int32
	var Y, aS, Z, aT, cd, L, q, r, ce, aU, cf, aV, cg, ch, h, aW int32
	var aX, ci, aa, cj, C, aY, aZ, ck, cl, cm, ab, a0, t, a1, a2, a3 int32
	var cn, a4, co, ac, cp, D, a5, a6, cq, cr, cs, ad, a7, u, a8, a9 int32
	var ba, ct, cu, bb, v, bc, bd, be, bf, N, bg, bh, bi, bj, bk, bl int32
	var bm, cv, bn, cw, bo, cx, bp, w, bq, br, ae, af, x, E, e, bs int32
	var bt, bu, bv, cy, cz, cA, cB, cC, ag, bw, bx, cD, O, P, cE, cF int32
	var by, cG, cH, cI, cJ, y, bz, bA, bB, bC, cK, cL, ah, bD, bE, bF int32
	var bG, bH, cM, cN, i, Q, bI, bJ, j, R, bK, bL, bM, bN, bO, f int32
	var S, bP, bQ, bR, F int32
	var cO int64
	_, _ = bY, b4
	ai = 0
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	bT = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	if l3 == ai {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 89257
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122975
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+122397, b)
	a = m.M
a:
	bR = m.G1
	Fn13203(m, bR+89225, 378, bR+2479)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto M
	}
	j = 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	bO = m.G1
	Fn13203(m, bO+89225, 380, bO+2479)
	a = m.M
	f = 0
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		F = f
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		F = f
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		F = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = f
	goto d
N:
	b5 = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	d = b5
	goto t
O:
	if k == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bZ = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[253])))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if an == V {
		goto N
	}
	b1 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	d = b1
	goto t
r:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	g = H
	goto i
s:
	bU = m.G1
	ak = 0
	bV = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, T, bU+89257, ak)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bV < ak {
		goto O
	}
	if l2 != 0 {
		g = k
		goto i
	}
	if k != 0 {
		g = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 89257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122975
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, G+122397, b+32)
	a = m.M
	goto a
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto s
M:
	b6 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[254])))
	l = m.Env.X_PyType_Lookup(m, aq, ar)
	a = m.M
	if l == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b7)+136))
	if as != 0 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		c = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	c = l
u:
	b8 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[255])))
	n = m.Env.X_PyType_Lookup(m, av, aw)
	a = m.M
	if n == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	if ay != 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	o = n
	aA = ax
W:
	ca = m.G43
	if aA == ca {
		goto X
	}
	z = o
	s = 0
	aF = b + 60
	aG = -2147483648
Y:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	A = Fn13193(m, z, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if s == aH {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	if A == aM {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(B)+92))
	X = cb
Z:
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	if p == 0 {
		goto aa
	}
	cc = m.G5
	if p != cc {
		goto ab
	}
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aR != 0 {
		X = aR
		goto Z
	}
	Y = 0
	L = Y
	q = Y
	r = Y
ac:
	ce = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[256])))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aV == 0 {
		goto ad
	}
	cg = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, g, aU)
	a = m.M
	h = cg
ae:
	aW = 0
	if h == aW {
		w = aW
		goto c
	}
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[257])))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[258])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ci, aa, cj)
	a = m.M
	if C == 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	t = C
ah:
	a1 = Fn13350(m, h, t)
	a = m.M
	if 0 <= a1 {
		goto ai
	}
	w = t
c:
	Fn13174(m, h)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	Fn13174(m, w)
	a = m.M
	br = m.G1
	Fn13203(m, br+89225, 381, br+2479)
	a = m.M
	Fn13334(m, B, b+76, b+72, b+68)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	E = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if E == bq {
		P = x
		goto l
	}
	e = Fn13200(m, c, E)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if e == 0 {
		P = x
		goto l
	}
	cy = m.G31
	if e == cy {
		goto A
	}
	cz = m.G30
	if e == cz {
		goto A
	}
	cA = m.G5
	if e != cA {
		goto aj
	}
A:
	cB = m.G31
	ag = base.B2i32(e == cB)
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if ag < 0 {
		P = x
		goto l
	}
	if ag != 0 {
		goto al
	}
	cD = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, cD, ae, af, x)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = O
l:
	Fn13335(m, B, q, L, r)
	a = m.M
	i = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		j = i
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		j = i
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		j = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	j = i
	goto e
m:
	i = 0
	goto f
R:
	cM = m.G4
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.Env.PyErr_SetObject(m, cN, ar)
	a = m.M
	goto m
S:
	au = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l, d, aq)
	a = m.M
	if au == 0 {
		goto m
	}
	c = au
	goto u
al:
	Fn13174(m, ae)
	a = m.M
	Fn13174(m, af)
	a = m.M
	Fn13174(m, x)
	a = m.M
	Fn13335(m, B, q, L, r)
	a = m.M
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		f = bF
		goto b
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	f = bH
	goto b
k:
	ah = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		i = ah
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		i = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ah
	goto f
T:
	cK = m.G4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetObject(m, cL, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto k
U:
	J = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, n, d, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = J
	aA = b9
	goto W
X:
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
am:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	z = K
	s = W
	aF = b + 56
	aG = 1
	goto Y
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
ao:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
ap:
	cd = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	L = p
	q = Z
	r = cd
	goto ac
ad:
	ch = m.Env.PyObject_GetAttr(m, g, aU)
	a = m.M
	h = ch
	goto ae
n:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if y == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		f = v
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		f = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = v
	goto b
aq:
	cE = m.G1
	cF = m.Env.Py_EnterRecursiveCall(m, cE+19140)
	a = m.M
	if cF != 0 {
		goto E
	}
	by = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if by != 0 {
		y = by
		goto n
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG != 0 {
		goto E
	}
	cH = m.G1
	cI = m.G12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+55227)
	a = m.M
E:
	y = 0
	goto n
F:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	w = bp
	goto c
af:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ar
	}
	ck = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	ab = Fn13206(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	a0 = 0
	if ab == a0 {
		w = a0
		goto c
	}
	t = ab
	goto ah
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cn = m.G31
	if a1 != 0 {
		v = cn
		goto H
	}
	a4 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[257])))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[259])))
	cp = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, co, ac, cp)
	a = m.M
	if D == 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	u = D
au:
	a8 = Fn13350(m, h, u)
	a = m.M
	if 0 <= a8 {
		goto av
	}
	w = u
	goto c
H:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be + 1
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	if N == bg {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cv = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[260])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if bo != 0 {
		goto aq
	}
	cx = m.Env.PyObject_Call(m, c, bn, int32(0))
	a = m.M
	y = cx
	goto n
as:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto ax
	}
	cq = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a6, cr)
	a = m.M
	if cs == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ad = Fn13206(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	a7 = 0
	if ad == a7 {
		w = a7
		goto c
	}
	u = ad
	goto au
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ct = m.G30
	cu = m.G31
	if a8 != 0 {
		goto ay
	}
	bb = ct
az:
	v = bb
	goto H
ay:
	bb = cu
	goto az
aj:
	cC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ag = cC
	goto ak
}
func Fn13756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bX, b, ap, S, T, aq, U, ar, bY, bZ, as, b0, at, b1, au int32
	var V, b2, W, b3, b4, o, p, q, av, b5, X, b6, x, aw, Y, ax int32
	var Z, ay, b7, az, b8, b9, ca, cb, aa, ab, ac, cc, ad, aA, cd, ce int32
	var H, cf, cg, ch, aB, ci, cj, ck, aC, j, cl, cm, ae, af, aD, aE int32
	var aF, aG, r, y, aH, aI, f, aJ, aK, aL, aM, aN, s, aO, cn, co int32
	var aP, cp, ag, aQ, aR, ah, cq, cr, cs, ct, aS, cu, cv, cw, ai, aT int32
	var aj, aU, z, aV, aW, h, aX, aY, cx, aZ, A, a0, cy, cz, a1, a2 int32
	var c, i, l, n, a3, cA, ak, cB, B, a4, a5, a6, cC, a7, a8, cD int32
	var cE, cF, a9, cG, cH, cI, ba, k, cJ, bb, cK, bc, cL, cM, g, bd int32
	var be, cN, bf, cO, bg, cP, cQ, t, cR, cS, al, am, bh, bi, bj, bk int32
	var C, u, bl, bm, I, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var an, by, bz, D, J, E, F, bA, bB, bC, bD, bE, bF, d, e, bG int32
	var v, w, bH, bI, K, bJ, bK, L, bL, bM, N, bN, bO, bP, O, cT int32
	var cU, cV, P, bQ, bR, Q, bS, bT, R, bU, bV, bW, G int32
	var cW, cX int64
	_, _, _, _, _ = ch, ct, cw, cF, cV
	ao = 0
	bX = m.G0
	b = bX - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ap = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	if l3 == ao {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 12211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 30144
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+122397, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if R == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bW = m.G1
	Fn13657(m, bW+12141, 234, bW+1691)
	a = m.M
	G = 0
d:
	m.G0 = b + 144
	return G
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 12211
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 30144
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+122397, b+80)
	a = m.M
	goto f
i:
	if v == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		G = w
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		G = w
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	G = w
	goto d
a:
	bG = m.G1
	Fn13657(m, bG+12141, e, bG+1691)
	a = m.M
	v = d
	w = 0
	goto i
u:
	d = 0
	e = 238
	goto a
e:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		d = aN
		e = s
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		d = aN
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = 0
	e = s
	goto a
v:
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if D != 0 {
		goto O
	}
	d = E
	e = F
	goto a
m:
	cJ = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[266])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bc == 0 {
		goto P
	}
	cL = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, k, bb)
	a = m.M
	g = cL
Q:
	if g != 0 {
		goto R
	}
	D = 0
	J = k
	E = c
	F = 239
	goto v
S:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto x
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, a9, cH)
	a = m.M
	if cI != 0 {
		goto T
	}
	d = c
	e = 239
	goto a
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cC = Fn13711(m)
	a = m.M
	if cC == 0 {
		goto V
	}
	d = 0
	e = s
	goto a
b:
	a3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[264])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[265])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if B == 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		k = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	k = B
	goto m
n:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cm = m.G43
	if cl == cm {
		goto W
	}
	r = 0
	y = j
	aH = b + 132
	aI = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	f = Fn13652(m, y, aH, aI)
	a = m.M
	if r == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aN = 0
	s = 238
	if f != 0 {
		goto Y
	}
	d = 0
	e = s
	goto a
Z:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto aa
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aB, cj)
	a = m.M
	if ck == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aC = Fn13659(m, X)
	a = m.M
	if aC == 0 {
		goto u
	}
	j = aC
	goto n
A:
	cc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[263])))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		c = ad
		i = aa
		l = ab
		n = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[263])))
	c = ce
	i = aa
	l = ab
	n = ac
	goto b
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	b7 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < az {
		goto ad
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = az + 1
ad:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aa = ca
	ab = b + 128 | 4
	ac = cb
	goto A
r:
	bY = m.G1
	bZ = Fn13703(m, l3, l1+l2<<2, b+128, b+112, l2, S, bY+12211)
	a = m.M
	if bZ < 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as != 0 {
		V = as
		goto ae
	}
	b0 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto af
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
af:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	V = au
ae:
	if 1 < uint32(l2) {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b2 == 0 {
		bP = l2
		goto t
	}
	W = l2 + 1
	if W == 2 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+112+W<<2)))
	if b3 == 0 {
		bP = W
		goto t
	}
B:
	b4 = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	q = b + 128 | 4
	if V == b4 {
		aa = p
		ab = q
		ac = o
		goto A
	}
	av = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[264])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[268])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if x == 0 {
		goto Z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		j = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	j = x
	goto n
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto r
M:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	goto s
W:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	r = af
	y = ae
	aH = b + 128
	aI = 2
	goto X
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = m.G21
	if aO == cn {
		goto ak
	}
	co = m.G20
	if aO != co {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aP != 1 {
		ah = aP
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cp)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aQ <= 1073741823 {
		aj = ag
		aU = aQ
		goto E
	}
	z = ag
F:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		c = z
		i = p
		l = q
		n = o
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		c = z
		i = p
		l = q
		n = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = z
	i = p
	l = q
	n = o
	goto b
al:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	A = m.T0[aZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if A == 0 {
		goto U
	}
	a0 = 0
	cy = m.T0[aZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cz = Fn13710(m, cy, 1)
	a = m.M
	if a0 <= cz {
		goto am
	}
	D = A
	J = h
	E = a0
	F = 238
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	z = aj
	goto F
an:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= aT {
		z = ai
		goto F
	}
	aj = ai
	aU = aT
	goto E
D:
	if ah < 2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	cq = m.G1
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+122481, b+32)
	a = m.M
	goto e
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR == 1 {
		goto an
	}
	ah = aR
	goto D
ao:
	if ah < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 30144
	cu = m.G25
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, aS+59132, b+48)
	a = m.M
	goto e
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		c = A
		i = p
		l = q
		n = o
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		c = A
		i = p
		l = q
		n = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = A
	i = p
	l = q
	n = o
	goto b
V:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8 + 30144
	cD = m.G25
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, a8+59132, b+64)
	a = m.M
	d = a7
	e = s
	goto a
x:
	ba = Fn13659(m, ak)
	a = m.M
	if ba != 0 {
		k = ba
		goto m
	}
	d = c
	e = 239
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
P:
	cM = m.Env.PyObject_GetAttr(m, k, bb)
	a = m.M
	g = cM
	goto Q
R:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	cN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[267])))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bg == 0 {
		goto ap
	}
	cP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, i, bf)
	a = m.M
	t = cP
aq:
	if t == 0 {
		goto ar
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cS = m.G43
	if cR == cS {
		goto as
	}
	C = g
	u = 0
	bl = l
	bm = -2147483645
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	I = Fn13652(m, C, bl, bm)
	a = m.M
	if u == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if I != 0 {
		goto au
	}
	d = c
	e = 239
	goto a
ap:
	cQ = m.Env.PyObject_GetAttr(m, i, bf)
	a = m.M
	t = cQ
	goto aq
ar:
	an = 239
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		d = c
		e = an
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		d = c
		e = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = an
	goto a
as:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bh + 1
av:
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bi + 1
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	C = al
	u = am
	bl = b + 128
	bm = 4
	goto at
au:
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		v = c
		w = bv
		goto i
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	v = c
	w = bx
	goto i
O:
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bC <= 1073741823) {
		d = E
		e = F
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		d = E
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = E
	e = F
	goto a
}
func Fn14103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, L, bR, v, ad, N, ae, O, af, P, ag, Q, ah, R, bS int32
	var bT, S, ai, T, aj, U, ak, V, al, w, bU, bV, bW, W, bX, bY int32
	var am, an, X, ao, Y, bZ, ap, aq, Z, q, r, b0, b1, b2, b3, ar int32
	var as, e, f, c, d, b4, b5, at, au, g, b6, b7, b8, b9, ca, av int32
	var aw, ax, cb, ay, j, cc, az, cd, ce, aA, cf, cg, ch, aB, o, aC int32
	var aD, aE, aF, ci, aG, cj, aH, ck, cl, aI, aJ, aK, aL, aM, aN, cm int32
	var aO, cn, aP, co, cp, aQ, aa, aR, aS, cq, aT, cr, aU, cs, ct, aV int32
	var aW, aX, aY, cu, aZ, cv, a0, cw, cx, a1, a2, a3, a4, cy, cz, cA int32
	var cB, a5, cC, ab, a6, a7, cD, cE, a8, ac, cF, a9, cG, cH, s, cI int32
	var cJ, ba, cK, bb, cL, p, cM, bc, cN, bd, cO, cP, be, bf, bg, bh int32
	var bi, bj, bk, bl, x, y, bm, bn, bo, bp, bq, cQ, i, h, k, l int32
	var br, bs, bt, bu, z, A, bv, bw, B, bx, n, C, by, bz, D, bA int32
	var bB, E, bC, bD, F, bE, bF, t, G, cR, cS, cT, H, bG, bH, I int32
	var bI, bJ, J, bK, bL, K, bM, bN, bO, u int32
	var bP, cU, cV int64
	_, _ = bW, cT
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	L = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	cU = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	if l3 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, w+122397, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	bO = m.G1
	Fn13806(m, bO+101645, 170, bO+2690)
	a = m.M
	u = 0
e:
	m.G0 = b + 112
	return u
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+122397, b+32)
	a = m.M
	goto c
N:
	t = r + 2
	goto b
O:
	t = r + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G21
	if b4 != b5 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		g = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
	g = d
v:
	b6 = m.G1
	b7 = m.G5
	b8 = m.G10
	if e != b7 {
		goto Q
	}
	bo = b6 + 76398
	bp = 0
	bq = b8
R:
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, cQ, bo)
	a = m.M
	i = g
	h = bp
	k = 0
	l = 171
a:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if h == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if k == 0 {
		B = l
		goto m
	}
	z = k
	A = l
S:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		B = A
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		B = A
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = A
m:
	bx = m.G1
	Fn13806(m, bx+101645, B, bx+2690)
	a = m.M
	n = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto p
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		u = n
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		u = n
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = n
	goto e
x:
	am = 0
	an = (am - l2) & 3
	if an == am {
		Z = l2
		goto T
	}
	X = b + 96 + l2<<2
	ao = an
	Y = l2
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if bZ == 0 {
		t = Y
		goto b
	}
	ap = Y + 1
	aq = ao + -1
	if aq != 0 {
		X = X + 4
		ao = aq
		Y = ap
		goto U
	}
	Z = ap
T:
	if uint32(l2+-1) < 3 {
		goto f
	}
	q = b + 96 + Z<<2
	r = Z
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b0 == 0 {
		t = r
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b1 != 0 {
		goto W
	}
	t = r + 1
	goto b
K:
	W = 0
	bX = m.G1
	bY = Fn14062(m, l3, ad, b+64, W, b+96, l2, v, bX+102489, W)
	a = m.M
	if bY < W {
		goto c
	}
	goto x
r:
	if l2 != 4 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = 0
	bS = m.G1
	bT = Fn14062(m, l3, ad, b+64, R, b+96, l2, v, bS+102489, R)
	a = m.M
	if bT < R {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto x
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b2 == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b3 == 0 {
		goto O
	}
	ar = 4
	as = r + ar
	if as != ar {
		q = q + 16
		r = as
		goto V
	}
	goto f
y:
	i = g
	h = j
	k = 0
	l = 171
	goto a
z:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		n = x
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		n = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = x
	goto g
A:
	bl = m.G1
	Fn13806(m, bl+101645, bj, bl+2690)
	a = m.M
	x = 0
	y = bk
	goto z
h:
	cM = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[272])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bd == 0 {
		goto af
	}
	cO = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, p)
	a = m.M
	be = cO
ag:
	if 0 <= be {
		goto ah
	}
	bj = 177
	bk = p
	goto A
q:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[272])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto ai
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ac, a8)
	a = m.M
	s = cG
aj:
	cI = m.G5
	if s != 0 {
		goto ak
	}
	bj = 176
	bk = cI
	goto A
al:
	cD = m.G5
	if ab != cD {
		p = ab
		goto h
	}
	goto q
B:
	a7 = m.G1
	Fn13806(m, a7+101645, a6, a7+2690)
	a = m.M
	n = 0
	goto g
P:
	au = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if au != 0 {
		g = au
		goto v
	}
	a6 = 171
	goto B
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G9
	if b9 != ca {
		goto am
	}
	av = m.Env.PyDict_Copy(m, e)
	a = m.M
	if av != 0 {
		j = av
		goto C
	}
	aw = 0
	i = g
	h = aw
	k = aw
	l = 171
	goto a
C:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cc)+64))
	if az == 0 {
		goto an
	}
	cd = m.G1
	ce = m.Env.Py_EnterRecursiveCall(m, cd+19140)
	a = m.M
	if ce != 0 {
		goto y
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, f, g, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		o = aA
		goto D
	}
	cf = m.G1
	cg = m.G12
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch != 0 {
		goto y
	}
	bo = cf + 55227
	bp = j
	bq = cg
	goto R
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	cb = m.G9
	ay = Fn13804(m, cb, b+68, -2147483647)
	a = m.M
	if ay != 0 {
		j = ay
		goto C
	}
	i = g
	h = ax
	k = 0
	l = 171
	goto a
D:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto F
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ci = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[273])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aH == 0 {
		goto ao
	}
	ck = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, o)
	a = m.M
	aI = ck
ap:
	if 0 <= aI {
		goto aq
	}
	z = o
	A = 171
	goto S
an:
	aB = m.Env.PyObject_Call(m, f, g, j)
	a = m.M
	if aB != 0 {
		o = aB
		goto D
	}
	i = g
	h = j
	k = 0
	l = 171
	goto a
ao:
	cl = m.Env.PyObject_SetAttr(m, c, aG, o)
	a = m.M
	aI = cl
	goto ap
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + 1
as:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
at:
	cm = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[274])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aP == 0 {
		goto au
	}
	co = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, f)
	a = m.M
	aQ = co
av:
	aa = 172
	if 0 <= aQ {
		goto aw
	}
	i = e
	h = d
	k = f
	l = aa
	goto a
au:
	cp = m.Env.PyObject_SetAttr(m, c, aO, f)
	a = m.M
	aQ = cp
	goto av
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	cq = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[275])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aU == 0 {
		goto ax
	}
	cs = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, d)
	a = m.M
	aV = cs
ay:
	aW = 0
	if aW <= aV {
		goto az
	}
	i = e
	h = d
	k = aW
	l = aa
	goto a
ax:
	ct = m.Env.PyObject_SetAttr(m, c, aT, d)
	a = m.M
	aV = ct
	goto ay
az:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	cu = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[276])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if a0 == 0 {
		goto aA
	}
	cw = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, e)
	a = m.M
	a1 = cw
aB:
	a2 = 0
	if a2 <= a1 {
		goto aC
	}
	i = e
	h = 0
	k = a2
	l = aa
	goto a
aA:
	cx = m.Env.PyObject_SetAttr(m, c, aZ, e)
	a = m.M
	a1 = cx
	goto aB
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[272])))
	cA = m.Env.PyObject_GetOptionalAttr(m, f, cz, b+64)
	a = m.M
	if cA != 0 {
		goto aD
	}
	cB = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a5 {
		goto q
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a5 + 1
	goto q
aD:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab != 0 {
		goto al
	}
	a6 = 174
	goto B
ai:
	cH = m.Env.PyObject_GetAttr(m, ac, a8)
	a = m.M
	s = cH
	goto aj
ak:
	cJ = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ba {
		p = s
		goto h
	}
	cK = m.G5
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = bb
	if bb != 0 {
		p = s
		goto h
	}
	cL = m.G5
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	p = s
	goto h
af:
	cP = m.Env.PyObject_SetAttr(m, c, bc, p)
	a = m.M
	be = cP
	goto ag
ah:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		bi = bf
		goto aE
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	bi = bh
aE:
	x = bi
	y = p
	goto z
}

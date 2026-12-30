//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p84"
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
	Fn388(m, V+5058, 366, V+2422)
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
	Fn388(m, co+5058, L, co+2422)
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
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, am, b3, U, V, an, W, ao, X, b4, b5, ap, b6, aq, b7 int32
	var ar, Y, b8, F, b9, ca, cb, G, as, at, H, au, Z, aa, av, cc int32
	var aw, cd, ax, e, c, ay, ce, az, cf, aA, cg, x, ch, aB, aC, aD int32
	var ci, cj, ck, I, aE, aF, aG, cl, k, aH, cm, cn, co, cp, aI, aJ int32
	var aK, aL, aM, aN, cq, r, aO, cr, cs, g, aP, aQ, aR, aS, aT, ct int32
	var cu, cv, cw, aU, aV, aW, aX, d, cx, aY, cy, ab, cz, z, aZ, a0 int32
	var cA, cB, cC, cD, cE, a1, n, cF, cG, ac, ad, a2, a3, a4, a5, A int32
	var y, a6, a7, a8, a9, ba, bb, bc, bd, cH, cI, be, cJ, bf, cK, h int32
	var cL, cM, cN, cO, bg, bh, cP, cQ, bi, cR, bj, cS, cT, p, bk, cU int32
	var ae, cV, B, bl, bm, cW, cX, cY, bn, s, bo, bp, bq, br, bs, af int32
	var bt, cZ, c0, C, bu, bv, bw, bx, ag, by, c1, c2, D, bz, bA, bB int32
	var bC, bD, f, bE, c3, c4, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, J, K, L, N, O, bQ, bR, t, u, v, w, bS, bT, l, i int32
	var j, bU, ah, ai, aj, P, c5, ak, Q, R, al, bV, o, q, bW, bX int32
	var S, bY, bZ, T, b0, b1, E int32
	var c6 int64
	_, _, _ = cb, ch, ck
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	c6 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	if l3 == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 112904
	ch = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	aB = x + 6331
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto T
	}
	aC = 2
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto V
	}
	aD = x + 30434
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, x+123345, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	aG = m.G1
	Fn388(m, aG+112885, 1137, aG+2422)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
o:
	if k != 0 {
		goto X
	}
	aH = m.G1
	Fn388(m, aH+112885, 1142, aH+2422)
	a = m.M
	o = 0
	q = e
c:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		E = o
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		E = o
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		E = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = o
	goto e
Y:
	cl = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	k = cl
	goto o
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
Z:
	ce = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aA == 0 {
		goto Y
	}
	cg = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	k = cg
	goto o
l:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto q
	case 1:
		goto aa
	default:
		goto Q
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
m:
	X = 0
	b4 = m.G1
	b5 = Fn524(m, l3, l1+l2<<2, b+56, X, b+72, l2, U, b4+112904, X)
	a = m.M
	if b5 < X {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		Y = ap
		goto ab
	}
	b6 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aq {
		goto ac
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	Y = ar
ab:
	if l2 != 0 {
		e = Y
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b8 != 0 {
		e = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 112904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 123923
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+123345, b+32)
	a = m.M
	goto h
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto m
P:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto n
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if Z != 0 {
		e = Z
		goto f
	}
	cc = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aw {
		goto ag
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aw + 1
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	e = ax
	goto f
aa:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Z = H
	goto q
R:
	aB = x + 7301
	goto S
T:
	aC = 1
	goto U
V:
	aD = x + 123923
	goto W
X:
	cm = m.G31
	if k == cm {
		goto r
	}
	cn = m.G30
	if k == cn {
		goto r
	}
	co = m.G5
	if k != co {
		goto ai
	}
r:
	cp = m.G31
	aK = base.B2i32(k == cp)
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if aK != 0 {
		goto ak
	}
	d = 0
al:
	cx = m.G5
	if e != cx {
		h = e
		goto t
	}
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[0])))
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ab, cz)
	a = m.M
	if z == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		n = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	n = z
u:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = m.G43
	if cF == cG {
		goto an
	}
	A = n
	y = 0
	a6 = b + 60
	a7 = -2147483648
ao:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	a9 = Fn399(m, A, a6, a7)
	a = m.M
	if y == a8 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	cH = m.G5
	if a9 != 0 {
		goto ap
	}
	l = 1148
	i = cH
	j = d
a:
	bU = m.G1
	Fn388(m, bU+112885, l, bU+2422)
	a = m.M
	ah = 0
	if j == ah {
		o = ah
		q = i
		goto c
	}
	ai = ah
	aj = i
	P = j
w:
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	ak = c5
	Q = ai
	R = aj
	al = P
aq:
	if 1073741823 < ak {
		o = Q
		q = R
		goto c
	}
	bV = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bV
	if bV != 0 {
		o = Q
		q = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	o = Q
	q = R
	goto c
g:
	if w == 0 {
		l = t
		i = u
		j = v
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		l = t
		i = u
		j = v
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		l = t
		i = u
		j = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = t
	i = u
	j = v
	goto a
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		t = K
		u = L
		v = N
		w = O
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		t = K
		u = L
		v = N
		w = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = K
	u = L
	v = N
	w = O
	goto g
y:
	J = bM
	K = bN
	L = bO
	N = bP
	O = 0
	goto x
ai:
	aI = 0
	aJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aI <= aJ {
		aK = aJ
		goto aj
	}
	bM = k
	bN = 1142
	bO = e
	bP = aI
	goto y
z:
	bL = m.G1
	Fn388(m, bL+112885, bI, bL+2422)
	a = m.M
	ai = 0
	aj = bJ
	P = bK
	goto w
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cq = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[8])))
	if r != 0 {
		goto as
	}
	aT = c
at:
	t = 1143
	u = e
	v = 0
	w = aT
	goto g
au:
	ct = m.G31
	if g == ct {
		goto A
	}
	cu = m.G30
	if g == cu {
		goto A
	}
	cv = m.G5
	if g != cv {
		goto av
	}
A:
	cw = m.G31
	aV = base.B2i32(g == cw)
aw:
	if aV == 0 {
		d = g
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW <= 1073741823 {
		goto ax
	}
	o = g
	q = e
	goto c
as:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
ay:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[9])))
	g = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483647), r)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if g != 0 {
		goto au
	}
	aT = 0
	goto at
av:
	aU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto aw
	}
	bI = 1144
	bJ = e
	bK = g
	goto z
ax:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	ak = aX
	Q = g
	R = e
	al = g
	goto aq
t:
	cL = m.G31
	if c == cL {
		goto D
	}
	cM = m.G30
	if c == cM {
		goto D
	}
	cN = m.G5
	if c != cN {
		goto az
	}
D:
	cO = m.G31
	bh = base.B2i32(c == cO)
aA:
	if bh == 0 {
		goto aB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cP
aC:
	if 1073741823 < ag {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
aD:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, c2, b+56, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if D != 0 {
		goto aE
	}
	l = 1155
	i = h
	j = d
	goto a
am:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto F
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.G5
	cD = m.Env.PyErr_GivenExceptionMatches(m, a0, cB)
	a = m.M
	if cD != 0 {
		goto aF
	}
	l = 1148
	i = cC
	j = d
	goto a
F:
	cE = m.G5
	a1 = Fn410(m, ab)
	a = m.M
	if a1 != 0 {
		n = a1
		goto u
	}
	l = 1148
	i = cE
	j = d
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
an:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a2 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3 + 1
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	A = ac
	y = ad
	a6 = b + 56
	a7 = 1
	goto ao
ap:
	cI = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < be {
		goto H
	}
	cJ = m.G5
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bf
	if bf != 0 {
		goto H
	}
	cK = m.G5
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
H:
	h = a9
	goto t
az:
	bg = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto aA
	}
	l = 1150
	i = h
	j = d
	goto a
b:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bF = m.Env.PyObject_VectorcallMethod(m, c4, b+56, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if bF == 0 {
		goto aJ
	}
	ai = bF
	aj = h
	P = f
	goto w
J:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = bD
	goto b
aB:
	cQ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[10])))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bj == 0 {
		goto aK
	}
	cS = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, h, bi)
	a = m.M
	p = cS
aL:
	if p != 0 {
		goto aM
	}
	l = 1150
	i = h
	j = d
	goto a
aK:
	cT = m.Env.PyObject_GetAttr(m, h, bi)
	a = m.M
	p = cT
	goto aL
aM:
	bk = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[0])))
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[11])))
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ae, cV)
	a = m.M
	if B == 0 {
		goto aN
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		s = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bl + 1
	s = B
K:
	bo = Fn630(m, p, s)
	a = m.M
	if 0 <= bo {
		goto aO
	}
	J = p
	K = 1150
	L = h
	N = d
	O = s
	goto x
L:
	bM = p
	bN = 1150
	bO = h
	bP = d
	goto y
aN:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aP
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bm, cX)
	a = m.M
	if cY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bn = Fn410(m, ae)
	a = m.M
	if bn == 0 {
		goto L
	}
	s = bn
	goto K
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo == 0 {
		ag = af
		goto aC
	}
	if 1073741823 < af {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
aQ:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483647), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if C == 0 {
		l = 1153
		i = h
		j = d
		goto a
	}
	if d == 0 {
		f = C
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		f = C
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx == 0 {
		bD = C
		goto J
	}
	f = C
	goto b
aE:
	if d == 0 {
		f = D
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		f = D
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		f = D
		goto b
	}
	bD = D
	goto J
aJ:
	bI = 1157
	bJ = h
	bK = f
	goto z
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
	Fn2018(m, cl+29100, z, cl+2191)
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
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[16])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[16])))
	ar = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[18])))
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
	Fn2018(m, bP+29100, 157, bP+2191)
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
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, cC, b, c, cD, cE, aK, cF, cG, cH, aL, cI, ai, cJ, O, aM int32
	var aN, cK, cL, cM, aO, aj, ak, al, aP, aQ, g, cN, aR, cO, aS, cP int32
	var cQ, h, P, aT, aU, cR, cS, am, an, aV, aW, aX, aY, I, Q, aZ int32
	var a0, cT, a1, a2, a3, a4, a5, ao, a6, a7, cU, ap, a8, cV, cW, i int32
	var a9, cX, aq, cY, R, ba, bb, cZ, c0, c1, bc, j, c2, bd, c3, be int32
	var c4, c5, d, ar, S, bf, bg, c6, bh, as, c7, bi, c8, c9, k, at int32
	var V, da, bj, db, bk, dc, dd, n, au, bl, bm, de, bn, av, df, bo int32
	var dg, dh, w, aw, di, dj, ax, ay, bp, bq, br, bs, bt, bu, J, x int32
	var dk, dl, y, bv, T, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, W int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, az, X, bO, bP, dm, aA, o, e int32
	var Y, Z, dn, bQ, aB, do, bR, dp, dq, z, dr, ds, aC, aD, bS, bT int32
	var bU, bV, bW, K, A, bX, dt, B, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, U, ca, cb, cc, cd, ce, aE, aF, aG, L, aH, aI int32
	var cf, cg, ch, ci, aa, cj, ck, cl, N, p, q, r, f, s, t, u int32
	var v, cm, cn, ab, ac, ad, ae, af, ag, ah, co, cp, C, D, E, F int32
	var G, H, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, l, du, cA, dv int32
	var cB int32
	aJ = 0
	cC = m.G0
	b = cC - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cD {
	case 0:
		goto O
	case 1:
		goto P
	default:
		cB = aJ
	}
Q:
	m.G0 = b + 32
	return cB
r:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cB = dv
	goto Q
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto r
a:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	cA = m.G1
	Fn2373(m, cA+67988, l, cA+2299)
	a = m.M
	goto c
d:
	if E == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	if G == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	if C == 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if F == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if H == 0 {
		l = D
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cy {
		l = D
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	if cz != 0 {
		l = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = D
	goto a
s:
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		C = ac
		D = ad
		E = ae
		F = af
		G = ag
		H = ah
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		C = ac
		D = ad
		E = ae
		F = af
		G = ag
		H = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	C = ac
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	goto d
b:
	if f == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if p == 0 {
		C = q
		D = r
		E = s
		F = t
		G = u
		H = v
		goto d
	}
	ab = p
	ac = q
	ad = r
	ae = s
	af = t
	ag = u
	ah = v
	goto s
t:
	N = 0
	p = N
	q = N
	r = cl
	f = i
	s = N
	t = N
	u = N
	v = N
	goto b
u:
	cl = 547
	goto t
R:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	if aa == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto c
j:
	cf = 0
	if L == cf {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	ci = 0
	p = aE
	q = ci
	r = aF
	f = aG
	s = aH
	t = aI
	u = cf
	v = ci
	goto b
l:
	dn = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[26])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bR == 0 {
		goto S
	}
	dp = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, aB, bQ)
	a = m.M
	z = dp
T:
	if z != 0 {
		goto U
	}
	aE = o
	aF = 550
	aG = e
	L = Y
	aH = Z
	aI = 0
	goto j
m:
	cN = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[21])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aS == 0 {
		goto V
	}
	cP = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	h = cP
W:
	if h != 0 {
		goto X
	}
	P = 0
	ab = g
	ac = P
	ad = 545
	ae = P
	af = P
	ag = P
	ah = P
	goto s
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP
	if l2 != 0 {
		goto Y
	}
	aE = 0
	aF = 547
	aG = aj
	L = ak
	aH = al
	aI = aP
	goto j
O:
	cE = m.G5
	if l2 == cE {
		goto Z
	}
	aK = 543
	if l2 == 0 {
		l = aK
		goto a
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+78268)
	a = m.M
	l = aK
	goto a
Z:
	aL = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[19])))
	ai = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[20])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ai, cJ)
	a = m.M
	if O == 0 {
		goto aa
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		g = O
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
	g = O
	goto m
aa:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	cK = m.G11
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aN, cL)
	a = m.M
	if cM != 0 {
		goto ab
	}
	l = 545
	goto a
v:
	aO = Fn2376(m, ai)
	a = m.M
	if aO != 0 {
		g = aO
		goto m
	}
	l = 545
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aQ {
		o = l2
		e = aj
		Y = ak
		Z = al
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ + 1
	o = l2
	e = aj
	Y = ak
	Z = al
	goto l
V:
	cQ = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	h = cQ
	goto W
X:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cS = m.G43
	if cR == cS {
		goto ac
	}
	I = 0
	Q = h
	aZ = -2147483647
	a0 = b + 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	a1 = Fn2369(m, Q, a0, aZ)
	a = m.M
	if I == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if a1 != 0 {
		goto ae
	}
	l = 545
	goto a
ac:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
af:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	I = an
	Q = am
	aZ = 2
	a0 = b
	goto ad
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a8 {
		i = ap
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a8 + 1
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	i = cW
ah:
	a9 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[19])))
	aq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	cY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aq, cY)
	a = m.M
	if R == 0 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		j = R
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
	j = R
A:
	c2 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[23])))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if be == 0 {
		goto aj
	}
	c4 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	d = c4
ak:
	ar = 547
	if d != 0 {
		goto al
	}
	S = 0
	p = S
	q = j
	r = ar
	f = i
	s = S
	t = S
	u = S
	v = S
	goto b
ai:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto am
	}
	cZ = m.G11
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bb, c0)
	a = m.M
	if c1 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	bc = Fn2376(m, aq)
	a = m.M
	if bc == 0 {
		goto u
	}
	j = bc
	goto A
aj:
	c5 = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	d = c5
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	c6 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[24])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bi == 0 {
		goto an
	}
	c8 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, as, bh)
	a = m.M
	k = c8
ao:
	at = 0
	if k != 0 {
		goto ap
	}
	V = 0
	p = at
	q = V
	r = 548
	f = i
	s = V
	t = d
	u = V
	v = V
	goto b
an:
	c9 = m.Env.PyObject_GetAttr(m, as, bh)
	a = m.M
	k = c9
	goto ao
ap:
	da = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[25])))
	db = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bk == 0 {
		goto aq
	}
	dc = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	n = dc
ar:
	if n != 0 {
		goto as
	}
	au = 0
	p = at
	q = k
	r = 548
	f = i
	s = au
	t = d
	u = au
	v = au
	goto b
aq:
	dd = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	n = dd
	goto ar
as:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	de = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[26])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	df = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bo == 0 {
		goto at
	}
	dg = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, av, bn)
	a = m.M
	w = dg
au:
	if w != 0 {
		goto av
	}
	aw = 0
	p = at
	q = aw
	r = 548
	f = i
	s = aw
	t = d
	u = aw
	v = n
	goto b
at:
	dh = m.Env.PyObject_GetAttr(m, av, bn)
	a = m.M
	w = dh
	goto au
av:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G43
	if di == dj {
		goto aw
	}
	bt = -2147483646
	bu = b | 4
	J = d
	x = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[27])))
	if y == 0 {
		bG = w
		bH = J
		bI = x
		bJ = n
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bv + 1
az:
	T = m.Env.PyObject_Vectorcall(m, J, bu, bt, y)
	a = m.M
	if x == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if T != 0 {
		goto aA
	}
	W = 0
	bG = W
	bH = W
	bI = W
	bJ = W
ay:
	bK = 0
	p = bK
	q = bG
	r = ar
	f = i
	s = bK
	t = bH
	u = bI
	v = bJ
	goto b
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aB:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aC:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bt = 3
	bu = b
	J = ax
	x = ay
	goto ax
aA:
	bL = Fn2879(m, l0, T, b+28)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if bL == 1 {
		goto aD
	}
	if bL != 0 {
		cl = ar
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	o = dm
	e = i
	Y = aA
	Z = aA
	goto l
aD:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto r
S:
	dq = m.Env.PyObject_GetAttr(m, aB, bQ)
	a = m.M
	z = dq
	goto T
U:
	dr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G43
	if dr == ds {
		goto aE
	}
	bW = b + 4
	K = e
	A = Z
	bX = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	dt = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[27])))
	if B == 0 {
		ca = o
		cb = K
		cc = Y
		cd = A
		ce = z
		goto aG
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bY + 1
aH:
	bZ = m.Env.PyObject_Vectorcall(m, K, bW, bX, B)
	a = m.M
	if A == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto L
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto M
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if bZ != 0 {
		goto R
	}
	U = 0
	ca = U
	cb = U
	cc = U
	cd = U
	ce = U
aG:
	aE = ca
	aF = 546
	aG = cb
	L = cc
	aH = cd
	aI = ce
	goto j
aE:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bS + 1
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT + 1
aJ:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bW = b
	K = aC
	A = aD
	bX = 2
	goto aF
}
func Fn3069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, cg, b, e, ch, ci, am, cj, ck, cl, cm, Y, u, cn, an, Z int32
	var ao, aa, ap, co, i, j, k, aq, cp, ab, cq, A, ar, as, cr, cs int32
	var ct, at, n, cu, au, cv, av, cw, cx, l, aw, ax, ay, cy, az, ac int32
	var cz, aA, cA, cB, o, ad, aB, cC, aC, cD, aD, cE, cF, r, aE, aF int32
	var cG, aG, ae, cH, aH, cI, cJ, v, cK, cL, H, af, aI, aJ, aK, aL int32
	var B, aM, w, aN, cM, s, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, I, J, a1, a2, a3, a4, K, a5, a6, ag, a7, a8, a9 int32
	var ba, bb, C, D, E, F, bc, bd, be, bf, bg, bh, bi, bj, f, p int32
	var c, d, g, h, L, bk, bl, bm, N, bn, bo, bp, bq, br, bs, bt int32
	var O, bu, bv, bw, bx, by, bz, cN, P, x, t, cO, bA, cP, cQ, cR int32
	var cS, cT, ah, bB, ai, bC, cU, bD, aj, bE, cV, cW, ak, bF, G, cX int32
	var cY, cZ, c0, bG, bH, c1, c2, c3, c4, al, q, bI, Q, bJ, bK, bL int32
	var bM, bN, bO, R, bP, bQ, bR, S, bS, bT, bU, T, bV, bW, bX, U int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, c5, y, V, b8, b9, W int32
	var ca, cb, X, cc, cd, c6, ce, c7, cf int32
	z = 0
	cg = m.G0
	b = cg - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ch {
	case 0:
		goto S
	case 1:
		goto T
	default:
		cf = z
	}
U:
	m.G0 = b + 32
	return cf
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cf = c7
	goto U
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto B
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c6 == 0 {
		goto e
	}
	Fn2880(m, 0)
	a = m.M
	ce = m.G1
	Fn2373(m, ce+58352, y, ce+2299)
	a = m.M
	goto e
b:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		goto e
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = b7 + 1
	goto e
C:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto b
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == bm {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	if h == bp {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	if g == bw {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cN = m.G68
	P = 971
	if bz == 0 {
		q = P
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	t = *(*int32)(unsafe.Add(a, uint32(cN)))
	if x == t {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cO)+84))
	if bA&67108864 == 0 {
		goto V
	}
	cP = Fn2973(m, x, t)
	a = m.M
	ak = cP
D:
	if ak == 0 {
		q = P
		goto d
	}
p:
	bF = m.G1
	Fn2373(m, bF+58327, 971, bF+2299)
	a = m.M
	Fn2882(m, l1, b+24, b+20, b+16)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cX = m.G31
	if G == cX {
		goto E
	}
	cY = m.G30
	if G == cY {
		goto E
	}
	cZ = m.G5
	if G != cZ {
		goto W
	}
E:
	c0 = m.G31
	bH = base.B2i32(G == c0)
X:
	if bH != 0 {
		goto Y
	}
	c1 = m.Env.PyThreadState_Get(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2403(m, c1, c2, c3, c4)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	q = 974
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = p
	if Q == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d == 0 {
		y = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		y = q
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		y = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = q
	goto c
F:
	bj = 0
	f = bj
	p = i
	c = j
	d = k
	g = bi
	h = bj
	goto a
G:
	bi = 0
	goto F
H:
	if E == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if D == 0 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if F == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh == 0 {
		b5 = F
		goto C
	}
	goto b
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	if l2 == C {
		f = C
		p = a9
		c = ba
		d = bb
		g = C
		h = C
		goto a
	}
	D = a9
	E = ba
	F = bb
	goto H
S:
	ci = m.G5
	if l2 == ci {
		goto Z
	}
	am = 969
	if l2 == 0 {
		y = am
		goto c
	}
	cj = m.G1
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+78268)
	a = m.M
	y = am
	goto c
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cm
aa:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	if u == 0 {
		goto ab
	}
	cn = m.G5
	if u != cn {
		goto ac
	}
ab:
	an = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if an != 0 {
		Y = an
		goto aa
	}
	Z = 0
	i = Z
	j = Z
	k = Z
ad:
	aq = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	ab = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ab, cq)
	a = m.M
	if A == 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		n = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	n = A
I:
	cu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[23])))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if av == 0 {
		goto af
	}
	cw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, n, au)
	a = m.M
	l = cw
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		goto ah
	}
	aw = 0
	f = n
	p = i
	c = j
	d = k
	g = aw
	h = aw
	goto a
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ap + 1
aj:
	co = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	i = u
	j = aa
	k = co
	goto ad
ae:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ak
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, as, cs)
	a = m.M
	if ct == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	at = Fn2376(m, ab)
	a = m.M
	if at == 0 {
		goto G
	}
	n = at
	goto I
af:
	cx = m.Env.PyObject_GetAttr(m, n, au)
	a = m.M
	l = cx
	goto ag
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto J
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cy = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[24])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aA == 0 {
		goto al
	}
	cA = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, ac, az)
	a = m.M
	o = cA
am:
	ad = 0
	if o != 0 {
		goto an
	}
	aB = 0
	f = aB
	p = i
	c = j
	d = k
	g = aB
	h = ad
	goto a
al:
	cB = m.Env.PyObject_GetAttr(m, ac, az)
	a = m.M
	o = cB
	goto am
an:
	cC = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28])))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aD == 0 {
		goto ao
	}
	cE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, o, aC)
	a = m.M
	r = cE
ap:
	if r != 0 {
		goto aq
	}
	f = o
	p = i
	c = j
	d = k
	g = 0
	h = ad
	goto a
ao:
	cF = m.Env.PyObject_GetAttr(m, o, aC)
	a = m.M
	r = cF
	goto ap
aq:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto K
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	cG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[26])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aH == 0 {
		goto ar
	}
	cI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, ae, aG)
	a = m.M
	v = cI
as:
	if v != 0 {
		goto at
	}
	f = 0
	p = i
	c = j
	d = k
	g = r
	h = ad
	goto a
ar:
	cJ = m.Env.PyObject_GetAttr(m, ae, aG)
	a = m.M
	v = cJ
	goto as
at:
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cL = m.G43
	if cK == cL {
		goto au
	}
	B = l
	aM = b + 8
	w = 0
	aN = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	cM = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == 0 {
		f = v
		p = i
		c = j
		d = k
		g = r
		h = w
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
aw:
	aP = m.Env.PyObject_Vectorcall(m, B, aM, aN, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	if w == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto L
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto M
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto N
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if aP == I {
		f = I
		p = i
		c = j
		d = k
		g = aY
		h = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = Fn2879(m, l0, J, b+28)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto P
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	if a1 == 1 {
		goto ax
	}
	if a1 == 0 {
		goto ay
	}
	bi = a4
	goto F
au:
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto Q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	B = H
	aM = b + 4
	w = af
	aN = 2
	goto av
ay:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a7 {
		goto R
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	if a8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = i
	E = j
	F = k
	goto H
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto B
Y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto w
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == bR {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto x
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == bU {
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = p
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	if U == bY {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if d == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto b
	}
	b5 = d
	goto C
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+84))
	if -1 < cR {
		goto f
	}
	if -1 < bA {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if cS&1073741824 == 0 {
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if cT&64 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if ah == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bB < 1 {
		q = P
		goto d
	}
	ai = ah + 16
	bC = bB
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cU == t {
		goto p
	}
	bD = bC + -1
	if bD == 0 {
		q = P
		goto d
	}
	ai = ai + 4
	bC = bD
	goto aC
f:
	cW = m.Env.PyErr_GivenExceptionMatches(m, x, t)
	a = m.M
	ak = cW
	goto D
aB:
	aj = x
aD:
	if aj == 0 {
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if bE != t {
		aj = bE
		goto aD
	}
	goto p
aE:
	cV = m.G14
	ak = base.B2i32(t == cV)
	goto D
W:
	bG = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bG {
		bH = bG
		goto X
	}
	q = 973
	goto d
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
	dH = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 41865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 123923
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, af+123345, b+48)
	a = m.M
b:
	cx = m.G1
	Fn3437(m, cx+41844, 846, cx+1025)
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
	Fn3437(m, cu+41844, ab, cu+1025)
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
	Fn3437(m, cl+41844, aD, cl+1025)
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
	dG = m.Env.PyErr_Format(m, dF, dD+59554, b+32)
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
	Fn3437(m, bV+41844, bT, bV+1025)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[31])))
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
	cB = Fn3632(m, l3, l1+l2<<2, b+112, b+108, l2, aF, cA+41865)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad + 41865
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad + 123923
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, ad+123345, b+80)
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
	cT = m.Env.PyErr_Format(m, cS, cQ+123429, b)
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
	bk = 30434
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj + bk
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, bj+59554, b+16)
	a = m.M
	ab = bi
	goto c
al:
	bk = 123923
	goto am
af:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	u = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if u == 0 {
		aJ = 0
		at = cX + 30434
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
		at = cZ + 123923
		au = 1
		E = 0
		F = bp
		goto i
	}
	c0 = m.G1
	ao = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ao == 0 {
		at = c0 + 30434
		au = 2
		E = D
		F = bp
		goto i
	}
	c1 = m.G1
	aK = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aK == 0 {
		at = c1 + 30434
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[30])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[32])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[32])))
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
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cm, b, cn, I, ax, ab, ay, co, cp, cq, cr, cs, J, ct, cu int32
	var cv, ac, az, ad, i, cw, ae, o, cx, aA, af, K, cy, cz, cA, aB int32
	var ag, aC, cB, p, f, g, cC, L, aD, cD, cE, cF, cG, aE, cH, aF int32
	var cI, cJ, j, cK, aG, cL, aH, cM, cN, d, aI, aJ, aK, cO, N, cP int32
	var aL, cQ, aM, cR, cS, k, cT, cU, O, cV, aN, cW, aO, cX, cY, l int32
	var aP, cZ, aQ, c0, aR, c1, c2, t, aS, aT, aU, c3, c4, P, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, c5, c6, c7, c8, w, x, y, be, bf, ah, Q, ai, bg, bh, R int32
	var S, bi, bj, q, r, bk, bl, s, n, bm, z, bn, A, bo, c, h int32
	var bp, c9, aj, da, B, bq, br, db, dc, dd, bs, e, de, df, dg, dh int32
	var bt, di, bu, ak, bv, al, am, bw, bx, an, by, dj, C, bz, ao, ap int32
	var bA, dk, bB, aq, u, dl, dm, dn, T, ar, bC, as, bD, do, bE, at int32
	var bF, dp, bG, D, au, dq, U, bH, bI, dr, ds, V, bJ, bK, bL, bM int32
	var bN, bO, av, W, bP, bQ, bR, bS, X, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, E, F, G, b2, b3, Y, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, v, Z, ch, ci, aa, cj, ck, cl, H int32
	var dt int64
	_, _, _, _, _ = cv, cA, cF, c8, ds
	aw = 0
	cm = m.G0
	b = cm - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	cn = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	if l3 == aw {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto C
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 17968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 123923
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, K+123345, b+32)
	a = m.M
b:
	cl = m.G1
	Fn6319(m, cl+17915, 396, cl+2770)
	a = m.M
	H = 0
g:
	m.G0 = b + 112
	return H
D:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto b
E:
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	L = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	if L != 0 {
		goto X
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 66589
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, aD+76954, b)
	a = m.M
	s = 398
c:
	n = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 0
	if n != 0 {
		goto Y
	}
	bm = 0
	c = bm
	h = bm
h:
	bp = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[34])))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[35])))
	da = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aj, da)
	a = m.M
	if B == 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		e = B
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	e = B
F:
	if c == e {
		U = 1
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if -1 < df {
		goto j
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dg&64 == 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if -1 < bt {
		goto G
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if di&64 == 0 {
		goto G
	}
	bu = 1
	if c == e {
		C = bu
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ak == 0 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if 1 <= bv {
		goto ab
	}
	bz = 0
ac:
	U = bz
i:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dr == h {
		goto I
	}
	ds = m.Env.PyException_SetTraceback(m, n, h)
	a = m.M
I:
	V = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = n
	if V == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if U != 0 {
		goto ad
	}
	av = 0
	E = av
	F = av
	G = av
	b2 = s
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = p
	if Y == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if F == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	cg = m.G1
	Fn6319(m, cg+17915, b2, cg+2770)
	a = m.M
	v = 0
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z == 0 {
		H = v
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		H = v
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		H = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = v
	goto g
af:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ah:
	cB = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	f = ag
	g = cB
	goto E
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ae = cw
ai:
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o == 0 {
		goto aj
	}
	cx = m.G5
	if o != cx {
		goto af
	}
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aA != 0 {
		ae = aA
		goto ai
	}
	af = 0
	p = af
	f = af
	g = af
	goto E
C:
	if l2 != 1 {
		goto W
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	goto t
U:
	cq = m.G1
	cr = Fn6475(m, l3, ax, b+96, b+92, l2, I, cq+17968)
	a = m.M
	if cr < 0 {
		goto D
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cs != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J + 17968
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J + 123923
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, J+123345, b+64)
	a = m.M
	goto b
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	co = m.G1
	cp = Fn6475(m, l3, ax, b+96, b+92, l2, I, co+17968)
	a = m.M
	if 0 <= cp {
		goto t
	}
	goto D
a:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		v = bZ
		goto J
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	v = b1
	goto J
u:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
X:
	cG = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[36])))
	cH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aF == 0 {
		goto am
	}
	cI = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, L, aE)
	a = m.M
	j = cI
an:
	if j != 0 {
		goto ao
	}
	s = 398
	goto c
am:
	cJ = m.Env.PyObject_GetAttr(m, L, aE)
	a = m.M
	j = cJ
	goto an
ao:
	cK = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[37])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aH == 0 {
		goto ap
	}
	cM = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, aG)
	a = m.M
	d = cM
aq:
	if d != 0 {
		goto ar
	}
	ah = 0
	Q = j
	ai = 398
as:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	if d == 0 {
		q = ah
		r = ai
		goto v
	}
	R = ah
	S = ai
at:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		q = R
		r = S
		goto v
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		q = R
		r = S
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = R
	r = S
v:
	if q == 0 {
		s = r
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		s = r
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
ap:
	cN = m.Env.PyObject_GetAttr(m, j, aG)
	a = m.M
	d = cN
	goto aq
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto L
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
au:
	cO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if N != 0 {
		goto av
	}
	bb = 0
	bc = cO + 77015
	bd = 399
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
	c5 = m.G1
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, c5+76954, b+16)
	a = m.M
	w = 0
	x = bb
	y = bd
w:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto M
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if x == 0 {
		R = w
		S = y
		goto at
	}
	ah = w
	Q = x
	ai = y
	goto as
av:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[38])))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aM == 0 {
		goto ax
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, N, aL)
	a = m.M
	k = cR
ay:
	if k != 0 {
		goto az
	}
	w = 0
	x = 0
	y = 399
	goto w
ax:
	cS = m.Env.PyObject_GetAttr(m, N, aL)
	a = m.M
	k = cS
	goto ay
az:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	O = *(*int32)(unsafe.Add(a, uint32(cU)+40))
	if O == 0 {
		bb = k
		bc = cT + 66589
		bd = 401
		goto aw
	}
	cV = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[36])))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aO == 0 {
		goto aA
	}
	cX = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, O, aN)
	a = m.M
	l = cX
aB:
	aP = 401
	if l != 0 {
		goto aC
	}
	w = 0
	x = k
	y = aP
	goto w
aA:
	cY = m.Env.PyObject_GetAttr(m, O, aN)
	a = m.M
	l = cY
	goto aB
aC:
	cZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aR == 0 {
		goto aD
	}
	c1 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l, aQ)
	a = m.M
	t = c1
aE:
	if t != 0 {
		goto aF
	}
	w = l
	x = k
	y = aP
	goto w
aD:
	c2 = m.Env.PyObject_GetAttr(m, l, aQ)
	a = m.M
	t = c2
	goto aE
aF:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto N
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	aU = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	P = m.Env.PyObject_VectorcallMethod(m, c4, b+96, int32(-2147483644), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto O
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto P
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto Q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if P == 0 {
		s = 398
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		goto S
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	if a4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if f == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if g == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba == 0 {
		goto u
	}
	goto a
Y:
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bn + 1
aG:
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A == 0 {
		c = z
		h = 0
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		c = z
		h = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	c = z
	h = A
	goto h
Z:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aH
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, br, dc)
	a = m.M
	if dd == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bs = Fn6322(m, aj)
	a = m.M
	if bs != 0 {
		e = bs
		goto F
	}
aI:
	E = c
	F = h
	G = n
	b2 = 403
	goto ae
j:
	dq = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	U = dq
	goto i
G:
	if bt&67108864 == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ao {
		goto aJ
	}
	au = 0
T:
	U = au
	goto i
d:
	bz = C
	goto ac
aa:
	an = c
aK:
	if an == 0 {
		goto aL
	}
	by = *(*int32)(unsafe.Add(a, uint32(an)+128))
	if by != e {
		an = by
		goto aK
	}
	C = bu
	goto d
ab:
	al = ak + 16
	am = bv + -1
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	bx = base.B2i32(bw == e)
	if bw == e {
		C = bx
		goto d
	}
	if am != 0 {
		al = al + 4
		am = am + -1
		goto aM
	}
	C = bx
	goto d
aL:
	dj = m.G14
	C = base.B2i32(e == dj)
	goto d
aJ:
	ap = e + 16
	bA = ao
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c == dk {
		goto aO
	}
	bB = bA + -1
	if bB != 0 {
		ap = ap + 4
		bA = bB
		goto aN
	}
	aq = 0
aP:
	u = *(*int32)(unsafe.Add(a, uint32(e+16+aq<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	if -1 < dm {
		goto e
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dn&64 == 0 {
		goto e
	}
	T = 1
	if c == u {
		D = T
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ar == 0 {
		goto aQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bC < 1 {
		goto e
	}
	as = ar + 16
	bD = bC
aR:
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if do == u {
		D = T
		goto f
	}
	bE = bD + -1
	if bE == 0 {
		goto e
	}
	as = as + 4
	bD = bE
	goto aR
aO:
	au = 1
	goto T
f:
	au = D
	goto T
aS:
	D = 0
	goto f
e:
	bG = aq + 1
	if bG != ao {
		aq = bG
		goto aP
	}
	goto aS
aQ:
	at = c
aT:
	if at == 0 {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bF != u {
		at = bF
		goto aT
	}
	D = T
	goto f
aU:
	dp = m.G14
	if u == dp {
		D = T
		goto f
	}
	goto e
ad:
	W = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bP
	if W == bP {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = p
	if X == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto A
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if g == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, w, x, af, q, r, ag, ah, f, ai, s, y, aj, t, z int32
	var i, ak, al, am, A, B, C, D, E, F, u, j, k, G, l, H int32
	var an, I, J, c, ao, ap, K, L, N, O, d, P, Q, aq, v, ar int32
	var R, as, n, S, T, h, U, V, W, X, Y, Z, e, o, aa, ab int32
	var ac, ad, p int32
	var at, g int64
	_, _ = am, ao
	ae = m.G0
	b = ae - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	if l2 == 0 {
		goto f
	}
	q = m.Env.PyDict_Size(m, l2)
	a = m.M
	if q <= -1 {
		goto a
	}
	if q == 0 {
		goto f
	}
	r = 0
	ag = m.G1
	ah = Fn7084(m, l2, r, b+32, b+44, r, q, ag+18285)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ah < r {
		goto l
	}
	if f != 0 {
		k = f
		goto m
	}
	ai = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[43])))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= y {
		j = s
		goto g
	}
	F = y
	u = s
n:
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
	j = u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = j
m:
	G = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45])))
	if H < 1 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != 52 {
		goto h
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45]))) = J
	c = *(*int32)(unsafe.Add(a, uint32(I+948980+J<<2)+2208))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ao = m.Env.PyObject_Init(m, c, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + 1
q:
	aq = m.G2
	v = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	n = Fn7111(m, aq+4342, ar, d, R, R, as)
	a = m.M
	if n == 0 {
		h = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		e = n
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		Y = d
		Z = n
		goto i
	}
	e = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		p = e
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	if ad != 0 {
		p = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	p = e
e:
	m.G0 = b + 48
	return p
a:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
j:
	E = m.G1
	Fn6832(m, E+18269, 506, E+1506)
	a = m.M
	p = 0
	goto e
l:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	if x < 0 {
		goto r
	}
	aj = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if z < 1073741824 {
		F = z
		u = t
		goto n
	}
	j = t
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 18285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, i+123345, b)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e = Z
	goto b
c:
	U = m.G1
	Fn6832(m, U+18269, 506, U+1506)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		e = 0
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	X = 0
	if W != 0 {
		e = X
		goto b
	}
	Y = h
	Z = X
	goto i
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+152))
	K = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if K != 0 {
		d = K
		goto o
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		h = L
		goto c
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	h = O
	goto c
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, cb, b, c, cc, cd, aq, W, ce, cf, cg, ch, ar, X, ci, as int32
	var cj, ck, e, Y, at, cl, cm, cn, co, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, cp, aI, Z, cq, aJ, cr, cs, f, ct int32
	var cu, cv, cw, aK, aL, aM, aN, aO, cx, aa, s, cy, aP, ab, aQ, ac int32
	var aR, cz, A, B, C, t, aS, aT, cA, cB, D, aU, aV, aW, aX, aY int32
	var aZ, ad, a0, a1, E, F, G, a2, a3, a4, a5, a6, a7, cC, a8, ae int32
	var cD, a9, cE, N, ba, bb, n, o, p, w, cF, cG, cH, af, O, cI int32
	var q, cJ, bc, ag, cK, bd, cL, cM, x, cN, cO, ah, ai, be, bf, bg int32
	var bh, H, bi, aj, bj, I, bk, bl, bm, bn, ak, bo, bp, bq, al, br int32
	var bs, cP, cQ, cR, bt, u, J, bu, bv, K, bw, cS, cT, P, bx, by int32
	var bz, bA, bB, bC, Q, cU, cV, cW, v, g, h, i, j, bD, R, bE int32
	var bF, bG, bH, bI, bJ, cX, d, bK, bL, bM, cY, cZ, y, bN, am, bO int32
	var bP, bQ, an, bR, bS, bT, bU, S, bV, bW, ao, bX, bY, bZ, b0, c0 int32
	var k, l, T, b1, b2, r, L, U, b3, b4, V, b5, b6, b7, b8, c1 int32
	var b9, c2, ca int32
	var ap int64
	_ = cT
	z = 0
	cb = m.G0
	b = cb - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cc {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		ca = z
	}
S:
	m.G0 = b + 32
	return ca
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = c2
	goto S
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto e
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == 0 {
		goto f
	}
	b9 = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, b9+73128, L, b9+1478)
	a = m.M
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	r = l
	L = k
	goto d
g:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		goto f
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = b0 + 1
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	bK = 262
	if d != 0 {
		goto T
	}
	r = 0
	L = bK
	goto d
U:
	cX = m.Env.PyObject_GetAttr(m, ae, a8)
	a = m.M
	d = cX
	goto w
b:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	if R == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		k = g
		l = h
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		k = g
		l = h
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		k = g
		l = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = g
	l = h
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	cU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
x:
	bw = m.Env.PyThreadState_Get(m)
	a = m.M
	if J == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if cS == u {
		goto y
	}
	cT = m.Env.PyException_SetTraceback(m, J, u)
	a = m.M
y:
	P = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	*(*int32)(unsafe.Add(a, uint32(bw)+88)) = J
	if P == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if K == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	v = bt
	g = 260
	h = Q
	i = bu
	j = bv
	goto b
q:
	w = 0
	Fn7923(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn7923(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	cF = m.G70
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn8141(m, l1, cG)
	a = m.M
	if cH != 0 {
		goto W
	}
	v = n
	g = 257
	h = w
	i = o
	j = p
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
c:
	cC = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[49])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a9 == 0 {
		goto U
	}
	cE = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ae, a8)
	a = m.M
	d = cE
	goto w
z:
	if F == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if G == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
A:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if aF == 0 {
		goto c
	}
	cp = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[50])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aJ == 0 {
		goto Y
	}
	cr = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, Z, aI)
	a = m.M
	f = cr
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		r = Y
		L = at
		goto d
	}
	ct = m.G31
	if f == ct {
		goto C
	}
	cu = m.G30
	if f == cu {
		goto C
	}
	cv = m.G5
	if f != cv {
		goto aa
	}
C:
	cw = m.G31
	aM = base.B2i32(f == cw)
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if aM != 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = cx
ac:
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	if s == 0 {
		goto ad
	}
	cy = m.G5
	if s != cy {
		goto ae
	}
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aP != 0 {
		aa = aP
		goto ac
	}
	ab = 0
	A = ab
	B = ab
	C = ab
af:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aS + 1
ag:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+8, int32(-2147483647), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	if D == aW {
		n = A
		o = B
		p = C
		goto q
	}
	aX = Fn8133(m, l0, D, b+28)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aX == 1 {
		goto X
	}
	if aX != 0 {
		n = A
		o = B
		p = C
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = A
	F = B
	G = C
	goto z
R:
	if l2 != 0 {
		goto g
	}
	k = 262
	l = 0
	goto a
Q:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ap
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ap
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if l2 != 0 {
		bt = aC
		u = aD
		J = aE
		bu = az
		bv = aB
		K = aA
		goto x
	}
	v = aC
	g = 259
	h = 0
	i = az
	j = aB
	goto b
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 != 0 {
		E = aw
		F = ax
		G = ay
		goto z
	}
	n = aw
	o = ax
	p = ay
	goto q
O:
	cd = m.G5
	if l2 == cd {
		goto ah
	}
	aq = 254
	W = 0
	if l2 == W {
		k = aq
		l = W
		goto a
	}
	ce = m.G1
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+78268)
	a = m.M
	k = aq
	l = W
	goto a
ah:
	ch = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[52])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if as == 0 {
		goto ai
	}
	cj = m.T0[as].(func(*base.Module, int32, int32) int32)(m, X, ar)
	a = m.M
	e = cj
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Y = 0
	at = 255
	if e == Y {
		r = Y
		L = at
		goto d
	}
	cl = m.G31
	if e == cl {
		goto H
	}
	cm = m.G30
	if e == cm {
		goto H
	}
	cn = m.G5
	if e != cn {
		goto ak
	}
H:
	co = m.G31
	aF = base.B2i32(e == co)
	goto A
ai:
	ck = m.Env.PyObject_GetAttr(m, X, ar)
	a = m.M
	e = ck
	goto aj
ak:
	au = 0
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if au <= av {
		aF = av
		goto A
	}
	k = 255
	l = au
	goto a
Y:
	cs = m.Env.PyObject_GetAttr(m, Z, aI)
	a = m.M
	f = cs
	goto Z
aa:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aK <= aL {
		aM = aL
		goto ab
	}
	k = 255
	l = aK
	goto a
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
al:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
am:
	cz = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	A = s
	B = ac
	C = cz
	goto af
W:
	af = m.G1
	Fn7957(m, af+72938, 257, af+1478)
	a = m.M
	Fn8136(m, l1, b+24, b+20, b+16)
	a = m.M
	O = 259
	cI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[53])))
	q = Fn7947(m, cI)
	a = m.M
	if q == 0 {
		v = n
		g = O
		h = w
		i = o
		j = p
		goto b
	}
	cJ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[49])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bd == 0 {
		goto an
	}
	cL = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ag, bc)
	a = m.M
	x = cL
ao:
	if x != 0 {
		goto ap
	}
	v = n
	g = O
	h = q
	i = o
	j = p
	goto b
an:
	cM = m.Env.PyObject_GetAttr(m, ag, bc)
	a = m.M
	x = cM
	goto ao
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cO = m.G43
	if cN == cO {
		goto aq
	}
	H = q
	bi = b + 12
	aj = 0
	bj = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	I = Fn7949(m, H, bi, bj)
	a = m.M
	Fn7923(m, aj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	ak = 0
	if I == ak {
		v = n
		g = O
		h = ak
		i = o
		j = p
		goto b
	}
	bo = Fn8133(m, l0, I, b+28)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	if bo == 1 {
		goto V
	}
	if bo != 0 {
		v = n
		g = O
		h = ak
		i = o
		j = p
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = n
	u = cR
	J = cP
	bu = o
	bv = p
	K = cQ
	goto x
aq:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
at:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	H = ah
	bi = b + 8
	aj = ai
	bj = 2
	goto ar
T:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
au:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	y = m.Env.PyObject_VectorcallMethod(m, cZ, b+8, int32(-2147483647), bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN < 1073741824 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
u:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	if y == an {
		r = an
		L = bK
		goto d
	}
	bR = Fn8133(m, l0, y, b+28)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	if bR == 1 {
		goto aw
	}
	if bR == 0 {
		goto ax
	}
	k = 262
	l = bU
	goto a
av:
	am = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bP = am
az:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto u
ay:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
	goto az
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bY
	if bY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto g
aw:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
}
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, b3, c, t, b4, b5, ah, b6, b7, b8, ai, b9, K, ca, u, aj int32
	var ak, cb, cc, cd, al, g, ce, cf, L, N, am, an, ao, ap, k, v int32
	var aq, ar, cg, w, as, at, au, av, aw, ax, ay, az, O, aA, aB, aC int32
	var ch, P, ci, x, aD, E, aE, aF, aG, cj, ck, cl, aH, h, cm, cn int32
	var Q, R, aI, aJ, aK, aL, aM, y, l, aN, aO, n, aP, aQ, aR, aS int32
	var co, aT, aU, aV, aW, cp, S, cq, z, aX, aY, cr, cs, ct, aZ, f int32
	var cu, a0, cv, a1, cw, cx, e, F, a2, a3, cy, T, cz, A, a4, a5 int32
	var cA, cB, cC, a6, o, cD, cE, U, V, a7, a8, a9, ba, bb, B, p int32
	var bc, d, bd, be, bf, bg, bh, bi, q, bj, cF, bk, cG, j, bl, cH int32
	var cI, G, bm, bn, bo, bp, bq, br, bs, bt, cJ, cK, W, H, X, bu int32
	var bv, Y, cL, bw, Z, bx, cM, by, cN, aa, cO, C, bz, bA, cP, cQ int32
	var cR, bB, bC, ab, bD, bE, bF, ac, bG, ad, bH, bI, i, cS, cT, ae int32
	var af, bJ, bK, bL, bM, bN, D, r, bO, bP, s, bQ, bR, bS, bT, cU int32
	var bU, bV, bW, bX, bY, cV, I, J, bZ, b0, b, cW, b1, cX, b2 int32
	ag = 0
	b3 = m.G0
	c = b3 - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b4 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		b2 = ag
	}
P:
	m.G0 = c + 16
	return b2
n:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = cX
	goto P
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto n
a:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW == 0 {
		goto c
	}
	b1 = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, b1+34948, b, b1+1478)
	a = m.M
	goto c
e:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G43
	if cm == cn {
		goto Q
	}
	aM = c + 4
	y = h
	l = 0
	aN = -2147483648
R:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = Fn7949(m, y, aM, aN)
	a = m.M
	if l == aO {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if n != 0 {
		goto S
	}
	b = 360
	goto a
T:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto p
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aG, ck)
	a = m.M
	if cl != 0 {
		goto U
	}
	b = 360
	goto a
V:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
q:
	aC = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	P = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[56])))
	ci = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, P, ci)
	a = m.M
	if x == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		h = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	h = x
	goto e
h:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G43
	if ce == cf {
		goto W
	}
	k = 0
	v = g
	aq = c + 4
	ar = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg
	w = Fn7949(m, v, aq, ar)
	a = m.M
	if k == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	aw = 357
	if w == 0 {
		b = aw
		goto a
	}
	ax = Fn8133(m, l0, w, c+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if ax == 1 {
		goto V
	}
	if ax != 0 {
		b = aw
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto q
O:
	if l2 != 0 {
		goto q
	}
	b = 357
	goto a
N:
	b5 = m.G5
	if l2 == b5 {
		goto Y
	}
	ah = 341
	if l2 == 0 {
		b = ah
		goto a
	}
	b6 = m.G1
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+78268)
	a = m.M
	b = ah
	goto a
Y:
	ai = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[55])))
	K = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
	ca = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b9, K, ca)
	a = m.M
	if u == 0 {
		goto Z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		g = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	g = u
	goto h
Z:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto u
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, ak, cc)
	a = m.M
	if cd != 0 {
		goto aa
	}
	b = 357
	goto a
u:
	al = Fn7960(m, K)
	a = m.M
	if al != 0 {
		g = al
		goto h
	}
	b = 357
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
W:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	k = N
	v = L
	aq = c
	ar = 2
	goto X
p:
	aH = Fn7960(m, P)
	a = m.M
	if aH != 0 {
		h = aH
		goto e
	}
	b = 360
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aM = c
	y = Q
	l = R
	aN = 1
	goto R
S:
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aT = m.Env.PyObject_IsInstance(m, co, n)
	a = m.M
	if aT != -1 {
		goto af
	}
	I = n
	J = 360
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		b = J
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = J
	goto a
af:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if aT != 0 {
		goto j
	}
	aW = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[55])))
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[57])))
	cq = *(*int32)(unsafe.Add(a, uint32(S)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, S, cq)
	a = m.M
	if z == 0 {
		goto ah
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		f = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
	f = z
y:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[58])))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if a1 == 0 {
		goto ai
	}
	cw = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, f, a0)
	a = m.M
	e = cw
aj:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto ak
	}
	if 1073741823 < F {
		goto z
	}
	a2 = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	a3 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[55])))
	T = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[59])))
	cz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cy, T, cz)
	a = m.M
	if A == 0 {
		goto al
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		o = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
	o = A
A:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = m.G43
	if cD == cE {
		goto am
	}
	bb = c + 4
	B = e
	p = 0
	bc = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	d = Fn7949(m, B, bb, bc)
	a = m.M
	if p == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	q = 365
	if d == 0 {
		b = q
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	cF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	bk = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	j = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	if j == 0 {
		goto ap
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
aq:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[62])))
	G = m.Env.PyObject_VectorcallMethod(m, cI, c, int32(-2147483646), j)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if G == 0 {
		b = q
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	H = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if W == H {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if X == 0 {
		goto ar
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if bu < 1 {
		goto b
	}
	bv = bu
	Y = X + 16
as:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cL == H {
		goto d
	}
	bw = bv + -1
	if bw == 0 {
		goto b
	}
	bv = bw
	Y = Y + 4
	goto as
at:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		goto c
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = bY + 1
	goto c
b:
	Fn8165(m)
	a = m.M
	b = 371
	goto a
l:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cT = m.G43
	if cS == cT {
		goto au
	}
	bN = c + 4
	D = i
	r = 0
	bO = -2147483648
av:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = Fn7949(m, D, bN, bO)
	a = m.M
	if r == bP {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if s != 0 {
		goto aw
	}
	b = 370
	goto a
H:
	ad = 365
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		b = ad
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		b = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = ad
	goto a
ak:
	ac = 365
	if 1073741823 < F {
		b = ac
		goto a
	}
	bG = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		b = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ac
	goto a
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		b = q
		goto a
	}
	ab = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		bE = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		b = q
		goto a
	}
	bE = bD
ax:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = q
	goto a
ah:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto I
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aY, cs)
	a = m.M
	if ct != 0 {
		goto ay
	}
	b = 365
	goto a
I:
	aZ = Fn7960(m, S)
	a = m.M
	if aZ != 0 {
		f = aZ
		goto y
	}
	b = 365
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ai:
	cx = m.Env.PyObject_GetAttr(m, f, a0)
	a = m.M
	e = cx
	goto aj
al:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto az
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a5, cB)
	a = m.M
	if cC == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a6 = Fn7960(m, T)
	a = m.M
	if a6 == 0 {
		goto H
	}
	o = a6
	goto A
am:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a7 + 1
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 + 1
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bb = c
	B = U
	p = V
	bc = 2
	goto an
d:
	by = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[55])))
	aa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[56])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cN, aa, cO)
	a = m.M
	if C == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		i = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	i = C
	goto l
ar:
	Z = W
aD:
	if Z == 0 {
		goto aE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	if bx != H {
		Z = bx
		goto aD
	}
	goto d
aE:
	cM = m.G14
	if H != cM {
		goto b
	}
	goto d
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto K
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bA, cQ)
	a = m.M
	if cR != 0 {
		goto aF
	}
	b = 370
	goto a
K:
	bB = Fn7960(m, aa)
	a = m.M
	if bB != 0 {
		i = bB
		goto l
	}
	b = 370
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
au:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ + 1
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bK + 1
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bN = c
	D = ae
	r = af
	bO = 1
	goto av
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = m.Env.PyObject_IsInstance(m, cU, s)
	a = m.M
	if bU == -1 {
		I = s
		J = 370
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if bU == 0 {
		goto at
	}
	goto b
	goto b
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
	Fn8947(m, bZ+77387, q, bZ+967)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[63])))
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
	Fn8947(m, aW+77353, 1720, aW+967)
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[64])))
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
	m.Env.PyErr_SetString(m, b6, b4+78268)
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
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[65])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[68])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[69])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[70])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[71])))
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
	Fn8947(m, bZ+77274, q, bZ+967)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[63])))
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
	Fn8947(m, aW+77240, 1736, aW+967)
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[64])))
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
	m.Env.PyErr_SetString(m, b6, b4+78268)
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
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[65])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[72])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[68])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[69])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[70])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[73])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	cR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 57058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30434
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, B+123345, b)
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
	Fn9575(m, bU+56876, 166, bU+1085)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 57058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30434
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, N+123345, b+32)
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
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[76])))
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
	Fn9575(m, bI+56876, u, bI+1085)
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
	b3 = Fn9685(m, l3, ak, b+64, V, b+56, l2, A, b2+57058, V)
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
	bY = Fn9685(m, l3, ak, b+64, S, b+56, l2, A, bX+57058, S)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[77])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[78])))
	ac = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[79])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[80])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[81])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[82])))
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
	Fn11333(m, b2+92338, g, b2+1119)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[83])))
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[90])))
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
	at = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[85])))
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
	m.Env.PyErr_SetString(m, b9, b7+78268)
	a = m.M
	g = an
	goto a
ab:
	ao = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[83])))
	U = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[84])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	aI = Fn11327(m, F+850328, 0, cl, d, cm, cn, co)
	a = m.M
	if aI == 0 {
		g = 222
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aI
	cp = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[89])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[91])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = m.Env.PyDict_SetItem(m, e, cx, cy)
	a = m.M
	if cz < 0 {
		goto h
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[92])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cD = m.Env.PyDict_SetItem(m, e, cB, cC)
	a = m.M
	if cD < 0 {
		goto h
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[93])))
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
	cQ = m.Env.Py_EnterRecursiveCall(m, cP+19374)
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
	m.Env.PyErr_SetString(m, cU, cS+55649)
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
	bS = 30434
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + bS
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bR+59554, b+32)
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
	c2 = m.Env.PyErr_Format(m, c1, cZ+123429, b)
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
	bg = 30434
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + bg
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bf+59554, b+16)
	a = m.M
	x = c
	y = af
	z = be
	goto e
aB:
	bg = 123923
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
	bS = 123923
	goto av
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
	an = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	H = Fn12715(m, b+108, b+112, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	I = Fn12715(m, b+104, b+112, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	J = Fn12715(m, b+100, b+112, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	K = Fn12715(m, b+96, b+112, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122]))) = K
	if K == 0 {
		goto a
	}
	A = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	L = Fn12715(m, b+92, b+112, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126]))) = L
	if L == 0 {
		goto a
	}
	w = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	N = Fn12715(m, b+88, b+112, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130]))) = N
	if N == 0 {
		goto a
	}
	f = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	O = Fn12715(m, b+84, b+112, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	P = Fn12715(m, b+80, b+112, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	Q = Fn12715(m, b+76, b+112, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))) = Q
	if Q == 0 {
		goto a
	}
	r = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	R = Fn12715(m, b+72, b+112, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	S = Fn12715(m, b+68, b+112, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	T = Fn12715(m, b+64, b+112, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[156]))) = T
	if T == 0 {
		goto a
	}
	n = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	U = Fn12715(m, b+60, b+112, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	V = Fn12715(m, b+56, b+112, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167]))) = V
	if V == 0 {
		goto a
	}
	k = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	W = Fn12715(m, b+52, b+112, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171]))) = W
	if W == 0 {
		goto a
	}
	s = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	X = Fn12715(m, b+48, b+112, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	Y = Fn12715(m, b+44, b+112, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96])))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	Z = Fn12715(m, b+40, b+112, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	aa = Fn12715(m, b+36, b+112, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[187]))) = aa
	if aa == 0 {
		goto a
	}
	l = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[193])))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	ab = Fn12715(m, b+32, b+112, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	ac = Fn12715(m, b+28, b+112, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199]))) = ac
	if ac == 0 {
		goto a
	}
	p = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	ad = Fn12715(m, b+24, b+112, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = ad
	if ad == 0 {
		goto a
	}
	B = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	dA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(dA, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	dc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	ae = Fn12715(m, b+20, b+112, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210]))) = ae
	if ae == 0 {
		goto a
	}
	C = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[96])))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	af = Fn12715(m, b+16, b+112, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214]))) = af
	if af == 0 {
		goto a
	}
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	ag = Fn12715(m, b+12, b+112, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230]))) = ag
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
func Fn13061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bS, b, ax, P, ay, ag, az, ah, aA, ai, aB, bT, bU, aj, aC int32
	var ak, aD, al, aE, Q, bV, bW, bX, bY, bZ, aF, aG, am, an, b0, ao int32
	var ap, v, w, b1, b2, b3, b4, aH, d, aI, x, j, aJ, b5, b6, b7 int32
	var b8, aq, b9, ca, cb, cc, c, aK, aL, aM, aN, aO, aP, cd, ar, ce int32
	var E, aQ, aR, cf, cg, ch, aS, l, aT, aU, aV, aW, R, S, y, e int32
	var aX, aY, aZ, ci, cj, T, ck, cl, cm, cn, co, cp, h, a0, a1, U int32
	var a2, a3, cq, F, cr, a4, cs, ct, cu, cv, cw, as, a5, a6, a7, cx int32
	var at, cy, G, a8, a9, cz, cA, cB, ba, n, bb, bc, bd, be, V, z int32
	var k, bf, cC, au, cD, H, bg, bh, cE, cF, cG, bi, o, A, bj, bk int32
	var f, bl, bm, bn, bo, bp, cH, cI, W, cJ, cK, cL, cM, cN, cO, i int32
	var bq, br, bs, X, bt, bu, bv, bw, g, I, J, K, B, C, D, p int32
	var q, r, s, t, bx, Y, L, by, bz, Z, bA, bB, aa, bC, bD, ab int32
	var bE, bF, N, ac, cP, cQ, cR, ad, bG, bH, ae, bI, bJ, af, bK, bL int32
	var bM, O int32
	var cS, cT int64
	var cU, bN, u, av, bO, bP, bQ, bR, cV, cW, cX, cY, cZ, c0 float64
	_, _ = bX, cR
	aw = 0
	bS = m.G0
	b = bS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == aw {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto q
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 5033
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30434
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, Q+123345, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	bM = m.G1
	Fn12988(m, bM+5024, 109, bM+828)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 5033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 30434
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, ac+123345, b+32)
	a = m.M
	goto e
R:
	N = w + 2
	goto d
S:
	N = w + 3
	goto d
T:
	N = l2 + an
	goto d
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
U:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G35
	b6 = m.G1
	if aJ != b5 {
		goto V
	}
	cU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	u = cU
i:
	av = base.F64_copysign(base.F64_sub(u, base.F64_trunc(u)), u)
	bO = float64(0)
	if base.F64_lt(av, bO) != 0 {
		goto W
	}
	bP = bO
X:
	bQ = float64(0)
	if base.F64_ne(av, bQ) != 0 {
		goto Y
	}
	bR = bQ
Z:
	cc = m.Env.PyFloat_FromDouble(m, bR)
	a = m.M
	c = cc
aa:
	aK = 0
	if c != 0 {
		goto ab
	}
	aL = aK
ac:
	aM = 0
	p = aM
	q = d
	r = aM
	s = aL
	t = 110
b:
	Fn12981(m, p)
	a = m.M
	Fn12981(m, r)
	a = m.M
	Fn12981(m, s)
	a = m.M
	bx = m.G1
	Fn12988(m, bx+5024, t, bx+828)
	a = m.M
	Y = q
	L = 0
ad:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		O = L
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		O = L
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		O = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = L
	goto g
u:
	aF = 3
	aG = l2 & aF
	if aG == aF {
		ap = l2
		goto ae
	}
	am = b + 80 + l2<<2
	an = 0
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b0 == 0 {
		goto T
	}
	ao = an + 1
	if aG^ao != 3 {
		am = am + 4
		an = ao
		goto af
	}
	ap = l2 + ao
ae:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 80 + ap<<2
	w = ap
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 == 0 {
		N = w
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b2 != 0 {
		goto ah
	}
	N = w + 1
	goto d
O:
	bY = m.G1
	bZ = Fn13028(m, l3, ay, b+64, b+80, l2, P, bY+5033)
	a = m.M
	if bZ < 0 {
		goto e
	}
	goto u
q:
	if l2 != 3 {
		goto Q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto h
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	bT = m.G1
	bU = Fn13028(m, l3, ay, b+64, b+80, l2, P, bT+5033)
	a = m.M
	if bU < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto u
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto r
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	goto s
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b4 == 0 {
		goto S
	}
	aH = w + 4
	if aH != 3 {
		v = v + 16
		w = aH
		goto ag
	}
	goto h
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aP = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[233])))
	ar = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[234])))
	ce = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ar, ce)
	a = m.M
	if E == 0 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		l = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
	l = E
w:
	aT = 0
	aU = Fn13043(m, c, l)
	a = m.M
	if aT <= aU {
		goto ap
	}
	I = l
	J = aT
	K = 111
j:
	p = I
	q = c
	r = 0
	s = J
	t = K
	goto b
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[235])))
	b8 = m.G36
	if aJ != b8 {
		goto aq
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq&1 != 0 {
		u = float64(0)
		goto i
	}
	if 15 < uint32(aq) {
		goto ar
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = base.F64_convert_i32_s(b9 * (1 - aq&2))
	goto i
aq:
	cb = m.Env.PyNumber_Remainder(m, d, b7)
	a = m.M
	c = cb
	goto aa
ar:
	bN = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bN, float64(-1)) != 0 {
		u = bN
		goto i
	}
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		u = float64(-1)
		goto i
	}
	aL = 0
	goto ac
W:
	bP = float64(1)
	goto X
Y:
	bR = base.F64_add(av, bP)
	goto Z
c:
	p = 0
	q = c
	r = B
	s = C
	t = D
	goto b
x:
	B = 0
	C = aK
	D = 111
	goto c
ao:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto as
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aR, cg)
	a = m.M
	if ch == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aS = Fn13060(m, ar)
	a = m.M
	if aS == 0 {
		goto x
	}
	l = aS
	goto w
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aU == 0 {
		goto at
	}
	R = 0
	S = 112
	y = Fn13031(m, x, j)
	a = m.M
	if y != 0 {
		goto au
	}
	B = 0
	C = R
	D = S
	goto c
a:
	Y = c
	L = g
	goto ad
at:
	cq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[236])))
	cr = m.G5
	if F == cr {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G35
	if a4 != cs {
		goto av
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = *(*float64)(unsafe.Add(a, uint32(F)+8))
	if base.F64_lt(cX, cY) != 0 {
		goto A
	}
B:
	a7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[233])))
	at = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[237])))
	cy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cx, at, cy)
	a = m.M
	if G == 0 {
		goto aw
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		n = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
	n = G
C:
	bb = 0
	bc = Fn13043(m, c, n)
	a = m.M
	if bb <= bc {
		goto ax
	}
	B = n
	C = bb
	D = 115
	goto c
au:
	e = Fn13059(m, y, c)
	a = m.M
	if e == 0 {
		I = y
		J = R
		K = S
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G35
	cj = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[238])))
	if aZ != ci {
		goto ay
	}
	ck = m.G5
	if T == ck {
		goto az
	}
	cV = *(*float64)(unsafe.Add(a, uint32(T)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cl = m.Env.PyFloat_FromDouble(m, base.F64_mul(cV, cW))
	a = m.M
	h = cl
o:
	if h == 0 {
		B = e
		C = R
		D = S
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	U = Fn13030(m, j, h)
	a = m.M
	if U == 0 {
		I = h
		J = R
		K = S
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		g = U
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		g = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = U
	goto a
ay:
	cn = m.G36
	if aZ != cn {
		goto aA
	}
	co = Fn13063(m, e, T)
	a = m.M
	h = co
	goto o
az:
	cm = Fn13062(m, e)
	a = m.M
	h = cm
	goto o
aA:
	cp = m.Env.PyNumber_Multiply(m, e, T)
	a = m.M
	h = cp
	goto o
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		g = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	g = x
	goto a
F:
	a5 = 0
	if a5 <= as {
		goto aB
	}
	B = 0
	C = a5
	D = 113
	goto c
z:
	cv = m.Env.PyObject_RichCompare(m, c, F, int32(0))
	a = m.M
	cw = Fn13039(m, cv)
	a = m.M
	as = cw
	goto F
av:
	ct = m.G36
	if a4 != ct {
		goto z
	}
	if c == F {
		goto B
	}
	cu = Fn13038(m, c, F)
	a = m.M
	as = cu
	goto F
aB:
	if as == 0 {
		goto B
	}
	goto A
G:
	bw = 0
	B = bw
	C = bw
	D = 115
	goto c
aw:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aC
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, a9, cA)
	a = m.M
	if cB == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	ba = Fn13060(m, at)
	a = m.M
	if ba == 0 {
		goto G
	}
	n = ba
	goto C
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if bc == 0 {
		goto aD
	}
	V = 0
	z = 116
	k = Fn13031(m, x, j)
	a = m.M
	if k != 0 {
		goto aE
	}
	I = V
	J = 0
	K = z
	goto j
I:
	p = V
	q = c
	r = k
	s = 0
	t = z
	goto b
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv <= 1073741823 {
		goto aF
	}
	g = j
	goto a
aE:
	bf = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[233])))
	au = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[237])))
	cD = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cC, au, cD)
	a = m.M
	if H == 0 {
		goto aG
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		o = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
	o = H
J:
	A = Fn13031(m, o, c)
	a = m.M
	if A != 0 {
		goto aH
	}
	p = o
	q = c
	r = k
	s = 0
	t = z
	goto b
aG:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aI
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bh, cF)
	a = m.M
	if cG == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bi = Fn13060(m, au)
	a = m.M
	if bi == 0 {
		goto I
	}
	o = bi
	goto J
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	f = Fn13059(m, k, A)
	a = m.M
	if f == 0 {
		p = V
		q = c
		r = k
		s = A
		t = z
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cH = m.G35
	cI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[238])))
	if bp != cH {
		goto aJ
	}
	cJ = m.G5
	if W == cJ {
		goto aK
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(W)+8))
	c0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cK = m.Env.PyFloat_FromDouble(m, base.F64_mul(cZ, c0))
	a = m.M
	i = cK
p:
	if i != 0 {
		goto aL
	}
	bq = 0
	p = f
	q = c
	r = bq
	s = bq
	t = z
	goto b
aJ:
	cM = m.G36
	if bp != cM {
		goto aM
	}
	cN = Fn13063(m, f, W)
	a = m.M
	i = cN
	goto p
aK:
	cL = Fn13062(m, f)
	a = m.M
	i = cL
	goto p
aM:
	cO = m.Env.PyNumber_Multiply(m, f, W)
	a = m.M
	i = cO
	goto p
aL:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	X = Fn13030(m, j, i)
	a = m.M
	if X == 0 {
		I = V
		J = i
		K = z
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		g = X
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		g = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = X
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
	g = j
	goto a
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
	cO = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 89824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 123923
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+123345, b)
	a = m.M
a:
	bR = m.G1
	Fn13203(m, bR+89792, 378, bR+2568)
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
	Fn13203(m, bO+89792, 380, bO+2568)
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
	am = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[240])))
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
	bV = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, T, bU+89824, ak)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 89824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 123923
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, G+123345, b+32)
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
	ar = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[241])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[242])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[243])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[244])))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[245])))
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
	Fn13203(m, br+89792, 381, br+2568)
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
	cF = m.Env.Py_EnterRecursiveCall(m, cE+19374)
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
	m.Env.PyErr_SetString(m, cJ, cH+55649)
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
	co = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[244])))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[246])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[247])))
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
	cW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[249])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 12381
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 30434
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+123345, b)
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
	Fn13657(m, bW+12311, 234, bW+1762)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 12381
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 30434
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+123345, b+80)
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
	Fn13657(m, bG+12311, e, bG+1762)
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
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[253])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[251])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[252])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[250])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[250])))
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
	bZ = Fn13703(m, l3, l1+l2<<2, b+128, b+112, l2, S, bY+12381)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[251])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[255])))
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
	ct = m.Env.PyErr_Format(m, cs, cq+123429, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 30434
	cu = m.G25
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, aS+59554, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8 + 30434
	cD = m.G25
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, a8+59554, b+64)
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
	bf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[254])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	cU = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[258])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, w+123345, b)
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
	Fn13806(m, bO+102234, 170, bO+2798)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30434
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+123345, b+32)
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
	bo = b6 + 76850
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
	Fn13806(m, bx+102234, B, bx+2798)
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
	bY = Fn14062(m, l3, ad, b+64, W, b+96, l2, v, bX+103078, W)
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
	bT = Fn14062(m, l3, ad, b+64, R, b+96, l2, v, bS+103078, R)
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
	Fn13806(m, bl+102234, bj, bl+2798)
	a = m.M
	x = 0
	y = bk
	goto z
h:
	cM = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[259])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[259])))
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
	Fn13806(m, a7+102234, a6, a7+2798)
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
	ce = m.Env.Py_EnterRecursiveCall(m, cd+19374)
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
	bo = cf + 55649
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
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[260])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[261])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[262])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[263])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[259])))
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
func Fn14288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cm, b, aN, aO, au, av, aP, aw, aQ, ax, aR, ay, cn, co, aS int32
	var P, aT, Q, cp, az, cq, R, aU, aA, S, aV, T, aW, U, aX, I int32
	var cr, aY, aZ, cs, ct, cu, V, cv, cw, d, c, W, aB, e, X, cx int32
	var cy, w, a0, cz, a1, a2, a3, a4, cA, a5, cB, cC, cD, a6, cE, cF int32
	var a7, cG, a8, a9, ba, bb, p, bc, bd, cH, cI, aC, aD, be, bf, cJ int32
	var Y, Z, J, aE, aF, f, bg, bh, bi, aa, g, h, cK, ab, bj, bk int32
	var ac, bl, bm, bn, cL, cM, x, K, bo, bp, aG, aH, bq, br, ad, i int32
	var q, ae, bs, y, bt, bu, bv, bw, bx, by, cN, cO, z, L, bz, bA int32
	var aI, aJ, bB, bC, j, af, r, ag, bD, A, bE, bF, bG, bH, cP, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, B, C, D, E, F, bQ, bR, aK, aL int32
	var bS, bT, bU, bV, s, t, u, v, ah, bW, bX, G, H, k, N, ai int32
	var bY, bZ, b0, b1, b2, cQ, aj, aM, ak, al, b3, l, n, o, b4, b5 int32
	var b6, b7, am, b8, b9, an, ca, cb, ao, cc, cd, ce, ap, cR, cS, cT int32
	var aq, cf, cg, ar, ch, ci, as, cj, ck, cl, O int32
	var cU, cV int64
	_, _, _, _ = cr, cu, cD, cT
	at = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aN = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto g
	}
	if au == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 18324
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 30434
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aY = I + 6331
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto U
	}
	aZ = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, I+123345, b)
	a = m.M
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	cl = m.G1
	Fn14214(m, cl+18319, 197, cl+760)
	a = m.M
	O = 0
b:
	m.G0 = b + 128
	return O
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cg
	if cg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 18324
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 30434
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, ap+123345, b+48)
	a = m.M
	goto g
C:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto W
	}
	bT = aB
	bU = 198
X:
	bV = 0
	s = bT
	t = bV
	u = bV
	v = bU
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX
	if bX != 0 {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	G = s
	H = t
	k = u
	N = v
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	b2 = m.G1
	Fn14214(m, b2+18319, N, b2+760)
	a = m.M
	if e != 0 {
		goto Y
	}
	l = G
	n = H
	o = 0
d:
	if l == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		O = o
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		O = o
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd
	if cd != 0 {
		O = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	O = o
	goto b
e:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = cw
	c = V
	W = cv
	goto C
x:
	switch l2 + -2 {
	case 0:
		aA = at
		goto D
	case 1:
		goto Z
	default:
		goto R
	}
y:
	ay = 0
	cn = m.G1
	co = Fn14262(m, l3, l1+l2<<2, b+80, ay, b+104, l2, au, cn+18324, ay)
	a = m.M
	if co < ay {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS != 0 {
		Q = aS
		goto aa
	}
	P = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	Q = P
aa:
	if 1 < uint32(l2) {
		V = Q
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if cp == 0 {
		ce = l2
		goto B
	}
	az = l2 + 1
	if az == 2 {
		V = Q
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+104+az<<2)))
	if cq == 0 {
		ce = az
		goto B
	}
	V = Q
	goto e
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto y
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto z
Q:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto A
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if aA != 0 {
		d = T
		c = aA
		W = S
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = U
	goto e
Z:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	aA = R
	goto D
S:
	aY = I + 7301
	goto T
U:
	aZ = 2
	goto V
E:
	if 1073741823 < aM {
		l = aj
		n = ak
		o = al
		goto d
	}
	b3 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		l = aj
		n = ak
		o = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aj
	n = ak
	o = al
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[266])))
	w = Fn14216(m, cy, b+84, -2147483647, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	if w != 0 {
		goto aj
	}
	aK = X
	aL = 199
F:
	bS = 0
	G = bS
	H = bS
	k = aK
	N = aL
	goto c
aj:
	a0 = 0
	cz = m.Env.PyObject_SetItem(m, W, w, e)
	a = m.M
	if a0 <= cz {
		goto ak
	}
	a1 = 0
	B = a0
	C = w
	D = a1
	E = a1
	F = 199
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		s = B
		t = D
		u = E
		v = F
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		s = B
		t = D
		u = E
		v = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = B
	t = D
	u = E
	v = F
	goto j
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	cA = m.G5
	if d == cA {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5 + 25335
		cB = m.G4
		cC = *(*int32)(unsafe.Add(a, uint32(cB)))
		cD = m.Env.PyErr_Format(m, cC, a5+123566, b+32)
		a = m.M
		bT = a4
		bU = 200
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G9
	cF = m.G1
	if a6 == cE {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[267])))
	cG = m.G28
	if a6 != cG {
		goto am
	}
al:
	a8 = m.Env.PyDict_Size(m, d)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9 <= 1073741823 {
		goto an
	}
	J = d
	aE = a8
	aF = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	if J != 0 {
		f = J
		bg = aE
		bh = aF
		goto I
	}
	aK = 0
	aL = 200
	goto F
I:
	bi = b + 84
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	g = aa
	h = aa
ao:
	cK = Fn14289(m, f, bg, b+120, b+124, b+116, bh)
	a = m.M
	switch cK + 1 {
	case 0:
		B = g
		C = f
		D = h
		E = aa
		F = 200
		goto q
	case 1:
		goto ap
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if g == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G43
	if cL == cM {
		goto ar
	}
	ad = -2147483646
	i = 0
	q = c
	ae = bi
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bs = 0
	y = Fn14216(m, q, ae, ad, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	if i == bs {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bx = 201
	if y == 0 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
as:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G43
	if cN == cO {
		goto at
	}
	j = 0
	af = -2147483646
	r = c
	ag = bi
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bD = 0
	A = Fn14216(m, r, ag, af, bD)
	a = m.M
	if j == bD {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if A == 0 {
		goto K
	}
	cP = m.Env.PyDict_SetItem(m, e, A, y)
	a = m.M
	if 0 <= cP {
		goto au
	}
	B = ab
	C = f
	D = ac
	E = A
	F = bx
	goto q
M:
	f = p
	bg = 0
	bh = bb
	goto I
am:
	if a7 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bb = 0
	p = m.Env.PyObject_VectorcallMethod(m, a7, b+80, int32(-2147483647), bb)
	a = m.M
	if p != 0 {
		goto aw
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	aK = bc
	aL = 200
	goto F
an:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + ba
	J = d
	aE = a8
	aF = ba
	goto H
f:
	J = Y
	aE = Z
	aF = 0
	goto H
av:
	cJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	Y = cJ
	Z = 0
	goto f
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = m.G21
	if bd == cH {
		goto M
	}
	cI = m.G20
	if bd == cI {
		goto M
	}
	aC = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aD = 0
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		Y = aC
		Z = aD
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		Y = aC
		Z = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Y = aC
	Z = aD
	goto f
K:
	B = ab
	C = f
	D = ac
	E = 0
	F = bx
	goto q
ap:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 1073741823 {
		goto ax
	}
	l = g
	n = h
	o = e
	goto d
ar:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
az:
	aG = 3
	aH = b + 80
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		ad = aG
		i = x
		q = K
		ae = aH
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		ad = aG
		i = x
		q = K
		ae = aH
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = aG
	i = x
	q = K
	ae = aH
	goto t
at:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
aA:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bA + 1
aB:
	aI = 3
	aJ = b + 80
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		j = z
		af = aI
		r = L
		ag = aJ
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		j = z
		af = aI
		r = L
		ag = aJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = z
	af = aI
	r = L
	ag = aJ
	goto v
au:
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = ab
	h = ac
	goto ao
ax:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	aj = g
	aM = bP
	ak = h
	al = e
	goto E
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = G
	aM = cQ
	ak = H
	al = 0
	goto E
}

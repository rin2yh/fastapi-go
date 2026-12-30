//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p75"
	"unsafe"
)

func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, aO, dc, U, aP, ar, aQ, as, aR, dd, aS, de, at, aT, au int32
	var aU, V, df, dg, dh, di, aV, dj, aW, av, aw, aX, dk, aY, aZ, ax int32
	var B, C, dl, dm, dn, do, a0, ay, l, az, dp, a1, dq, a2, dr, ds int32
	var k, a3, dt, a4, a5, t, du, a6, a7, dv, dw, a8, c, dx, a9, ba int32
	var u, bb, bc, bd, W, dy, be, v, dz, X, aA, bf, bg, bh, bi, D int32
	var L, bj, bk, aB, N, bl, bm, bn, bo, bp, bq, br, bs, bt, Y, dA int32
	var aC, w, dB, bu, aD, bv, aE, bw, dC, x, f, g, dD, bx, dE, by int32
	var dF, dG, bz, E, dH, bA, dI, bB, dJ, dK, d, O, bC, dL, dM, bD int32
	var bE, bF, Z, dN, bG, dO, aF, aa, ab, ac, bH, ad, r, P, h, n int32
	var dP, dQ, bI, dR, aG, bJ, aH, bK, bL, aI, aJ, bM, aK, bN, dS, dT int32
	var dU, bO, aL, bP, bQ, bR, bS, bT, bU, bV, bW, bX, dV, bY, dW, bZ int32
	var dX, dY, dZ, b0, d0, d1, d2, d3, F, b1, b2, b3, b4, i, ae, b5 int32
	var b6, b7, d4, d5, af, b8, b9, ca, cb, d6, d7, aM, cc, cd, Q, ce int32
	var cf, e, y, ag, cg, ch, ci, G, H, o, I, d8, cj, d9, ea, eb int32
	var ck, ec, ed, ee, ef, j, cl, cm, cn, co, eg, eh, ei, ej, ek, aN int32
	var cp, cq, el, ah, z, cr, ai, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, aj, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var p, q, ak, cQ, cR, R, s, al, cS, cT, cU, cV, cW, A, cX, cY int32
	var cZ, J, K, c0, c1, am, c2, c3, an, c4, c5, S, ao, em, en, eo int32
	var ap, c6, c7, aq, c8, c9, da, T int32
	var ep int64
	_, _ = dh, eo
	db = m.G0
	b = db - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aO = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	ep = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	if l3 == 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto H
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto I
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 43328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 27185
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, V+122245, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	da = m.G1
	Fn750(m, da+43276, 176, da+3987)
	a = m.M
	T = 0
h:
	m.G0 = b + 96
	return T
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 43328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ao+122245, b+32)
	a = m.M
	goto f
ak:
	S = B + 2
	goto c
al:
	S = B + 3
	goto c
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	dp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[2])))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a2 == az {
		goto am
	}
	dr = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	k = dr
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto ao
	}
	a3 = 0
	R = a3
	s = a3
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	cW = m.G1
	Fn750(m, cW+43276, 177, cW+3987)
	a = m.M
	J = R
	K = 0
J:
	if J == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		T = K
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		T = K
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		T = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = K
	goto h
K:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto ap
	}
	av = l2
	aw = b + 64 + l2<<2
	aX = aW
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dk == 0 {
		S = av
		goto c
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto aq
	}
	ax = aY
ap:
	if uint32(l2+1) < 3 {
		goto i
	}
	B = ax
	C = b + 64 + ax<<2
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if dl == 0 {
		S = B
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dm != 0 {
		goto as
	}
	S = B + 1
	goto c
ah:
	di = m.G1
	aV = 0
	dj = Fn799(m, l3, aP, b+72, b+64, l2, U, di+43328, aV)
	a = m.M
	if dj < aV {
		goto f
	}
	goto K
H:
	if l2 != 2 {
		goto aj
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto i
I:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	dd = m.G1
	aS = 0
	de = Fn799(m, l3, aP, b+72, b+64, l2, U, dd+43328, aS)
	a = m.M
	if de < aS {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto K
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto I
as:
	dn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dn == 0 {
		goto ak
	}
	do = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if do == 0 {
		goto al
	}
	a0 = B + 4
	if a0 != 2 {
		B = a0
		C = C + 16
		goto ar
	}
	goto i
am:
	ds = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	k = ds
	goto an
a:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		J = A
		K = cX
		goto J
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	J = A
	K = cZ
	goto J
ao:
	dt = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[3])))
	t = m.Env.X_PyType_Lookup(m, a4, a5)
	a = m.M
	if t == 0 {
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(du)+136))
	if a6 != 0 {
		goto ay
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		c = t
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a7 + 1
	c = t
L:
	dx = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[4])))
	u = m.Env.X_PyType_Lookup(m, a9, ba)
	a = m.M
	if u == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+136))
	if bc != 0 {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	be = bb
	v = u
aC:
	dz = m.G27
	if be == dz {
		goto aD
	}
	D = 0
	L = v
	bj = b + 76
	bk = -2147483648
aE:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	N = Fn742(m, L, bj, bk, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if D == aB {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	if N == bp {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto O
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aC = dA
aF:
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	if w == 0 {
		goto aG
	}
	dB = m.G5
	if w != dB {
		goto aH
	}
aG:
	bu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bu != 0 {
		aC = bu
		goto aF
	}
	aD = 0
	x = aD
	f = aD
	g = aD
aI:
	dD = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[5])))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if by == 0 {
		goto aJ
	}
	dF = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l, bx, ay)
	a = m.M
	bz = dF
aK:
	E = 0
	if E <= bz {
		goto aL
	}
	e = E
	y = 178
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ci = m.G1
	Fn750(m, ci+43276, y, ci+3987)
	a = m.M
	Fn805(m, Y, b+88, b+92, b+84)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	I = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if I == 0 {
		z = o
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if cj != 0 {
		goto aM
	}
	d9 = m.Env.PyObject_Call(m, c, I, int32(0))
	a = m.M
	j = d9
P:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto R
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if j == 0 {
		z = o
		goto s
	}
	eg = m.G22
	if j == eg {
		goto S
	}
	eh = m.G21
	if j == eh {
		goto S
	}
	ei = m.G5
	if j != ei {
		goto aN
	}
S:
	ej = m.G22
	aN = base.B2i32(j == ej)
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if aN < 0 {
		z = o
		goto s
	}
	if aN != 0 {
		goto aP
	}
	el = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, el, G, H, o)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	z = ah
s:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = x
	if ai == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		p = e
		q = z
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		p = e
		q = z
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		p = e
		q = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
	q = z
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak == 0 {
		R = p
		s = q
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		R = p
		s = q
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		R = p
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	R = p
	s = q
	goto j
U:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	A = cO
	goto a
V:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		e = E
		y = O
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		e = E
		y = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = E
	y = O
	goto b
e:
	p = 0
	q = Q
	goto d
ay:
	a8 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, t, k, a4)
	a = m.M
	if a8 != 0 {
		c = a8
		goto L
	}
	Q = 0
	goto e
ax:
	dv = m.G4
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetObject(m, dw, a5)
	a = m.M
	Q = 0
	goto e
q:
	aM = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		Q = aM
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		Q = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = aM
	goto e
az:
	d6 = m.G4
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetObject(m, d7, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aA:
	W = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, u, k, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	if W == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = dy
	v = W
	goto aC
aD:
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto W
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	D = aA
	L = X
	bj = b + 72
	bk = 1
	goto aE
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bw + 1
aT:
	dC = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	f = dC
	g = aE
	goto aI
aJ:
	dG = m.Env.PyObject_SetAttr(m, l, bx, ay)
	a = m.M
	bz = dG
	goto aK
aL:
	dH = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[6])))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bB == 0 {
		goto aU
	}
	dJ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	d = dJ
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	O = 179
	if d == 0 {
		e = E
		y = O
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = m.G28
	if bC == dL {
		goto aW
	}
	dM = m.G29
	if bC != dM {
		goto aX
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aY
	}
	ad = 0
	r = d
	P = 0
v:
	h = 0
	n = ad
w:
	if P != 0 {
		goto aZ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = m.G28
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dP != dQ {
		goto a0
	}
	if bI <= n {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(dR+n<<2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bJ < 1073741824 {
		bL = bJ
		aI = aG
		goto Y
	}
	aJ = aG
Z:
	i = aJ
	ae = n + 1
a1:
	if h == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	af = m.Env.PyObject_VectorcallMethod(m, d5, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if af != 0 {
		goto a3
	}
	e = i
	y = 180
	goto b
aU:
	dK = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	d = dK
	goto aV
ab:
	if 1073741823 < aF {
		ad = aa
		r = ab
		P = ac
		goto v
	}
	bH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		ad = aa
		r = ab
		P = ac
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = aa
	r = ab
	P = ac
	goto v
aX:
	Z = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if Z == 0 {
		goto V
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	if bG == 0 {
		goto V
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dO
	aa = -1
	ab = Z
	ac = bG
	goto ab
aY:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	bF = 0
	aF = bE
	aa = bF
	ab = d
	ac = bF
	goto ab
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bP {
		goto ac
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bQ
	if bQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	if g == bR {
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	dV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[8])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+64))
	if bZ != 0 {
		goto a4
	}
	dX = m.Env.PyObject_Call(m, c, bY, int32(0))
	a = m.M
	F = dX
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if F != 0 {
		goto a5
	}
	p = h
	q = 0
	goto d
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto y
aZ:
	bM = m.T0[P].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bM != 0 {
		i = bM
		ae = n
		goto a1
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == aK {
		goto y
	}
	dS = m.G18
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn809(m, bN, dT)
	a = m.M
	if dU == 0 {
		e = h
		y = O
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bL + 1
	aJ = aI
	goto Z
a0:
	if bI <= n {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+16+n<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		aJ = aH
		goto Z
	}
	bL = bK
	aI = aH
	goto Y
a4:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+12537)
	a = m.M
	if dZ != 0 {
		goto af
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, bY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		F = b0
		goto ad
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto af
	}
	d1 = m.G1
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+50997)
	a = m.M
af:
	F = 0
	goto ad
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		A = h
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		A = h
		goto a
	}
	cO = h
	cP = F
	goto U
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		h = i
		n = ae
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		h = i
		n = ae
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = i
	n = ae
	goto w
aP:
	if G == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	if H == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if o == cD {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = x
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	if aj == cH {
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if f == 0 {
		A = e
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		A = e
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		A = e
		goto a
	}
	cO = e
	cP = f
	goto U
aM:
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+12537)
	a = m.M
	if eb != 0 {
		goto ag
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, c, I, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		j = ck
		goto P
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		goto ag
	}
	ed = m.G1
	ee = m.G16
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+50997)
	a = m.M
ag:
	j = 0
	goto P
aN:
	ek = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aN = ek
	goto aO
}
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn2133(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ep, b, bn, eq, az, bo, aX, bp, aY, bq, er, es, aZ, br, a0, bs int32
	var aA, et, eu, ev, ew, ex, bt, a1, a2, bu, ey, bv, bw, a3, S, T int32
	var ez, eA, eB, eC, bx, a4, d, by, bz, eD, bA, eE, bB, eF, eG, c int32
	var aB, eH, eI, eJ, eK, bC, bD, bE, eL, eM, eN, eO, bF, bG, h, bH int32
	var eP, bI, eQ, eR, eS, bJ, eT, eU, bK, eV, bL, bM, bN, bO, G, bP int32
	var bQ, bR, eW, eX, a5, a6, bS, bT, eY, aC, aD, a7, Z, a8, bU, v int32
	var bV, bW, aE, f, a9, ba, i, j, eZ, w, bX, bY, bZ, o, b0, b1 int32
	var e0, b2, b3, e1, bb, e2, aa, b4, b5, e3, e4, e5, b6, p, e6, b7 int32
	var e7, b8, e8, e9, q, b9, ca, cb, fa, fb, aF, bc, cc, cd, ce, cf int32
	var ab, cg, ch, ci, fc, aG, cj, ck, cl, cm, H, cn, co, cp, aH, cq int32
	var cr, fd, cs, fe, ct, cu, cv, cw, ff, fg, cx, g, cy, cz, cA, fh int32
	var fi, fj, fk, cB, cC, cD, I, cE, cF, cG, fl, bd, aI, cH, e, fm int32
	var fn, fo, fp, cI, cJ, cK, cL, fq, fr, fs, be, bf, ft, fu, r, fv int32
	var fw, x, fx, cM, fy, cN, fz, fA, U, cO, cP, fB, fC, V, ac, cQ int32
	var cR, bg, bh, cS, cT, J, ad, aJ, aK, cU, cV, cW, cX, cY, ae, af int32
	var ag, ah, ai, aj, ak, al, cZ, c0, c1, c2, c3, c4, c5, fD, bi, fE int32
	var am, c6, c7, fF, fG, fH, c8, s, fI, c9, fJ, da, fK, fL, t, db int32
	var dc, dd, fM, fN, aL, bj, de, df, dg, dh, di, dj, dk, W, fO, K int32
	var dl, fP, aM, dm, dn, do, dp, dq, dr, ds, dt, an, du, fQ, bk, fR int32
	var ao, dv, dw, fS, fT, fU, dx, u, fV, dy, fW, dz, fX, fY, k, dA int32
	var dB, dC, dD, aN, dE, dF, fZ, f0, aO, bl, dG, dH, dI, dJ, ap, X int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, f1, dT, aq, dU, y, z, A int32
	var aP, B, C, D, l, E, n, L, F, aQ, dV, dW, aR, dX, dY, dZ int32
	var d0, d1, d2, d3, bm, ar, as, at, au, av, aw, d4, d5, N, O, Y int32
	var P, Q, R, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aS, eg, eh int32
	var aT, ei, ej, ax, aU, f2, f3, f4, aV, ek, el, aW, em, en, eo, ay int32
	var f5 int64
	_, _, _ = ev, eS, f4
	ep = m.G0
	b = ep - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bn = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	f5 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f5
	if l3 == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto e
	}
	if az == 0 {
		goto F
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto G
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 56033
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 27185
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aA+122245, b+16)
	a = m.M
f:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
k:
	eo = m.G1
	Fn3766(m, eo+55992, 203, eo+3044)
	a = m.M
	ay = 0
g:
	m.G0 = b + 112
	return ay
e:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ek {
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = el
	if el != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 56033
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 27185
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aU+122245, b+48)
	a = m.M
	goto e
ay:
	ax = S + 2
	goto c
az:
	ax = S + 3
	goto c
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aA:
	eD = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[11])))
	eE = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bB == 0 {
		goto aB
	}
	eF = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, a4, bA)
	a = m.M
	c = eF
aC:
	aB = 0
	if c != 0 {
		goto aD
	}
	y = 0
	z = aB
	A = 214
a:
	aP = 0
	B = y
	C = aP
	D = d
	l = aP
	E = z
	n = aP
	L = A
	F = aP
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	d3 = m.G1
	Fn3766(m, d3+55992, L, d3+3044)
	a = m.M
	bm = 0
	if c == bm {
		N = B
		O = C
		Y = D
		P = bm
		Q = E
		R = F
		goto p
	}
	ar = B
	as = C
	at = D
	au = bm
	av = E
	aw = F
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		N = ar
		O = as
		Y = at
		P = au
		Q = av
		R = aw
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	if d5 != 0 {
		N = ar
		O = as
		Y = at
		P = au
		Q = av
		R = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = ar
	O = as
	Y = at
	P = au
	Q = av
	R = aw
p:
	if Q == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if N == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if R == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ec {
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ed
	if ed != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	ee = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ee {
		goto I
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ef
	if ef != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eg {
		goto u
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eh
	if eh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		ay = P
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ei {
		ay = P
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ej
	if ej != 0 {
		ay = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ay = P
	goto g
J:
	bt = (2 - l2) & 3
	if bt == 0 {
		a3 = l2
		goto aE
	}
	a1 = l2
	a2 = b + 80 + l2<<2
	bu = bt
aF:
	ey = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ey == 0 {
		ax = a1
		goto c
	}
	bv = a1 + 1
	bw = bu + -1
	if bw != 0 {
		a1 = bv
		a2 = a2 + 4
		bu = bw
		goto aF
	}
	a3 = bv
aE:
	if uint32(l2+1) < 3 {
		goto h
	}
	S = a3
	T = b + 80 + a3<<2
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(T)))
	if ez == 0 {
		ax = S
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if eA != 0 {
		goto aH
	}
	ax = S + 1
	goto c
av:
	ew = m.G1
	ex = Fn3849(m, l3, bo, b+88, b+80, l2, az, ew+56033)
	a = m.M
	if ex < 0 {
		goto e
	}
	goto J
F:
	if l2 != 2 {
		goto ax
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = br + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bs + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	goto h
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bq + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	er = m.G1
	es = Fn3849(m, l3, bo, b+88, b+80, l2, az, er+56033)
	a = m.M
	if es < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto G
aH:
	eB = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if eB == 0 {
		goto ay
	}
	eC = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if eC == 0 {
		goto az
	}
	bx = S + 4
	if bx != 2 {
		S = bx
		T = T + 16
		goto aG
	}
	goto h
aB:
	eG = m.Env.PyObject_GetAttr(m, a4, bA)
	a = m.M
	c = eG
	goto aC
aD:
	eH = m.G22
	if c == eH {
		goto K
	}
	eI = m.G21
	if c == eI {
		goto K
	}
	eJ = m.G5
	if c != eJ {
		goto aM
	}
K:
	eK = m.G22
	bE = base.B2i32(c == eK)
aN:
	if bE != 0 {
		goto aO
	}
	eL = m.G22
	if d == eL {
		goto L
	}
	eM = m.G21
	if d == eM {
		goto L
	}
	eN = m.G5
	if d != eN {
		goto aP
	}
L:
	eO = m.G22
	c3 = base.B2i32(d == eO)
aQ:
	if c3 == 0 {
		goto aR
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[12])))
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[13])))
	fE = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bi, fE)
	a = m.M
	if am == c4 {
		goto aS
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		s = am
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c6 + 1
	s = am
M:
	fI = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[14])))
	fJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if da == 0 {
		goto aT
	}
	fK = m.T0[da].(func(*base.Module, int32, int32) int32)(m, s, c9)
	a = m.M
	t = fK
aU:
	db = 218
	if t != 0 {
		goto aV
	}
	dB = s
	dC = 0
	dD = db
aW:
	aN = 0
	B = aN
	C = aN
	D = d
	l = dB
	E = dC
	n = aN
	L = dD
	F = aN
	goto b
N:
	y = c1
	z = 0
	A = c2
	goto a
aM:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bC <= bD {
		bE = bD
		goto aN
	}
	c1 = bC
	c2 = 216
	goto N
aO:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto aX
	}
	y = 0
	z = aB
	A = 220
	goto a
aP:
	bF = 0
	bG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bF <= bG {
		c3 = bG
		goto aQ
	}
	c1 = bF
	c2 = 218
	goto N
aX:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	eP = m.G5
	if c != eP {
		goto aY
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 19817
	eQ = m.G4
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, bI+122409, b)
	a = m.M
	bQ = bH
aZ:
	y = bQ
	z = h
	A = 221
	goto a
O:
	bW = b + 92
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	f = aE
	a9 = aE
	ba = aE
P:
	i = a9
	j = ba
a0:
	eZ = Fn3871(m, v, bV, b+100, b+108, b+104, bU)
	a = m.M
	switch eZ + 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == bZ {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e0 = m.G5
	if o == e0 {
		i = o
		j = w
		goto a0
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[12])))
	bb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[15])))
	e2 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e1, bb, e2)
	a = m.M
	if aa == b2 {
		goto a3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		p = aa
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4 + 1
	p = aa
Q:
	e6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[16])))
	e7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b8 == 0 {
		goto a4
	}
	e8 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, p, b7)
	a = m.M
	q = e8
a5:
	b9 = 222
	if q == 0 {
		ah = p
		ai = b9
		aj = o
		ak = w
		al = f
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	fa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fb = m.G27
	if fa == fb {
		goto a6
	}
	ab = q
	cg = 0
	ch = -2147483647
	ci = bW
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	fc = Fn3765(m, ab, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fc
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H != 0 {
		goto a8
	}
	ah = 0
	ai = b9
	aj = o
	ak = w
	al = f
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto T
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	B = ak
	C = aj
	D = d
	l = 0
	E = h
	n = ah
	L = ai
	F = al
	goto b
U:
	bU = bO
	v = G
	bV = 0
	goto O
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	if Z != 0 {
		bU = a7
		v = Z
		bV = a8
		goto O
	}
	y = 0
	z = h
	A = 221
	goto a
j:
	a7 = 0
	Z = aC
	a8 = aD
	goto y
a9:
	eY = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aC = eY
	aD = 0
	goto j
ba:
	bR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eW = m.G29
	if bR == eW {
		goto U
	}
	eX = m.G28
	if bR == eX {
		goto U
	}
	a5 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	a6 = 0
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		aC = a5
		aD = a6
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		aC = a5
		aD = a6
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aC = a5
	aD = a6
	goto j
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G9
	eU = m.G1
	if bJ == eT {
		goto bb
	}
	bK = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[17])))
	eV = m.G33
	if bJ != eV {
		goto bc
	}
bb:
	bL = m.Env.PyDict_Size(m, c)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM <= 1073741823 {
		goto bd
	}
	a7 = 1
	Z = c
	a8 = bL
	goto y
bc:
	if bK == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bO = 0
	G = m.Env.PyObject_VectorcallMethod(m, bK, b+88, int32(-2147483647), bO)
	a = m.M
	if G != 0 {
		goto ba
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	bQ = bP
	goto aZ
bd:
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + bN
	a7 = bN
	Z = c
	a8 = bL
	goto y
V:
	ah = 0
	ai = 222
	aj = o
	ak = w
	al = f
	goto i
d:
	B = j
	C = i
	D = ae
	l = af
	E = h
	n = 0
	L = ag
	F = f
	goto b
W:
	if cK == 0 {
		goto X
	}
	cL = 0
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[18])))
	fs = m.Env.PyDict_SetItem(m, h, fr, e)
	a = m.M
	if cL <= fs {
		goto X
	}
	ae = e
	af = cL
	ag = 226
	goto d
a1:
	ah = 0
	ai = 221
	aj = i
	ak = j
	al = f
	goto i
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
be:
	cw = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cx = 0
	g = m.Env.PyObject_VectorcallMethod(m, fg, b+88, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cA = 224
	if g == 0 {
		ae = d
		af = cx
		ag = cA
		goto d
	}
	fh = m.G22
	if g == fh {
		goto aa
	}
	fi = m.G21
	if g == fi {
		goto aa
	}
	fj = m.G5
	if g != fj {
		goto bf
	}
aa:
	fk = m.G22
	cD = base.B2i32(g == fk)
bg:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if cD != 0 {
		goto bh
	}
	if 1073741823 < I {
		goto ab
	}
	cE = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if cF <= 1073741823 {
		goto bi
	}
	e = d
z:
	fm = m.G22
	if e == fm {
		goto ac
	}
	fn = m.G21
	if e == fn {
		goto ac
	}
	fo = m.G5
	if e != fo {
		goto bj
	}
ac:
	fp = m.G22
	cK = base.B2i32(e == fp)
	goto W
bk:
	ah = cs
	ai = 223
	aj = o
	ak = w
	al = H
	goto i
a3:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bl
	}
	e3 = m.G13
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b5, e4)
	a = m.M
	if e5 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	b6 = Fn3769(m, bb)
	a = m.M
	if b6 == 0 {
		goto V
	}
	p = b6
	goto Q
a4:
	e9 = m.Env.PyObject_GetAttr(m, p, b7)
	a = m.M
	q = e9
	goto a5
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cc + 1
bm:
	cd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cd {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cd + 1
bn:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto ad
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	ab = bc
	cg = aF
	ch = 2
	ci = b + 88
	goto a7
a8:
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cn {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cn + 1
bo:
	if f == 0 {
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fd = m.G5
	if aH == fd {
		f = H
		a9 = o
		ba = w
		goto P
	}
	cs = 0
	fe = m.Env.PyDict_SetItem(m, h, H, o)
	a = m.M
	if cs <= fe {
		f = H
		a9 = o
		ba = w
		goto P
	}
	goto bk
bf:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cC < cB {
		ae = d
		af = cB
		ag = cA
		goto d
	}
	cD = cC
	goto bg
af:
	if 1073741823 < bd {
		e = aI
		goto z
	}
	cH = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		e = aI
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aI
	goto z
bh:
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	if I == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = fl
	aI = g
	goto af
bi:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	bd = cG
	aI = d
	goto af
bj:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cI <= cJ {
		cK = cJ
		goto W
	}
	ae = e
	af = cI
	ag = 225
	goto d
X:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bf = 228
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[19])))
	r = Fn3760(m, fu)
	a = m.M
	if r == 0 {
		B = j
		C = i
		D = e
		l = 0
		E = h
		n = be
		L = bf
		F = f
		goto b
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[13])))
	x = Fn3760(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x == 0 {
		goto ag
	}
	fx = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[14])))
	fy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cN == 0 {
		goto bp
	}
	fz = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, x, cM)
	a = m.M
	U = fz
bq:
	if U == 0 {
		goto ag
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = m.G27
	if fB == fC {
		goto br
	}
	J = r
	ad = 0
	aJ = bW
	aK = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	cU = Fn3765(m, J, aJ, aK)
	a = m.M
	Fn3749(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	if cU == 0 {
		goto bs
	}
	ar = j
	as = i
	at = e
	au = cU
	av = h
	aw = f
	goto H
ag:
	B = j
	C = i
	D = e
	l = r
	E = h
	n = be
	L = bf
	F = f
	goto b
bp:
	fA = m.Env.PyObject_GetAttr(m, x, cM)
	a = m.M
	U = fA
	goto bq
br:
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR + 1
bu:
	bg = 3
	bh = b + 88
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		J = ac
		ad = V
		aJ = bh
		aK = bg
		goto C
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		J = ac
		ad = V
		aJ = bh
		aK = bg
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = ac
	ad = V
	aJ = bh
	aK = bg
	goto C
bs:
	ae = e
	af = 0
	ag = bf
	goto d
ak:
	dU = 0
	y = dU
	z = dU
	A = 218
	goto a
al:
	y = 0
	z = aB
	A = 218
	goto a
am:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	ar = aq
	as = aq
	at = d
	au = dT
	av = aq
	aw = aq
	goto H
bv:
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f0 = m.G27
	if fZ == f0 {
		goto bw
	}
	ap = k
	X = 0
	dK = b + 92
	dL = -2147483648
bx:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	dN = Fn3765(m, ap, dK, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	if X == dM {
		goto D
	}
	dO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dO {
		goto D
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dP
	if dP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ao:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	if dN != 0 {
		goto by
	}
	y = 0
	z = dS
	A = dA
	goto a
aR:
	du = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[12])))
	bk = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[13])))
	fR = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bk, fR)
	a = m.M
	if ao == 0 {
		goto bz
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dv {
		u = ao
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv + 1
	u = ao
ap:
	fV = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[14])))
	fW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dz == 0 {
		goto bA
	}
	fX = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, u, dy)
	a = m.M
	k = fX
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	dA = 218
	if k != 0 {
		goto bv
	}
	dB = u
	dC = aB
	dD = dA
	goto aW
aS:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bC
	}
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, c7, fG)
	a = m.M
	if fH == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	c8 = Fn3769(m, bi)
	a = m.M
	if c8 == 0 {
		goto ak
	}
	s = c8
	goto M
aT:
	fL = m.Env.PyObject_GetAttr(m, s, c9)
	a = m.M
	t = fL
	goto aU
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fN = m.G27
	if fM == fN {
		goto bD
	}
	di = 0
	dj = b + 92
	dk = -2147483648
	W = t
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	fO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[20])))
	if K == 0 {
		dt = W
		goto bF
	}
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dl + 1
bG:
	fP = m.Env.PyObject_Vectorcall(m, W, dj, dk, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fP
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ds != 0 {
		dT = ds
		goto am
	}
	dt = 0
bF:
	an = 0
	B = an
	C = an
	D = d
	l = an
	E = an
	n = dt
	L = db
	F = an
	goto b
bD:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < de {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = de + 1
bH:
	df = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < df {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = df + 1
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto at
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	di = aL
	dj = b + 88
	dk = 1
	W = bj
	goto bE
bz:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bJ
	}
	fS = m.G13
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dw, fT)
	a = m.M
	if fU == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn3769(m, bk)
	a = m.M
	if dx == 0 {
		goto al
	}
	u = dx
	goto ap
bA:
	fY = m.Env.PyObject_GetAttr(m, u, dy)
	a = m.M
	k = fY
	goto bB
bw:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dG {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dG + 1
bK:
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	ap = aO
	X = bl
	dK = b + 88
	dL = 1
	goto bx
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dT = f1
	goto am
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fE, b, be, fF, aE, ca, bf, cb, bg, cc, bh, cd, bi, ce, fG, fH int32
	var bj, cf, bk, cg, bl, ch, bm, ci, aF, fI, fJ, fK, fL, fM, cj, ck int32
	var bn, cl, bo, fN, cm, cn, bp, P, Q, fO, fP, fQ, fR, co, cp, fS int32
	var c, cq, R, cr, fT, fU, f, cs, ct, cu, cv, fV, fW, cw, cx, aG int32
	var cy, fX, cz, bq, cA, cB, V, fY, fZ, f0, f1, cC, cD, f2, f3, f4 int32
	var aH, cE, br, cF, cG, cH, bs, W, X, cI, cJ, k, cK, cL, f5, bt int32
	var y, Y, cM, f6, f7, w, cN, cO, cP, cQ, cR, q, r, cS, f8, bu int32
	var f9, Z, cT, cU, ga, gb, gc, cV, s, gd, cW, ge, cX, gf, gg, d int32
	var bv, cY, cZ, gh, c0, gi, c1, gj, gk, h, z, gl, c2, gm, c3, gn int32
	var gp, g, c4, bw, gq, gr, gs, gt, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, A, df, dg, dh, di, e, gu, dj, gv, dk, gw, gx, l, dl int32
	var gy, gz, gA, gB, dm, dn, do, dp, dq, bx, dr, by, ds, dt, bz, i int32
	var gC, du, gD, dv, gE, gF, j, dw, gG, bA, gH, aa, dx, dy, gI, gJ int32
	var gK, dz, n, gL, dA, gM, dB, gN, gO, S, dC, gP, gQ, bB, bC, dD int32
	var dE, dF, dG, ab, dH, dI, T, t, dJ, dK, dL, dM, dN, dO, aI, gR int32
	var dP, gS, dQ, gT, gU, u, gV, dR, gW, dS, gX, gY, x, gZ, dT, g0 int32
	var dU, g1, g2, B, g3, g4, bD, bE, dV, dW, dX, dY, dZ, U, d0, C int32
	var g5, D, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, o, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, aJ, aK, aL, aM, aN int32
	var aO, aP, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var g6, eS, eT, g7, g8, g9, p, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, eU, eV, ap, aq, ar, as, at, au, av, aw, ax, ay, az, E, eW int32
	var eX, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, eY, eZ, F, G int32
	var aA, H, aB, I, a1, J, K, L, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, b9, a2, a3, a4, ff, fg, N, O, fh int32
	var fi, fj, fk, fl, v, a5, fm, fn, a6, fo, fp, a7, fq, fr, a8, fs int32
	var ft, aC, a9, ha, hb, hc, ba, fu, fv, bb, fw, fx, bc, fy, fz, bd int32
	var fA, fB, fC, aD int32
	var fD, hd, he int64
	_, _, _, _, _ = fK, f1, f4, g9, hc
	fE = m.G0
	b = fE - 176
	m.G0 = b
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fD
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fF
	hd = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = he
	if l3 == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto d
	}
	if aE == 0 {
		goto D
	}
	ca = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 83788
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 27185
	fI = m.G10
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aF+122245, b+48)
	a = m.M
e:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto j
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fw {
		goto j
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fx
	if fx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fy {
		goto k
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fz
	if fz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == 0 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fB
	if fB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
l:
	fC = m.G1
	Fn4944(m, fC+83737, 1319, fC+3579)
	a = m.M
	aD = 0
f:
	m.G0 = b + 176
	return aD
d:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba == 0 {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fu {
		goto e
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fv
	if fv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9 + 83788
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9 + 27185
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, a9+122245, b+80)
	a = m.M
	goto d
aB:
	aC = Q + 2
	goto a
aC:
	aC = Q + 3
	goto a
g:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cr + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	f = m.Env.PyObject_VectorcallMethod(m, fU, b+128, int32(-2147483644), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if f != 0 {
		goto aE
	}
	cu = m.G1
	Fn4944(m, cu+83737, 1326, cu+3579)
	a = m.M
	v = 0
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto m
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fn
	if fn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fo {
		goto n
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fp
	if fp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fq {
		goto o
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fr
	if fr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a8 == 0 {
		aD = v
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fs {
		aD = v
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ft
	if ft != 0 {
		aD = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aD = v
	goto f
I:
	cj = 0
	ck = (cj - l2) & 3
	if ck == cj {
		bp = l2
		goto aF
	}
	bn = b + 112 + l2<<2
	cl = ck
	bo = l2
aG:
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fN == 0 {
		aC = bo
		goto a
	}
	cm = bo + 1
	cn = cl + -1
	if cn != 0 {
		bn = bn + 4
		cl = cn
		bo = cm
		goto aG
	}
	bp = cm
aF:
	if uint32(l2+-1) < 3 {
		goto g
	}
	P = b + 112 + bp<<2
	Q = bp
aH:
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if fO == 0 {
		aC = Q
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fP != 0 {
		goto aI
	}
	aC = Q + 1
	goto a
ay:
	fL = m.G1
	fM = Fn5146(m, l3, ca, b+128, b+112, l2, aE, fL+83788)
	a = m.M
	if fM < 0 {
		goto d
	}
	goto I
D:
	if l2 != 4 {
		goto aA
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cf {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cf + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ci {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ci + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	goto g
E:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	fG = m.G1
	fH = Fn5146(m, l3, ca, b+128, b+112, l2, aE, fG+83788)
	a = m.M
	if fH < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto I
F:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cd + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	goto E
G:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	goto F
az:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	goto G
aI:
	fQ = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if fQ == 0 {
		goto aB
	}
	fR = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if fR == 0 {
		goto aC
	}
	co = 4
	cp = Q + co
	if cp != co {
		P = P + 16
		Q = cp
		goto aH
	}
	goto g
aE:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fV = m.G29
	if cv == fV {
		goto aR
	}
	fW = m.G28
	if cv != fW {
		goto aS
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cw != 2 {
		V = cw
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		cz = cx
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
	fX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = fX
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cA <= 1073741823 {
		cG = cA
		cH = aG
		bs = bq
		goto K
	}
	W = aG
	X = bq
L:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		q = W
		r = X
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ == 0 {
		cP = f
		cQ = W
		cR = X
		goto M
	}
	q = W
	r = X
h:
	cS = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[25])))
	bu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[26])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bu, f9)
	a = m.M
	if Z == 0 {
		goto aU
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT + 1
	s = Z
N:
	gd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[27])))
	ge = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cX == 0 {
		goto aV
	}
	gf = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, s, cW)
	a = m.M
	d = gf
aW:
	if d != 0 {
		goto aX
	}
	bv = 0
	c7 = s
	c8 = bv
	c9 = bv
	da = 1327
	db = bv
aY:
	dc = 0
	aJ = c7
	aK = dc
	aL = dc
	aM = c8
	aN = c9
	aO = da
	aP = db
p:
	bF = aJ
	bG = aK
	bH = aL
	bI = aM
	bJ = aN
	bK = aO
	bL = aP
	bM = 0
O:
	bN = 0
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
P:
	eF = bN
	eG = bO
	eH = bP
	eI = bQ
	eJ = bR
	eK = bS
	eL = bT
	eM = bU
	eN = bV
	eO = 0
aZ:
	ac = eF
	ad = eG
	ae = eH
	af = q
	ag = eI
	ah = eJ
	ai = r
	aj = eK
	ak = eL
	al = eM
	am = eN
	an = eO
	ao = 0
Q:
	eU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eU {
		ap = ac
		aq = ae
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = al
		ay = am
		az = an
		E = ao
		goto q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eV
	if eV != 0 {
		ap = ac
		aq = ae
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = al
		ay = am
		az = an
		E = ao
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ap = ac
	aq = ae
	ar = af
	as = ag
	at = ah
	au = ai
	av = aj
	aw = ak
	ax = al
	ay = am
	az = an
	E = ao
q:
	if E == 0 {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eW {
		goto r
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eX
	if eX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if at == 0 {
		F = ap
		G = aq
		aA = ar
		H = as
		aB = au
		I = av
		a1 = aw
		J = ax
		K = ay
		L = az
		goto s
	}
	aQ = ap
	aR = aq
	aS = ar
	aT = as
	aU = at
	aV = au
	aW = av
	aX = aw
	aY = ax
	aZ = ay
	a0 = az
a0:
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		F = aQ
		G = aR
		aA = aS
		H = aT
		aB = aV
		I = aW
		a1 = aX
		J = aY
		K = aZ
		L = a0
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		F = aQ
		G = aR
		aA = aS
		H = aT
		aB = aV
		I = aW
		a1 = aX
		J = aY
		K = aZ
		L = a0
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	F = aQ
	G = aR
	aA = aS
	H = aT
	aB = aV
	I = aW
	a1 = aX
	J = aY
	K = aZ
	L = a0
s:
	if I == 0 {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e6 {
		goto w
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e7
	if e7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto x
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	if F == 0 {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fa {
		goto y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fb
	if fb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if L == 0 {
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fc {
		goto z
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fd
	if fd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	fe = m.G1
	Fn4944(m, fe+83737, a1, fe+3579)
	a = m.M
	b9 = 0
	if aA == b9 {
		N = b9
		O = aB
		goto A
	}
	a2 = b9
	a3 = aA
	a4 = aB
a1:
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ff {
		N = a2
		O = a4
		goto A
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fg
	if fg != 0 {
		N = a2
		O = a4
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	N = a2
	O = a4
A:
	if O == 0 {
		v = N
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		v = N
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		v = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	v = N
	goto b
i:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	fl = m.G1
	Fn4944(m, fl+83737, 1326, fl+3579)
	a = m.M
	v = 0
	goto b
S:
	if bX == 0 {
		ap = bW
		aq = bY
		ar = bZ
		as = b0
		at = b1
		au = b2
		av = b3
		aw = b4
		ax = b5
		ay = b6
		az = b7
		E = b8
		goto q
	}
	ac = bW
	ad = bX
	ae = bY
	af = bZ
	ag = b0
	ah = b1
	ai = b2
	aj = b3
	ak = b4
	al = b5
	am = b6
	an = b7
	ao = b8
	goto Q
T:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	g6 = Fn5162(m)
	a = m.M
	if g6 != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eP
	eS = m.G1
	if y != 0 {
		goto a3
	}
	eT = 27185
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eS + eT
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, eS+52540, b+32)
	a = m.M
a2:
	p = 0
	bW = p
	bX = y
	bY = p
	bZ = 0
	b0 = p
	b1 = p
	b2 = p
	b3 = p
	b4 = 1326
	b5 = p
	b6 = p
	b7 = p
	b8 = p
	goto S
M:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	q = cQ
	r = cR
	goto h
aS:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(f5)+112))
	y = m.T0[bt].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if y != 0 {
		goto a5
	}
	eP = 0
	goto T
K:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cG + 1
	W = cH
	X = bs
	goto L
a6:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cE + 1
a7:
	br = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= cF {
		W = aH
		X = br
		goto L
	}
	cG = cF
	cH = aH
	bs = br
	goto K
J:
	if V < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fY = m.G1
	fZ = m.G17
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, fY+122329, b)
	a = m.M
	goto i
aR:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB == 2 {
		goto a6
	}
	V = cB
	goto J
a8:
	if V < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	cC = m.G1
	if V == 1 {
		goto a9
	}
	cD = 27185
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC + cD
	f2 = m.G17
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, cC+52540, b+16)
	a = m.M
	goto i
a9:
	cD = 122704
	goto ba
a5:
	Y = m.T0[bt].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Y == 0 {
		eP = 1
		goto T
	}
	cM = 0
	f6 = m.T0[bt].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f7 = Fn5165(m, f6, 2)
	a = m.M
	if !(cM <= f7) {
		w = 0
		ac = w
		ad = y
		ae = w
		af = w
		ag = w
		ah = k
		ai = w
		aj = cM
		ak = 1326
		al = w
		am = w
		an = w
		ao = Y
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		q = y
		r = Y
		goto h
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		q = y
		r = Y
		goto h
	}
	cP = k
	cQ = y
	cR = Y
	goto M
W:
	aJ = h
	aK = 0
	aL = bw
	aM = d
	aN = eC
	aO = eD
	aP = eE
	goto p
X:
	eC = eA
	eD = eB
	eE = 0
	goto W
Y:
	aJ = h
	aK = j
	aL = bw
	aM = d
	aN = e
	aO = 1334
	aP = i
	goto p
Z:
	a2 = ez
	a3 = q
	a4 = r
	goto a1
aa:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if de != 0 {
		goto bb
	}
	if 1073741823 < A {
		goto ab
	}
	df = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	if df != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	dg = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < dh {
		e = dg
		goto c
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	e = di
c:
	gu = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[28])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dk == 0 {
		goto bc
	}
	gw = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	l = gw
bd:
	dl = 1332
	if l != 0 {
		goto be
	}
	eA = e
	eB = dl
	goto X
ac:
	dd = m.G1
	Fn4944(m, dd+83737, 1327, dd+3579)
	a = m.M
	ez = 0
	goto Z
aU:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bf
	}
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cU, gb)
	a = m.M
	if gc == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cV = Fn4947(m, bu)
	a = m.M
	if cV == 0 {
		goto ac
	}
	s = cV
	goto N
aV:
	gg = m.Env.PyObject_GetAttr(m, s, cW)
	a = m.M
	d = gg
	goto aW
aX:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	gh = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[29])))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if c1 == 0 {
		goto bg
	}
	gj = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	h = gj
bh:
	if h != 0 {
		goto bi
	}
	z = 0
	aQ = z
	aR = z
	aS = q
	aT = z
	aU = d
	aV = r
	aW = z
	aX = 1330
	aY = z
	aZ = z
	a0 = z
	goto a0
bg:
	gk = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	h = gk
	goto bh
bi:
	gl = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[30])))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c3 == 0 {
		goto bj
	}
	gn = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	g = gn
bk:
	c4 = 1331
	bw = 0
	if g != 0 {
		goto bl
	}
	eA = 0
	eB = c4
	goto X
bj:
	gp = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	g = gp
	goto bk
bl:
	gq = m.G22
	if g == gq {
		goto ae
	}
	gr = m.G21
	if g == gr {
		goto ae
	}
	gs = m.G5
	if g != gs {
		goto bm
	}
ae:
	gt = m.G22
	de = base.B2i32(g == gt)
	goto aa
bm:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if c5 <= c6 {
		de = c6
		goto aa
	}
	c7 = h
	c8 = d
	c9 = c5
	da = c4
	db = g
	goto aY
bb:
	if 1073741823 < A {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		e = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto c
bc:
	gx = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	l = gx
	goto bd
be:
	gy = m.G22
	if l == gy {
		goto af
	}
	gz = m.G21
	if l == gz {
		goto af
	}
	gA = m.G5
	if l != gA {
		goto bn
	}
af:
	gB = m.G22
	do = base.B2i32(l == gB)
bo:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if do == 0 {
		goto bp
	}
	bx = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dr < 1073741824 {
		dt = dr
		bz = bx
		goto ah
	}
	i = bx
ai:
	gC = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[31])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dv == 0 {
		goto bq
	}
	gE = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, du)
	a = m.M
	j = gE
br:
	if j != 0 {
		goto bs
	}
	eC = e
	eD = 1333
	eE = i
	goto W
bn:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dm <= dn {
		do = dn
		goto bo
	}
	aJ = h
	aK = l
	aL = 0
	aM = d
	aN = e
	aO = dl
	aP = dm
	goto p
ah:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt + 1
	i = bz
	goto ai
bp:
	by = m.G21
	ds = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ds {
		i = by
		goto ai
	}
	dt = ds
	bz = by
	goto ah
bq:
	gF = m.Env.PyObject_GetAttr(m, c, du)
	a = m.M
	j = gF
	goto br
bs:
	dw = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[25])))
	bA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[32])))
	gH = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bA, gH)
	a = m.M
	if aa == 0 {
		goto bt
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dx {
		n = aa
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx + 1
	n = aa
aj:
	gL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[33])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dB == 0 {
		goto bu
	}
	gN = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	S = gN
bv:
	dC = 1334
	if S != 0 {
		goto bw
	}
	bN = n
	bO = h
	bP = j
	bQ = bw
	bR = d
	bS = e
	bT = dC
	bU = i
	bV = 0
	goto P
bt:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bx
	}
	gI = m.G13
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, dy, gJ)
	a = m.M
	if gK == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dz = Fn4947(m, bA)
	a = m.M
	if dz == 0 {
		goto Y
	}
	n = dz
	goto aj
bu:
	gO = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	S = gO
	goto bv
bw:
	gP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gQ = m.G27
	if gP == gQ {
		goto by
	}
	ab = n
	dH = b + 132
	dI = -2147483647
	T = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	t = Fn4931(m, ab, dH, dI)
	a = m.M
	if T == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	dN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	aI = 0
	if t != 0 {
		goto bA
	}
	bF = h
	bG = j
	bH = 0
	bI = d
	bJ = e
	bK = dC
	bL = i
	bM = aI
	goto O
by:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dD {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dD + 1
bB:
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dE + 1
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	ab = bB
	dH = b + 128
	dI = 2
	T = bC
	goto bz
bA:
	gR = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[34])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dQ == 0 {
		goto bD
	}
	gT = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	u = gT
bE:
	if u != 0 {
		goto bF
	}
	bF = h
	bG = j
	bH = t
	bI = d
	bJ = e
	bK = 1335
	bL = i
	bM = aI
	goto O
bD:
	gU = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	u = gU
	goto bE
bF:
	gV = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[35])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dS == 0 {
		goto bG
	}
	gX = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	x = gX
bH:
	if x != 0 {
		goto bI
	}
	bN = u
	bO = h
	bP = j
	bQ = t
	bR = d
	bS = e
	bT = 1336
	bU = i
	bV = aI
	goto P
bG:
	gY = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	x = gY
	goto bH
bI:
	gZ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[36])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dU == 0 {
		goto bJ
	}
	g1 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, dT)
	a = m.M
	B = g1
bK:
	if B != 0 {
		goto bL
	}
	eF = u
	eG = h
	eH = j
	eI = t
	eJ = d
	eK = e
	eL = 1337
	eM = i
	eN = aI
	eO = x
	goto aZ
bJ:
	g2 = m.Env.PyObject_GetAttr(m, c, dT)
	a = m.M
	B = g2
	goto bK
bL:
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g4 = m.G27
	if g3 == g4 {
		goto bM
	}
	dZ = b + 128 | 4
	U = d
	d0 = -2147483646
	C = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	g5 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[37])))
	if D != 0 {
		goto bO
	}
	ep = u
	eq = h
	er = j
	es = t
	et = U
	eu = e
	ev = i
	ew = B
	ex = x
	ey = C
bP:
	bW = ep
	bX = eq
	bY = er
	bZ = q
	b0 = es
	b1 = et
	b2 = r
	b3 = eu
	b4 = 1327
	b5 = ev
	b6 = ew
	b7 = ex
	b8 = ey
	goto S
bM:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV + 1
bQ:
	dW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dW {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dW + 1
bR:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	dZ = b + 128
	U = bD
	d0 = 3
	C = bE
	goto bN
bO:
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d1 + 1
bS:
	d2 = m.Env.PyObject_Vectorcall(m, U, dZ, d0, D)
	a = m.M
	if C == 0 {
		goto C
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto C
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d5 {
		goto ao
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d6
	if d6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto ar
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto au
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aw:
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	if d2 != 0 {
		ez = d2
		goto Z
	}
	o = 0
	ep = o
	eq = o
	er = o
	es = o
	et = o
	eu = o
	ev = o
	ew = o
	ex = o
	ey = o
	goto bP
a3:
	eT = 122704
	goto a4
}
func Fn7302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, ek, b, el, aO, aP, bi, em, en, G, ax, eo, ep, eq, ay, bj int32
	var i, bk, az, bl, er, bm, bn, aA, es, aB, et, eu, ev, bo, bp, ew int32
	var bq, br, bs, bt, bu, bv, e, c, aQ, aR, bw, ex, bx, ey, by, ez int32
	var eA, s, t, af, bz, bA, bB, bC, eB, eC, eD, eE, eF, eG, eH, f int32
	var bD, bE, bF, eI, eJ, bG, bH, bI, aC, eK, bJ, eL, aD, aS, aE, aF int32
	var bK, d, aG, ag, bL, H, j, eM, eN, bM, eO, aT, bN, aU, bO, bP int32
	var aV, aW, bQ, bR, eP, eQ, eR, bS, bT, bU, bV, eS, bW, eT, bX, eU int32
	var eV, u, bY, eW, bZ, eX, b0, eY, eZ, U, b1, b2, b3, b4, b5, e0 int32
	var b6, e1, aX, e2, ah, b7, b8, e3, e4, e5, b9, k, e6, ca, e7, cb int32
	var e8, e9, v, cc, fa, cd, fb, ce, fc, fd, V, cf, cg, fe, ff, aY int32
	var aZ, ch, ci, cj, ck, cl, W, ai, cm, w, cn, co, cp, cq, cr, cs int32
	var ct, aH, cu, fg, fh, cv, cw, cx, aI, cy, fi, cz, cA, aj, fj, fk int32
	var cB, cC, cD, cE, I, cF, fl, ak, fm, fn, fo, fp, fq, x, cG, cH int32
	var fr, fs, a0, ft, fu, fv, al, cI, cJ, cK, cL, cM, fw, fx, cN, X int32
	var cO, cP, cQ, fy, fz, cR, cS, cT, cU, aJ, cV, fA, cW, cX, am, fB int32
	var fC, cY, cZ, c0, c1, J, c2, fD, an, fE, fF, fG, fH, fI, y, c3 int32
	var c4, fJ, fK, a1, fL, fM, fN, ao, c5, c6, c7, c8, c9, fO, fP, da int32
	var q, db, dc, dd, fQ, fR, fS, fT, de, df, dg, dh, di, aK, a2, dj int32
	var fU, dk, dl, Y, fV, fW, dm, dn, do, dp, D, dq, dr, fX, ap, fY int32
	var fZ, f0, f1, f2, r, ds, dt, f3, f4, a3, f5, f6, f7, aq, du, dv int32
	var dw, dx, dy, a4, a5, f8, f9, dz, Z, dA, dB, ga, gb, a6, dC, dD int32
	var a7, dE, dF, gc, aL, gd, a8, ge, gf, gg, gh, a9, g, dG, dH, K int32
	var dI, dJ, dK, gi, ba, gj, ar, dL, dM, gk, gl, gm, dN, z, gn, gp int32
	var bb, bc, dO, dP, dQ, dR, as, aa, dS, dT, L, dU, dV, dW, dX, gq int32
	var bd, gr, be, dY, dZ, aM, N, O, bf, d0, d1, l, h, n, o, p int32
	var d2, d3, P, Q, R, S, d4, d5, ab, ac, ad, A, B, E, C, d6 int32
	var d7, d8, d9, ae, at, ea, bg, au, av, eb, ec, F, T, ed, ee, aN int32
	var ef, eg, aw int32
	var gs, eh, ei, ej int64
	_, _, _, _, _, _, _, _, _, _ = eq, es, ev, eF, fj, fx, fB, fP, fV, f9
	bh = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	el = m.G1
	gs = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gs
	if l3 == bh {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 5358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB + 122704
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aB+122245, b+16)
	a = m.M
c:
	bv = m.G1
	Fn7159(m, bv+5306, 139, bv+2508)
	a = m.M
	aw = 0
f:
	m.G0 = b + 80
	return aw
e:
	ed = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		aw = F
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		aw = F
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		aw = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aw = F
	goto f
ap:
	ex = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[39])))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if by == 0 {
		goto aq
	}
	ez = m.T0[by].(func(*base.Module, int32, int32) int32)(m, i, bx)
	a = m.M
	s = ez
ar:
	t = 148
	af = 0
	if s != 0 {
		goto as
	}
	bz = 0
	l = bz
	h = c
	n = af
	o = t
	p = bz
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if l == 0 {
		ab = n
		ac = o
		ad = p
		goto g
	}
	P = l
	Q = n
	R = o
	S = p
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d4 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d5
	if d5 != 0 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ab = Q
	ac = R
	ad = S
g:
	if ad != 0 {
		goto at
	}
	ae = ab
	at = ac
i:
	ea = m.G1
	Fn7159(m, ea+5306, at, ea+2508)
	a = m.M
	bg = 0
	if ae == bg {
		F = bg
		T = e
		goto e
	}
	au = ae
	av = bg
D:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		F = av
		T = e
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ec
	if ec != 0 {
		F = av
		T = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	F = av
	T = e
	goto e
m:
	bw = m.G1
	Fn7159(m, bw+5306, aQ, bw+2508)
	a = m.M
	F = 0
	T = aR
	goto e
E:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ap
	}
	aQ = 148
	aR = e
	goto m
F:
	ew = *(*int32)(unsafe.Add(a, uint32(az)+152))
	bq = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, az, 0)
	a = m.M
	if bq != 0 {
		e = bq
		goto E
	}
	br = 139
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		aQ = br
		aR = bs
		goto m
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	aQ = br
	aR = bu
	goto m
au:
	if G == 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
n:
	bk = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[40])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[41])))
	if bl < 1 {
		goto F
	}
	er = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if er != 12 {
		goto F
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[41]))) = bn
	aA = *(*int32)(unsafe.Add(a, uint32(bm+963492+bn<<2)+3124))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	es = m.Env.PyObject_Init(m, aA, az)
	a = m.M
	e = aA
	goto E
z:
	if l2 != 1 {
		goto ao
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	i = ay
	goto n
A:
	em = m.G1
	en = Fn7287(m, l3, l1+l2<<2, b+72, b+68, l2, aO, em+5358)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if en < 0 {
		goto au
	}
	if l2 != 0 {
		i = G
		goto n
	}
	if G != 0 {
		i = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 5358
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 122704
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ax+122245, b+48)
	a = m.M
	goto c
an:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto A
aq:
	eA = m.Env.PyObject_GetAttr(m, i, bx)
	a = m.M
	s = eA
	goto ar
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if B == 0 {
		ae = A
		at = C
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		ae = A
		at = C
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		ae = A
		at = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ae = A
	at = C
	goto i
as:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bB == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 0 {
		goto ay
	}
ax:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = m.G1
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, eC+64768, b)
	a = m.M
	l = s
	h = c
	n = af
	o = t
	p = 0
	goto b
ay:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[42])))
	f = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, s, eH)
	a = m.M
	if f == 0 {
		l = s
		h = c
		n = af
		o = t
		p = 0
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eI = m.G28
	if bF == eI {
		goto az
	}
	eJ = m.G29
	if bF != eJ {
		goto aA
	}
az:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto aB
	}
	d = f
	aG = 0
	ag = 0
o:
	bL = b + 76
	H = aG
	j = 0
aC:
	if ag != 0 {
		goto aD
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G28
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM != eN {
		goto aE
	}
	if bM <= H {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eO+H<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bN < 1073741824 {
		bP = bN
		aV = aT
		goto I
	}
	aW = aT
J:
	dH = H + 1
	K = aW
aF:
	if j == 0 {
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto p
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	dK = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[43])))
	ba = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[44])))
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gi, ba, gj)
	a = m.M
	if ar == 0 {
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		z = ar
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL + 1
	z = ar
K:
	gn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gp = m.G27
	if gn == gp {
		goto aH
	}
	as = z
	aa = 0
	dS = -2147483647
	dT = bL
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	L = Fn7152(m, as, dT, dS)
	a = m.M
	if aa == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto L
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if L != 0 {
		goto aJ
	}
	N = K
	O = 0
k:
	bf = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = d
	h = c
	n = bf
	o = t
	p = O
	goto b
M:
	if 1073741823 < aS {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	bK = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = aD
	aG = aE
	ag = aF
	goto o
aA:
	aC = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aC != 0 {
		goto aK
	}
	l = 0
	h = c
	n = af
	o = t
	p = f
	goto b
aB:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	bI = 0
	aD = f
	aS = bH
	aE = bI
	aF = bI
	goto M
aK:
	eK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	if bJ == 0 {
		l = aC
		h = c
		n = af
		o = t
		p = f
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = aC
	aS = eL
	aE = -1
	aF = bJ
	goto M
aL:
	N = K
	O = L
	goto k
a:
	dG = m.G1
	Fn7159(m, dG+5306, g, dG+2508)
	a = m.M
	au = c
	av = 0
	goto D
aM:
	eW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[45])))
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if b0 == 0 {
		goto aN
	}
	eY = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, u, bZ)
	a = m.M
	U = eY
aO:
	if U != 0 {
		goto aP
	}
	b1 = 0
	l = b1
	h = u
	n = c
	o = 149
	p = b1
	goto b
aQ:
	bY = 0
	if j != 0 {
		N = j
		O = bY
		goto k
	}
	l = d
	h = c
	n = 0
	o = t
	p = bY
	goto b
j:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if j == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	eS = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[39])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bX == 0 {
		goto aR
	}
	eU = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, i, bW)
	a = m.M
	u = eU
aS:
	if u != 0 {
		goto aM
	}
	g = 149
	goto a
aD:
	bQ = m.T0[ag].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bQ != 0 {
		dH = H
		K = bQ
		goto aF
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto j
	}
	eP = m.G18
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn7186(m, bR, eQ)
	a = m.M
	if eR == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
	aW = aV
	goto J
aE:
	if bM <= H {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+H<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		aW = aU
		goto J
	}
	bP = bO
	aV = aU
	goto I
aR:
	eV = m.Env.PyObject_GetAttr(m, i, bW)
	a = m.M
	u = eV
	goto aS
aN:
	eZ = m.Env.PyObject_GetAttr(m, u, bZ)
	a = m.M
	U = eZ
	goto aO
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	e0 = m.G5
	if U == e0 {
		goto l
	}
	b6 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[43])))
	aX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[44])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e1, aX, e2)
	a = m.M
	if ah == 0 {
		goto aT
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b7 {
		k = ah
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7 + 1
	k = ah
Q:
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[39])))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cb == 0 {
		goto aU
	}
	e8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, i, ca)
	a = m.M
	v = e8
aV:
	cc = 150
	if v != 0 {
		goto aW
	}
	A = c
	B = 0
	E = k
	C = cc
	goto d
l:
	cx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[46])))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[47])))
	if cy < 1 {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fi != 16 {
		goto R
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[47]))) = cA
	aj = *(*int32)(unsafe.Add(a, uint32(cz+963492+cA<<2)+3160))
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = eh
	*(*int64)(unsafe.Add(a, uint32(aj))) = eh
	fj = m.Env.PyObject_Init(m, aj, aI)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	I = aj
aX:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
aY:
	fl = m.G2
	ak = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48])))
	fn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49])))
	fo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	fp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51])))
	fq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[52])))
	x = Fn7304(m, fm, fl+3871, fn, I, fo, fp, fq)
	a = m.M
	if x == 0 {
		al = I
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto S
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(fs)
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	if fr == a0 {
		goto aZ
	}
	ft = m.G1
	fu = m.G17
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+54409)
	a = m.M
	cO = a0
a0:
	P = x
	Q = c
	R = 152
	S = cO
	goto h
aT:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto T
	}
	e3 = m.G13
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b8, e4)
	a = m.M
	if e5 != 0 {
		goto a1
	}
	g = 150
	goto a
T:
	b9 = Fn7164(m, aX)
	a = m.M
	if b9 != 0 {
		k = b9
		goto Q
	}
	g = 150
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	e9 = m.Env.PyObject_GetAttr(m, i, ca)
	a = m.M
	v = e9
	goto aV
aW:
	fa = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[45])))
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if ce == 0 {
		goto a2
	}
	fc = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, v, cd)
	a = m.M
	V = fc
a3:
	if V == 0 {
		A = c
		B = v
		E = k
		C = cc
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ff = m.G27
	if fe == ff {
		goto a4
	}
	cl = -2147483647
	W = 0
	ai = k
	cm = bL
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	w = Fn7152(m, ai, cm, cl)
	a = m.M
	if W == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	if w != 0 {
		goto a6
	}
	g = 150
	goto a
a2:
	fd = m.Env.PyObject_GetAttr(m, v, cd)
	a = m.M
	V = fd
	goto a3
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ch {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ch + 1
a7:
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ci + 1
a8:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	cl = 2
	W = aZ
	ai = aY
	cm = b + 72
	goto a5
a6:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct <= aH {
		goto Y
	}
	if aH <= ct>>1 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cu + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+aH<<2))) = w
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto l
Y:
	fh = m.Env.PyList_Append(m, c, w)
	a = m.M
	if fh != -1 {
		goto ba
	}
	P = w
	Q = c
	R = 150
	S = 0
	goto h
Z:
	gd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[53])))
	ge = m.G5
	if a8 == ge {
		goto bb
	}
	gf = m.G5
	if aL != gf {
		goto bc
	}
bb:
	gg = m.Env.PyNumber_Add(m, a8, aL)
	a = m.M
	a9 = gg
bd:
	if a9 != 0 {
		au = c
		av = a9
		goto D
	}
	g = 155
	goto a
u:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = gc
	goto Z
be:
	f8 = m.G5
	f9 = Fn7180(m, r, f8, b+72)
	a = m.M
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(dz)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		goto bf
	}
	A = c
	B = dz
	E = r
	C = 154
	goto d
v:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	g = a4
	goto a
bg:
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[54])))
	cR = m.Env.PyUnicode_Join(m, fz, X)
	a = m.M
	if cR != 0 {
		goto bh
	}
	A = c
	B = 0
	E = X
	C = 152
	goto d
aZ:
	fw = m.G5
	fx = Fn7180(m, x, fw, b+72)
	a = m.M
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(cN)
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		goto bg
	}
	cO = cN
	goto a0
s:
	cI = 152
	cJ = m.G1
	Fn7159(m, cJ+32329, cI, cJ+2508)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		g = cI
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	cM = 152
	if cL != 0 {
		g = cM
		goto a
	}
	a4 = cM
	a5 = al
	goto v
R:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	cB = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if cB != 0 {
		I = cB
		goto aX
	}
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		al = cC
		goto s
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	al = cE
	goto s
bh:
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cR
	cU = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[55])))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[56])))
	if cV < 1 {
		goto ac
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if fA != 16 {
		goto ac
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[56]))) = cX
	am = *(*int32)(unsafe.Add(a, uint32(cW+963492+cX<<2)+3196))
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(am))) = ei
	fB = m.Env.PyObject_Init(m, am, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	J = am
bi:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bj:
	fD = m.G2
	an = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	fF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[57])))
	fG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
	fH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	y = Fn7304(m, fE, fD+3872, fF, J, fG, fH, fI)
	a = m.M
	if y == 0 {
		ao = J
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fK)
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	if fJ == a1 {
		goto bk
	}
	fL = m.G1
	fM = m.G17
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+54409)
	a = m.M
	db = a1
bl:
	P = y
	Q = c
	R = 153
	S = db
	goto h
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	fQ = m.G22
	if q == fQ {
		goto af
	}
	fR = m.G21
	if q == fR {
		goto af
	}
	fS = m.G5
	if q != fS {
		goto bn
	}
af:
	fT = m.G22
	df = base.B2i32(q == fT)
bo:
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	if df == 0 {
		goto u
	}
	di = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[58])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[59])))
	if dj < 1 {
		goto ah
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if fU != 20 {
		goto ah
	}
	dk = m.G1
	dl = dj + -1
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[59]))) = dl
	Y = *(*int32)(unsafe.Add(a, uint32(dk+963492+dl<<2)+3232))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(Y))) = ej
	fV = m.Env.PyObject_Init(m, Y, aK)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	D = Y
bp:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dr + 1
br:
	fX = m.G2
	ap = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[60])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[50])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52])))
	r = Fn7304(m, fY, fX+3873, fZ, D, f0, f1, f2)
	a = m.M
	if r == 0 {
		aq = D
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(f4)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if f3 == a3 {
		goto be
	}
	f5 = m.G1
	f6 = m.G17
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+54409)
	a = m.M
	A = c
	B = a3
	E = r
	C = 154
	goto d
bk:
	fO = m.G5
	fP = Fn7180(m, y, fO, b+72)
	a = m.M
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(da)
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q != 0 {
		goto bm
	}
	db = da
	goto bl
w:
	c5 = 153
	c6 = m.G1
	Fn7159(m, c6+32329, c5, c6+2508)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		g = c5
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	c9 = 153
	if c8 == 0 {
		a4 = c9
		a5 = ao
		goto v
	}
	g = c9
	goto a
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cY = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cY != 0 {
		J = cY
		goto bi
	}
	cZ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < c0 {
		ao = cZ
		goto w
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 + 1
	ao = c1
	goto w
bn:
	de = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= de {
		df = de
		goto bo
	}
	ab = c
	ac = 153
	ad = q
	goto g
x:
	du = 154
	dv = m.G1
	Fn7159(m, dv+32329, du, dv+2508)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		g = du
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	dy = 154
	if dx != 0 {
		g = dy
		goto a
	}
	a4 = dy
	a5 = aq
	goto v
ah:
	fW = *(*int32)(unsafe.Add(a, uint32(aK)+152))
	dm = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aK, 0)
	a = m.M
	if dm != 0 {
		D = dm
		goto bp
	}
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		aq = dn
		goto x
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	aq = dp
	goto x
bf:
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto aj
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[54])))
	a6 = m.Env.PyUnicode_Join(m, gb, Z)
	a = m.M
	if a6 == 0 {
		P = Z
		Q = c
		R = 154
		S = 0
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	dE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dE {
		aL = a6
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dF
	if dF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto u
bc:
	gh = m.Env.PyUnicode_Concat(m, a8, aL)
	a = m.M
	a9 = gh
	goto bd
aG:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	gk = m.G13
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dM, gl)
	a = m.M
	if gm != 0 {
		goto bs
	}
	N = K
	O = 0
	goto k
al:
	dN = Fn7164(m, ba)
	a = m.M
	if dN != 0 {
		z = dN
		goto K
	}
	N = K
	O = 0
	goto k
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO + 1
bt:
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	as = bb
	aa = bc
	dS = 2
	dT = b + 72
	goto aI
aJ:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gq <= bd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd + 1
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gr+bd<<2))) = L
	aM = 0
y:
	if aM == 0 {
		H = dH
		j = K
		goto aC
	}
	goto aL
bv:
	be = m.Env.PyList_Append(m, c, L)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		aM = be
		goto y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		aM = be
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aM = be
	goto y
at:
	A = ab
	B = 0
	E = ad
	C = ac
	goto d
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, eN, b, bE, ax, bF, aR, bG, aS, bH, aT, bI, eO, eP, aU, bJ int32
	var aV, bK, aW, bL, ay, eQ, eR, eS, eT, eU, bM, bN, aX, aY, eV, aZ int32
	var a0, H, I, eW, eX, eY, eZ, bO, h, bP, e0, i, e1, e2, a1, a2 int32
	var bQ, bR, bS, bT, Z, J, bU, bV, K, bW, bX, bY, bZ, b0, e3, a3 int32
	var e4, aa, b1, b2, e5, e6, e7, b3, f, e8, b4, e9, b5, fa, fb, r int32
	var az, fc, fd, a4, a5, b6, b7, b8, b9, L, s, ca, cb, a6, fe, ff int32
	var t, cc, c, cd, ce, cf, cg, ch, ci, cj, ck, a7, cl, cm, cn, co int32
	var fg, fh, fi, fj, cp, cq, cr, cs, ct, fk, aA, fl, g, cu, cv, fm int32
	var fn, fo, cw, d, cx, fp, a8, fq, ab, cy, cz, fr, fs, ft, cA, j int32
	var fu, cB, fv, cC, fw, fx, u, cD, cE, fy, cF, fz, cG, fA, fB, N int32
	var cH, fC, fD, a9, ba, cI, cJ, cK, cL, O, ac, cM, cN, v, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, fE, bb, fF, ad, cX, cY, fG, fH, fI int32
	var cZ, c0, c1, fJ, fK, fL, c2, e, c3, fM, bc, fN, ae, c4, c5, fO int32
	var fP, fQ, c6, k, fR, c7, fS, c8, fT, fU, w, c9, da, fV, db, fW int32
	var dc, fX, fY, P, dd, fZ, f0, bd, be, de, df, dg, dh, af, Q, di int32
	var dj, x, dk, dl, dm, dn, do, dp, dq, dr, ds, f1, bf, f2, ag, dt int32
	var du, f3, f4, f5, dv, l, f6, dw, f7, dx, f8, f9, n, dy, dz, ga int32
	var gb, bg, bh, dA, dB, dC, dD, y, R, dE, dF, gc, z, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, bi, bj, bk, bl, bm, bn, ah, bo int32
	var bp, bq, br, bs, dR, dS, dT, dU, dV, dW, dX, dY, o, gd, dZ, ge int32
	var d0, gf, gg, p, d1, d2, gh, gi, bt, bu, d3, d4, d5, d6, d7, A int32
	var S, d8, gj, B, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, bv int32
	var bw, bx, by, bz, bA, aB, aC, aD, aE, aF, aG, ek, el, ai, aj, ak int32
	var al, am, C, D, E, F, G, em, en, an, ao, ap, aq, ar, as, at int32
	var au, eo, ep, aH, aI, aJ, eq, bB, bC, T, U, V, er, es, et, W int32
	var X, Y, eu, ev, ew, ex, ey, ez, q, aK, eA, eB, aL, eC, eD, aM int32
	var eE, eF, av, aN, gk, gl, gm, aO, eG, eH, aP, eI, eJ, aQ, eK, eL int32
	var eM, aw int32
	var gn, gp int64
	_, _ = eS, gm
	bD = 0
	eN = m.G0
	b = eN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bE = m.G1
	gn = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gp
	if l3 == bD {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto A
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 27185
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, ay+122245, b)
	a = m.M
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eI {
		goto i
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eJ
	if eJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto j
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	eM = m.G1
	Fn7809(m, eM+105932, 75, eM+1441)
	a = m.M
	aw = 0
e:
	m.G0 = b + 96
	return aw
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO == 0 {
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 27185
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aN+122245, b+32)
	a = m.M
	goto c
ay:
	av = I + 2
	goto b
az:
	av = I + 3
	goto b
aA:
	av = l2 + aY
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bP + 1
aB:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = m.G27
	if e1 == e2 {
		goto aC
	}
	Z = h
	J = 0
	bU = b + 84
	bV = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = Fn7802(m, Z, bU, bV)
	a = m.M
	if J == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto D
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if K == 0 {
		goto aE
	}
	b0 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[63])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[64])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a3, e4)
	a = m.M
	if aa == 0 {
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		f = aa
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1 + 1
	f = aa
E:
	e8 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[65])))
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b5 == 0 {
		goto aG
	}
	fa = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, i, b4)
	a = m.M
	r = fa
aH:
	if r != 0 {
		goto aI
	}
	az = 0
	ah = f
	bo = az
	bp = az
	bq = az
	br = 77
	bs = az
F:
	dR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	dT = bo
	dU = bp
	dV = bq
	dW = br
	dX = bs
aJ:
	bv = dT
	bw = 0
	bx = dU
	by = dV
	bz = dW
	bA = dX
aK:
	if bx == 0 {
		ai = bv
		aj = bw
		ak = by
		al = bz
		am = bA
		goto l
	}
	aB = bv
	aC = bw
	aD = bx
	aE = by
	aF = bz
	aG = bA
aL:
	ek = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ek {
		ai = aB
		aj = aC
		ak = aE
		al = aF
		am = aG
		goto l
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = el
	if el != 0 {
		ai = aB
		aj = aC
		ak = aE
		al = aF
		am = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ai = aB
	aj = aC
	ak = aE
	al = aF
	am = aG
l:
	if ai == 0 {
		an = aj
		ao = ak
		ap = al
		aq = am
		goto m
	}
	C = ai
	D = aj
	E = ak
	F = al
	G = am
g:
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < em {
		an = D
		ao = E
		ap = F
		aq = G
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	if en != 0 {
		an = D
		ao = E
		ap = F
		aq = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	an = D
	ao = E
	ap = F
	aq = G
m:
	if an == 0 {
		aH = ao
		aI = ap
		aJ = aq
		goto n
	}
	ar = an
	as = ao
	at = ap
	au = aq
H:
	eo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eo {
		aH = as
		aI = at
		aJ = au
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ep
	if ep != 0 {
		aH = as
		aI = at
		aJ = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aH = as
	aI = at
	aJ = au
n:
	eq = m.G1
	Fn7809(m, eq+105932, aI, eq+1441)
	a = m.M
	es = aH
	et = aJ
aM:
	W = es
	X = 0
	Y = et
I:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if W == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if Y == 0 {
		q = X
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ey {
		q = X
		goto h
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez
	if ez != 0 {
		q = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	q = X
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aK == 0 {
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aL == 0 {
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM == 0 {
		aw = q
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		aw = q
		goto e
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		aw = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aw = q
	goto e
K:
	bM = 3
	bN = l2 & bM
	if bN == bM {
		a0 = l2
		goto aN
	}
	aX = b + 64 + l2<<2
	aY = 0
aO:
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eV == 0 {
		goto aA
	}
	aZ = aY + 1
	if bN^aZ != 3 {
		aX = aX + 4
		aY = aZ
		goto aO
	}
	a0 = l2 + aZ
aN:
	if uint32(l2) < 3 {
		goto f
	}
	H = b + 64 + a0<<2
	I = a0
aP:
	eW = *(*int32)(unsafe.Add(a, uint32(H)))
	if eW == 0 {
		av = I
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if eX != 0 {
		goto aQ
	}
	av = I + 1
	goto b
av:
	eT = m.G1
	eU = Fn7913(m, l3, bF, b+80, b+64, l2, ax, eT+107534)
	a = m.M
	if eU < 0 {
		goto c
	}
	goto K
A:
	if l2 != 3 {
		goto ax
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bL + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	goto f
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	eO = m.G1
	eP = Fn7913(m, l3, bF, b+80, b+64, l2, ax, eO+107534)
	a = m.M
	if eP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto K
C:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	goto B
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	goto C
aQ:
	eY = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eY == 0 {
		goto ay
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if eZ == 0 {
		goto az
	}
	bO = I + 4
	if bO != 3 {
		H = H + 16
		I = bO
		goto aP
	}
	goto f
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bQ + 1
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bR {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bR + 1
aY:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	Z = a1
	J = a2
	bU = b + 80
	bV = 2
	goto aD
a:
	er = m.G1
	Fn7809(m, er+105932, T, er+1441)
	a = m.M
	es = U
	et = V
	goto aM
r:
	T = bB
	U = bC
	V = 0
	goto a
M:
	bB = 77
	bC = 0
	goto r
s:
	bB = 79
	bC = c
	goto r
N:
	ar = d
	as = c
	at = 79
	au = 0
	goto H
t:
	gd = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[66])))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if d0 == 0 {
		goto aZ
	}
	gf = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, o, dZ)
	a = m.M
	p = gf
a0:
	if p != 0 {
		goto a1
	}
	C = o
	D = 0
	E = c
	F = 80
	G = v
	goto g
u:
	bB = 82
	bC = c
	goto r
O:
	dY = 0
	C = e
	D = dY
	E = c
	F = 82
	G = dY
	goto g
P:
	if bj == 0 {
		dT = bi
		dU = bk
		dV = bl
		dW = bm
		dX = bn
		goto aJ
	}
	ah = bj
	bo = bi
	bp = bk
	bq = bl
	br = bm
	bs = bn
	goto F
Q:
	ct = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[63])))
	aA = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[67])))
	fl = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, fk, aA, fl)
	a = m.M
	if cs == 0 {
		goto a2
	}
	if g == 0 {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		d = g
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
	d = g
R:
	cx = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[63])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[68])))
	fq = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a8, fq)
	a = m.M
	if ab == 0 {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		j = ab
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy + 1
	j = ab
S:
	fu = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[69])))
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cC == 0 {
		goto a5
	}
	fw = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, j, cB)
	a = m.M
	u = fw
a6:
	if u != 0 {
		goto a7
	}
	C = j
	D = d
	E = c
	F = 79
	G = 0
	goto g
aE:
	cr = m.G1
	Fn7809(m, cr+105932, 76, cr+1441)
	a = m.M
	q = 0
	goto h
aF:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto a8
	}
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b2, e6)
	a = m.M
	if e7 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b3 = Fn7812(m, a3)
	a = m.M
	if b3 == 0 {
		goto M
	}
	f = b3
	goto E
aG:
	fb = m.Env.PyObject_GetAttr(m, i, b4)
	a = m.M
	r = fb
	goto aH
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = m.G27
	if fc == fd {
		goto a9
	}
	L = f
	s = 0
	ca = b + 80 | 4
	cb = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	a6 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ff
	t = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	if t == 0 {
		cl = r
		cm = L
		cn = s
		goto bb
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
bc:
	c = m.Env.PyObject_Vectorcall(m, L, ca, cb, t)
	a = m.M
	if s == 0 {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if c != 0 {
		goto bd
	}
	a7 = 0
	cl = a7
	cm = a7
	cn = a7
bb:
	co = 0
	bi = cl
	bj = cm
	bk = cn
	bl = co
	bm = 77
	bn = co
	goto P
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b6 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b6 + 1
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b7 + 1
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	L = a4
	s = a5
	ca = b + 80
	cb = 2
	goto ba
bd:
	fg = m.G22
	if c == fg {
		goto X
	}
	fh = m.G21
	if c == fh {
		goto X
	}
	fi = m.G5
	if c != fi {
		goto bg
	}
X:
	fj = m.G22
	cs = base.B2i32(c == fj)
	goto Q
bg:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cp <= cq {
		cs = cq
		goto Q
	}
	T = 78
	U = c
	V = cp
	goto a
a2:
	if g == 0 {
		goto bh
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		e = g
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c0 + 1
	e = g
Y:
	c3 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[63])))
	bc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	fN = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bc, fN)
	a = m.M
	if ae == 0 {
		goto bi
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		k = ae
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4 + 1
	k = ae
Z:
	fR = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[73])))
	fS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if c8 == 0 {
		goto bj
	}
	fT = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, k, c7)
	a = m.M
	w = fT
bk:
	if w != 0 {
		goto bl
	}
	C = e
	D = k
	E = c
	F = 82
	G = 0
	goto g
a3:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bm
	}
	fm = m.G13
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cv, fn)
	a = m.M
	if fo == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cw = Fn7812(m, aA)
	a = m.M
	if cw == 0 {
		goto s
	}
	d = cw
	goto R
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bn
	}
	fr = m.G13
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cz, fs)
	a = m.M
	if ft == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cA = Fn7812(m, a8)
	a = m.M
	if cA == 0 {
		goto N
	}
	j = cA
	goto S
a5:
	fx = m.Env.PyObject_GetAttr(m, j, cB)
	a = m.M
	u = fx
	goto a6
a7:
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	fy = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[65])))
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cG == 0 {
		goto bo
	}
	fA = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, i, cF)
	a = m.M
	N = fA
bp:
	if N != 0 {
		goto bq
	}
	cH = 0
	aB = cH
	aC = d
	aD = u
	aE = c
	aF = 79
	aG = cH
	goto aL
bo:
	fB = m.Env.PyObject_GetAttr(m, i, cF)
	a = m.M
	N = fB
	goto bp
bq:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = m.G27
	if fC == fD {
		goto br
	}
	O = 0
	ac = d
	cM = b + 84
	cN = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	v = Fn7802(m, ac, cM, cN)
	a = m.M
	if O == 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		goto w
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		goto ac
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto ad
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if v == 0 {
		goto s
	}
	cW = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[63])))
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[68])))
	fF = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fE, bb, fF)
	a = m.M
	if ad == 0 {
		goto bt
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		o = ad
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX + 1
	o = ad
	goto t
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cI + 1
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cJ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cJ + 1
bv:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	O = ba
	ac = a9
	cM = b + 80
	cN = 3
	goto bs
bt:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	fG = m.G13
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cY, fH)
	a = m.M
	if fI != 0 {
		goto bw
	}
	T = 80
	U = c
	V = v
	goto a
af:
	cZ = Fn7812(m, bb)
	a = m.M
	if cZ != 0 {
		o = cZ
		goto t
	}
	T = 80
	U = c
	V = v
	goto a
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bh:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bx
	}
	fJ = m.G13
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c1, fK)
	a = m.M
	if fL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c2 = Fn7812(m, aA)
	a = m.M
	if c2 == 0 {
		goto u
	}
	e = c2
	goto Y
bi:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto by
	}
	fO = m.G13
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c5, fP)
	a = m.M
	if fQ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c6 = Fn7812(m, bc)
	a = m.M
	if c6 == 0 {
		goto O
	}
	k = c6
	goto Z
bj:
	fU = m.Env.PyObject_GetAttr(m, k, c7)
	a = m.M
	w = fU
	goto bk
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	fV = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[65])))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dc == 0 {
		goto bz
	}
	fX = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, i, db)
	a = m.M
	P = fX
bA:
	if P != 0 {
		goto bB
	}
	dd = 0
	ah = w
	bo = e
	bp = dd
	bq = c
	br = 82
	bs = dd
	goto F
bz:
	fY = m.Env.PyObject_GetAttr(m, i, db)
	a = m.M
	P = fY
	goto bA
bB:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f0 = m.G27
	if fZ == f0 {
		goto bC
	}
	af = e
	Q = 0
	di = b + 84
	dj = -2147483646
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	x = Fn7802(m, af, di, dj)
	a = m.M
	if Q == 0 {
		goto x
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		goto x
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl
	if dl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ai:
	dq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	if x == 0 {
		goto u
	}
	ds = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[63])))
	bf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[68])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bf, f2)
	a = m.M
	if ag == 0 {
		goto bE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dt {
		l = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dt + 1
	l = ag
ak:
	f6 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[74])))
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if dx == 0 {
		goto bF
	}
	f8 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, l, dw)
	a = m.M
	n = f8
bG:
	if n != 0 {
		goto bH
	}
	ar = l
	as = c
	at = 83
	au = x
	goto H
bC:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < de {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = de + 1
bI:
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < df {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = df + 1
bJ:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	af = bd
	Q = be
	di = b + 80
	dj = 3
	goto bD
bE:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto am
	}
	f3 = m.G13
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, du, f4)
	a = m.M
	if f5 != 0 {
		goto bK
	}
	T = 83
	U = c
	V = x
	goto a
am:
	dv = Fn7812(m, bf)
	a = m.M
	if dv != 0 {
		l = dv
		goto ak
	}
	T = 83
	U = c
	V = x
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bF:
	f9 = m.Env.PyObject_GetAttr(m, l, dw)
	a = m.M
	n = f9
	goto bG
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gb = m.G27
	if ga == gb {
		goto bL
	}
	y = 0
	R = n
	dE = b + 84
	dF = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	gc = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[75])))
	if z == 0 {
		dP = y
		dQ = R
		goto bN
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dG + 1
bO:
	dH = m.Env.PyObject_Vectorcall(m, R, dE, dF, z)
	a = m.M
	if y == 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto ap
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	if dH != 0 {
		W = c
		X = dH
		Y = x
		goto I
	}
	dO = 0
	dP = dO
	dQ = dO
bN:
	bi = dP
	bj = dQ
	bk = 0
	bl = c
	bm = 83
	bn = x
	goto P
bL:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dA {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dA + 1
bP:
	dB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dB {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dB + 1
bQ:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		goto aq
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dD
	if dD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	y = bh
	R = bg
	dE = b + 80
	dF = 2
	goto bM
aZ:
	gg = m.Env.PyObject_GetAttr(m, o, dZ)
	a = m.M
	p = gg
	goto a0
a1:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	gh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gi = m.G27
	if gh == gi {
		goto bR
	}
	d7 = b + 84
	A = 0
	S = p
	d8 = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	gj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[75])))
	if B == 0 {
		ei = A
		ej = S
		goto bT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d9 + 1
bU:
	ea = m.Env.PyObject_Vectorcall(m, S, d7, d8, B)
	a = m.M
	if A == 0 {
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eb {
		goto z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ec
	if ec != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	ef = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	if ea != 0 {
		W = c
		X = ea
		Y = v
		goto I
	}
	eh = 0
	ei = eh
	ej = eh
bT:
	bv = 0
	bw = ei
	bx = ej
	by = c
	bz = 80
	bA = v
	goto aK
bR:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d3 + 1
bV:
	d4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < d4 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = d4 + 1
bW:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto au
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	d7 = b + 80
	A = bu
	S = bt
	d8 = 2
	goto bS
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, fC, b, fD, a7, a8, ca, fE, fF, t, am, fG, fH, fI, an, cb int32
	var a9, N, ao, cc, fJ, fK, fL, ap, fM, fN, fO, cd, ce, fP, cf, fQ int32
	var cg, fR, fS, g, fT, fU, fV, fW, fX, ch, fY, fZ, f0, aq, ci, cj int32
	var ck, f1, ar, cl, as, cm, cn, co, e, f2, f3, f4, cp, f5, ba, f6 int32
	var V, cq, cr, f7, f8, f9, cs, l, ga, ct, gb, cu, gc, gd, h, cv int32
	var cw, ge, cx, gf, gg, gh, u, gi, gj, bb, bc, cy, cz, cA, cB, W int32
	var cC, cD, O, gk, c, cE, cF, cG, cH, cI, gl, bd, gm, X, cJ, cK int32
	var gn, gp, gq, cL, cM, cN, cO, n, gr, cP, gs, cQ, gt, gu, d, cR int32
	var cS, cT, cU, cV, cW, cX, gv, be, gw, Y, cY, cZ, gx, gy, gz, c0 int32
	var o, gA, c1, gB, c2, gC, gD, f, c3, c4, c5, c6, c7, gE, bf, gF int32
	var Z, c8, c9, gG, gH, gI, da, p, gJ, db, gK, dc, gL, gM, i, aa int32
	var dd, de, gN, df, gO, gP, gQ, bg, gR, gS, bh, bi, dg, dh, di, dj int32
	var dk, dl, P, ab, gT, bj, dm, dn, do, dp, bk, dq, q, dr, ds, gU int32
	var dt, at, du, gV, gW, gX, gY, dv, gZ, dw, g0, g1, v, dx, g2, g3 int32
	var bl, bm, dy, dz, dA, dB, dC, w, Q, dD, g4, x, dE, j, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, au, dP, dQ, dR, dS, dT, g5, bn int32
	var g6, ac, dU, dV, g7, g8, g9, dW, r, ha, dX, hb, dY, hc, hd, k int32
	var dZ, d0, d1, d2, he, bo, hf, ad, d3, d4, hg, hh, hi, d5, y, hj int32
	var hk, bp, bq, d6, d7, d8, d9, ea, R, eb, z, hl, ec, hm, A, ed int32
	var S, ee, ef, eg, eh, ei, ej, ek, el, br, em, en, eo, ep, hn, ho int32
	var bs, bt, eq, er, es, et, B, eu, T, ev, hp, C, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, av, eI, eJ, eK, eL, bu, bv, bw int32
	var bx, by, bz, bA, D, aw, bB, eM, eN, eO, bC, eP, eQ, eR, eS, eT int32
	var eU, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bD, aM int32
	var aN, aO, U, aP, aQ, aR, aS, aT, aU, e9, fa, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, ae, bN, bO, af, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var fb, fc, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, fd, fe, E, ag, F, ah, G, a5, H, I int32
	var J, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, b7 int32
	var b8, ft, ai, aj, ak, fu, fv, K, L, fw, fx, fy, fz, s, a6, fA int32
	var fB, al int32
	var hq int64
	_, _, _, _, _, _ = fI, fL, fO, gh, gQ, gX
	b9 = 0
	fC = m.G0
	b = fC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	fD = m.G1
	hq = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hq
	if l3 == b9 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto a
	}
	if a7 == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap + 74764
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap + 122704
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, ap+122245, b+64)
	a = m.M
a:
	fy = m.G1
	Fn8890(m, fy+74707, 1780, fy+2197)
	a = m.M
	al = 0
d:
	m.G0 = b + 144
	return al
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		al = s
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fA {
		al = s
		goto d
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fB
	if fB != 0 {
		al = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	al = s
	goto d
B:
	s = 0
	goto b
C:
	fz = m.G1
	Fn8890(m, fz+74707, 1781, fz+2197)
	a = m.M
	goto B
av:
	fP = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[77])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cg == 0 {
		goto aw
	}
	fR = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, ao, cf)
	a = m.M
	g = fR
ax:
	if g == 0 {
		goto C
	}
	fT = m.G5
	if g != fT {
		goto ay
	}
	fU = m.G1
	fV = m.G10
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+61584)
	a = m.M
	fX = m.G5
	ch = 0
	cR = fX
	cS = ch
	cT = ch
	cU = 1781
az:
	eW = 0
	eX = cR
	eY = cS
	eZ = cT
	e0 = cU
aA:
	e1 = 0
	e2 = e1
	e3 = e1
	e4 = eW
	e5 = eX
	e6 = eY
	e7 = eZ
	e8 = e0
aB:
	bD = 0
	aM = e2
	aN = e3
	aO = e4
	U = e5
	aP = e6
	aQ = e7
	aR = bD
	aS = e8
	aT = bD
	aU = bD
g:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		goto D
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	bE = aM
	bF = aN
	bG = aO
	bH = aP
	bI = aR
	bJ = aQ
	bK = aS
	bL = aT
	bM = aU
aC:
	ae = 0
	if bG == ae {
		bX = bE
		bY = bF
		bZ = bH
		b0 = bI
		b1 = bJ
		b2 = ae
		b3 = bK
		b4 = bL
		b5 = bM
		b6 = ae
		goto aD
	}
	bN = bE
	bO = bF
	af = bG
	bP = ae
	bQ = bH
	bR = bI
	bS = bJ
	bT = ae
	bU = bK
	bV = bL
	bW = bM
E:
	fb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fc
	if fc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	bX = bN
	bY = bO
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
	b5 = bW
	b6 = bP
aD:
	if bX == 0 {
		E = bY
		ag = bZ
		F = b0
		ah = b1
		G = b2
		a5 = b3
		H = b4
		I = b5
		J = b6
		goto h
	}
	aV = bX
	aW = bY
	aX = bZ
	aY = b0
	aZ = b1
	a0 = b2
	a1 = b3
	a2 = b4
	a3 = b5
	a4 = b6
aE:
	fd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fd {
		E = aW
		ag = aX
		F = aY
		ah = aZ
		G = a0
		a5 = a1
		H = a2
		I = a3
		J = a4
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fe
	if fe != 0 {
		E = aW
		ag = aX
		F = aY
		ah = aZ
		G = a0
		a5 = a1
		H = a2
		I = a3
		J = a4
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	E = aW
	ag = aX
	F = aY
	ah = aZ
	G = a0
	a5 = a1
	H = a2
	I = a3
	J = a4
h:
	if G == 0 {
		goto i
	}
	ff = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ff {
		goto i
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fg
	if fg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto j
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fi
	if fi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if H == 0 {
		goto k
	}
	fj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fj {
		goto k
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fk
	if fk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if I == 0 {
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fn {
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fo
	if fo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fp {
		goto n
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fq
	if fq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	fr = m.G1
	Fn8890(m, fr+74707, a5, fr+2197)
	a = m.M
	fs = 0
	if ag != 0 {
		ai = fs
		aj = ag
		ak = ah
		goto o
	}
	K = fs
	L = ah
p:
	if L == 0 {
		s = K
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fw {
		s = K
		goto b
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fx
	if fx != 0 {
		s = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = K
	goto b
aF:
	if t == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ao != 0 {
		goto av
	}
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 20686
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, cc+61685, b)
	a = m.M
	goto C
z:
	if l2 != 1 {
		goto au
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cb + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	a9 = an
	goto q
A:
	fE = m.G1
	fF = Fn8994(m, l3, l1+l2<<2, b+128, b+124, l2, a7, fE+74764)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fF < 0 {
		goto aF
	}
	if l2 != 0 {
		a9 = t
		goto q
	}
	if t != 0 {
		a9 = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 74764
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 122704
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, am+122245, b+96)
	a = m.M
	goto a
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	goto A
aw:
	fS = m.Env.PyObject_GetAttr(m, ao, cf)
	a = m.M
	g = fS
	goto ax
o:
	fu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fu {
		K = ai
		L = ak
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fv
	if fv != 0 {
		K = ai
		L = ak
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	K = ai
	L = ak
	goto p
r:
	ft = m.G1
	Fn8890(m, ft+74707, b7, ft+2197)
	a = m.M
	ai = 0
	aj = e
	ak = b8
	goto o
s:
	b7 = 1782
	b8 = 0
	goto r
e:
	eV = 0
	bN = aE
	bO = aF
	af = aG
	bP = eV
	bQ = e
	bR = aH
	bS = aI
	bT = aJ
	bU = aK
	bV = aL
	bW = eV
	goto E
f:
	aE = ax
	aF = ay
	aG = az
	aH = 0
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	goto e
G:
	ax = eP
	ay = eQ
	az = eR
	aA = eS
	aB = eT
	aC = eU
	aD = 0
	goto f
H:
	bC = 0
	eP = bC
	eQ = bC
	eR = eM
	eS = eN
	eT = bC
	eU = eO
	goto G
I:
	eM = d
	eN = c
	eO = 1787
	goto H
J:
	bB = 0
	ax = bB
	ay = bB
	az = d
	aA = c
	aB = bB
	aC = 1789
	aD = f
	goto f
K:
	eW = d
	eX = j
	eY = e
	eZ = c
	e0 = 1795
	goto aA
L:
	aw = 0
	aM = aw
	aN = aw
	aO = d
	U = j
	aP = e
	aQ = c
	aR = k
	aS = 1796
	aT = aw
	aU = aw
	goto g
M:
	D = 0
	if bw == D {
		bE = bu
		bF = D
		bG = bv
		bH = bx
		bI = D
		bJ = by
		bK = bz
		bL = bA
		bM = D
		goto aC
	}
	aM = bu
	aN = D
	aO = bv
	U = bw
	aP = bx
	aQ = by
	aR = D
	aS = bz
	aT = bA
	aU = D
	goto g
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	cX = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[79])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[80])))
	gw = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gv, be, gw)
	a = m.M
	if Y == 0 {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		o = Y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY + 1
	o = Y
O:
	gA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[81])))
	gB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if c2 == 0 {
		goto aK
	}
	gC = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, o, c1)
	a = m.M
	f = gC
aL:
	c3 = 1787
	if f != 0 {
		goto aM
	}
	c4 = 0
	eP = c4
	eQ = o
	eR = d
	eS = c
	eT = c4
	eU = c3
	goto G
ay:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fZ = m.G9
	if fY != fZ {
		goto aN
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if f0 != 1 {
		goto aO
	}
	e = g
c:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[78])))
	f4 = m.Env.PyDict_SetItem(m, e, f3, a9)
	a = m.M
	if f4 < 0 {
		goto aP
	}
	cp = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[79])))
	ba = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[80])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f5, ba, f6)
	a = m.M
	if V == 0 {
		goto aQ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		l = V
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cq + 1
	l = V
P:
	ga = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[82])))
	gb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cu == 0 {
		goto aR
	}
	gc = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, l, ct)
	a = m.M
	h = gc
aS:
	if h != 0 {
		goto aT
	}
	eM = l
	eN = 0
	eO = 1782
	goto H
Q:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = co
	goto c
aU:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		e = ar
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		e = ar
		goto c
	}
	co = ar
	goto Q
R:
	as = 0
	bu = as
	bv = as
	bw = g
	bx = as
	by = as
	bz = 1781
	bA = cl
	goto M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	f1 = m.G9
	ar = Fn8876(m, f1, b+132, -2147483647)
	a = m.M
	if ar != 0 {
		goto aU
	}
	cl = ck
	goto R
aO:
	aq = m.Env.PyDict_Copy(m, g)
	a = m.M
	if aq == 0 {
		cl = 0
		goto R
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		e = aq
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj == 0 {
		co = aq
		goto Q
	}
	e = aq
	goto c
t:
	gr = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[83])))
	gs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cQ == 0 {
		goto aV
	}
	gt = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, n, cP)
	a = m.M
	d = gt
aW:
	if d != 0 {
		goto aI
	}
	cR = n
	cS = e
	cT = c
	cU = 1786
	goto az
aP:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto S
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cO = m.G1
	Fn8890(m, cO+74707, 1781, cO+2197)
	a = m.M
	goto B
aQ:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aX
	}
	f7 = m.G13
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cr, f8)
	a = m.M
	if f9 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cs = Fn8893(m, ba)
	a = m.M
	if cs == 0 {
		goto s
	}
	l = cs
	goto P
aR:
	gd = m.Env.PyObject_GetAttr(m, l, ct)
	a = m.M
	h = gd
	goto aS
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto T
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	ge = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ge == 0 {
		cx = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx + 66233
		gf = m.G11
		gg = *(*int32)(unsafe.Add(a, uint32(gf)))
		gh = m.Env.PyErr_Format(m, gg, cx+61685, b+16)
		a = m.M
		u = 0
		aV = h
		aW = u
		aX = e
		aY = u
		aZ = u
		a0 = u
		a1 = 1783
		a2 = u
		a3 = u
		a4 = u
		goto aE
	}
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gj = m.G27
	if gi == gj {
		goto aY
	}
	W = h
	cC = b + 132
	cD = -2147483646
	O = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	gk = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gk
	c = Fn8876(m, W, cC, cD)
	a = m.M
	if O == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if c == 0 {
		goto s
	}
	cI = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[79])))
	bd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[80])))
	gm = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bd, gm)
	a = m.M
	if X == 0 {
		goto a0
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		n = X
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	n = X
	goto t
aY:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cy + 1
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cz + 1
a2:
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	W = bb
	cC = b + 128
	cD = 3
	O = bc
	goto aZ
a0:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto W
	}
	gn = m.G13
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cK, gp)
	a = m.M
	if gq != 0 {
		goto a3
	}
	b7 = 1786
	b8 = c
	goto r
W:
	cL = Fn8893(m, bd)
	a = m.M
	if cL != 0 {
		n = cL
		goto t
	}
	b7 = 1786
	b8 = c
	goto r
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aV:
	gu = m.Env.PyObject_GetAttr(m, n, cP)
	a = m.M
	d = gu
	goto aW
aJ:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto a4
	}
	gx = m.G13
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cZ, gy)
	a = m.M
	if gz == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	c0 = Fn8893(m, be)
	a = m.M
	if c0 == 0 {
		goto I
	}
	o = c0
	goto O
aK:
	gD = m.Env.PyObject_GetAttr(m, o, c1)
	a = m.M
	f = gD
	goto aL
aM:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	c7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[79])))
	bf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[80])))
	gF = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bf, gF)
	a = m.M
	if Z == 0 {
		goto a5
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		p = Z
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8 + 1
	p = Z
Y:
	gJ = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[84])))
	gK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dc == 0 {
		goto a6
	}
	gL = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, p, db)
	a = m.M
	i = gL
a7:
	if i != 0 {
		goto a8
	}
	aa = 0
	bN = aa
	bO = aa
	af = d
	bP = p
	bQ = e
	bR = aa
	bS = c
	bT = aa
	bU = 1789
	bV = f
	bW = aa
	goto E
a5:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto a9
	}
	gG = m.G13
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, c9, gH)
	a = m.M
	if gI == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	da = Fn8893(m, bf)
	a = m.M
	if da == 0 {
		goto J
	}
	p = da
	goto Y
a6:
	gM = m.Env.PyObject_GetAttr(m, p, db)
	a = m.M
	i = gM
	goto a7
a8:
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	gN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if gN == 0 {
		df = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = df + 66233
		gO = m.G11
		gP = *(*int32)(unsafe.Add(a, uint32(gO)))
		gQ = m.Env.PyErr_Format(m, gP, df+61685, b+32)
		a = m.M
		bg = 0
		aE = bg
		aF = bg
		aG = d
		aH = i
		aI = c
		aJ = bg
		aK = 1789
		aL = f
		goto e
	}
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G27
	if gR == gS {
		goto ba
	}
	dk = -2147483647
	dl = b + 132
	P = 0
	ab = i
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	gT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gT
	bj = Fn8876(m, ab, dl, dk)
	a = m.M
	if P == 0 {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto v
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto aa
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	bk = 0
	if bj != 0 {
		goto bc
	}
	dq = 0
	ax = bk
	ay = dq
	az = d
	aA = c
	aB = dq
	aC = 1789
	aD = f
	goto f
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dg + 1
bd:
	dh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dh {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dh + 1
be:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	dk = 2
	dl = b + 128
	P = bi
	ab = bh
	goto bb
bc:
	q = m.Env.PyList_New(m, int32(2))
	a = m.M
	if q == 0 {
		ax = bk
		ay = bj
		az = d
		aA = c
		aB = 0
		aC = 1788
		aD = f
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bj
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		dt = dr
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
	gU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dt = gU
bf:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = c
	at = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if at != 0 {
		goto bg
	}
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du + 20686
	gV = m.G11
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, du+61685, b+48)
	a = m.M
bh:
	dx = 0
	aE = bk
	aF = dx
	aG = d
	aH = q
	aI = c
	aJ = dx
	aK = 1792
	aL = f
	goto e
bi:
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g3 = m.G27
	if g2 == g3 {
		goto bj
	}
	dC = b + 132
	w = 0
	Q = f
	dD = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	g4 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[85])))
	if x == 0 {
		dP = v
		dQ = q
		dR = w
		dS = Q
		goto bl
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dE + 1
bm:
	j = m.Env.PyObject_Vectorcall(m, Q, dC, dD, x)
	a = m.M
	if w == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dH {
		goto ac
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	if dI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto ad
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto ae
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto af
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	if j != 0 {
		goto bn
	}
	au = 0
	dP = au
	dQ = au
	dR = au
	dS = au
bl:
	aE = 0
	aF = dP
	aG = d
	aH = dQ
	aI = c
	aJ = dR
	aK = c3
	aL = dS
	goto e
bg:
	gY = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[86])))
	gZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dw == 0 {
		goto bo
	}
	g0 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, at, dv)
	a = m.M
	v = g0
bp:
	if v != 0 {
		goto bi
	}
	goto bh
bo:
	g1 = m.Env.PyObject_GetAttr(m, at, dv)
	a = m.M
	v = g1
	goto bp
bj:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dy {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dy + 1
bq:
	dz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dz + 1
br:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto ag
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	if dB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	dC = b + 128
	w = bm
	Q = bl
	dD = 2
	goto bk
bn:
	dT = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[79])))
	bn = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[80])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bn, g6)
	a = m.M
	if ac == 0 {
		goto bs
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		r = ac
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU + 1
	r = ac
ah:
	ha = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[87])))
	hb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dY == 0 {
		goto bt
	}
	hc = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, r, dX)
	a = m.M
	k = hc
bu:
	dZ = 1795
	if k != 0 {
		goto bv
	}
	e2 = 0
	e3 = r
	e4 = d
	e5 = j
	e6 = e
	e7 = c
	e8 = dZ
	goto aB
bs:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bw
	}
	g7 = m.G13
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dV, g8)
	a = m.M
	if g9 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dW = Fn8893(m, bn)
	a = m.M
	if dW == 0 {
		goto K
	}
	r = dW
	goto ah
bt:
	hd = m.Env.PyObject_GetAttr(m, r, dX)
	a = m.M
	k = hd
	goto bu
bv:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	d2 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[79])))
	bo = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[88])))
	hf = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, he, bo, hf)
	a = m.M
	if ad == 0 {
		goto bx
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d3 {
		y = ad
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3 + 1
	y = ad
aj:
	hj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hk = m.G27
	if hj == hk {
		goto by
	}
	ea = b + 128 | 4
	R = k
	eb = -2147483647
	z = 0
bz:
	hl = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	ec = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hm
	A = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[90])))
	if A == 0 {
		em = y
		en = R
		eo = z
		goto bA
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ed + 1
bB:
	S = m.Env.PyObject_Vectorcall(m, R, ea, eb, A)
	a = m.M
	if z == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	eg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	ei = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ei {
		goto al
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ej
	if ej != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		goto am
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	if S != 0 {
		goto bC
	}
	br = 0
	em = br
	en = br
	eo = br
bA:
	ep = 0
	aM = ep
	aN = em
	aO = d
	U = j
	aP = e
	aQ = c
	aR = en
	aS = dZ
	aT = ep
	aU = eo
	goto g
bx:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bD
	}
	hg = m.G13
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, d4, hh)
	a = m.M
	if hi == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	d5 = Fn8893(m, bo)
	a = m.M
	if d5 == 0 {
		goto L
	}
	y = d5
	goto aj
by:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < d6 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = d6 + 1
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < d7 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = d7 + 1
bF:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	ea = b + 128
	R = bp
	eb = 2
	z = bq
	goto bz
bC:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ho = m.G27
	if hn == ho {
		goto bG
	}
	B = 0
	eu = b + 128 | 4
	T = d
	ev = -2147483648
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	hp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[91])))
	if C == 0 {
		eI = B
		eJ = T
		eK = j
		eL = S
		goto bI
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ew + 1
bJ:
	ex = m.Env.PyObject_Vectorcall(m, T, eu, ev, C)
	a = m.M
	if B == 0 {
		goto y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eE {
		goto aq
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eF
	if eF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	if ex != 0 {
		ai = ex
		aj = e
		ak = c
		goto o
	}
	av = 0
	eI = av
	eJ = av
	eK = av
	eL = av
bI:
	bu = eI
	bv = eJ
	bw = eK
	bx = e
	by = c
	bz = 1786
	bA = eL
	goto M
bG:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eq {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eq + 1
bK:
	er = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < er {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = er + 1
bL:
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto as
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	B = bt
	eu = b + 128
	T = bs
	ev = 1
	goto bH
}
func Fn9162(m *base.Module, l0 int32) int32 {
	a := m.M
	var do, d, dp, aY, dq, dr, ds, aZ, a0, ac, aq, a1, a2, a3, a4, a5 int32
	var a6, ar, dt, du, dv, dw, as, a7, at, a8, dx, a9, au, dy, ba, dz int32
	var bb, bc, bd, be, bf, bg, bh, av, i, P, bi, bj, aw, dA, dB, C int32
	var ad, y, dC, dD, bk, bl, dE, bm, bn, ax, Q, dF, dG, ay, ae, az int32
	var aA, af, ag, aB, ah, aC, aD, dH, bo, bp, ai, dI, aj, bq, br, dJ int32
	var bs, bt, dK, R, bu, dL, bv, dM, bw, dN, bx, dO, by, bz, bA, aE int32
	var aF, aG, dP, dQ, dR, bB, dS, bC, dT, bD, dU, dV, bE, S, bF, bG int32
	var bH, bI, dW, dX, bJ, dY, dZ, aH, d0, bK, d1, d2, d3, aI, d4, d5 int32
	var d6, d7, aJ, d8, d9, bL, ea, eb, s, aK, ec, ed, ee, ef, ak, eg int32
	var eh, D, bM, ei, ej, ek, bN, bO, E, el, em, en, eo, ep, F, T int32
	var eq, er, es, et, aL, bP, G, eu, ev, ew, bQ, bR, bS, bT, bU, bV int32
	var ex, o, ey, z, bW, ez, bX, H, eA, eB, eC, bY, bZ, b0, b1, aM int32
	var eD, eE, eF, p, b2, b3, al, b4, I, eG, eH, eI, b5, b6, J, eJ int32
	var eK, eL, b7, b8, b9, ca, cb, eM, q, cc, cd, am, ce, K, eN, eO int32
	var eP, cf, cg, L, eQ, eR, eS, ch, ci, cj, ck, eT, eU, r, eV, eW int32
	var eX, eY, cl, cm, cn, co, cp, cq, eZ, e0, A, cr, e1, cs, N, e2 int32
	var e3, e4, ct, cu, cv, cw, e5, e6, t, e7, cx, e8, cy, e9, fa, B int32
	var cz, cA, fb, fc, cB, fd, cC, cD, cE, h, aN, cF, fe, ff, fg, cG int32
	var fh, fi, fj, U, fk, fl, fm, fn, u, fo, V, cH, cI, fp, fq, fr int32
	var cJ, cK, cL, aO, cM, fs, ft, fu, aP, cN, fv, fw, fx, W, fy, fz int32
	var fA, fB, v, fC, X, cO, fD, fE, fF, cP, cQ, cR, l, an, cS, fG int32
	var fH, fI, cT, fJ, fK, fL, cU, fM, fN, fO, Y, fP, fQ, fR, fS, w int32
	var fT, Z, cV, cW, fU, fV, fW, cX, cY, n, cZ, ao, c0, fX, fY, fZ int32
	var c1, c2, f0, f1, f2, aQ, c3, f3, f4, f5, aa, f6, f7, f8, f9, x int32
	var ga, ab, c4, gb, gc, gd, c5, c6, O, c7, ge, gf, gg, c8, c9, f int32
	var g, e, da, db, j, k, aR, dc, dd, de, aS, aT, df, dg, gh, gi int32
	var gj, aU, aV, dh, di, b, c, gk, dj, gl, gm, aW, dk, ap, gn, dl int32
	var dm, gp, gq, gr, gs, gt, gu, dn, aX int32
	var gv, gw, gx int64
	_, _, _, _, _ = dx, fo, fC, fT, ga
	do = m.G0
	d = do - 256
	m.G0 = d
	dp = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[92])))
	if aY == 0 {
		goto O
	}
	if aY != l0 {
		goto P
	}
	aX = 0
m:
	m.G0 = d + 256
	return aX
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
Q:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92]))) = l0
	ac = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[93]))) = ac
	aq = 0
	if ac != 0 {
		goto R
	}
	b = aq
	c = 1
a:
	gk = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[92])))
	if dj == 0 {
		goto S
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[93])))
	if b^1|base.B2i32(gm == 0) != 0 {
		ap = dj
		goto T
	}
	aW = m.G1
	Fn9173(m, aW+24418, c, aW+2124)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[92])))
	if dk == 0 {
		goto e
	}
	ap = dk
T:
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[92]))) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dl {
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm
	if dm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
e:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[92])))
	if gu != 0 {
		goto U
	}
	dn = -1
V:
	aX = dn
	goto m
P:
	dq = m.G1
	dr = m.G6
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+118366)
	a = m.M
	aX = -1
	goto m
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
W:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[94]))) = a3
	if a3 == 0 {
		b = aq
		c = 1
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[95]))) = a5
	if a5 == 0 {
		b = aq
		c = 1
		goto a
	}
	a6 = 0
	ar = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[92])))
	du = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	dv = m.Env.PyObject_SetAttrString(m, dt, ar+93996, du)
	a = m.M
	if !(a6 <= dv) {
		b = a6
		c = 1
		goto a
	}
	dw = m.G7
	as = *(*int32)(unsafe.Add(a, uint32(dw)))
	if as&-65536 == 51314688 {
		goto X
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(as) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(as)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at + 24423
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at + 53884
	a8 = d + 48
	dx = m.Env.PyOS_snprintf(m, a8, int32(200), at+71310, d+a7)
	a = m.M
	a9 = 1
	au = 0
	dy = m.Env.PyErr_WarnEx(m, au, a8, a9)
	a = m.M
	if dy < au {
		b = au
		c = a9
		goto a
	}
X:
	ba = 0
	dz = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[96]))) = bb
	if bb == 0 {
		b = ba
		c = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+122704, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[97]))) = be
	if be == 0 {
		b = bc
		c = 1
		goto a
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyUnicode_FromStringAndSize(m, bg+122704, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[98]))) = bh
	if bh == 0 {
		b = bf
		c = 1
		goto a
	}
	av = 0
	i = m.Env.PyBytes_FromStringAndSize(m, av, int32(1412))
	a = m.M
	if i == av {
		b = av
		c = 1
		goto a
	}
	P = i + 16
	bi = 0
	bj = bi
	aw = bi
Y:
	dA = m.G1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+648656+aw))))
	C = bj
	ad = dB | 65280
	y = aw + 1
Z:
	if ad&1 == 0 {
		goto aa
	}
	dC = m.G1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+648656+y))))
	*(*uint8)(unsafe.Add(a, uint32(P+C))) = uint8(dD)
	bk = 1
	af = C + bk
	ag = y + bk
ab:
	if 1412 <= uint32(af) {
		goto ac
	}
	if ad&512 == 0 {
		bj = af
		aw = ag
		goto Y
	}
	C = af
	ad = int32(uint32(ad) >> 1)
	y = ag
	goto Z
ac:
	if ag != 975 {
		goto ad
	}
	aB = 0
	ah = aB
	aC = aB
	aD = aB
ae:
	dH = m.G1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dH+648352+ah))))
	bp = 0
	ai = m.Env.PyUnicode_DecodeUTF8(m, P+aC, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	if ai == bp {
		aj = ai
		goto n
	}
	if uint32(aD) < 12 {
		aj = ai
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj = dI
n:
	if aj != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	b = 0
	c = 1
	goto a
aa:
	bl = y + 2
	dE = m.G1
	bm = dE + 648656 + y
	bn = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	ax = bn & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if bn <= -1 {
		goto ag
	}
	ay = bl
	ae = Q
	az = ax
p:
	aA = ae + 3
	if aA == 0 {
		goto ah
	}
	base.MemoryCopy(m, P+C, P+(C-(az+ae))+-3, aA)
ah:
	af = aA + C
	ag = ay
	goto ab
ag:
	if !(base.I32_extend8_s(Q) < 0) {
		ay = bl
		ae = Q & 31
		az = Q<<2&384 + ax
		goto p
	}
	dF = m.G1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+648656+y+2))))
	ay = y + 3
	ae = dG
	az = Q<<7&16256 + ax
	goto p
ad:
	gh = m.G1
	gi = m.G6
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+70322)
	a = m.M
	aU = 0
	aV = 1
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		b = aU
		c = aV
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		b = aU
		c = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = aU
	c = aV
	goto a
ai:
	dK = m.G1
	R = P + bs
	bu = m.Env.PyBytes_FromStringAndSize(m, R, int32(123))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[99]))) = bu
	if bu == 0 {
		goto f
	}
	dL = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, R+123, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[100]))) = bv
	if bv == 0 {
		goto f
	}
	dM = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, R+125, int32(88))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[101]))) = bw
	if bw == 0 {
		goto f
	}
	dN = m.G1
	bx = m.Env.PyBytes_FromStringAndSize(m, R+213, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[102]))) = bx
	if bx == 0 {
		goto f
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, R+225, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[103]))) = by
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aE = 116
aj:
	aF = 0
	aG = 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+989108+aE)))
	dR = m.Env.PyObject_Hash(m, dQ)
	a = m.M
	if dR == -1 {
		b = aF
		c = aG
		goto a
	}
	bB = aE + 4
	if bB != 428 {
		aE = bB
		goto aj
	}
	dS = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[104]))) = bC
	if bC == 0 {
		b = aF
		c = aG
		goto a
	}
	dT = m.G1
	bD = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[105]))) = bD
	if bD == 0 {
		b = aF
		c = aG
		goto a
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU != 0 {
		goto c
	}
	dV = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	bE = 1
	S = m.Env.PyTuple_Pack(m, bE, d)
	a = m.M
	if S == 0 {
		goto ak
	}
	bF = m.G1
	bG = Fn9163(m, 0, bF+866096, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[106]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		bJ = bG
		goto al
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[106])))
	bJ = dX
al:
	if bJ != 0 {
		goto r
	}
ak:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto r
	}
	b = 1
	c = bE
	goto a
af:
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dJ+989108+ah+116))) = aj
	bs = aC + bo
	bt = aD + 1
	if bt != 73 {
		ah = ah + 4
		aC = bs
		aD = bt
		goto ae
	}
	goto ai
f:
	aS = 0
	aT = 1
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		b = aS
		c = aT
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		b = aS
		c = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = aS
	c = aT
	goto a
c:
	de = 1
	b = de
	c = de
	goto a
r:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto c
	}
	aH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[106])))
	bK = Fn9163(m, d0, aH+866184, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[107]))) = bK
	if bK != 0 {
		goto an
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto c
	}
an:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[108])))
	if d3 == 0 {
		goto ao
	}
	aI = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[109])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[110])))
	d7 = m.Env.PyObject_SetAttr(m, d4, d5, d6)
	a = m.M
	if d7 < 0 {
		goto c
	}
ao:
	aJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aJ == 0 {
		goto c
	}
	d8 = m.G1
	d9 = m.Env.PyDict_GetItemString(m, aJ, d8+24423)
	a = m.M
	if d9 != 0 {
		goto ap
	}
	bL = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[92])))
	eb = m.Env.PyDict_SetItemString(m, aJ, bL+24423, ea)
	a = m.M
	if eb < 0 {
		goto c
	}
ap:
	s = m.G1
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114]))) = s + 989508
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115]))) = s + 989444
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = s + 989420
	ec = Fn9164(m)
	a = m.M
	if ec < 0 {
		goto c
	}
	ed = Fn9165(m)
	a = m.M
	if ed < 0 {
		goto c
	}
	ee = Fn9166(m)
	a = m.M
	if ee < 0 {
		goto c
	}
	ef = Fn9167(m)
	a = m.M
	if ef < 0 {
		goto c
	}
	ak = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[117])))
	D = Fn9168(m, eh, ak, ak)
	a = m.M
	if D == ak {
		goto c
	}
	bM = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[93])))
	ej = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[117])))
	ek = m.Env.PyDict_SetItem(m, ei, ej, D)
	a = m.M
	if 0 <= ek {
		goto aq
	}
	f = ak
	g = 1
	e = D
b:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto ar
	}
	j = g
	k = f
d:
	aR = 1
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		b = aR
		c = j
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	if dd != 0 {
		b = aR
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = aR
	c = j
	goto a
ar:
	b = 1
	c = g
	goto a
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = em
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = en
	gv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = gv
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	F = Fn9168(m, ep, d+48, 6)
	a = m.M
	if F == 0 {
		b = 1
		c = 2
		goto a
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = er
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = es
	gw = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = gw
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = et
	aL = 0
as:
	bP = *(*int32)(unsafe.Add(a, uint32(d+48+aL)))
	G = Fn9169(m, F, bP)
	a = m.M
	if G == 0 {
		goto u
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[93])))
	ew = m.Env.PyDict_SetItem(m, ev, bP, G)
	a = m.M
	if ew < 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	bS = aL + 4
	if bS != 24 {
		aL = bS
		goto as
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	bV = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ex
	o = 1
	ey = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[125])))
	z = Fn9168(m, ey, d+48, o)
	a = m.M
	if z != 0 {
		goto at
	}
	b = o
	c = 4
	goto a
x:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if cn == 0 {
		goto h
	}
	cq = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[127])))
	A = Fn9168(m, e0, d+48, 1)
	a = m.M
	if A != 0 {
		goto au
	}
	b = 1
	c = 9
	goto a
u:
	f = G
	g = 2
	e = F
	goto b
at:
	bW = 4
	ez = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[124])))
	H = Fn9169(m, z, bX)
	a = m.M
	if H == 0 {
		f = 0
		g = bW
		e = z
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[93])))
	eC = m.Env.PyDict_SetItem(m, eB, bX, H)
	a = m.M
	if eC < 0 {
		f = H
		g = bW
		e = z
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aM = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[130])))
	p = Fn9168(m, eF, d+48, 2)
	a = m.M
	if p == 0 {
		b = o
		c = 5
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[129])))
	al = 5
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[128])))
	I = Fn9169(m, p, b4)
	a = m.M
	if I == 0 {
		f = 0
		g = al
		e = p
		goto b
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[93])))
	eI = m.Env.PyDict_SetItem(m, eH, b4, I)
	a = m.M
	if eI < 0 {
		f = I
		g = al
		e = p
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	J = Fn9169(m, p, b3)
	a = m.M
	if J == 0 {
		f = 0
		g = al
		e = p
		goto b
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[93])))
	eL = m.Env.PyDict_SetItem(m, eK, b3, J)
	a = m.M
	if eL < 0 {
		f = J
		g = al
		e = p
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cb = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = gx
	eM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[132])))
	q = Fn9168(m, eM, d+48, 2)
	a = m.M
	if q == 0 {
		b = o
		c = 6
		goto a
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
	am = 6
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[131])))
	K = Fn9169(m, q, ce)
	a = m.M
	if K == 0 {
		f = 0
		g = am
		e = q
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[93])))
	eP = m.Env.PyDict_SetItem(m, eO, ce, K)
	a = m.M
	if eP < 0 {
		f = K
		g = am
		e = q
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto E
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	L = Fn9169(m, q, cd)
	a = m.M
	if L == 0 {
		f = 0
		g = am
		e = q
		goto b
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[93])))
	eS = m.Env.PyDict_SetItem(m, eR, cd, L)
	a = m.M
	if eS < 0 {
		f = L
		g = am
		e = q
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[118])))
	r = Fn9170(m, eU)
	a = m.M
	if r == 0 {
		b = o
		c = 8
		goto a
	}
	eV = m.G22
	if r == eV {
		goto H
	}
	eW = m.G21
	if r == eW {
		goto H
	}
	eX = m.G5
	if r != eX {
		goto av
	}
H:
	eY = m.G22
	cn = base.B2i32(r == eY)
	goto x
av:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cl <= cm {
		cn = cm
		goto x
	}
	f = cl
	g = 8
	e = r
	goto b
h:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[117])))
	t = Fn9170(m, e6)
	a = m.M
	if t != 0 {
		goto aw
	}
	b = o
	c = 11
	goto a
au:
	cr = 9
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[126])))
	N = Fn9169(m, A, cs)
	a = m.M
	if N == 0 {
		f = 0
		g = cr
		e = A
		goto b
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[93])))
	e4 = m.Env.PyDict_SetItem(m, e3, cs, N)
	a = m.M
	if e4 < 0 {
		f = N
		g = cr
		e = A
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto I
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto h
aw:
	e7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[134])))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cy == 0 {
		goto ax
	}
	e9 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, t, cx)
	a = m.M
	B = e9
ay:
	if B != 0 {
		goto az
	}
	f = 0
	g = 11
	e = t
	goto b
ax:
	fa = m.Env.PyObject_GetAttr(m, t, cx)
	a = m.M
	B = fa
	goto ay
az:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[135])))
	cB = 0
	fd = m.Env.PyObject_RichCompare(m, B, fc, cB)
	a = m.M
	cC = Fn9171(m, fd)
	a = m.M
	if !(cB <= cC) {
		j = 11
		k = B
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto K
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	h = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		goto aA
	}
	if h != 0 {
		goto aB
	}
	b = o
	c = 13
	goto a
g:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aC
	}
	b = o
	c = 22
	goto a
L:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto g
aA:
	if h != 0 {
		goto aD
	}
	b = o
	c = 18
	goto a
aB:
	aN = 13
	cF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[136])))
	ff = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[137])))
	fg = m.Env.PyDict_SetItem(m, h, fe, ff)
	a = m.M
	if fg < 0 {
		j = aN
		k = h
		goto d
	}
	cG = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[138])))
	fi = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[139])))
	fj = m.Env.PyDict_SetItem(m, h, fh, fi)
	a = m.M
	if fj < 0 {
		j = aN
		k = h
		goto d
	}
	U = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[141])))
	fm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93])))
	fn = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	u = Fn9172(m, U+866032, fk, fl, fm, fn)
	a = m.M
	if u == 0 {
		j = aN
		k = h
		goto d
	}
	fo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	if V == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cH = 0
	cI = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[93])))
	fq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[140])))
	fr = m.Env.PyDict_SetItem(m, fp, fq, u)
	a = m.M
	if !(cH <= fr) {
		f = cH
		g = 13
		e = u
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK == 0 {
		cR = u
		goto L
	}
	goto g
aD:
	cL = 0
	aO = 18
	cM = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[143])))
	ft = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[119])))
	fu = m.Env.PyDict_SetItem(m, h, fs, ft)
	a = m.M
	if !(cL <= fu) {
		f = cL
		g = aO
		e = h
		goto b
	}
	aP = 0
	cN = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[138])))
	fw = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[119])))
	fx = m.Env.PyDict_SetItem(m, h, fv, fw)
	a = m.M
	if !(aP <= fx) {
		f = aP
		g = aO
		e = h
		goto b
	}
	W = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[141])))
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	fB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	v = Fn9172(m, W+866048, fy, fz, fA, fB)
	a = m.M
	if v == 0 {
		f = aP
		g = aO
		e = h
		goto b
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	if X == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	cO = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[93])))
	fE = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[140])))
	fF = m.Env.PyDict_SetItem(m, fD, fE, v)
	a = m.M
	if !(0 <= fF) {
		j = 18
		k = v
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto g
	}
	cR = v
	goto L
aC:
	an = 22
	cS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[136])))
	fH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[137])))
	fI = m.Env.PyDict_SetItem(m, l, fG, fH)
	a = m.M
	if fI < 0 {
		j = an
		k = l
		goto d
	}
	cT = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[145])))
	fK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[119])))
	fL = m.Env.PyDict_SetItem(m, l, fJ, fK)
	a = m.M
	if fL < 0 {
		j = an
		k = l
		goto d
	}
	cU = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[138])))
	fN = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[146])))
	fO = m.Env.PyDict_SetItem(m, l, fM, fN)
	a = m.M
	if fO < 0 {
		j = an
		k = l
		goto d
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[141])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	w = Fn9172(m, Y+866064, fP, fQ, fR, fS)
	a = m.M
	if w == 0 {
		j = an
		k = l
		goto d
	}
	fT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	if Z == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cV = 0
	cW = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[93])))
	fV = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[147])))
	fW = m.Env.PyDict_SetItem(m, fU, fV, w)
	a = m.M
	if !(cV <= fW) {
		f = cV
		g = 22
		e = w
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = o
		c = 58
		goto a
	}
	cZ = 0
	ao = 58
	c0 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[149])))
	fY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[150])))
	fZ = m.Env.PyDict_SetItem(m, n, fX, fY)
	a = m.M
	if fZ < cZ {
		f = cZ
		g = ao
		e = n
		goto b
	}
	c1 = 0
	c2 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[145])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[119])))
	f2 = m.Env.PyDict_SetItem(m, n, f0, f1)
	a = m.M
	if f2 < c1 {
		f = c1
		g = ao
		e = n
		goto b
	}
	aQ = 0
	c3 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[138])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[146])))
	f5 = m.Env.PyDict_SetItem(m, n, f3, f4)
	a = m.M
	if f5 < aQ {
		f = aQ
		g = ao
		e = n
		goto b
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[141])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[152])))
	x = Fn9172(m, aa+866080, f6, f7, f8, f9)
	a = m.M
	if x == 0 {
		f = aQ
		g = ao
		e = n
		goto b
	}
	ga = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	if ab == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	c4 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[93])))
	gc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[151])))
	gd = m.Env.PyDict_SetItem(m, gb, gc, x)
	a = m.M
	if !(0 <= gd) {
		j = 58
		k = x
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		goto c
	}
	c7 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[93])))
	gf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[153])))
	gg = m.Env.PyDict_SetItem(m, ge, gf, O)
	a = m.M
	if !(0 <= gg) {
		j = 1
		k = O
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c8 {
		goto e
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	if c9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
S:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto e
	}
	gq = m.G1
	gr = m.G3
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	m.Env.PyErr_SetString(m, gs, gq+24418)
	a = m.M
	goto e
U:
	dn = 0
	goto V
}
func Fn9660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, ek, b, el, aO, aP, bi, em, en, G, ax, eo, ep, eq, ay, bj int32
	var i, bk, az, bl, er, bm, bn, aA, es, aB, et, eu, ev, bo, bp, ew int32
	var bq, br, bs, bt, bu, bv, e, c, aQ, aR, bw, ex, bx, ey, by, ez int32
	var eA, s, t, af, bz, bA, bB, bC, eB, eC, eD, eE, eF, eG, eH, f int32
	var bD, bE, bF, eI, eJ, bG, bH, bI, aC, eK, bJ, eL, aD, aS, aE, aF int32
	var bK, d, aG, ag, bL, H, j, eM, eN, bM, eO, aT, bN, aU, bO, bP int32
	var aV, aW, bQ, bR, eP, eQ, eR, bS, bT, bU, bV, eS, bW, eT, bX, eU int32
	var eV, u, bY, eW, bZ, eX, b0, eY, eZ, U, b1, b2, b3, b4, b5, e0 int32
	var b6, e1, aX, e2, ah, b7, b8, e3, e4, e5, b9, k, e6, ca, e7, cb int32
	var e8, e9, v, cc, fa, cd, fb, ce, fc, fd, V, cf, cg, fe, ff, aY int32
	var aZ, ch, ci, cj, ck, cl, W, ai, cm, w, cn, co, cp, cq, cr, cs int32
	var ct, aH, cu, fg, fh, cv, cw, cx, aI, cy, fi, cz, cA, aj, fj, fk int32
	var cB, cC, cD, cE, I, cF, fl, ak, fm, fn, fo, fp, fq, x, cG, cH int32
	var fr, fs, a0, ft, fu, fv, al, cI, cJ, cK, cL, cM, fw, fx, cN, X int32
	var cO, cP, cQ, fy, fz, cR, cS, cT, cU, aJ, cV, fA, cW, cX, am, fB int32
	var fC, cY, cZ, c0, c1, J, c2, fD, an, fE, fF, fG, fH, fI, y, c3 int32
	var c4, fJ, fK, a1, fL, fM, fN, ao, c5, c6, c7, c8, c9, fO, fP, da int32
	var q, db, dc, dd, fQ, fR, fS, fT, de, df, dg, dh, di, aK, a2, dj int32
	var fU, dk, dl, Y, fV, fW, dm, dn, do, dp, D, dq, dr, fX, ap, fY int32
	var fZ, f0, f1, f2, r, ds, dt, f3, f4, a3, f5, f6, f7, aq, du, dv int32
	var dw, dx, dy, a4, a5, f8, f9, dz, Z, dA, dB, ga, gb, a6, dC, dD int32
	var a7, dE, dF, gc, aL, gd, a8, ge, gf, gg, gh, a9, g, dG, dH, K int32
	var dI, dJ, dK, gi, ba, gj, ar, dL, dM, gk, gl, gm, dN, z, gn, gp int32
	var bb, bc, dO, dP, dQ, dR, as, aa, dS, dT, L, dU, dV, dW, dX, gq int32
	var bd, gr, be, dY, dZ, aM, N, O, bf, d0, d1, l, h, n, o, p int32
	var d2, d3, P, Q, R, S, d4, d5, ab, ac, ad, A, B, E, C, d6 int32
	var d7, d8, d9, ae, at, ea, bg, au, av, eb, ec, F, T, ed, ee, aN int32
	var ef, eg, aw int32
	var gs, eh, ei, ej int64
	_, _, _, _, _, _, _, _, _, _ = eq, es, ev, eF, fj, fx, fB, fP, fV, f9
	bh = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	el = m.G1
	gs = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gs
	if l3 == bh {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 5358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB + 122704
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aB+122245, b+16)
	a = m.M
c:
	bv = m.G1
	Fn9512(m, bv+5334, 105, bv+2533)
	a = m.M
	aw = 0
f:
	m.G0 = b + 80
	return aw
e:
	ed = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		aw = F
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		aw = F
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		aw = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aw = F
	goto f
ap:
	ex = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[155])))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if by == 0 {
		goto aq
	}
	ez = m.T0[by].(func(*base.Module, int32, int32) int32)(m, i, bx)
	a = m.M
	s = ez
ar:
	t = 110
	af = 0
	if s != 0 {
		goto as
	}
	bz = 0
	l = bz
	h = c
	n = af
	o = t
	p = bz
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if l == 0 {
		ab = n
		ac = o
		ad = p
		goto g
	}
	P = l
	Q = n
	R = o
	S = p
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d4 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d5
	if d5 != 0 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ab = Q
	ac = R
	ad = S
g:
	if ad != 0 {
		goto at
	}
	ae = ab
	at = ac
i:
	ea = m.G1
	Fn9512(m, ea+5334, at, ea+2533)
	a = m.M
	bg = 0
	if ae == bg {
		F = bg
		T = e
		goto e
	}
	au = ae
	av = bg
D:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		F = av
		T = e
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ec
	if ec != 0 {
		F = av
		T = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	F = av
	T = e
	goto e
m:
	bw = m.G1
	Fn9512(m, bw+5334, aQ, bw+2533)
	a = m.M
	F = 0
	T = aR
	goto e
E:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ap
	}
	aQ = 110
	aR = e
	goto m
F:
	ew = *(*int32)(unsafe.Add(a, uint32(az)+152))
	bq = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, az, 0)
	a = m.M
	if bq != 0 {
		e = bq
		goto E
	}
	br = 105
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		aQ = br
		aR = bs
		goto m
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	aQ = br
	aR = bu
	goto m
au:
	if G == 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
n:
	bk = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[156])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[157])))
	if bl < 1 {
		goto F
	}
	er = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if er != 12 {
		goto F
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[157]))) = bn
	aA = *(*int32)(unsafe.Add(a, uint32(bm+991332+bn<<2)+2992))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	es = m.Env.PyObject_Init(m, aA, az)
	a = m.M
	e = aA
	goto E
z:
	if l2 != 1 {
		goto ao
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	i = ay
	goto n
A:
	em = m.G1
	en = Fn9645(m, l3, l1+l2<<2, b+72, b+68, l2, aO, em+5358)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if en < 0 {
		goto au
	}
	if l2 != 0 {
		i = G
		goto n
	}
	if G != 0 {
		i = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 5358
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 122704
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ax+122245, b+48)
	a = m.M
	goto c
an:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto A
aq:
	eA = m.Env.PyObject_GetAttr(m, i, bx)
	a = m.M
	s = eA
	goto ar
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if B == 0 {
		ae = A
		at = C
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		ae = A
		at = C
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		ae = A
		at = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ae = A
	at = C
	goto i
as:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bB == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 0 {
		goto ay
	}
ax:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = m.G1
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, eC+64768, b)
	a = m.M
	l = s
	h = c
	n = af
	o = t
	p = 0
	goto b
ay:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[158])))
	f = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, s, eH)
	a = m.M
	if f == 0 {
		l = s
		h = c
		n = af
		o = t
		p = 0
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eI = m.G28
	if bF == eI {
		goto az
	}
	eJ = m.G29
	if bF != eJ {
		goto aA
	}
az:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto aB
	}
	d = f
	aG = 0
	ag = 0
o:
	bL = b + 76
	H = aG
	j = 0
aC:
	if ag != 0 {
		goto aD
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G28
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM != eN {
		goto aE
	}
	if bM <= H {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eO+H<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bN < 1073741824 {
		bP = bN
		aV = aT
		goto I
	}
	aW = aT
J:
	dH = H + 1
	K = aW
aF:
	if j == 0 {
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto p
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	dK = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[159])))
	ba = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[160])))
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gi, ba, gj)
	a = m.M
	if ar == 0 {
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		z = ar
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL + 1
	z = ar
K:
	gn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gp = m.G27
	if gn == gp {
		goto aH
	}
	as = z
	aa = 0
	dS = -2147483647
	dT = bL
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	L = Fn9505(m, as, dT, dS)
	a = m.M
	if aa == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto L
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if L != 0 {
		goto aJ
	}
	N = K
	O = 0
k:
	bf = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = d
	h = c
	n = bf
	o = t
	p = O
	goto b
M:
	if 1073741823 < aS {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	bK = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = aD
	aG = aE
	ag = aF
	goto o
aA:
	aC = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aC != 0 {
		goto aK
	}
	l = 0
	h = c
	n = af
	o = t
	p = f
	goto b
aB:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	bI = 0
	aD = f
	aS = bH
	aE = bI
	aF = bI
	goto M
aK:
	eK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	if bJ == 0 {
		l = aC
		h = c
		n = af
		o = t
		p = f
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = aC
	aS = eL
	aE = -1
	aF = bJ
	goto M
aL:
	N = K
	O = L
	goto k
a:
	dG = m.G1
	Fn9512(m, dG+5334, g, dG+2533)
	a = m.M
	au = c
	av = 0
	goto D
aM:
	eW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[161])))
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if b0 == 0 {
		goto aN
	}
	eY = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, u, bZ)
	a = m.M
	U = eY
aO:
	if U != 0 {
		goto aP
	}
	b1 = 0
	l = b1
	h = u
	n = c
	o = 111
	p = b1
	goto b
aQ:
	bY = 0
	if j != 0 {
		N = j
		O = bY
		goto k
	}
	l = d
	h = c
	n = 0
	o = t
	p = bY
	goto b
j:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if j == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	eS = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[155])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bX == 0 {
		goto aR
	}
	eU = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, i, bW)
	a = m.M
	u = eU
aS:
	if u != 0 {
		goto aM
	}
	g = 111
	goto a
aD:
	bQ = m.T0[ag].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bQ != 0 {
		dH = H
		K = bQ
		goto aF
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto j
	}
	eP = m.G18
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn9539(m, bR, eQ)
	a = m.M
	if eR == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
	aW = aV
	goto J
aE:
	if bM <= H {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+H<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		aW = aU
		goto J
	}
	bP = bO
	aV = aU
	goto I
aR:
	eV = m.Env.PyObject_GetAttr(m, i, bW)
	a = m.M
	u = eV
	goto aS
aN:
	eZ = m.Env.PyObject_GetAttr(m, u, bZ)
	a = m.M
	U = eZ
	goto aO
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	e0 = m.G5
	if U == e0 {
		goto l
	}
	b6 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[159])))
	aX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[160])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e1, aX, e2)
	a = m.M
	if ah == 0 {
		goto aT
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b7 {
		k = ah
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7 + 1
	k = ah
Q:
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[155])))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cb == 0 {
		goto aU
	}
	e8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, i, ca)
	a = m.M
	v = e8
aV:
	cc = 112
	if v != 0 {
		goto aW
	}
	A = c
	B = 0
	E = k
	C = cc
	goto d
l:
	cx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[162])))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[163])))
	if cy < 1 {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fi != 16 {
		goto R
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[163]))) = cA
	aj = *(*int32)(unsafe.Add(a, uint32(cz+991332+cA<<2)+3028))
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = eh
	*(*int64)(unsafe.Add(a, uint32(aj))) = eh
	fj = m.Env.PyObject_Init(m, aj, aI)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	I = aj
aX:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
aY:
	fl = m.G2
	ak = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[164])))
	fn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[165])))
	fo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[166])))
	fp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	fq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[168])))
	x = Fn9662(m, fm, fl+5273, fn, I, fo, fp, fq)
	a = m.M
	if x == 0 {
		al = I
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto S
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(fs)
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	if fr == a0 {
		goto aZ
	}
	ft = m.G1
	fu = m.G17
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+54409)
	a = m.M
	cO = a0
a0:
	P = x
	Q = c
	R = 114
	S = cO
	goto h
aT:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto T
	}
	e3 = m.G13
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b8, e4)
	a = m.M
	if e5 != 0 {
		goto a1
	}
	g = 112
	goto a
T:
	b9 = Fn9515(m, aX)
	a = m.M
	if b9 != 0 {
		k = b9
		goto Q
	}
	g = 112
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	e9 = m.Env.PyObject_GetAttr(m, i, ca)
	a = m.M
	v = e9
	goto aV
aW:
	fa = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[161])))
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if ce == 0 {
		goto a2
	}
	fc = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, v, cd)
	a = m.M
	V = fc
a3:
	if V == 0 {
		A = c
		B = v
		E = k
		C = cc
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ff = m.G27
	if fe == ff {
		goto a4
	}
	cl = -2147483647
	W = 0
	ai = k
	cm = bL
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	w = Fn9505(m, ai, cm, cl)
	a = m.M
	if W == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	if w != 0 {
		goto a6
	}
	g = 112
	goto a
a2:
	fd = m.Env.PyObject_GetAttr(m, v, cd)
	a = m.M
	V = fd
	goto a3
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ch {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ch + 1
a7:
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ci + 1
a8:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	cl = 2
	W = aZ
	ai = aY
	cm = b + 72
	goto a5
a6:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct <= aH {
		goto Y
	}
	if aH <= ct>>1 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cu + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+aH<<2))) = w
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto l
Y:
	fh = m.Env.PyList_Append(m, c, w)
	a = m.M
	if fh != -1 {
		goto ba
	}
	P = w
	Q = c
	R = 112
	S = 0
	goto h
Z:
	gd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[169])))
	ge = m.G5
	if a8 == ge {
		goto bb
	}
	gf = m.G5
	if aL != gf {
		goto bc
	}
bb:
	gg = m.Env.PyNumber_Add(m, a8, aL)
	a = m.M
	a9 = gg
bd:
	if a9 != 0 {
		au = c
		av = a9
		goto D
	}
	g = 117
	goto a
u:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = gc
	goto Z
be:
	f8 = m.G5
	f9 = Fn9533(m, r, f8, b+72)
	a = m.M
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(dz)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		goto bf
	}
	A = c
	B = dz
	E = r
	C = 116
	goto d
v:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	g = a4
	goto a
bg:
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[170])))
	cR = m.Env.PyUnicode_Join(m, fz, X)
	a = m.M
	if cR != 0 {
		goto bh
	}
	A = c
	B = 0
	E = X
	C = 114
	goto d
aZ:
	fw = m.G5
	fx = Fn9533(m, x, fw, b+72)
	a = m.M
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(cN)
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		goto bg
	}
	cO = cN
	goto a0
s:
	cI = 114
	cJ = m.G1
	Fn9512(m, cJ+32365, cI, cJ+2533)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		g = cI
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	cM = 114
	if cL != 0 {
		g = cM
		goto a
	}
	a4 = cM
	a5 = al
	goto v
R:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	cB = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if cB != 0 {
		I = cB
		goto aX
	}
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		al = cC
		goto s
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	al = cE
	goto s
bh:
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cR
	cU = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[171])))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[172])))
	if cV < 1 {
		goto ac
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if fA != 16 {
		goto ac
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[172]))) = cX
	am = *(*int32)(unsafe.Add(a, uint32(cW+991332+cX<<2)+3064))
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(am))) = ei
	fB = m.Env.PyObject_Init(m, am, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	J = am
bi:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bj:
	fD = m.G2
	an = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[164])))
	fF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173])))
	fG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[166])))
	fH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[167])))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[168])))
	y = Fn9662(m, fE, fD+5274, fF, J, fG, fH, fI)
	a = m.M
	if y == 0 {
		ao = J
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fK)
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	if fJ == a1 {
		goto bk
	}
	fL = m.G1
	fM = m.G17
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+54409)
	a = m.M
	db = a1
bl:
	P = y
	Q = c
	R = 115
	S = db
	goto h
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	fQ = m.G22
	if q == fQ {
		goto af
	}
	fR = m.G21
	if q == fR {
		goto af
	}
	fS = m.G5
	if q != fS {
		goto bn
	}
af:
	fT = m.G22
	df = base.B2i32(q == fT)
bo:
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	if df == 0 {
		goto u
	}
	di = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[174])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[175])))
	if dj < 1 {
		goto ah
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if fU != 20 {
		goto ah
	}
	dk = m.G1
	dl = dj + -1
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[175]))) = dl
	Y = *(*int32)(unsafe.Add(a, uint32(dk+991332+dl<<2)+3100))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(Y))) = ej
	fV = m.Env.PyObject_Init(m, Y, aK)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	D = Y
bp:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dr + 1
br:
	fX = m.G2
	ap = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[164])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[176])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[166])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[167])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[168])))
	r = Fn9662(m, fY, fX+5275, fZ, D, f0, f1, f2)
	a = m.M
	if r == 0 {
		aq = D
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(f4)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if f3 == a3 {
		goto be
	}
	f5 = m.G1
	f6 = m.G17
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+54409)
	a = m.M
	A = c
	B = a3
	E = r
	C = 116
	goto d
bk:
	fO = m.G5
	fP = Fn9533(m, y, fO, b+72)
	a = m.M
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(da)
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q != 0 {
		goto bm
	}
	db = da
	goto bl
w:
	c5 = 115
	c6 = m.G1
	Fn9512(m, c6+32365, c5, c6+2533)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		g = c5
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	c9 = 115
	if c8 == 0 {
		a4 = c9
		a5 = ao
		goto v
	}
	g = c9
	goto a
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cY = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cY != 0 {
		J = cY
		goto bi
	}
	cZ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < c0 {
		ao = cZ
		goto w
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 + 1
	ao = c1
	goto w
bn:
	de = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= de {
		df = de
		goto bo
	}
	ab = c
	ac = 115
	ad = q
	goto g
x:
	du = 116
	dv = m.G1
	Fn9512(m, dv+32365, du, dv+2533)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		g = du
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	dy = 116
	if dx != 0 {
		g = dy
		goto a
	}
	a4 = dy
	a5 = aq
	goto v
ah:
	fW = *(*int32)(unsafe.Add(a, uint32(aK)+152))
	dm = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aK, 0)
	a = m.M
	if dm != 0 {
		D = dm
		goto bp
	}
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		aq = dn
		goto x
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	aq = dp
	goto x
bf:
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto aj
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[170])))
	a6 = m.Env.PyUnicode_Join(m, gb, Z)
	a = m.M
	if a6 == 0 {
		P = Z
		Q = c
		R = 116
		S = 0
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	dE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dE {
		aL = a6
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dF
	if dF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto u
bc:
	gh = m.Env.PyUnicode_Concat(m, a8, aL)
	a = m.M
	a9 = gh
	goto bd
aG:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	gk = m.G13
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dM, gl)
	a = m.M
	if gm != 0 {
		goto bs
	}
	N = K
	O = 0
	goto k
al:
	dN = Fn9515(m, ba)
	a = m.M
	if dN != 0 {
		z = dN
		goto K
	}
	N = K
	O = 0
	goto k
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO + 1
bt:
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	as = bb
	aa = bc
	dS = 2
	dT = b + 72
	goto aI
aJ:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gq <= bd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd + 1
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gr+bd<<2))) = L
	aM = 0
y:
	if aM == 0 {
		H = dH
		j = K
		goto aC
	}
	goto aL
bv:
	be = m.Env.PyList_Append(m, c, L)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		aM = be
		goto y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		aM = be
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aM = be
	goto y
at:
	A = ab
	B = 0
	E = ad
	C = ac
	goto d
}
func Fn10923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d2, b, bi, d3, aj, bj, aJ, bk, aK, bl, aL, d4, d5, aM, bm, aN int32
	var bn, ak, d6, d7, d8, aO, d9, ea, bo, aP, aQ, bp, eb, bq, br, aR int32
	var L, N, ec, ed, ee, ef, bs, h, t, V, eg, bt, eh, ei, ej, aS int32
	var bu, ek, el, bv, em, bw, bx, by, bz, z, bA, bB, en, eo, aT, aU int32
	var bC, bD, ep, al, am, W, aV, aW, bE, bF, aX, x, bG, bH, an, l int32
	var n, i, eq, d, bI, bJ, bK, j, bL, bM, X, er, aY, A, es, bN int32
	var aZ, bO, a0, bP, et, B, p, q, eu, ev, ew, bQ, ex, ey, c, Y int32
	var ez, eA, eB, bR, bS, bT, eC, bU, eD, bV, eE, eF, k, bW, bX, eG int32
	var eH, eI, O, bY, a1, bZ, b0, b1, r, b2, b3, eJ, eK, Z, eL, eM int32
	var a2, eN, eO, eP, b4, u, eQ, eR, eS, eT, eU, eV, a3, b5, b6, b7 int32
	var b8, b9, eW, a4, eX, aa, ca, eY, ab, eZ, e0, cb, e1, e2, e3, cc int32
	var a5, C, e4, cd, e5, ce, e6, e7, v, a6, cf, cg, ch, e8, e9, P int32
	var ac, ci, cj, a7, a8, ck, cl, D, ao, ap, aq, cm, fa, ar, cn, co int32
	var cp, cq, Q, fb, cr, fc, cs, fd, fe, ct, cu, cv, cw, a9, ff, fg int32
	var fh, cx, w, fi, fj, fk, fl, fm, fn, ba, cy, cz, cA, cB, fo, bb int32
	var fp, ad, cC, cD, fq, fr, fs, cE, bc, E, ft, cF, fu, cG, fv, fw int32
	var s, as, cH, cI, fx, fy, at, bd, cJ, cK, cL, cM, ae, F, cN, cO int32
	var fz, fA, y, cP, cQ, cR, cS, cT, cU, cV, cW, be, fB, cX, af, fC int32
	var cY, fD, fE, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, bf, da int32
	var fF, db, fG, fH, o, dc, dd, fI, fJ, au, de, bg, df, dg, dh, di int32
	var dj, fK, bh, fL, fM, dk, dl, dm, dn, do, dp, dq, e, f, g, dr int32
	var av, ds, dt, du, dv, dw, dx, G, H, I, J, K, dy, dz, aw, ax int32
	var ay, az, aA, aB, dA, dB, dC, dD, dE, dF, ag, aC, dG, dH, aD, dI int32
	var dJ, dK, dL, dM, R, S, T, U, dN, dO, dP, dQ, dR, dS, aE, dT int32
	var dU, aF, dV, dW, ah, aG, fN, fO, fP, aH, dX, dY, aI, dZ, d0, d1 int32
	var ai int32
	var fQ int64
	_, _, _ = d8, ej, fP
	d2 = m.G0
	b = d2 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	fQ = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fQ
	if l3 == 0 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto L
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto M
	case 2:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 55781
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 27185
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+122245, b+16)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	d1 = m.G1
	Fn10771(m, d1+55752, 197, d1+2309)
	a = m.M
	ai = 0
f:
	m.G0 = b + 112
	return ai
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dX {
		goto e
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dY
	if dY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 55781
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 27185
	fN = m.G10
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aG+122245, b+48)
	a = m.M
	goto d
at:
	ah = L + 2
	goto b
au:
	ah = L + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	eg = m.G5
	if t != eg {
		goto av
	}
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 19817
	eh = m.G4
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bt+122409, b)
	a = m.M
	aS = 0
	aw = V
	ax = aS
	ay = 201
	az = aS
	aA = aS
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	dC = aw
	dD = az
	dE = ax
	dF = ay
	ag = aA
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if ag == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dK {
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dL
	if dL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	dM = m.G1
	Fn10771(m, dM+55752, dF, dM+2309)
	a = m.M
	R = dC
	S = dD
	T = 0
	U = dE
N:
	if R == 0 {
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto t
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == 0 {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto w
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dU
	if dU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		ai = T
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		ai = T
		goto f
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW
	if dW != 0 {
		ai = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ai = T
	goto f
O:
	bo = (2 - l2) & 3
	if bo == 0 {
		aR = l2
		goto ax
	}
	aP = l2
	aQ = b + 72 + l2<<2
	bp = bo
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eb == 0 {
		ah = aP
		goto b
	}
	bq = aP + 1
	br = bp + -1
	if br != 0 {
		aP = bq
		aQ = aQ + 4
		bp = br
		goto ay
	}
	aR = bq
ax:
	if uint32(l2+1) < 3 {
		goto g
	}
	L = aR
	N = b + 72 + aR<<2
az:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if ec == 0 {
		ah = L
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if ed != 0 {
		goto aA
	}
	ah = L + 1
	goto b
aq:
	aO = 0
	d9 = m.G1
	ea = Fn10889(m, l3, bj, b+80, aO, b+72, l2, aj, d9+55781, aO)
	a = m.M
	if ea < aO {
		goto d
	}
	goto O
L:
	if l2 != 2 {
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	goto g
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bl + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = 0
	d4 = m.G1
	d5 = Fn10889(m, l3, bj, b+80, aL, b+72, l2, aj, d4+55781, aL)
	a = m.M
	if d5 < aL {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	goto M
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if ee == 0 {
		goto at
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if ef == 0 {
		goto au
	}
	bs = L + 4
	if bs != 2 {
		L = bs
		N = N + 16
		goto az
	}
	goto g
av:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ek = m.G9
	el = m.G1
	if bu == ek {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[179])))
	em = m.G33
	if bu != em {
		goto aG
	}
aF:
	bw = m.Env.PyDict_Size(m, t)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		W = t
		aV = bw
		aW = 1
		goto P
	}
	by = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + by
	W = t
	aV = bw
	aW = by
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	if W != 0 {
		x = W
		bG = aV
		bH = aW
		goto Q
	}
	bE = 201
	bF = 0
aH:
	aX = 0
	dC = aX
	dD = aX
	dE = aX
	dF = bE
	ag = bF
	goto aw
Q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	l = an
	n = an
	i = an
h:
	eq = Fn10920(m, x, bG, b+108, b+104, b+100, bH)
	a = m.M
	switch eq + 1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == bK {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(X)+92))
	aY = er
aK:
	A = *(*int32)(unsafe.Add(a, uint32(aY)))
	if A == 0 {
		goto aL
	}
	es = m.G5
	if A != es {
		goto aM
	}
aL:
	bN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if bN != 0 {
		aY = bN
		goto aK
	}
	aZ = 0
	B = aZ
	p = aZ
	q = aZ
aN:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+87)))
	if ev&16 == 0 {
		goto R
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bQ == 0 {
		goto R
	}
	ex = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, h, d)
	a = m.M
	c = ex
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	if c != 0 {
		goto aP
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn10924(m, X, eA)
	a = m.M
	if eB != 0 {
		goto aQ
	}
	e = i
	f = 203
	g = Y
a:
	dr = *(*int32)(unsafe.Add(a, uint32(X)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = B
	if av == 0 {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dt
	if dt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto A
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if q == 0 {
		G = d
		H = e
		I = f
		J = j
		K = g
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		G = d
		H = e
		I = f
		J = j
		K = g
		goto i
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		G = d
		H = e
		I = f
		J = j
		K = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	G = d
	H = e
	I = f
	J = j
	K = g
i:
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dy {
		aw = G
		ax = H
		ay = I
		az = J
		aA = K
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		aw = G
		ax = H
		ay = I
		az = J
		aA = K
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aw = G
	ax = H
	ay = I
	az = J
	aA = K
	goto o
S:
	x = z
	bG = 0
	bH = bz
	goto Q
aG:
	if bv == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bz = 0
	z = m.Env.PyObject_VectorcallMethod(m, bv, b+80, int32(-2147483647), bz)
	a = m.M
	if z != 0 {
		goto aS
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	bE = 201
	bF = bA
	goto aH
j:
	W = al
	aV = am
	aW = 0
	goto P
aR:
	ep = m.Env.PyObject_GetIter(m, t)
	a = m.M
	al = ep
	am = 0
	goto j
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	en = m.G29
	if bB == en {
		goto S
	}
	eo = m.G28
	if bB == eo {
		goto S
	}
	aT = m.Env.PyObject_GetIter(m, z)
	a = m.M
	aU = 0
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		al = aT
		am = aU
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		al = aT
		am = aU
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	al = aT
	am = aU
	goto j
T:
	e = c
	f = 214
	g = dq
	goto a
aI:
	G = l
	H = i
	I = 201
	J = n
	K = 0
	goto i
aJ:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto U
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		R = l
		S = n
		T = dn
		U = i
		goto N
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	R = l
	S = n
	T = dp
	U = i
	goto N
aM:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bP + 1
aU:
	et = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	p = a0
	q = et
	goto aN
R:
	ey = m.Env.PyObject_GetAttr(m, h, d)
	a = m.M
	c = ey
	goto aO
V:
	l = d
	n = j
	i = dk
	goto h
aQ:
	bf = m.G1
	Fn10771(m, bf+55752, 203, bf+2309)
	a = m.M
	Fn10917(m, X, b+100, b+104, b+96)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[180])))
	fF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if db == 0 {
		goto aV
	}
	fG = m.T0[db].(func(*base.Module, int32, int32) int32)(m, h, da)
	a = m.M
	o = fG
aW:
	dc = 207
	if o != 0 {
		goto aX
	}
	e = i
	f = dc
	g = Y
	goto a
aP:
	if i == 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	eC = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[181])))
	eD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bV == bT {
		goto aY
	}
	eE = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, h, bU)
	a = m.M
	k = eE
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	bW = 209
	if k != 0 {
		goto a0
	}
	e = c
	f = bW
	g = 0
	goto a
aY:
	eF = m.Env.PyObject_GetAttr(m, h, bU)
	a = m.M
	k = eF
	goto aZ
a0:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
a1:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	O = m.Env.PyObject_VectorcallMethod(m, eI, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY < 1073741824 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	if O == r {
		e = c
		f = bW
		g = r
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if c != O {
		goto a3
	}
	eJ = m.Env.PyObject_SetAttr(m, h, d, j)
	a = m.M
	if eJ != -1 {
		goto D
	}
	e = c
	f = 210
	g = r
	goto a
a2:
	a1 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b0 = a1
a5:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto C
a4:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto C
	}
	b0 = bZ
	goto a5
D:
	if p == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c6 {
		goto F
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c7
	if c7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if q == 0 {
		l = d
		n = j
		i = c
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		l = d
		n = j
		i = c
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		l = d
		n = j
		i = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dk = c
	goto V
a3:
	eK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[183])))
	eL = m.G5
	if Z != eL {
		goto a6
	}
	eM = m.G5
	if d != eM {
		goto k
	}
G:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[184])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[185])))
	eX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a4, eX)
	a = m.M
	if aa == b8 {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	C = aa
a9:
	e4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[186])))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if ce == 0 {
		goto ba
	}
	e6 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, C, cd)
	a = m.M
	v = e6
bb:
	a6 = 212
	if v == 0 {
		e = c
		f = a6
		g = r
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e9 = m.G27
	if e8 == e9 {
		goto bc
	}
	D = v
	ao = ch
	ap = -2147483646
	aq = b + 84
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	cm = 0
	fa = Fn10758(m, D, aq, ap, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fa
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == cm {
		goto I
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cn {
		goto I
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = co
	if co != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q != 0 {
		goto bd
	}
	e = c
	f = a6
	g = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto D
Z:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto c
aa:
	ft = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[186])))
	fu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cG == 0 {
		goto be
	}
	fv = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, E, cF)
	a = m.M
	s = fv
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	as = 214
	if s == 0 {
		e = c
		f = as
		g = r
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	fx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fy = m.G27
	if fx == fy {
		goto bg
	}
	ae = s
	F = 0
	cN = -2147483646
	cO = b + 80 | 4
bh:
	fz = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	fA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	if y == 0 {
		e = c
		f = as
		g = F
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cP + 1
bi:
	cQ = m.Env.PyObject_Vectorcall(m, ae, cO, cN, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	if F == 0 {
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cV {
		goto ad
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW
	if cW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	if cQ == be {
		e = c
		f = as
		g = be
		goto a
	}
	fB = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[188])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if cY == 0 {
		goto bj
	}
	fD = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, h, cX, af)
	a = m.M
	cZ = fD
bk:
	c0 = 0
	if cZ < c0 {
		e = c
		f = as
		g = c0
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto c
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto c
	}
	c3 = af
	goto Z
bl:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto ae
	}
	fq = m.G13
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cD, fr)
	a = m.M
	if fs != 0 {
		goto bm
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	dq = cE
	goto T
bn:
	e = c
	f = cx
	g = 0
	goto a
l:
	cB = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[184])))
	bb = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[185])))
	fp = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bb, fp)
	a = m.M
	if ad == 0 {
		goto bl
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	E = ad
	goto aa
af:
	if cA == 0 {
		goto D
	}
	goto l
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if ba < 0 {
		goto bn
	}
	cA = ba
	goto af
bp:
	fn = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ba = fn
	goto ag
bq:
	if d == ab {
		goto l
	}
	fm = m.Env.PyUnicode_Equal(m, d, ab)
	a = m.M
	cA = base.B2i32(fm != 0)
	goto af
m:
	cx = 213
	w = m.Env.PyObject_RichCompare(m, d, ab, int32(2))
	a = m.M
	if w == 0 {
		e = c
		f = cx
		g = r
		goto a
	}
	fi = m.G22
	if w == fi {
		goto ai
	}
	fj = m.G21
	if w == fj {
		goto ai
	}
	fk = m.G5
	if w != fk {
		goto bp
	}
ai:
	fl = m.G22
	ba = base.B2i32(w == fl)
	goto ag
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G25
	if a9 == ff {
		goto m
	}
	fg = m.G24
	if a9 != fg {
		goto bs
	}
	if d == ab {
		goto l
	}
	goto m
ba:
	e7 = m.Env.PyObject_GetAttr(m, C, cd)
	a = m.M
	v = e7
	goto bb
bt:
	e = c
	f = 212
	g = r
	goto a
a7:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aj
	}
	e1 = m.G13
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cb, e2)
	a = m.M
	if e3 != 0 {
		goto bu
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	e = c
	f = 212
	g = cc
	goto a
bv:
	e = c
	f = b4
	g = 0
	goto a
bw:
	eY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[188])))
	eZ = m.G5
	if ab != eZ {
		goto br
	}
	e0 = m.G5
	if d != e0 {
		goto m
	}
	goto l
ak:
	if b7 == 0 {
		goto bw
	}
	goto G
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto am
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	if a3 < 0 {
		goto bv
	}
	b7 = a3
	goto ak
bx:
	eV = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	a3 = eV
	goto al
by:
	if d == Z {
		goto G
	}
	eU = m.Env.PyUnicode_Equal(m, d, Z)
	a = m.M
	b7 = base.B2i32(eU != 0)
	goto ak
k:
	b4 = 211
	u = m.Env.PyObject_RichCompare(m, d, Z, int32(2))
	a = m.M
	if u == 0 {
		e = c
		f = b4
		g = r
		goto a
	}
	eQ = m.G22
	if u == eQ {
		goto an
	}
	eR = m.G21
	if u == eR {
		goto an
	}
	eS = m.G5
	if u != eS {
		goto bx
	}
an:
	eT = m.G22
	a3 = base.B2i32(u == eT)
	goto al
a6:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G25
	if a2 == eN {
		goto k
	}
	eO = m.G24
	if a2 != eO {
		goto bz
	}
	if d == Z {
		goto G
	}
	goto k
bz:
	eP = m.G26
	if a2 == eP {
		goto by
	}
	goto k
aj:
	a5 = Fn10774(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	if a5 == 0 {
		goto bt
	}
	C = a5
	goto a9
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bc:
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	ac = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ci + 1
bA:
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj + 1
bB:
	a7 = 3
	a8 = b + 80
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		D = ac
		ao = P
		ap = a7
		aq = a8
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		D = ac
		ao = P
		ap = a7
		aq = a8
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = ac
	ao = P
	ap = a7
	aq = a8
	goto H
bd:
	fb = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[183])))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fc)+76))
	if cs == 0 {
		goto bC
	}
	fd = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, h, cr, Q)
	a = m.M
	ct = fd
bD:
	cu = 0
	if ct < cu {
		e = c
		f = a6
		g = cu
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw == 0 {
		c3 = Q
		goto Z
	}
	goto c
bC:
	fe = m.Env.PyObject_SetAttr(m, h, cr, Q)
	a = m.M
	ct = fe
	goto bD
bs:
	fh = m.G26
	if a9 == fh {
		goto bq
	}
	goto m
ae:
	bc = Fn10774(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	if bc == 0 {
		dq = r
		goto T
	}
	E = bc
	goto aa
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
be:
	fw = m.Env.PyObject_GetAttr(m, E, cF)
	a = m.M
	s = fw
	goto bf
bg:
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cJ + 1
bE:
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto ao
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	ae = at
	F = bd
	cN = 3
	cO = b + 80
	goto bh
bj:
	fE = m.Env.PyObject_SetAttr(m, h, cX, af)
	a = m.M
	cZ = fE
	goto bk
aV:
	fH = m.Env.PyObject_GetAttr(m, h, da)
	a = m.M
	o = fH
	goto aW
aX:
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dd + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	au = m.Env.PyObject_VectorcallMethod(m, fJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto K
	}
	bg = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		dg = bg
		goto bH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto K
	}
	dg = df
bH:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if au == 0 {
		e = i
		f = dc
		g = Y
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10740(m, fK)
	a = m.M
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	fL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10740(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	fM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10740(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	Fn10925(m, X, p, B, q)
	a = m.M
	dk = i
	goto V
}
func Fn11327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eU, b, bO, eV, as, bP, a1, bQ, a2, bR, a3, eW, eX, a4, bS, a5 int32
	var bT, at, eY, eZ, e0, a6, e1, e2, bU, a7, a8, bV, e3, bW, bX, a9 int32
	var O, P, e4, e5, e6, e7, bY, f, i, bZ, e8, b0, e9, b1, fa, fb int32
	var s, fc, b2, fd, b3, fe, ff, l, b4, b5, b6, fg, fh, fi, fj, b7 int32
	var b8, b9, ca, cb, W, fk, fl, w, fm, fn, ba, bb, cc, cd, ce, cf int32
	var cg, ch, X, bc, fo, fp, Y, ci, cj, bd, ck, cl, fq, cm, fr, cn int32
	var fs, ft, n, be, fu, fv, fw, fx, co, cp, cq, cr, cs, ct, Z, cu int32
	var fy, bf, fz, aa, cv, cw, fA, fB, fC, cx, y, cy, fD, cz, cA, cB int32
	var cC, cD, cE, cF, cG, fE, fF, cH, cI, cJ, j, cK, cL, cM, fG, fH int32
	var c, cN, cO, cP, fI, bg, fJ, ab, cQ, cR, fK, fL, fM, cS, t, fN int32
	var fO, bh, bi, cT, cU, cV, cW, Q, ac, cX, cY, cZ, d, c0, c1, c2 int32
	var c3, c4, fP, fQ, c5, c6, au, c7, fR, bj, av, c8, fS, c9, bk, da int32
	var db, ad, fT, fU, fV, fW, dc, dd, de, fX, fY, fZ, aw, df, ax, dg int32
	var bl, dh, di, bm, dj, dk, ae, af, ag, dl, dm, k, dn, do, f0, f1 int32
	var ay, z, dp, f2, R, f3, ah, f4, f5, dq, dr, ds, dt, du, dv, g int32
	var e, h, f6, f7, f8, f9, dw, dx, bn, dy, ga, bo, gb, ai, dz, dA int32
	var gc, gd, ge, dB, u, gf, gg, bp, bq, dC, dD, dE, dF, aj, S, dG int32
	var dH, gh, gi, dI, az, dJ, dK, dL, dM, dN, dO, dP, gj, br, gk, ak int32
	var dQ, dR, gl, gm, gn, dS, v, gp, gq, bs, bt, dT, dU, dV, dW, al int32
	var T, dX, dY, gr, gs, dZ, aA, d0, d1, d2, d3, d4, d5, d6, d7, gt int32
	var gu, aB, d8, d9, ea, eb, ec, ed, bu, aC, bv, ee, ef, gv, gw, gx int32
	var gy, gz, eg, am, an, bw, bx, by, bz, bA, bB, eh, ei, A, B, C int32
	var D, ej, ek, bC, o, p, q, r, el, bD, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, em, en, E, F, G, H, I, eo, ep, eq int32
	var er, es, et, eu, ev, J, K, U, ew, ao, ex, ey, ez, bE, eA, gA int32
	var bF, bG, bH, bI, bJ, bK, bL, eB, aP, aQ, aR, aS, aT, eC, eD, L int32
	var N, aU, aV, eE, eF, eG, eH, x, bM, bN, eI, V, ap, eJ, eK, aW int32
	var eL, eM, aX, eN, eO, aq, aY, gB, gC, gD, aZ, eP, eQ, a0, eR, eS int32
	var eT, ar int32
	var gE int64
	_, _, _, _, _ = e0, fW, fZ, gz, gD
	eU = m.G0
	b = eU - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bO = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	gE = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gE
	if l3 == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto f
	}
	if as == 0 {
		goto w
	}
	bP = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto x
	case 2:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 50052
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 27185
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, at+122245, b+48)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eR {
		goto k
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eS
	if eS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
k:
	eT = m.G1
	Fn11121(m, eT+50025, 594, eT+2982)
	a = m.M
	ar = 0
h:
	m.G0 = b + 128
	return ar
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY + 50052
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY + 27185
	gB = m.G10
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, aY+122245, b+80)
	a = m.M
	goto f
at:
	aq = O + 2
	goto c
au:
	aq = O + 3
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
av:
	e8 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[192])))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b1 == 0 {
		goto aw
	}
	fa = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, b0)
	a = m.M
	s = fa
ax:
	if s != 0 {
		goto ay
	}
	bM = 596
	bN = i
y:
	eI = m.G1
	Fn11121(m, eI+50025, bM, eI+2982)
	a = m.M
	V = 0
	ap = bN
z:
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eL {
		goto l
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eM
	if eM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == 0 {
		ar = V
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eN {
		ar = V
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO
	if eO != 0 {
		ar = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ar = V
	goto h
B:
	bU = (2 - l2) & 3
	if bU == 0 {
		a9 = l2
		goto az
	}
	a7 = l2
	a8 = b + 104 + l2<<2
	bV = bU
aA:
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e3 == 0 {
		aq = a7
		goto c
	}
	bW = a7 + 1
	bX = bV + -1
	if bX != 0 {
		a7 = bW
		a8 = a8 + 4
		bV = bX
		goto aA
	}
	a9 = bW
az:
	if uint32(l2+1) < 3 {
		goto i
	}
	O = a9
	P = b + 104 + a9<<2
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if e4 == 0 {
		aq = O
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if e5 != 0 {
		goto aC
	}
	aq = O + 1
	goto c
aq:
	a6 = 0
	e1 = m.G1
	e2 = Fn11252(m, l3, bP, b+112, a6, b+104, l2, as, e1+50052, a6)
	a = m.M
	if e2 < a6 {
		goto f
	}
	goto B
w:
	if l2 != 2 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	goto i
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = 0
	eW = m.G1
	eX = Fn11252(m, l3, bP, b+112, a3, b+104, l2, as, eW+50052, a3)
	a = m.M
	if eX < a3 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto B
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	goto x
aC:
	e6 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if e6 == 0 {
		goto at
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if e7 == 0 {
		goto au
	}
	bY = O + 4
	if bY != 2 {
		O = bY
		P = P + 16
		goto aB
	}
	goto i
aw:
	fb = m.Env.PyObject_GetAttr(m, f, b0)
	a = m.M
	s = fb
	goto ax
ay:
	fc = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[193])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if b3 == 0 {
		goto aH
	}
	fe = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, s, b2)
	a = m.M
	l = fe
aI:
	if l != 0 {
		goto aJ
	}
	b4 = 0
	cz = s
	cA = b4
	cB = b4
	cC = 596
aK:
	cD = 0
	an = cz
	bw = cD
	bx = cA
	by = cB
	bz = cD
	bA = i
	bB = cC
C:
	eh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eh {
		goto D
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ei
	if ei != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	aD = bw
	aE = bx
	aF = bz
	aG = by
	aH = bA
	aI = bB
E:
	if aE == 0 {
		E = aD
		F = aF
		G = aG
		H = aH
		I = aI
		goto m
	}
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	aO = aI
aL:
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		E = aJ
		F = aL
		G = aM
		H = aN
		I = aO
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = en
	if en != 0 {
		E = aJ
		F = aL
		G = aM
		H = aN
		I = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	E = aJ
	F = aL
	G = aM
	H = aN
	I = aO
m:
	if E == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if F == 0 {
		J = G
		K = H
		U = I
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		J = G
		K = H
		U = I
		goto d
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		J = G
		K = H
		U = I
		goto d
	}
	es = F
	et = G
	eu = H
	ev = I
aM:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	J = et
	K = eu
	U = ev
d:
	ew = m.G1
	Fn11121(m, ew+50025, U, ew+2982)
	a = m.M
	ao = 0
	if J == ao {
		V = ao
		ap = K
		goto z
	}
	ex = ao
	ey = ao
	ez = ao
	bE = J
	eA = K
aN:
	gA = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = ex
	bG = ey
	bH = ez
	bI = gA
	bJ = bE
	bK = 0
	bL = eA
aO:
	if 1073741823 < bI {
		goto F
	}
	eB = bI + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eB
	if eB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	if bF == 0 {
		L = bG
		N = bH
		aU = bK
		aV = bL
		goto o
	}
	aP = bF
	aQ = bG
	aR = bH
	aS = bK
	aT = bL
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		L = aQ
		N = aR
		aU = aS
		aV = aT
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		L = aQ
		N = aR
		aU = aS
		aV = aT
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	L = aQ
	N = aR
	aU = aS
	aV = aT
o:
	if N == 0 {
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto p
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eF
	if eF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if L == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	V = aU
	ap = aV
	goto z
aH:
	ff = m.Env.PyObject_GetAttr(m, s, b2)
	a = m.M
	l = ff
	goto aI
b:
	bM = x
	bN = i
	goto y
G:
	bD = 0
	aJ = bD
	aK = Z
	aL = bD
	aM = bD
	aN = i
	aO = 598
	goto aL
a:
	el = m.G1
	Fn11121(m, el+50025, r, el+2982)
	a = m.M
	ex = o
	ey = p
	ez = q
	bE = c
	eA = j
	goto aN
r:
	bC = 0
	o = bC
	p = bC
	q = bC
	r = 600
	goto a
e:
	ej = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ej {
		J = B
		K = C
		U = D
		goto d
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ek
	if ek != 0 {
		J = B
		K = C
		U = D
		goto d
	}
	es = A
	et = B
	eu = C
	ev = D
	goto aM
H:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cM + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[194])))
	c = m.Env.PyObject_VectorcallMethod(m, fH, b+112, int32(-2147483646), int32(0))
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if c != 0 {
		goto aR
	}
	bM = 599
	bN = j
	goto y
aS:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cG + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cH = m.Env.PyObject_VectorcallMethod(m, fF, b+112, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto K
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if cH == 0 {
		x = be
		goto b
	}
	j = cH
	goto H
aU:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	j = Z
	goto H
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	fg = m.G22
	if l == fg {
		goto N
	}
	fh = m.G21
	if l == fh {
		goto N
	}
	fi = m.G5
	if l != fi {
		goto aV
	}
N:
	fj = m.G22
	b9 = base.B2i32(l == fj)
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if b9 != 0 {
		goto aX
	}
	W = 597
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[196])))
	w = Fn11106(m, fl)
	a = m.M
	if w == 0 {
		x = W
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = m.G27
	if fm == fn {
		goto aY
	}
	cg = b + 116
	ch = -2147483647
	X = w
	bc = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fp
	Y = Fn11107(m, X, cg, ch, 0)
	a = m.M
	Fn11087(m, bc)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	if Y == 0 {
		x = W
		goto b
	}
	bd = 0
	Fn11156(m, Y, bd, bd, bd)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ck {
		x = W
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	if cl != 0 {
		x = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	x = W
	goto b
aV:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if b7 <= b8 {
		b9 = b8
		goto aW
	}
	A = l
	B = b7
	C = i
	D = 596
	goto e
aX:
	fq = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[198])))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cn == 0 {
		goto a0
	}
	fs = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, f, cm)
	a = m.M
	n = fs
a1:
	be = 598
	if n == 0 {
		x = be
		goto b
	}
	fu = m.G22
	if n == fu {
		goto Q
	}
	fv = m.G21
	if n == fv {
		goto Q
	}
	fw = m.G5
	if n != fw {
		goto a2
	}
Q:
	fx = m.G22
	cr = base.B2i32(n == fx)
a3:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if cr == 0 {
		goto aS
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		x = be
		goto b
	}
	cu = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[199])))
	bf = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[200])))
	fz = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fy, bf, fz)
	a = m.M
	if aa == 0 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		y = aa
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv + 1
	y = aa
S:
	cy = 0
	fD = m.Env.PyDict_SetItem(m, Z, y, i)
	a = m.M
	if cy <= fD {
		goto aU
	}
	cz = y
	cA = Z
	cB = cy
	cC = 598
	goto aK
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cd + 1
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cg = b + 112
	ch = 2
	X = ba
	bc = bb
	goto aZ
a0:
	ft = m.Env.PyObject_GetAttr(m, f, cm)
	a = m.M
	n = ft
	goto a1
a2:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if co <= cp {
		cr = cp
		goto a3
	}
	cq = 0
	aD = cq
	aE = n
	aF = co
	aG = cq
	aH = i
	aI = 598
	goto E
a4:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto a7
	}
	fA = m.G13
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cw, fB)
	a = m.M
	if fC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cx = Fn11124(m, bf)
	a = m.M
	if cx == 0 {
		goto G
	}
	y = cx
	goto S
aR:
	cP = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[199])))
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[201])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fI, bg, fJ)
	a = m.M
	if ab == 0 {
		goto a8
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		t = ab
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ + 1
	t = ab
U:
	fN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fO = m.G27
	if fN == fO {
		goto a9
	}
	Q = 0
	ac = t
	cX = b + 116
	cY = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	cZ = 0
	d = Fn11107(m, ac, cX, cY, cZ)
	a = m.M
	if Q == cZ {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto V
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	if d == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = m.G29
	if c4 == fP {
		goto bb
	}
	fQ = m.G28
	if c4 != fQ {
		goto bc
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c5 != 3 {
		ad = c5
		goto W
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		bj = c6
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c7 + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = fR
bd:
	av = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c8 {
		c9 = bj
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c8 + 1
	fS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = fS
be:
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	if da <= 1073741823 {
		di = au
		bm = bk
		dj = av
		dk = da
		goto X
	}
	ae = au
	af = bk
	ag = av
Y:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		g = ae
		e = af
		h = ag
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm == 0 {
		ds = ae
		dt = af
		du = ag
		dv = d
		goto Z
	}
	g = ae
	e = af
	h = ag
j:
	f6 = m.G22
	if e == f6 {
		goto aa
	}
	f7 = m.G21
	if e == f7 {
		goto aa
	}
	f8 = m.G5
	if e != f8 {
		goto bf
	}
aa:
	f9 = m.G22
	dx = base.B2i32(e == f9)
bg:
	if dx == 0 {
		goto bh
	}
	bn = 0
	Fn11156(m, e, bn, bn, bn)
	a = m.M
	o = g
	p = e
	q = h
	r = 602
	goto a
a8:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bi
	}
	fK = m.G13
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cR, fL)
	a = m.M
	if fM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cS = Fn11124(m, bg)
	a = m.M
	if cS == 0 {
		goto r
	}
	t = cS
	goto U
a9:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cT {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cT + 1
bj:
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cU + 1
bk:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	Q = bi
	ac = bh
	cX = b + 112
	cY = 3
	goto ba
t:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto ac
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ef
	if ef != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	gv = Fn11275(m)
	a = m.M
	if gv != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	gw = m.G1
	gx = m.G17
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+52540, b+32)
	a = m.M
bl:
	eg = 600
	am = 0
	if z == am {
		aD = am
		aE = aC
		aF = am
		aG = c
		aH = j
		aI = eg
		goto E
	}
	an = z
	bw = am
	bx = aC
	by = c
	bz = am
	bA = j
	bB = eg
	goto C
Z:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	g = ds
	e = dt
	h = du
	goto j
bc:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bm
	}
	A = d
	B = c
	C = j
	D = 600
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(bm))) = dk + 1
	ae = di
	af = bm
	ag = dj
	goto Y
bn:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = df + 1
bo:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dg + 1
bp:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= dh {
		ae = aw
		af = bl
		ag = ax
		goto Y
	}
	di = aw
	bm = bl
	dj = ax
	dk = dh
	goto X
W:
	if ad < 4 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fT = m.G1
	fU = m.G17
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+122329, b)
	a = m.M
	A = d
	B = c
	C = j
	D = 600
	goto e
bb:
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if db == 3 {
		goto bn
	}
	ad = db
	goto W
bq:
	dc = 600
	if ad < 0 {
		A = d
		B = c
		C = j
		D = dc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	dd = m.G1
	if ad == 1 {
		goto br
	}
	de = 27185
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd + de
	fX = m.G17
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, dd+52540, b+16)
	a = m.M
	A = d
	B = c
	C = j
	D = dc
	goto e
br:
	de = 122704
	goto bs
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto ad
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	z = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if z == 0 {
		dp = 0
		bu = f0 + 27185
		aC = dp
		bv = dp
		goto t
	}
	f2 = m.G1
	R = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if R == 0 {
		bu = f2 + 122704
		aC = 0
		bv = 1
		goto t
	}
	f3 = m.G1
	ah = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ah == 0 {
		bu = f3 + 27185
		aC = R
		bv = 2
		goto t
	}
	f4 = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f5 = Fn11276(m, f4, 3)
	a = m.M
	if !(0 <= f5) {
		an = z
		bw = ah
		bx = R
		by = c
		bz = k
		bA = j
		bB = 600
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		g = z
		e = ah
		h = R
		goto j
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		g = z
		e = ah
		h = R
		goto j
	}
	ds = z
	dt = ah
	du = R
	dv = k
	goto Z
bf:
	dw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dw {
		dx = dw
		goto bg
	}
	o = g
	p = e
	q = h
	r = 601
	goto a
bh:
	dy = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[199])))
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[202])))
	gb = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bo, gb)
	a = m.M
	if ai == 0 {
		goto bt
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		u = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz + 1
	u = ai
ae:
	gf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gg = m.G27
	if gf == gg {
		goto bu
	}
	aj = u
	S = 0
	dG = b + 112 | 4
	dH = -2147483645
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gi
	dI = 0
	az = Fn11107(m, aj, dG, dH, dI)
	a = m.M
	if S == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	dL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dL {
		goto af
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dM
	if dM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	if az != 0 {
		goto bw
	}
	o = g
	p = e
	q = h
	r = 603
	goto a
bt:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto ag
	}
	gc = m.G13
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dA, gd)
	a = m.M
	if ge != 0 {
		goto bx
	}
	o = g
	p = e
	q = h
	r = 603
	goto a
ag:
	dB = Fn11124(m, bo)
	a = m.M
	if dB != 0 {
		u = dB
		goto ae
	}
	o = g
	p = e
	q = h
	r = 603
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bu:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dC {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dC + 1
by:
	dD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dD + 1
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto ah
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dF
	if dF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	aj = bp
	S = bq
	dG = b + 112
	dH = 4
	goto bv
bw:
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto ai
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ai:
	dP = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[199])))
	br = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[202])))
	gk = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gj, br, gk)
	a = m.M
	if ak == 0 {
		goto bA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dQ {
		v = ak
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ + 1
	v = ak
aj:
	gp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gq = m.G27
	if gp == gq {
		goto bB
	}
	al = v
	T = 0
	dX = b + 112 | 4
	dY = -2147483645
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gs
	dZ = 0
	aA = Fn11107(m, al, dX, dY, dZ)
	a = m.M
	if T == dZ {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d2 {
		goto ak
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d3
	if d3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	if aA != 0 {
		goto bD
	}
	o = g
	p = e
	q = h
	r = 604
	goto a
bA:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto al
	}
	gl = m.G13
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dR, gm)
	a = m.M
	if gn != 0 {
		goto bE
	}
	o = g
	p = e
	q = h
	r = 604
	goto a
al:
	dS = Fn11124(m, br)
	a = m.M
	if dS != 0 {
		v = dS
		goto aj
	}
	o = g
	p = e
	q = h
	r = 604
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bB:
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dT + 1
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dU + 1
bG:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	al = bs
	T = bt
	dX = b + 112
	dY = 4
	goto bC
bD:
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		goto an
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d5
	if d5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d6 + 1
bH:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d7
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, gu, b+112, int32(-2147483647), d7)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if aB == 0 {
		o = g
		p = e
		q = h
		r = 605
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		goto ap
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(ec <= 1073741823) {
		aP = g
		aQ = e
		aR = h
		aS = c
		aT = j
		goto aP
	}
	ed = ec + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	bF = g
	bG = e
	bH = h
	bI = ed
	bJ = c
	bK = c
	bL = j
	goto aO
}
func Fn11329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, aO, es, al, bs, aP, bt, aQ, bu, aR, bv, aS, et, eu, aT int32
	var ev, ew, ex, ey, am, ez, eA, eB, aU, eC, eD, bw, bx, aV, aW, eE int32
	var aX, aY, G, H, eF, eG, eH, eI, by, x, bz, eJ, eK, eL, eM, eN int32
	var y, bA, eO, A, eP, eQ, eR, bB, eS, bC, bD, bE, bF, eT, aZ, eU int32
	var P, bG, bH, eV, eW, eX, bI, l, eY, eZ, a0, a1, bJ, bK, bL, bM int32
	var bN, Q, I, bO, bP, an, bQ, bR, bS, bT, bU, bV, J, e0, bW, e1 int32
	var bX, e2, e3, c, ao, bY, ap, e4, e5, e, bZ, b0, b1, b2, e6, a2 int32
	var e7, R, b3, b4, e8, e9, fa, b5, n, fb, fc, a3, a4, b6, b7, b8 int32
	var b9, ca, cb, K, S, fd, fe, cc, aq, cd, ce, cf, cg, ar, ch, ci int32
	var cj, ff, a5, fg, T, ck, cl, fh, fi, fj, cm, o, fk, fl, a6, a7 int32
	var cn, co, cp, cq, cr, cs, L, U, fm, fn, ct, as, cu, cv, cw, cx int32
	var a8, cy, cz, fo, cA, fp, cB, fq, fr, g, cC, fs, ft, cD, cE, cF int32
	var cG, cH, at, cI, fu, cJ, fv, a9, au, av, aw, cK, ax, d, V, fw int32
	var cL, j, f, k, fx, fy, cM, fz, ba, cN, bb, cO, bc, cP, bd, cQ int32
	var cR, fA, fB, fC, cS, cT, cU, h, B, cV, cW, cX, fD, be, fE, W int32
	var cY, cZ, fF, fG, fH, c0, p, fI, c1, c2, i, c3, c4, c5, c6, c7 int32
	var fJ, bf, fK, X, c8, c9, da, fL, fM, fN, bg, fO, bh, Y, db, dc int32
	var dd, de, fP, bi, fQ, Z, df, dg, fR, fS, fT, dh, q, fU, fV, bj int32
	var bk, di, dj, dk, dl, N, dm, aa, dn, do, ay, dp, dq, dr, ds, dt int32
	var du, z, dv, fW, bl, fX, ab, dw, dx, fY, fZ, f0, dy, r, f1, f2 int32
	var bm, bn, dz, dA, dB, dC, O, ac, dD, dE, dF, az, dG, dH, dI, dJ int32
	var dK, dL, bo, aA, aB, ad, aC, aD, dM, dN, C, D, E, F, dO, dP int32
	var bp, bq, s, t, u, v, w, dQ, dR, br, dS, dT, dU, dV, dW, dX int32
	var dY, aE, ae, af, ag, ah, ai, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, aF, d9, ea, aG, eb, ec, aH, ed, ee, aI, ef, eg, aj, aJ, f3 int32
	var f4, f5, aK, eh, ei, aL, ej, ek, aM, el, em, aN, en, eo, ep, ak int32
	var eq, f6, f7 int64
	_, _, _, _ = ey, eB, eN, f5
	er = m.G0
	b = er - 144
	m.G0 = b
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eq
	aO = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	f6 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f7
	if l3 == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto b
	}
	if al == 0 {
		goto J
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 22410
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am + 27185
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, am+122245, b+16)
	a = m.M
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aL == 0 {
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ej {
		goto i
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ek
	if ek != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aM == 0 {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = em
	if em != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < en {
		goto k
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eo
	if eo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
k:
	ep = m.G1
	Fn11121(m, ep+22383, 632, ep+2982)
	a = m.M
	ak = 0
f:
	m.G0 = b + 144
	return ak
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ei
	if ei != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ + 22410
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ + 27185
	f3 = m.G10
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aJ+122245, b+64)
	a = m.M
	goto b
ay:
	aj = H + 2
	goto d
az:
	aj = H + 3
	goto d
aA:
	aj = l2 + aW
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x != 0 {
		goto aB
	}
	bz = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 22410
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bz+107563, b+48)
	a = m.M
	goto b
M:
	bw = 3
	bx = l2 & bw
	if bx == bw {
		aY = l2
		goto aC
	}
	aV = b + 128 + l2<<2
	aW = 0
aD:
	eE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eE == 0 {
		goto aA
	}
	aX = aW + 1
	if bx^aX != 3 {
		aV = aV + 4
		aW = aX
		goto aD
	}
	aY = l2 + aX
aC:
	if uint32(l2) < 3 {
		goto l
	}
	G = b + 128 + aY<<2
	H = aY
aE:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if eF == 0 {
		aj = H
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eG != 0 {
		goto aF
	}
	aj = H + 1
	goto d
av:
	aU = 0
	eC = m.G1
	eD = Fn11252(m, l3, bs, b+96, aU, b+128, l2, al, eC+22410, aU)
	a = m.M
	if eD < aU {
		goto b
	}
	goto M
J:
	if l2 != 3 {
		goto ax
	}
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 22410
	ev = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, aT+107563, b)
	a = m.M
	goto b
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = 0
	et = m.G1
	eu = Fn11252(m, l3, bs, b+96, aS, b+128, l2, al, et+22410, aS)
	a = m.M
	if eu < aS {
		goto b
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto M
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bu {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bu + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	goto K
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	goto L
aF:
	eH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eH == 0 {
		goto ay
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eI == 0 {
		goto az
	}
	by = H + 4
	if by != 3 {
		G = G + 16
		H = by
		goto aE
	}
	goto l
aB:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bA + 1
aJ:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eP = m.G5
	eQ = m.G21
	eR = m.G22
	bB = base.B2i32(x == eR) | (base.B2i32(x == eQ) | base.B2i32(x == eP))
	if bB != 1 {
		goto aK
	}
	eS = m.G22
	bE = base.B2i32(x == eS)
aL:
	if bE != 0 {
		goto aM
	}
	J = y
m:
	e0 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[210])))
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if bX == 0 {
		goto aN
	}
	e2 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, A, bW)
	a = m.M
	c = e2
aO:
	if c != 0 {
		goto aP
	}
	ao = 0
	s = ao
	t = ao
	u = 637
	v = ao
	w = ao
a:
	dS = J
	dT = s
	dU = t
	dV = u
	dW = v
	dX = w
aQ:
	dY = m.G1
	Fn11121(m, dY+22383, dV, dY+2982)
	a = m.M
	aE = dS
	ae = dT
	af = dU
	ag = 0
	ah = dW
	ai = dX
aR:
	if ah == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aG == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI == 0 {
		ak = ag
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ef {
		ak = ag
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eg
	if eg != 0 {
		ak = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ak = ag
	goto f
O:
	br = 0
	dS = y
	dT = br
	dU = dQ
	dV = dR
	dW = br
	dX = br
	goto aQ
aK:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if bC <= bD {
		bE = bD
		goto aL
	}
	dQ = bC
	dR = 633
	goto O
u:
	dQ = 0
	dR = 635
	goto O
aM:
	bF = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[199])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[211])))
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eT, aZ, eU)
	a = m.M
	if P == 0 {
		goto aS
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		l = P
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	l = P
P:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G27
	if eY == eZ {
		goto aT
	}
	bN = b + 100
	Q = l
	I = 0
	bO = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	bP = 0
	an = Fn11107(m, Q, bN, bO, bP)
	a = m.M
	if I == bP {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if an == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		J = an
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		J = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = an
	goto m
aS:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aV
	}
	eV = m.G13
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, bH, eW)
	a = m.M
	if eX == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bI = Fn11124(m, aZ)
	a = m.M
	if bI == 0 {
		goto u
	}
	l = bI
	goto P
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bJ + 1
aW:
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	bN = b + 96
	Q = a0
	I = a1
	bO = 2
	goto aU
aN:
	e3 = m.Env.PyObject_GetAttr(m, A, bW)
	a = m.M
	c = e3
	goto aO
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ap = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[194])))
	e = m.Env.PyObject_VectorcallMethod(m, e5, b+96, int32(-2147483646), ap)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if e == 0 {
		b1 = 0
		s = b1
		t = ap
		u = 638
		v = c
		w = b1
		goto a
	}
	b2 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[199])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[202])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a2, e7)
	a = m.M
	if R == 0 {
		goto aZ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		n = R
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b3 + 1
	n = R
T:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fc = m.G27
	if fb == fc {
		goto a0
	}
	ca = -2147483645
	cb = b + 96 | 4
	K = 0
	S = n
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fe
	cc = 0
	aq = Fn11107(m, S, cb, ca, cc)
	a = m.M
	if K == cc {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	ar = 0
	if aq == ar {
		bq = ar
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	cj = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[199])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[202])))
	fg = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ff, a5, fg)
	a = m.M
	if T == 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		o = T
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ck + 1
	o = T
W:
	fk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fl = m.G27
	if fk == fl {
		goto a3
	}
	cr = -2147483645
	cs = b + 96 | 4
	L = 0
	U = o
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fn
	ct = 0
	as = Fn11107(m, U, cs, cr, ct)
	a = m.M
	if L == ct {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	a8 = 0
	if as == a8 {
		bp = a8
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	fo = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[212])))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cB == 0 {
		goto a5
	}
	fq = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, A, cA)
	a = m.M
	g = fq
a6:
	if g != 0 {
		goto a7
	}
	s = 0
	t = a8
	u = 641
	v = c
	w = e
	goto a
x:
	s = 0
	t = bq
	u = 639
	v = c
	w = e
	goto a
aZ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a8
	}
	e8 = m.G13
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, b4, e9)
	a = m.M
	if fa == 0 {
		bq = ap
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b5 = Fn11124(m, a2)
	a = m.M
	if b5 == 0 {
		bq = ap
		goto x
	}
	n = b5
	goto T
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b7 + 1
ba:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ca = 4
	cb = b + 96
	K = a4
	S = a3
	goto a1
z:
	s = 0
	t = bp
	u = 640
	v = c
	w = e
	goto a
a2:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bb
	}
	fh = m.G13
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, cl, fi)
	a = m.M
	if fj == 0 {
		bp = ar
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cm = Fn11124(m, a5)
	a = m.M
	if cm == 0 {
		bp = ar
		goto z
	}
	o = cm
	goto W
a3:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cn + 1
bc:
	co = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < co {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = co + 1
bd:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cr = 4
	cs = b + 96
	L = a7
	U = a6
	goto a4
a5:
	fr = m.Env.PyObject_GetAttr(m, A, cA)
	a = m.M
	g = fr
	goto a6
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fs = m.G28
	if cC == fs {
		goto be
	}
	ft = m.G29
	if cC != ft {
		goto bf
	}
be:
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if cD <= 1073741823 {
		goto bg
	}
	ax = 0
	d = g
	V = 0
A:
	fw = m.G22
	cL = 0
	j = cL
	f = cL
	k = ax
c:
	if V != 0 {
		goto bh
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = m.G28
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fx != fy {
		goto bi
	}
	if cM <= k {
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(fz+k<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cN < 1073741824 {
		bc = ba
		cP = cN
		goto ab
	}
	bd = ba
ac:
	h = bd
	B = k + 1
bj:
	if j == 0 {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cX = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[199])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[213])))
	fE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fD, be, fE)
	a = m.M
	if W == 0 {
		goto bk
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		p = W
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cY + 1
	p = W
ad:
	fI = m.Env.PyObject_GetOptionalAttr(m, A, h, b+96)
	a = m.M
	if fI != 0 {
		goto bl
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bm:
	i = p
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	if f == 0 {
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto C
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	c7 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[199])))
	bf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[213])))
	fK = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bf, fK)
	a = m.M
	if X == 0 {
		goto bo
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if c8 < 1073741824 {
		goto bp
	}
	if i == X {
		j = h
		f = i
		k = B
		goto c
	}
af:
	if bB != 0 {
		dd = base.B2i32(x == fw)
		goto ag
	}
	dc = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= dc {
		dd = dc
		goto ag
	}
	bo = 644
ah:
	C = h
	D = i
	E = bo
	F = d
h:
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		s = C
		t = D
		u = E
		v = c
		w = e
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		s = C
		t = D
		u = E
		v = c
		w = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = C
	t = D
	u = E
	v = c
	w = e
	goto a
ai:
	C = h
	D = f
	E = 642
	F = d
	goto h
D:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dM {
		goto aj
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dN
	if dN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	if aD == 0 {
		s = aA
		t = aB
		u = aC
		v = c
		w = e
		goto a
	}
	C = aA
	D = aB
	E = aC
	F = aD
	goto h
ak:
	if 1073741823 < a9 {
		ax = au
		d = av
		V = aw
		goto A
	}
	cK = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		ax = au
		d = av
		V = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ax = au
	d = av
	V = aw
	goto A
bf:
	cG = 0
	cH = 641
	at = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if at != 0 {
		goto bq
	}
	cI = 0
	aA = cI
	aB = cG
	ad = g
	aC = cH
	aD = cI
	goto D
bg:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	cF = 0
	a9 = cE
	au = cF
	av = g
	aw = cF
	goto ak
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fu)+112))
	if cJ == 0 {
		aA = 0
		aB = cG
		ad = g
		aC = cH
		aD = at
		goto D
	}
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = fv
	au = -1
	av = at
	aw = cJ
	goto ak
al:
	bo = 643
	goto ah
E:
	bo = 645
	goto ah
br:
	C = h
	D = z
	E = 646
	F = d
	goto h
g:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto am
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
bs:
	aE = J
	ae = j
	af = f
	ag = e
	ah = c
	ai = e
	goto aR
bh:
	cQ = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cQ != 0 {
		h = cQ
		B = k
		goto bj
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto g
	}
	fA = m.G18
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn11145(m, cR, fB)
	a = m.M
	if fC != 0 {
		goto bt
	}
	C = j
	D = f
	E = 641
	F = d
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cP + 1
	bd = bc
	goto ac
bi:
	if cM <= k {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cO {
		bd = bb
		goto ac
	}
	bc = bb
	cP = cO
	goto ab
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bk:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bu
	}
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cZ, fG)
	a = m.M
	if fH == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	c0 = Fn11124(m, be)
	a = m.M
	if c0 == 0 {
		goto ai
	}
	p = c0
	goto ad
bl:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c2 != 0 {
		i = c2
		goto bn
	}
	aA = h
	aB = f
	ad = p
	aC = 642
	aD = d
	goto D
an:
	if 1073741823 < bh {
		goto ao
	}
	db = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	if i == Y {
		j = h
		f = i
		k = B
		goto c
	}
	goto af
bo:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bv
	}
	fL = m.G13
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, da, fM)
	a = m.M
	if fN == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	bg = Fn11124(m, bf)
	a = m.M
	if bg == 0 {
		goto al
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = fO
	Y = bg
	goto an
bp:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = c9
	bh = c9
	Y = X
	goto an
ao:
	if i == Y {
		j = h
		f = i
		k = B
		goto c
	}
	goto af
ag:
	if dd != 0 {
		goto bw
	}
	z = i
F:
	dv = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[199])))
	bl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[202])))
	fX = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bl, fX)
	a = m.M
	if ab == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dw {
		r = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw + 1
	r = ab
ap:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G27
	if f1 == f2 {
		goto by
	}
	O = 0
	ac = r
	dD = -2147483645
	dE = b + 96 | 4
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	dF = 0
	az = Fn11107(m, ac, dE, dD, dF)
	a = m.M
	if O == dF {
		goto G
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dI {
		goto aq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dJ
	if dJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	if az == 0 {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		j = h
		f = z
		k = B
		goto c
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dL
	if dL != 0 {
		j = h
		f = z
		k = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	j = h
	f = z
	k = B
	goto c
bw:
	de = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[199])))
	bi = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[211])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bi, fQ)
	a = m.M
	if Z == 0 {
		goto bA
	}
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		q = Z
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = df + 1
	q = Z
ar:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fV = m.G27
	if fU == fV {
		goto bB
	}
	N = 0
	dm = -2147483647
	aa = q
	dn = b + 100
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	do = 0
	ay = Fn11107(m, aa, dn, dm, do)
	a = m.M
	if N == do {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	if ay == 0 {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		z = ay
		goto F
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		z = ay
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = ay
	goto F
bA:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bD
	}
	fR = m.G13
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, dg, fS)
	a = m.M
	if fT == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	dh = Fn11124(m, bi)
	a = m.M
	if dh == 0 {
		goto E
	}
	q = dh
	goto ar
bB:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < di {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = di + 1
bE:
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dj + 1
bF:
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dk {
		goto at
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	N = bk
	dm = 2
	aa = bj
	dn = b + 96
	goto bC
H:
	goto br
bx:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bG
	}
	fY = m.G13
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, dx, fZ)
	a = m.M
	if f0 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dy = Fn11124(m, bl)
	a = m.M
	if dy == 0 {
		goto H
	}
	r = dy
	goto ap
by:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dz {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dz + 1
bH:
	dA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dA + 1
bI:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto au
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	O = bn
	ac = bm
	dD = 4
	dE = b + 96
	goto bz
}

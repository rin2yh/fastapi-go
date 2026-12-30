//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p79"
	"unsafe"
)

func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, a4, dV, ad, a5, aH, a6, aI, a7, dW, a8, dX, aJ, a9, aK int32
	var ba, ae, dY, dZ, d0, d1, bb, d2, bc, aL, aM, bd, d3, be, bf, aN int32
	var H, I, d4, d5, d6, d7, bg, c, s, bh, bi, d8, bj, d9, bk, ea int32
	var eb, o, bl, ec, bm, ed, bn, ee, ef, t, bo, eg, bp, eh, bq, ei int32
	var ej, u, ek, el, l, br, bs, bt, bu, bv, bw, bx, by, v, em, bz int32
	var en, bA, eo, ep, n, eq, bB, bC, w, er, bD, bE, es, et, bF, d int32
	var eu, bG, bH, x, bI, bJ, bK, af, ev, bL, y, ew, ag, aO, bM, bN int32
	var bO, bP, J, T, bQ, bR, aP, U, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ah, ex, aQ, z, ey, b1, aR, b2, aS, b3, ez, A, g, h, eA int32
	var b4, eB, b5, eC, eD, b6, K, eE, b7, eF, b8, eG, eH, e, V, b9 int32
	var eI, eJ, ca, cb, cc, ai, eK, cd, eL, aT, aj, ak, al, ce, am, r int32
	var W, i, p, eM, eN, cf, eO, aU, cg, aV, ch, ci, aW, aX, cj, aY int32
	var ck, eP, eQ, eR, cl, aZ, cm, cn, co, cp, cq, cr, cs, ct, cu, eS int32
	var cv, eT, cw, eU, eV, eW, cx, eX, eY, eZ, e0, L, cy, cz, cA, cB int32
	var cC, j, an, cD, cE, cF, e1, e2, ao, cG, cH, cI, cJ, e3, e4, a0 int32
	var a1, cK, cL, ap, aq, a2, cM, cN, f, B, ar, cO, cP, cQ, N, O int32
	var q, P, e5, cR, e6, e7, e8, cS, e9, fa, fb, fc, k, cT, cU, cV int32
	var cW, fd, fe, ff, fg, fh, a3, cX, cY, fi, as, C, cZ, at, c0, c1 int32
	var c2, c3, au, av, c4, c5, c6, c7, c8, c9, da, db, dc, aw, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, D, do, dp, dq, X, Y, Z int32
	var aa, dr, ds, ax, E, F, G, ay, az, aA, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, aB, dE, dF, dG, Q, R, S, dH, dI, dJ, dK int32
	var aC, dL, dM, aD, dN, dO, ab, aE, fj, fk, fl, aF, dP, dQ, aG, dR int32
	var dS, dT, ac int32
	var fm int64
	_, _ = d0, fl
	dU = m.G0
	b = dU - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a4 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	fm = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	if l3 == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto d
	}
	if ad == 0 {
		goto L
	}
	a5 = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 43328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 27185
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ae+122245, b)
	a = m.M
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	dT = m.G1
	Fn750(m, dT+43210, 576, dT+3987)
	a = m.M
	ac = 0
f:
	m.G0 = b + 96
	return ac
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dQ
	if dQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 43328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 27185
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aE+122245, b+32)
	a = m.M
	goto d
at:
	ab = H + 2
	goto c
au:
	ab = H + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bi + 1
av:
	d8 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[2])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bk == 0 {
		goto aw
	}
	ea = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	o = ea
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	bl = 582
	if o != 0 {
		goto ay
	}
	bo = 0
az:
	dr = bo
	ds = 0
aA:
	ax = 0
	E = s
	F = dr
	G = ds
	ay = 0
	az = bl
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if E == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	dB = ax
	dC = ay
	dD = az
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	dG = m.G1
	Fn750(m, dG+43210, dD, dG+3987)
	a = m.M
	Q = dB
	R = 0
	S = dC
N:
	if S == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if Q == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		ac = R
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		ac = R
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		ac = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = R
	goto f
O:
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto aC
	}
	aL = l2
	aM = b + 56 + l2<<2
	bd = bc
aD:
	d3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if d3 == 0 {
		ab = aL
		goto c
	}
	be = aL + 1
	bf = bd + -1
	if bf != 0 {
		aL = be
		aM = aM + 4
		bd = bf
		goto aD
	}
	aN = be
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	H = aN
	I = b + 56 + aN<<2
aE:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d4 == 0 {
		ab = H
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if d5 != 0 {
		goto aF
	}
	ab = H + 1
	goto c
aq:
	d1 = m.G1
	bb = 0
	d2 = Fn799(m, l3, a5, b+64, b+56, l2, ad, d1+43328, bb)
	a = m.M
	if d2 < bb {
		goto d
	}
	goto O
L:
	if l2 != 2 {
		goto as
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ba + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto g
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	dW = m.G1
	a8 = 0
	dX = Fn799(m, l3, a5, b+64, b+56, l2, ad, dW+43328, a8)
	a = m.M
	if dX < a8 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto M
aF:
	d6 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if d6 == 0 {
		goto at
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if d7 == 0 {
		goto au
	}
	bg = H + 4
	if bg != 2 {
		H = bg
		I = I + 16
		goto aE
	}
	goto g
aw:
	eb = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	o = eb
	goto ax
aK:
	eg = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[3])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bq == 0 {
		goto aL
	}
	ei = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	u = ei
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u == 0 {
		dr = o
		ds = t
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	l = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	if l == v {
		ax = v
		E = v
		F = v
		G = v
		ay = v
		az = bl
		goto k
	}
	em = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[5])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bA == 0 {
		goto aN
	}
	eo = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	n = eo
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n != 0 {
		goto aP
	}
	dB = 0
	dC = l
	dD = 584
	goto aB
ay:
	ec = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[6])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bn == 0 {
		goto aQ
	}
	ee = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	t = ee
aR:
	if t != 0 {
		goto aK
	}
	bo = o
	goto az
aQ:
	ef = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	t = ef
	goto aR
aL:
	ej = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	u = ej
	goto aM
aN:
	ep = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	n = ep
	goto aO
aP:
	eq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[7])))
	w = m.Env.X_PyType_Lookup(m, bB, bC)
	a = m.M
	if w == 0 {
		goto aS
	}
	er = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(er)+136))
	if bD != 0 {
		goto aT
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		d = w
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	d = w
T:
	eu = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[8])))
	x = m.Env.X_PyType_Lookup(m, bG, bH)
	a = m.M
	if x == 0 {
		goto aU
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+136))
	if bJ != 0 {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bK + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	bL = bI
	y = x
aX:
	ew = m.G27
	if bL == ew {
		goto aY
	}
	J = 0
	T = y
	bQ = b + 68
	bR = -2147483648
aZ:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	U = Fn742(m, T, bQ, bR, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if J == aP {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	if U == bW {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	aQ = ex
a0:
	z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if z == 0 {
		goto a1
	}
	ey = m.G5
	if z != ey {
		goto a2
	}
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if b1 != 0 {
		aQ = b1
		goto a0
	}
	aR = 0
	A = aR
	g = aR
	h = aR
a3:
	eA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[9])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if b5 == 0 {
		goto a4
	}
	eC = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, l)
	a = m.M
	b6 = eC
a5:
	K = 0
	if K <= b6 {
		goto a6
	}
	f = K
	B = 585
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	cQ = m.G1
	Fn750(m, cQ+43210, B, cQ+3987)
	a = m.M
	Fn805(m, ah, b+84, b+92, b+88)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	P = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if P == 0 {
		C = q
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e5)+64))
	if cR != 0 {
		goto a7
	}
	e6 = m.Env.PyObject_Call(m, d, P, int32(0))
	a = m.M
	k = e6
X:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	if k == 0 {
		C = q
		goto w
	}
	fd = m.G22
	if k == fd {
		goto aa
	}
	fe = m.G21
	if k == fe {
		goto aa
	}
	ff = m.G5
	if k != ff {
		goto a8
	}
aa:
	fg = m.G22
	a3 = base.B2i32(k == fg)
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto ab
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	if a3 < 0 {
		C = q
		goto w
	}
	if a3 != 0 {
		goto ba
	}
	fi = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, fi, N, O, q)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	C = as
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	at = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = A
	if at == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if h == 0 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	au = 0
	av = 584
	if g != 0 {
		goto bb
	}
	X = f
	Y = C
	Z = au
	aa = av
h:
	ax = X
	E = 0
	F = Y
	G = Z
	ay = l
	az = aa
	goto k
b:
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < dp {
		Q = D
		R = do
		S = l
		goto N
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp + 1
	Q = D
	R = dq
	S = l
	goto N
ac:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	D = dm
	goto b
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		f = K
		B = V
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		f = K
		B = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = K
	B = V
	goto a
i:
	a2 = 0
	ax = a2
	E = a2
	F = ap
	G = a2
	ay = l
	az = aq
	goto k
ae:
	ap = 0
	aq = 584
	goto i
aT:
	bF = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, w, n, bB)
	a = m.M
	if bF != 0 {
		d = bF
		goto T
	}
	goto ae
aS:
	es = m.G4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetObject(m, et, bC)
	a = m.M
	goto ae
u:
	a0 = 584
	a1 = 0
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		ap = a1
		aq = a0
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		ap = a1
		aq = a0
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = a1
	aq = a0
	goto i
aU:
	e3 = m.G4
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetObject(m, e4, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto u
aV:
	af = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, x, n, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bL = ev
	y = af
	goto aX
aY:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM + 1
bc:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto af
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	J = aO
	T = ag
	bQ = b + 64
	bR = 1
	goto aZ
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
be:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b3 + 1
bf:
	ez = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	g = ez
	h = aS
	goto a3
a4:
	eD = m.Env.PyObject_SetAttr(m, c, b4, l)
	a = m.M
	b6 = eD
	goto a5
a6:
	eE = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[10])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if b8 == 0 {
		goto bg
	}
	eG = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	e = eG
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	V = 588
	if e == 0 {
		f = K
		B = V
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eI = m.G28
	if b9 == eI {
		goto bi
	}
	eJ = m.G29
	if b9 != eJ {
		goto bj
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 1073741823 {
		goto bk
	}
	am = 0
	r = e
	W = 0
z:
	i = 0
	p = am
A:
	if W != 0 {
		goto bl
	}
	eM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eN = m.G28
	cf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eM != eN {
		goto bm
	}
	if cf <= p {
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(eO+p<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cg < 1073741824 {
		ci = cg
		aW = aU
		goto ah
	}
	aX = aU
ai:
	j = aX
	an = p + 1
bn:
	if i == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cF + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, e2, b+64, int32(-2147483646), int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if ao != 0 {
		goto bp
	}
	f = j
	B = 589
	goto a
bg:
	eH = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	e = eH
	goto bh
ak:
	if 1073741823 < aT {
		am = aj
		r = ak
		W = al
		goto z
	}
	ce = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		am = aj
		r = ak
		W = al
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = aj
	r = ak
	W = al
	goto z
bj:
	ai = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	if ai == 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	if cd == 0 {
		goto ad
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = eL
	aj = -1
	ak = ai
	al = cd
	goto ak
bk:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	cc = 0
	aT = cb
	aj = cc
	ak = e
	al = cc
	goto ak
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	if h == co {
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if A == 0 {
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto E
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	eS = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[12])))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eT)+64))
	if cw != 0 {
		goto bq
	}
	eU = m.Env.PyObject_Call(m, d, cv, int32(0))
	a = m.M
	L = eU
am:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if L != 0 {
		goto br
	}
	cA = 0
	X = i
	Y = cA
	Z = cA
	aa = 584
	goto h
ag:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	goto C
bl:
	cj = m.T0[W].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cj != 0 {
		j = cj
		an = p
		goto bn
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == aY {
		goto C
	}
	eP = m.G18
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn809(m, ck, eQ)
	a = m.M
	if eR == 0 {
		f = i
		B = V
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ah:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ci + 1
	aX = aW
	goto ai
bm:
	if cf <= p {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r+16+p<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ch {
		aX = aV
		goto ai
	}
	ci = ch
	aW = aV
	goto ah
bq:
	eV = m.G1
	eW = m.Env.Py_EnterRecursiveCall(m, eV+12537)
	a = m.M
	if eW != 0 {
		goto ao
	}
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, d, cv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cx != 0 {
		L = cx
		goto am
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX != 0 {
		goto ao
	}
	eY = m.G1
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+50997)
	a = m.M
ao:
	L = 0
	goto am
br:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		D = i
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	if cC != 0 {
		D = i
		goto b
	}
	dm = i
	dn = L
	goto ac
bp:
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		i = j
		p = an
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		i = j
		p = an
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	i = j
	p = an
	goto A
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		X = f
		Y = C
		Z = au
		aa = av
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		X = f
		Y = C
		Z = au
		aa = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = f
	Y = C
	Z = au
	aa = av
	goto h
ba:
	if N == 0 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c4 {
		goto G
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c5
	if c5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	if O == c6 {
		goto H
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	if q == c9 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = A
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	if aw == dd {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto K
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if g == 0 {
		D = f
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		D = f
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj == 0 {
		dm = f
		dn = g
		goto ac
	}
	D = f
	goto b
a7:
	e7 = m.G1
	e8 = m.Env.Py_EnterRecursiveCall(m, e7+12537)
	a = m.M
	if e8 != 0 {
		goto ap
	}
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, d, P, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cS != 0 {
		k = cS
		goto X
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		goto ap
	}
	fa = m.G1
	fb = m.G16
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetString(m, fc, fa+50997)
	a = m.M
ap:
	k = 0
	goto X
a8:
	fh = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a3 = fh
	goto a9
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cz, b, aH, al, am, aI, an, aJ, ao, aK, ap, cA, cB, aL, cC int32
	var aM, cD, aN, L, cE, aq, cF, N, aO, ar, as, aP, at, aQ, cG, aR int32
	var cH, aS, z, cI, aT, aU, cJ, cK, cL, A, c, aV, f, aW, k, cM int32
	var au, t, cN, aX, av, aY, aw, aZ, cO, O, d, e, a0, cP, ax, cQ int32
	var B, a1, a2, cR, cS, cT, a3, g, cU, a4, cV, a5, cW, cX, i, P int32
	var a6, cY, cZ, C, D, a7, a8, ay, az, a9, ba, Q, l, R, u, bb int32
	var v, bc, bd, be, bf, bg, bh, bi, c0, aA, c1, E, bj, bk, c2, c3 int32
	var c4, bl, h, c5, c6, bm, bn, bo, F, c7, S, T, w, n, c8, bp int32
	var c9, da, db, dc, dd, aB, bq, aC, br, de, bs, aD, bt, df, dg, aE int32
	var dh, U, bu, V, bv, bw, bx, W, by, bz, bA, bB, bC, bD, bE, di int32
	var dj, X, bF, bG, bH, bI, bJ, bK, bL, bM, y, dk, dl, G, H, bN int32
	var bO, aF, aG, bP, bQ, Y, o, x, Z, bR, aa, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, dm, b0, dn, b1, ab, b2, b3, b4, b5, do, b6, dp, b7 int32
	var dq, dr, b8, p, q, r, b9, ac, ca, cb, cc, cd, ce, cf, cg, ch int32
	var I, J, ci, j, s, cj, ck, ad, cl, cm, ae, cn, co, af, cp, cq int32
	var cr, ag, ds, dt, du, ah, cs, ct, ai, cu, cv, aj, cw, cx, cy, K int32
	var dv, dw int64
	_, _, _ = cI, cL, du
	ak = 0
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aH = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == ak {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto i
	}
	if al == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 64476
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Y
	}
	aT = z + 6388
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto aa
	}
	aU = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, z+122245, b)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	cy = m.G1
	Fn2709(m, cy+64463, 1348, cy+4148)
	a = m.M
	K = 0
g:
	m.G0 = b + 96
	return K
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 64476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 27185
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ag+122245, b+32)
	a = m.M
	goto i
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
ac:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aW = b + 68
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)+92))
	au = cM
ad:
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	if t == 0 {
		goto ae
	}
	cN = m.G5
	if t != cN {
		goto af
	}
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if aX != 0 {
		au = aX
		goto ad
	}
	av = 0
	O = av
	d = av
	e = av
ag:
	a0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	ax = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ax, cQ)
	a = m.M
	if B == 0 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		g = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
	g = B
H:
	cU = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a5 == 0 {
		goto ai
	}
	cW = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	i = cW
aj:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto ak
	}
	if 1073741823 < P {
		goto I
	}
	a6 = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G27
	if cY == cZ {
		goto al
	}
	Q = -2147483647
	l = 0
	R = aW
	u = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bb = 0
	v = Fn2720(m, u, R, Q, bb)
	a = m.M
	if l == bb {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	if v == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bi = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[15])))
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[18])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aA, c1)
	a = m.M
	if E == 0 {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		h = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	h = E
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G26
	if c5 != c6 {
		goto an
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		y = f
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bm + 1
	y = f
M:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G27
	if dk == dl {
		goto ao
	}
	Y = -2147483646
	o = 0
	x = h
	Z = aW
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bR = 0
	aa = Fn2720(m, x, Z, Y, bR)
	a = m.M
	if o == bR {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if aa == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	dm = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < b0 {
		goto ap
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = b0 + 1
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = O
	if ab == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	do = m.G5
	if e == 0 {
		j = do
		s = v
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	dp = m.G5
	if 1073741823 < b6 {
		j = dp
		s = v
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	dq = m.G5
	if b7 != 0 {
		j = dq
		s = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dr = m.G5
	j = dr
	s = v
c:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		K = j
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		K = j
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		K = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = j
	goto g
C:
	switch l2 + -2 {
	case 0:
		ar = ak
		goto R
	case 1:
		goto aq
	default:
		goto X
	}
D:
	ap = 0
	cA = m.G1
	cB = Fn2835(m, l3, l1+l2<<2, b+64, ap, b+80, l2, al, cA+64476, ap)
	a = m.M
	if cB < ap {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL != 0 {
		L = aL
		goto ar
	}
	cC = m.G21
	aM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aM {
		goto as
	}
	cD = m.G21
	*(*int32)(unsafe.Add(a, uint32(cD))) = aM + 1
as:
	aN = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	L = aN
ar:
	if 1 < uint32(l2) {
		A = L
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cE == 0 {
		cr = l2
		goto G
	}
	aq = l2 + 1
	if aq == 2 {
		A = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+80+aq<<2)))
	if cF == 0 {
		cr = aq
		goto G
	}
	A = L
	goto b
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	goto D
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	goto E
W:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto F
R:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if ar != 0 {
		A = ar
		goto b
	}
	cG = m.G21
	aR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aR {
		goto ay
	}
	cH = m.G21
	*(*int32)(unsafe.Add(a, uint32(cH))) = aR + 1
ay:
	aS = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	A = aS
	goto b
aq:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ar = N
	goto R
Y:
	aT = z + 6849
	goto Z
aa:
	aU = 2
	goto ab
af:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aZ + 1
aB:
	cO = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	O = t
	d = aw
	e = cO
	goto ag
d:
	ci = m.G1
	Fn2709(m, ci+64463, J, ci+4148)
	a = m.M
	j = 0
	s = I
	goto c
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = O
	if ac == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto w
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if q == 0 {
		I = p
		J = r
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		I = p
		J = r
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		I = p
		J = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = p
	J = r
	goto d
S:
	p = v
	q = b8
	r = 1354
	goto e
p:
	b8 = 0
	goto S
a:
	F = *(*int32)(unsafe.Add(a, uint32(k)+88))
	c7 = m.G10
	S = 0
	T = 1350
	if F != 0 {
		goto aC
	}
	p = c
	q = S
	r = T
	goto e
ah:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aD
	}
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a2, cS)
	a = m.M
	if cT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a3 = Fn2728(m, ax)
	a = m.M
	if a3 == 0 {
		goto a
	}
	g = a3
	goto H
ai:
	cX = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	i = cX
	goto aj
ak:
	if 1073741823 < P {
		goto a
	}
	bo = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
al:
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
aF:
	ay = 2
	az = b + 64
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		Q = ay
		l = D
		R = az
		u = C
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		Q = ay
		l = D
		R = az
		u = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	Q = ay
	l = D
	R = az
	u = C
	goto l
am:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aG
	}
	c2 = m.G13
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bk, c3)
	a = m.M
	if c4 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bl = Fn2728(m, aA)
	a = m.M
	if bl == 0 {
		goto p
	}
	h = bl
	goto L
an:
	bn = m.Env.PyObject_Str(m, f)
	a = m.M
	if bn == 0 {
		b8 = h
		goto S
	}
	y = bn
	goto M
aC:
	w = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c7)))
	if w != n {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	V = F
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = O
	if W == 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto z
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto A
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	X = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto T
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	if X != 0 {
		goto aK
	}
	I = c
	J = 1356
	goto d
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c8)+84))
	if bp&67108864 == 0 {
		goto aL
	}
	c9 = Fn2726(m, w, n)
	a = m.M
	aE = c9
U:
	if aE != 0 {
		goto aM
	}
	p = c
	q = S
	r = T
	goto e
B:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = bu
	if U == bu {
		goto x
	}
	V = U
	goto aI
aL:
	da = *(*int32)(unsafe.Add(a, uint32(w)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if -1 < db {
		goto h
	}
	if -1 < bp {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if dc&1073741824 == 0 {
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dd&64 == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aB == 0 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 1 <= bq {
		goto aO
	}
	p = c
	q = S
	r = T
	goto e
h:
	dg = m.Env.PyErr_GivenExceptionMatches(m, w, n)
	a = m.M
	aE = dg
	goto U
aN:
	aD = w
aP:
	if aD == 0 {
		goto aQ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bt != n {
		aD = bt
		goto aP
	}
	U = F
	goto B
aO:
	aC = aB + 16
	br = bq
aR:
	de = *(*int32)(unsafe.Add(a, uint32(aC)))
	if de == n {
		U = F
		goto B
	}
	bs = br + -1
	if bs != 0 {
		aC = aC + 4
		br = bs
		goto aR
	}
	p = c
	q = S
	r = T
	goto e
aQ:
	df = m.G15
	aE = base.B2i32(n == df)
	goto U
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(k)+88))
	U = dh
	goto B
aK:
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		bM = bJ
		goto aS
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	bM = bL
aS:
	j = bM
	s = c
	goto c
ao:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bO + 1
aU:
	aF = 3
	aG = b + 64
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		Y = aF
		o = H
		x = G
		Z = aG
		goto n
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		Y = aF
		o = H
		x = G
		Z = aG
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Y = aF
	o = H
	x = G
	Z = aG
	goto n
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, eC, b, eD, bi, bj, bO, eE, eF, A, aH, eG, eH, eI, aI, bP int32
	var e, bQ, eJ, bk, eK, af, bR, aJ, eL, eM, eN, bS, bT, bU, eO, eP int32
	var eQ, bV, n, bW, bX, eR, eS, bY, ag, bZ, b0, eT, eU, bl, bm, b1 int32
	var b2, b3, b4, ah, b5, K, b6, eV, eW, f, b7, b8, b9, ca, cb, cc int32
	var cd, eX, eY, ce, eZ, bn, cf, cg, bo, e0, e1, e2, e3, ch, ci, bp int32
	var cj, e4, e5, e6, bq, ck, cl, br, ai, cm, cn, k, co, cp, cq, e7 int32
	var cr, aj, e8, e9, cs, ct, cu, cv, cw, cx, fa, cy, fb, fc, fd, cz int32
	var d, cA, fe, bs, ff, ak, cB, cC, fg, fh, fi, cD, B, cE, cF, aK int32
	var aL, aM, aN, bt, cG, cH, bu, fj, fk, q, cI, fl, fm, r, fn, bv int32
	var fo, cJ, fp, fq, fr, fs, L, aO, cK, ft, fu, bw, bx, cL, cM, cN int32
	var cO, cP, by, cQ, al, am, cR, cS, cT, cU, an, cV, cW, cX, fv, bz int32
	var fw, ao, cY, cZ, fx, fy, fz, c0, o, c1, c2, c3, c4, c5, fA, c6 int32
	var c7, bA, aP, c8, g, c9, da, ap, db, fB, C, dc, fC, fD, dd, N int32
	var de, df, dg, dh, di, dj, bB, aQ, dk, dl, c, l, h, dm, j, fE int32
	var fF, dn, fG, aR, bC, do, dp, dq, dr, ds, aq, dt, du, bD, bE, bF int32
	var fH, fI, bG, dv, fJ, fK, fL, fM, bH, dw, fN, fO, bI, D, dx, dy int32
	var s, dz, dA, dB, dC, fP, dD, dE, bJ, aS, dF, i, dG, dH, ar, dI int32
	var dJ, dK, fQ, fR, O, dL, dM, bK, dN, dO, dP, dQ, aT, dR, dS, dT int32
	var dU, dV, dW, aU, t, aV, fS, fT, dX, aW, dY, fU, fV, fW, fX, dZ int32
	var aX, d0, d1, d2, d3, d4, as, at, au, av, aw, ax, ay, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, d5, d6, d7, bL, d8, d9, P, Q, R, u, v int32
	var w, x, ea, a6, a7, eb, az, ec, ed, p, ee, ef, eg, eh, ei, ej int32
	var ek, el, S, T, U, V, W, X, Y, a8, a9, ba, bb, bc, bd, be int32
	var bf, em, en, bg, E, aA, aB, aC, aD, aE, eo, ep, eq, bM, Z, aa int32
	var ab, ac, ad, ae, er, es, F, G, H, I, J, et, eu, ev, ew, ex int32
	var ey, z, y, bh, ez, eA, eB, aF, aG int32
	var fY int64
	_, _, _, _, _ = eI, eN, e3, e6, fd
	bN = 0
	eC = m.G0
	b = eC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	eD = m.G1
	fY = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	if l3 == bN {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto b
	}
	if bi == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + 108343
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ + 122704
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aJ+122245, b+48)
	a = m.M
b:
	eB = m.G1
	Fn3370(m, eB+108325, 1519, eB+3301)
	a = m.M
	aF = 0
	aG = b
j:
	m.G0 = aG + 128
	return aF
e:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if bh == 0 {
		aF = z
		aG = y
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ez {
		aF = z
		aG = y
		goto j
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eA
	if eA != 0 {
		aF = z
		aG = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aF = z
	aG = y
	goto j
k:
	if H == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if J == 0 {
		z = F
		y = G
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ex {
		z = F
		y = G
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ey
	if ey != 0 {
		z = F
		y = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = F
	y = G
	goto e
l:
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		F = Z
		G = aa
		H = ab
		I = ac
		J = ae
		goto k
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		F = Z
		G = aa
		H = ab
		I = ac
		J = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	F = Z
	G = aa
	H = ab
	I = ac
	J = ae
	goto k
m:
	if E == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	eq = m.G1
	Fn3370(m, eq+108325, bg, eq+3301)
	a = m.M
	bM = 0
	if aD == bM {
		F = bM
		G = aA
		H = aB
		I = aC
		J = aE
		goto k
	}
	Z = bM
	aa = aA
	ab = aB
	ac = aC
	ad = aD
	ae = aE
	goto l
E:
	em = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < em {
		bg = a8
		E = a9
		aA = ba
		aB = bb
		aC = bd
		aD = be
		aE = bf
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = en
	if en != 0 {
		bg = a8
		E = a9
		aA = ba
		aB = bb
		aC = bd
		aD = be
		aE = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bg = a8
	E = a9
	aA = ba
	aB = bb
	aC = bd
	aD = be
	aE = bf
	goto m
f:
	if V == 0 {
		bg = S
		E = T
		aA = b
		aB = U
		aC = W
		aD = X
		aE = Y
		goto m
	}
	a8 = S
	a9 = T
	ba = b
	bb = U
	bc = V
	bd = W
	be = X
	bf = Y
	goto E
F:
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	S = ee
	T = ef
	U = eh
	V = ei
	W = ej
	X = ek
	Y = el
	goto f
G:
	eb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eb <= 1073741823 {
		goto aw
	}
	az = 0
	S = 1520
	T = az
	U = az
	V = a7
	W = az
	X = az
	Y = az
	goto f
a:
	ea = m.G1
	Fn3370(m, ea+108325, x, ea+3301)
	a = m.M
	Z = 0
	aa = b
	ab = u
	ac = v
	ad = d
	ae = w
	goto l
c:
	u = P
	v = Q
	w = 0
	x = R
	goto a
H:
	d9 = 0
	P = d9
	Q = d9
	R = 1521
	goto c
I:
	d8 = 0
	P = d8
	Q = d8
	R = bu
	goto c
n:
	bL = 0
	a8 = 1523
	a9 = cI
	ba = b
	bb = bL
	bc = q
	bd = bL
	be = d
	bf = bL
	goto E
J:
	P = an
	Q = 0
	R = bu
	goto c
K:
	d7 = 0
	P = d7
	Q = d7
	R = 1524
	goto c
L:
	d5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d5 {
		S = aY
		T = aZ
		U = a1
		V = a2
		W = a3
		X = a4
		Y = a5
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d6
	if d6 == 0 {
		ee = aY
		ef = aZ
		eg = a0
		eh = a1
		ei = a2
		ej = a3
		ek = a4
		el = a5
		goto F
	}
	S = aY
	T = aZ
	U = a1
	V = a2
	W = a3
	X = a4
	Y = a5
	goto f
g:
	aY = as
	aZ = 0
	a0 = at
	a1 = au
	a2 = av
	a3 = aw
	a4 = ax
	a5 = ay
	goto L
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if cF == 0 {
		goto ay
	}
	bu = 1522
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[21])))
	q = Fn3367(m, fk)
	a = m.M
	if q == 0 {
		goto I
	}
	cI = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[22])))
	r = Fn3367(m, fm)
	a = m.M
	if r == cI {
		goto n
	}
	fn = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[23])))
	fo = m.G5
	if bv == fo {
		goto az
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	fq = m.G26
	if cJ == fq {
		goto N
	}
	if fp&268435456 == 0 {
		goto N
	}
az:
	fr = m.Env.PyNumber_Remainder(m, bv, r)
	a = m.M
	L = fr
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if L == 0 {
		goto aB
	}
	if 1073741823 < aO {
		goto O
	}
	cK = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	ft = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fu = m.G27
	if ft == fu {
		goto aC
	}
	cP = -2147483647
	by = 0
	cQ = b + 116
	al = q
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	am = Fn3379(m, al, cQ, cP)
	a = m.M
	Fn3355(m, by)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	if am == 0 {
		goto I
	}
	an = 0
	Fn3418(m, am, an, an, an)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = an
	Q = 0
	R = bu
	goto c
o:
	bt = 0
	as = aK
	at = aL
	au = aM
	av = bt
	aw = bt
	ax = aN
	ay = bt
	goto g
h:
	cA = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[24])))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[22])))
	ff = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bs, ff)
	a = m.M
	if ak == 0 {
		goto aE
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		B = ak
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	B = ak
R:
	cE = 0
	cF = Fn3590(m, d, B)
	a = m.M
	if cE <= cF {
		goto ax
	}
	aK = 1521
	aL = B
	aM = cE
	aN = d
	goto o
i:
	cz = m.G1
	Fn3370(m, cz+108325, 1520, cz+3301)
	a = m.M
	z = 0
	y = b
	goto e
t:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
aF:
	bX = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bY = 0
	ag = m.Env.PyObject_VectorcallMethod(m, eS, b+112, int32(-2147483646), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if ag != 0 {
		goto aG
	}
	a6 = n
	a7 = bY
	goto G
aH:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aI
	}
	eO = m.G13
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bU, eP)
	a = m.M
	if eQ == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bV = Fn3383(m, bk)
	a = m.M
	if bV == 0 {
		goto i
	}
	n = bV
	goto t
aJ:
	if A == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
u:
	bQ = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[24])))
	bk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[27])))
	eK = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, bk, eK)
	a = m.M
	if af == 0 {
		goto aH
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		n = af
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bR + 1
	n = af
	goto t
C:
	if l2 != 1 {
		goto av
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bP + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	e = aI
	goto u
D:
	eE = m.G1
	eF = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, bi, eE+108343)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eF < 0 {
		goto aJ
	}
	if l2 != 0 {
		e = A
		goto u
	}
	if A != 0 {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH + 108343
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH + 122704
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aH+122245, b+80)
	a = m.M
	goto b
au:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bO + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	goto D
aG:
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eU = m.G27
	if eT == eU {
		goto aM
	}
	ah = n
	b5 = b + 116
	K = 0
	b6 = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eW
	f = Fn3379(m, ah, b5, b6)
	a = m.M
	if K == 0 {
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto v
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	if f == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eX = m.G29
	if cd == eX {
		goto aO
	}
	eY = m.G28
	if cd != eY {
		goto aP
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ce != 1 {
		bo = ce
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cf <= 1073741823 {
		cl = cf
		br = bn
		goto W
	}
	ai = bn
X:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		d = ai
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn == 0 {
		cu = f
		cv = ai
		goto Y
	}
	d = ai
	goto h
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b1 + 1
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b2 + 1
aR:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ah = bl
	b5 = b + 112
	K = bm
	b6 = 3
	goto aN
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto aa
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	fa = Fn3511(m)
	a = m.M
	if fa != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy + 27185
	fb = m.G17
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, cy+52540, b+32)
	a = m.M
	goto i
Y:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	d = cv
	goto h
aT:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto ab
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e7)+112))
	aj = m.T0[cr].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aj == 0 {
		goto aS
	}
	e8 = m.T0[cr].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	e9 = Fn3516(m, e8, 1)
	a = m.M
	if 0 <= e9 {
		goto aU
	}
	a6 = aj
	a7 = k
	goto G
ac:
	co = 0
	aK = 1520
	aL = f
	aM = co
	aN = co
	goto o
aP:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto aT
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(br))) = cl + 1
	ai = br
	goto X
aV:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741824 <= ck {
		ai = bq
		goto X
	}
	cl = ck
	br = bq
	goto W
V:
	if bo < 2 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e0 = m.G1
	e1 = m.G17
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, e0+122329, b)
	a = m.M
	goto ac
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cg == 1 {
		goto aV
	}
	bo = cg
	goto V
aW:
	ch = 0
	ci = 1520
	if !(ch <= bo) {
		aK = ci
		aL = f
		aM = 0
		aN = ch
		goto o
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + 27185
	e4 = m.G17
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, cj+52540, b+16)
	a = m.M
	aK = ci
	aL = f
	aM = bp
	aN = bp
	goto o
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		d = aj
		goto h
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		d = aj
		goto h
	}
	cu = k
	cv = aj
	goto Y
aE:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto aX
	}
	fg = m.G13
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cC, fh)
	a = m.M
	if fi == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cD = Fn3383(m, bs)
	a = m.M
	if cD == 0 {
		goto H
	}
	B = cD
	goto R
ad:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G28
	if fS != fT {
		goto aY
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dX <= aW {
		goto ae
	}
	if aW <= dX>>1 {
		goto ae
	}
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dY + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW + 1
	fU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+aW<<2))) = t
p:
	d2 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 <= 1073741823 {
		goto a0
	}
	Z = d2
	aa = b
	ab = aU
	ac = t
	ad = d
	ae = aV
	goto l
af:
	aU = c
	t = h
	aV = l
	goto ad
aB:
	if 1073741823 < aO {
		goto n
	}
	dW = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto n
ay:
	cX = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[24])))
	bz = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[29])))
	fw = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bz, fw)
	a = m.M
	if ao == 0 {
		goto a1
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		o = ao
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cY + 1
	o = ao
ag:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
a2:
	c2 = 0
	c3 = Fn3494(m, o, d)
	a = m.M
	if c2 <= c3 {
		goto a3
	}
	c4 = 0
	as = 1524
	at = o
	au = c2
	av = d
	aw = c4
	ax = d
	ay = c4
	goto g
N:
	fs = m.Env.PyUnicode_Format(m, bv, r)
	a = m.M
	L = fs
	goto aA
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cL + 1
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cM {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cM + 1
a5:
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	cP = 2
	by = bx
	cQ = b + 112
	al = bw
	goto aD
a1:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto a6
	}
	fx = m.G13
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cZ, fy)
	a = m.M
	if fz == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	c0 = Fn3383(m, bz)
	a = m.M
	if c0 == 0 {
		goto K
	}
	o = c0
	goto ag
a3:
	if c3 == 0 {
		goto a7
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c5 + 1
a8:
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = fA
	aP = o
a9:
	if 1073741823 < bA {
		g = aP
		goto w
	}
	c8 = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		g = aP
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aP
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
	if ap == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = db
	fB = m.G31
	C = Fn3379(m, fB, b+116, -2147483647)
	a = m.M
	if C != 0 {
		goto ba
	}
	P = g
	Q = db
	R = 1525
	goto c
a7:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		g = d
		goto w
	}
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	bA = c7
	aP = d
	goto a9
ba:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	dd = 0
	N = m.Env.PyObject_VectorcallMethod(m, fD, b+112, int32(-2147483646), dd)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	if N == 0 {
		u = g
		v = C
		w = dd
		x = 1526
		goto a
	}
	dg = 0
	dh = Fn3522(m, N, g)
	a = m.M
	if !(dg <= dh) {
		as = 1526
		at = N
		au = g
		av = 0
		aw = C
		ax = d
		ay = dg
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto ak
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	bB = 0
	if dh == bB {
		aU = g
		t = C
		aV = bB
		goto ad
	}
	aQ = 1527
	dk = Fn3494(m, g, d)
	a = m.M
	if !(0 <= dk) {
		u = g
		v = C
		w = bB
		x = aQ
		goto a
	}
	dl = dk
	c = g
	l = 0
	h = C
bc:
	if dl == 0 {
		goto af
	}
	dm = m.Env.PyObject_Size(m, h)
	a = m.M
	if dm != -1 {
		goto bd
	}
	u = c
	v = h
	w = l
	x = aQ
	goto a
be:
	u = dU
	v = bK
	w = i
	x = dV
	goto a
bd:
	j = m.Env.PyLong_FromSsize_t(m, dm)
	a = m.M
	if j == 0 {
		u = c
		v = h
		w = l
		x = aQ
		goto a
	}
	fE = m.G5
	if j != fE {
		goto bf
	}
	fF = m.G5
	if c != fF {
		goto al
	}
	D = 1
d:
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if D == 0 {
		goto af
	}
	s = Fn3496(m, d, c)
	a = m.M
	if s != 0 {
		goto bg
	}
	u = c
	v = h
	w = l
	x = 1528
	goto a
y:
	D = base.B2i32(bI == 0)
	goto d
bh:
	fN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = fN - fO
	goto y
an:
	dw = 0
	if dw <= bH {
		D = bH
		goto d
	}
	as = 1527
	at = j
	au = c
	av = dw
	aw = h
	ax = d
	ay = l
	goto g
al:
	fL = m.Env.PyObject_RichCompare(m, j, c, int32(2))
	a = m.M
	fM = Fn3472(m, fL)
	a = m.M
	bH = fM
	goto an
bf:
	if j == c {
		D = 1
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = m.G24
	if dn != fG {
		goto bi
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR != bC {
		goto bj
	}
	aq = int32(uint32(aR) >> 3)
bk:
	if aq == 0 {
		D = 1
		goto d
	}
	if aq == 1 {
		goto bh
	}
	dt = aq << 2
	du = 8
	bD = aq
	bE = j + dt + du
	bF = c + dt + du
bl:
	fH = *(*int32)(unsafe.Add(a, uint32(bE)))
	fI = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = fH - fI
	if uint32(bD) < 2 {
		bI = bG
		goto y
	}
	dv = -4
	if bG == 0 {
		bD = bD + -1
		bE = bE + dv
		bF = bF + dv
		goto bl
	}
	bI = bG
	goto y
bi:
	fJ = m.G25
	if dn != fJ {
		goto al
	}
	fK = Fn3495(m, j, c)
	a = m.M
	bH = fK
	goto an
bj:
	do = 3
	dp = aR & do
	if dp != bC&do {
		D = 0
		goto d
	}
	dq = 0
	dr = 3
	ds = int32(uint32(aR) >> (uint(dr) % 32))
	if base.B2i32(ds-int32(uint32(bC)>>(uint(dr)%32)) != dq)&base.B2i32(dp != 1) != 0 {
		D = dq
		goto d
	}
	aq = ds
	goto bk
bg:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
bm:
	dA = 0
	dB = Fn3494(m, s, c)
	a = m.M
	if !(dA <= dB) {
		aY = 1528
		aZ = c
		a0 = s
		a1 = c
		a2 = dA
		a3 = h
		a4 = d
		a5 = l
		goto L
	}
	if dB == 0 {
		goto bn
	}
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dC + 1
bo:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = fP
	aS = s
bp:
	if 1073741823 < bJ {
		i = aS
		goto z
	}
	dF = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		i = aS
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aS
z:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	if ar == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dK + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	O = m.Env.PyObject_VectorcallMethod(m, fR, b+112, int32(-2147483646), int32(0))
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		goto ap
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	if dM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if O != 0 {
		goto br
	}
	u = c
	v = h
	w = i
	x = 1529
	goto a
bn:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		i = c
		goto z
	}
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	bJ = dE
	aS = c
	goto bp
br:
	bK = Fn3481(m, h, O, 1)
	a = m.M
	if bK == 0 {
		as = 1529
		at = O
		au = c
		av = 0
		aw = h
		ax = d
		ay = i
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	aT = Fn3481(m, c, i, 1)
	a = m.M
	if aT != 0 {
		goto bs
	}
	dU = c
	dV = 1530
bt:
	goto be
bs:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dT = Fn3494(m, aT, d)
	a = m.M
	if 0 <= dT {
		dl = dT
		c = aT
		l = i
		h = bK
		goto bc
	}
	dU = aT
	dV = aQ
	goto bt
at:
	u = aU
	v = t
	w = aV
	x = 1531
	goto a
aY:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	dZ = 0
	aX = m.Env.PyObject_VectorcallMethod(m, fX, b+112, int32(-2147483646), dZ)
	a = m.M
	if aX == dZ {
		goto at
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto p
ae:
	fV = m.Env.PyList_Append(m, e, t)
	a = m.M
	if 0 <= fV {
		goto p
	}
	goto at
a0:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 + 1
	Z = d4
	aa = b
	ab = aU
	ac = t
	ad = d
	ae = aV
	goto l
aw:
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec
	ed = 1520
	p = 0
	if ec != 0 {
		S = ed
		T = p
		U = p
		V = a7
		W = p
		X = p
		Y = p
		goto f
	}
	ee = ed
	ef = p
	eg = a6
	eh = p
	ei = a7
	ej = p
	ek = p
	el = p
	goto F
}
func Fn4538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, ed, b, bF, aD, bG, aX, bH, aY, bI, aZ, bJ, ee, ef, a0, bK int32
	var a1, bL, a2, bM, aE, eg, eh, ei, ej, ek, bN, bO, a3, a4, el, a5 int32
	var a6, P, Q, em, en, eo, ep, bP, eq, d, g, bQ, er, es, bR, et int32
	var eu, ev, h, ew, Z, ex, ey, a7, ez, eA, eB, bS, o, eC, eD, eE int32
	var eF, eG, a8, bT, bU, bV, eH, aa, bW, bX, bY, bZ, eI, b0, eJ, b1 int32
	var eK, eL, R, b2, b3, eM, eN, c, b4, b5, b6, b7, eO, eP, b8, eQ int32
	var eR, i, eS, a9, aF, aG, eT, eU, eV, b9, q, ca, eW, eX, eY, cb int32
	var S, cc, cd, ce, eZ, e0, ba, bb, cf, cg, ch, ci, T, cj, ck, aH int32
	var cl, e1, s, cm, ab, cn, co, cp, cq, cr, cs, bc, ct, cu, cv, cw int32
	var cx, cy, cz, e2, cA, e3, cB, e4, e5, U, cC, cD, e6, e7, aI, cE int32
	var cF, e8, e9, cG, cH, fa, fb, t, cI, cJ, cK, cL, fc, fd, e, fe int32
	var cM, ff, cN, fg, fh, r, bd, be, cO, fi, aJ, fj, fk, fl, cP, j int32
	var cQ, cR, bf, fm, cS, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var aK, bg, cT, cU, fy, fz, cV, fA, fB, fC, V, bh, fD, fE, cW, cX int32
	var cY, cZ, c0, k, fF, c1, fG, c2, fH, fI, f, c3, c4, bi, fJ, c5 int32
	var c6, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, aL, fV, aM, bj int32
	var c7, n, aN, fW, fX, fY, fZ, c8, aO, f0, f1, f2, c9, bk, bl, bm int32
	var da, W, db, dc, dd, de, df, dg, f3, f4, bn, bo, dh, di, dj, dk int32
	var aP, dl, X, dm, dn, f5, u, do, ac, dp, dq, dr, ds, dt, du, bp int32
	var dv, dw, dx, dy, bq, br, bs, bt, bu, bv, dz, dA, dB, dC, dD, l int32
	var dE, bw, bx, by, bz, bA, ad, ae, af, ag, ah, ai, aj, dF, dG, ak int32
	var al, am, an, ao, ap, bB, v, w, x, y, z, A, B, dH, dI, aq int32
	var ar, as, at, au, av, C, D, E, F, G, H, dJ, dK, I, J, K int32
	var L, N, dL, dM, dN, dO, dP, dQ, aw, ax, ay, dR, dS, dT, dU, dV int32
	var O, Y, dW, bC, az, aA, dX, dY, bD, dZ, p, aQ, d0, d1, aR, d2 int32
	var d3, aS, d4, d5, aB, aT, f6, f7, f8, aU, d6, d7, aV, d8, d9, aW int32
	var ea, eb, ec, aC int32
	var f9, ga int64
	_, _ = ei, f8
	bE = 0
	ed = m.G0
	b = ed - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bF = m.G1
	f9 = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ga
	if l3 == bE {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto z
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 68928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 27185
	eg = m.G10
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+122245, b)
	a = m.M
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d8 {
		goto m
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d9
	if d9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ea {
		goto n
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eb
	if eb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
n:
	ec = m.G1
	Fn4444(m, ec+68860, 434, ec+2932)
	a = m.M
	aC = 0
g:
	m.G0 = b + 112
	return aC
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d6 {
		goto f
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d7
	if d7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 68928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 27185
	f6 = m.G10
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, aT+122245, b+32)
	a = m.M
	goto e
an:
	aB = Q + 2
	goto c
ao:
	aB = Q + 3
	goto c
ap:
	aB = l2 + a4
	goto c
h:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = m.G9
	es = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[34])))
	if bQ == er {
		goto aq
	}
	et = m.G33
	if bQ != et {
		goto ar
	}
aq:
	eu = Fn4498(m, g, bR)
	a = m.M
	h = eu
as:
	if h != 0 {
		goto at
	}
	bD = 435
C:
	dZ = m.G1
	Fn4444(m, dZ+68860, bD, dZ+2932)
	a = m.M
	p = 0
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d2 {
		goto p
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3
	if d3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		aC = p
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		aC = p
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		aC = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aC = p
	goto g
D:
	bN = 3
	bO = l2 & bN
	if bO == bN {
		a6 = l2
		goto au
	}
	a3 = b + 56 + l2<<2
	a4 = 0
av:
	el = *(*int32)(unsafe.Add(a, uint32(a3)))
	if el == 0 {
		goto ap
	}
	a5 = a4 + 1
	if bO^a5 != 3 {
		a3 = a3 + 4
		a4 = a5
		goto av
	}
	a6 = l2 + a5
au:
	if uint32(l2) < 3 {
		goto h
	}
	P = b + 56 + a6<<2
	Q = a6
aw:
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if em == 0 {
		aB = Q
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if en != 0 {
		goto ax
	}
	aB = Q + 1
	goto c
ak:
	ej = m.G1
	ek = Fn4485(m, l3, bG, b+80, b+56, l2, aD, ej+68928)
	a = m.M
	if ek < 0 {
		goto e
	}
	goto D
z:
	if l2 != 3 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	goto h
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bJ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	ee = m.G1
	ef = Fn4485(m, l3, bG, b+80, b+56, l2, aD, ee+68928)
	a = m.M
	if ef < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto D
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto A
al:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	goto B
ax:
	eo = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if eo == 0 {
		goto an
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if ep == 0 {
		goto ao
	}
	bP = Q + 4
	if bP != 3 {
		P = P + 16
		Q = bP
		goto aw
	}
	goto h
ar:
	ev = m.Env.PyObject_GetItem(m, g, bR)
	a = m.M
	h = ev
	goto as
at:
	ew = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[35])))
	ex = m.G5
	if Z != ex {
		goto aE
	}
	ey = m.G5
	if h != ey {
		goto i
	}
	aa = 1
j:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aa == 0 {
		goto aF
	}
	bY = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bY != 0 {
		p = bY
		goto d
	}
	bD = 437
	goto C
q:
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		p = az
		goto d
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dY
	if dY != 0 {
		p = az
		goto d
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	p = az
	goto d
b:
	dW = m.G1
	Fn4444(m, dW+68860, Y, dW+2932)
	a = m.M
	bC = 0
	if O == bC {
		p = bC
		goto d
	}
	az = bC
	aA = O
	goto q
F:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	O = dU
	Y = dV
	goto b
r:
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		O = ax
		Y = ay
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		O = ax
		Y = ay
		goto b
	}
	dT = aw
	dU = ax
	dV = ay
	goto F
aG:
	eH = m.Env.PyUnicode_Equal(m, h, Z)
	a = m.M
	aa = base.B2i32(eH != 0)
	goto j
i:
	bS = 435
	o = m.Env.PyObject_RichCompare(m, h, Z, int32(2))
	a = m.M
	if o != 0 {
		goto aH
	}
	aw = h
	ax = 0
	ay = bS
	goto r
aE:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ez = m.G25
	if a7 == ez {
		goto i
	}
	eA = m.G24
	if a7 != eA {
		goto aI
	}
	if h != Z {
		goto i
	}
	aa = 1
	goto j
aI:
	eB = m.G26
	if a7 != eB {
		goto i
	}
	if h != Z {
		goto aG
	}
	aa = 1
	goto j
aH:
	eC = m.G22
	if o == eC {
		goto G
	}
	eD = m.G21
	if o == eD {
		goto G
	}
	eE = m.G5
	if o != eE {
		goto aJ
	}
G:
	eF = m.G22
	a8 = base.B2i32(o == eF)
aK:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto H
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bV = 0
	if a8 < bV {
		aw = h
		ax = bV
		ay = bS
		goto r
	}
	aa = a8
	goto j
aJ:
	eG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	a8 = eG
	goto aK
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ + 1
aL:
	eI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[36])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b1 == 0 {
		goto aM
	}
	eK = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	R = eK
aN:
	if R != 0 {
		goto aO
	}
	b2 = 0
	bw = g
	bx = b2
	by = 438
	bz = b2
I:
	bA = 0
	ad = bw
	ae = bx
	af = bA
	ag = bA
	ah = by
	ai = bz
	aj = bA
J:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ak = ae
	al = af
	am = ag
	an = ah
	ao = ai
	ap = aj
s:
	bB = 0
	if ao == bB {
		aq = bB
		ar = ak
		as = al
		at = am
		au = an
		av = ap
		goto t
	}
	v = bB
	w = ak
	x = al
	y = am
	z = an
	A = ao
	B = ap
k:
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		aq = v
		ar = w
		as = x
		at = y
		au = z
		av = B
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		aq = v
		ar = w
		as = x
		at = y
		au = z
		av = B
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = v
	ar = w
	as = x
	at = y
	au = z
	av = B
t:
	if at == 0 {
		I = aq
		J = ar
		K = as
		L = au
		N = av
		goto u
	}
	C = aq
	D = ar
	E = as
	F = at
	G = au
	H = av
l:
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dJ {
		I = C
		J = D
		K = E
		L = G
		N = H
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dK
	if dK != 0 {
		I = C
		J = D
		K = E
		L = G
		N = H
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	I = C
	J = D
	K = E
	L = G
	N = H
u:
	if K == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if I == 0 {
		O = J
		Y = L
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		O = J
		Y = L
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ == 0 {
		dT = I
		dU = J
		dV = L
		goto F
	}
	O = J
	Y = L
	goto b
aM:
	eL = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	R = eL
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	b3 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483645), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto L
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	if c == 0 {
		bD = 438
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+87)))
	if eP&16 != 0 {
		goto aP
	}
	b8 = 440
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[39])))
	i = Fn4437(m, eR)
	a = m.M
	if i == 0 {
		l = b8
		goto a
	}
	eS = m.G1
	a9 = 441
	aF = 0
	aG = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aG == aF {
		bw = i
		bx = c
		by = a9
		bz = aF
		goto I
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[40])))
	eU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eV = m.G26
	if eU == eV {
		q = aG
		goto aQ
	}
	b9 = Fn4486(m, aG, eT)
	a = m.M
	if b9 == 0 {
		bw = i
		bx = c
		by = a9
		bz = aF
		goto I
	}
	q = b9
aQ:
	ca = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	eY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	S = Fn4523(m, b+80, 3, eY+48, cb<<25>>31+int32(uint32(cb)>>2)&7)
	a = m.M
	if S != 0 {
		goto aR
	}
	cc = 0
	ad = i
	ae = c
	af = cc
	ag = q
	ah = a9
	ai = aF
	aj = cc
	goto J
a:
	dE = m.G1
	Fn4444(m, dE+68860, l, dE+2932)
	a = m.M
	az = 0
	aA = c
	goto q
M:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	l = dD
	goto a
aS:
	Fn4495(m, ac)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		l = cL
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	dB = 446
	if dA != 0 {
		l = dB
		goto a
	}
	dC = ac
	dD = dB
	goto M
N:
	if bq == 0 {
		ak = c
		al = br
		am = bs
		an = bt
		ao = bu
		ap = bv
		goto s
	}
	ad = bq
	ae = c
	af = br
	ag = bs
	ah = bt
	ai = bu
	aj = bv
	goto J
aP:
	e2 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[43])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cB == 0 {
		goto aT
	}
	e4 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	U = e4
aU:
	if U != 0 {
		goto aV
	}
	l = 443
	goto a
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e0 = m.G27
	if eZ == e0 {
		goto aW
	}
	T = i
	cj = b + 72
	ck = -2147483647
	aH = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	cl = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	s = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[45])))
	if s == 0 {
		ct = T
		cu = S
		cv = aH
		goto aY
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cm + 1
aZ:
	ab = m.Env.PyObject_Vectorcall(m, T, cj, ck, s)
	a = m.M
	Fn4428(m, aH)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	if ab != 0 {
		goto a0
	}
	bc = 0
	ct = bc
	cu = bc
	cv = bc
aY:
	cw = 0
	bq = ct
	br = cu
	bs = cw
	bt = 440
	bu = cv
	bv = cw
	goto N
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cg + 1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	T = ba
	cj = b + 68
	ck = 2
	aH = bb
	goto aX
a0:
	Fn4495(m, ab)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		l = b8
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	cz = 440
	if cy == 0 {
		dC = ab
		dD = cz
		goto M
	}
	l = cz
	goto a
aT:
	e5 = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	U = e5
	goto aU
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	e6 = m.G5
	e7 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[43])))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != e6 {
		goto a3
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if cF == 0 {
		goto a4
	}
	e8 = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, d, aI, c)
	a = m.M
	cG = e8
a5:
	if 0 <= cG {
		goto U
	}
	l = 444
	goto a
x:
	fF = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[43])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if c2 == 0 {
		goto a6
	}
	fH = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	f = fH
a7:
	c3 = 0
	c4 = 448
	if f != 0 {
		goto a8
	}
	v = 0
	w = c
	x = k
	y = e
	z = c4
	A = j
	B = c3
	goto k
U:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a9:
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fy = m.G9
	fz = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[46])))
	if cU == fy {
		goto ba
	}
	fA = m.G33
	if cU != fA {
		goto bb
	}
ba:
	fB = Fn4498(m, g, cV)
	a = m.M
	V = fB
bc:
	if V != 0 {
		goto bd
	}
	bh = 0
	C = bh
	D = c
	E = bh
	F = d
	G = 451
	H = bh
	goto l
a3:
	cH = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if cH == 0 {
		goto be
	}
	fa = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	t = fa
bf:
	if t != 0 {
		goto bg
	}
	l = 445
	goto a
a4:
	e9 = m.Env.PyObject_SetAttr(m, d, aI, c)
	a = m.M
	cG = e9
	goto a5
be:
	fb = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	t = fb
	goto bf
bg:
	cI = Fn4504(m, t, c)
	a = m.M
	if !(0 <= cI) {
		aw = t
		ax = c
		ay = 445
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if cI == 0 {
		goto U
	}
	cL = 446
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[39])))
	e = Fn4437(m, fd)
	a = m.M
	if e == 0 {
		l = cL
		goto a
	}
	fe = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[36])))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cN == 0 {
		goto bh
	}
	fg = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	r = fg
bi:
	bd = 447
	be = 0
	if r != 0 {
		goto bj
	}
	cO = 0
	C = cO
	D = c
	E = cO
	F = e
	G = bd
	H = be
	goto l
bh:
	fh = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	r = fh
	goto bi
bj:
	fi = m.G1
	aJ = m.Env.PyObject_Repr(m, r)
	a = m.M
	if aJ == 0 {
		C = 0
		D = c
		E = r
		F = e
		G = bd
		H = be
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[40])))
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fl = m.G26
	if fk == fl {
		j = aJ
		goto W
	}
	cP = Fn4486(m, aJ, fj)
	a = m.M
	if cP != 0 {
		j = cP
		goto W
	}
	C = 0
	D = c
	E = r
	F = e
	G = bd
	H = be
	goto l
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = m.G26
	if bf != fm {
		goto bk
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		k = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
	k = c
	goto x
bk:
	fn = m.G24
	if bf != fn {
		goto bl
	}
	fo = m.G24
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+44))
	fq = m.T0[fp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aK = fq
Y:
	if aK != 0 {
		k = aK
		goto x
	}
	bg = 0
	v = bg
	w = c
	x = bg
	y = e
	z = 448
	A = j
	B = bg
	goto k
bl:
	fr = m.G25
	if bf == fr {
		fs = m.G25
		ft = *(*int32)(unsafe.Add(a, uint32(fs)+44))
		fu = m.T0[ft].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aK = fu
		goto Y
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[40])))
	fx = m.Env.PyObject_Format(m, c, fw)
	a = m.M
	aK = fx
	goto Y
bb:
	fC = m.Env.PyObject_GetItem(m, g, cV)
	a = m.M
	V = fC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cW = m.Env.PyObject_VectorcallMethod(m, fE, b+80, int32(-2147483645), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	if cW != 0 {
		az = cW
		aA = c
		goto q
	}
	l = 451
	goto a
a6:
	fI = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	f = fI
	goto a7
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fJ = m.G26
	if bi != fJ {
		goto bm
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c5 <= 1073741823 {
		goto bn
	}
	n = f
y:
	aN = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	aO = 7
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = 25
	bl = 31
	bm = 2
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = Fn4523(m, b+80, aO, f0+f1+f2+52, c9<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(c9)>>(uint(bm)%32))&aO|(c8<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(c8)>>(uint(bm)%32))&aO)|(da<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(da)>>(uint(bm)%32))&aO))
	a = m.M
	if W != 0 {
		goto bo
	}
	v = n
	w = c
	x = k
	y = e
	z = 447
	A = j
	B = c3
	goto k
ab:
	if 1073741823 < bj {
		n = aM
		goto y
	}
	c7 = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		n = aM
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = aM
	goto y
bm:
	fK = m.G24
	if bi != fK {
		goto bp
	}
	fL = m.G24
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aL = fN
ac:
	if aL != 0 {
		goto bq
	}
	v = 0
	w = c
	x = k
	y = e
	z = c4
	A = j
	B = f
	goto k
bn:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	aM = f
	bj = c6
	goto ab
bp:
	fO = m.G25
	if bi == fO {
		fP = m.G25
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aL = fR
		goto ac
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[40])))
	fU = m.Env.PyObject_Format(m, f, fT)
	a = m.M
	aL = fU
	goto ac
bq:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = aL
	bj = fV
	goto ab
bo:
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G27
	if f3 == f4 {
		goto br
	}
	aP = 0
	dl = b + 72
	X = e
	dm = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	dn = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f5
	u = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[45])))
	if u != 0 {
		goto bt
	}
	dv = aP
	dw = X
	dx = W
bu:
	dy = 0
	bq = dv
	br = dy
	bs = dw
	bt = 446
	bu = dy
	bv = dx
	goto N
br:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dh {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dh + 1
bv:
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < di {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = di + 1
bw:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	aP = bo
	dl = b + 68
	X = bn
	dm = 2
	goto bs
bt:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = do + 1
bx:
	ac = m.Env.PyObject_Vectorcall(m, X, dl, dm, u)
	a = m.M
	Fn4428(m, aP)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	if ac != 0 {
		goto aS
	}
	bp = 0
	dv = bp
	dw = bp
	dx = bp
	goto bu
}
func Fn5166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dY, b, a9, ao, ba, aC, bb, aD, bc, aE, bd, dZ, d0, aF, be int32
	var aG, bf, aH, bg, ap, d1, d2, d3, d4, d5, bh, bi, aI, aJ, d6, aK int32
	var aL, P, Q, d7, d8, d9, ea, bj, eb, d, H, e, ec, ed, ee, bk int32
	var bl, bm, bn, aM, ef, eg, bo, bp, t, bq, eh, ei, br, ej, bs, ek int32
	var el, v, bt, aN, em, bu, en, bv, eo, ep, w, bw, bx, eq, er, es int32
	var by, bz, bA, bB, B, bC, bD, bE, bF, bG, et, eu, ev, ew, ex, ey int32
	var ez, R, bH, bI, bJ, eA, bK, bL, bM, c, bN, bO, ab, eB, bP, S int32
	var bQ, bR, eC, eD, T, aO, bS, bT, bU, eE, aP, ac, bV, eF, eG, bW int32
	var U, bX, bY, bZ, b0, eH, eI, aQ, b1, b2, eJ, eK, b3, eL, b4, eM int32
	var eN, f, g, b5, eO, aR, eP, ad, b6, b7, eQ, eR, eS, b8, x, eT int32
	var b9, eU, ca, eV, eW, h, cb, cc, cd, ce, eX, aS, eY, ae, cf, cg int32
	var eZ, e0, e1, ch, I, j, ci, cj, aT, e2, ck, cl, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, aq, fe, ar, aU, cm, u, cn, ff, fg int32
	var fh, co, V, cp, cq, cr, fi, aV, fj, af, cs, ct, fk, fl, fm, cu int32
	var W, fn, fo, aW, aX, cv, cw, cx, cy, ag, X, cz, cA, as, cB, cC int32
	var cD, cE, cF, cG, cH, cI, aY, cJ, cK, at, fp, fq, C, fr, cL, fs int32
	var cM, ft, fu, y, cN, cO, fv, fw, aZ, a0, cP, cQ, cR, cS, au, cT int32
	var Y, cU, cV, fx, J, cW, Z, cX, cY, cZ, c0, c1, c2, fy, fz, fA int32
	var c3, c4, c5, c6, c7, c8, c9, a1, a2, a3, da, db, dc, dd, a4, a5 int32
	var de, df, dg, a6, dh, ah, K, ai, aj, aa, ak, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, r, k, l, n, o, p int32
	var q, dx, dy, dz, dA, dB, dC, dD, dE, dF, z, A, D, dG, a7, L int32
	var N, O, dH, dI, E, F, G, dJ, dK, s, i, av, dL, dM, aw, dN int32
	var dO, ax, dP, dQ, al, ay, fB, fC, fD, az, dR, dS, aA, dT, dU, aB int32
	var dV, dW, dX, am, an int32
	var fE, fF int64
	_, _, _ = d3, ex, fD
	a8 = 0
	dY = m.G0
	b = dY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a9 = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fF
	if l3 == a8 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
		goto x
	}
	ba = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 18444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 27185
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ap+122245, b+16)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	dX = m.G1
	Fn4944(m, dX+18408, 318, dX+3579)
	a = m.M
	am = 0
	an = b
i:
	m.G0 = an + 128
	return am
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dR {
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dS
	if dS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 18444
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 27185
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, ay+122245, b+48)
	a = m.M
	goto g
aq:
	al = Q + 2
	goto d
ar:
	al = Q + 3
	goto d
as:
	al = l2 + aJ
	goto d
j:
	eb = m.G22
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eb == e {
		goto A
	}
	ec = m.G21
	if e == ec {
		goto A
	}
	ed = m.G5
	if e != ed {
		goto at
	}
A:
	ee = m.G22
	bm = base.B2i32(e == ee)
au:
	if bm != 0 {
		goto av
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		s = d
		i = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
	s = d
	i = b
c:
	av = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if av == 0 {
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if aw == 0 {
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dN {
		goto n
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dO
	if dO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if ax == 0 {
		am = s
		an = i
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		am = s
		an = i
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		am = s
		an = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	am = s
	an = i
	goto i
B:
	bh = 3
	bi = l2 & bh
	if bi == bh {
		aL = l2
		goto aw
	}
	aI = b + 104 + l2<<2
	aJ = 0
ax:
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d6 == 0 {
		goto as
	}
	aK = aJ + 1
	if bi^aK != 3 {
		aI = aI + 4
		aJ = aK
		goto ax
	}
	aL = l2 + aK
aw:
	if uint32(l2) < 3 {
		goto j
	}
	P = b + 104 + aL<<2
	Q = aL
ay:
	d7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if d7 == 0 {
		al = Q
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if d8 != 0 {
		goto az
	}
	al = Q + 1
	goto d
an:
	d4 = m.G1
	d5 = Fn5146(m, l3, ba, b+80, b+104, l2, ao, d4+18444)
	a = m.M
	if d5 < 0 {
		goto g
	}
	goto B
x:
	if l2 != 3 {
		goto ap
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	goto j
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dZ = m.G1
	d0 = Fn5146(m, l3, ba, b+80, b+104, l2, ao, dZ+18444)
	a = m.M
	if d0 < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto B
z:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto y
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	goto z
az:
	d9 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if d9 == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if ea == 0 {
		goto ar
	}
	bj = Q + 4
	if bj != 3 {
		P = P + 16
		Q = bj
		goto ay
	}
	goto j
e:
	if G == 0 {
		s = E
		i = F
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		s = E
		i = F
		goto c
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		s = E
		i = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	s = E
	i = F
	goto c
f:
	dH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dH {
		E = L
		F = b
		G = N
		goto e
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dI
	if dI != 0 {
		E = L
		F = b
		G = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	E = L
	F = b
	G = N
	goto e
a:
	dG = m.G1
	Fn4944(m, dG+18408, D, dG+3579)
	a = m.M
	a7 = 0
	if A == a7 {
		E = a7
		F = b
		G = z
		goto e
	}
	L = a7
	N = z
	O = A
	goto f
at:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bk <= bl {
		bm = bl
		goto au
	}
	z = bk
	A = 0
	D = 328
	goto a
av:
	aM = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[55])))
	bo = m.Env.PySequence_Contains(m, d, eg)
	a = m.M
	if !(aM <= bo) {
		z = aM
		A = 0
		D = 330
		goto a
	}
	if bo != 1 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		s = d
		i = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
	s = d
	i = b
	goto c
aG:
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		dF = aM
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bq + 1
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(eh))) = H
	ei = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[56])))
	ej = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bs == 0 {
		goto aI
	}
	ek = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, H, br)
	a = m.M
	v = ek
aJ:
	bt = 0
	aN = 335
	if v != 0 {
		goto aK
	}
	bA = 0
aL:
	bB = 0
	ah = bA
	K = bB
	ai = bt
	aj = bB
	aa = t
	ak = aN
o:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto D
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if K == 0 {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if ah == 0 {
		z = ai
		A = aj
		D = ak
		goto a
	}
	dm = ah
	dn = 0
	do = ai
	dp = aj
	dq = ak
aM:
	dr = dm
	ds = dn
	dt = 0
	du = do
	dv = dp
	dw = dq
aN:
	r = dr
	k = ds
	l = dt
	n = du
	o = dv
	p = dw
	q = 0
b:
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto E
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if k == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if l == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if q == 0 {
		z = n
		A = o
		D = p
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		z = n
		A = o
		D = p
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		z = n
		A = o
		D = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = n
	A = o
	D = p
	goto a
C:
	z = dF
	A = 0
	D = 335
	goto a
aI:
	el = m.Env.PyObject_GetAttr(m, H, br)
	a = m.M
	v = el
	goto aJ
s:
	dh = 0
	ah = dh
	K = a6
	ai = bt
	aj = dh
	aa = t
	ak = aN
	goto o
F:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	if bF == 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG != 0 {
		goto aP
	}
aO:
	et = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	eu = m.G1
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+64768, b)
	a = m.M
	a6 = B
	goto s
aK:
	em = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[57])))
	en = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bv == 0 {
		goto aQ
	}
	eo = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, v, bu)
	a = m.M
	w = eo
aR:
	if w == 0 {
		a6 = v
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[57])))
	es = m.Env.PyObject_GetOptionalAttr(m, H, er, b+80)
	a = m.M
	if es != 0 {
		goto aS
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = by + 1
aT:
	B = w
	goto F
aQ:
	ep = m.Env.PyObject_GetAttr(m, v, bu)
	a = m.M
	w = ep
	goto aR
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz != 0 {
		B = bz
		goto F
	}
	bA = w
	goto aL
aP:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[58])))
	R = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, B, ez)
	a = m.M
	if R == 0 {
		a6 = B
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	bJ = 0
	eA = m.Env.PyList_Extend(m, t, R)
	a = m.M
	if !(bJ <= eA) {
		bK = 0
		ah = R
		K = bJ
		ai = bK
		aj = bK
		aa = t
		ak = aN
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	c = m.Env.PyList_AsTuple(m, t)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if c == 0 {
		dF = 0
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
	if ab == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= eB {
		goto aU
	}
	bP = 0
	a4 = bP
	a5 = bP
aV:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
aW:
	if a5 != 0 {
		L = d
		N = a4
		O = a5
		goto f
	}
	E = d
	F = b
	G = a4
	goto e
aU:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ + 1
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bR + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	T = 0
	aO = m.Env.PyObject_VectorcallMethod(m, eD, b+80, int32(-2147483646), T)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	bU = 336
	if aO != 0 {
		goto aZ
	}
	da = 0
	db = S
	dc = bU
a0:
	dd = 0
	r = c
	k = dd
	l = dd
	n = da
	o = db
	p = dc
	q = T
	goto b
aZ:
	eE = m.G5
	if aO != eE {
		f = aO
		g = S
		goto N
	}
	aP = c + 20
	ac = S
	bV = 0
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eG = m.G5
	bW = bV + 1
	if bW < eF {
		goto a2
	}
	a4 = eG
	a5 = ac
	goto aV
N:
	b5 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[60])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[61])))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aR, eP)
	a = m.M
	if ad == 0 {
		goto a3
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		x = ad
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6 + 1
	x = ad
O:
	eT = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[62])))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if ca == 0 {
		goto a4
	}
	eV = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, x, b9)
	a = m.M
	h = eV
a5:
	cb = 340
	if h != 0 {
		goto a6
	}
	r = c
	k = x
	l = 0
	n = f
	o = g
	p = cb
	q = T
	goto b
a7:
	f = aQ
	g = U
	goto N
a2:
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
a8:
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aQ = m.Env.PyObject_VectorcallMethod(m, eI, b+80, int32(-2147483646), int32(0))
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	eJ = m.G5
	if aQ == 0 {
		dm = c
		dn = 0
		do = eJ
		dp = U
		dq = bU
		goto aM
	}
	eK = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < b3 {
		goto R
	}
	eL = m.G5
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = b4
	if b4 != 0 {
		goto R
	}
	eM = m.G5
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
R:
	eN = m.G5
	if aQ == eN {
		aP = aP + 4
		ac = U
		bV = bW
		goto a1
	}
	goto a7
S:
	da = f
	db = g
	dc = 340
	goto a0
a3:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto ba
	}
	eQ = m.G13
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, b7, eR)
	a = m.M
	if eS == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b8 = Fn4947(m, aR)
	a = m.M
	if b8 == 0 {
		goto S
	}
	x = b8
	goto O
a4:
	eW = m.Env.PyObject_GetAttr(m, x, b9)
	a = m.M
	h = eW
	goto a5
a6:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	ce = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[60])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[63])))
	eY = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aS, eY)
	a = m.M
	if ae == 0 {
		goto bb
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		I = ae
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf + 1
	I = ae
U:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	j = Fn4931(m, I, b+80|4, -2147483648)
	a = m.M
	if j != 0 {
		goto bc
	}
	r = c
	k = I
	l = h
	n = f
	o = g
	p = 341
	q = T
	goto b
u:
	r = c
	k = 0
	l = a1
	n = f
	o = g
	p = a2
	q = a3
	goto b
V:
	a1 = h
	a2 = 341
	a3 = T
	goto u
bb:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bd
	}
	eZ = m.G13
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cg, e0)
	a = m.M
	if e1 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	ch = Fn4947(m, aS)
	a = m.M
	if ch == 0 {
		goto V
	}
	I = ch
	goto U
bc:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e2 = m.G26
	if aT != e2 {
		goto be
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto bf
	}
	u = j
v:
	cn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+16))
	V = Fn5155(m, b+80, 3, fh+132, co<<25>>31+int32(uint32(co)>>2)&7)
	a = m.M
	if V != 0 {
		goto bg
	}
	r = c
	k = u
	l = h
	n = f
	o = g
	p = 341
	q = T
	goto b
X:
	if 1073741823 < aU {
		u = ar
		goto v
	}
	cm = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		u = ar
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = ar
	goto v
be:
	e3 = m.G24
	if aT != e3 {
		goto bh
	}
	e4 = m.G24
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+44))
	e6 = m.T0[e5].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aq = e6
Y:
	if aq != 0 {
		goto bi
	}
	r = c
	k = 0
	l = h
	n = f
	o = g
	p = 341
	q = j
	goto b
bf:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ar = j
	aU = cl
	goto X
bh:
	e7 = m.G25
	if aT == e7 {
		e8 = m.G25
		e9 = *(*int32)(unsafe.Add(a, uint32(e8)+44))
		fa = m.T0[e9].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aq = fa
		goto Y
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[66])))
	fd = m.Env.PyObject_Format(m, j, fc)
	a = m.M
	aq = fd
	goto Y
bi:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = aq
	aU = fe
	goto X
bg:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	cr = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[60])))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[67])))
	fj = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aV, fj)
	a = m.M
	if af == 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		W = af
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	W = af
aa:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = m.G27
	if fn == fo {
		goto bk
	}
	ag = h
	X = 0
	cz = b + 120
	cA = -2147483646
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	as = Fn4931(m, ag, cz, cA)
	a = m.M
	if X == 0 {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto w
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto ac
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ad:
	aY = 0
	if as == aY {
		c8 = cb
		goto ae
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto af
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	at = 346
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[68])))
	C = Fn4925(m, fq)
	a = m.M
	if C == 0 {
		c8 = at
		goto ae
	}
	fr = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[69])))
	fs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cM == 0 {
		goto bm
	}
	ft = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, C, cL)
	a = m.M
	y = ft
bn:
	if y == 0 {
		dr = c
		ds = C
		dt = aY
		du = f
		dv = g
		dw = at
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	fv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fw = m.G27
	if fv == fw {
		goto bo
	}
	au = 0
	cT = b + 120
	Y = y
	cU = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	cV = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fx
	J = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[71])))
	if J == 0 {
		a1 = au
		a2 = at
		a3 = Y
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
bq:
	Z = m.Env.PyObject_Vectorcall(m, Y, cT, cU, J)
	a = m.M
	Fn4894(m, au)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto ai
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	if Z != 0 {
		goto br
	}
	c1 = 0
	a1 = c1
	a2 = at
	a3 = c1
	goto u
aj:
	r = c
	k = 0
	l = h
	n = f
	o = g
	p = 342
	q = V
	goto b
bj:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bs
	}
	fk = m.G13
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, ct, fl)
	a = m.M
	if fm == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cu = Fn4947(m, aV)
	a = m.M
	if cu == 0 {
		goto aj
	}
	W = cu
	goto aa
bk:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cv {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cv + 1
bt:
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	ag = aW
	X = aX
	cz = b + 116
	cA = 3
	goto bl
ae:
	c9 = 0
	r = c
	k = c9
	l = aY
	n = f
	o = g
	p = c8
	q = c9
	goto b
bm:
	fu = m.Env.PyObject_GetAttr(m, C, cL)
	a = m.M
	y = fu
	goto bn
bo:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cP + 1
bv:
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cQ + 1
bw:
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	au = a0
	cT = b + 116
	Y = aZ
	cU = 2
	goto bp
br:
	c2 = 0
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[55])))
	fA = m.Env.PyObject_SetItem(m, d, fz, Z)
	a = m.M
	if !(c2 <= fA) {
		ah = c
		K = c2
		ai = f
		aj = g
		aa = Z
		ak = 346
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c3 {
		goto am
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c4
	if c4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c5 + 1
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		L = d
		N = f
		O = g
		goto f
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		L = d
		N = f
		O = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = d
	N = f
	O = g
	goto f
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dY, c, bp, dZ, ar, bq, aN, br, aO, bs, d0, d1, aP, bt, aQ, bu int32
	var as, d2, d3, d4, d5, d6, bv, aR, aS, bw, d7, bx, by, aT, J, K int32
	var d8, d9, ea, eb, bz, L, aU, bA, k, bB, bC, ec, aV, ed, Z, bD int32
	var bE, ee, ef, eg, bF, l, bG, eh, ei, bH, bI, bJ, bK, bL, at, aW int32
	var ej, bM, bN, ek, aX, au, av, aw, bO, ax, d, aa, aY, h, i, f int32
	var n, el, em, bP, en, aZ, bQ, a0, bR, a1, bS, a2, bT, bU, eo, ep int32
	var eq, bV, bW, bX, bY, g, D, bZ, er, es, b0, b1, ay, b2, et, b3 int32
	var a3, b4, b5, ab, eu, ev, ew, ex, b6, b7, b8, ey, ez, eA, az, b9 int32
	var a4, ca, a5, cb, cc, ac, ad, cd, ce, o, cf, cg, eB, a6, N, ae int32
	var eC, eD, ch, ci, cj, ck, cl, j, b, cm, cn, co, cp, eE, eF, eG int32
	var cq, eH, eI, e, cr, cs, ct, cu, cv, cw, a7, cx, aA, eJ, af, eK int32
	var eL, a8, eM, eN, eO, eP, cy, s, eQ, eR, eS, eT, eU, a9, cz, cA int32
	var cB, eV, eW, ag, eX, eY, ba, eZ, e0, e1, cC, t, e2, e3, e4, e5 int32
	var e6, bb, cD, cE, e7, ah, cF, cG, ai, cH, e8, cI, e9, cJ, fa, fb int32
	var p, cK, cL, cM, fc, fd, aj, cN, bc, cO, cP, cQ, cR, cS, fe, bd int32
	var cT, aB, ff, ak, fg, fh, be, fi, fj, fk, fl, cU, u, fm, fn, fo int32
	var fp, fq, bf, cV, cW, cX, fr, fs, al, ft, fu, bg, fv, fw, fx, cY int32
	var v, fy, fz, fA, fB, fC, bh, cZ, c0, fD, am, c1, c2, an, c3, fE int32
	var c4, fF, c5, fG, fH, E, fI, fJ, c6, c7, c8, q, c9, da, db, aC int32
	var dc, fK, fL, dd, de, df, dg, aD, dh, B, di, dj, dk, dl, dm, dn int32
	var do, dp, bi, fM, dq, dr, fN, fO, fP, bj, bk, bl, r, w, x, y int32
	var z, A, ds, dt, du, dv, dw, dx, dy, bm, O, P, Q, R, S, ao int32
	var T, U, dz, dA, dB, dC, dD, dE, dF, dG, bn, V, W, X, Y, dH int32
	var fQ, bo, aE, aF, aG, aH, dI, F, G, H, I, dJ, dK, dL, dM, dN int32
	var dO, C, aI, dP, dQ, aJ, dR, dS, ap, aK, fR, fS, fT, aL, dT, dU int32
	var aM, dV, dW, dX, aq int32
	var fU int64
	_, _, _, _, _ = d4, ex, eA, fP, fT
	dY = m.G0
	c = dY - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	bp = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dZ
	fU = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fU
	if l3 == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto f
	}
	if ar == 0 {
		goto K
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto L
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as + 23163
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as + 27185
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, as+122245, c+48)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aM == 0 {
		goto t
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dV {
		goto t
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW
	if dW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
t:
	dX = m.G1
	Fn4944(m, dX+23112, 2500, dX+3579)
	a = m.M
	aq = 0
h:
	m.G0 = c + 128
	return aq
f:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aL == 0 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dT {
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dU
	if dU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aK + 23163
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aK + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aK + 27185
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, aK+122245, c+80)
	a = m.M
	goto f
aA:
	ap = J + 2
	goto d
aB:
	ap = J + 3
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bA = 0
	k = m.Env.PyList_New(m, bA)
	a = m.M
	if k != 0 {
		goto aC
	}
	bB = m.G1
	Fn4944(m, bB+23112, 2502, bB+3579)
	a = m.M
	C = bA
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aI == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aJ == 0 {
		aq = C
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dR {
		aq = C
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dS
	if dS != 0 {
		aq = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = C
	goto h
M:
	bv = (2 - l2) & 3
	if bv == 0 {
		aT = l2
		goto aD
	}
	aR = l2
	aS = c + 120 + l2<<2
	bw = bv
aE:
	d7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if d7 == 0 {
		ap = aR
		goto d
	}
	bx = aR + 1
	by = bw + -1
	if by != 0 {
		aR = bx
		aS = aS + 4
		bw = by
		goto aE
	}
	aT = bx
aD:
	if uint32(l2+1) < 3 {
		goto i
	}
	J = aT
	K = c + 120 + aT<<2
aF:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d8 == 0 {
		ap = J
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if d9 != 0 {
		goto aG
	}
	ap = J + 1
	goto d
ax:
	d5 = m.G1
	d6 = Fn5146(m, l3, bq, c+104, c+120, l2, ar, d5+23163)
	a = m.M
	if d6 < 0 {
		goto f
	}
	goto M
K:
	if l2 != 2 {
		goto az
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aQ
	goto i
L:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aO
	d0 = m.G1
	d1 = Fn5146(m, l3, bq, c+104, c+120, l2, ar, d0+23163)
	a = m.M
	if d1 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto M
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aN
	goto L
aG:
	ea = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if ea == 0 {
		goto aA
	}
	eb = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eb == 0 {
		goto aB
	}
	bz = J + 4
	if bz != 2 {
		J = bz
		K = K + 16
		goto aF
	}
	goto i
aC:
	bC = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[60])))
	aV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[74])))
	ed = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aV, ed)
	a = m.M
	if Z == 0 {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bD {
		l = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bD + 1
	l = Z
N:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eh = m.G28
	if bG == eh {
		goto aM
	}
	ei = m.G29
	if bG != ei {
		goto aN
	}
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH <= 1073741823 {
		goto aO
	}
	ax = 0
	d = l
	aa = 0
v:
	aY = 0
	h = aY
	i = aY
	f = aY
	n = ax
c:
	if aa != 0 {
		goto aP
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G28
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if el != em {
		goto aQ
	}
	if bP <= n {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(en+n<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bQ < 1073741824 {
		a1 = aZ
		bS = bQ
		goto O
	}
	a2 = aZ
P:
	g = a2
	D = n + 1
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = m.G29
	if bZ == er {
		goto aS
	}
	es = m.G28
	if bZ != es {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b0 != 2 {
		ab = b0
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		b3 = b1
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b2 + 1
	et = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = et
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b4 <= 1073741823 {
		a5 = a3
		cb = ay
		cc = b4
		goto R
	}
	ac = a3
	ad = ay
S:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		j = ac
		b = ad
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce == 0 {
		cj = g
		ck = ac
		cl = ad
		goto T
	}
	j = ac
	b = ad
l:
	if h == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+87)))
	if eF&16 == 0 {
		goto U
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cq == 0 {
		goto U
	}
	eH = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, L, b)
	a = m.M
	e = eH
aV:
	if e != 0 {
		goto aW
	}
	cr = 0
	di = cr
	dj = f
	dk = cr
	dl = 2505
aX:
	O = di
	P = b
	Q = j
	R = dj
	S = dk
	ao = d
	T = dl
	U = 0
V:
	dz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dz {
		goto W
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA
	if dA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if S == 0 {
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dD {
		goto z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dE
	if dE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if U == 0 {
		V = P
		W = Q
		X = R
		Y = T
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		V = P
		W = Q
		X = R
		Y = T
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		V = P
		W = Q
		X = R
		Y = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = P
	W = Q
	X = R
	Y = T
e:
	dH = m.G1
	Fn4944(m, dH+23112, Y, dH+3579)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = fQ
	aE = 0
	aF = V
	aG = W
	aH = X
aY:
	if 1073741823 < bo {
		F = aE
		G = aF
		H = aG
		I = aH
		goto A
	}
	dI = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		F = aE
		G = aF
		H = aG
		I = aH
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = aE
	G = aF
	H = aG
	I = aH
A:
	if G == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	if I == 0 {
		C = F
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dN {
		C = F
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dO
	if dO != 0 {
		C = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = F
	goto j
X:
	bn = 0
	V = bn
	W = bn
	X = bn
	Y = 2503
	goto e
aL:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aZ
	}
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bE, ef)
	a = m.M
	if eg == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bF = Fn4947(m, aV)
	a = m.M
	if bF == 0 {
		goto X
	}
	l = bF
	goto N
Y:
	bm = 0
	O = bm
	P = du
	Q = dv
	R = dw
	S = bm
	ao = dx
	T = dy
	U = bm
	goto V
a:
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if z == 0 {
		V = w
		W = x
		X = y
		Y = A
		goto e
	}
	du = w
	dv = x
	dw = y
	dx = z
	dy = A
	goto Y
aa:
	if 1073741823 < aX {
		ax = au
		d = av
		aa = aw
		goto v
	}
	bO = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		ax = au
		d = av
		aa = aw
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = au
	d = av
	aa = aw
	goto v
aN:
	bK = 2503
	bL = 0
	at = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if at != 0 {
		goto a0
	}
	aW = 0
	r = l
	w = bL
	x = aW
	y = aW
	z = aW
	A = bK
	goto a
aO:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	bJ = 0
	aX = bI
	au = bJ
	av = l
	aw = bJ
	goto aa
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(ej)+112))
	if bM == 0 {
		bN = 0
		r = l
		w = bL
		x = bN
		y = bN
		z = at
		A = bK
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = ek
	au = -1
	av = at
	aw = bM
	goto aa
D:
	O = bj
	P = h
	Q = i
	R = f
	S = N
	ao = d
	T = bk
	U = bl
	goto V
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto ac
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	dp = 2503
	bi = 0
	fM = Fn5162(m)
	a = m.M
	if fM == bi {
		goto a1
	}
	bj = 0
	bk = dp
	bl = bi
	goto D
b:
	r = b
	w = b
	x = j
	y = e
	z = d
	A = B
	goto a
m:
	dh = 0
	di = dh
	dj = e
	dk = dh
	dl = aD
	goto aX
a2:
	r = df
	w = b
	x = j
	y = e
	z = d
	A = dg
	goto a
k:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto ad
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if bX <= 1073741823 {
		goto a3
	}
	F = k
	G = h
	H = i
	I = f
	goto A
aP:
	bT = m.T0[aa].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bT != 0 {
		g = bT
		D = n
		goto aR
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto k
	}
	eo = m.G18
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = Fn4968(m, bU, ep)
	a = m.M
	if eq != 0 {
		goto a4
	}
	du = h
	dv = i
	dw = f
	dx = d
	dy = 2503
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
	a2 = a1
	goto P
aQ:
	if bP <= n {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		a2 = a0
		goto P
	}
	a1 = a0
	bS = bR
	goto O
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a3:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	bo = bY
	aE = k
	aF = h
	aG = i
	aH = f
	goto aY
T:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	j = ck
	b = cl
	goto l
aT:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto a5
	}
	r = g
	w = h
	x = i
	y = f
	z = d
	A = 2503
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cc + 1
	ac = a5
	ad = cb
	goto S
a6:
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b9 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b9 + 1
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= ca {
		ac = a4
		ad = az
		goto S
	}
	a5 = a4
	cb = az
	cc = ca
	goto R
Q:
	if ab < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	eu = m.G1
	ev = m.G17
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+122329, c)
	a = m.M
	r = g
	w = h
	x = i
	y = f
	z = d
	A = 2503
	goto a
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b5 == 2 {
		goto a6
	}
	ab = b5
	goto Q
a8:
	b6 = 2503
	if ab < 0 {
		r = g
		w = h
		x = i
		y = f
		z = d
		A = b6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	b7 = m.G1
	if ab == 1 {
		goto a9
	}
	b8 = 27185
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7 + b8
	ey = m.G17
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, b7+52540, c+16)
	a = m.M
	r = g
	w = h
	x = i
	y = f
	z = d
	A = b6
	goto a
a9:
	b8 = 122704
	goto ba
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	eB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eB)+112))
	N = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if N == 0 {
		dm = 0
		goto ab
	}
	ae = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ae == 0 {
		dm = 1
		goto ab
	}
	eC = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eD = Fn5165(m, eC, 2)
	a = m.M
	if !(0 <= eD) {
		bj = ae
		bk = 2503
		bl = o
		goto D
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		j = ae
		b = N
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		j = ae
		b = N
		goto l
	}
	cj = o
	ck = ae
	cl = N
	goto T
U:
	eI = m.Env.PyObject_GetAttr(m, L, b)
	a = m.M
	e = eI
	goto aV
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
bb:
	if f == 0 {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto af
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if e == j {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		aA = a7
		goto bc
	}
	cx = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	aA = cx
bc:
	eJ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[75])))
	eK = m.G5
	if af != eK {
		goto bd
	}
	eL = m.G5
	if b != eL {
		goto n
	}
	ai = aA
F:
	if 1073741823 < ai {
		goto G
	}
	cH = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	e8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[76])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cJ == 0 {
		goto be
	}
	fa = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, aU, cI)
	a = m.M
	p = fa
bf:
	cK = 2510
	if p == 0 {
		aD = cK
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cL + 1
bg:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cM
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	aj = m.Env.PyObject_VectorcallMethod(m, fd, c+104, int32(-2147483647), cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto H
	}
	bc = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		cP = bc
		goto bh
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto H
	}
	cP = cO
bh:
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if aj == 0 {
		aD = cK
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto ag
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	fe = m.G5
	if aj == fe {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
bi:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		aB = bd
		goto bj
	}
	cT = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	aB = cT
bj:
	ff = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[77])))
	fg = m.G5
	if ak != fg {
		goto bk
	}
	fh = m.G5
	if b != fh {
		goto o
	}
	an = aB
I:
	if 1073741823 < an {
		goto J
	}
	c3 = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
J:
	fE = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[78])))
	fF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if c5 == 0 {
		goto bl
	}
	fG = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, L, c4)
	a = m.M
	E = fG
bm:
	if E != 0 {
		goto bn
	}
	aD = 2515
	goto m
ah:
	if cB != 0 {
		goto bo
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = eV
	goto F
n:
	cy = 2509
	s = m.Env.PyObject_RichCompare(m, b, af, int32(3))
	a = m.M
	if s == 0 {
		B = cy
		goto b
	}
	eQ = m.G22
	if s == eQ {
		goto ai
	}
	eR = m.G21
	if s == eR {
		goto ai
	}
	eS = m.G5
	if s != eS {
		goto bp
	}
ai:
	eT = m.G22
	a9 = base.B2i32(s == eT)
bq:
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	if a9 < 0 {
		B = cy
		goto b
	}
	cB = a9
	goto ah
bd:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eM = m.G25
	if a8 == eM {
		goto n
	}
	eN = m.G24
	if a8 != eN {
		goto br
	}
	if b == af {
		ai = aA
		goto F
	}
	goto n
br:
	eO = m.G26
	if a8 != eO {
		goto n
	}
	if b == af {
		ai = aA
		goto F
	}
	eP = m.Env.PyUnicode_Equal(m, b, af)
	a = m.M
	cB = base.B2i32(eP == 0)
	goto ah
bp:
	eU = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	a9 = eU
	goto bq
bo:
	eW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[79])))
	eX = m.G5
	if ag != eX {
		goto bs
	}
	eY = m.G5
	if b != eY {
		goto p
	}
	ah = 0
q:
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cF {
		goto ak
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	if cG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	if ah != 0 {
		goto bi
	}
	goto G
bt:
	e7 = m.Env.PyUnicode_Equal(m, b, ag)
	a = m.M
	ah = base.B2i32(e7 == 0)
	goto q
p:
	cC = 2509
	t = m.Env.PyObject_RichCompare(m, b, ag, int32(3))
	a = m.M
	if t == 0 {
		B = cC
		goto b
	}
	e2 = m.G22
	if t == e2 {
		goto al
	}
	e3 = m.G21
	if t == e3 {
		goto al
	}
	e4 = m.G5
	if t != e4 {
		goto bu
	}
al:
	e5 = m.G22
	bb = base.B2i32(t == e5)
bv:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto am
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	if bb < 0 {
		B = cC
		goto b
	}
	ah = bb
	goto q
bs:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eZ = m.G25
	if ba == eZ {
		goto p
	}
	e0 = m.G24
	if ba != e0 {
		goto bw
	}
	if b != ag {
		goto p
	}
	ah = 0
	goto q
bw:
	e1 = m.G26
	if ba != e1 {
		goto p
	}
	if b != ag {
		goto bt
	}
	ah = 0
	goto q
bu:
	e6 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bb = e6
	goto bv
be:
	fb = m.Env.PyObject_GetAttr(m, aU, cI)
	a = m.M
	p = fb
	goto bf
an:
	goto a2
ao:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto bx
	}
	aD = 2518
	goto m
ap:
	if cX != 0 {
		goto by
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)))
	an = fr
	goto I
o:
	cU = 2514
	u = m.Env.PyObject_RichCompare(m, b, ak, int32(3))
	a = m.M
	if u == 0 {
		B = cU
		goto b
	}
	fm = m.G22
	if u == fm {
		goto aq
	}
	fn = m.G21
	if u == fn {
		goto aq
	}
	fo = m.G5
	if u != fo {
		goto bz
	}
aq:
	fp = m.G22
	bf = base.B2i32(u == fp)
bA:
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		goto ar
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if bf < 0 {
		B = cU
		goto b
	}
	cX = bf
	goto ap
bk:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = m.G25
	if be == fi {
		goto o
	}
	fj = m.G24
	if be != fj {
		goto bB
	}
	if b == ak {
		an = aB
		goto I
	}
	goto o
bB:
	fk = m.G26
	if be != fk {
		goto o
	}
	if b == ak {
		an = aB
		goto I
	}
	fl = m.Env.PyUnicode_Equal(m, b, ak)
	a = m.M
	cX = base.B2i32(fl == 0)
	goto ap
bz:
	fq = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bf = fq
	goto bA
by:
	fs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[80])))
	ft = m.G5
	if al != ft {
		goto bC
	}
	fu = m.G5
	if b != fu {
		goto r
	}
	am = 0
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c1 {
		goto as
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	if c2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
as:
	if am != 0 {
		goto ao
	}
	goto J
bD:
	fD = m.Env.PyUnicode_Equal(m, b, al)
	a = m.M
	am = base.B2i32(fD == 0)
	goto s
r:
	cY = 2514
	v = m.Env.PyObject_RichCompare(m, b, al, int32(3))
	a = m.M
	if v == 0 {
		B = cY
		goto b
	}
	fy = m.G22
	if v == fy {
		goto at
	}
	fz = m.G21
	if v == fz {
		goto at
	}
	fA = m.G5
	if v != fA {
		goto bE
	}
at:
	fB = m.G22
	bh = base.B2i32(v == fB)
bF:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	if bh < 0 {
		B = cY
		goto b
	}
	am = bh
	goto s
bC:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = m.G25
	if bg == fv {
		goto r
	}
	fw = m.G24
	if bg != fw {
		goto bG
	}
	if b != al {
		goto r
	}
	am = 0
	goto s
bG:
	fx = m.G26
	if bg != fx {
		goto r
	}
	if b != al {
		goto bD
	}
	am = 0
	goto s
bE:
	fC = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bh = fC
	goto bF
bl:
	fH = m.Env.PyObject_GetAttr(m, L, c4)
	a = m.M
	E = fH
	goto bm
bn:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[81])))
	c6 = m.Env.PySequence_Contains(m, E, fJ)
	a = m.M
	if !(0 <= c6) {
		df = E
		dg = 2515
		goto an
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto av
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	if c6 != 0 {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	goto ao
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = e
	db = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if db <= aC {
		goto aw
	}
	if aC <= db>>1 {
		goto aw
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dc {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dc + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC + 1
	fK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(fK+aC<<2))) = q
bK:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = b
	i = j
	f = e
	n = D
	goto c
aw:
	fL = m.Env.PyList_Append(m, k, q)
	a = m.M
	if fL != -1 {
		goto bK
	}
	df = q
	dg = 2518
	goto an
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dm
	dq = m.G1
	if N != 0 {
		goto bL
	}
	dr = 27185
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq + dr
	fN = m.G17
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, dq+52540, c+32)
	a = m.M
	bj = 0
	bk = dp
	bl = bi
	goto D
bL:
	dr = 122704
	goto bM
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dS, b, a7, dT, ay, az, a8, aA, a9, dU, dV, ba, dW, bb, dX, bc int32
	var aB, dY, aj, dZ, d0, d1, ak, bd, be, al, bf, aC, aD, bg, d2, bh int32
	var d3, bi, j, bj, bk, f, bl, B, d4, bm, bn, bo, d5, d6, d7, am int32
	var bp, bq, br, d8, bs, an, bt, d9, ea, bu, ao, eb, ec, bv, bw, bx int32
	var by, c, ed, ee, bz, ef, bA, eg, eh, l, ei, bB, ej, bC, bD, ek int32
	var el, bE, bF, bG, em, en, eo, ep, bH, bI, d, bJ, bK, bL, eq, ap int32
	var er, es, et, bM, eu, bN, bO, ev, ew, ex, ey, bP, bQ, ez, bR, bS int32
	var eA, bT, eB, bU, eC, bV, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var aE, eN, bW, eO, bX, bY, bZ, eP, b0, b1, eQ, eR, b2, eS, b3, b4 int32
	var eT, eU, b5, eV, b6, b7, eW, eX, b8, b9, eY, ca, eZ, cb, e0, cc int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, n, aF, N, fb, aG, aH int32
	var aq, cd, v, ce, cf, e, k, cg, fc, fd, ch, ci, cj, ck, cl, ar int32
	var fe, cm, aI, g, as, cn, r, h, ff, fg, co, fh, aJ, cp, aK, cq int32
	var aL, cr, aM, cs, ct, fi, fj, fk, cu, cv, cw, cx, cy, at, cz, fl int32
	var fm, cA, aN, cB, cC, cD, fn, aO, fo, O, cE, cF, fp, fq, fr, cG int32
	var s, fs, ft, aP, aQ, cH, cI, cJ, cK, cL, P, C, cM, Q, cN, cO int32
	var cP, cQ, cR, fu, aR, fv, R, cS, cT, fw, fx, fy, cU, o, cV, fz int32
	var aS, fA, S, cW, cX, fB, fC, fD, cY, i, T, cZ, p, fE, c0, fF int32
	var fG, aT, c1, fH, fI, fJ, fK, aU, c2, U, c3, c4, c5, c6, fL, fM int32
	var aV, aW, c7, c8, c9, da, D, db, V, dc, dd, de, df, dg, dh, di int32
	var dj, aX, E, F, G, H, au, q, dk, dl, fN, dm, fO, dn, fP, fQ int32
	var w, fR, do, dp, W, X, aY, dq, dr, Y, Z, aa, x, y, z, A int32
	var t, ds, dt, I, av, aZ, a0, a1, a2, ab, a3, a4, du, dv, dw, ac int32
	var ad, dx, dy, ae, dz, dA, dB, dC, dD, dE, J, K, L, dF, af, ag int32
	var ah, dG, dH, dI, dJ, dK, dL, u, aw, dM, dN, ax, dO, dP, ai int32
	var fS int64
	var fT, fU, dQ, a5, fV, dR, a6, fW float64
	_, _, _, _, _ = d1, d4, d7, eL, e9
	dS = m.G0
	b = dS - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dT
	fS = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	if l3 == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto p
	}
	if ay == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 47593
	d4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	bm = B + 6388
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	if l2 < 1 {
		goto ay
	}
	bn = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	if l2 < 1 {
		goto aA
	}
	bo = B + 27185
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, B+122245, b)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	br = m.G1
	Fn5991(m, br+47557, 113, br+1799)
	a = m.M
	ai = 0
h:
	m.G0 = b + 112
	return ai
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dM {
		goto r
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dN
	if dN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax == 0 {
		ai = u
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dO {
		ai = u
		goto h
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dP
	if dP != 0 {
		ai = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ai = u
	goto h
aC:
	d8 = m.G5
	if j == d8 {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bs <= an {
		goto O
	}
	if an <= bs>>1 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bt + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d9+an<<2))) = j
N:
	bu = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[84])))
	eb = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[85])))
	ec = m.Env.PyObject_GetOptionalAttr(m, bj, eb, b+96)
	a = m.M
	if ec != 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bv {
		c = ao
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv + 1
	c = ao
P:
	ed = m.G5
	if j != ed {
		goto aF
	}
	e = c
s:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aG
	}
	J = 0
	K = e
	L = 142
d:
	dF = m.G1
	Fn5991(m, dF+47557, L, dF+1799)
	a = m.M
	af = J
	ag = K
	ah = 0
aH:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if ag == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if af == 0 {
		u = ah
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dK {
		u = ah
		goto c
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dL
	if dL != 0 {
		u = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	u = ah
	goto c
i:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = 0
	f = m.Env.PyList_New(m, bk)
	a = m.M
	if f != 0 {
		goto aC
	}
	bl = m.G1
	Fn5991(m, bl+47557, 126, bl+1799)
	a = m.M
	u = bk
	goto c
K:
	switch l2 + -1 {
	case 0:
		aC = 0
		goto R
	case 1:
		goto aI
	default:
		goto av
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
L:
	dU = m.G1
	dV = Fn6073(m, l3, l1+l2<<2, b+96, b+88, l2, ay, dU+47593)
	a = m.M
	if dV < 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba != 0 {
		aB = ba
		goto aJ
	}
	dW = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bb {
		goto aK
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bb + 1
aK:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	aB = bc
aJ:
	if l2 != 0 {
		j = aB
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dY != 0 {
		j = aB
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 47593
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 122704
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aj+122245, b+64)
	a = m.M
	goto p
M:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	goto L
au:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	goto M
R:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	if aC != 0 {
		j = aC
		goto i
	}
	d2 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bh {
		goto aO
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bh + 1
aO:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	j = bi
	goto i
aI:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	aC = al
	goto R
aw:
	bm = B + 6849
	goto ax
ay:
	bn = 1
	goto az
aA:
	bo = B + 122704
	goto aB
S:
	J = 0
	K = bx
	L = by
	goto d
O:
	ea = m.Env.PyList_Append(m, f, j)
	a = m.M
	if ea != -1 {
		goto N
	}
	bx = 0
	by = 128
	goto S
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bw != 0 {
		c = bw
		goto P
	}
	bx = 0
	by = 135
	goto S
T:
	if ac == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	if dA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if ad == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dE
	if dE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	J = dy
	K = dw
	L = dx
	goto d
x:
	du = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < du {
		goto U
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dv
	if dv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	dw = a0
	ac = a1
	ad = a2
	dx = a3
	dy = aZ
	ae = a4
	goto T
e:
	av = 0
	aZ = av
	a0 = c
	a1 = av
	a2 = av
	ab = d
	a3 = 140
	a4 = av
	goto x
b:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	I = 0
	if z != 0 {
		aZ = I
		a0 = x
		a1 = y
		a2 = I
		ab = z
		a3 = A
		a4 = I
		goto x
	}
	dw = x
	ac = y
	ad = I
	dx = A
	dy = I
	ae = I
	goto T
aF:
	ee = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[86])))
	ef = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bA == 0 {
		goto aQ
	}
	eg = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, j, bz)
	a = m.M
	l = eg
aR:
	if l != 0 {
		goto aS
	}
	J = 0
	K = c
	L = 140
	goto d
aQ:
	eh = m.Env.PyObject_GetAttr(m, j, bz)
	a = m.M
	l = eh
	goto aR
aS:
	ei = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[87])))
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ej)+64))
	if bC == 0 {
		goto aT
	}
	bD = 140
	ek = m.G1
	el = m.Env.Py_EnterRecursiveCall(m, ek+12537)
	a = m.M
	if el == 0 {
		goto aU
	}
	bE = 0
	x = c
	y = bE
	z = bE
	A = bD
	t = l
	goto b
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto X
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = m.G25
	if bL != eq {
		goto aV
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = m.G25
	if ap != er {
		goto aW
	}
	fT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	es = m.Env.PyFloat_FromDouble(m, base.F64_add(fT, fU))
	a = m.M
	n = es
a:
	if n == 0 {
		goto e
	}
	N = n
j:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = fb
	aq = N
aX:
	if 1073741823 < aH {
		v = aq
		goto k
	}
	cd = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		v = aq
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = aq
k:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		e = v
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		e = v
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = v
	goto s
aT:
	bH = 0
	bI = m.Env.PyObject_Call(m, l, bB, bH)
	a = m.M
	if bI != 0 {
		d = bI
		goto W
	}
	x = c
	y = bH
	z = 0
	A = 140
	t = l
	goto b
aU:
	bF = 0
	bG = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l, bB, bF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		d = bG
		goto W
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto aY
	}
	en = m.G1
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+50997)
	a = m.M
aY:
	x = c
	y = bF
	z = 0
	A = bD
	t = l
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = aG
	aq = d
	goto aX
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
	N = c
	goto j
aV:
	eM = m.G24
	if bL != eM {
		goto aZ
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G24
	if aE != eN {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bW) {
		goto a1
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = eO * (1 - bW&3)
	if bX != 0 {
		goto a2
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY <= 1073741823 {
		goto a3
	}
	v = d
	goto k
aW:
	et = m.G24
	if ap != et {
		goto a4
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bM) {
		goto a5
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = eu * (1 - bM&3)
	if bN != 0 {
		goto a6
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO < 1073741824 {
		aF = bO
		goto y
	}
	N = c
	goto j
a4:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if ex&1 == 0 {
		goto z
	}
	ey = m.G25
	bP = *(*int32)(unsafe.Add(a, uint32(ey)+48))
	if bP == 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == 0 {
		goto z
	}
	ez = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	n = ez
	goto a
A:
	fV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ew = m.Env.PyFloat_FromDouble(m, base.F64_add(a5, fV))
	a = m.M
	n = ew
	goto a
a6:
	a5 = base.F64_convert_i32_s(bN)
	goto A
a5:
	dQ = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dQ, float64(-1)) != 0 {
		a5 = dQ
		goto A
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		a5 = float64(-1)
		goto A
	}
	goto e
z:
	bR = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if bR == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		goto l
	}
	eA = m.G32
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if eA != bT {
		n = bT
		goto a
	}
	eB = m.G32
	bU = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bU {
		goto l
	}
	eC = m.G32
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = bV
	if bV != 0 {
		goto l
	}
	eD = m.G32
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15659
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eF
	eI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 96
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+122549, b+32)
	a = m.M
	goto e
aZ:
	fa = m.Env.PyNumber_InPlaceAdd(m, c, d)
	a = m.M
	n = fa
	goto a
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	if b8 == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 == 0 {
		goto m
	}
	eY = m.G32
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if eY != ca {
		n = ca
		goto a
	}
	eZ = m.G32
	cb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < cb {
		goto m
	}
	e0 = m.G32
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = cc
	if cc != 0 {
		goto m
	}
	e1 = m.G32
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15659
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	e6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	e7 = m.G10
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+122549, b+48)
	a = m.M
	goto e
a0:
	eU = m.G25
	if aE != eU {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(b5) {
		goto a7
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = eV * (1 - b5&3)
	if b6 != 0 {
		goto a8
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7 <= 1073741823 {
		goto a9
	}
	v = d
	goto k
Z:
	eS = m.G24
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+48))
	if b3 == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 == 0 {
		goto B
	}
	eT = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	n = eT
	goto a
a1:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eR&1 == 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 < 1073741824 {
		aF = b2
		goto y
	}
	N = c
	goto j
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bZ) {
		goto Z
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = eP * (1 - bZ&3)
	if b0 != 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= b1 {
		N = c
		goto j
	}
	aF = b1
	goto y
a3:
	aG = bY + 1
	goto Y
ba:
	eQ = m.Env.PyLong_FromSsize_t(m, b0+bX)
	a = m.M
	n = eQ
	goto a
C:
	fW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eX = m.Env.PyFloat_FromDouble(m, base.F64_add(a6, fW))
	a = m.M
	n = eX
	goto a
a8:
	a6 = base.F64_convert_i32_s(b6)
	goto C
a7:
	dR = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dR, float64(-1)) != 0 {
		a6 = dR
		goto C
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW != 0 {
		goto e
	}
	a6 = float64(-1)
	goto C
a9:
	aG = b7 + 1
	goto Y
aG:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fc = m.G28
	if cg == fc {
		goto bb
	}
	fd = m.G29
	if cg != fd {
		goto bc
	}
bb:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		aI = ch
		g = e
		as = ch
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
	cj = 0
	aI = cj
	g = e
	as = cj
aa:
	cn = b + 100
	r = aI
	h = 0
D:
	if as != 0 {
		goto bd
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fg = m.G28
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ff != fg {
		goto be
	}
	if co <= r {
		goto n
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(fh+r<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cp < 1073741824 {
		aL = aJ
		cr = cp
		goto ab
	}
	aM = aJ
ac:
	au = r + 1
	q = aM
bf:
	if h == 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	fN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[88])))
	fO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dn == 0 {
		goto bg
	}
	fP = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, q, dm)
	a = m.M
	w = fP
bh:
	if w != 0 {
		goto bi
	}
	W = q
	X = 0
ad:
	aY = 142
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		Y = X
		Z = g
		aa = aY
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		Y = X
		Z = g
		aa = aY
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	Y = X
	Z = g
	aa = aY
o:
	x = e
	y = Y
	z = Z
	A = aa
	t = k
	goto b
bc:
	ck = 142
	cl = 0
	ar = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ar == 0 {
		x = e
		y = cl
		z = 0
		A = ck
		t = k
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if cm == 0 {
		Y = cl
		Z = ar
		aa = ck
		goto o
	}
	aI = -1
	g = ar
	as = cm
	goto aa
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	cD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[89])))
	aO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[90])))
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, fn, aO, fo)
	a = m.M
	if O == 0 {
		goto bj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		s = O
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cE + 1
	s = O
ag:
	fs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ft = m.G27
	if fs == ft {
		goto bk
	}
	cL = -2147483647
	P = s
	C = 0
	cM = cn
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	Q = Fn5990(m, P, cM, cL)
	a = m.M
	if C == 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto F
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	if Q == 0 {
		goto G
	}
	cR = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[89])))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
	fv = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aR, fv)
	a = m.M
	if R == 0 {
		goto bm
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		o = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	o = R
ai:
	cV = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[89])))
	aS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[92])))
	fA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fz, aS, fA)
	a = m.M
	if S == 0 {
		goto bn
	}
	cW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cW {
		i = S
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cW + 1
	i = S
aj:
	T = 147
	cZ = 0
	p = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if p != 0 {
		goto bo
	}
	E = cZ
	F = i
	G = T
	H = 0
f:
	aZ = Q
	a0 = e
	a1 = E
	a2 = F
	ab = o
	a3 = G
	a4 = H
	goto x
bp:
	aN = 0
	if h == aN {
		goto bq
	}
	W = h
	X = aN
	goto ad
n:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto ak
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	if h == 0 {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cy <= at {
		goto al
	}
	if at <= cy>>1 {
		goto al
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at + 1
	fl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fl+at<<2))) = k
	goto ae
bd:
	cs = m.T0[as].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cs != 0 {
		au = r
		q = cs
		goto bf
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto n
	}
	fi = m.G18
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = Fn6014(m, ct, fj)
	a = m.M
	if fk == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ab:
	*(*int32)(unsafe.Add(a, uint32(aL))) = cr + 1
	aM = aL
	goto ac
be:
	if co <= r {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+16+r<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cq {
		aM = aK
		goto ac
	}
	aL = aK
	cr = cq
	goto ab
al:
	fm = m.Env.PyList_Append(m, f, k)
	a = m.M
	if fm != -1 {
		goto ae
	}
	cA = 0
	x = e
	y = cA
	z = cA
	A = 142
	t = k
	goto b
bq:
	Y = aN
	Z = g
	aa = 142
	goto o
G:
	J = 0
	K = e
	L = 145
	goto d
bj:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bs
	}
	fp = m.G13
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cF, fq)
	a = m.M
	if fr == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cG = Fn5993(m, aO)
	a = m.M
	if cG == 0 {
		goto G
	}
	s = cG
	goto ag
bk:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cH {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cH + 1
bt:
	cI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cI + 1
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto am
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	cL = 2
	P = aP
	C = aQ
	cM = b + 96
	goto bl
I:
	J = Q
	K = e
	L = 147
	goto d
bm:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bv
	}
	fw = m.G13
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cT, fx)
	a = m.M
	if fy == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cU = Fn5993(m, aR)
	a = m.M
	if cU == 0 {
		goto I
	}
	o = cU
	goto ai
an:
	aX = 0
	E = aX
	F = aX
	G = 147
	H = aX
	goto f
bn:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto bw
	}
	fB = m.G13
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cX, fC)
	a = m.M
	if fD == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cY = Fn5993(m, aS)
	a = m.M
	if cY == 0 {
		goto an
	}
	i = cY
	goto aj
bo:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fE)+64))
	if c0 == 0 {
		goto bx
	}
	fF = m.G1
	fG = m.Env.Py_EnterRecursiveCall(m, fF+12537)
	a = m.M
	if fG != 0 {
		E = cZ
		F = i
		G = T
		H = p
		goto f
	}
	aT = 0
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, i, p, aT)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c1 != 0 {
		U = c1
		goto ao
	}
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		E = aT
		F = i
		G = T
		H = p
		goto f
	}
	fI = m.G1
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+50997)
	a = m.M
	E = aT
	F = i
	G = T
	H = p
	goto f
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ap
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	fL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fM = m.G27
	if fL == fM {
		goto by
	}
	D = 0
	db = -2147483646
	V = o
	dc = cn
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	dd = Fn5990(m, V, dc, db)
	a = m.M
	if D == 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto as
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	if dd == 0 {
		goto I
	}
	af = Q
	ag = e
	ah = dd
	goto aH
bx:
	aU = 0
	c2 = m.Env.PyObject_Call(m, i, p, aU)
	a = m.M
	if c2 == aU {
		E = aU
		F = i
		G = T
		H = p
		goto f
	}
	U = c2
	goto ao
by:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7 + 1
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c8 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c8 + 1
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto at
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	D = aW
	db = 3
	V = aV
	dc = b + 96
	goto bz
bg:
	fQ = m.Env.PyObject_GetAttr(m, q, dm)
	a = m.M
	w = fQ
	goto bh
bi:
	fR = m.Env.PyDict_SetItem(m, k, w, q)
	a = m.M
	if fR != 0 {
		W = q
		X = w
		goto ad
	}
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		r = au
		h = q
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		r = au
		h = q
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = au
	h = q
	goto D
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, af, dB, aF, ag, ah, aG, ai, aH, aj, aI, ak, aJ, dC, dD int32
	var aK, dE, aL, dF, aM, al, aN, O, aO, am, aP, dG, P, aQ, an, dH int32
	var Q, dI, dJ, dK, R, aR, aS, A, S, aT, aU, T, aV, aW, aX, U int32
	var aY, ao, ap, aq, ar, aZ, dL, a0, dM, a1, as, V, a2, at, dN, W int32
	var a3, E, F, B, dO, a4, c, dP, a5, dQ, C, dR, a6, a7, a8, dS int32
	var dT, dU, X, a9, ba, Y, bb, bc, Z, bd, be, bf, dV, bg, bh, bi int32
	var dW, i, bj, dX, bk, dY, bl, dZ, d0, bm, bn, bo, d1, bp, d2, bq int32
	var d3, d4, br, d5, bs, d6, bt, d7, d8, bu, n, d9, bv, ea, bw, eb int32
	var ec, bx, by, bz, o, ed, bA, ee, bB, ef, eg, bC, bD, bE, p, eh int32
	var bF, ei, bG, ej, ek, bH, bI, bJ, q, el, bK, em, bL, en, eo, bM int32
	var bN, bO, r, ep, bP, eq, bQ, er, es, bR, bS, bT, G, et, eu, j int32
	var ev, bU, ew, bV, ex, ey, g, aa, bW, bX, ez, eA, k, eB, bY, eC int32
	var bZ, eD, eE, h, b0, b1, H, eF, eG, au, av, b2, b3, b4, b5, b6 int32
	var I, aw, b7, J, b8, b9, ca, cb, cc, s, t, cd, ce, cf, cg, ch int32
	var ci, cj, eH, eI, ax, ay, ck, cl, cm, cn, co, K, az, cp, u, cq int32
	var cr, cs, ct, eJ, cu, eK, cv, eL, eM, cw, cx, cy, cz, cA, cB, eN int32
	var cC, eO, eP, cD, v, eQ, cE, eR, cF, eS, eT, cG, cH, cI, cJ, eU int32
	var eV, l, eW, eX, aA, aB, cK, cL, cM, cN, L, cO, cP, aC, eY, w int32
	var cQ, cR, eZ, cS, e0, cT, e1, e2, cU, cV, cW, x, e3, cX, e4, cY int32
	var e5, e6, cZ, c0, c1, c2, c3, e7, e8, y, c4, c5, e9, c6, fa, c7 int32
	var fb, fc, c8, c9, da, z, fd, db, fe, dc, ff, fg, dd, de, df, fh int32
	var dg, fi, dh, fj, fk, fl, fm, di, dj, dk, dl, dm, dn, e, f, do int32
	var dp, aD, aE, d, dq, D, ab, dr, ds, ac, dt, du, ad, dv, dw, ae int32
	var dx, dy, N int32
	var dz, fn, fo int64
	_, _, _ = dK, dR, dU
	dA = m.G0
	b = dA - 112
	m.G0 = b
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	af = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dB
	fn = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto f
	}
	if ag == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 92332
	dR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	a6 = C + 6388
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto ab
	}
	a7 = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto ad
	}
	a8 = C + 27185
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, C+122245, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bf = m.G1
	Fn8000(m, bf+92114, 273, bf+3548)
	a = m.M
	N = 0
d:
	m.G0 = b + 112
	return N
t:
	bh = 0
	if bh <= bg {
		goto af
	}
	d = 280
a:
	dq = m.G1
	Fn8000(m, dq+92114, d, dq+3548)
	a = m.M
	D = bh
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dv {
		goto l
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dw
	if dw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = D
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dx {
		N = D
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dy
	if dy != 0 {
		N = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = D
	goto d
ag:
	dV = m.Env.PyObject_SetAttr(m, c, a4, B)
	a = m.M
	bg = dV
	goto t
e:
	dO = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[97])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if a5 == 0 {
		goto ag
	}
	dQ = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, B)
	a = m.M
	bg = dQ
	goto t
o:
	A = 0
	switch l2 + -1 {
	case 0:
		ao = A
		ap = A
		aq = A
		goto v
	case 1:
		aW = A
		aX = A
		goto w
	case 2:
		aU = A
		goto x
	case 3:
		goto ah
	default:
		goto Y
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
p:
	dC = m.G1
	dD = Fn8137(m, l3, l1+l2<<2, b+64, b+96, l2, ag, dC+92332)
	a = m.M
	if dD < 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK != 0 {
		al = aK
		goto ai
	}
	dE = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < aL {
		goto aj
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = aL + 1
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	al = aM
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		am = aN
		goto ak
	}
	O = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	am = O
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP != 0 {
		an = aP
		goto am
	}
	dG = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[96])))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	an = P
am:
	if l2 != 0 {
		E = an
		F = am
		B = al
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dH != 0 {
		E = an
		F = am
		B = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 122704
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, Q+122245, b+32)
	a = m.M
	goto f
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto p
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto q
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto r
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	goto s
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	if aq != 0 {
		as = aq
		goto at
	}
	dL = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a0 {
		goto au
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a0 + 1
au:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	as = a1
at:
	if ap != 0 {
		at = ap
		goto av
	}
	V = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	at = V
av:
	if ao != 0 {
		E = ao
		F = at
		B = as
		goto e
	}
	dN = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[96])))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	E = W
	F = at
	B = as
	goto e
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	ao = aW
	ap = aX
	aq = U
	goto v
x:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	aW = aU
	aX = T
	goto w
ah:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	aU = S
	goto x
Z:
	a6 = C + 6849
	goto aa
ab:
	a7 = 1
	goto ac
ad:
	a8 = C + 122704
	goto ae
af:
	bi = m.G21
	dW = m.G22
	if B == bi {
		goto aB
	}
	i = dW
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + 1
aD:
	dX = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[98])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dY)+76))
	if bl == 0 {
		goto aE
	}
	dZ = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, i)
	a = m.M
	bm = dZ
aF:
	if 0 <= bm {
		goto aG
	}
	e = 281
	f = i
b:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		d = e
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		d = e
		goto a
	}
	aD = e
	aE = f
y:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	d = aD
	goto a
aB:
	i = bi
	goto aC
aE:
	d0 = m.Env.PyObject_SetAttr(m, c, bk, i)
	a = m.M
	bm = d0
	goto aF
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	d1 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[99])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if bq == 0 {
		goto aH
	}
	d3 = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, F)
	a = m.M
	br = d3
aI:
	if 0 <= br {
		goto aJ
	}
	d = 282
	goto a
aH:
	d4 = m.Env.PyObject_SetAttr(m, c, bp, F)
	a = m.M
	br = d4
	goto aI
aJ:
	d5 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[100])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	if bt == 0 {
		goto aK
	}
	d7 = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, E)
	a = m.M
	bu = d7
aL:
	if 0 <= bu {
		goto aM
	}
	d = 283
	goto a
aK:
	d8 = m.Env.PyObject_SetAttr(m, c, bs, E)
	a = m.M
	bu = d8
	goto aL
aM:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		d = 285
		goto a
	}
	d9 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[101])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if bw == 0 {
		goto aN
	}
	eb = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, n)
	a = m.M
	bx = eb
aO:
	if 0 <= bx {
		goto aP
	}
	e = 285
	f = n
	goto b
aN:
	ec = m.Env.PyObject_SetAttr(m, c, bv, n)
	a = m.M
	bx = ec
	goto aO
aP:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		d = 286
		goto a
	}
	ed = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[102])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ee)+76))
	if bB == 0 {
		goto aQ
	}
	ef = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, o)
	a = m.M
	bC = ef
aR:
	if 0 <= bC {
		goto aS
	}
	e = 286
	f = o
	goto b
aQ:
	eg = m.Env.PyObject_SetAttr(m, c, bA, o)
	a = m.M
	bC = eg
	goto aR
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		d = 287
		goto a
	}
	eh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[103])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if bG == 0 {
		goto aT
	}
	ej = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, p)
	a = m.M
	bH = ej
aU:
	if 0 <= bH {
		goto aV
	}
	e = 287
	f = p
	goto b
aT:
	ek = m.Env.PyObject_SetAttr(m, c, bF, p)
	a = m.M
	bH = ek
	goto aU
aV:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		d = 288
		goto a
	}
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[104])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if bL == 0 {
		goto aW
	}
	en = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, q)
	a = m.M
	bM = en
aX:
	if 0 <= bM {
		goto aY
	}
	e = 288
	f = q
	goto b
aW:
	eo = m.Env.PyObject_SetAttr(m, c, bK, q)
	a = m.M
	bM = eo
	goto aX
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		d = 290
		goto a
	}
	ep = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[105])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if bQ == 0 {
		goto aZ
	}
	er = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, r)
	a = m.M
	bR = er
a0:
	if 0 <= bR {
		goto a1
	}
	e = 290
	f = r
	goto b
aZ:
	es = m.Env.PyObject_SetAttr(m, c, bP, r)
	a = m.M
	bR = es
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	G = 291
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[106])))
	j = Fn7987(m, eu)
	a = m.M
	if j == 0 {
		d = G
		goto a
	}
	ev = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[107])))
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bV == 0 {
		goto a2
	}
	ex = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, j, bU)
	a = m.M
	g = ex
a3:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto a4
	}
	if 1073741823 < aa {
		goto F
	}
	bW = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bX = 0
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[106])))
	k = Fn7987(m, eA)
	a = m.M
	if k != 0 {
		goto a5
	}
	s = 0
	t = bX
m:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if s == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		d = G
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		d = G
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	cj = 291
	if ci == 0 {
		aD = cj
		aE = t
		goto y
	}
	d = cj
	goto a
a2:
	ey = m.Env.PyObject_GetAttr(m, j, bU)
	a = m.M
	g = ey
	goto a3
a4:
	if 1073741823 < aa {
		d = G
		goto a
	}
	dm = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	dn = 291
	if dm != 0 {
		d = dn
		goto a
	}
	aD = dn
	aE = j
	goto y
a6:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = m.G27
	if eH == eI {
		goto a7
	}
	co = b + 68
	K = g
	az = 0
	cp = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	u = Fn7993(m, K, co, cp)
	a = m.M
	Fn7968(m, az)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if u == 0 {
		d = G
		goto a
	}
	eJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[108])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	if cv == 0 {
		goto a9
	}
	eL = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, u)
	a = m.M
	cw = eL
ba:
	if 0 <= cw {
		goto bb
	}
	e = 291
	f = u
	goto b
a5:
	eB = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[109])))
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bZ == 0 {
		goto bc
	}
	eD = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, k, bY)
	a = m.M
	h = eD
bd:
	if h == 0 {
		s = k
		t = bX
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H != 0 {
		goto be
	}
	s = 0
	t = h
	goto m
bc:
	eE = m.Env.PyObject_GetAttr(m, k, bY)
	a = m.M
	h = eE
	goto bd
be:
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = m.G27
	if eF == eG {
		goto bf
	}
	b6 = b + 68
	I = h
	aw = 0
	b7 = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	J = Fn7993(m, I, b6, b7)
	a = m.M
	Fn7968(m, aw)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto K
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto L
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if J != 0 {
		goto a6
	}
	cc = 0
	s = cc
	t = cc
	goto m
bf:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b2 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b2 + 1
bh:
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b3 + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	b6 = b + 64
	I = au
	aw = av
	b7 = 2
	goto bg
a7:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto N
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	co = b + 64
	K = ax
	az = ay
	cp = 2
	goto a8
a9:
	eM = m.Env.PyObject_SetAttr(m, c, cu, u)
	a = m.M
	cw = eM
	goto ba
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[110])))
	cB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[111])))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+76))
	if cC == 0 {
		goto bl
	}
	eO = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, c, cB, cA)
	a = m.M
	cD = eO
bm:
	if 0 <= cD {
		goto bn
	}
	d = 293
	goto a
bl:
	eP = m.Env.PyObject_SetAttr(m, c, cB, cA)
	a = m.M
	cD = eP
	goto bm
bn:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 299
		goto a
	}
	eQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[112])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if cF == 0 {
		goto bo
	}
	eS = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, v)
	a = m.M
	cG = eS
bp:
	if 0 <= cG {
		goto bq
	}
	e = 299
	f = v
	goto b
bo:
	eT = m.Env.PyObject_SetAttr(m, c, cE, v)
	a = m.M
	cG = eT
	goto bp
bq:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto P
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	cJ = 300
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[113])))
	l = Fn7987(m, eV)
	a = m.M
	if l == 0 {
		d = cJ
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eX = m.G27
	if eW == eX {
		goto br
	}
	L = l
	cO = b + 68
	cP = -2147483647
	aC = 0
bs:
	eY = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	w = Fn7993(m, L, cO, cP)
	a = m.M
	Fn7968(m, aC)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto Q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	if w == 0 {
		d = cJ
		goto a
	}
	eZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[114])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	if cT == 0 {
		goto bt
	}
	e1 = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, w)
	a = m.M
	cU = e1
bu:
	if 0 <= cU {
		goto bv
	}
	e = 300
	f = w
	goto b
br:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cK + 1
bw:
	cL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL + 1
bx:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	L = aA
	cO = b + 64
	cP = 2
	aC = aB
	goto bs
bt:
	e2 = m.Env.PyObject_SetAttr(m, c, cS, w)
	a = m.M
	cU = e2
	goto bu
bv:
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto S
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		d = 301
		goto a
	}
	e3 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[115])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cY == 0 {
		goto by
	}
	e5 = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, x)
	a = m.M
	cZ = e5
bz:
	if 0 <= cZ {
		goto bA
	}
	e = 301
	f = x
	goto b
by:
	e6 = m.Env.PyObject_SetAttr(m, c, cX, x)
	a = m.M
	cZ = e6
	goto bz
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		goto T
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bB:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto U
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if y == 0 {
		d = 303
		goto a
	}
	e9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[117])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if c7 == 0 {
		goto bC
	}
	fb = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, y)
	a = m.M
	c8 = fb
bD:
	if 0 <= c8 {
		goto bE
	}
	e = 303
	f = y
	goto b
bC:
	fc = m.Env.PyObject_SetAttr(m, c, c6, y)
	a = m.M
	c8 = fc
	goto bD
bE:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		d = 311
		goto a
	}
	fd = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[118])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fe)+76))
	if dc == 0 {
		goto bF
	}
	ff = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, z)
	a = m.M
	dd = ff
bG:
	if 0 <= dd {
		goto bH
	}
	e = 311
	f = z
	goto b
bF:
	fg = m.Env.PyObject_SetAttr(m, c, db, z)
	a = m.M
	dd = fg
	goto bG
bH:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < de {
		goto W
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	fh = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[119])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if dh == 0 {
		goto bI
	}
	fj = m.G21
	fk = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, fj)
	a = m.M
	di = fk
bJ:
	if 0 <= di {
		goto bK
	}
	d = 315
	goto a
bI:
	fl = m.G21
	fm = m.Env.PyObject_SetAttr(m, c, dg, fl)
	a = m.M
	di = fm
	goto bJ
bK:
	dj = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		D = dj
		goto u
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk + 1
	D = dl
	goto u
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bd, eb, ak, be, aC, bf, aD, bg, ec, ed, aE, bh, aF, bi int32
	var al, ee, ef, eg, eh, ei, bj, aG, aH, bk, ej, bl, bm, aI, G, H int32
	var ek, el, em, en, bn, c, i, P, d, bo, bp, eo, ep, eq, bq, br int32
	var er, es, et, eu, bs, ev, bt, ew, ex, k, ey, Q, ez, eA, aJ, eB int32
	var eC, eD, C, eE, eF, eG, eH, eI, aK, bu, bv, bw, bx, D, eJ, R int32
	var by, bz, am, bA, bB, eK, eL, bC, e, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, eM, eN, bN, f, bO, bP, bQ, bR, eO, eP, bS, g, bT int32
	var bU, aL, aM, aN, aO, aP, bV, bW, eQ, eR, bX, h, bY, bZ, z, b0 int32
	var b1, eS, aQ, eT, S, b2, b3, eU, eV, eW, b4, E, eX, b5, eY, b6 int32
	var eZ, e0, j, b7, an, aR, b8, b9, e1, ca, cb, cc, e2, e3, cd, e4 int32
	var I, ce, e5, e6, cf, e7, cg, ch, ci, e8, cj, A, e9, fa, ck, fb int32
	var fc, fd, fe, cl, ff, J, fg, fh, cm, fi, fj, cn, aS, fk, fl, co int32
	var fm, fn, fo, fp, cp, fq, K, fr, fs, cq, ft, fu, cr, aT, fv, cs int32
	var ct, cu, fw, fx, cv, fy, L, fz, fA, cw, fB, fC, T, fD, fE, aU int32
	var aV, cx, cy, cz, cA, N, ao, cB, cC, fF, U, cD, V, cE, cF, aW int32
	var cG, cH, aX, cI, cJ, aY, cK, cL, aZ, cM, cN, cO, cP, a0, cQ, cR int32
	var cS, cT, fG, fH, a1, cU, cV, cW, cX, cY, cZ, F, c0, c1, fI, c2 int32
	var c3, fJ, fK, fL, c4, c5, c6, c7, O, a2, a3, a4, a5, c8, c9, da int32
	var db, dc, dd, de, df, a6, a7, a8, dg, dh, di, dj, a9, dk, B, y int32
	var l, n, o, p, q, r, s, t, u, v, w, x, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, W, X, Y, Z, aa, ab int32
	var ap, aq, ar, as, ac, ba, at, dz, dA, au, dB, dC, av, dD, dE, aw int32
	var dF, dG, dH, fM, bb, dI, dJ, bc, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, ad, ae, af, ag, ah, dT, dU, dV, dW, dX, dY, dZ, d0, ax, d1 int32
	var d2, ay, d3, d4, ai, az, fN, fO, fP, aA, d5, d6, aB, d7, d8, d9 int32
	var aj int32
	var fQ int64
	_, _ = eg, fP
	ea = m.G0
	b = ea - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bd = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eb
	fQ = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	if l3 == 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto A
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto B
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 78585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27185
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, al+122245, b)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	d9 = m.G1
	Fn8000(m, d9+78545, 691, d9+3548)
	a = m.M
	aj = 0
f:
	m.G0 = b + 112
	return aj
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 78585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 27185
	fN = m.G10
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, az+122245, b+32)
	a = m.M
	goto d
av:
	ai = G + 2
	goto b
aw:
	ai = G + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ax
	}
	bH = 0
	bI = P
	bJ = 701
ay:
	bK = 0
	aL = bH
	aM = bK
	aN = bK
	aO = bI
	aP = bJ
C:
	ap = aL
	aq = aM
	ar = aN
	as = 0
	ac = aO
	ba = aP
D:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	dH = m.G1
	Fn8000(m, dH+78545, ba, dH+3548)
	a = m.M
	if ac != 0 {
		goto az
	}
	ad = ap
	ae = aq
	af = ar
	ag = as
	ah = 0
aA:
	if ad == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	if af == 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if ae == 0 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dY
	if dY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == 0 {
		goto s
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto s
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d2
	if d2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		aj = ah
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d3 {
		aj = ah
		goto f
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d4
	if d4 != 0 {
		aj = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aj = ah
	goto f
E:
	bj = (2 - l2) & 3
	if bj == 0 {
		aI = l2
		goto aB
	}
	aG = l2
	aH = b + 56 + l2<<2
	bk = bj
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ej == 0 {
		ai = aG
		goto b
	}
	bl = aG + 1
	bm = bk + -1
	if bm != 0 {
		aG = bl
		aH = aH + 4
		bk = bm
		goto aC
	}
	aI = bl
aB:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aI
	H = b + 56 + aI<<2
aD:
	ek = *(*int32)(unsafe.Add(a, uint32(H)))
	if ek == 0 {
		ai = G
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if el != 0 {
		goto aE
	}
	ai = G + 1
	goto b
as:
	eh = m.G1
	ei = Fn8137(m, l3, be, b+64, b+56, l2, ak, eh+78585)
	a = m.M
	if ei < 0 {
		goto d
	}
	goto E
A:
	if l2 != 2 {
		goto au
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto g
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	ec = m.G1
	ed = Fn8137(m, l3, be, b+64, b+56, l2, ak, ec+78585)
	a = m.M
	if ed < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
at:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	goto B
aE:
	em = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if em == 0 {
		goto av
	}
	en = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if en == 0 {
		goto aw
	}
	bn = G + 4
	if bn != 2 {
		G = bn
		H = H + 16
		goto aD
	}
	goto g
F:
	ad = dO
	ae = dP
	af = dQ
	ag = dR
	ah = dS
	goto aA
G:
	if 1073741823 < bc {
		goto H
	}
	dN = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dN
	if dN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
H:
	dO = dM
	dP = dK
	dQ = dL
	dR = dI
	dS = dJ
	goto F
c:
	ap = ab
	aq = Z
	ar = aa
	as = X
	ac = W
	ba = Y
	goto D
a:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto I
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if p == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto u
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto v
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if l == 0 {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	W = n
	X = q
	Y = u
	Z = v
	aa = w
	ab = x
	goto c
J:
	B = 0
	y = d
	l = B
	n = B
	o = B
	p = B
	q = dk
	r = B
	s = B
	t = B
	u = 701
	v = B
	w = B
	x = B
	goto a
K:
	a9 = 0
	y = z
	l = a9
	n = d
	o = a9
	p = dg
	q = h
	r = dh
	s = di
	t = a9
	u = dj
	v = g
	w = f
	x = e
	goto a
y:
	dg = a6
	dh = a7
	di = 0
	dj = a8
	goto K
L:
	a6 = 0
	a7 = i
	a8 = 710
	goto y
M:
	y = z
	l = j
	n = d
	o = A
	p = de
	q = h
	r = i
	s = df
	t = 0
	u = 712
	v = g
	w = f
	x = e
	goto a
N:
	y = z
	l = j
	n = d
	o = A
	p = dc
	q = h
	r = i
	s = dd
	t = 0
	u = 713
	v = g
	w = f
	x = e
	goto a
O:
	db = 0
	y = z
	l = j
	n = d
	o = A
	p = da
	q = h
	r = i
	s = db
	t = db
	u = 714
	v = g
	w = f
	x = e
	goto a
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c8 <= 1073741823 {
		goto aJ
	}
	dO = a5
	dP = a3
	dQ = a4
	dR = a2
	dS = O
	goto F
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aL:
	bW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bX = 0
	h = m.Env.PyObject_VectorcallMethod(m, eR, b+64, int32(-2147483646), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if h != 0 {
		goto aM
	}
	ap = e
	aq = g
	ar = f
	as = bX
	ac = d
	ba = 706
	goto D
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
aO:
	bM = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bN = 0
	f = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if f != 0 {
		goto aP
	}
	aL = e
	aM = 0
	aN = bN
	aO = d
	aP = 704
	goto C
ax:
	bo = 0
	bp = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[125])))
	ep = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[126])))
	eq = m.Env.PyDict_SetItem(m, d, eo, ep)
	a = m.M
	if eq < bo {
		dk = bo
		goto J
	}
	bq = 0
	br = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[127])))
	es = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[128])))
	et = m.Env.PyDict_SetItem(m, d, er, es)
	a = m.M
	if et < bq {
		dk = bq
		goto J
	}
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[129])))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bt == 0 {
		goto aQ
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, i, bs)
	a = m.M
	k = ew
aR:
	if k != 0 {
		goto aS
	}
	bF = 0
	bG = 702
aT:
	bH = bF
	bI = d
	bJ = bG
	goto ay
aQ:
	ex = m.Env.PyObject_GetAttr(m, i, bs)
	a = m.M
	k = ex
	goto aR
aS:
	ey = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[110])))
	ez = m.G5
	if Q != ez {
		goto aU
	}
	eA = m.G5
	if k != eA {
		goto h
	}
	R = 1
i:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	if R != 0 {
		goto aV
	}
	am = 0
	O = d
	a2 = am
	a3 = am
	a4 = am
	a5 = am
	goto P
aW:
	eJ = m.Env.PyUnicode_Equal(m, k, Q)
	a = m.M
	R = base.B2i32(eJ != 0)
	goto i
h:
	C = m.Env.PyObject_RichCompare(m, k, Q, int32(2))
	a = m.M
	if C != 0 {
		goto aX
	}
	bx = 0
aY:
	D = 0
	y = k
	l = D
	n = d
	o = D
	p = D
	q = bx
	r = D
	s = D
	t = D
	u = 702
	v = D
	w = D
	x = D
	goto a
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = m.G25
	if aJ == eB {
		goto h
	}
	eC = m.G24
	if aJ != eC {
		goto aZ
	}
	if k != Q {
		goto h
	}
	R = 1
	goto i
aZ:
	eD = m.G26
	if aJ != eD {
		goto h
	}
	if k != Q {
		goto aW
	}
	R = 1
	goto i
aX:
	eE = m.G22
	if C == eE {
		goto T
	}
	eF = m.G21
	if C == eF {
		goto T
	}
	eG = m.G5
	if C != eG {
		goto a0
	}
T:
	eH = m.G22
	aK = base.B2i32(C == eH)
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	bw = 0
	if bw <= aK {
		R = aK
		goto i
	}
	bx = bw
	goto aY
a0:
	eI = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	aK = eI
	goto a1
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
a2:
	bB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bC = 0
	e = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto V
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if e != 0 {
		goto aN
	}
	bF = bC
	bG = 703
	goto aT
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
a3:
	bR = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = 0
	g = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if g != 0 {
		goto aK
	}
	aL = e
	aM = bS
	aN = f
	aO = d
	aP = 705
	goto C
aM:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		W = d
		X = h
		Y = 708
		Z = g
		aa = f
		ab = e
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
a4:
	b1 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[132])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[133])))
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aQ, eT)
	a = m.M
	if S == 0 {
		goto a5
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		E = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b2 + 1
	E = S
X:
	eX = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[134])))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b6 == 0 {
		goto a6
	}
	eZ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, E, b5)
	a = m.M
	j = eZ
a7:
	b7 = 710
	an = 0
	if j != 0 {
		goto a8
	}
	aR = 0
	y = z
	l = aR
	n = d
	o = E
	p = an
	q = h
	r = i
	s = aR
	t = aR
	u = b7
	v = g
	w = f
	x = e
	goto a
a5:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a9
	}
	eU = m.G13
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b3, eV)
	a = m.M
	if eW == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b4 = Fn8003(m, aQ)
	a = m.M
	if b4 == 0 {
		goto L
	}
	E = b4
	goto X
a6:
	e0 = m.Env.PyObject_GetAttr(m, E, b5)
	a = m.M
	j = e0
	goto a7
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	e1 = m.G5
	if e != e1 {
		goto ba
	}
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		A = ca
		goto Z
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	A = cc
Z:
	e9 = m.G5
	if f != e9 {
		goto bb
	}
	fa = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ck {
		goto bc
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = ck + 1
bc:
	fc = m.G5
	aS = fc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	fk = m.G5
	if g != fk {
		goto be
	}
	fl = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < co {
		goto bf
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(fm))) = co + 1
bf:
	fn = m.G5
	aT = fn
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	fv = m.G5
	if h != fv {
		goto bh
	}
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		T = cs
		goto z
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	T = cu
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	fD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fE = m.G27
	if fD == fE {
		goto bi
	}
	N = j
	ao = 0
	cB = b + 64 | 4
	cC = -2147483648
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	fF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if U == 0 {
		cQ = N
		cR = A
		cS = ao
		goto bk
	}
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + 1
bl:
	V = m.Env.PyObject_Vectorcall(m, N, cB, cC, U)
	a = m.M
	Fn7968(m, ao)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cI {
		goto ac
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cJ
	if cJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	if V != 0 {
		goto bm
	}
	a0 = 0
	cQ = a0
	cR = a0
	cS = a0
bk:
	cT = 0
	y = z
	l = cQ
	n = d
	o = cR
	p = cT
	q = h
	r = i
	s = cT
	t = cS
	u = b7
	v = g
	w = f
	x = e
	goto a
ba:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = m.G25
	if e2 != e3 {
		goto bn
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		I = e
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
	I = e
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto bo
	}
	ce = 0
	cg = ce
	ch = ce
bp:
	ci = 0
	y = z
	l = j
	n = d
	o = ci
	p = cg
	q = h
	r = i
	s = ch
	t = ci
	u = 711
	v = g
	w = f
	x = e
	goto a
bn:
	e4 = Fn8207(m, e)
	a = m.M
	I = e4
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	A = cj
	goto Z
bq:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = e8
	goto ah
bo:
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e6 = m.G25
	if e5 == e6 {
		cj = I
		goto ah
	}
	cf = 0
	e7 = Fn8208(m, b+108)
	a = m.M
	if cf <= e7 {
		goto bq
	}
	cg = 0
	ch = cf
	goto bp
bb:
	fd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fe = m.G25
	if fd != fe {
		goto br
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		J = f
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cl + 1
	J = f
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J != 0 {
		goto bs
	}
	de = an
	df = 0
	goto M
br:
	ff = Fn8207(m, f)
	a = m.M
	J = ff
	goto ai
bs:
	fg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fh = m.G25
	if fg == fh {
		cn = J
		goto aj
	}
	cm = 0
	fi = Fn8208(m, b+104)
	a = m.M
	if cm <= fi {
		goto bt
	}
	de = 0
	df = cm
	goto M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aS = cn
	goto bd
bt:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cn = fj
	goto aj
be:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = m.G25
	if fo != fp {
		goto bu
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		K = g
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cp + 1
	K = g
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	if K != 0 {
		goto bv
	}
	dc = an
	dd = 0
	goto N
bu:
	fq = Fn8207(m, g)
	a = m.M
	K = fq
	goto ak
bv:
	fr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fs = m.G25
	if fr == fs {
		cr = K
		goto al
	}
	cq = 0
	ft = Fn8208(m, b+100)
	a = m.M
	if cq <= ft {
		goto bw
	}
	dc = 0
	dd = cq
	goto N
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aT = cr
	goto bg
bw:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cr = fu
	goto al
bh:
	fw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fx = m.G25
	if fw != fx {
		goto bx
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		L = h
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cv + 1
	L = h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if L == 0 {
		da = an
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fA = m.G25
	if fz == fA {
		T = L
		goto z
	}
	cw = 0
	fB = Fn8208(m, b+96)
	a = m.M
	if fB < cw {
		da = cw
		goto O
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = fC
	goto z
bx:
	fy = Fn8207(m, h)
	a = m.M
	L = fy
	goto am
bi:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx + 1
by:
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cy {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cy + 1
bz:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	N = aU
	ao = aV
	cB = b + 64
	cC = 1
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a1 = m.Env.PyObject_VectorcallMethod(m, fH, b+64, int32(-2147483646), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto ao
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	cY = 0
	if a1 == 0 {
		a6 = 0
		a7 = cY
		a8 = 709
		goto y
	}
	cZ = 708
	F = m.Env.PyList_New(m, int32(2))
	a = m.M
	if F == 0 {
		a6 = a1
		a7 = cY
		a8 = cZ
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		c2 = c0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c2 = fI
bA:
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = d
	c3 = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[136])))
	fL = m.Env.PyDict_SetItem(m, z, fK, F)
	a = m.M
	if !(c3 <= fL) {
		dg = c3
		dh = 0
		di = F
		dj = cZ
		goto K
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	O = z
	a2 = h
	a3 = g
	a4 = f
	a5 = e
	goto P
aJ:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	bb = O
	dI = a2
	dJ = O
	bc = c9
	dK = a3
	dL = a4
	dM = a5
	goto G
az:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = ac
	dI = as
	dJ = 0
	bc = fM
	dK = aq
	dL = ar
	dM = ap
	goto G
}
func Fn9256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dX, b, v, dY, aX, aY, bk, dZ, d0, H, aq, d1, d2, d3, ar int32
	var bl, f, T, d4, d5, d6, as, d7, d8, d9, bm, bn, at, ea, eb, ec int32
	var ed, Y, bo, Z, aZ, bp, bq, br, bs, ee, a0, ef, aa, bt, bu, eg int32
	var eh, ei, bv, w, ej, ek, au, a1, bw, bx, by, bz, ab, bA, bB, bC int32
	var bD, t, av, bE, bF, aw, bG, bH, el, em, en, eo, bI, bJ, bK, bL int32
	var bM, ep, bN, eq, bO, er, es, x, a2, bP, ax, bQ, et, bR, bS, ac int32
	var eu, ev, bT, bU, bV, bW, y, bX, ad, ay, az, aA, aB, ew, c, ex int32
	var bY, aC, bZ, b0, b1, b2, b3, b4, b5, b6, ey, ez, a3, eA, eB, eC int32
	var b7, ae, b8, b9, ca, cb, eD, eE, cc, u, cd, ce, cf, eF, eG, eH int32
	var eI, cg, ch, ci, cj, ck, aD, eJ, eK, aE, eL, eM, af, ag, cl, cm int32
	var eN, cn, eO, co, eP, eQ, e, d, cp, cq, eR, cr, eS, cs, eT, eU int32
	var g, aF, aG, eV, ct, eW, eX, eY, cu, eZ, e0, cv, e1, cw, cx, cy int32
	var cz, I, cA, cB, e2, e3, a4, a5, cC, cD, e4, aH, aI, ah, a6, a7 int32
	var z, cE, cF, cG, cH, a8, i, j, e5, U, cI, cJ, cK, J, cL, cM int32
	var cN, cO, cP, e6, aJ, e7, aK, cQ, cR, e8, e9, fa, fb, fc, fd, cS int32
	var fe, ff, fg, fh, fi, a9, cT, ba, cU, ai, B, cV, fj, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, fk, bb, fl, aj, c5, c6, fm, fn, fo, c7 int32
	var bc, c8, C, fp, c9, fq, da, fr, fs, D, E, db, bd, ft, fu, fv int32
	var fw, fx, fy, dc, dd, de, fz, fA, aL, be, df, dg, dh, di, V, dj int32
	var ak, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, bf, al, am, an, du int32
	var dv, dw, dx, k, h, l, n, dy, dz, bg, bh, F, G, bi, o, p int32
	var q, r, s, dA, aM, aN, aO, aP, aQ, aR, dB, dC, K, L, N, O int32
	var P, dD, dE, Q, R, A, W, aS, dF, dG, dH, dI, dJ, bj, aT, aU int32
	var aV, dK, dL, X, S, dM, dN, aW, dO, dP, dQ, dR, dS, dT, dU, ao int32
	var fB, dV, dW int64
	_, _, _, _, _, _, _ = d3, d9, eu, eE, eY, fd, fi
	ap = 0
	dX = m.G0
	b = dX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == ap {
		ao = ap
		goto f
	}
	dY = m.G1
	fB = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fB
	if l3 == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto d
	}
	if aX == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 11949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 122704
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, as+122245, b+32)
	a = m.M
d:
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	dU = m.G1
	Fn9173(m, dU+11921, 22, dU+2124)
	a = m.M
	ao = ap
f:
	m.G0 = b + 112
	return ao
g:
	if S == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		ao = X
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		ao = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ao = X
	goto f
C:
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		X = aU
		S = aV
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL
	if dL != 0 {
		X = aU
		S = aV
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	X = aU
	S = aV
	goto g
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	dJ = m.G1
	Fn9173(m, dJ+11921, W, dJ+2124)
	a = m.M
	bj = 0
	if Q == bj {
		X = bj
		S = R
		goto g
	}
	aT = Q
	aU = bj
	aV = R
	goto C
h:
	if K == 0 {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dE
	if dE != 0 {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = L
	R = N
	A = O
	W = P
	goto e
D:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		K = aN
		L = aO
		N = aP
		O = aQ
		P = aR
		goto h
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		K = aN
		L = aO
		N = aP
		O = aQ
		P = aR
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	K = aN
	L = aO
	N = aP
	O = aQ
	P = aR
	goto h
b:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dA == 0 {
		K = o
		L = p
		N = q
		O = r
		P = s
		goto h
	}
	aM = dA
	aN = o
	aO = p
	aP = q
	aQ = r
	aR = s
	goto D
c:
	bi = 0
	o = bi
	p = F
	q = bi
	r = bi
	s = G
	goto b
an:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[138])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[139])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if aa == br {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bt {
		w = aa
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt + 1
	w = aa
E:
	ej = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ek = m.G27
	if ej == ek {
		goto ap
	}
	ab = w
	bA = 0
	bB = b + 92
	bC = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bD = 0
	t = Fn9197(m, ab, bB, bC, bD)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	if t != 0 {
		goto ar
	}
	bg = 41
G:
	bh = 0
	o = bh
	p = bh
	q = bh
	r = aw
	s = bg
	goto b
as:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	Y = Fn9197(m, ed, b+92, -2147483647, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	if Y != 0 {
		goto at
	}
	bo = 0
	Q = at
	R = bo
	A = bo
	W = 36
	goto e
au:
	if H == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
p:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[141])))
	d6 = m.Env.PyObject_HasAttrWithError(m, f, d5)
	a = m.M
	switch d6 + 1 {
	case 0:
		o = T
		p = T
		q = T
		r = T
		s = 35
		goto b
	case 1:
		goto as
	default:
		goto an
	}
z:
	if l2 != 1 {
		goto am
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	f = ar
	goto p
A:
	dZ = m.G1
	d0 = Fn9249(m, l3, l1+l2<<2, b+88, v, b+84, l2, aX, dZ+11949, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d0 < 0 {
		goto au
	}
	if l2 != 0 {
		f = H
		goto p
	}
	if H != 0 {
		f = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 11949
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 122704
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aq+122245, b+64)
	a = m.M
	goto d
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	goto A
at:
	Z = 0
	Fn9206(m, Y, Z, Z)
	a = m.M
	aZ = 36
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		F = Z
		G = aZ
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq
	if bq != 0 {
		F = Z
		G = aZ
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = Z
	G = aZ
	goto c
H:
	F = 0
	G = 41
	goto c
ao:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto ax
	}
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bu, eh)
	a = m.M
	if ei == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bv = Fn9175(m, a0)
	a = m.M
	if bv == 0 {
		goto H
	}
	w = bv
	goto E
ap:
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bw + 1
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
az:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	ab = a1
	bA = au
	bB = b + 88
	bC = 2
	goto aq
ar:
	el = m.G22
	if t == el {
		goto J
	}
	em = m.G21
	if t == em {
		goto J
	}
	en = m.G5
	if t != en {
		goto aA
	}
J:
	eo = m.G22
	bK = base.B2i32(t == eo)
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if bK == 0 {
		goto L
	}
	ep = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[142])))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bO == 0 {
		goto aC
	}
	er = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, f, bN)
	a = m.M
	x = er
aD:
	a2 = 42
	if x == 0 {
		bg = a2
		goto G
	}
	bP = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[143])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[144])))
	if bQ < 1 {
		goto M
	}
	et = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if et != 16 {
		goto M
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[144]))) = bS
	ac = *(*int32)(unsafe.Add(a, uint32(bR+989108+bS<<2)+436))
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dV
	*(*int64)(unsafe.Add(a, uint32(ac))) = dV
	eu = m.Env.PyObject_Init(m, ac, ax)
	a = m.M
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	y = ac
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bX + 1
aF:
	ad = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	az = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147])))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	c = m.Env.X_PyObject_GC_New(m, ew)
	a = m.M
	if c == 0 {
		ae = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	ex = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ex + 5066
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bY + 1
aG:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aC
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aC)
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	if az == aC {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bZ + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	if aA == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	if ay == 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b1 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay
	if aB == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ez)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	if ey == a3 {
		goto aH
	}
	eA = m.G1
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+54409)
	a = m.M
	b7 = 0
	o = c
	p = a3
	q = b7
	r = b7
	s = a2
	goto b
a:
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto T
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	o = k
	p = 0
	q = l
	r = aw
	s = n
	goto b
aA:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aB
	}
	k = 0
	h = t
	l = bI
	n = 41
	goto a
L:
	eN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[141])))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if co == 0 {
		goto aI
	}
	eP = m.T0[co].(func(*base.Module, int32, int32) int32)(m, f, cn)
	a = m.M
	e = eP
aJ:
	if e != 0 {
		goto aK
	}
	bg = 49
	goto G
aC:
	es = m.Env.PyObject_GetAttr(m, f, bN)
	a = m.M
	x = es
	goto aD
aH:
	eD = m.G5
	eE = Fn9188(m, c, eD, b+88)
	a = m.M
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cc)
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u != 0 {
		goto aL
	}
	cd = 0
	o = c
	p = cd
	q = cc
	r = cd
	s = a2
	goto b
q:
	b8 = 42
	b9 = m.G1
	Fn9173(m, b9+32404, b8, b9+2124)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	k = 0
	h = x
	l = 0
	n = b8
	goto a
M:
	ev = *(*int32)(unsafe.Add(a, uint32(ax)+152))
	bT = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, ax, 0)
	a = m.M
	if bT != 0 {
		y = bT
		goto aE
	}
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		ae = bU
		goto q
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	ae = bW
	goto q
aL:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	eF = m.G22
	if u == eF {
		goto W
	}
	eG = m.G21
	if u == eG {
		goto W
	}
	eH = m.G5
	if u != eH {
		goto aM
	}
W:
	eI = m.G22
	ci = base.B2i32(u == eI)
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if ci == 0 {
		goto L
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eK
	aE = 44
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	af = Fn9197(m, eM, b+92, -2147483647, aD)
	a = m.M
	if af == aD {
		F = aD
		G = aE
		goto c
	}
	ag = 0
	Fn9206(m, af, ag, ag)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		F = ag
		G = aE
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		F = ag
		G = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = ag
	G = aE
	goto c
aM:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aN
	}
	k = 0
	h = u
	l = cg
	n = 42
	goto a
aI:
	eQ = m.Env.PyObject_GetAttr(m, f, cn)
	a = m.M
	e = eQ
	goto aJ
aK:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		cp = 0
		o = cp
		p = cp
		q = e
		r = aw
		s = 50
		goto b
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	eR = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[142])))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cs == cq {
		goto aO
	}
	eT = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	g = eT
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	aF = 0
	aG = 52
	if g == aF {
		k = aF
		h = d
		l = e
		n = aG
		goto a
	}
	eV = m.G5
	if g != eV {
		goto aQ
	}
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ct + 19817
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, ct+122409, b)
	a = m.M
	k = aF
	h = d
	l = e
	n = aG
	goto a
aO:
	eU = m.Env.PyObject_GetAttr(m, f, cr)
	a = m.M
	g = eU
	goto aP
aQ:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eZ = m.G9
	e0 = m.G1
	if cu == eZ {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[151])))
	e1 = m.G33
	if cu != e1 {
		goto aS
	}
aR:
	cw = m.Env.PyDict_Size(m, g)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if cx <= 1073741823 {
		goto aT
	}
	ah = g
	a6 = cw
	a7 = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		k = aF
		h = d
		l = e
		n = aG
		goto a
	}
	z = ah
	cE = a6
	cF = a7
aU:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	i = a8
	j = a8
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e5 = Fn9258(m, z, cE, b+104, b+100, b+108, cF)
	a = m.M
	switch e5 + 1 {
	case 0:
		al = i
		am = j
		an = 52
		goto aa
	case 1:
		goto aV
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == cK {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto t
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = m.Env.PySequence_Contains(m, e, U)
	a = m.M
	if cO < cN {
		goto i
	}
	if cO != 1 {
		goto aW
	}
	cP = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[138])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[152])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aJ, e7)
	a = m.M
	if aK == 0 {
		goto aX
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cQ < 1073741824 {
		ba = aK
		cU = cQ
		goto ab
	}
	ai = aK
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	if B == 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cV + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fj = m.Env.PyDict_SetItem(m, d, U, B)
	a = m.M
	if fj != 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		i = J
		j = U
		goto r
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		i = J
		j = U
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = J
	j = U
	goto r
ac:
	z = I
	cE = 0
	cF = cz
	goto aU
aS:
	if cv == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	cz = 0
	I = m.Env.PyObject_VectorcallMethod(m, cv, b+88, int32(-2147483647), cz)
	a = m.M
	if I != 0 {
		goto a0
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	k = cA
	h = d
	l = e
	n = aG
	goto a
aT:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx + cy
	ah = g
	a6 = cw
	a7 = cy
	goto Y
j:
	ah = aH
	a6 = aI
	a7 = 0
	goto Y
aZ:
	e4 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	aH = e4
	aI = 0
	goto j
a0:
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e2 = m.G29
	if cB == e2 {
		goto ac
	}
	e3 = m.G28
	if cB == e3 {
		goto ac
	}
	a4 = m.Env.PyObject_GetIter(m, I)
	a = m.M
	a5 = 0
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		aH = a4
		aI = a5
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		aH = a4
		aI = a5
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aH = a4
	aI = a5
	goto j
aa:
	if am == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto v
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if al != 0 {
		goto a1
	}
	k = z
	h = d
	l = e
	n = an
	goto a
i:
	al = J
	am = U
	an = 51
	goto aa
aV:
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if j == 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c4 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[138])))
	bb = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[153])))
	fl = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bb, fl)
	a = m.M
	if aj == 0 {
		goto a2
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	C = aj
a4:
	fp = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[154])))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if da == 0 {
		goto a5
	}
	fr = m.T0[da].(func(*base.Module, int32, int32) int32)(m, f, c9)
	a = m.M
	D = fr
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto a7
	}
	Q = d
	R = e
	A = 0
	W = 55
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
	ai = ba
	goto u
aW:
	a9 = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cT {
		ai = a9
		goto u
	}
	ba = a9
	cU = cT
	goto ab
aX:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto a8
	}
	e8 = m.G13
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cR, e9)
	a = m.M
	if fa == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[155])))
	fd = m.Env.PyObject_GetOptionalAttr(m, fc, aJ, b+88)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cS != 0 {
		ai = cS
		goto u
	}
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	ff = m.G1
	fg = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+70190, b+16)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto i
a2:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto af
	}
	fm = m.G13
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, c6, fn)
	a = m.M
	if fo != 0 {
		goto a9
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = c7
ba:
	o = 0
	p = d
	q = e
	r = c8
	s = 55
	goto b
af:
	bc = Fn9175(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if bc != 0 {
		C = bc
		goto a4
	}
	c8 = 0
	goto ba
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a5:
	fs = m.Env.PyObject_GetAttr(m, f, c9)
	a = m.M
	D = fs
	goto a6
a7:
	E = m.Env.PyDict_Copy(m, v)
	a = m.M
	if E == 0 {
		db = 0
		aM = D
		aN = db
		aO = d
		aP = e
		aQ = db
		aR = 55
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(bd)+84))
	fu = m.G33
	if bd == fu {
		goto ag
	}
	if ft&536870912 != 0 {
		goto ag
	}
	fv = m.G33
	fw = m.Env.PyType_IsSubtype(m, bd, fv)
	a = m.M
	if fw == 0 {
		goto bb
	}
ag:
	fx = Fn9259(m, E, d)
	a = m.M
	dc = fx
bc:
	dd = 0
	de = 55
	if dc < dd {
		o = dd
		p = d
		q = e
		r = E
		s = de
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fA = m.G27
	if fz == fA {
		goto bd
	}
	V = 0
	dj = -2147483647
	ak = C
	dk = b + 92
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	dl = m.Env.PyObject_VectorcallDict(m, ak, dk, dj, E)
	a = m.M
	if V == 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		goto aj
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	if dl != 0 {
		aT = d
		aU = dl
		aV = e
		goto C
	}
	o = bf
	p = d
	q = e
	r = bf
	s = de
	goto b
bb:
	fy = Fn9260(m, E, d)
	a = m.M
	dc = fy
	goto bc
bd:
	aL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	df = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < df {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = df + 1
bf:
	dg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	V = be
	dj = 2
	ak = aL
	dk = b + 88
	goto be
a1:
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(dw <= 1073741823) {
		k = z
		h = d
		l = e
		n = an
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		k = z
		h = d
		l = e
		n = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	k = z
	h = d
	l = e
	n = an
	goto a
}
func Fn9272(m *base.Module) int32 {
	a := m.M
	var aV, b, X, c, N, aW, aX, aY, aZ, a0, Y, O, a1, a2, a3, a4 int32
	var Z, P, a5, a6, a7, a8, aa, Q, a9, ba, bb, bc, bd, ab, R, be int32
	var U, bf, bg, bh, ac, j, bi, bj, bk, bl, bm, bn, bo, bp, bq, ad int32
	var k, br, bs, bt, bu, bv, bw, bx, by, bz, ae, l, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, af, n, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var ag, o, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ah, p, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ai, q, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, aj, r, cj, ck, cl, cm, cn, co, cp, cq, cr, ak, s, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, al, t, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, am, u, cK, cL, cM, cN, cO, cP, cQ, cR, cS, an, v, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, ao, w, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, ap, x, db, dc, dd, de, df, dg, dh, di, dj, aq, y int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, ar, z, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, as, A, dC, dD, dE, dF, dG, dH, dI, dJ, dK, at int32
	var B, dL, dM, dN, dO, dP, dQ, dR, dS, dT, au, g, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, av, d, d5, d6, d7, d8, d9, ea, eb int32
	var aw, ax, ec, ed, ee, ef, ay, S, eg, eh, ei, ej, ek, az, I, el int32
	var em, en, eo, ep, eq, er, aA, h, es, et, eu, ev, ew, aB, ex, ey int32
	var ez, eA, aC, D, eB, eC, eD, eE, eF, eG, eH, eI, aD, K, eJ, eK int32
	var eL, eM, eN, eO, aE, E, eP, eQ, eR, eS, eT, eU, eV, eW, aF, F int32
	var eX, eY, eZ, aG, e0, e1, e2, e3, aH, f, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, aI, e, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, aJ, J, ft, fu, fv, fw, fx, fy, aK, i, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, aL, L, fJ, fK, fL, fM, fN int32
	var fO, aM, G, fP, fQ, fR, fS, fT, fU, fV, fW, aN, H, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, aO, C, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var aP, aQ, aR, V, aS, W, aT, aU, T int32
	var ge, gf, gg int64
	aV = m.G0
	b = aV - 208
	m.G0 = b
	X = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		T = X
		goto b
	}
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158])))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[159])))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[160])))
	Y = Fn9292(m, b+156, b+160, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161]))) = Y
	if Y == 0 {
		goto a
	}
	O = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ge
	a1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[158])))
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	Z = Fn9292(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166]))) = Z
	if Z == 0 {
		goto a
	}
	P = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gf
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[164])))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	aa = Fn9292(m, b+148, b+160, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169]))) = aa
	if aa == 0 {
		goto a
	}
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[158])))
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[159])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	ab = Fn9292(m, b+144, b+160, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[172]))) = ab
	if ab == 0 {
		goto a
	}
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	U = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	bf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[158])))
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	ac = Fn9292(m, b+140, b+160, bg, U, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174]))) = ac
	if ac == 0 {
		goto a
	}
	j = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	ad = Fn9292(m, b+136, b+160, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	ae = Fn9292(m, b+132, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184]))) = ae
	if ae == 0 {
		goto a
	}
	l = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	af = Fn9292(m, b+128, b+160, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187]))) = af
	if af == 0 {
		goto a
	}
	n = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	ag = Fn9292(m, b+124, b+160, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	ah = Fn9292(m, b+120, b+160, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	ai = Fn9292(m, b+116, b+160, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[179])))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	aj = Fn9292(m, b+112, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198]))) = aj
	if aj == 0 {
		goto a
	}
	r = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	ak = Fn9292(m, b+108, b+160, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201]))) = ak
	if ak == 0 {
		goto a
	}
	s = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	al = Fn9292(m, b+104, b+160, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203]))) = al
	if al == 0 {
		goto a
	}
	t = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	am = Fn9292(m, b+100, b+160, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	an = Fn9292(m, b+96, b+160, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209]))) = an
	if an == 0 {
		goto a
	}
	v = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	ao = Fn9292(m, b+92, b+160, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212]))) = ao
	if ao == 0 {
		goto a
	}
	w = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[179])))
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	ap = Fn9292(m, b+88, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215]))) = ap
	if ap == 0 {
		goto a
	}
	x = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = de
	df = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[158])))
	di = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[211])))
	aq = Fn9292(m, b+84, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[217]))) = aq
	if aq == 0 {
		goto a
	}
	y = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[179])))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	ar = Fn9292(m, b+80, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220]))) = ar
	if ar == 0 {
		goto a
	}
	z = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222])))
	as = Fn9292(m, b+76, b+160, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[223]))) = as
	if as == 0 {
		goto a
	}
	A = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179])))
	dK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[225])))
	at = Fn9292(m, b+72, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[226]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[205])))
	au = Fn9292(m, b+68, b+160, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[228]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4
	av = Fn9292(m, b+64, b+160, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239]))) = av
	if av == 0 {
		goto a
	}
	d = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eb
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ax
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	ay = Fn9292(m, b+60, b+160, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[158])))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[249])))
	ek = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[250])))
	az = Fn9292(m, b+56, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[251]))) = az
	if az == 0 {
		goto a
	}
	I = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[249])))
	er = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253])))
	aA = Fn9292(m, b+52, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[254]))) = aA
	if aA == 0 {
		goto a
	}
	h = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	ex = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	aC = Fn9292(m, b+48, b+160, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262])))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	aD = Fn9292(m, b+44, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[264]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[158])))
	eN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	eO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[267])))
	aE = Fn9292(m, b+40, b+160, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[268]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[158])))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	eW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	aF = Fn9292(m, b+36, b+160, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273]))) = aF
	if aF == 0 {
		goto a
	}
	F = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eZ
	aG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277])))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	aH = Fn9292(m, b+32, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[279]))) = aH
	if aH == 0 {
		goto a
	}
	f = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ff
	aI = Fn9292(m, b+28, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287]))) = aI
	if aI == 0 {
		goto a
	}
	e = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	aJ = Fn9292(m, b+24, b+160, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296]))) = aJ
	if aJ == 0 {
		goto a
	}
	J = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fu
	gg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gg
	fv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[158])))
	fx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[299])))
	fy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[300])))
	aK = Fn9292(m, b+20, b+160, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[301]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	aL = Fn9292(m, b+16, b+160, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307]))) = aL
	if aL == 0 {
		goto a
	}
	L = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[158])))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[310])))
	fO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[311])))
	aM = Fn9292(m, b+12, b+160, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[312]))) = aM
	if aM == 0 {
		goto a
	}
	G = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	fV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[315])))
	fW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[316])))
	aN = Fn9292(m, b+8, b+160, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[317]))) = aN
	if aN == 0 {
		goto a
	}
	H = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[319])))
	f4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[320])))
	aO = Fn9292(m, b+4, b+160, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[321]))) = aO
	if aO == 0 {
		goto a
	}
	C = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[325])))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[326])))
	aP = Fn9292(m, b, b+160, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[327]))) = aP
	if aP == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		T = 0
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	V = 0
	if aR == V {
		aU = V
		goto c
	}
	T = V
b:
	m.G0 = b + 208
	return T
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = aU
	goto b
a:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		T = X
		goto b
	}
	W = -1
	aT = aS + W
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		T = W
		goto b
	}
	aU = W
	goto c
}
func Fn11081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, eB, b, eC, a5, a6, bP, eD, eE, G, aP, eF, eG, eH, aQ, bQ int32
	var h, eI, bR, eJ, bS, eK, aR, eL, eM, eN, bT, bU, eO, H, eP, eQ int32
	var c, bV, bW, bX, eR, eS, bY, bZ, aS, b0, eT, b1, a7, b2, b3, al int32
	var eU, eV, eW, eX, a8, b4, b5, b6, eY, eZ, e0, aT, b7, a9, b8, b9 int32
	var ca, ba, am, an, cb, cc, l, cd, ce, e1, bb, y, ao, cf, e2, e3 int32
	var bc, cg, ch, ci, cj, ck, n, e, e4, e5, d, cl, e6, e7, cm, cn int32
	var aU, co, e8, cp, bd, cq, cr, ap, e9, fa, fb, fc, be, cs, ct, cu int32
	var fd, fe, ff, aV, cv, bf, cw, cx, cy, bg, aq, ar, cz, cA, o, cB int32
	var cC, fg, bh, I, as, cD, fh, fi, cE, cF, cG, cH, cI, p, q, cJ int32
	var cK, fj, cL, fk, cM, fl, fm, i, fn, v, fo, bi, cN, fp, bj, cO int32
	var fq, cP, cQ, bk, w, fr, fs, ft, fu, fv, aW, cR, cS, fw, at, bl int32
	var cT, bm, cU, cV, cW, cX, au, cY, bn, bo, bp, fx, fy, bq, cZ, fz int32
	var fA, av, c0, fB, fC, aw, c1, aX, c2, t, c3, c4, c5, br, c6, c7 int32
	var bs, c8, c9, da, db, fD, J, fE, fF, fG, k, dc, dd, de, fH, df int32
	var fI, dg, fJ, fK, j, aY, bt, fL, fM, fN, dh, di, fO, fP, bu, fQ int32
	var aZ, bv, dj, f, bw, fR, dk, dl, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, a0, f3, a1, bx, dm, g, f4, f5, r, f6, f7, s, f8 int32
	var f9, u, ga, dn, gb, do, gc, gd, K, ge, gf, z, dp, dq, T, gg int32
	var gh, gi, gj, gk, gl, dr, gm, gn, gp, gq, gr, gs, L, ds, U, V int32
	var W, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, by, bz, dM, dN, dO, dP, dQ, dR, dS, gt, dT, dU int32
	var gu, gv, gw, a2, bA, bB, ax, dV, dW, dX, dY, dZ, d0, d1, gx, d2 int32
	var d3, gy, gz, gA, d4, a3, d5, d6, d7, d8, d9, ea, eb, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, N, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ec, ed, ee, bL, bM, O, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, ef, eg, A, B, C, aI, ah, ai, aj, D, E, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, bN, aJ, aK, aL, aM, es, et, P, Q int32
	var R, S, eu, ev, ew, ex, x, F, a4, ey, ez, eA, aN, aO int32
	var gB int64
	var ak float64
	_, _, _, _, _, _, _, _ = eH, eN, eX, e0, fc, ff, gw, gA
	bO = 0
	eB = m.G0
	b = eB - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bO
	eC = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(eC)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gB
	if l3 == bO {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto b
	}
	if a5 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR + 13363
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 122704
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aR+122245, b+96)
	a = m.M
b:
	eA = m.G1
	Fn11008(m, eA+13346, 106, eA+2726)
	a = m.M
	aN = b
	aO = 0
e:
	m.G0 = aN + 208
	return aO
C:
	if H == 0 {
		goto D
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[329])))
	c = m.Env.PyNumber_Divmod(m, H, eQ)
	a = m.M
	if c == 0 {
		d4 = H
		goto E
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = m.G29
	if bX == eR {
		goto av
	}
	eS = m.G28
	if bX != eS {
		goto aw
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bY != 2 {
		al = bY
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b0 {
		b1 = bZ
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b0 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = eT
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b2 <= 1073741823 {
		b9 = aS
		ca = b2
		ba = a7
		goto H
	}
	am = aS
	an = a7
I:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		n = am
		e = an
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc == 0 {
		ci = am
		cj = c
		ck = an
		goto J
	}
	n = am
	e = an
f:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[329])))
	d = m.Env.PyNumber_Divmod(m, n, e5)
	a = m.M
	if d != 0 {
		goto ay
	}
	dV = 111
	dW = n
	dX = 0
az:
	dY = m.G1
	Fn11008(m, dY+13346, dV, dY+2726)
	a = m.M
	aJ = dW
	aK = e
	aL = dX
	aM = 0
K:
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		P = b
		Q = aK
		R = aL
		S = aM
		goto k
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = et
	if et != 0 {
		P = b
		Q = aK
		R = aL
		S = aM
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	P = b
	Q = aK
	R = aL
	S = aM
k:
	if Q == 0 {
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto l
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	if R == 0 {
		x = P
		F = S
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		x = P
		F = S
		goto g
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		x = P
		F = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	x = P
	F = S
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if a4 == 0 {
		aN = x
		aO = F
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ey {
		aN = x
		aO = F
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ez
	if ez != 0 {
		aN = x
		aO = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aN = x
	aO = F
	goto e
aA:
	eO = m.Env.PyObject_GetAttr(m, h, bR)
	a = m.M
	H = eO
	goto C
aB:
	if G == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
m:
	eI = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[330])))
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bS == 0 {
		goto aA
	}
	eK = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, h, bR)
	a = m.M
	H = eK
	goto C
A:
	if l2 != 1 {
		goto au
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	h = aQ
	goto m
B:
	eD = m.G1
	eE = Fn11049(m, l3, l1+l2<<2, b+160, b+156, l2, a5, eD+13363)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eE < 0 {
		goto aB
	}
	if l2 != 0 {
		h = G
		goto m
	}
	if G != 0 {
		h = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP + 13363
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP + 122704
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aP+122245, b+128)
	a = m.M
	goto b
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	goto B
c:
	if D == 0 {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ei
	if ei != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if B == 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = em
	if em != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto q
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto r
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	er = m.G1
	Fn11008(m, er+13346, aI, er+2726)
	a = m.M
	bN = 0
	if ah == bN {
		P = b
		Q = ai
		R = aj
		S = bN
		goto k
	}
	aJ = ah
	aK = ai
	aL = aj
	aM = bN
	goto K
s:
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		A = az
		B = aA
		C = aB
		aI = aC
		ah = aD
		ai = aE
		aj = aF
		D = aG
		E = aH
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		A = az
		B = aA
		C = aB
		aI = aC
		ah = aD
		ai = aE
		aj = aF
		D = aG
		E = aH
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	A = az
	B = aA
	C = aB
	aI = aC
	ah = aD
	ai = aE
	aj = aF
	D = aG
	E = aH
	goto c
t:
	O = 0
	ay = c
	az = O
	aA = bL
	aB = O
	aC = bM
	aD = O
	aE = O
	aF = O
	aG = O
	aH = O
	goto s
D:
	ee = m.G1
	Fn11008(m, ee+13346, 110, ee+2726)
	a = m.M
	x = b
	F = 0
	goto g
d:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto L
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	if X == 0 {
		A = Y
		B = Z
		C = aa
		aI = ab
		ah = ac
		ai = ad
		aj = ae
		D = af
		E = ag
		goto c
	}
	ay = X
	az = Y
	aA = Z
	aB = aa
	aC = ab
	aD = ac
	aE = ad
	aF = ae
	aG = af
	aH = ag
	goto s
u:
	bK = 0
	N = bC
	X = bD
	Y = bE
	Z = bK
	aa = bK
	ab = bF
	ac = bG
	ad = bH
	ae = bI
	af = bJ
	ag = bK
	goto d
M:
	eb = 0
	bC = d5
	bD = d6
	bE = eb
	bF = d7
	bG = d8
	bH = d9
	bI = ea
	bJ = eb
	goto u
E:
	a3 = 0
	d5 = d4
	d6 = a3
	d7 = 110
	d8 = a3
	d9 = a3
	ea = a3
	goto M
N:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		goto O
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d1
	if d1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	gx = Fn11084(m)
	a = m.M
	if gx != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dZ
	d2 = m.G1
	if y != 0 {
		goto aF
	}
	d3 = 27185
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2 + d3
	gy = m.G17
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, d2+52540, b+80)
	a = m.M
aE:
	if y == 0 {
		goto D
	}
	d4 = y
	goto E
J:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	n = ci
	e = ck
	goto f
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(e1)+112))
	y = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		goto aI
	}
	dZ = 0
	goto N
Q:
	bL = 0
	bM = 110
	goto t
aw:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l != 0 {
		goto aH
	}
	goto Q
H:
	*(*int32)(unsafe.Add(a, uint32(ba))) = ca + 1
	am = b9
	an = ba
	goto I
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b7 + 1
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= b8 {
		am = aT
		an = a9
		goto I
	}
	b9 = aT
	ca = b8
	ba = a9
	goto H
G:
	if al < 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	eU = m.G1
	eV = m.G17
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+122329, b+48)
	a = m.M
	goto Q
av:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 2 {
		goto aJ
	}
	al = b3
	goto G
aL:
	a8 = 0
	b4 = 110
	if al < a8 {
		bL = a8
		bM = b4
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	b5 = m.G1
	if al != 0 {
		goto aM
	}
	b6 = 27185
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5 + b6
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, b5+52540, b+64)
	a = m.M
	bL = a8
	bM = b4
	goto t
aM:
	b6 = 122704
	goto aN
aI:
	ao = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ao == 0 {
		dZ = 1
		goto N
	}
	cf = 0
	e2 = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	e3 = Fn11082(m, e2)
	a = m.M
	if !(cf <= e3) {
		bc = 0
		bC = y
		bD = bc
		bE = l
		bF = 110
		bG = cf
		bH = bc
		bI = bc
		bJ = ao
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		n = y
		e = ao
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		n = y
		e = ao
		goto f
	}
	ci = y
	cj = l
	ck = ao
	goto J
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G29
	if cl == e6 {
		goto aO
	}
	e7 = m.G28
	if cl != e7 {
		goto aP
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 2 {
		ap = cm
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < co {
		cp = cn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = co + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cp = e8
aQ:
	bd = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cq <= 1073741823 {
		cx = cq
		cy = aU
		bg = bd
		goto S
	}
	aq = aU
	ar = bd
T:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		p = aq
		q = ar
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA == 0 {
		cG = d
		cH = aq
		cI = ar
		goto U
	}
	p = aq
	q = ar
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	fj = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[331])))
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cM == 0 {
		goto aR
	}
	fl = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, h, cL)
	a = m.M
	i = fl
aS:
	if i != 0 {
		goto aT
	}
	dV = 112
	dW = q
	dX = p
	goto az
v:
	ax = 0
	ay = d
	az = ax
	aA = bA
	aB = ax
	aC = bB
	aD = n
	aE = e
	aF = ax
	aG = ax
	aH = ax
	goto s
W:
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	gt = Fn11084(m)
	a = m.M
	if gt != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dT = m.G1
	if I != 0 {
		goto aV
	}
	dU = 27185
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	gu = m.G17
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, dT+52540, b+32)
	a = m.M
aU:
	a2 = 0
	A = a2
	B = 0
	C = a2
	aI = 111
	ah = n
	ai = e
	aj = a2
	D = I
	E = a2
	goto c
U:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	p = cH
	q = cI
	goto h
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	I = m.T0[bh].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if I != 0 {
		goto aY
	}
	dQ = 0
	goto W
Z:
	bA = 0
	bB = 111
	goto v
aP:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o != 0 {
		goto aX
	}
	goto Z
S:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cx + 1
	aq = cy
	ar = bg
	goto T
aZ:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cv {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv + 1
a0:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cw {
		aq = aV
		ar = bf
		goto T
	}
	cx = cw
	cy = aV
	bg = bf
	goto S
R:
	if ap < 3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	e9 = m.G1
	fa = m.G17
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+122329, b)
	a = m.M
	goto Z
aO:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr == 2 {
		goto aZ
	}
	ap = cr
	goto R
a1:
	be = 0
	cs = 111
	if ap < be {
		bA = be
		bB = cs
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	ct = m.G1
	if ap != 0 {
		goto a2
	}
	cu = 27185
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct + cu
	fd = m.G17
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ct+52540, b+16)
	a = m.M
	bA = be
	bB = cs
	goto v
a2:
	cu = 122704
	goto a3
aY:
	as = m.T0[bh].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if as == 0 {
		dQ = 1
		goto W
	}
	cD = 0
	fh = m.T0[bh].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fi = Fn11082(m, fh)
	a = m.M
	if !(cD <= fi) {
		bC = as
		bD = 0
		bE = o
		bF = 111
		bG = n
		bH = e
		bI = cD
		bJ = I
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		p = I
		q = as
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		p = I
		q = as
		goto h
	}
	cG = o
	cH = I
	cI = as
	goto U
aR:
	fm = m.Env.PyObject_GetAttr(m, h, cL)
	a = m.M
	i = fm
	goto aS
aT:
	fn = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[332])))
	fo = m.G5
	if v == fo {
		goto aa
	}
	bi = 0
	if i == v {
		t = bi
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G25
	if cN != fp {
		goto a4
	}
	ak = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 15 < uint32(bj) {
		goto a5
	}
	cO = 1
	fq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if base.F64_lt(ak, base.F64_convert_i32_s(fq*(cO-bj&3))) != 0 {
		t = cO
		goto a
	}
w:
	t = 0
a:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if t == 0 {
		goto a6
	}
	c5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[333])))
	c6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= c6 {
		J = br
		goto ac
	}
	c9 = c6
	da = br
	db = c5 + 1006912
a7:
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 + 1
	fD = *(*int32)(unsafe.Add(a, uint32(db)))
	J = fD
ac:
	fE = m.G5
	if J != fE {
		k = J
		goto a8
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[334])))
	k = fG
a8:
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
a9:
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fH = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[331])))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if dg == 0 {
		goto ba
	}
	fJ = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, h, df)
	a = m.M
	j = fJ
bb:
	aY = 112
	bt = 0
	if j != 0 {
		goto bc
	}
	dL = 0
bd:
	by = dL
	bz = 0
ae:
	dM = by
	dN = 0
	dO = bz
be:
	dP = 0
	N = k
	X = dM
	Y = dN
	Z = dP
	aa = dP
	ab = aY
	ac = q
	ad = e
	ae = p
	af = dO
	ag = bt
	goto d
af:
	d5 = i
	d6 = c2
	d7 = 112
	d8 = q
	d9 = e
	ea = p
	goto M
i:
	t = int32(uint32(aX) >> 31)
	goto a
x:
	if aw == 0 {
		t = bi
		goto a
	}
	if at&2 != 0 {
		goto bf
	}
	c1 = aw
bg:
	aX = c1
	goto i
bh:
	fB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aw = fB - fC
	goto x
j:
	c0 = 0
	if av < c0 {
		c2 = c0
		goto af
	}
	t = av
	goto a
aa:
	fz = m.Env.PyObject_RichCompare(m, i, v, int32(0))
	a = m.M
	fA = Fn11055(m, fz)
	a = m.M
	av = fA
	goto j
a4:
	fw = m.G24
	if cN != fw {
		goto aa
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if at != bl {
		goto bi
	}
	au = int32(uint32(at) >> 3)
bj:
	if au == 0 {
		t = bi
		goto a
	}
	if au == 1 {
		goto bh
	}
	cY = au<<2 + 8
	bn = au
	bo = i + cY
	bp = v + cY
bk:
	fx = *(*int32)(unsafe.Add(a, uint32(bo)))
	fy = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = fx - fy
	if uint32(bn) < 2 {
		aw = bq
		goto x
	}
	cZ = -4
	if bq == 0 {
		bn = bn + -1
		bo = bo + cZ
		bp = bp + cZ
		goto bk
	}
	aw = bq
	goto x
a5:
	if uint64(base.I64_reinterpret_f64(ak)<<1) < 18437736874454810624 {
		goto bl
	}
	if base.F64_lt(ak, float64(0)) == 0 {
		goto w
	}
	t = 1
	goto a
bl:
	cP = bj & 3
	if base.F64_ge(ak, float64(0)) == 0 {
		goto bm
	}
	cQ = 1
	if uint32(cQ) < uint32(cP) {
		goto w
	}
	if base.F64_lt(ak, float64(1.073741824e+09)) != 0 {
		t = cQ
		goto a
	}
bn:
	bk = 0
	w = m.Env.PyObject_RichCompare(m, i, v, bk)
	a = m.M
	if w == bk {
		c2 = bk
		goto af
	}
	fr = m.G22
	if w == fr {
		goto ag
	}
	fs = m.G21
	if w == fs {
		goto ag
	}
	ft = m.G5
	if w != ft {
		goto bo
	}
ag:
	fu = m.G22
	aW = base.B2i32(w == fu)
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		av = aW
		goto j
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		av = aW
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	av = aW
	goto j
bm:
	if cP == 0 {
		t = 1
		goto a
	}
	if base.F64_gt(ak, float64(-1.073741824e+09)) != 0 {
		goto w
	}
	goto bn
bo:
	fv = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aW = fv
	goto bp
bi:
	cT = 3
	bm = at & cT
	cU = bl & cT
	if !(uint32(bm) <= uint32(cU)) {
		aX = -1
		goto i
	}
	if !(uint32(cU) <= uint32(bm)) {
		aX = 1
		goto i
	}
	cV = 3
	cW = int32(uint32(at) >> (uint(cV) % 32))
	cX = (cW - int32(uint32(bl)>>(uint(cV)%32))) * (1 - bm)
	if cX != 0 {
		aX = cX
		goto i
	}
	au = cW
	goto bj
bf:
	c1 = 0 - aw
	goto bg
a6:
	c7 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[335])))
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c8 {
		J = bs
		goto ac
	}
	c9 = c8
	da = bs
	db = c7 + 1006900
	goto a7
ba:
	fK = m.Env.PyObject_GetAttr(m, h, df)
	a = m.M
	j = fK
	goto bb
bc:
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fM = m.G24
	if fL != fM {
		goto bq
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if fN&2 != 0 {
		goto br
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if dh <= 1073741823 {
		goto bs
	}
	f = j
y:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fR = m.G26
	if bw != fR {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if dk <= 1073741823 {
		goto bu
	}
	g = f
z:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[336])))
	r = m.Env.PyObject_Format(m, p, f5)
	a = m.M
	if r == 0 {
		dK = g
		goto ah
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[336])))
	s = m.Env.PyObject_Format(m, q, f7)
	a = m.M
	if s != 0 {
		goto bv
	}
	by = g
	bz = r
	goto ae
ah:
	dL = dK
	goto bd
ai:
	if 1073741823 < bv {
		f = aZ
		goto y
	}
	dj = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj != 0 {
		f = aZ
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = aZ
	goto y
aj:
	if bu == 0 {
		dK = j
		goto ah
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = bu
	bv = fQ
	goto ai
bq:
	fP = m.Env.PyNumber_Absolute(m, j)
	a = m.M
	bu = fP
	goto aj
br:
	fO = Fn11083(m, j)
	a = m.M
	bu = fO
	goto aj
bs:
	di = dh + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	aZ = j
	bv = di
	goto ai
ak:
	if 1073741823 < bx {
		g = a1
		goto z
	}
	dm = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	if dm != 0 {
		g = a1
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = a1
	goto z
bt:
	fS = m.G24
	if bw != fS {
		goto bw
	}
	fT = m.G24
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	fV = m.T0[fU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	a0 = fV
al:
	if a0 != 0 {
		goto bx
	}
	by = 0
	bz = f
	goto ae
bu:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	a1 = f
	bx = dl
	goto ak
bw:
	fW = m.G25
	if bw == fW {
		fX = m.G25
		fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
		fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		a0 = fZ
		goto al
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[337])))
	f2 = m.Env.PyObject_Format(m, f, f1)
	a = m.M
	a0 = f2
	goto al
bx:
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = a0
	bx = f3
	goto ak
bv:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[336])))
	u = m.Env.PyObject_Format(m, e, f9)
	a = m.M
	if u == 0 {
		dM = g
		dN = s
		dO = r
		goto be
	}
	ga = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[338])))
	gb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if do == 0 {
		goto by
	}
	gc = m.T0[do].(func(*base.Module, int32, int32) int32)(m, h, dn)
	a = m.M
	K = gc
bz:
	if K != 0 {
		goto bA
	}
	N = k
	X = g
	Y = s
	Z = u
	aa = 0
	ab = aY
	ac = q
	ad = e
	ae = p
	af = r
	ag = bt
	goto d
by:
	gd = m.Env.PyObject_GetAttr(m, h, dn)
	a = m.M
	K = gd
	goto bz
bA:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[339])))
	z = m.Env.PyObject_Format(m, K, gf)
	a = m.M
	if z == 0 {
		N = k
		X = g
		Y = s
		Z = u
		aa = 0
		ab = aY
		ac = q
		ad = e
		ae = p
		af = r
		ag = K
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	T = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
	dr = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	gm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	L = 7
	ds = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = 25
	V = 31
	W = 2
	dt = *(*int32)(unsafe.Add(a, uint32(r)+16))
	du = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dx = Fn11067(m, b+160, 12, gm+gn+gp+gq+gr+gs+L, ds<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(ds)>>(uint(W)%32))&L|(dr<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dr)>>(uint(W)%32))&L)|(dt<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dt)>>(uint(W)%32))&L)|(du<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(du)>>(uint(W)%32))&L)|(dv<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dv)>>(uint(W)%32))&L)|(dw<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dw)>>(uint(W)%32))&L))
	a = m.M
	if dx == 0 {
		N = k
		X = g
		Y = s
		Z = u
		aa = z
		ab = aY
		ac = q
		ad = e
		ae = p
		af = r
		ag = bt
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dG {
		goto ar
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	aJ = q
	aK = e
	aL = p
	aM = dx
	goto K
aV:
	dU = 122704
	goto aW
aF:
	d3 = 122704
	goto aG
}

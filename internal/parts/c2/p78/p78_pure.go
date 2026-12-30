//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p77"
	"unsafe"
)

func Fn551(m *base.Module, l0 int32) int32 {
	a := m.M
	var dS, k, dT, bf, dU, dV, dW, bg, bh, aj, aH, bi, bj, bk, bl, bm int32
	var bn, aI, dX, dY, dZ, d0, aJ, bo, aK, bp, d1, bq, aL, d2, br, d3 int32
	var bs, bt, bu, bv, bw, bx, by, aM, p, Q, bz, bA, aN, d4, d5, H int32
	var ak, B, d6, d7, bB, bC, d8, bD, bE, aO, R, d9, ea, aP, al, aQ int32
	var aR, am, an, aS, ao, aT, aU, eb, bF, bG, ap, ec, aq, bH, bI, ed int32
	var bJ, bK, ee, ar, bL, ef, bM, eg, bN, eh, bO, bP, bQ, aV, ei, ej int32
	var ek, bR, el, bS, S, bT, bU, bV, bW, em, en, bX, eo, ep, eq, er int32
	var aW, es, et, eu, ev, aX, ew, ex, bY, ey, ez, q, aY, eA, bZ, b0 int32
	var eB, eC, aZ, eD, eE, C, eF, t, b1, b2, as, b3, I, b4, eG, eH int32
	var eI, b5, b6, J, b7, eJ, eK, eL, b8, b9, ca, cb, a0, eM, eN, eO int32
	var u, cc, cd, at, ce, K, cf, eP, eQ, eR, cg, ch, L, ci, eS, eT int32
	var eU, cj, ck, cl, cm, eV, eW, N, a1, cn, o, co, cp, cq, c, cr int32
	var cs, ct, d, cu, au, a2, cv, eX, eY, b, cw, cx, eZ, e0, cy, cz int32
	var e1, e2, cA, cB, cC, e3, e4, cD, a3, v, a4, cE, e5, e6, e7, T int32
	var e8, e9, fa, fb, w, fc, U, fd, fe, ff, cF, fg, fh, cG, cH, cI int32
	var cJ, r, cK, cL, cM, fi, fj, fk, a5, cN, fl, fm, fn, V, fo, fp int32
	var fq, fr, x, fs, W, ft, fu, fv, cO, fw, fx, cP, cQ, cR, cS, y int32
	var cT, a6, cU, fy, fz, fA, X, fB, fC, fD, fE, z, fF, Y, fG, fH int32
	var fI, cV, fJ, fK, cW, cX, cY, cZ, s, c0, c1, c2, fL, fM, fN, a7 int32
	var c3, fO, fP, fQ, Z, fR, fS, fT, fU, A, fV, aa, fW, fX, fY, c4 int32
	var fZ, f0, c5, c6, c7, c8, f1, f2, D, c9, f3, da, db, f4, f5, f6 int32
	var dc, dd, de, df, dg, dh, di, dj, f7, f8, O, dk, dl, f9, ga, gb int32
	var dm, dn, P, do, dp, gc, gd, ge, dq, dr, av, aw, ax, ay, ds, az int32
	var aA, dt, du, dv, a8, f, g, h, e, i, j, dw, dx, aB, aC, aD int32
	var aE, aF, dy, dz, ab, ac, ad, ae, af, ag, ah, ai, dA, dB, E, F int32
	var G, dC, dD, dE, dF, dG, a9, ba, dH, dI, gf, gg, gh, bb, bc, dJ int32
	var dK, dL, dM, l, n, gi, dN, gj, gk, bd, dO, aG, gl, dP, dQ, gm int32
	var gn, gp, gq, gr, gs, dR, be int32
	_, _, _, _, _, _ = d1, fc, fs, fF, fV, f3
	dS = m.G0
	k = dS - 256
	m.G0 = k
	dT = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[0])))
	if bf == 0 {
		goto R
	}
	if bf != l0 {
		goto S
	}
	be = 0
q:
	m.G0 = k + 256
	return be
R:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bg {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg + 1
T:
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[0]))) = l0
	aj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1]))) = aj
	aH = 0
	if aj != 0 {
		goto U
	}
	l = aH
	n = 1
b:
	gi = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[0])))
	if dN == 0 {
		goto V
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	if l^1|base.B2i32(gk == 0) != 0 {
		aG = dN
		goto W
	}
	bd = m.G1
	Fn564(m, bd+5704, n, bd+1142)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	if dO == 0 {
		goto c
	}
	aG = dO
W:
	gl = m.G1
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[0]))) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
c:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[0])))
	if gs != 0 {
		goto X
	}
	dR = -1
Y:
	be = dR
	goto q
S:
	dU = m.G1
	dV = m.G6
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+116192)
	a = m.M
	be = -1
	goto q
U:
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
Z:
	bj = m.G1
	bk = m.Env.PyImport_AddModuleRef(m, bj+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2]))) = bk
	if bk == 0 {
		l = aH
		n = 1
		goto b
	}
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3]))) = bm
	if bm == 0 {
		l = aH
		n = 1
		goto b
	}
	bn = 0
	aI = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	dZ = m.Env.PyObject_SetAttrString(m, dX, aI+93996, dY)
	a = m.M
	if !(bn <= dZ) {
		l = bn
		n = 1
		goto b
	}
	d0 = m.G7
	aJ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if aJ&-65536 == 51314688 {
		goto aa
	}
	bo = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aJ)>>(uint(bo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aK + 5709
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aK + 53884
	bp = k + 48
	d1 = m.Env.PyOS_snprintf(m, bp, int32(200), aK+71310, k+bo)
	a = m.M
	bq = 1
	aL = 0
	d2 = m.Env.PyErr_WarnEx(m, aL, bp, bq)
	a = m.M
	if d2 < aL {
		l = aL
		n = bq
		goto b
	}
aa:
	br = 0
	d3 = m.G1
	bs = m.Env.PyTuple_New(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[4]))) = bs
	if bs == 0 {
		l = br
		n = 1
		goto b
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, bu+122704, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5]))) = bv
	if bv == 0 {
		l = bt
		n = 1
		goto b
	}
	bw = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+122704, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6]))) = by
	if by == 0 {
		l = bw
		n = 1
		goto b
	}
	aM = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aM, int32(923))
	a = m.M
	if p == aM {
		l = aM
		n = 1
		goto b
	}
	Q = p + 16
	bz = 0
	bA = bz
	aN = bz
ab:
	d4 = m.G1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+131264+aN))))
	H = bA
	ak = d5 | 65280
	B = aN + 1
ac:
	if ak&1 == 0 {
		goto ad
	}
	d6 = m.G1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+131264+B))))
	*(*uint8)(unsafe.Add(a, uint32(Q+H))) = uint8(d7)
	bB = 1
	am = H + bB
	an = B + bB
ae:
	if 923 <= uint32(am) {
		goto af
	}
	if ak&512 == 0 {
		bA = am
		aN = an
		goto ab
	}
	H = am
	ak = int32(uint32(ak) >> 1)
	B = an
	goto ac
af:
	if an != 599 {
		goto ag
	}
	aS = 0
	ao = aS
	aT = aS
	aU = aS
ah:
	eb = m.G1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(eb+131040+ao))))
	bG = 0
	ap = m.Env.PyUnicode_DecodeUTF8(m, Q+aT, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ap
	if ap == bG {
		aq = ap
		goto r
	}
	if uint32(aU) < 5 {
		aq = ap
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aq = ec
r:
	if aq != 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	l = 0
	n = 1
	goto b
ad:
	bC = B + 2
	d8 = m.G1
	bD = d8 + 131264 + B
	bE = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	aO = bE & 255
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bD+1))))
	if bE <= -1 {
		goto aj
	}
	aP = bC
	al = R
	aQ = aO
s:
	aR = al + 3
	if aR == 0 {
		goto ak
	}
	base.MemoryCopy(m, Q+H, Q+(H-(aQ+al))+-3, aR)
ak:
	am = aR + H
	an = aP
	goto ae
aj:
	if !(base.I32_extend8_s(R) < 0) {
		aP = bC
		al = R & 31
		aQ = R<<2&384 + aO
		goto s
	}
	d9 = m.G1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9+131264+B+2))))
	aP = B + 3
	al = ea
	aQ = R<<7&16256 + aO
	goto s
t:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = dL
	n = dM
	goto b
ag:
	gf = m.G1
	gg = m.G6
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	m.Env.PyErr_SetString(m, gh, gf+70322)
	a = m.M
	bb = 1
	bc = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dJ {
		l = bc
		n = bb
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dK
	if dK != 0 {
		l = bc
		n = bb
		goto b
	}
	dL = bc
	dM = bb
	goto t
al:
	ee = m.G1
	ar = Q + bJ
	bL = m.Env.PyBytes_FromStringAndSize(m, ar, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[7]))) = bL
	if bL == 0 {
		goto e
	}
	ef = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, ar+25, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[8]))) = bM
	if bM == 0 {
		goto e
	}
	eg = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, ar+47, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[9]))) = bN
	if bN == 0 {
		goto e
	}
	eh = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, ar+64, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[10]))) = bO
	if bO == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aV = 104
am:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei+901652+aV)))
	ek = m.Env.PyObject_Hash(m, ej)
	a = m.M
	if ek == -1 {
		goto j
	}
	bR = aV + 4
	if bR != 332 {
		aV = bR
		goto am
	}
	el = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = el
	bS = 1
	S = m.Env.PyTuple_Pack(m, bS, k)
	a = m.M
	if S == 0 {
		goto an
	}
	bT = m.G1
	bU = Fn552(m, 0, bT+737392, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[11]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		bX = bU
		goto ao
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[11])))
	bX = en
ao:
	if bX != 0 {
		goto v
	}
an:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto v
	}
	l = bS
	n = 1
	goto b
ai:
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed+901652+ao+104))) = aq
	bJ = aT + bF
	bK = aU + 1
	if bK != 53 {
		ao = ao + 4
		aT = bJ
		aU = bK
		goto ah
	}
	goto al
e:
	a9 = 1
	ba = 0
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		l = ba
		n = a9
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI == 0 {
		dL = ba
		dM = a9
		goto t
	}
	l = ba
	n = a9
	goto b
v:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep != 0 {
		goto d
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[12])))
	if er == 0 {
		goto aq
	}
	aW = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	et = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[13])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[14])))
	ev = m.Env.PyObject_SetAttr(m, es, et, eu)
	a = m.M
	if ev < 0 {
		goto d
	}
aq:
	aX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aX == 0 {
		goto d
	}
	ew = m.G1
	ex = m.Env.PyDict_GetItemString(m, aX, ew+5709)
	a = m.M
	if ex != 0 {
		goto ar
	}
	bY = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[0])))
	ez = m.Env.PyDict_SetItemString(m, aX, bY+5709, ey)
	a = m.M
	if ez < 0 {
		goto d
	}
ar:
	q = m.G1
	aY = m.G9
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))) = q + 901964
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19]))) = q + 901936
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20]))) = q + 901924
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eA
	bZ = 1
	b0 = m.Env.PyTuple_FromArray(m, k+48, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = b0
	if b0 != 0 {
		goto as
	}
	l = bZ
	n = 1
	goto b
d:
	dG = 1
	l = dG
	n = dG
	goto b
as:
	eB = Fn553(m)
	a = m.M
	if eB < 0 {
		goto d
	}
	eC = Fn554(m)
	a = m.M
	if eC < 0 {
		goto d
	}
	aZ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eE
	C = 1
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[25])))
	t = Fn555(m, eF, k+48)
	a = m.M
	if t == 0 {
		l = C
		n = 6
		goto b
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[24])))
	as = 6
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[23])))
	I = Fn556(m, t, b3)
	a = m.M
	if I == 0 {
		az = as
		aA = t
		goto f
	}
	b4 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	eI = m.Env.PyDict_SetItem(m, eH, b3, I)
	a = m.M
	if eI < b4 {
		av = I
		aw = as
		ax = b4
		ay = t
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	J = Fn556(m, t, b2)
	a = m.M
	if J == 0 {
		az = as
		aA = t
		goto f
	}
	b7 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	eL = m.Env.PyDict_SetItem(m, eK, b2, J)
	a = m.M
	if eL < b7 {
		av = J
		aw = as
		ax = b7
		ay = t
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	a0 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	u = Fn555(m, eO, k+48)
	a = m.M
	if u != 0 {
		goto at
	}
	l = C
	n = 8
	goto b
h:
	if G == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	if F == 0 {
		l = C
		n = E
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		l = C
		n = E
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		l = C
		n = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = C
	n = E
	goto b
l:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		E = af
		F = ag
		G = ah
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		E = af
		F = ag
		G = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	E = af
	F = ag
	G = ah
	goto h
i:
	if ae == 0 {
		E = ab
		F = ac
		G = ad
		goto h
	}
	af = ab
	ag = ac
	ah = ad
	ai = ae
	goto l
z:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		goto i
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ab = aC
	ac = aD
	ad = aE
	ae = aF
	goto i
a:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		ab = g
		ac = h
		ad = i
		ae = j
		goto i
	}
	aB = f
	aC = g
	aD = h
	aE = i
	aF = j
	goto z
B:
	a8 = 0
	f = a8
	g = dt
	h = du
	e = dv
	i = a8
	j = a8
	goto a
f:
	dt = az
	du = 0
	dv = aA
	goto B
g:
	ds = 0
	f = av
	g = aw
	h = ax
	e = ay
	i = ds
	j = ds
	goto a
at:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[27])))
	at = 8
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[26])))
	K = Fn556(m, u, ce)
	a = m.M
	if K == 0 {
		az = at
		aA = u
		goto f
	}
	cf = 0
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	eR = m.Env.PyDict_SetItem(m, eQ, ce, K)
	a = m.M
	if eR < cf {
		av = K
		aw = at
		ax = cf
		ay = u
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	L = Fn556(m, u, cd)
	a = m.M
	if L == 0 {
		az = at
		aA = u
		goto f
	}
	ci = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	eU = m.Env.PyDict_SetItem(m, eT, cd, L)
	a = m.M
	if eU < ci {
		av = L
		aw = at
		ax = ci
		ay = u
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[27])))
	N = Fn557(m, eW)
	a = m.M
	if N == 0 {
		l = C
		n = 11
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = N
	a1 = 0
	cn = 11
	o = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if o == a1 {
		dt = cn
		du = a1
		dv = N
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cq + 1
au:
	c = Fn558(m, o)
	a = m.M
	if c == 0 {
		cr = 0
		f = o
		g = cn
		h = a1
		e = o
		i = cr
		j = cr
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	d = Fn559(m, c)
	a = m.M
	if d == 0 {
		cu = 0
		aB = o
		aC = 11
		aD = cu
		aE = cu
		aF = c
		goto z
	}
	au = 11
	a2 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29])))
	eX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	eY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[31])))
	b = Fn560(m, d, c, cv, cv, eX, eY)
	a = m.M
	if b == 0 {
		cw = 0
		f = o
		g = au
		h = cw
		e = d
		i = cw
		j = c
		goto a
	}
	if c == o {
		goto av
	}
	cx = 0
	eZ = m.G1
	e0 = m.Env.PyDict_SetItemString(m, b, eZ+95045, o)
	a = m.M
	if e0 < cx {
		f = o
		g = au
		h = cx
		e = d
		i = b
		j = c
		goto a
	}
av:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto H
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e2 = m.G9
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[32])))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[33])))
	if e1 != e2 {
		goto aw
	}
	e3 = m.Env.PyDict_SetItem(m, b, cC, cB)
	a = m.M
	cD = e3
ax:
	a3 = 0
	if a3 <= cD {
		goto ay
	}
	f = 0
	g = 16
	h = a3
	e = d
	i = b
	j = c
	goto a
aw:
	e4 = m.Env.PyObject_SetItem(m, b, cC, cB)
	a = m.M
	cD = e4
	goto ax
ay:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = 0
		g = 18
		h = a3
		e = d
		i = b
		j = c
		goto a
	}
	a4 = 0
	cE = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[35])))
	e7 = m.Env.PyDict_SetItem(m, v, e5, e6)
	a = m.M
	if !(a4 <= e7) {
		f = v
		g = 18
		h = a4
		e = d
		i = b
		j = c
		goto a
	}
	T = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36])))
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	w = Fn561(m, T+737328, e8, e9, fa, fb)
	a = m.M
	if w == 0 {
		f = v
		g = 18
		h = a4
		e = d
		i = b
		j = c
		goto a
	}
	fc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	if U == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = m.G9
	ff = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[38])))
	if fd != fe {
		goto az
	}
	fg = m.Env.PyDict_SetItem(m, b, cF, w)
	a = m.M
	cG = fg
aA:
	cH = 0
	if cH <= cG {
		goto aB
	}
	f = cH
	g = 18
	h = w
	e = d
	i = b
	j = c
	goto a
az:
	fh = m.Env.PyObject_SetItem(m, b, cF, w)
	a = m.M
	cG = fh
	goto aA
aB:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		cK = 0
		f = cK
		g = 21
		h = cK
		e = d
		i = b
		j = c
		goto a
	}
	cL = 0
	cM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[39])))
	fj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[26])))
	fk = m.Env.PyDict_SetItem(m, r, fi, fj)
	a = m.M
	if !(cL <= fk) {
		f = cL
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	a5 = 0
	cN = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[34])))
	fm = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[40])))
	fn = m.Env.PyDict_SetItem(m, r, fl, fm)
	a = m.M
	if !(a5 <= fn) {
		f = a5
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	V = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
	fq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	fr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	x = Fn561(m, V+737344, fo, fp, fq, fr)
	a = m.M
	if x == 0 {
		f = a5
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = r
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
	if W == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = m.G9
	fv = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[43])))
	if ft != fu {
		goto aC
	}
	fw = m.Env.PyDict_SetItem(m, b, cO, x)
	a = m.M
	cP = fw
aD:
	cQ = 0
	if cQ <= cP {
		goto aE
	}
	f = x
	g = 21
	h = cQ
	e = d
	i = b
	j = c
	goto a
aC:
	fx = m.Env.PyObject_SetItem(m, b, cO, x)
	a = m.M
	cP = fx
	goto aD
aE:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		cT = 0
		f = cT
		g = 30
		h = cT
		e = d
		i = b
		j = c
		goto a
	}
	a6 = 0
	cU = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34])))
	fz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[26])))
	fA = m.Env.PyDict_SetItem(m, y, fy, fz)
	a = m.M
	if !(a6 <= fA) {
		f = y
		g = 30
		h = a6
		e = d
		i = b
		j = c
		goto a
	}
	X = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	fC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	fD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	z = Fn561(m, X+737360, fB, fC, fD, fE)
	a = m.M
	if z == 0 {
		f = y
		g = 30
		h = a6
		e = d
		i = b
		j = c
		goto a
	}
	fF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	if Y == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fH = m.G9
	fI = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[46])))
	if fG != fH {
		goto aF
	}
	fJ = m.Env.PyDict_SetItem(m, b, cV, z)
	a = m.M
	cW = fJ
aG:
	cX = 0
	if cX <= cW {
		goto aH
	}
	f = cX
	g = 30
	h = z
	e = d
	i = b
	j = c
	goto a
aF:
	fK = m.Env.PyObject_SetItem(m, b, cV, z)
	a = m.M
	cW = fK
	goto aG
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c0 = 0
		f = c0
		g = 34
		h = c0
		e = d
		i = b
		j = c
		goto a
	}
	c1 = 0
	c2 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[47])))
	fM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[40])))
	fN = m.Env.PyDict_SetItem(m, s, fL, fM)
	a = m.M
	if !(c1 <= fN) {
		f = c1
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	a7 = 0
	c3 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[34])))
	fP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[35])))
	fQ = m.Env.PyDict_SetItem(m, s, fO, fP)
	a = m.M
	if !(a7 <= fQ) {
		f = a7
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	Z = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	fS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	A = Fn561(m, Z+737376, fR, fS, fT, fU)
	a = m.M
	if A == 0 {
		f = a7
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	if aa == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G9
	fY = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[50])))
	if fW != fX {
		goto aI
	}
	fZ = m.Env.PyDict_SetItem(m, b, c4, A)
	a = m.M
	c5 = fZ
aJ:
	c6 = 0
	if c6 <= c5 {
		goto aK
	}
	f = A
	g = 34
	h = c6
	e = d
	i = b
	j = c
	goto a
aI:
	f0 = m.Env.PyObject_SetItem(m, b, c4, A)
	a = m.M
	c5 = f0
	goto aJ
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto L
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[29])))
	D = Fn562(m, d, f2, c, b)
	a = m.M
	if D == 0 {
		c9 = 0
		f = c9
		g = au
		h = c9
		e = d
		i = b
		j = c
		goto a
	}
	f3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	da = 0
	db = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[29])))
	f6 = m.Env.PyDict_SetItem(m, f4, f5, D)
	a = m.M
	if f6 < da {
		f = D
		g = au
		h = da
		e = d
		i = b
		j = c
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = f8
	O = Fn563(m, k+48, 1)
	a = m.M
	if O == 0 {
		l = 1
		n = 43
		goto b
	}
	dk = 0
	dl = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	ga = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[51])))
	gb = m.Env.PyDict_SetItem(m, f9, ga, O)
	a = m.M
	if !(dk <= gb) {
		af = 43
		ag = dk
		ah = 0
		ai = O
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dn
	if dn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto d
	}
	do = 0
	dp = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	gd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[52])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, P)
	a = m.M
	if !(do <= ge) {
		af = 1
		ag = do
		ah = 0
		ai = P
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto c
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dr
	if dr != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
V:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm != 0 {
		goto c
	}
	gn = m.G1
	gp = m.G3
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetString(m, gq, gn+5704)
	a = m.M
	goto c
X:
	dR = 0
	goto Y
}
func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dL, b, a4, ac, a5, aw, a6, ax, a7, ay, a8, dM, dN, az, a9 int32
	var aA, ba, aB, bb, ad, dO, dP, dQ, dR, dS, bc, bd, aC, aD, dT, aE int32
	var aF, A, B, dU, dV, dW, dX, be, bf, H, t, c, dY, aG, dZ, I int32
	var bg, bh, d0, d1, d2, bi, k, d3, d4, aH, aI, bj, bk, bl, bm, bn int32
	var J, C, bo, h, bp, bq, br, bs, d5, d6, d7, d8, bt, bu, bv, bw int32
	var bx, by, d9, aJ, ea, K, bz, bA, eb, ec, ed, bB, bC, bD, u, bE int32
	var ee, aK, ef, L, bF, bG, eg, eh, ei, bH, v, bI, bJ, bK, bL, bM int32
	var bN, bO, ej, aL, ek, N, bP, bQ, el, em, en, bR, eo, bS, ep, bT int32
	var eq, er, w, bU, bV, bW, bX, es, aM, et, O, bY, bZ, eu, ev, ew int32
	var b0, P, b1, b2, i, ex, ey, b3, ez, b4, eA, eB, g, aN, b5, aO int32
	var eC, eD, f, b6, aP, b7, b8, b9, eE, eF, eG, ca, cb, cc, eH, ae int32
	var aQ, cd, s, Q, ce, cf, cg, ch, ci, eI, aR, eJ, R, cj, ck, eK int32
	var eL, eM, cl, l, eN, eO, aS, aT, cm, cn, co, cp, S, cq, D, cr int32
	var cs, ct, cu, cv, cw, cx, af, cy, cz, n, eP, cA, eQ, cB, eR, eS int32
	var o, cC, cD, eT, eU, aU, aV, cE, cF, cG, cH, E, T, cI, cJ, eV int32
	var eW, ag, cK, cL, cM, cN, cO, cP, cQ, p, eX, cR, eY, cS, eZ, e0 int32
	var q, cT, cU, e1, e2, aW, aX, cV, cW, cX, cY, U, F, cZ, c0, e3 int32
	var e4, ah, c1, c2, c3, c4, c5, c6, c7, ai, aj, ak, al, aY, aZ, a0 int32
	var c8, c9, x, y, z, da, db, V, W, X, Y, dc, dd, am, de, j int32
	var e5, df, e6, dg, e7, e8, r, an, dh, e9, fa, a1, a2, di, dj, dk int32
	var dl, G, Z, dm, dn, fb, fc, ao, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, d, dx, e, ap, dy, dz, aq, dA, dB, ar, dC, dD, aa, as, fd int32
	var fe, ff, at, dE, dF, au, dG, dH, av, dI, dJ, dK, ab int32
	var fg, fh int64
	_, _ = dQ, ff
	a3 = 0
	dL = m.G0
	b = dL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	if l3 == a3 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto e
	}
	if ac == 0 {
		goto y
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 27185
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ad+122245, b)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	dK = m.G1
	Fn1707(m, dK+71087, 284, dK+3009)
	a = m.M
	ab = 0
g:
	m.G0 = b + 96
	return ab
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 27185
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, as+122245, b+32)
	a = m.M
	goto e
at:
	aa = B + 2
	goto c
au:
	aa = B + 3
	goto c
av:
	aa = l2 + aD
	goto c
h:
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[55])))
	aG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[56])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aG, dZ)
	a = m.M
	if I == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		k = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 1
	k = I
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d4 = m.G27
	if d3 == d4 {
		goto ax
	}
	bn = b + 84
	J = k
	C = 0
	bo = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	h = Fn1696(m, J, bn, bo)
	a = m.M
	if C == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if h == 0 {
		goto o
	}
	d5 = m.G22
	if h == d5 {
		goto D
	}
	d6 = m.G21
	if h == d6 {
		goto D
	}
	d7 = m.G5
	if h != d7 {
		goto az
	}
D:
	d8 = m.G22
	bv = base.B2i32(h == d8)
aA:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if bv != 0 {
		goto aB
	}
	by = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[55])))
	aJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[57])))
	ea = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aJ, ea)
	a = m.M
	if K == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		j = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bz + 1
	j = K
F:
	e5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[58])))
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if dg == 0 {
		goto aD
	}
	e7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, j, df)
	a = m.M
	r = e7
aE:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		goto aF
	}
	if 1073741823 < an {
		goto G
	}
	dh = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fa = m.G27
	if e9 == fa {
		goto aG
	}
	G = 0
	Z = r
	dm = b + 80 | 4
	dn = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc
	ao = Fn1696(m, Z, dm, dn)
	a = m.M
	if G == 0 {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if ao != 0 {
		goto aI
	}
	d = 300
a:
	dx = m.G1
	Fn1707(m, dx+71087, d, dx+3009)
	a = m.M
I:
	e = 0
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		ab = e
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		ab = e
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		ab = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ab = e
	goto g
J:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aF = l2
		goto aJ
	}
	aC = b + 64 + l2<<2
	aD = 0
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dT == 0 {
		goto av
	}
	aE = aD + 1
	if bd^aE != 3 {
		aC = aC + 4
		aD = aE
		goto aK
	}
	aF = l2 + aE
aJ:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 64 + aF<<2
	B = aF
aL:
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if dU == 0 {
		aa = B
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dV != 0 {
		goto aM
	}
	aa = B + 1
	goto c
aq:
	dR = m.G1
	dS = Fn1792(m, l3, a5, b+80, b+64, l2, ac, dR+71123)
	a = m.M
	if dS < 0 {
		goto e
	}
	goto J
y:
	if l2 != 3 {
		goto as
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto h
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dM = m.G1
	dN = Fn1792(m, l3, a5, b+80, b+64, l2, ac, dM+71123)
	a = m.M
	if dN < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto J
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto z
ar:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a6 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	goto A
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dW == 0 {
		goto at
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dX == 0 {
		goto au
	}
	be = B + 4
	if be != 3 {
		A = A + 16
		B = be
		goto aL
	}
	goto h
o:
	d = 299
	goto a
aw:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aT
	}
	d0 = m.G13
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bh, d1)
	a = m.M
	if d2 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bi = Fn1710(m, aG)
	a = m.M
	if bi == 0 {
		goto o
	}
	k = bi
	goto B
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aU:
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bn = b + 80
	J = aH
	C = aI
	bo = 3
	goto ay
i:
	de = m.G1
	Fn1707(m, de+71087, am, de+3009)
	a = m.M
	goto I
s:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		am = Y
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		am = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	am = Y
	goto i
j:
	if V == 0 {
		am = W
		goto i
	}
	X = V
	Y = W
	goto s
d:
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < da {
		V = x
		W = z
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		V = x
		W = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	V = x
	W = z
	goto j
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	if aZ == 0 {
		V = aY
		W = a0
		goto j
	}
	x = aY
	y = aZ
	z = a0
	goto d
k:
	al = ai
	aY = 0
	aZ = aj
	a0 = ak
	goto L
az:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bt <= bu {
		bv = bu
		goto aA
	}
	ai = h
	aj = bt
	ak = 299
	goto k
aB:
	bC = 303
	bD = m.Env.PyObject_Size(m, c)
	a = m.M
	if bD == -1 {
		d = bC
		goto a
	}
	u = m.Env.PyLong_FromSsize_t(m, bD)
	a = m.M
	if u == 0 {
		d = bC
		goto a
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[55])))
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[60])))
	ef = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aK, ef)
	a = m.M
	if L == 0 {
		goto aW
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		v = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
	v = L
N:
	bI = 0
	bJ = Fn1832(m, u, v)
	a = m.M
	if bI <= bJ {
		goto aX
	}
	al = u
	aY = v
	aZ = bI
	a0 = 303
	goto L
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto O
	}
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bA, ec)
	a = m.M
	if ed != 0 {
		goto aY
	}
	d = 300
	goto a
O:
	bB = Fn1710(m, aJ)
	a = m.M
	if bB != 0 {
		j = bB
		goto F
	}
	d = 300
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
P:
	ai = u
	aj = 0
	ak = 303
	goto k
aW:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aZ
	}
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bH = Fn1710(m, aK)
	a = m.M
	if bH == 0 {
		goto P
	}
	v = bH
	goto N
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if bJ == 0 {
		goto a0
	}
	bO = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[55])))
	aL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57])))
	ek = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aL, ek)
	a = m.M
	if N == 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		p = N
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bP + 1
	p = N
S:
	eX = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[58])))
	eY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cS == 0 {
		goto a2
	}
	eZ = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, p, cR)
	a = m.M
	q = eZ
a3:
	if q != 0 {
		goto a4
	}
	x = 0
	y = p
	z = 304
	goto d
a0:
	eo = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[61])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bT == 0 {
		goto a5
	}
	eq = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	w = eq
a6:
	if w != 0 {
		goto a7
	}
	d = 307
	goto a
a1:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto T
	}
	el = m.G13
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bQ, em)
	a = m.M
	if en != 0 {
		goto a8
	}
	d = 304
	goto a
T:
	bR = Fn1710(m, aL)
	a = m.M
	if bR != 0 {
		p = bR
		goto S
	}
	d = 304
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a5:
	er = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	w = er
	goto a6
a7:
	bU = m.Env.PySequence_Contains(m, w, t)
	a = m.M
	if !(0 <= bU) {
		X = w
		Y = 307
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if bU != 1 {
		goto a9
	}
	bX = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[55])))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[57])))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, es, aM, et)
	a = m.M
	if O == 0 {
		goto ba
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		n = O
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
	n = O
V:
	eP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[58])))
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cB == 0 {
		goto bb
	}
	eR = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	o = eR
bc:
	if o != 0 {
		goto bd
	}
	ai = n
	aj = 0
	ak = 308
	goto k
a9:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto be
	}
	d = 310
	goto a
ba:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto W
	}
	eu = m.G13
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bZ, ev)
	a = m.M
	if ew != 0 {
		goto bf
	}
	d = 308
	goto a
W:
	b0 = Fn1710(m, aM)
	a = m.M
	if b0 != 0 {
		n = b0
		goto V
	}
	d = 308
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = t
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b2 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = H
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i == 0 {
		X = P
		Y = 310
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = P
	ey = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[61])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b4 == 0 {
		goto bi
	}
	eA = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	g = eA
bj:
	aN = 310
	if g != 0 {
		goto bk
	}
	x = 0
	y = i
	z = aN
	goto d
bi:
	eB = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	g = eB
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b5 + 1
bl:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	f = m.Env.PyObject_VectorcallMethod(m, eD, b+80, int32(-2147483647), aO)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto t
	}
	aP = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		b8 = aP
		goto bm
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7
bm:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if f == 0 {
		x = aO
		y = i
		z = aN
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G28
	if eE != eF {
		goto X
	}
	eG = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if eG == 0 {
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if ca <= 1073741823 {
		goto bn
	}
	s = f
u:
	Q = m.Env.PyNumber_Add(m, i, s)
	a = m.M
	if Q != 0 {
		goto bo
	}
	ai = s
	aj = i
	ak = 310
	goto k
Y:
	if 1073741823 < aQ {
		s = ae
		goto u
	}
	cd = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		s = ae
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = ae
	goto u
X:
	cc = m.Env.PySequence_List(m, f)
	a = m.M
	if cc != 0 {
		goto bp
	}
	x = f
	y = i
	z = aN
	goto d
bn:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	ae = f
	aQ = cb
	goto Y
bp:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cc
	aQ = eH
	goto Y
bo:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ci = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[55])))
	aR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[63])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aR, eJ)
	a = m.M
	if R == 0 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		l = R
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	l = R
ab:
	eN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eO = m.G27
	if eN == eO {
		goto br
	}
	S = l
	cq = b + 84
	D = 0
	cr = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	cs = Fn1696(m, S, cq, cr)
	a = m.M
	if D == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if cs != 0 {
		af = cs
		goto bt
	}
ad:
	cx = m.G1
	Fn1707(m, cx+71087, 311, cx+3009)
	a = m.M
	af = 0
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		e = af
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		e = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = af
	goto b
bq:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bu
	}
	eK = m.G13
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, ck, eL)
	a = m.M
	if eM == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cl = Fn1710(m, aR)
	a = m.M
	if cl == 0 {
		goto ad
	}
	l = cl
	goto ab
br:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cm + 1
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cn + 1
bw:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	S = aS
	cq = b + 80
	D = aT
	cr = 2
	goto bs
bb:
	eS = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	o = eS
	goto bc
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = m.G27
	if eT == eU {
		goto bx
	}
	E = 0
	T = o
	cI = b + 84
	cJ = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	ag = Fn1696(m, T, cI, cJ)
	a = m.M
	if E == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if ag != 0 {
		goto bz
	}
	d = 308
	goto a
bx:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cE {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cE + 1
bA:
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cF + 1
bB:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	E = aV
	T = aU
	cI = b + 80
	cJ = 3
	goto by
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ + 1
	e = c
	goto b
a2:
	e0 = m.Env.PyObject_GetAttr(m, p, cR)
	a = m.M
	q = e0
	goto a3
a4:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e2 = m.G27
	if e1 == e2 {
		goto bC
	}
	U = q
	F = 0
	cZ = b + 84
	c0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	ah = Fn1696(m, U, cZ, c0)
	a = m.M
	if F == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	if ah != 0 {
		goto bE
	}
	d = 304
	goto a
bC:
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cV + 1
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cW + 1
bG:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	U = aW
	F = aX
	cZ = b + 80
	c0 = 2
	goto bD
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 + 1
	e = c
	goto b
aD:
	e8 = m.Env.PyObject_GetAttr(m, j, df)
	a = m.M
	r = e8
	goto aE
aF:
	if 1073741823 < an {
		goto an
	}
	dv = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	dw = m.G1
	Fn1707(m, dw+71087, 300, dw+3009)
	a = m.M
	goto I
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < di {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = di + 1
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dj + 1
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	G = a2
	Z = a1
	dm = b + 80
	dn = 4
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
	e = c
	goto b
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, eS, b, bK, be, bf, bL, bg, bM, bh, bN, bi, eT, eU, bO, eV int32
	var az, bP, bj, bQ, eW, bR, eX, bS, bk, eY, aA, eZ, e0, e1, aB, bT int32
	var bU, aC, bV, bW, aD, bX, bl, bm, bn, bY, e2, aE, bZ, bo, e3, b0 int32
	var e4, b1, e5, b2, J, e6, b3, b4, b5, e7, e8, e9, aF, b6, b7, aG int32
	var b8, b9, ca, f, K, cb, aH, t, aI, aJ, fa, fb, aK, aL, aM, aN int32
	var aO, aP, U, cc, cd, ce, cf, cg, bp, ch, ci, cj, ck, cl, u, fc int32
	var bq, z, fd, cm, br, cn, bs, co, fe, aQ, c, d, cp, ff, bt, fg int32
	var V, cq, cr, fh, fi, fj, cs, g, fk, ct, fl, cu, fm, fn, j, aR int32
	var cv, fo, fp, W, X, cw, cx, bu, bv, cy, cz, v, A, aS, aT, fq int32
	var cA, aU, cB, cC, cD, cE, cF, cG, fr, cH, fs, cI, aV, cJ, cK, cL int32
	var cM, ft, cN, fu, cO, fv, fw, cP, Y, fx, B, w, fy, cQ, fz, fA int32
	var fB, fC, fD, bw, cR, cS, bx, fE, cT, by, cU, fF, fG, bz, fH, aW int32
	var cV, aX, cW, cX, cY, aY, cZ, c0, c1, c2, c3, c4, c5, fI, bA, fJ int32
	var Z, c6, c7, aZ, c8, c9, da, db, a0, dc, dd, de, fK, fL, fM, df int32
	var C, dg, k, fN, dh, fO, di, fP, fQ, l, dj, dk, dl, dm, dn, fR int32
	var bB, fS, aa, do, dp, fT, fU, fV, dq, n, fW, dr, fX, ds, fY, fZ int32
	var D, dt, du, dv, h, dw, dx, dy, dz, dA, dB, dC, dD, f0, bC, f1 int32
	var ab, dE, dF, f2, f3, f4, dG, o, f5, dH, f6, dI, f7, f8, E, ac int32
	var ad, ae, af, dJ, dK, dL, a1, dM, dN, dO, dP, dQ, i, dR, f9, bD int32
	var ga, ag, dS, dT, gb, gc, gd, dU, p, ge, dV, gf, dW, gg, gh, q int32
	var dX, dY, gi, gj, ah, ai, dZ, d0, bE, bF, d1, d2, a2, x, F, a3 int32
	var d3, L, d4, d5, d6, d7, d8, gk, bG, gl, aj, d9, ea, gm, gn, gp int32
	var eb, r, gq, ec, gr, ed, gs, gt, s, ee, ef, gu, gv, ak, al, eg int32
	var eh, bH, bI, ei, ej, y, G, a4, a5, ek, a6, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, a7, a8, a9, ew, am, an, ao, ap, aq, ex int32
	var ey, ez, eA, eB, eC, eD, N, O, P, Q, eE, ar, as, at, au, eF int32
	var eG, av, aw, ba, eH, bJ, R, S, T, eI, eJ, H, I, eK, eL, e int32
	var bb, eM, eN, bc, eO, eP, bd, eQ, eR, ax int32
	var gw, gx int64
	_, _, _ = e1, e6, e9
	ay = 0
	eS = m.G0
	b = eS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bK = m.G1
	gw = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gx
	if l3 == ay {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto m
	}
	if be == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 53788
	e6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	b3 = J + 6388
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	if l2 < 1 {
		goto az
	}
	b4 = 3
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	if l2 < 1 {
		goto aB
	}
	b5 = J + 27185
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	e7 = m.G10
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, J+122245, b)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	ca = m.G1
	Fn2709(m, ca+53775, 1183, ca+4148)
	a = m.M
	ax = 0
f:
	m.G0 = b + 96
	return ax
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb == 0 {
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eM {
		goto p
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eN
	if eN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc == 0 {
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eO {
		goto q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eP
	if eP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
q:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		ax = e
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eQ {
		ax = e
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eR
	if eR != 0 {
		ax = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ax = e
	goto f
r:
	fN = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[68])))
	fO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if di == 0 {
		goto aD
	}
	fP = m.T0[di].(func(*base.Module, int32, int32) int32)(m, k, dh)
	a = m.M
	l = fP
aE:
	dj = 1199
	if l != 0 {
		goto aF
	}
	dk = 0
	ac = k
	ad = dk
	ae = dk
	af = dj
Q:
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dJ <= 1073741823 {
		goto aG
	}
	N = 0
	O = ad
	P = ae
	Q = af
g:
	if O == 0 {
		av = N
		aw = P
		ba = Q
		goto s
	}
	ar = N
	as = O
	at = P
	au = Q
R:
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		av = ar
		aw = at
		ba = au
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		av = ar
		aw = at
		ba = au
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	av = ar
	aw = at
	ba = au
s:
	eH = m.G1
	Fn2709(m, eH+53775, ba, eH+4148)
	a = m.M
	bJ = 0
	if aw == bJ {
		H = av
		I = bJ
		goto t
	}
	R = av
	S = bJ
	T = aw
u:
	eI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eI {
		H = R
		I = S
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eJ
	if eJ != 0 {
		H = R
		I = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = R
	I = S
t:
	if H == 0 {
		e = I
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eK {
		e = I
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eL
	if eL != 0 {
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = I
	goto a
b:
	dg = m.G1
	Fn2709(m, dg+53775, C, dg+4148)
	a = m.M
	e = 0
	goto a
S:
	if ce == 0 {
		goto d
	}
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	bq = fc
aH:
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	if z == 0 {
		goto aI
	}
	fd = m.G5
	if z != fd {
		goto aJ
	}
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cm != 0 {
		bq = cm
		goto aH
	}
	br = 0
	aQ = br
	c = br
	d = br
aK:
	cp = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[69])))
	bt = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[70])))
	fg = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ff, bt, fg)
	a = m.M
	if V == 0 {
		goto aL
	}
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		g = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cq + 1
	g = V
T:
	fk = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[71])))
	fl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cu == 0 {
		goto aM
	}
	fm = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, g, ct)
	a = m.M
	j = fm
aN:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto aO
	}
	if 1073741823 < aR {
		goto U
	}
	cv = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	fo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fp = m.G27
	if fo == fp {
		goto aP
	}
	v = 0
	A = j
	aS = ch
	aT = -2147483646
v:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	cA = 0
	aU = Fn2720(m, A, aS, aT, cA)
	a = m.M
	if v == cA {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto w
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto V
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if aU == 0 {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
W:
	fr = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < cH {
		goto aQ
	}
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(fs))) = cH + 1
aQ:
	cI = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aQ
	if aV == 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	ft = m.G5
	if d == 0 {
		e = ft
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	fu = m.G5
	if 1073741823 < cN {
		e = fu
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	fv = m.G5
	if cO != 0 {
		e = fv
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fw = m.G5
	e = fw
	goto a
aR:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cc <= cd {
		ce = cd
		cf = f
		cg = K
		bp = aH
		ch = t
		ci = aI
		cj = t
		ck = aJ
		cl = cc
		goto S
	}
	C = 1188
	goto b
h:
	ce = U
	cf = aK
	cg = aL
	bp = aM
	ch = aN
	ci = aO
	cj = aP
	ck = U
	cl = 1
	goto S
z:
	cb = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = b + 84
	aI = b + 80 | 4
	aJ = base.B2i32(f == cb)
	if f == cb {
		aK = f
		aL = K
		aM = aH
		aN = t
		aO = aI
		aP = t
		U = aJ
		goto h
	}
	fa = m.G21
	if f == fa {
		aK = f
		aL = K
		aM = aH
		aN = t
		aO = aI
		aP = t
		U = aJ
		goto h
	}
	fb = m.G5
	if f != fb {
		goto aR
	}
	aK = f
	aL = K
	aM = aH
	aN = t
	aO = aI
	aP = t
	U = aJ
	goto h
M:
	switch l2 + -1 {
	case 0:
		bl = ay
		bm = 0
		goto X
	case 1:
		bW = ay
		goto Y
	case 2:
		goto aS
	default:
		goto aw
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto e
N:
	bi = 0
	eT = m.G1
	eU = Fn2835(m, l3, l1+l2<<2, b+80, bi, b+64, l2, be, eT+53788, bi)
	a = m.M
	if eU < bi {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bO != 0 {
		bj = bO
		goto aT
	}
	eV = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[72])))
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = az
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ != 0 {
		bk = bQ
		goto aV
	}
	eW = m.G22
	bR = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < bR {
		goto aW
	}
	eX = m.G22
	*(*int32)(unsafe.Add(a, uint32(eX))) = bR + 1
aW:
	bS = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bk = bS
aV:
	if l2 != 0 {
		f = bk
		K = bj
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eY != 0 {
		f = bk
		K = bj
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 53788
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 122704
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, aA+122245, b+32)
	a = m.M
	goto m
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bN + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	goto N
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bM + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	goto O
av:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bL {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bL + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	goto P
X:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bY {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bY + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	if bm != 0 {
		bo = bm
		goto a1
	}
	e2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[72])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bZ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bZ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	bo = aE
a1:
	if bl != 0 {
		f = bl
		K = bo
		goto z
	}
	e3 = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < b0 {
		goto a3
	}
	e4 = m.G22
	*(*int32)(unsafe.Add(a, uint32(e4))) = b0 + 1
a3:
	b1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b2 = b + 84
	aK = b1
	aL = bo
	aM = e5
	aN = b2
	aO = b + 80 | 4
	aP = b2
	U = 1
	goto h
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	bl = bW
	bm = aD
	goto X
aS:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bV {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bV + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	bW = aC
	goto Y
ax:
	b3 = J + 6849
	goto ay
az:
	b4 = 1
	goto aA
aB:
	b5 = J + 122704
	goto aC
a6:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto Z
	}
	fK = m.G13
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, de, fL)
	a = m.M
	if fM != 0 {
		goto a7
	}
	C = 1199
	goto b
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ
	if aZ == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	if c == 0 {
		goto B
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto B
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	a0 = 1193
	if d == 0 {
		C = a0
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		C = a0
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		C = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = a0
	goto b
d:
	c5 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[69])))
	bA = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[70])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fI, bA, fJ)
	a = m.M
	if Z == 0 {
		goto a6
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c6 {
		k = Z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c6 + 1
	k = Z
	goto r
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cn + 1
a8:
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < co {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = co + 1
a9:
	fe = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	aQ = z
	c = bs
	d = fe
	goto aK
c:
	Y = *(*int32)(unsafe.Add(a, uint32(u)+88))
	fx = m.G51
	if Y == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	w = *(*int32)(unsafe.Add(a, uint32(fx)))
	if B != w {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	aX = Y
bb:
	cW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	cY = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aQ
	if aY == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
aL:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bc
	}
	fh = m.G13
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, cr, fi)
	a = m.M
	if fj == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cs = Fn2728(m, bt)
	a = m.M
	if cs == 0 {
		goto c
	}
	g = cs
	goto T
aM:
	fn = m.Env.PyObject_GetAttr(m, g, ct)
	a = m.M
	j = fn
	goto aN
aO:
	if 1073741823 < aR {
		goto c
	}
	cP = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
aP:
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cx + 1
be:
	bu = 3
	bv = b + 80
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		v = X
		A = W
		aS = bv
		aT = bu
		goto v
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		v = X
		A = W
		aS = bv
		aT = bu
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = X
	A = W
	aS = bv
	aT = bu
	goto v
ba:
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fy)+84))
	if cQ&67108864 == 0 {
		goto bf
	}
	fz = Fn2726(m, B, w)
	a = m.M
	bz = fz
aa:
	if bz == 0 {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(u)+88))
	aW = fH
ab:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = cV
	if aW == cV {
		goto C
	}
	aX = aW
	goto bb
bf:
	fA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+84))
	if -1 < fB {
		goto j
	}
	if -1 < cQ {
		goto j
	}
	fC = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if fC&1073741824 == 0 {
		goto j
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if fD&64 == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bw == 0 {
		goto bg
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if cR < 1 {
		goto i
	}
	cS = cR
	bx = bw + 16
bh:
	fE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fE == w {
		aW = Y
		goto ab
	}
	cT = cS + -1
	if cT == 0 {
		goto i
	}
	cS = cT
	bx = bx + 4
	goto bh
j:
	fG = m.Env.PyErr_GivenExceptionMatches(m, B, w)
	a = m.M
	bz = fG
	goto aa
bg:
	by = B
bi:
	if by == 0 {
		goto bj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if cU != w {
		by = cU
		goto bi
	}
	aW = Y
	goto ab
bj:
	fF = m.G15
	bz = base.B2i32(w == fF)
	goto aa
Z:
	df = Fn2728(m, bA)
	a = m.M
	if df != 0 {
		k = df
		goto r
	}
	C = 1199
	goto b
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aD:
	fQ = m.Env.PyObject_GetAttr(m, k, dh)
	a = m.M
	l = fQ
	goto aE
ac:
	eE = 0
	ar = eE
	as = l
	at = eE
	au = 1199
	goto R
ad:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	N = ez
	O = eB
	P = eC
	Q = eD
	goto g
F:
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		N = am
		O = ao
		P = ap
		Q = aq
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		N = am
		O = ao
		P = ap
		Q = aq
		goto g
	}
	ez = am
	eA = an
	eB = ao
	eC = ap
	eD = aq
	goto ad
k:
	ew = m.G1
	Fn2709(m, ew+53775, a8, ew+4148)
	a = m.M
	R = a7
	S = 0
	T = a9
	goto u
ae:
	a7 = 0
	a8 = 1201
	a9 = h
	goto k
G:
	a7 = 0
	a8 = 1202
	a9 = i
	goto k
H:
	a7 = L
	a8 = 1203
	a9 = i
	goto k
aG:
	eu = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	ev = 0
	if eu != 0 {
		N = ev
		O = ad
		P = ae
		Q = af
		goto g
	}
	ez = ev
	eA = ac
	eB = ad
	eC = ae
	eD = af
	goto ad
l:
	dR = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[69])))
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[70])))
	ga = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bD, ga)
	a = m.M
	if ag == 0 {
		goto bk
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		p = ag
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dS + 1
	p = ag
af:
	ge = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[73])))
	gf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dW == 0 {
		goto bl
	}
	gg = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, p, dV)
	a = m.M
	q = gg
bm:
	if q != 0 {
		goto bn
	}
	ar = 0
	as = p
	at = i
	au = 1202
	goto R
bo:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto ag
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	a1 = Fn2998(m, h, E, 1)
	a = m.M
	if a1 != 0 {
		goto bp
	}
	dM = 0
	am = dM
	an = E
	ao = dM
	ap = h
	aq = 1201
	goto F
aF:
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	dn = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[69])))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[70])))
	fS = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bB, fS)
	a = m.M
	if aa == 0 {
		goto bq
	}
	do = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < do {
		n = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = do + 1
	n = aa
ai:
	fW = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[74])))
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if ds == 0 {
		goto br
	}
	fY = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, dr)
	a = m.M
	D = fY
bs:
	if D != 0 {
		goto bt
	}
	ac = n
	ad = l
	ae = 0
	af = dj
	goto Q
bq:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bu
	}
	fT = m.G13
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, dp, fU)
	a = m.M
	if fV == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dq = Fn2728(m, bB)
	a = m.M
	if dq == 0 {
		goto ac
	}
	n = dq
	goto ai
br:
	fZ = m.Env.PyObject_GetAttr(m, n, dr)
	a = m.M
	D = fZ
	goto bs
bt:
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	dv = 0
	h = Fn2998(m, l, D, dv)
	a = m.M
	if h == 0 {
		am = dv
		an = D
		ao = l
		ap = 0
		aq = 1199
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto al
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dz
	if dz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	if cl != 0 {
		dC = ck
		goto am
	}
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, cf)
	a = m.M
	if dA <= dB {
		dC = dB
		goto am
	}
	a7 = dA
	a8 = 1200
	a9 = h
	goto k
am:
	if dC != 0 {
		i = h
		goto l
	}
	dD = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[69])))
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[70])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bC, f1)
	a = m.M
	if ab == 0 {
		goto bv
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		o = ab
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE + 1
	o = ab
an:
	f5 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[75])))
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dI == 0 {
		goto bw
	}
	f7 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, o, dH)
	a = m.M
	E = f7
bx:
	if E != 0 {
		goto bo
	}
	ac = o
	ad = 0
	ae = h
	af = 1201
	goto Q
bv:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto by
	}
	f2 = m.G13
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dF, f3)
	a = m.M
	if f4 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dG = Fn2728(m, bC)
	a = m.M
	if dG == 0 {
		goto ae
	}
	o = dG
	goto an
bw:
	f8 = m.Env.PyObject_GetAttr(m, o, dH)
	a = m.M
	E = f8
	goto bx
bp:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		i = a1
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	if dQ != 0 {
		i = a1
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = a1
	goto l
bk:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bz
	}
	gb = m.G13
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, dT, gc)
	a = m.M
	if gd == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dU = Fn2728(m, bD)
	a = m.M
	if dU == 0 {
		goto G
	}
	p = dU
	goto af
bl:
	gh = m.Env.PyObject_GetAttr(m, p, dV)
	a = m.M
	q = gh
	goto bm
bn:
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dX {
		goto ap
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dY
	if dY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	gi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gj = m.G27
	if gi == gj {
		goto bA
	}
	a2 = -2147483645
	x = 0
	F = q
	a3 = ci
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	d3 = 0
	L = Fn2720(m, F, a3, a2, d3)
	a = m.M
	if x == d3 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto aq
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	if L == 0 {
		goto G
	}
	d8 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[69])))
	bG = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[70])))
	gl = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bG, gl)
	a = m.M
	if aj == 0 {
		goto bB
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d9 {
		r = aj
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d9 + 1
	r = aj
ar:
	gq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[76])))
	gr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if ed == 0 {
		goto bC
	}
	gs = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, r, ec)
	a = m.M
	s = gs
bD:
	if s != 0 {
		goto bE
	}
	am = L
	an = r
	ao = 0
	ap = i
	aq = 1203
	goto F
bA:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ + 1
bF:
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0 + 1
bG:
	bE = 4
	bF = b + 80
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		a2 = bE
		x = ai
		F = ah
		a3 = bF
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		a2 = bE
		x = ai
		F = ah
		a3 = bF
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	a2 = bE
	x = ai
	F = ah
	a3 = bF
	goto I
bB:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto bH
	}
	gm = m.G13
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, ea, gn)
	a = m.M
	if gp == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	eb = Fn2728(m, bG)
	a = m.M
	if eb == 0 {
		goto H
	}
	r = eb
	goto ar
bC:
	gt = m.Env.PyObject_GetAttr(m, r, ec)
	a = m.M
	s = gt
	goto bD
bE:
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	gu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gv = m.G27
	if gu == gv {
		goto bI
	}
	y = 0
	G = s
	a4 = -2147483647
	a5 = cj
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	ek = 0
	a6 = Fn2720(m, G, a5, a4, ek)
	a = m.M
	if y == ek {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < el {
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = em
	if em != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto at
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if a6 == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
au:
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if es <= 1073741823 {
		goto bJ
	}
	R = L
	S = er
	T = i
	goto u
bI:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eg {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eg + 1
bK:
	eh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eh {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eh + 1
bL:
	bH = 2
	bI = b + 80
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		y = al
		G = ak
		a4 = bH
		a5 = bI
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	if ej != 0 {
		y = al
		G = ak
		a4 = bH
		a5 = bI
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	y = al
	G = ak
	a4 = bH
	a5 = bI
	goto K
bJ:
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	R = L
	S = et
	T = i
	goto u
}
func Fn3173(m *base.Module) int32 {
	a := m.M
	var bb, b, ae, c, N, bc, bd, be, bf, bg, af, d, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ag, j, bw, bx, by int32
	var bz, bA, bB, bC, ah, v, bD, bE, bF, bG, bH, bI, ai, w, bJ, bK int32
	var bL, bM, bN, bO, aj, x, bP, bQ, bR, bS, bT, bU, ak, y, bV, bW int32
	var bX, bY, bZ, b0, al, z, b1, b2, b3, b4, b5, b6, am, A, b7, b8 int32
	var b9, ca, cb, cc, an, O, cd, ce, cf, cg, ch, ao, P, ci, cj, ck int32
	var cl, cm, ap, B, cn, aq, co, cp, cq, cr, ar, C, cs, ct, cu, cv int32
	var cw, cx, as, Q, cy, cz, cA, cB, cC, at, D, cD, cE, cF, cG, cH int32
	var cI, au, R, cJ, cK, cL, cM, cN, av, S, cO, cP, cQ, cR, cS, aw int32
	var T, cT, cU, cV, cW, cX, ax, U, cY, cZ, c0, c1, c2, ay, k, c3 int32
	var c4, c5, c6, az, c7, c8, c9, aA, V, da, db, dc, dd, de, aB, l int32
	var df, dg, dh, di, dj, dk, dl, dm, aC, r, dn, do, dp, dq, dr, ds int32
	var dt, aD, s, du, dv, dw, dx, dy, dz, dA, aE, E, dB, dC, aF, dD int32
	var dE, dF, aG, F, dG, dH, dI, dJ, dK, dL, aH, G, dM, dN, dO, dP int32
	var dQ, dR, aI, H, dS, dT, dU, dV, dW, dX, aJ, I, dY, dZ, aK, d0 int32
	var d1, d2, aL, n, d3, d4, d5, d6, aM, d7, d8, d9, aN, o, ea, eb int32
	var ec, ed, ee, ef, eg, aO, J, eh, ei, ej, ek, el, em, aP, h, en int32
	var eo, ep, eq, er, es, et, eu, ev, aQ, W, ew, ex, ey, ez, eA, aR int32
	var X, eB, eC, eD, eE, eF, aS, K, eG, eH, eI, eJ, eK, eL, aT, i int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, aU, Y, eV, eW, eX, eY, eZ int32
	var aV, f, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, aW, Z int32
	var fc, fd, fe, ff, fg, aX, t, fh, fi, fj, fk, fl, fm, fn, aY, p int32
	var fo, fp, fq, fr, fs, ft, fu, fv, aZ, u, fw, fx, fy, fz, fA, fB int32
	var fC, a0, aa, fD, fE, fF, fG, fH, a1, L, fI, fJ, fK, fL, fM, fN int32
	var a2, q, fO, fP, fQ, fR, fS, fT, fU, fV, a3, g, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, a4, e, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, a5, a6, a7, ac, a8, ad, a9, ba, ab int32
	var gk, gl int64
	bb = m.G0
	b = bb - 240
	m.G0 = b
	ae = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ab = ae
		goto b
	}
	N = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	bg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	af = Fn3187(m, b+188, b+192, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[82]))) = af
	if af == 0 {
		goto a
	}
	d = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	ag = Fn3187(m, b+184, b+192, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))) = ag
	if ag == 0 {
		goto a
	}
	j = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = by
	gk = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gk
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	ah = Fn3187(m, b+180, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	ai = Fn3187(m, b+176, b+192, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	aj = Fn3187(m, b+172, b+192, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110]))) = aj
	if aj == 0 {
		goto a
	}
	x = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[112])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	ak = Fn3187(m, b+168, b+192, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	al = Fn3187(m, b+164, b+192, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	am = Fn3187(m, b+160, b+192, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	an = Fn3187(m, b+156, b+192, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124]))) = an
	if an == 0 {
		goto a
	}
	O = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[126])))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[127])))
	ao = Fn3187(m, b+152, b+192, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128]))) = ao
	if ao == 0 {
		goto a
	}
	P = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[130])))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[131])))
	ap = Fn3187(m, b+148, b+192, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[132]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aq
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	ar = Fn3187(m, b+144, b+192, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	as = Fn3187(m, b+140, b+192, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141]))) = as
	if as == 0 {
		goto a
	}
	Q = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[79])))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	at = Fn3187(m, b+136, b+192, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145]))) = at
	if at == 0 {
		goto a
	}
	D = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	au = Fn3187(m, b+132, b+192, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	cN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[152])))
	av = Fn3187(m, b+128, b+192, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[153]))) = av
	if av == 0 {
		goto a
	}
	S = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[79])))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[155])))
	cS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[156])))
	aw = Fn3187(m, b+124, b+192, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[157]))) = aw
	if aw == 0 {
		goto a
	}
	T = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	cW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	ax = Fn3187(m, b+120, b+192, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[160]))) = ax
	if ax == 0 {
		goto a
	}
	U = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[162])))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[163])))
	ay = Fn3187(m, b+116, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[164]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = az
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	aA = Fn3187(m, b+112, b+192, c8, az, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169]))) = aA
	if aA == 0 {
		goto a
	}
	V = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = da
	db = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	dd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[165])))
	de = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[171])))
	aB = Fn3187(m, b+108, b+192, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[172]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	aC = Fn3187(m, b+104, b+192, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	aD = Fn3187(m, b+100, b+192, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	aE = Fn3187(m, b+96, b+192, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	aG = Fn3187(m, b+92, b+192, dE, aF, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188]))) = aG
	if aG == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[79])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	aH = Fn3187(m, b+88, b+192, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192]))) = aH
	if aH == 0 {
		goto a
	}
	G = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[79])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[195])))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[196])))
	aI = Fn3187(m, b+84, b+192, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[197]))) = aI
	if aI == 0 {
		goto a
	}
	H = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	aJ = Fn3187(m, b+80, b+192, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[201]))) = aJ
	if aJ == 0 {
		goto a
	}
	I = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dZ
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	aL = Fn3187(m, b+76, b+192, d1, aK, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204]))) = aL
	if aL == 0 {
		goto a
	}
	n = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d6
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aM
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	aN = Fn3187(m, b+72, b+192, d8, aM, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))) = aN
	if aN == 0 {
		goto a
	}
	o = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	gl = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gl
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	aO = Fn3187(m, b+68, b+192, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[79])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[216])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	aP = Fn3187(m, b+64, b+192, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[218]))) = aP
	if aP == 0 {
		goto a
	}
	h = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = er
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	aQ = Fn3187(m, b+60, b+192, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[79])))
	ez = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[229])))
	aR = Fn3187(m, b+56, b+192, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[230]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79])))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[232])))
	eF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	aS = Fn3187(m, b+52, b+192, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[233]))) = aS
	if aS == 0 {
		goto a
	}
	K = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[237])))
	aT = Fn3187(m, b+48, b+192, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238]))) = aT
	if aT == 0 {
		goto a
	}
	i = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	aU = Fn3187(m, b+44, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[247])))
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[229])))
	aV = Fn3187(m, b+40, b+192, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[248]))) = aV
	if aV == 0 {
		goto a
	}
	f = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	aW = Fn3187(m, b+36, b+192, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79])))
	ff = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[256])))
	fg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[257])))
	aX = Fn3187(m, b+32, b+192, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[258]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	aY = Fn3187(m, b+28, b+192, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[264]))) = aY
	if aY == 0 {
		goto a
	}
	p = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	fv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	aZ = Fn3187(m, b+24, b+192, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269]))) = aZ
	if aZ == 0 {
		goto a
	}
	u = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	fB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	fC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[273])))
	a0 = Fn3187(m, b+20, b+192, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[274]))) = a0
	if a0 == 0 {
		goto a
	}
	aa = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[79])))
	fG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	fH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[257])))
	a1 = Fn3187(m, b+16, b+192, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[277]))) = a1
	if a1 == 0 {
		goto a
	}
	L = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[79])))
	fM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[280])))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	a2 = Fn3187(m, b+12, b+192, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[281]))) = a2
	if a2 == 0 {
		goto a
	}
	q = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	fU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	fV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[286])))
	a3 = Fn3187(m, b+8, b+192, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	a4 = Fn3187(m, b+4, b+192, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291]))) = a4
	if a4 == 0 {
		goto a
	}
	e = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	gj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	a5 = Fn3187(m, b, b+192, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		ab = 0
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	ac = 0
	if a7 == ac {
		ba = ac
		goto c
	}
	ab = ac
b:
	m.G0 = b + 240
	return ab
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = ba
	goto b
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		ab = ae
		goto b
	}
	ad = -1
	a9 = a8 + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		ab = ad
		goto b
	}
	ba = ad
	goto c
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eo, b, bj, ep, aR, aS, bk, aT, bl, eq, er, bm, es, bn, et, bo int32
	var aU, eu, av, ev, ew, ex, aw, bp, bq, ax, br, aV, aW, bs, ey, bt int32
	var ez, bu, u, eA, bv, h, eB, bw, eC, J, eD, bx, by, bz, eE, eF int32
	var eG, ay, bA, bB, bC, eH, o, eI, eJ, eK, eL, bD, bE, bF, bG, bH int32
	var aX, eM, bI, eN, bJ, eO, eP, c, bK, aY, eQ, eR, f, bL, bM, eS int32
	var bN, eT, bO, eU, eV, e, az, aZ, bP, bQ, bR, bS, bT, aa, eW, bU int32
	var eX, eY, eZ, e0, bV, bW, e1, ab, a0, bX, a1, bY, bZ, b0, b1, ac int32
	var b2, a2, a3, a4, e2, e3, a5, b3, e4, e5, e6, e7, e8, b4, e9, fa int32
	var b5, fb, fc, fd, fe, ff, b6, fg, fh, fi, fj, r, fk, fl, fm, fn int32
	var fo, aA, b7, b8, K, b9, fp, fq, ad, ca, aB, n, cb, cc, cd, ce int32
	var fr, fs, ft, fu, cf, cg, ch, ci, cj, ck, fv, fw, g, cl, cm, cn int32
	var fx, co, fy, cp, fz, fA, d, cq, cr, z, fB, cs, fC, ct, fD, fE int32
	var A, cu, cv, cw, cx, cy, cz, cA, fF, a6, fG, ae, cB, cC, fH, fI int32
	var fJ, cD, p, cE, fK, a7, fL, af, cF, cG, fM, fN, fO, cH, q, cI int32
	var aC, cJ, ag, fP, fQ, a8, a9, cK, cL, cM, cN, cO, ah, L, cP, fR int32
	var fS, N, cQ, cR, cS, cT, cU, cV, cW, cX, ai, cY, cZ, c0, c1, fT int32
	var fU, aj, ak, c2, c3, ba, bb, c4, c5, B, v, aD, aE, aF, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, fV, fW, al, am, df, dg, bc, bd, dh int32
	var di, C, w, aG, aH, aI, dj, dk, dl, dm, dn, do, dp, fX, be, fY int32
	var an, dq, dr, fZ, f0, f1, ds, s, f2, dt, f3, du, f4, f5, t, bf int32
	var dv, dw, f6, f7, bg, bh, dx, dy, dz, dA, dB, ao, O, dC, dD, D int32
	var dE, dF, dG, dH, f8, dI, f9, dJ, ga, gb, dK, dL, dM, dN, P, Q int32
	var R, dO, dP, dQ, dR, bi, S, T, U, V, ap, aq, ar, as, aJ, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, E, x, F, G, H, I, d0, d1, aK int32
	var aL, aM, aN, aO, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, i int32
	var j, k, l, ed, W, X, y, Y, Z, ee, ef, eg, eh, ei, ej, aP int32
	var ek, el, aQ, em, en, at, au int32
	var gc int64
	var gd, ge float64
	_, _, _ = ex, eD, eG
	eo = m.G0
	b = eo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bj = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	gc = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gc
	if l3 == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto m
	}
	if aR == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 62646
	eD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto au
	}
	bx = J + 6388
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 1 {
		goto aw
	}
	by = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	if l2 < 1 {
		goto ay
	}
	bz = J + 27185
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, J+122245, b)
	a = m.M
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	bC = m.G1
	Fn3370(m, bC+62631, 214, bC+3301)
	a = m.M
	at = b
	au = 0
h:
	m.G0 = at + 80
	return au
E:
	if o != 0 {
		goto aA
	}
	ea = 0
	eb = 215
aB:
	ec = 0
	i = ea
	j = ec
	k = ec
	l = eb
a:
	ed = m.G1
	Fn3370(m, ed+62631, l, ed+3301)
	a = m.M
	W = i
	X = j
	y = b
	Y = k
	Z = 0
F:
	if X == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	if Y == 0 {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if aP == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if aQ == 0 {
		at = y
		au = Z
		goto h
	}
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		at = y
		au = Z
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		at = y
		au = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	at = y
	au = Z
	goto h
aC:
	eH = m.Env.PyObject_GetAttr(m, h, bv)
	a = m.M
	o = eH
	goto E
i:
	eA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[305])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if bw == 0 {
		goto aC
	}
	eC = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, h, bv)
	a = m.M
	o = eC
	goto E
B:
	switch l2 + -1 {
	case 0:
		aV = 0
		goto G
	case 1:
		goto aD
	default:
		goto at
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
C:
	eq = m.G1
	er = Fn3462(m, l3, l1+l2<<2, b+64, b+56, l2, aR, eq+62646)
	a = m.M
	if er < 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		aU = bm
		goto aE
	}
	es = m.G21
	bn = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < bn {
		goto aF
	}
	et = m.G21
	*(*int32)(unsafe.Add(a, uint32(et))) = bn + 1
aF:
	bo = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	aU = bo
aE:
	if l2 != 0 {
		u = aU
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eu != 0 {
		u = aU
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 62646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 122704
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, av+122245, b+32)
	a = m.M
	goto m
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bl {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bl + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	goto C
as:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bk + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto D
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	if aV != 0 {
		u = aV
		goto i
	}
	ey = m.G21
	bt = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bt {
		goto aJ
	}
	ez = m.G21
	*(*int32)(unsafe.Add(a, uint32(ez))) = bt + 1
aJ:
	bu = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	u = bu
	goto i
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = br + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	aV = ax
	goto G
au:
	bx = J + 6849
	goto av
aw:
	by = 1
	goto ax
ay:
	bz = J + 122704
	goto az
aA:
	eI = m.G22
	if o == eI {
		goto H
	}
	eJ = m.G21
	if o == eJ {
		goto H
	}
	eK = m.G5
	if o != eK {
		goto aL
	}
H:
	eL = m.G22
	bF = base.B2i32(o == eL)
aM:
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if bF != 0 {
		goto aN
	}
	aX = 0
	P = aX
	Q = aX
	R = aX
j:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		W = P
		X = Q
		y = b
		Y = R
		Z = dO
		goto F
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	W = P
	X = Q
	y = b
	Y = R
	Z = dQ
	goto F
J:
	i = d9
	j = c
	k = 0
	l = 217
	goto a
K:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	i = d4
	j = d5
	k = d6
	l = d8
	goto a
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d2 {
		i = aK
		j = aL
		k = aM
		l = aO
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3
	if d3 != 0 {
		i = aK
		j = aL
		k = aM
		l = aO
		goto a
	}
	d4 = aK
	d5 = aL
	d6 = aM
	d7 = aN
	d8 = aO
	goto K
c:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if H == 0 {
		i = E
		j = F
		k = G
		l = I
		goto a
	}
	aK = E
	aL = F
	aM = G
	aN = H
	aO = I
	goto L
N:
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	if ar == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if ap == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	if aq == 0 {
		i = d
		j = c
		k = g
		l = as
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		i = d
		j = c
		k = g
		l = as
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		i = d
		j = c
		k = g
		l = as
		goto a
	}
	d4 = d
	d5 = c
	d6 = g
	d7 = aq
	d8 = as
	goto K
d:
	ap = S
	aq = T
	ar = U
	as = V
	aJ = d
	goto N
P:
	bi = 0
	S = bi
	T = bi
	U = bi
	V = 225
	goto d
Q:
	dR = 0
	S = dR
	T = dR
	U = p
	V = 225
	goto d
aO:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eW = m.G25
	if aa != eW {
		goto aP
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eX = m.G25
	if bU != eX {
		goto aQ
	}
	gd = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ge = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(gd, ge) == 0 {
		goto aR
	}
	n = 1
b:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if n != 0 {
		goto T
	}
	fr = m.G22
	if u == fr {
		goto U
	}
	fs = m.G21
	if u == fs {
		goto U
	}
	ft = m.G5
	if u != ft {
		goto aS
	}
U:
	fu = m.G22
	ch = base.B2i32(u == fu)
aT:
	if ch != 0 {
		goto T
	}
	ci = 0
	P = ci
	Q = c
	R = ci
	goto j
V:
	bT = 0
	E = bT
	x = bP
	F = bQ
	G = bR
	H = bT
	I = bS
	goto c
aL:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aM
	}
	bP = o
	bQ = bD
	bR = 0
	bS = 215
	goto V
aN:
	eM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[305])))
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bJ == 0 {
		goto aU
	}
	eO = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, h, bI)
	a = m.M
	c = eO
aV:
	if c != 0 {
		goto aW
	}
	ea = 0
	eb = 216
	goto aB
aU:
	eP = m.Env.PyObject_GetAttr(m, h, bI)
	a = m.M
	c = eP
	goto aV
aW:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aX:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, eR, b+64, int32(-2147483647), aY)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if f == 0 {
		d9 = aY
		goto J
	}
	eS = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[307])))
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bO == 0 {
		goto aY
	}
	eU = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, h, bN)
	a = m.M
	e = eU
aZ:
	az = 217
	aZ = 0
	if e != 0 {
		goto aO
	}
	bP = f
	bQ = c
	bR = aZ
	bS = az
	goto V
aY:
	eV = m.Env.PyObject_GetAttr(m, h, bN)
	a = m.M
	e = eV
	goto aZ
k:
	n = int32(uint32(aB^-1) >> 31)
	goto b
u:
	if ad != 0 {
		goto a0
	}
	n = 1
	goto b
aR:
	n = 0
	goto b
a1:
	fp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = fp - fq
	goto u
X:
	n = int32(uint32(b4^-1) >> 31)
	goto b
f:
	b9 = 0
	if b9 <= K {
		n = K
		goto b
	}
	E = b9
	x = f
	F = c
	G = 0
	H = e
	I = az
	goto c
e:
	r = m.Env.PyObject_RichCompare(m, f, e, int32(5))
	a = m.M
	if r != 0 {
		goto a2
	}
	E = 0
	x = f
	F = c
	G = aZ
	H = e
	I = az
	goto c
aP:
	e0 = m.G24
	if aa != e0 {
		goto a3
	}
	bV = 1
	if f == e {
		n = bV
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e1 = m.G24
	if bW != e1 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != a0 {
		goto a5
	}
	ac = int32(uint32(ab) >> 3)
a6:
	if ac == 0 {
		n = bV
		goto b
	}
	if ac == 1 {
		goto a1
	}
	b2 = ac<<2 + 8
	a2 = ac
	a3 = f + b2
	a4 = e + b2
a7:
	e2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = e2 - e3
	if uint32(a2) < 2 {
		ad = a5
		goto u
	}
	b3 = -4
	if a5 == 0 {
		a2 = a2 + -1
		a3 = a3 + b3
		a4 = a4 + b3
		goto a7
	}
	ad = a5
	goto u
aQ:
	eY = m.G24
	if bU != eY {
		goto e
	}
	eZ = Fn3474(m, f, e)
	a = m.M
	K = eZ
	goto f
a3:
	e6 = m.G26
	if aa != e6 {
		goto a8
	}
	if f != e {
		goto a9
	}
	n = 1
	goto b
a4:
	e4 = m.G25
	if bW != e4 {
		goto e
	}
	e5 = Fn3475(m, f, e)
	a = m.M
	K = e5
	goto f
a5:
	bX = 3
	a1 = ab & bX
	bY = a0 & bX
	if !(uint32(a1) <= uint32(bY)) {
		aB = -1
		goto k
	}
	if !(uint32(bY) <= uint32(a1)) {
		aB = 1
		goto k
	}
	bZ = 3
	b0 = int32(uint32(ab) >> (uint(bZ) % 32))
	b1 = (b0 - int32(uint32(a0)>>(uint(bZ)%32))) * (1 - a1)
	if b1 != 0 {
		aB = b1
		goto k
	}
	ac = b0
	goto a6
a8:
	fa = m.G30
	if aa != fa {
		goto ba
	}
	if f != e {
		goto bb
	}
	n = 1
	goto b
a9:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = m.G26
	if e7 != e8 {
		goto e
	}
	b4 = m.Env.PyUnicode_Compare(m, f, e)
	a = m.M
	if b4 != -1 {
		goto X
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto X
	}
	E = 0
	x = f
	F = c
	G = aZ
	H = e
	I = az
	goto c
ba:
	ff = m.G31
	if aa != ff {
		goto e
	}
	if f != e {
		goto bc
	}
	n = 1
	goto b
bb:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = m.G30
	if b5 == fb {
		fc = Fn3476(m, f, e)
		a = m.M
		n = fc
		goto b
	}
	fd = m.G31
	if b5 != fd {
		goto e
	}
	fe = Fn3477(m, f, e)
	a = m.M
	n = fe
	goto b
bc:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = m.G31
	if b6 == fg {
		fh = Fn3478(m, f, e)
		a = m.M
		n = fh
		goto b
	}
	fi = m.G30
	if b6 != fi {
		goto e
	}
	fj = Fn3479(m, f, e)
	a = m.M
	n = fj
	goto b
a2:
	fk = m.G22
	if r == fk {
		goto Y
	}
	fl = m.G21
	if r == fl {
		goto Y
	}
	fm = m.G5
	if r != fm {
		goto bd
	}
Y:
	fn = m.G22
	aA = base.B2i32(r == fn)
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		K = aA
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		K = aA
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	K = aA
	goto f
bd:
	fo = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aA = fo
	goto be
a0:
	if ab&2 != 0 {
		goto bf
	}
	ca = ad
bg:
	aB = ca
	goto k
bf:
	ca = 0 - ad
	goto bg
T:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
bh:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483647), ck)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if g != 0 {
		goto bi
	}
	cn = 0
	i = cn
	j = c
	k = cn
	l = 218
	goto a
aS:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cg < cf {
		d9 = cf
		goto J
	}
	ch = cg
	goto aT
bi:
	fx = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[309])))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cp == 0 {
		goto bj
	}
	fz = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, h, co)
	a = m.M
	d = fz
bk:
	if d != 0 {
		goto bl
	}
	i = 0
	j = c
	k = g
	l = 219
	goto a
bj:
	fA = m.Env.PyObject_GetAttr(m, h, co)
	a = m.M
	d = fA
	goto bk
bl:
	cq = 220
	cr = m.Env.PyObject_Size(m, g)
	a = m.M
	if cr == -1 {
		i = d
		j = c
		k = g
		l = cq
		goto a
	}
	z = m.Env.PyLong_FromSsize_t(m, cr)
	a = m.M
	if z == 0 {
		i = d
		j = c
		k = g
		l = cq
		goto a
	}
	fB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[310])))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if ct == 0 {
		goto bm
	}
	fD = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, h, cs)
	a = m.M
	A = fD
bn:
	if A != 0 {
		goto bo
	}
	aK = d
	aL = c
	aM = g
	aN = z
	aO = 220
	goto L
bm:
	fE = m.Env.PyObject_GetAttr(m, h, cs)
	a = m.M
	A = fE
	goto bn
bo:
	cu = Fn3480(m, z, A)
	a = m.M
	if !(0 <= cu) {
		E = d
		x = A
		F = c
		G = g
		H = z
		I = 220
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	if cu == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
bp:
	cA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[311])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[312])))
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a6, fG)
	a = m.M
	if ae == 0 {
		goto bq
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cB {
		p = ae
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB + 1
	p = ae
ac:
	cE = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[311])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[313])))
	fL = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fK, a7, fL)
	a = m.M
	if af == 0 {
		goto br
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		q = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cF + 1
	q = af
ad:
	cI = 0
	aC = 225
	cJ = m.Env.PyObject_Size(m, g)
	a = m.M
	if cJ == -1 {
		S = cI
		T = q
		U = p
		V = aC
		goto d
	}
	ag = m.Env.PyLong_FromSsize_t(m, cJ)
	a = m.M
	if ag == 0 {
		S = cI
		T = q
		U = p
		V = aC
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fQ = m.G27
	if fP == fQ {
		goto bs
	}
	cO = b + 68
	ah = q
	L = 0
	cP = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS
	N = Fn3379(m, ah, cO, cP)
	a = m.M
	if L == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	cW = 0
	if N != 0 {
		goto bu
	}
	S = 0
	T = cW
	U = p
	V = aC
	goto d
l:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
bv:
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fW = m.G27
	if fV == fW {
		goto bw
	}
	C = d
	w = 0
	aG = b + 68
	aH = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aI = Fn3379(m, C, aG, aH)
	a = m.M
	if w == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto ag
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	if aI != 0 {
		goto bx
	}
	i = d
	j = c
	k = g
	l = 230
	goto a
bq:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto by
	}
	fH = m.G13
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cC, fI)
	a = m.M
	if fJ == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cD = Fn3383(m, a6)
	a = m.M
	if cD == 0 {
		goto P
	}
	p = cD
	goto ac
br:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bz
	}
	fM = m.G13
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, cG, fN)
	a = m.M
	if fO == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cH = Fn3383(m, a7)
	a = m.M
	if cH == 0 {
		goto Q
	}
	q = cH
	goto ad
bs:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cK {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cK + 1
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cL {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL + 1
bB:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	cO = b + 64
	ah = a8
	L = a9
	cP = 3
	goto bt
bu:
	cX = 0
	ai = Fn3481(m, p, N, cX)
	a = m.M
	if ai == cX {
		S = N
		T = cW
		U = p
		V = aC
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = m.G27
	if fT == fU {
		goto bC
	}
	B = d
	v = 0
	aD = b + 68
	aE = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aF = Fn3379(m, B, aD, aE)
	a = m.M
	if v == 0 {
		goto z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	if aF != 0 {
		goto bD
	}
	i = d
	j = c
	k = g
	l = 225
	goto a
bC:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c2 + 1
bE:
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c3 + 1
bF:
	ba = 2
	bb = b + 64
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		B = aj
		v = ak
		aD = bb
		aE = ba
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		B = aj
		v = ak
		aD = bb
		aE = ba
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = aj
	v = ak
	aD = bb
	aE = ba
	goto y
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto l
bw:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = df + 1
bG:
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dg + 1
bH:
	bc = 2
	bd = b + 64
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		C = al
		w = am
		aG = bd
		aH = bc
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		C = al
		w = am
		aG = bd
		aH = bc
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = al
	w = am
	aG = bd
	aH = bc
	goto w
bx:
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto am
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = do
	if do != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
am:
	dp = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[311])))
	be = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[315])))
	fY = *(*int32)(unsafe.Add(a, uint32(be)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fX, be, fY)
	a = m.M
	if an == 0 {
		goto bI
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		s = an
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
	s = an
an:
	f2 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[316])))
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	du = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if du == 0 {
		goto bJ
	}
	f4 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, s, dt)
	a = m.M
	t = f4
bK:
	if t != 0 {
		goto bL
	}
	bf = 0
	ap = bf
	aq = bf
	ar = bf
	as = 236
	aJ = s
	goto N
bI:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto ao
	}
	fZ = m.G13
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dr, f0)
	a = m.M
	if f1 != 0 {
		goto bM
	}
	i = d
	j = c
	k = g
	l = 236
	goto a
ao:
	ds = Fn3383(m, be)
	a = m.M
	if ds != 0 {
		s = ds
		goto an
	}
	i = d
	j = c
	k = g
	l = 236
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bJ:
	f5 = m.Env.PyObject_GetAttr(m, s, dt)
	a = m.M
	t = f5
	goto bK
bL:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f7 = m.G27
	if f6 == f7 {
		goto bN
	}
	dB = b + 68
	ao = t
	O = 0
	dC = -2147483648
bO:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	D = Fn3379(m, ao, dB, dC)
	a = m.M
	if O == dD {
		goto A
	}
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dE {
		goto A
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dF
	if dF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	if D != 0 {
		goto bP
	}
	i = d
	j = c
	k = g
	l = 236
	goto a
bN:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dx + 1
bQ:
	dy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dy {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dy + 1
bR:
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	dB = b + 64
	ao = bg
	O = bh
	dC = 1
	goto bO
bP:
	f8 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[305])))
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if dJ == 0 {
		goto bS
	}
	ga = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, h, dI, D)
	a = m.M
	dK = ga
bT:
	dL = 0
	if dL <= dK {
		goto bU
	}
	E = d
	x = D
	F = c
	G = g
	H = dL
	I = 236
	goto c
bS:
	gb = m.Env.PyObject_SetAttr(m, h, dI, D)
	a = m.M
	dK = gb
	goto bT
bU:
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		P = d
		Q = c
		R = g
		goto j
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		P = d
		Q = c
		R = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	P = d
	Q = c
	R = g
	goto j
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 79079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn4944(m, ab+79028, 820, ab+3579)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 79079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122245, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[319])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn4944(m, S+79028, 821, S+3579)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn5146(m, l3, z, b+56, b+72, l2, k, aj+79079)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn5146(m, l3, z, b+56, b+72, l2, k, ae+79079)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn5284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, be, dK, ag, bf, aG, bg, aH, bh, dL, dM, aI, bi, aJ, bj int32
	var ah, dN, dO, dP, dQ, dR, bk, aK, aL, bl, dS, bm, bn, aM, D, E int32
	var dT, dU, dV, dW, bo, j, k, l, bp, aN, ai, dX, aO, x, dY, bq int32
	var aP, br, aQ, bs, dZ, F, G, H, bt, d0, aR, d1, U, bu, bv, d2 int32
	var d3, d4, bw, n, d5, bx, d6, by, d7, d8, o, bz, bA, aj, p, bB int32
	var d9, bC, ea, bD, eb, ec, d, ed, ee, aS, bE, bF, aT, ef, aU, I int32
	var bG, y, bH, bI, bJ, bK, eg, bL, eh, ei, bM, aV, ej, ek, el, em int32
	var bN, ak, aW, c, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, en, aX, eo, V, b2, b3, ep, eq, er, b4, aY, J, b5, b6 int32
	var b7, b8, es, et, b9, eu, ca, ev, cb, ew, ex, q, al, K, aZ, ey int32
	var cc, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, cd, z, eK int32
	var eL, W, an, ce, cf, cg, ch, A, eM, eN, eO, ao, ap, ci, cj, ck int32
	var cl, X, cm, a0, cn, L, co, cp, cq, cr, cs, ct, a1, aq, cu, cv int32
	var eP, cw, eQ, cx, eR, eS, e, eT, eU, eV, eW, cy, cz, cA, cB, cC int32
	var cD, eX, a2, eY, Y, cE, cF, eZ, e0, e1, cG, i, e2, cH, e3, cI int32
	var e4, e5, N, cJ, e6, e7, ar, a3, cK, cL, cM, cN, cO, Z, cP, cQ int32
	var e8, as, cR, cS, cT, cU, cV, cW, cX, cY, cZ, O, c0, c1, a4, P int32
	var Q, e9, at, fa, fb, fc, fd, c2, B, c3, c4, fe, ff, w, fg, c5 int32
	var fh, c6, fi, fj, r, c7, c8, fk, fl, a5, a6, c9, da, db, dc, aa int32
	var dd, a7, de, ab, df, dg, ac, dh, di, dj, R, au, dk, dl, fm, fn int32
	var fo, fp, fq, fr, S, fs, dm, dn, a8, a9, ba, av, aw, ax, bb, do int32
	var dp, f, g, h, s, t, u, v, ay, dq, dr, az, ds, dt, du, dv int32
	var dw, dx, T, ad, dy, ft, bc, aA, bd, dz, C, aB, dA, dB, aC, dC int32
	var dD, ae, aD, fu, fv, fw, aE, dE, dF, aF, dG, dH, dI, af int32
	var fx int64
	_, _ = dP, fw
	dJ = m.G0
	b = dJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dK
	fx = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fx
	if l3 == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto f
	}
	if ag == 0 {
		goto w
	}
	bf = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto x
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 57170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27185
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ah+122245, b)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	dI = m.G1
	Fn4944(m, dI+57119, 1087, dI+3579)
	a = m.M
	af = 0
h:
	m.G0 = b + 112
	return af
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 57170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27185
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aD+122245, b+32)
	a = m.M
	goto f
ah:
	ae = D + 2
	goto b
ai:
	ae = D + 3
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
aj:
	aN = b + 68
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aO = dX
ak:
	x = *(*int32)(unsafe.Add(a, uint32(aO)))
	if x == 0 {
		goto al
	}
	dY = m.G5
	if x != dY {
		goto am
	}
al:
	bq = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bq != 0 {
		aO = bq
		goto ak
	}
	aP = 0
	F = aP
	G = aP
	H = aP
an:
	bt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[323])))
	aR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[324])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aR, d1)
	a = m.M
	if U == 0 {
		goto ao
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		n = U
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bu + 1
	n = U
y:
	d5 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[325])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if by == 0 {
		goto ap
	}
	d7 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, n, bx)
	a = m.M
	o = d7
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	if o != 0 {
		goto ar
	}
	P = n
	Q = 0
c:
	Fn4894(m, P)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4894(m, e9)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	fa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4894(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	Fn4894(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn5256(m, ai, fc)
	a = m.M
	if fd != 0 {
		goto as
	}
	dm = at
	dn = 1096
at:
	Fn5258(m, ai, G, F, H)
	a = m.M
	a8 = k
	a9 = dm
	ba = dn
au:
	if a9 == 0 {
		goto av
	}
	av = a9
	aw = a8
	ax = ba
aw:
	bb = 0
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		f = bb
		g = aw
		h = ax
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dp
	if dp != 0 {
		f = bb
		g = aw
		h = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	f = bb
	g = aw
	h = ax
a:
	s = f
	t = 0
	u = g
	v = h
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if s == 0 {
		T = u
		ad = v
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dw {
		T = u
		ad = v
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	if dx != 0 {
		T = u
		ad = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	T = u
	ad = v
j:
	dy = m.G1
	Fn4944(m, dy+57119, ad, dy+3579)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	bc = ft
	aA = 0
	bd = T
ax:
	if 1073741823 < bc {
		C = aA
		goto o
	}
	dz = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dz
	if dz != 0 {
		C = aA
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	C = aA
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC == 0 {
		af = C
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		af = C
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		af = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	af = C
	goto h
z:
	bk = (2 - l2) & 3
	if bk == 0 {
		aM = l2
		goto ay
	}
	aK = l2
	aL = b + 56 + l2<<2
	bl = bk
az:
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dS == 0 {
		ae = aK
		goto b
	}
	bm = aK + 1
	bn = bl + -1
	if bn != 0 {
		aK = bm
		aL = aL + 4
		bl = bn
		goto az
	}
	aM = bm
ay:
	if uint32(l2+1) < 3 {
		goto i
	}
	D = aM
	E = b + 56 + aM<<2
aA:
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if dT == 0 {
		ae = D
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dU != 0 {
		goto aB
	}
	ae = D + 1
	goto b
ae:
	dQ = m.G1
	dR = Fn5146(m, l3, bf, b+64, b+56, l2, ag, dQ+57170)
	a = m.M
	if dR < 0 {
		goto f
	}
	goto z
w:
	if l2 != 2 {
		goto ag
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto i
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bh {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bh + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	dL = m.G1
	dM = Fn5146(m, l3, bf, b+64, b+56, l2, ag, dL+57170)
	a = m.M
	if dM < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto z
af:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	goto x
aB:
	dV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dV == 0 {
		goto ah
	}
	dW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dW == 0 {
		goto ai
	}
	bo = D + 4
	if bo != 2 {
		D = bo
		E = E + 16
		goto aA
	}
	goto i
am:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = br + 1
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bs {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bs + 1
aH:
	dZ = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	F = x
	G = aQ
	H = dZ
	goto an
av:
	f = 0
	g = a8
	h = ba
	goto a
q:
	P = 0
	Q = a4
	goto c
A:
	a4 = 0
	goto q
ao:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aI
	}
	d2 = m.G13
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bv, d3)
	a = m.M
	if d4 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bw = Fn4947(m, aR)
	a = m.M
	if bw == 0 {
		goto A
	}
	n = bw
	goto y
ap:
	d8 = m.Env.PyObject_GetAttr(m, n, bx)
	a = m.M
	o = d8
	goto aq
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aj = 0
	p = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if p == aj {
		a4 = aj
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = k
	d9 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[326])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bD == 0 {
		goto aK
	}
	eb = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, j, bC)
	a = m.M
	d = eb
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	if d == 0 {
		P = p
		Q = aj
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G29
	if ed != ee {
		goto aM
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		bF = aS
		goto aN
	}
	bE = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	bF = bE
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	aU = bF
	I = d
aO:
	if 1073741823 < aU {
		goto C
	}
	bG = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	y = m.Env.PyNumber_Add(m, p, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	if y != 0 {
		goto aP
	}
	P = p
	Q = I
	goto c
aK:
	ec = m.Env.PyObject_GetAttr(m, j, bC)
	a = m.M
	d = ec
	goto aL
aM:
	aT = m.Env.PySequence_Tuple(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	if aT == 0 {
		P = p
		Q = aj
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = ef
	I = aT
	goto aO
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	eg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eg)+64))
	if bL == 0 {
		goto aQ
	}
	eh = m.G1
	ei = m.Env.Py_EnterRecursiveCall(m, eh+12537)
	a = m.M
	if ei != 0 {
		goto r
	}
	bM = 0
	aV = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, o, y, bM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV == bM {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	c = aV
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto F
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto H
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	if G == bU {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	b1 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[323])))
	aX = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[327])))
	eo = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, en, aX, eo)
	a = m.M
	if V == 0 {
		goto aT
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	J = V
aV:
	b5 = m.Env.PyObject_IsInstance(m, c, J)
	a = m.M
	if b5 != -1 {
		goto aW
	}
	av = J
	aw = c
	ax = 1101
	goto aw
aQ:
	ak = 0
	aW = m.Env.PyObject_Call(m, o, y, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	if aW == ak {
		P = ak
		Q = ak
		goto c
	}
	c = aW
	goto aS
r:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	a4 = bN
	goto q
aR:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej != 0 {
		goto r
	}
	ek = m.G1
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+50997)
	a = m.M
	goto r
aT:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto I
	}
	ep = m.G13
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b3, eq)
	a = m.M
	if er != 0 {
		goto aX
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	f = b4
	g = c
	h = 1101
	goto a
I:
	aY = Fn4947(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if aY != 0 {
		J = aY
		goto aV
	}
	f = 0
	g = c
	h = 1101
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	if b5 == b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[328])))
	b9 = Fn4925(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	if b9 != 0 {
		goto aZ
	}
	T = c
	ad = 1102
	goto j
aY:
	eP = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[329])))
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cx == 0 {
		goto a0
	}
	eR = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, j, cw)
	a = m.M
	e = eR
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e != 0 {
		goto a2
	}
	f = 0
	g = c
	h = 1104
	goto a
aZ:
	eu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[330])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cb == 0 {
		goto a3
	}
	ew = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	q = ew
a4:
	al = 0
	K = 1102
	if q != 0 {
		goto a5
	}
	s = 0
	t = al
	u = c
	v = K
	goto d
a3:
	ex = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	q = ex
	goto a4
a5:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = m.G26
	if aZ != ey {
		goto a6
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		z = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
	z = c
K:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[331])))
	W = m.Env.PyUnicode_Concat(m, eL, z)
	a = m.M
	if W != 0 {
		goto a7
	}
	an = z
a8:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		s = an
		t = al
		u = c
		v = K
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		s = an
		t = al
		u = c
		v = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = an
	t = al
	u = c
	v = K
	goto d
a7:
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eN = m.G27
	if eM == eN {
		goto a9
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	X = A
	cm = -2147483646
	a0 = eO
	cn = aN
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	L = Fn4931(m, X, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	Fn4894(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto M
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	if L == a1 {
		f = a1
		g = c
		h = K
		goto a
	}
	aq = 0
	Fn4979(m, L, aq, aq, aq)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto P
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cv
	if cv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = aq
	g = c
	h = K
	goto a
a6:
	ez = m.G24
	if aZ != ez {
		goto bb
	}
	eA = m.G24
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
	eC = m.T0[eB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = eC
Q:
	cd = 0
	if am == cd {
		an = cd
		goto a8
	}
	z = am
	goto K
bb:
	eD = m.G25
	if aZ == eD {
		eE = m.G25
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		am = eG
		goto Q
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[332])))
	eJ = m.Env.PyObject_Format(m, c, eI)
	a = m.M
	am = eJ
	goto Q
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci + 1
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cj + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	X = ap
	cm = 3
	a0 = ao
	cn = b + 64
	goto ba
a0:
	eS = m.Env.PyObject_GetAttr(m, j, cw)
	a = m.M
	e = eS
	goto a1
a2:
	eT = m.G22
	if e == eT {
		goto S
	}
	eU = m.G21
	if e == eU {
		goto S
	}
	eV = m.G5
	if e != eV {
		goto be
	}
S:
	eW = m.G22
	cz = base.B2i32(e == eW)
bf:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cz != 0 {
		goto bg
	}
	O = c
bh:
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		C = O
		goto o
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	bc = c1
	aA = O
	bd = O
	goto ax
be:
	cy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cy {
		cz = cy
		goto bf
	}
	a8 = c
	a9 = e
	ba = 1104
	goto au
U:
	f = 0
	g = c
	h = 1105
	goto a
bg:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[323])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[333])))
	eY = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a2, eY)
	a = m.M
	if Y == cC {
		goto bi
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		i = Y
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
	i = Y
V:
	e2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[329])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cI == 0 {
		goto bj
	}
	e4 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, j, cH)
	a = m.M
	N = e4
bk:
	cJ = 1105
	if N != 0 {
		goto bl
	}
	s = 0
	t = i
	u = c
	v = cJ
	goto d
bi:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bm
	}
	eZ = m.G13
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cF, e0)
	a = m.M
	if e1 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cG = Fn4947(m, a2)
	a = m.M
	if cG == 0 {
		goto U
	}
	i = cG
	goto V
bj:
	e5 = m.Env.PyObject_GetAttr(m, j, cH)
	a = m.M
	N = e5
	goto bk
bl:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = m.G27
	if e6 == e7 {
		goto bn
	}
	cO = 0
	Z = i
	cP = -2147483646
	cQ = aN
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	e8 = Fn4931(m, Z, cQ, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e8
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cR {
		goto v
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cS
	if cS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto bp
	}
	f = 0
	g = c
	h = cJ
	goto a
bn:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cK + 1
bq:
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cL {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cL + 1
br:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cO = ar
	Z = a3
	cP = 3
	cQ = b + 64
	goto bo
bp:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	O = cX
	goto bh
as:
	c2 = m.G1
	Fn4944(m, c2+57119, 1096, c2+3579)
	a = m.M
	Fn5254(m, ai, b+100, b+104, b+108)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c3 + 1
bs:
	c4 = 0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[328])))
	w = Fn4925(m, ff)
	a = m.M
	if w == c4 {
		R = c4
		goto e
	}
	fg = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[334])))
	fh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if c6 == 0 {
		goto bt
	}
	fi = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, w, c5)
	a = m.M
	r = fi
bu:
	if r != 0 {
		goto bv
	}
	R = w
e:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn4894(m, R)
	a = m.M
	Fn5257(m, au, b+84, b+80, b+76)
	a = m.M
	Fn5254(m, au, b+96, b+92, b+88)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5258(m, au, fm, fn, fo)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4969(m, au, fp, fq, fr)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	fs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dm = fs
	dn = 1098
	goto at
bt:
	fj = m.Env.PyObject_GetAttr(m, w, c5)
	a = m.M
	r = fj
	goto bu
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fl = m.G27
	if fk == fl {
		goto bw
	}
	aa = r
	dd = -2147483647
	a7 = 0
	de = aN
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	ab = Fn4931(m, aa, de, dd)
	a = m.M
	Fn4894(m, a7)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	ac = 0
	if ab == ac {
		R = ac
		goto e
	}
	dh = 0
	Fn4979(m, ab, dh, dh, B)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < di {
		R = ac
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj
	if dj != 0 {
		R = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = ac
	goto e
bw:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < da {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = da + 1
bz:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	aa = a5
	dd = 2
	a7 = a6
	de = b + 64
	goto bx
}
func Fn7772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, ex, b, bv, ar, bw, aO, bx, aP, by, aQ, bz, aR, ey, ez, aS int32
	var bA, aT, bB, aU, bC, as, eA, eB, eC, aV, eD, eE, bD, bE, aW, aX int32
	var eF, aY, aZ, B, C, eG, eH, eI, eJ, bF, eK, bG, bH, e, c, eL int32
	var bI, eM, eN, D, bJ, bK, bL, bM, eO, eP, bN, eQ, bO, eR, eS, u int32
	var at, bP, eT, eU, bQ, a0, bR, bS, eV, bT, eW, bU, eX, eY, E, bV int32
	var bW, a1, eZ, e0, F, e1, e2, e3, bX, e4, a2, e5, K, bY, bZ, e6 int32
	var e7, e8, e9, fa, b0, v, b1, fb, b2, b3, b4, fc, fd, d, b5, b6 int32
	var fe, b7, ff, fg, b8, b9, au, ca, fh, a3, av, cb, fi, cc, a4, cd int32
	var ce, L, fj, fk, fl, fm, fn, fo, cf, cg, ch, fp, fq, fr, fs, aw int32
	var ci, ax, cj, a5, ck, cl, cm, cn, a6, N, O, P, co, cp, ft, i int32
	var cq, cr, fu, cs, fv, ay, w, fw, G, fx, Q, fy, fz, fA, ct, cu int32
	var cv, cw, cx, cy, p, q, r, fB, cz, fC, a7, cA, cB, cC, fD, a8 int32
	var cD, cE, cF, fE, cG, cH, fF, a9, cI, fG, ba, bb, cJ, cK, cL, cM int32
	var H, R, cN, cO, cP, az, cQ, cR, cS, cT, fH, bc, cU, S, cV, cW int32
	var cX, cY, fI, h, f, g, fJ, cZ, fK, c0, fL, fM, I, c1, c2, c3 int32
	var fN, fO, c4, fP, c5, fQ, fR, x, fS, fT, c6, c7, c8, c9, da, db int32
	var fU, dc, fV, fW, dd, fX, de, fY, df, fZ, f0, j, f1, dg, dh, f2 int32
	var f3, f4, f5, di, f6, T, dj, dk, dl, f7, bd, f8, U, dm, dn, f9 int32
	var ga, gb, do, s, gc, dp, gd, dq, ge, gf, t, dr, ds, gg, gh, be int32
	var bf, dt, du, dv, dw, dx, J, V, dy, dz, y, dA, dB, dC, dD, gi int32
	var dE, gj, dF, gk, gl, dG, dH, dI, W, X, Y, dJ, dK, dL, dM, bg int32
	var bh, Z, bi, bj, aA, dN, dO, gm, gn, gp, gq, gr, aa, dP, dQ, bk int32
	var bl, bm, ab, bn, bo, dR, dS, bp, bq, z, br, ac, dT, dU, dV, aB int32
	var dW, dX, dY, dZ, d0, d1, ad, ae, af, ag, ah, d2, d3, ai, A, aj int32
	var aC, aD, aE, aF, aG, d4, d5, d6, d7, d8, d9, ea, eb, ak, bs, ec int32
	var bt, k, l, n, o, ed, al, am, an, ao, ee, ef, eg, eh, ei, ej int32
	var aH, ek, el, aI, em, en, aJ, eo, ep, ap, aK, gs, gt, gu, aL, eq int32
	var er, aM, es, et, aN, eu, ev, ew, aq int32
	var gv, gw int64
	var gx float64
	_, _, _, _, _ = eC, fm, fr, gr, gu
	bu = 0
	ex = m.G0
	b = ex - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bv = m.G1
	gv = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gw
	if l3 == bu {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto C
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 36075
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 27185
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+122245, b+48)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aM == 0 {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		goto m
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	ew = m.G1
	Fn7562(m, ew+36041, 1795, ew+2283)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL == 0 {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto h
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 36075
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 27185
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aK+122245, b+80)
	a = m.M
	goto g
an:
	ap = C + 2
	goto c
ao:
	ap = C + 3
	goto c
ap:
	ap = l2 + aX
	goto c
j:
	eK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[337])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bI == 0 {
		goto aq
	}
	eM = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	D = eM
ar:
	bJ = 1806
	bK = 0
	if D == bK {
		ec = bJ
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eO = m.G5
	if D == eO {
		goto o
	}
	eP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[337])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bO == 0 {
		goto as
	}
	eR = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	u = eR
at:
	at = 0
	if u == at {
		k = at
		l = at
		n = at
		o = bJ
		goto a
	}
	bP = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[338])))
	bQ = Fn7773(m, u, eU)
	a = m.M
	if bP <= bQ {
		goto au
	}
	a0 = 0
	bk = a0
	bl = bP
	bm = 1806
	ab = u
	bn = a0
	bo = a0
H:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto I
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS
	if dS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	bp = bk
	bq = bo
	z = bl
	br = bm
	ac = bn
av:
	if ac == 0 {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dT {
		goto p
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU
	if dU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if bq == 0 {
		ad = bp
		ae = z
		af = z
		ag = z
		ah = br
		goto aw
	}
	dV = bp
	aB = bq
	dW = z
	dX = z
	dY = br
	dZ = z
ax:
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d0 {
		goto J
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d1
	if d1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	ad = dV
	ae = dW
	af = dZ
	ag = dX
	ah = dY
aw:
	if ad == 0 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d6 = ad
	d7 = ae
	d8 = af
	d9 = ag
	ea = ah
ay:
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	k = d7
	l = d8
	n = d9
	o = ea
a:
	ed = m.G1
	Fn7562(m, ed+36041, o, ed+2283)
	a = m.M
	al = k
	am = l
	an = n
	ao = bK
az:
	if am == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ee {
		goto q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ef
	if ef != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	if an == 0 {
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto r
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eh
	if eh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	if al == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ei {
		goto s
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ej
	if ej != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aI == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aJ == 0 {
		aq = ao
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		aq = ao
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		aq = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = ao
	goto i
K:
	bD = 3
	bE = l2 & bD
	if bE == bD {
		aZ = l2
		goto aA
	}
	aW = b + 128 + l2<<2
	aX = 0
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eF == 0 {
		goto ap
	}
	aY = aX + 1
	if bE^aY != 3 {
		aW = aW + 4
		aX = aY
		goto aB
	}
	aZ = l2 + aY
aA:
	if uint32(l2) < 3 {
		goto j
	}
	B = b + 128 + aZ<<2
	C = aZ
aC:
	eG = *(*int32)(unsafe.Add(a, uint32(B)))
	if eG == 0 {
		ap = C
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if eH != 0 {
		goto aD
	}
	ap = C + 1
	goto c
ak:
	aV = 0
	eD = m.G1
	eE = Fn7687(m, l3, bw, b+112, aV, b+128, l2, ar, eD+36075, aV)
	a = m.M
	if eE < aV {
		goto g
	}
	goto K
C:
	if l2 != 3 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	goto j
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = 0
	ey = m.G1
	ez = Fn7687(m, l3, bw, b+112, aR, b+128, l2, ar, ey+36075, aR)
	a = m.M
	if ez < aR {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto K
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = by + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	goto D
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	goto E
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eI == 0 {
		goto an
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eJ == 0 {
		goto ao
	}
	bF = C + 4
	if bF != 3 {
		B = B + 16
		C = bF
		goto aC
	}
	goto j
aq:
	eN = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	D = eN
	goto ar
F:
	bt = 0
	k = bt
	l = bt
	n = bt
	o = ec
	goto a
v:
	k = ak
	l = ak
	n = ak
	o = bs
	goto a
L:
	ak = eb
	bs = 1809
	goto v
M:
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d4 {
		k = aD
		l = aE
		n = aF
		o = aG
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d5
	if d5 != 0 {
		k = aD
		l = aE
		n = aF
		o = aG
		goto a
	}
	d6 = aC
	d7 = aD
	d8 = aE
	d9 = aF
	ea = aG
	goto ay
d:
	aC = ai
	aD = A
	aE = A
	aF = A
	aG = aj
	goto M
w:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto N
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	gm = Fn7697(m)
	a = m.M
	if gm != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	gn = m.G1
	gp = m.G17
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+52540, b+32)
	a = m.M
aK:
	aa = 0
	dP = 1810
	dQ = m.G5
	if aA == aa {
		bp = aa
		bq = aa
		z = dQ
		br = dP
		ac = w
		goto av
	}
	bk = aa
	bl = dQ
	bm = dP
	ab = aA
	bn = w
	bo = aa
	goto H
e:
	k = g
	l = f
	n = h
	o = Z
	goto a
x:
	aC = bg
	aD = g
	aE = f
	aF = h
	aG = bh
	goto M
y:
	Z = 1824
	goto e
f:
	dJ = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < dK {
		dM = dJ
		goto aL
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = dK + 1
	dM = dL
aL:
	al = Y
	am = X
	an = W
	ao = dM
	goto az
o:
	e0 = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < F {
		goto z
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = F + 1
	if F == 1073741823 {
		goto z
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = F + 2
	if 1073741821 < F {
		goto z
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = F + 3
z:
	bX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[339])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[340])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a2, e5)
	a = m.M
	if K == 0 {
		goto aM
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		v = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bY + 1
	v = K
O:
	b1 = m.Env.PyObject_IsInstance(m, e, v)
	a = m.M
	fb = m.G5
	if b1 != -1 {
		goto aN
	}
	ai = v
	A = fb
	aj = 1809
	goto d
as:
	eS = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	u = eS
	goto at
au:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if bQ != 0 {
		goto o
	}
	eV = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[341])))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bU == 0 {
		goto aO
	}
	eX = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	E = eX
aP:
	if E != 0 {
		goto aQ
	}
	ec = 1806
	goto F
aO:
	eY = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	E = eY
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	a1 = 0
	eZ = m.G5
	if E != eZ {
		W = a1
		X = a1
		Y = a1
		goto f
	}
	goto o
aM:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aR
	}
	e6 = m.G13
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.G5
	e9 = m.Env.PyErr_GivenExceptionMatches(m, bZ, e7)
	a = m.M
	if e9 == 0 {
		eb = e8
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	fa = m.G5
	b0 = Fn7565(m, a2)
	a = m.M
	if b0 == 0 {
		eb = fa
		goto L
	}
	v = b0
	goto O
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if b1 == 0 {
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fd, b+112, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	fe = m.G5
	if d != 0 {
		goto aU
	}
	ak = fe
	bs = 1810
	goto v
b:
	fJ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[337])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c0 == 0 {
		goto aV
	}
	fL = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	I = fL
aW:
	c1 = 1817
	if I == 0 {
		Z = c1
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	fN = m.G5
	if I == fN {
		goto U
	}
	fO = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[337])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if c5 == 0 {
		goto aX
	}
	fQ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	x = fQ
aY:
	if x == 0 {
		Z = c1
		goto e
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[338])))
	c6 = Fn7773(m, x, fT)
	a = m.M
	if 0 <= c6 {
		goto aZ
	}
	bg = x
	bh = 1817
	goto x
V:
	fI = m.G5
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	h = cW
	f = cX
	g = cY
	goto b
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(cH)+64))
	a9 = m.G5
	if fF == 0 {
		h = a9
		f = a9
		g = a9
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI + 1
a0:
	fG = m.G27
	if cH == fG {
		goto a1
	}
	H = 0
	R = e
	cN = b + 116
	cO = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	cP = 0
	az = Fn7547(m, R, cN, cO, cP)
	a = m.M
	if H == cP {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto W
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	fH = m.G5
	if az != 0 {
		goto a3
	}
	ak = fH
	bs = 1812
	goto v
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G29
	if b7 == ff {
		goto a4
	}
	fg = m.G28
	if b7 != fg {
		goto a5
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 != 3 {
		L = b8
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ca {
		a3 = b9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ca + 1
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = fh
a6:
	av = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cb {
		cc = a3
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cb + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = fi
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cd <= 1073741823 {
		cl = cd
		cm = av
		cn = au
		a6 = a4
		goto Y
	}
	N = av
	O = au
	P = a4
Z:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		p = N
		q = O
		r = P
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp == 0 {
		cv = d
		cw = N
		cx = O
		cy = P
		goto aa
	}
	p = N
	q = O
	r = P
k:
	fB = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cz {
		h = p
		f = q
		g = r
		goto b
	}
	fC = m.G5
	a7 = cz + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = a7
	if a7 != 0 {
		cC = a7
		goto a8
	}
	cA = m.G5
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		h = p
		f = q
		g = r
		goto b
	}
	cC = cB
a8:
	fD = m.G5
	a8 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = a8
	if a8 != 0 {
		cF = a8
		goto a9
	}
	cD = m.G5
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		h = p
		f = q
		g = r
		goto b
	}
	cF = cE
a9:
	fE = m.G5
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = cG
	if cG == 0 {
		cW = p
		cX = q
		cY = r
		goto V
	}
	h = p
	f = q
	g = r
	goto b
aa:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	p = cw
	q = cx
	r = cy
	goto k
a5:
	ft = m.G5
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto ba
	}
	ai = d
	A = ft
	aj = 1810
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
	N = cm
	O = cn
	P = a6
	goto Z
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ci + 1
bc:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cj + 1
bd:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= ck {
		N = ax
		O = aw
		P = a5
		goto Z
	}
	cl = ck
	cm = ax
	cn = aw
	a6 = a5
	goto Y
X:
	if L < 4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fj = m.G1
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+122329, b)
	a = m.M
	fn = m.G5
	ai = d
	A = fn
	aj = 1810
	goto d
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce == 3 {
		goto bb
	}
	L = ce
	goto X
be:
	fo = m.G5
	cf = 1810
	if L < 0 {
		ai = d
		A = fo
		aj = cf
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cg = m.G1
	if L == 1 {
		goto bf
	}
	ch = 27185
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg + ch
	fp = m.G17
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, cg+52540, b+16)
	a = m.M
	fs = m.G5
	ai = d
	A = fs
	aj = cf
	goto d
bf:
	ch = 122704
	goto bg
ba:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fu = m.G1
	cs = 0
	fv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fv)+112))
	w = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if w == 0 {
		bi = fu + 27185
		bj = 0
		aA = cs
		goto w
	}
	fw = m.G1
	G = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bi = fw + 122704
		bj = 1
		aA = cs
		goto w
	}
	fx = m.G1
	Q = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Q == 0 {
		bi = fx + 27185
		bj = 2
		aA = G
		goto w
	}
	fy = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fz = Fn7701(m, fy, 3)
	a = m.M
	fA = m.G5
	if !(0 <= fz) {
		bk = i
		bl = fA
		bm = 1810
		ab = G
		bn = w
		bo = Q
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		p = G
		q = w
		r = Q
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		p = G
		q = w
		r = Q
		goto k
	}
	cv = i
	cw = G
	cx = w
	cy = Q
	goto aa
a1:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cJ + 1
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cK + 1
bi:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	H = bb
	R = ba
	cN = b + 112
	cO = 2
	goto a2
a3:
	bc = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if !(cU <= 1073741823) {
		h = bc
		f = az
		g = bc
		goto b
	}
	S = m.G5
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cV
	if cV != 0 {
		h = S
		f = az
		g = S
		goto b
	}
	cW = S
	cX = az
	cY = S
	goto V
aV:
	fM = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	I = fM
	goto aW
ad:
	fX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[337])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if df == 0 {
		goto bj
	}
	fZ = m.T0[df].(func(*base.Module, int32, int32) int32)(m, c, de)
	a = m.M
	j = fZ
bk:
	if j != 0 {
		goto bl
	}
	Z = 1823
	goto e
U:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[338])))
	db = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[337])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fU)+76))
	if dc == 0 {
		goto bm
	}
	fV = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, da)
	a = m.M
	dd = fV
bn:
	if 0 <= dd {
		goto ad
	}
	Z = 1818
	goto e
aX:
	fR = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	x = fR
	goto aY
aZ:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	if c6 == 0 {
		goto ad
	}
	goto U
bm:
	fW = m.Env.PyObject_SetAttr(m, c, db, da)
	a = m.M
	dd = fW
	goto bn
bj:
	f0 = m.Env.PyObject_GetAttr(m, c, de)
	a = m.M
	j = f0
	goto bk
bl:
	f1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[338])))
	if j != dg {
		goto bo
	}
	T = 1
l:
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto af
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dk
	if dk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if T == 0 {
		W = h
		X = f
		Y = g
		goto f
	}
	dl = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[339])))
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[343])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bd, f8)
	a = m.M
	if U == 0 {
		goto bp
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		s = U
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dm + 1
	s = U
ag:
	gc = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[344])))
	gd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dq == 0 {
		goto bq
	}
	ge = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, s, dp)
	a = m.M
	t = ge
br:
	if t != 0 {
		goto bs
	}
	dV = 0
	aB = s
	dW = g
	dX = h
	dY = 1824
	dZ = f
	goto ax
bo:
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f2 = m.G24
	if dh != f2 {
		goto bt
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f3&-6 != 8 {
		T = 0
		goto l
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	T = base.B2i32(f6 == 1)
	goto l
bt:
	f4 = m.G25
	if dh == f4 {
		gx = *(*float64)(unsafe.Add(a, uint32(j)+8))
		T = base.F64_eq(gx, float64(1))
		goto l
	}
	f5 = m.Env.PyObject_RichCompare(m, j, dg, int32(2))
	a = m.M
	di = Fn7537(m, f5)
	a = m.M
	if 0 <= di {
		T = di
		goto l
	}
	bg = j
	bh = 1823
	goto x
bp:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bu
	}
	f9 = m.G13
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, dn, ga)
	a = m.M
	if gb == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	do = Fn7565(m, bd)
	a = m.M
	if do == 0 {
		goto y
	}
	s = do
	goto ag
bq:
	gf = m.Env.PyObject_GetAttr(m, s, dp)
	a = m.M
	t = gf
	goto br
bs:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	gg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gh = m.G27
	if gg == gh {
		goto bv
	}
	dx = b + 116
	J = 0
	V = t
	dy = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	dz = 0
	y = Fn7547(m, V, dx, dy, dz)
	a = m.M
	if J == dz {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto B
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	if y == 0 {
		goto y
	}
	gi = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[341])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dF == 0 {
		goto bx
	}
	gk = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, y)
	a = m.M
	dG = gk
by:
	if 0 <= dG {
		goto bz
	}
	bg = y
	bh = 1824
	goto x
bv:
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dt {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dt + 1
bA:
	du = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = du + 1
bB:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	dx = b + 112
	J = bf
	V = be
	dy = 3
	goto bw
bx:
	gl = m.Env.PyObject_SetAttr(m, c, dE, y)
	a = m.M
	dG = gl
	goto by
bz:
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		W = h
		X = f
		Y = g
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		W = h
		X = f
		Y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	W = h
	X = f
	Y = g
	goto f
}
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, b, V, ei, aM, aN, bt, aO, bu, aP, bv, aQ, bw, aR, bx, aS int32
	var by, aT, bz, aU, bA, ej, ek, bB, el, bC, em, bD, s, bE, en, bF int32
	var eo, bG, t, bH, ep, bI, eq, bJ, u, er, aV, es, aW, et, aX, eu int32
	var aY, ev, I, ak, bK, bL, al, bM, bN, bO, am, bP, aZ, a0, a1, a2 int32
	var bQ, a3, bR, a4, bS, a5, bT, a6, bU, ew, bV, ex, bW, a7, ey, bX int32
	var ez, bY, a8, eA, bZ, eB, b0, W, eC, b1, b2, eD, eE, eF, i, e int32
	var j, a9, eG, eH, eI, eJ, b3, eK, eL, b4, eM, J, b5, eN, eO, d int32
	var X, b6, b7, ba, eP, eQ, b8, eR, K, b9, eS, eT, c, Y, ca, cb int32
	var cc, eU, eV, Z, aa, cd, ce, bb, bc, cf, cg, an, n, ao, v, ch int32
	var f, ci, cj, ck, cl, eW, eX, eY, eZ, cm, cn, e0, co, e1, bd, e2 int32
	var ab, cp, cq, e3, e4, e5, cr, e6, be, e7, ac, cs, ct, e8, e9, fa int32
	var cu, k, fb, fc, bf, bg, cv, cw, cx, cy, L, cz, w, cA, fd, x int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, bh, g, cM, fe, ff int32
	var ad, ae, cN, cO, bi, bj, cP, cQ, o, y, ap, aq, p, cR, cS, cT int32
	var cU, cV, bk, fg, fh, fi, fj, cW, cX, cY, cZ, c0, l, c1, af, h int32
	var fk, fl, bl, bm, c2, c3, c4, c5, z, c6, c7, N, fm, A, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, ar, dk, dl, dm, dn, bn int32
	var bo, bp, bq, br, bs, O, P, Q, R, S, T, do, dp, as, B, C int32
	var D, E, dq, dr, ds, dt, du, dv, dw, dx, dy, F, G, H, dz, dA int32
	var at, dB, dC, dD, ag, q, r, ah, dE, dF, dG, dH, dI, dJ, U, au int32
	var dK, dL, av, dM, dN, aw, dO, dP, ax, dQ, dR, ay, dS, dT, az, dU int32
	var dV, aA, dW, dX, aB, dY, dZ, ai, aC, fn, fo, fp, aD, d0, d1, aE int32
	var d2, d3, aF, d4, d5, aG, d6, d7, aH, d8, d9, aI, ea, eb, aJ, ec int32
	var ed, aK, ee, ef, eg, aj int32
	var aL, fq, fr, fs, ft int64
	_, _, _ = eC, eF, fp
	eh = m.G0
	b = eh - 144
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	V = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	fq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ft
	if l3 == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto h
	}
	if aM == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 38380
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27185
	eC = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto aw
	}
	b1 = W + 6388
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	if l2 < 5 {
		goto ay
	}
	b2 = 8
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, W+122245, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d2 {
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d3
	if d3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d4 {
		goto j
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d5
	if d5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto k
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ea {
		goto m
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eb
	if eb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	eg = m.G1
	Fn8732(m, eg+38346, 22, eg+2464)
	a = m.M
	aj = 0
f:
	m.G0 = b + 144
	return aj
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 38380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 27185
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aC+122245, b+32)
	a = m.M
	goto h
a:
	a9 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[351])))
	b4 = 1
	eM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[352])))
	J = Fn8724(m, eL, b+96, b4, eM, b4)
	a = m.M
	if J != 0 {
		goto aA
	}
	b5 = m.G1
	Fn8732(m, b5+38346, 37, b5+2464)
	a = m.M
	U = 0
V:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	if dP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay == 0 {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == 0 {
		goto u
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto u
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA == 0 {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aB == 0 {
		aj = U
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		aj = U
		goto f
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ
	if dZ != 0 {
		aj = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aj = U
	goto f
M:
	I = 0
	switch l2 + -5 {
	case 0:
		aZ = I
		a0 = I
		a1 = I
		goto W
	case 1:
		bN = I
		bO = I
		goto X
	case 2:
		bL = I
		goto Y
	case 3:
		goto aB
	default:
		goto av
	}
N:
	ej = m.G1
	ek = Fn8836(m, l3, l1+l2<<2, b+96, b+64, l2, aM, ej+38380)
	a = m.M
	if ek < 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bB != 0 {
		s = bB
		goto aC
	}
	el = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bC {
		goto aD
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bC + 1
aD:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	s = bD
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE != 0 {
		t = bE
		goto aE
	}
	en = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bF {
		goto aF
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bF + 1
aF:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	t = bG
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bH != 0 {
		u = bH
		goto aG
	}
	ep = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bI {
		goto aH
	}
	eq = m.G22
	*(*int32)(unsafe.Add(a, uint32(eq))) = bI + 1
aH:
	bJ = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	u = bJ
aG:
	if 4 < uint32(l2) {
		i = s
		e = t
		j = u
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if er != 0 {
		goto aI
	}
	ai = l2
	goto c
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bz + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto O
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto P
R:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bx {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto Q
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto R
T:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	goto S
U:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	goto T
au:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto U
aI:
	aV = l2 + 1
	if aV == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+64+aV<<2)))
	if es == 0 {
		ai = aV
		goto c
	}
	aW = l2 + 2
	if aW == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+64+aW<<2)))
	if et == 0 {
		ai = aW
		goto c
	}
	aX = l2 + 3
	if aX == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+64+aX<<2)))
	if eu == 0 {
		ai = aX
		goto c
	}
	aY = l2 + 4
	if aY == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+aY<<2)))
	if ev == 0 {
		ai = aY
		goto c
	}
	i = s
	e = t
	j = u
	goto a
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bQ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	if aZ != 0 {
		a7 = aZ
		goto aW
	}
	ew = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bV {
		goto aX
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bV + 1
aX:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	a7 = bW
aW:
	if a0 != 0 {
		a8 = a0
		goto aY
	}
	ey = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bX {
		goto aZ
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bX + 1
aZ:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	a8 = bY
aY:
	if a1 != 0 {
		i = a7
		e = a8
		j = a1
		goto a
	}
	eA = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < bZ {
		goto a0
	}
	eB = m.G22
	*(*int32)(unsafe.Add(a, uint32(eB))) = bZ + 1
a0:
	b0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	i = a7
	e = a8
	j = b0
	goto a
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	aZ = am
	a0 = bN
	a1 = bO
	goto W
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bM + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	bN = al
	bO = bL
	goto X
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bK + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	bL = ak
	goto Y
aw:
	b1 = W + 6849
	goto ax
ay:
	b2 = 5
	goto az
aA:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[350])))
	d = Fn8725(m, J, eO)
	a = m.M
	if d != 0 {
		goto a4
	}
	dA = 37
	at = J
a5:
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	dD = m.G1
	Fn8732(m, dD+38346, dA, dD+2464)
	a = m.M
	ag = 0
	if d == ag {
		U = ag
		goto V
	}
	q = ag
	r = ag
	ah = ag
g:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto aa
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	if dF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if q == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	U = ah
	goto V
a4:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	if X == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto ab
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	ba = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[354])))
	b8 = 1
	eR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[355])))
	K = Fn8724(m, eQ, b+96, b8, eR, b8)
	a = m.M
	if K != 0 {
		goto a6
	}
	b9 = 0
	F = b9
	G = 38
	H = b9
b:
	dz = m.G1
	Fn8732(m, dz+38346, G, dz+2464)
	a = m.M
	q = F
	r = H
	ah = 0
	goto g
a6:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[353])))
	c = Fn8725(m, K, eT)
	a = m.M
	if c == 0 {
		dA = 38
		at = K
		goto a5
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto ac
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G27
	if eU == eV {
		goto a8
	}
	an = b + 100
	n = 0
	ao = -2147483648
	v = c
A:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	f = Fn8727(m, v, an, ao)
	a = m.M
	if n == ch {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if f != 0 {
		goto a9
	}
	F = c
	G = 40
	H = 0
	goto b
a8:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
ba:
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ce {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce + 1
bb:
	bb = 1
	bc = b + 96
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		an = bc
		n = aa
		ao = bb
		v = Z
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		an = bc
		n = aa
		ao = bb
		v = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = bc
	n = aa
	ao = bb
	v = Z
	goto A
a9:
	eW = m.G22
	if f == eW {
		goto ae
	}
	eX = m.G21
	if f == eX {
		goto ae
	}
	eY = m.G5
	if f != eY {
		goto bc
	}
ae:
	eZ = m.G22
	cn = base.B2i32(f == eZ)
bd:
	e0 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[356])))
	if cn == 0 {
		goto be
	}
	e1 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[359])))
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, co, bd, e2)
	a = m.M
	if ab == 0 {
		goto bf
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		g = ab
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
	g = ab
af:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bg:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G27
	if fe == ff {
		goto bh
	}
	o = 0
	y = d
	ap = b + 100
	aq = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	p = Fn8727(m, y, ap, aq)
	a = m.M
	if o == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cV = 0
	if p != 0 {
		goto bi
	}
	bk = 0
	O = 45
	P = bk
	Q = cV
	R = bk
	S = g
	T = bk
E:
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < do {
		as = O
		B = P
		C = Q
		D = R
		E = T
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dp
	if dp != 0 {
		as = O
		B = P
		C = Q
		D = R
		E = T
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	as = O
	B = P
	C = Q
	D = R
	E = T
F:
	if C == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if B == 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	dy = m.G1
	Fn8732(m, dy+38346, as, dy+2464)
	a = m.M
	q = c
	r = f
	ah = 0
	goto g
bc:
	cm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cm {
		cn = cm
		goto bd
	}
	F = c
	G = 41
	H = f
	goto b
ah:
	if br == 0 {
		as = bn
		B = bo
		C = bp
		D = bq
		E = bs
		goto F
	}
	O = bn
	P = bo
	Q = bp
	R = bq
	S = br
	T = bs
	goto E
be:
	e6 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[357])))
	e7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, co, be, e7)
	a = m.M
	if ac == 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		k = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs + 1
	k = ac
ai:
	fb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fc = m.G27
	if fb == fc {
		goto bk
	}
	L = k
	cz = b + 96 | 4
	w = 0
	cA = -2147483646
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	fd = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[358])))
	if x == 0 {
		cK = L
		cL = w
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cB + 1
bn:
	cC = m.Env.PyObject_Vectorcall(m, L, cz, cA, x)
	a = m.M
	if w == 0 {
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto K
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if cC != 0 {
		q = c
		r = f
		ah = cC
		goto g
	}
	cJ = 0
	cK = cJ
	cL = cJ
bm:
	bh = 0
	bn = 53
	bo = cK
	bp = bh
	bq = bh
	br = cL
	bs = bh
	goto ah
bf:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto al
	}
	e3 = m.G13
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cq, e4)
	a = m.M
	if e5 != 0 {
		goto bo
	}
	F = c
	G = 42
	H = f
	goto b
al:
	cr = Fn8735(m, bd)
	a = m.M
	if cr != 0 {
		g = cr
		goto af
	}
	F = c
	G = 42
	H = f
	goto b
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bj:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto am
	}
	e8 = m.G13
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, ct, e9)
	a = m.M
	if fa != 0 {
		goto bp
	}
	F = c
	G = 53
	H = f
	goto b
am:
	cu = Fn8735(m, be)
	a = m.M
	if cu != 0 {
		k = cu
		goto ai
	}
	F = c
	G = 53
	H = f
	goto b
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bk:
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cv {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cv + 1
bq:
	cw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cw + 1
br:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto an
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	L = bf
	cz = b + 96
	w = bg
	cA = 3
	goto bl
bh:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN + 1
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
bt:
	bi = 3
	bj = b + 96
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		o = ae
		y = ad
		ap = bj
		aq = bi
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		o = ae
		y = ad
		ap = bj
		aq = bi
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = ae
	y = ad
	ap = bj
	aq = bi
	goto C
bi:
	fg = m.G22
	if e == fg {
		goto ao
	}
	fh = m.G21
	if e == fh {
		goto ao
	}
	fi = m.G5
	if e != fi {
		goto bu
	}
ao:
	fj = m.G22
	cZ = base.B2i32(e == fj)
bv:
	if cZ == 0 {
		goto bw
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + 1
	h = e
d:
	fk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fl = m.G27
	if fk == fl {
		goto bx
	}
	z = 0
	c6 = -2147483641
	c7 = b + 96 | 4
	N = g
by:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	fm = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[358])))
	if A != 0 {
		goto bz
	}
	dk = z
	dl = h
	dm = N
	dn = p
bA:
	bn = 42
	bo = 0
	bp = dk
	bq = dl
	br = dm
	bs = dn
	goto ah
bu:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cW <= cX {
		cZ = cX
		goto bv
	}
	cY = 0
	O = 49
	P = cY
	Q = cY
	R = cW
	S = g
	T = p
	goto E
bw:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		c1 = 0
		O = 49
		P = c1
		Q = cV
		R = c1
		S = g
		T = p
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	if af == 1073741823 {
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		h = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = l
	goto d
bx:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c2 + 1
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c3 + 1
bC:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		goto ap
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	z = bm
	c6 = 8
	c7 = b + 96
	N = bl
	goto by
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c8 + 1
bD:
	c9 = m.Env.PyObject_Vectorcall(m, N, c7, c6, A)
	a = m.M
	if z == 0 {
		goto L
	}
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto L
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ar
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto as
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	if c9 != 0 {
		q = c
		r = f
		ah = c9
		goto g
	}
	ar = 0
	dk = ar
	dl = ar
	dm = ar
	dn = ar
	goto bA
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eB, b, d, eC, eD, br, eE, eF, eG, eH, bs, aE, eI, bt, eJ, eK int32
	var G, bu, bv, eL, bw, eM, aF, eN, Z, bx, by, eO, eP, eQ, bz, eR int32
	var bA, aG, eS, bB, eT, eU, H, bC, bD, eV, bE, eW, aH, eX, aa, bF int32
	var bG, eY, eZ, e0, bH, e1, bI, aI, e2, bJ, e3, e4, I, bK, bL, e5 int32
	var bM, e6, aJ, e7, ab, bN, bO, e8, e9, fa, bP, fb, bQ, aK, fc, bR int32
	var fd, fe, J, bS, bT, ff, fg, bU, aL, fh, bV, fi, fj, K, bW, bX int32
	var fk, fl, bY, aM, fm, bZ, fn, fo, L, b0, b1, fp, fq, b2, aN, fr int32
	var b3, fs, ft, N, b4, b5, fu, fv, b6, aO, fw, b7, fx, fy, O, b8 int32
	var b9, fz, ca, fA, aP, fB, ac, cb, cc, fC, fD, fE, cd, ce, cf, cg int32
	var o, fF, ch, fG, ci, fH, fI, e, cj, ck, fJ, cl, aQ, fK, cm, fL int32
	var fM, i, fN, cn, aR, fO, co, fP, fQ, h, fR, cp, aS, fS, cq, fT int32
	var fU, j, cr, cs, fV, ct, aT, fW, cu, fX, fY, p, fZ, cv, aU, f0 int32
	var cw, f1, f2, q, f3, f4, aV, aW, cx, cy, cz, cA, cB, cC, s, r int32
	var f5, t, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, aq, cV, cW, cX, cY, cZ, c0, c1, k, f6, c2, aX int32
	var f7, c3, f8, f9, P, Q, ga, gb, aY, aZ, c4, c5, c6, c7, R, c8 int32
	var c9, ad, da, db, dc, dd, de, df, dg, ar, dh, di, a0, a1, a2, as int32
	var a3, a4, a5, a6, dj, dk, l, gc, dl, a7, gd, dm, ge, gf, S, dn int32
	var do, dp, a8, gg, gh, a9, ba, dq, dr, ds, dt, T, du, ae, dv, dw int32
	var dx, dy, dz, dA, dB, dC, at, dD, dE, n, gi, dF, bb, gj, dG, gk int32
	var gl, U, dH, dI, af, gm, gn, bc, bd, dJ, dK, dL, dM, ag, dN, V int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, au, dW, dX, u, v, w, x, y int32
	var z, A, dY, dZ, ah, ai, aj, ak, al, am, av, aw, ax, ay, az, aA int32
	var d0, d1, B, C, D, E, F, d2, d3, d4, d5, d6, d7, d8, d9, c int32
	var gp, ea, eb, gq, f, gr, g, gs, gt, gu, gv, ec, gw, ed, be, ee int32
	var bf, bg, ef, eg, bh, eh, gx, an, ei, bi, bj, ej, gy, ek, bk, W int32
	var gz, gA, gB, aB, bl, el, bm, em, gC, en, bn, eo, gD, ep, ao, bo int32
	var gE, bp, aC, eq, er, aD, es, et, eu, gF, gG, X, ap, ev, ew, gH int32
	var gI, ex, ey, ez, eA, bq, Y int32
	eB = m.G0
	b = eB - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eC {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	default:
		Y = 0
	}
c:
	m.G0 = b + 48
	return Y
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8909(m, l0)
	a = m.M
	Y = bq
	goto c
a:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto az
	}
	ea = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+88))
	if eb != 0 {
		goto aA
	}
	f = 0
aB:
	gr = m.G18
	g = *(*int32)(unsafe.Add(a, uint32(gr)))
	if f == g {
		goto aC
	}
	gs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+84))
	if -1 < gt {
		goto l
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gu&64 == 0 {
		goto l
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(gv)+84))
	if -1 < ec {
		goto D
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if gw&64 == 0 {
		goto D
	}
	ed = 1
	if f == g {
		an = ed
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if be == 0 {
		goto aD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= ee {
		goto aE
	}
	ei = 0
aF:
	bp = ei
E:
	if bp == 0 {
		goto b
	}
aC:
	Fn9006(m, ea, b+16, b+44, b+40)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == 0 {
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto n
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eu + 48312
	gF = m.G6
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	X = m.Env.PyObject_CallFunction(m, gG, eu+27185, b)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X != 0 {
		goto aG
	}
	if ap == 0 {
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ev {
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ew
	if ew == 0 {
		ez = ap
		goto F
	}
b:
	eA = m.G1
	Fn8890(m, eA+98573, c, eA+2197)
	a = m.M
az:
	bq = 0
	goto k
i:
	if D == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if F == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if C == 0 {
		c = B
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		c = B
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = B
	goto a
G:
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		B = av
		C = ax
		D = ay
		E = az
		F = aA
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		B = av
		C = ax
		D = ay
		E = az
		F = aA
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	B = av
	C = ax
	D = ay
	E = az
	F = aA
	goto i
j:
	if ai == 0 {
		B = ah
		C = aj
		D = ak
		E = al
		F = am
		goto i
	}
	av = ah
	aw = ai
	ax = aj
	ay = ak
	az = al
	aA = am
	goto G
e:
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		ah = v
		ai = w
		aj = x
		ak = y
		al = z
		am = A
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		ah = v
		ai = w
		aj = x
		ak = y
		al = z
		am = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ah = v
	ai = w
	aj = x
	ak = y
	al = z
	am = A
	goto j
aH:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gn = m.G27
	if gm == gn {
		goto aI
	}
	ag = n
	dN = b + 20
	V = 0
	dO = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	dP = Fn8876(m, ag, dN, dO)
	a = m.M
	if V == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto r
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	dU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dU {
		goto I
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dV
	if dV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	if dP != 0 {
		goto aK
	}
	c = 738
	goto a
J:
	af = 0
	u = dH
	v = dI
	w = af
	x = af
	y = af
	z = af
	A = af
	goto e
s:
	gi = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[360])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if dG == 0 {
		goto aL
	}
	gk = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, bb, dF)
	a = m.M
	U = gk
aM:
	if U != 0 {
		goto aH
	}
	dH = n
	dI = 738
	goto J
aN:
	gg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gh = m.G27
	if gg == gh {
		goto aO
	}
	T = 0
	du = b + 20
	ae = l
	dv = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	dw = Fn8876(m, ae, du, dv)
	a = m.M
	if T == 0 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dx {
		goto t
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dy
	if dy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	dB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dB {
		goto L
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dC
	if dC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	if dw != 0 {
		goto aQ
	}
	c = 740
	goto a
M:
	a8 = 0
	av = dn
	aw = do
	ax = dp
	ay = a8
	az = a8
	aA = a8
	goto G
u:
	gc = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[361])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dm == 0 {
		goto aR
	}
	ge = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, a7, dl)
	a = m.M
	S = ge
aS:
	if S != 0 {
		goto aN
	}
	dn = 740
	do = l
	dp = 0
	goto M
N:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto O
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	if a0 == 0 {
		ah = a1
		ai = a2
		aj = a3
		ak = a4
		al = a5
		am = a6
		goto j
	}
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	goto e
v:
	f6 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[362])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if c3 == 0 {
		goto aT
	}
	f8 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, aX, c2)
	a = m.M
	P = f8
aU:
	if P != 0 {
		goto aV
	}
	Q = 0
	a0 = Q
	a1 = 742
	a2 = Q
	as = k
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	goto N
w:
	fF = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[363])))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if ci == 0 {
		goto aW
	}
	fH = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, o, ch)
	a = m.M
	e = fH
aX:
	if e != 0 {
		goto aY
	}
	dH = o
	dI = 750
	goto J
P:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		bq = ce
		goto k
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	bq = cg
	goto k
ay:
	if l2 != 0 {
		goto P
	}
	c = 750
	goto a
Q:
	fb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[364])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bR == 0 {
		goto aZ
	}
	fd = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, aK, bQ)
	a = m.M
	J = fd
a0:
	if J != 0 {
		goto a1
	}
	c = 744
	goto a
ax:
	if l2 != 0 {
		goto Q
	}
	c = 742
	goto a
R:
	e1 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[362])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bJ == 0 {
		goto a2
	}
	e3 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, aI, bI)
	a = m.M
	I = e3
a3:
	if I != 0 {
		goto a4
	}
	c = 741
	goto a
aw:
	if l2 != 0 {
		goto R
	}
	c = 740
	goto a
S:
	eR = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[361])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bB == 0 {
		goto a5
	}
	eT = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, aG, bA)
	a = m.M
	H = eT
a6:
	if H != 0 {
		goto a7
	}
	c = 739
	goto a
av:
	if l2 != 0 {
		goto S
	}
	c = 738
	goto a
au:
	eD = m.G5
	if l2 == eD {
		goto a8
	}
	br = 736
	if l2 == 0 {
		c = br
		goto a
	}
	eE = m.G1
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+36199)
	a = m.M
	c = br
	goto a
a8:
	eH = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[360])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bt == 0 {
		goto a9
	}
	eJ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, aE, bs)
	a = m.M
	G = eJ
ba:
	if G != 0 {
		goto bb
	}
	c = 737
	goto a
a9:
	eK = m.Env.PyObject_GetAttr(m, aE, bs)
	a = m.M
	G = eK
	goto ba
bb:
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	eL = m.G5
	if G == eL {
		goto S
	}
	bw = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[365])))
	aF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[366])))
	eN = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aF, eN)
	a = m.M
	if Z == 0 {
		goto bc
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bx {
		n = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bx + 1
	n = Z
	goto s
bc:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto U
	}
	eO = m.G13
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, by, eP)
	a = m.M
	if eQ != 0 {
		goto bd
	}
	c = 738
	goto a
U:
	bz = Fn8893(m, aF)
	a = m.M
	if bz != 0 {
		n = bz
		goto s
	}
	c = 738
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a5:
	eU = m.Env.PyObject_GetAttr(m, aG, bA)
	a = m.M
	H = eU
	goto a6
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	eV = m.G5
	if H == eV {
		goto R
	}
	bE = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[365])))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[367])))
	eX = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aH, eX)
	a = m.M
	if aa == 0 {
		goto be
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		l = aa
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bF + 1
	l = aa
	goto u
be:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto W
	}
	eY = m.G13
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, bG, eZ)
	a = m.M
	if e0 != 0 {
		goto bf
	}
	c = 740
	goto a
W:
	bH = Fn8893(m, aH)
	a = m.M
	if bH != 0 {
		l = bH
		goto u
	}
	c = 740
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a2:
	e4 = m.Env.PyObject_GetAttr(m, aI, bI)
	a = m.M
	I = e4
	goto a3
a4:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	e5 = m.G5
	if I == e5 {
		goto Q
	}
	bM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[365])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[368])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aJ, e7)
	a = m.M
	if ab == 0 {
		goto bg
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		k = ab
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN + 1
	k = ab
	goto v
bg:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto Y
	}
	e8 = m.G13
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bO, e9)
	a = m.M
	if fa != 0 {
		goto bh
	}
	c = 742
	goto a
Y:
	bP = Fn8893(m, aJ)
	a = m.M
	if bP != 0 {
		k = bP
		goto v
	}
	c = 742
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aZ:
	fe = m.Env.PyObject_GetAttr(m, aK, bQ)
	a = m.M
	J = fe
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	ff = m.G5
	if J != ff {
		goto f
	}
	fg = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[369])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if bV == 0 {
		goto bi
	}
	fi = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aL, bU)
	a = m.M
	K = fi
bj:
	if K != 0 {
		goto bk
	}
	c = 745
	goto a
f:
	ca = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[365])))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[370])))
	fB = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fA, aP, fB)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cb {
		o = ac
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb + 1
	o = ac
	goto w
bi:
	fj = m.Env.PyObject_GetAttr(m, aL, bU)
	a = m.M
	K = fj
	goto bj
bk:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		goto aa
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	fk = m.G5
	if K != fk {
		goto f
	}
	fl = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[371])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bZ == 0 {
		goto bm
	}
	fn = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, aM, bY)
	a = m.M
	L = fn
bn:
	if L != 0 {
		goto bo
	}
	c = 746
	goto a
bm:
	fo = m.Env.PyObject_GetAttr(m, aM, bY)
	a = m.M
	L = fo
	goto bn
bo:
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto ab
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	fp = m.G5
	if L != fp {
		goto f
	}
	fq = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[372])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if b3 == 0 {
		goto bp
	}
	fs = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aN, b2)
	a = m.M
	N = fs
bq:
	if N != 0 {
		goto br
	}
	c = 747
	goto a
bp:
	ft = m.Env.PyObject_GetAttr(m, aN, b2)
	a = m.M
	N = ft
	goto bq
br:
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto ac
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	fu = m.G5
	if N != fu {
		goto f
	}
	fv = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[373])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if b7 == 0 {
		goto bs
	}
	fx = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, aO, b6)
	a = m.M
	O = fx
bt:
	if O != 0 {
		goto bu
	}
	c = 748
	goto a
bs:
	fy = m.Env.PyObject_GetAttr(m, aO, b6)
	a = m.M
	O = fy
	goto bt
bu:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	fz = m.G5
	if O == fz {
		goto P
	}
	goto f
bl:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ae
	}
	fC = m.G13
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cc, fD)
	a = m.M
	if fE != 0 {
		goto bv
	}
	c = 750
	goto a
ae:
	cd = Fn8893(m, aP)
	a = m.M
	if cd != 0 {
		o = cd
		goto w
	}
	c = 750
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aW:
	fI = m.Env.PyObject_GetAttr(m, o, ch)
	a = m.M
	e = fI
	goto aX
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	fJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[364])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cm == 0 {
		goto bw
	}
	fL = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, aQ, cl)
	a = m.M
	i = fL
bx:
	if i != 0 {
		goto by
	}
	dn = 751
	do = e
	dp = 0
	goto M
bw:
	fM = m.Env.PyObject_GetAttr(m, aQ, cl)
	a = m.M
	i = fM
	goto bx
by:
	fN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[372])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if co == 0 {
		goto bz
	}
	fP = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aR, cn)
	a = m.M
	h = fP
bA:
	if h != 0 {
		goto bB
	}
	cr = 752
	cs = 0
bC:
	cY = cr
	cZ = cs
	c0 = 0
bD:
	c1 = 0
	u = i
	v = cY
	w = e
	x = c1
	y = cZ
	z = c0
	A = c1
	goto e
bz:
	fQ = m.Env.PyObject_GetAttr(m, aR, cn)
	a = m.M
	h = fQ
	goto bA
bE:
	fV = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[369])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cu == 0 {
		goto bF
	}
	fX = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, aT, ct)
	a = m.M
	p = fX
bG:
	if p != 0 {
		goto bH
	}
	cY = 754
	cZ = h
	c0 = j
	goto bD
bB:
	fR = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[371])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cq == 0 {
		goto bI
	}
	fT = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, aS, cp)
	a = m.M
	j = fT
bJ:
	if j != 0 {
		goto bE
	}
	cr = 753
	cs = h
	goto bC
bI:
	fU = m.Env.PyObject_GetAttr(m, aS, cp)
	a = m.M
	j = fU
	goto bJ
bF:
	fY = m.Env.PyObject_GetAttr(m, aT, ct)
	a = m.M
	p = fY
	goto bG
bH:
	fZ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[373])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cw == 0 {
		goto bK
	}
	f1 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, aU, cv)
	a = m.M
	q = f1
bL:
	if q != 0 {
		goto bM
	}
	u = i
	v = 755
	w = e
	x = 0
	y = h
	z = j
	A = p
	goto e
bK:
	f2 = m.Env.PyObject_GetAttr(m, aU, cv)
	a = m.M
	q = f2
	goto bL
bM:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G27
	if f3 == f4 {
		goto bN
	}
	cB = b + 16 | 4
	cC = -2147483648
	s = e
	r = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	f5 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[374])))
	if t == 0 {
		goto bP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
bQ:
	cE = m.Env.PyObject_Vectorcall(m, s, cB, cC, t)
	a = m.M
	if r == 0 {
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		goto x
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto ag
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	if cE != 0 {
		goto bR
	}
	c = 750
	goto a
bN:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cx {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cx + 1
bS:
	cy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cy + 1
bT:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	cB = b + 16
	cC = 1
	s = aV
	r = aW
	goto bO
bP:
	cX = 750
	if r == 0 {
		u = i
		v = cX
		w = s
		x = q
		y = h
		z = j
		A = p
		goto e
	}
	a0 = i
	a1 = cX
	a2 = s
	as = r
	a3 = q
	a4 = h
	a5 = j
	a6 = p
	goto N
bR:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Y = cE
	goto c
aT:
	f9 = m.Env.PyObject_GetAttr(m, aX, c2)
	a = m.M
	P = f9
	goto aU
aV:
	ga = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gb = m.G27
	if ga == gb {
		goto bU
	}
	R = 0
	c8 = b + 20
	c9 = -2147483647
	ad = k
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	da = Fn8876(m, ad, c8, c9)
	a = m.M
	if R == 0 {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto z
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dd {
		goto ao
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = de
	if de != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	df = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < df {
		goto ap
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dg
	if dg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	if da != 0 {
		goto bW
	}
	c = 742
	goto a
bU:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c4 + 1
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c5 + 1
bY:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	R = aZ
	c8 = b + 16
	c9 = 2
	ad = aY
	goto bV
bW:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = da
	goto c
aR:
	gf = m.Env.PyObject_GetAttr(m, a7, dl)
	a = m.M
	S = gf
	goto aS
aO:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dq + 1
bZ:
	dr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dr {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dr + 1
b0:
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	T = ba
	du = b + 16
	ae = a9
	dv = 2
	goto aP
aQ:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Y = dw
	goto c
aL:
	gl = m.Env.PyObject_GetAttr(m, bb, dF)
	a = m.M
	U = gl
	goto aM
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dJ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dJ + 1
b1:
	dK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dK {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dK + 1
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	ag = bc
	dN = b + 16
	V = bd
	dO = 2
	goto aJ
aK:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto C
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = dP
	goto c
aA:
	gq = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	f = gq
	goto aB
l:
	gE = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bp = gE
	goto E
D:
	if ec&67108864 == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bi {
		goto b3
	}
	bo = 0
at:
	bp = bo
	goto E
d:
	ei = an
	goto aF
aD:
	bh = f
b4:
	if bh == 0 {
		goto b5
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if eh != g {
		bh = eh
		goto b4
	}
	an = ed
	goto d
aE:
	bf = be + 16
	bg = ee + -1
b6:
	ef = *(*int32)(unsafe.Add(a, uint32(bf)))
	eg = base.B2i32(ef == g)
	if ef == g {
		an = eg
		goto d
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto b6
	}
	an = eg
	goto d
b5:
	gx = m.G15
	an = base.B2i32(g == gx)
	goto d
b3:
	bj = g + 16
	ej = bi
b7:
	gy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if f == gy {
		goto b8
	}
	ek = ej + -1
	if ek != 0 {
		bj = bj + 4
		ej = ek
		goto b7
	}
	bk = 0
b9:
	W = *(*int32)(unsafe.Add(a, uint32(g+16+bk<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+84))
	if -1 < gA {
		goto g
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if gB&64 == 0 {
		goto g
	}
	aB = 1
	if f == W {
		ao = aB
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bl == 0 {
		goto ca
	}
	el = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if el < 1 {
		goto g
	}
	bm = bl + 16
	em = el
cb:
	gC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gC == W {
		ao = aB
		goto h
	}
	en = em + -1
	if en == 0 {
		goto g
	}
	bm = bm + 4
	em = en
	goto cb
b8:
	bo = 1
	goto at
h:
	bo = ao
	goto at
cc:
	ao = 0
	goto h
g:
	ep = bk + 1
	if ep != bi {
		bk = ep
		goto b9
	}
	goto cc
ca:
	bn = f
cd:
	if bn == 0 {
		goto ce
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if eo != W {
		bn = eo
		goto cd
	}
	ao = aB
	goto h
ce:
	gD = m.G15
	if W == gD {
		ao = aB
		goto h
	}
	goto g
F:
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	goto b
aG:
	m.Env.PyException_SetCause(m, X, ap)
	a = m.M
	gH = m.G6
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	m.Env.PyErr_SetObject(m, gI, X)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto b
	}
	ez = X
	goto F
}
func Fn9989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, aS, dJ, W, aT, at, aU, au, aV, av, dK, dL, aw, aW, ax int32
	var aX, X, dM, dN, dO, ay, dP, dQ, aY, az, aA, aZ, dR, a0, a1, aB int32
	var A, B, dS, dT, dU, dV, a2, c, g, Y, a3, dW, aC, dX, N, a4 int32
	var a5, dY, dZ, d0, a6, i, d1, d2, aD, aE, a7, a8, a9, ba, C, bb int32
	var O, bc, d3, bd, d4, be, bf, bg, bh, p, d5, bi, bj, u, d6, bk int32
	var bl, bm, d, d7, bn, bo, v, bp, bq, br, Z, d8, w, bs, d9, aa int32
	var aF, bt, bu, bv, bw, P, D, bx, by, aG, ab, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, Q, ea, aH, x, eb, bI, aI, bJ, aJ, bK, ec, ac int32
	var e, f, bL, ed, bM, aK, ee, ef, ad, bN, bO, bP, bQ, bR, aL, bS int32
	var eg, bT, bU, eh, ei, ej, ek, el, bV, aM, em, bW, q, en, bX, eo int32
	var bY, ep, eq, bZ, er, es, et, eu, b0, b1, b2, b3, b4, ev, ew, j int32
	var y, ex, b5, ey, b6, ez, eA, z, eB, eC, ae, aN, b7, b8, b9, ca int32
	var cb, af, cc, R, eD, r, cd, E, ce, cf, cg, ch, ci, cj, ck, aO int32
	var S, cl, cm, eE, eF, cn, co, eG, eH, k, eI, cp, eJ, eK, cq, eL int32
	var eM, eN, eO, cr, cs, ct, cu, cv, F, cw, ag, cx, cy, cz, cA, cB int32
	var cC, eP, cD, eQ, cE, eR, eS, eT, cF, eU, eV, eW, eX, G, cG, cH int32
	var cI, cJ, aP, cK, cL, T, s, t, l, n, H, cM, ah, cN, cO, cP int32
	var cQ, cR, cS, cT, ai, cU, cV, cW, I, J, K, L, eY, cX, eZ, e0 int32
	var e1, cY, e2, e3, e4, e5, h, cZ, c0, c1, c2, e6, e7, e8, e9, fa int32
	var aQ, c3, c4, fb, aR, c5, aj, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, ak, dj, dk, dl, dm, dn, do, dp, dq, dr, al, ds int32
	var dt, am, du, dv, an, dw, dx, dy, o, ao, dz, dA, ap, dB, dC, U int32
	var aq, fc, fd, fe, ar, dD, dE, as, dF, dG, dH, V int32
	var ff int64
	_, _ = dO, fe
	dI = m.G0
	b = dI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aS = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	ff = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	if l3 == 0 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto K
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto L
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 16273
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27185
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, X+122245, b)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dH = m.G1
	Fn9830(m, dH+16249, 370, dH+2063)
	a = m.M
	V = 0
i:
	m.G0 = b + 96
	return V
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto h
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 16273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27185
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aq+122245, b+32)
	a = m.M
	goto g
au:
	U = A + 2
	goto c
av:
	U = A + 3
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a3 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[377])))
	aC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[378])))
	dX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aC, dX)
	a = m.M
	if N == Y {
		goto aw
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		i = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a4 + 1
	i = N
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d2 = m.G27
	if d1 == d2 {
		goto ax
	}
	C = 0
	bb = b + 76
	O = i
	bc = -2147483646
ay:
	d3 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	bd = 0
	d4 = Fn9827(m, O, bb, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	if C == bd {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		goto k
	}
	d5 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[379])))
	u = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if u == 0 {
		goto az
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d6)+136))
	if bk != 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		d = u
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bl + 1
	d = u
O:
	d7 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[380])))
	v = m.Env.X_PyType_Lookup(m, bn, bo)
	a = m.M
	if v == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+136))
	if bq != 0 {
		goto aC
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	w = v
	bs = bp
aE:
	d9 = m.G27
	if bs == d9 {
		goto aF
	}
	P = w
	D = 0
	bx = b + 76
	by = -2147483648
aG:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	ab = Fn9827(m, P, bx, by, aG)
	a = m.M
	if D == aG {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	if ab == bD {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aH = ea
aH:
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	if x == 0 {
		goto aI
	}
	eb = m.G5
	if x != eb {
		goto aJ
	}
aI:
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bI != 0 {
		aH = bI
		goto aH
	}
	aI = 0
	ac = aI
	e = aI
	f = aI
aK:
	bL = 0
	ed = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	switch ed + 1 {
	case 0:
		l = bL
		n = bL
		H = 372
		goto d
	case 1:
		goto aL
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aM:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, ef, b+72, int32(-2147483647), aK)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if ad != 0 {
		goto aN
	}
	s = aK
	t = 373
b:
	l = 0
	n = s
	H = t
d:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == cM {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	if n == cP {
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto s
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto t
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto u
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	if cV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	cW = m.G1
	Fn9830(m, cW+16249, H, cW+2063)
	a = m.M
	Fn9964(m, Q, b+92, b+88, b+84)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if L == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eY)+64))
	if cX != 0 {
		goto aO
	}
	eZ = m.Env.PyObject_Call(m, d, L, int32(0))
	a = m.M
	h = eZ
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if h == 0 {
		goto v
	}
	e6 = m.G22
	if h == e6 {
		goto W
	}
	e7 = m.G21
	if h == e7 {
		goto W
	}
	e8 = m.G5
	if h != e8 {
		goto aP
	}
W:
	e9 = m.G22
	aQ = base.B2i32(h == e9)
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c3 {
		goto X
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if aQ < 0 {
		goto v
	}
	if aQ != 0 {
		goto aR
	}
	fb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9835(m, fb, I, J, K)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ac
	if aj == 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto w
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c8 {
		goto x
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c9
	if c9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ds {
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dt
	if dt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto z
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	dy = m.G1
	Fn9830(m, dy+16249, 371, dy+2063)
	a = m.M
	o = 0
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto A
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		V = o
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		V = o
		goto i
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		V = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	V = o
	goto i
Y:
	aY = (2 - l2) & 3
	if aY == 0 {
		aB = l2
		goto aS
	}
	az = l2
	aA = b + 64 + l2<<2
	aZ = aY
aT:
	dR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dR == 0 {
		U = az
		goto c
	}
	a0 = az + 1
	a1 = aZ + -1
	if a1 != 0 {
		az = a0
		aA = aA + 4
		aZ = a1
		goto aT
	}
	aB = a0
aS:
	if uint32(l2+1) < 3 {
		goto j
	}
	A = aB
	B = b + 64 + aB<<2
aU:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		U = A
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dT != 0 {
		goto aV
	}
	U = A + 1
	goto c
ar:
	ay = 0
	dP = m.G1
	dQ = Fn9948(m, l3, aT, b+72, ay, b+64, l2, W, dP+16273, ay)
	a = m.M
	if dQ < ay {
		goto g
	}
	goto Y
K:
	if l2 != 2 {
		goto at
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto j
L:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = 0
	dK = m.G1
	dL = Fn9948(m, l3, aT, b+72, av, b+64, l2, W, dK+16273, av)
	a = m.M
	if dL < av {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto Y
as:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aU + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto L
aV:
	dU = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dU == 0 {
		goto au
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dV == 0 {
		goto av
	}
	a2 = A + 4
	if a2 != 2 {
		A = a2
		B = B + 16
		goto aU
	}
	goto j
aw:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto a0
	}
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, a5, dZ)
	a = m.M
	if d0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	a6 = Fn9836(m, aC)
	a = m.M
	if a6 == 0 {
		goto a
	}
	i = a6
	goto M
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
a1:
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
a2:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto Z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	C = aE
	bb = b + 72
	O = aD
	bc = 3
	goto ay
f:
	s = 0
	t = T
	goto b
l:
	aP = 376
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		T = aP
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		T = aP
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = 0
	t = aP
	goto b
m:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ac
	if ag == 0 {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	eP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[382])))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eQ)+64))
	if cE != 0 {
		goto a3
	}
	eR = m.Env.PyObject_Call(m, d, cD, int32(0))
	a = m.M
	G = eR
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if G == 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		o = F
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		o = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	o = F
	goto e
ac:
	eI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eI)+64))
	if cp == 0 {
		goto a4
	}
	eJ = m.G1
	eK = m.Env.Py_EnterRecursiveCall(m, eJ+12537)
	a = m.M
	if eK != 0 {
		goto l
	}
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, g, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		ct = cq
		goto ad
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto l
	}
	eM = m.G1
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetString(m, eO, eM+50997)
	a = m.M
	goto l
az:
	eG = m.G4
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetObject(m, eH, bj)
	a = m.M
	goto a
aA:
	bm = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, u, p, bi)
	a = m.M
	if bm == 0 {
		goto a
	}
	d = bm
	goto O
q:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
aB:
	eE = m.G4
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetObject(m, eF, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto q
aC:
	Z = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, v, p, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if Z == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	w = Z
	bs = d8
	goto aE
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bt + 1
a5:
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ae
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	P = aa
	D = aF
	bx = b + 72
	by = 1
	goto aG
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ + 1
a7:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
a8:
	ec = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ac = x
	e = aJ
	f = ec
	goto aK
aL:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if bS&100663296 == 0 {
		goto a9
	}
	eg = m.G29
	if aL != eg {
		goto ba
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
bb:
	k = c
	goto ac
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bP {
		goto af
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bQ
	if bQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		F = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	F = c
	goto m
a9:
	if bS&536870912 == 0 {
		goto bc
	}
	eh = m.G5
	if c != eh {
		goto bd
	}
	ei = m.G1
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+61584)
	a = m.M
be:
	s = 0
	t = 378
	goto b
ba:
	bU = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bU != 0 {
		k = bU
		goto ac
	}
	T = 376
	goto f
bc:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[383])))
	j = Fn9819(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	y = 380
	if j == 0 {
		T = y
		goto f
	}
	ex = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[384])))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if b6 == 0 {
		goto bf
	}
	ez = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, g, b5)
	a = m.M
	z = ez
bg:
	if z == 0 {
		T = y
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eC = m.G27
	if eB == eC {
		goto bh
	}
	cb = -2147483648
	af = 0
	cc = b + 76
	R = j
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	eD = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		l = af
		n = z
		H = y
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cd + 1
bj:
	E = m.Env.PyObject_Vectorcall(m, R, cc, cb, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	Fn9801(m, af)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto ah
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto ai
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	if E == aO {
		l = ci
		n = aO
		H = y
		goto d
	}
	S = 0
	Fn9867(m, E, S, S)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		s = S
		t = y
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		s = S
		t = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = S
	t = y
	goto b
aj:
	en = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[386])))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	if bY == 0 {
		goto bk
	}
	ep = m.G1
	eq = m.Env.Py_EnterRecursiveCall(m, ep+12537)
	a = m.M
	if eq != 0 {
		goto ak
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, g, bX, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		b2 = bZ
		goto al
	}
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er != 0 {
		goto ak
	}
	es = m.G1
	et = m.G16
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetString(m, eu, es+50997)
	a = m.M
ak:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	l = q
	n = b0
	H = 378
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	em = m.G9
	bW = Fn9827(m, em, b+76, -2147483647, aM)
	a = m.M
	if bW != 0 {
		q = bW
		goto aj
	}
	s = aM
	t = 378
	goto b
bd:
	el = m.G9
	if aL != el {
		goto bl
	}
	bV = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bV != 0 {
		q = bV
		goto aj
	}
	goto be
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto am
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	F = b2
	goto m
bk:
	b1 = m.Env.PyObject_Call(m, g, bX, q)
	a = m.M
	if b1 != 0 {
		b2 = b1
		goto al
	}
	l = q
	n = 0
	H = 378
	goto d
bf:
	eA = m.Env.PyObject_GetAttr(m, g, b5)
	a = m.M
	z = eA
	goto bg
bh:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b7 + 1
bm:
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto an
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	cb = 1
	af = aN
	cc = b + 72
	R = ae
	goto bi
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto ao
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	F = ct
	goto m
a4:
	cr = 0
	cs = m.Env.PyObject_Call(m, g, k, cr)
	a = m.M
	if cs == cr {
		goto l
	}
	ct = cs
	goto ad
a3:
	eS = m.G1
	eT = m.Env.Py_EnterRecursiveCall(m, eS+12537)
	a = m.M
	if eT != 0 {
		goto ap
	}
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, d, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		G = cF
		goto aa
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto ap
	}
	eV = m.G1
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+50997)
	a = m.M
ap:
	G = 0
	goto aa
aR:
	if I == 0 {
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = df
	if df != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if K == 0 {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dg {
		goto G
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	di = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = ac
	if ak == 0 {
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dj {
		goto H
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk
	if dk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto I
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		o = dp
		goto e
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	o = dr
	goto e
aO:
	e0 = m.G1
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+12537)
	a = m.M
	if e1 != 0 {
		goto aq
	}
	cY = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, d, L, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cY != 0 {
		h = cY
		goto T
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		goto aq
	}
	e3 = m.G1
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+50997)
	a = m.M
aq:
	h = 0
	goto T
aP:
	fa = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aQ = fa
	goto aQ
}
func Fn11065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, eT, b, eU, bm, bn, b3, eV, eW, H, aU, eX, eY, eZ, aV, b4 int32
	var n, aW, bo, e0, e1, e2, y, aX, aY, e3, e4, e5, b5, b6, b7, e6 int32
	var b8, e7, d, am, c, an, b9, ca, cb, cc, e8, e9, I, cd, fa, fb int32
	var e, ao, ce, cf, bp, fc, cg, bq, fd, fe, br, ch, ci, cj, ff, fg int32
	var Z, ap, ck, cl, bs, bt, cm, cn, z, aZ, a0, J, s, co, cp, cq int32
	var cr, cs, fh, fi, fj, fk, ct, cu, cv, cw, cx, cy, cz, fl, fm, aa int32
	var aq, cA, cB, bu, bv, cC, cD, A, a1, a2, K, bw, cE, cF, cG, cH int32
	var cI, fn, cJ, fo, cK, fp, fq, u, cL, fr, cM, fs, cN, ft, fu, B int32
	var cO, cP, cQ, cR, cS, fv, fw, fx, fy, fz, cT, fA, fB, r, cU, cV int32
	var cW, cX, fC, fD, cY, cZ, c0, c1, a3, c2, fE, c3, fF, bx, a4, a5 int32
	var a6, c4, o, a7, ar, c5, q, L, fG, fH, c6, fI, by, c7, bz, c8 int32
	var c9, bA, a8, bB, da, fJ, fK, fL, db, dc, dd, fM, de, fN, df, fO int32
	var fP, v, fQ, dg, fR, dh, fS, fT, p, bC, a9, di, dj, bD, fU, bE int32
	var dk, dl, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, as, f6, N int32
	var bF, dm, dn, f7, f8, f9, do, ab, dp, dq, at, ga, gb, au, dr, ds int32
	var dt, du, dv, dw, dx, t, dy, dz, dA, av, gc, bG, O, gd, dB, bH int32
	var dC, bI, dD, ge, P, Q, R, dE, gf, bJ, gg, aw, dF, dG, gh, gi int32
	var gj, dH, bK, dI, w, dJ, dK, dL, dM, gk, gl, gm, gn, f, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, gp, gq, ac, ad, dY, dZ, bL int32
	var bM, d0, d1, ba, S, ax, bb, ae, d2, d3, gr, d4, d5, bN, bO, gs int32
	var gt, gu, gv, d6, bP, d7, d8, bQ, d9, ea, eb, gw, ec, bR, bS, bT int32
	var bU, bV, bW, ed, ee, bX, bY, bZ, b0, ef, eg, eh, ei, ej, ek, T int32
	var U, af, V, W, X, Y, el, em, ay, az, aA, aB, aC, aD, ag, ah int32
	var ai, aj, ak, al, en, eo, ep, eq, er, es, et, eu, g, h, i, j int32
	var k, l, bc, ev, ew, aE, aF, aG, aH, aI, aJ, aK, ex, ey, b1, ez int32
	var eA, eB, eC, bd, eD, eE, eF, be, bf, bg, bh, bi, bj, bk, aL, aM int32
	var aN, aO, aP, aQ, aR, eG, eH, C, D, E, x, F, G, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, bl, eQ, eR, eS, aS, aT int32
	var gx int64
	_, _, _ = eZ, e5, fz
	b2 = 0
	eT = m.G0
	b = eT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b2
	eU = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(eU)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gx
	if l3 == b2 {
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto b
	}
	if bm == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 43193
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY + 122704
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aY+122245, b+16)
	a = m.M
b:
	eS = m.G1
	Fn11008(m, eS+43176, 72, eS+2726)
	a = m.M
	aS = 0
	aT = b
e:
	m.G0 = aT + 112
	return aS
c:
	if D == 0 {
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto j
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if F == 0 {
		goto k
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eK {
		goto k
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eL
	if eL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eM {
		goto l
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eN
	if eN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto m
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+76))
	if bl == 0 {
		aS = E
		aT = x
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eQ {
		aS = E
		aT = x
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eR
	if eR != 0 {
		aS = E
		aT = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aS = E
	aT = x
	goto e
n:
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eG {
		C = aL
		D = aM
		E = aN
		x = aO
		F = aP
		G = aR
		goto c
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eH
	if eH != 0 {
		C = aL
		D = aM
		E = aN
		x = aO
		F = aP
		G = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	C = aL
	D = aM
	E = aN
	x = aO
	F = aP
	G = aR
	goto c
o:
	if bj == 0 {
		C = be
		D = bf
		E = bg
		x = bh
		F = bi
		G = bk
		goto c
	}
	aL = be
	aM = bf
	aN = bg
	aO = bh
	aP = bi
	aQ = bj
	aR = bk
	goto n
H:
	bd = *(*int32)(unsafe.Add(a, uint32(b1)+100))
	if bd == 0 {
		goto p
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eD {
		goto p
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eE
	if eE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
p:
	eF = m.G1
	Fn11008(m, eF+43176, eB, eF+2726)
	a = m.M
	be = ex
	bf = ey
	bg = 0
	bh = b1
	bi = ez
	bj = eA
	bk = eC
	goto o
d:
	ex = aE
	ey = aF
	b1 = aG
	ez = aH
	eA = aI
	eB = aJ
	eC = aK
	goto H
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == 0 {
		aE = g
		aF = h
		aG = b
		aH = i
		aI = j
		aJ = k
		aK = l
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ev {
		aE = g
		aF = h
		aG = b
		aH = i
		aI = j
		aJ = k
		aK = l
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ew
	if ew != 0 {
		aE = g
		aF = h
		aG = b
		aH = i
		aI = j
		aJ = k
		aK = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aE = g
	aF = h
	aG = b
	aH = i
	aI = j
	aJ = k
	aK = l
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	b7 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[388])))
	b8 = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[389])))
	d = Fn11005(m, y, e7)
	a = m.M
	if d == b8 {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	if am == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	c = Fn11005(m, y, e6)
	a = m.M
	if c == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	if an == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto J
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	cc = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[391])))
	I = Fn11004(m, e9, b+88, 1)
	a = m.M
	if I != 0 {
		goto as
	}
	cd = 0
	g = cb
	h = c
	i = cd
	j = d
	k = 75
	l = cd
	goto a
at:
	if H == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
s:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	bo = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[392])))
	y = Fn11004(m, e2, b+88, 2)
	a = m.M
	if y != 0 {
		goto ar
	}
	aX = 0
	g = aW
	h = aX
	i = aX
	j = aX
	k = 73
	l = aX
	goto a
F:
	if l2 != 1 {
		goto aq
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	n = aV
	goto s
G:
	eV = m.G1
	eW = Fn11049(m, l3, l1+l2<<2, b+88, b+76, l2, bm, eV+43193)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eW < 0 {
		goto at
	}
	if l2 != 0 {
		n = H
		goto s
	}
	if H != 0 {
		n = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 43193
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 122704
	eX = m.G10
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aU+122245, b+48)
	a = m.M
	goto b
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	goto G
K:
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	g = ep
	h = eq
	i = er
	j = d
	k = es
	l = et
	goto a
f:
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		g = ag
		h = ah
		i = ai
		j = d
		k = aj
		l = ak
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		g = ag
		h = ah
		i = ai
		j = d
		k = aj
		l = ak
		goto a
	}
	ep = ag
	eq = ah
	er = ai
	es = aj
	et = ak
	eu = al
	goto K
g:
	if aD == 0 {
		g = ay
		h = az
		i = aA
		j = d
		k = aB
		l = aC
		goto a
	}
	ag = ay
	ah = az
	ai = aA
	aj = aB
	ak = aC
	al = aD
	goto f
h:
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		ay = T
		az = U
		aA = V
		aB = W
		aC = X
		aD = Y
		goto g
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		ay = T
		az = U
		aA = V
		aB = W
		aC = X
		aD = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	if Y != 0 {
		ag = T
		ah = U
		ai = V
		aj = W
		ak = X
		al = Y
		goto f
	}
	g = T
	h = U
	i = V
	j = d
	k = W
	l = X
	goto a
L:
	ek = 0
	T = ek
	U = ef
	af = eg
	V = eh
	W = ei
	X = ej
	Y = ek
	goto h
t:
	ef = bX
	eg = bY
	eh = bZ
	ei = b0
	ej = 0
	goto L
I:
	bX = 0
	bY = y
	bZ = b8
	b0 = 73
	goto t
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[390])))
	e = Fn11005(m, I, fb)
	a = m.M
	if e == 0 {
		bX = c
		bY = I
		bZ = 0
		b0 = 75
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
	if ao == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	fc = m.Env.PyObject_IsInstance(m, n, e)
	a = m.M
	switch fc + 1 {
	case 0:
		g = bp
		h = c
		i = e
		j = d
		k = 77
		l = bp
		goto a
	case 1:
		goto aw
	default:
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cg + 1
ax:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	br = m.Env.PyObject_VectorcallMethod(m, fe, b+88, int32(-2147483647), bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto N
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if br != 0 {
		ec = br
		goto O
	}
	g = bq
	h = c
	i = e
	j = d
	k = 78
	l = 0
	goto a
P:
	ag = ed
	ah = c
	ai = e
	aj = ee
	ak = 0
	al = B
	goto f
Q:
	if bT == 0 {
		ay = bS
		az = c
		aA = e
		aB = bU
		aC = bV
		aD = bW
		goto g
	}
	T = bS
	U = c
	af = bT
	V = e
	W = bU
	X = bV
	Y = bW
	goto h
O:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	aL = bR
	aM = c
	aN = ec
	aO = b
	aP = e
	aQ = d
	aR = bR
	goto n
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = m.G27
	if ff == fg {
		goto az
	}
	z = 0
	aZ = b + 92
	a0 = -2147483647
	J = c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	s = Fn11029(m, J, aZ, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if z == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	if s != 0 {
		goto aA
	}
	ex = 0
	ey = c
	b1 = b
	ez = e
	eA = d
	eB = 79
	eC = cs
	goto H
az:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck + 1
aB:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	bs = 2
	bt = b + 88
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		z = ap
		aZ = bt
		a0 = bs
		J = Z
		goto v
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		z = ap
		aZ = bt
		a0 = bs
		J = Z
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ap
	aZ = bt
	a0 = bs
	J = Z
	goto v
aA:
	fh = m.G22
	if s == fh {
		goto S
	}
	fi = m.G21
	if s == fi {
		goto S
	}
	fj = m.G5
	if s != fj {
		goto aD
	}
S:
	fk = m.G22
	cw = base.B2i32(s == fk)
aE:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto T
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if cw == 0 {
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
aG:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = m.G27
	if fl == fm {
		goto aH
	}
	A = 0
	a1 = b + 92
	a2 = -2147483647
	K = d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bw = Fn11029(m, K, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	if A == 0 {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if bw != 0 {
		ec = bw
		goto O
	}
	g = cG
	h = c
	i = e
	j = d
	k = 80
	l = 0
	goto a
aD:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ct <= cu {
		cw = cu
		goto aE
	}
	cv = 0
	bS = cv
	bT = s
	bU = 79
	bV = cv
	bW = ct
	goto Q
aF:
	fn = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[394])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cK == 0 {
		goto aI
	}
	fp = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, n, cJ)
	a = m.M
	u = fp
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto aK
	}
	cL = 0
	g = cL
	h = c
	i = e
	j = d
	k = 83
	l = cL
	goto a
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA + 1
aL:
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
aM:
	bu = 2
	bv = b + 88
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		A = aa
		a1 = bv
		a2 = bu
		K = aq
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		A = aa
		a1 = bv
		a2 = bu
		K = aq
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = aa
	a1 = bv
	a2 = bu
	K = aq
	goto x
aI:
	fq = m.Env.PyObject_GetAttr(m, n, cJ)
	a = m.M
	u = fq
	goto aJ
aK:
	fr = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[395])))
	fs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cN == 0 {
		goto aN
	}
	ft = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, u, cM)
	a = m.M
	B = ft
aO:
	if B != 0 {
		goto aP
	}
	bX = c
	bY = u
	bZ = e
	b0 = 83
	goto t
aN:
	fu = m.Env.PyObject_GetAttr(m, u, cM)
	a = m.M
	B = fu
	goto aO
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if cR == 0 {
		goto aQ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cS != 0 {
		goto aR
	}
aQ:
	fv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	fw = m.G1
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, fw+64768, b)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	ed = cT
	ee = 83
	goto P
aR:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[396])))
	r = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, B, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	cU = 83
	if r == 0 {
		ed = 0
		ee = cU
		goto P
	}
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	cX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = m.G28
	if cX == fC {
		goto aS
	}
	fD = m.G29
	if cX != fD {
		goto aT
	}
aS:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if cY <= 1073741823 {
		goto aU
	}
	o = r
	a7 = 0
	ar = 0
z:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	q = c5
	L = a7
aV:
	if ar != 0 {
		goto aW
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fH = m.G28
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fG != fH {
		goto aX
	}
	if c6 <= L {
		goto i
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(fI+L<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if c7 < 1073741824 {
		c9 = c7
		bA = by
		goto X
	}
	a8 = by
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	t = a8
	dy = L + 1
aY:
	if q == 0 {
		goto A
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bG = gc
aZ:
	O = *(*int32)(unsafe.Add(a, uint32(bG)))
	if O == 0 {
		goto a0
	}
	gd = m.G5
	if O != gd {
		goto a1
	}
a0:
	dB = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if dB != 0 {
		bG = dB
		goto aZ
	}
	bH = 0
	P = bH
	Q = bH
	R = bH
a2:
	dE = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[397])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[398])))
	gg = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bJ, gg)
	a = m.M
	if aw == 0 {
		goto a3
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	w = aw
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+52))
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+56))
	if dL == 0 {
		goto Z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM == 0 {
		goto Z
	}
	gk = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, w, t)
	a = m.M
	f = gk
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f != 0 {
		goto a6
	}
	bN = w
ab:
	Fn10998(m, bN)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10998(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	gt = m.G39
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = Fn11071(m, av, gu)
	a = m.M
	if gv == bO {
		goto ac
	}
	d6 = m.G1
	Fn11008(m, d6+43176, 85, d6+2726)
	a = m.M
	Fn11072(m, av, b+104, b+108, b+100)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d7 {
		goto ad
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = d8
	if d8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d9 {
		goto ae
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ea
	if ea != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ae:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	gw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10998(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	Fn11073(m, av, Q, P, R)
	a = m.M
	q = t
	L = dy
	goto aV
af:
	if 1073741823 < bx {
		o = a4
		a7 = a5
		ar = a6
		goto z
	}
	c4 = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		o = a4
		a7 = a5
		ar = a6
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = a4
	a7 = a5
	ar = a6
	goto z
aT:
	c1 = 0
	a3 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a3 != 0 {
		goto a7
	}
	c2 = 0
	T = c2
	U = c
	af = r
	V = e
	W = 83
	X = c1
	Y = c2
	goto h
aU:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	c0 = 0
	bx = cZ
	a4 = r
	a5 = c0
	a6 = c0
	goto af
a7:
	fE = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	if c3 == 0 {
		T = 0
		U = c
		af = r
		V = e
		W = 83
		X = c1
		Y = a3
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = fF
	a4 = a3
	a5 = -1
	a6 = c3
	goto af
ac:
	Fn11073(m, av, Q, P, R)
	a = m.M
	ay = 0
	az = c
	aA = e
	aB = 85
	aC = t
	aD = o
	goto g
i:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	fM = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[394])))
	fN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if df == dd {
		goto a8
	}
	fO = m.T0[df].(func(*base.Module, int32, int32) int32)(m, n, de)
	a = m.M
	v = fO
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	if v != 0 {
		goto ba
	}
	aE = 0
	aF = c
	aG = b
	aH = e
	aI = d
	aJ = 90
	aK = q
	goto d
aW:
	bB = m.T0[ar].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	if bB != 0 {
		t = bB
		dy = L
		goto aY
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto i
	}
	fJ = m.G18
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = Fn11066(m, da, fK)
	a = m.M
	if fL != 0 {
		goto bb
	}
	ag = 0
	ah = c
	ai = e
	aj = cU
	ak = q
	al = o
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(bA))) = c9 + 1
	a8 = bA
	goto Y
aX:
	if c6 <= L {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+16+L<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c8 {
		a8 = bz
		goto Y
	}
	c9 = c8
	bA = bz
	goto X
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
a8:
	fP = m.Env.PyObject_GetAttr(m, n, de)
	a = m.M
	v = fP
	goto a9
ba:
	fQ = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[399])))
	fR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dh == 0 {
		goto bc
	}
	fS = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, v, dg)
	a = m.M
	p = fS
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	bC = 0
	a9 = 90
	if p == bC {
		g = bC
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto ah
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fU = m.G26
	if bD != fU {
		goto be
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		dl = bE
		goto bf
	}
	dk = bE + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	dl = dk
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	N = p
	bF = dl
bg:
	if 1073741823 < bF {
		goto ai
	}
	dm = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dm
	if dm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	dn = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	f9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	do = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ab = Fn11067(m, b+88, 3, f9+42, do<<25>>31+int32(uint32(do)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	if ab == 0 {
		g = bC
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	au = Fn11029(m, gb, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	if au == dt {
		g = at
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	Fn11068(m, au)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < du {
		g = at
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dv
	dw = 0
	dx = 90
	if dv != 0 {
		g = dw
		h = c
		i = e
		j = d
		k = dx
		l = q
		goto a
	}
	ep = dw
	eq = c
	er = e
	es = dx
	et = q
	eu = au
	goto K
bc:
	fT = m.Env.PyObject_GetAttr(m, v, dg)
	a = m.M
	p = fT
	goto bd
be:
	fV = m.G24
	if bD != fV {
		goto bh
	}
	fW = m.G24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+44))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	as = fY
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if as != 0 {
		goto bi
	}
	ef = c
	eg = p
	eh = e
	ei = 90
	ej = q
	goto L
bh:
	fZ = m.G25
	if bD == fZ {
		f0 = m.G25
		f1 = *(*int32)(unsafe.Add(a, uint32(f0)+44))
		f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		as = f2
		goto al
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[402])))
	f5 = m.Env.PyObject_Format(m, p, f4)
	a = m.M
	as = f5
	goto al
bi:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)))
	N = as
	bF = f6
	goto bg
a1:
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dC + 1
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dD + 1
bk:
	ge = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	Q = bI
	R = ge
	goto a2
a3:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto am
	}
	gh = m.G13
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dG, gi)
	a = m.M
	if gj != 0 {
		goto bl
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	bN = dH
	goto ab
am:
	bK = Fn11014(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	dI = 0
	if bK == dI {
		bN = dI
		goto ab
	}
	w = bK
	goto a5
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
Z:
	if dK == 0 {
		goto bm
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	if gl != 0 {
		gm = Fn11069(m, w, t)
		a = m.M
		f = gm
		goto aa
	}
bm:
	gn = Fn11070(m, w, t)
	a = m.M
	f = gn
	goto aa
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	if Q == dP {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		goto C
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gq = m.G27
	if gp != gq {
		ba = -2147483647
		S = f
		ax = dW
		bb = b + 92
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY + 1
bo:
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bL = 2
	bM = b + 88
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		ba = bL
		S = ad
		ax = ac
		bb = bM
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		ba = bL
		S = ad
		ax = ac
		bb = bM
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ba = bL
	S = ad
	ax = ac
	bb = bM
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ae = Fn11029(m, S, bb, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	Fn10998(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ae == 0 {
		gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
		bS = f
		bT = gr
		bU = 88
		bV = t
		bW = o
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		be = f
		bf = c
		bg = ae
		bh = b
		bi = e
		bj = d
		bk = t
		goto o
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		be = f
		bf = c
		bg = ae
		bh = b
		bi = e
		bj = d
		bk = t
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if d != 0 {
		aL = f
		aM = c
		aN = ae
		aO = b
		aP = e
		aQ = d
		aR = t
		goto n
	}
	C = f
	D = c
	E = ae
	x = b
	F = e
	G = t
	goto c
	goto ac
}

//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p81"
	"unsafe"
)

func Fn370(m *base.Module) int32 {
	a := m.M
	var W, b, r, s, j, t, g, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, u, v, w, k, ah, x, l, ai, y, n, aj, z, A, B, C int32
	var D, h, ak, al, am, an, ao, ap, aq, E, o, ar, F, G, H, p int32
	var as, at, I, J, K, i, au, av, aw, ax, ay, L, f, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, N, q, aN, O, P int32
	var Q, e, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, R, d, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, S int32
	var c, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, T, U int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, V int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0 int64
	W = m.G0
	b = W - 624
	m.G0 = b
	r = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	t = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	eh = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eh
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	ei = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(ej, int64(32))
	u = m.Env.PyTuple_FromArray(m, b, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ek
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	el = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b))) = el
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	em = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(em, int64(32))
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	en = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = en
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(eo, int64(32))
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ep = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34]))) = D
	if D == 0 {
		goto a
	}
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	eq = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eq
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	er = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	V = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(er, V)
	es = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(es, V)
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	E = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	et = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = et
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	eu = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(eu, int64(32))
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50]))) = H
	if H == 0 {
		goto a
	}
	p = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ev
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[55]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	L = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61]))) = L
	if L == 0 {
		goto a
	}
	f = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ew = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ew
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	ex = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ex
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	ey = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ey
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	N = m.Env.PyTuple_FromArray(m, b, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	ez = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(ez, int64(32))
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(eA, int64(32))
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[84]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	R = m.Env.PyTuple_FromArray(m, b, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	eB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eH
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	eI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = eL
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	eM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eN
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	eO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b0
	S = m.Env.PyTuple_FromArray(m, b, int32(91))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = S
	if S == 0 {
		goto a
	}
	c = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	eS = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = eS
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8
	eT = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eT
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	eU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eU
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	eV = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eW
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	eX = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ec
	T = m.Env.PyTuple_FromArray(m, b, int32(154))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251]))) = T
	if T != 0 {
		U = 0
		goto b
	}
a:
	U = -1
b:
	m.G0 = b + 624
	return U
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, t, b, u, j, k, o, l, v, w, d, g, x, y, z, h int32
	var p, c, e, i, A, B, C, q, r, s, f int32
	var D int64
	_, _ = z, C
	n = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	u = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 48070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, i+98279, b)
	a = m.M
a:
	s = m.G1
	Fn393(m, s+48051, 1687, s+1936)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
e:
	l = 0
	v = m.G1
	w = Fn529(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, v+48070, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < l {
		goto h
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 48070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, g+98279, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, cQ, b, aW, N, aX, ai, aY, aj, aZ, ak, a0, al, cR, cS, am int32
	var a1, an, a2, ao, a3, O, cT, cU, cV, ap, cW, cX, a4, a5, aq, ar int32
	var cY, as, at, o, p, cZ, c0, c1, c2, a6, c3, a7, d, au, c4, a8 int32
	var a9, c5, c6, P, c7, c8, w, ba, bb, bc, c9, bd, da, be, db, dc int32
	var f, bf, dd, de, df, dg, bg, bh, bi, bj, bk, dh, di, dj, dk, bl int32
	var bm, bn, dl, av, dm, x, bo, bp, dn, do, dp, bq, Q, aw, dq, dr int32
	var e, br, bs, bt, bu, ds, dt, q, ax, bv, bw, bx, du, dv, dw, dx int32
	var dy, dz, dA, dB, by, bz, dC, r, bA, k, bB, bC, ay, y, bD, bE int32
	var dD, dE, c, bF, bG, bH, bI, bJ, bK, dF, dG, l, bL, bM, bN, az int32
	var dH, dI, s, bO, bP, bQ, bR, bS, bT, bU, bV, bW, R, aA, dJ, dK int32
	var t, bX, bY, aB, bZ, dL, dM, u, b0, b1, b2, z, b3, b4, dN, dO int32
	var S, b5, b6, b7, b8, b9, ca, j, cb, cc, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, T, aL, aM, aN, aO, aP, cd, ce, U, V, W, X, Y int32
	var cf, cg, A, B, C, D, E, F, G, H, ch, ci, I, n, Z, cj int32
	var ck, cl, cm, cn, aQ, dP, aR, aS, aa, co, i, dQ, dR, aT, aU, cp int32
	var cq, cr, cs, J, v, ct, cu, cv, cw, cx, cy, cz, g, cA, h, ab int32
	var cB, cC, ac, cD, cE, ad, cF, cG, K, ae, dS, dT, dU, af, cH, cI int32
	var ag, cJ, cK, ah, cL, cM, cN, L int32
	var dV, dW, dX, dY, cO, cP int64
	var dZ float64
	_, _ = cV, dU
	aV = 0
	cQ = m.G0
	b = cQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aW = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	if l3 == aV {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto u
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 69969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24710
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+98279, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	cN = m.G1
	Fn393(m, cN+69950, 2710, cN+1936)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 69969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 24710
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+98279, b+32)
	a = m.M
	goto e
af:
	K = p + 2
	goto c
ag:
	K = p + 3
	goto c
ah:
	K = l2 + ar
	goto c
h:
	c3 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[255])))
	a8 = Fn563(m, au, c4)
	a = m.M
	if 0 <= a8 {
		goto ai
	}
	g = 2720
a:
	cA = m.G1
	Fn393(m, cA+69950, g, cA+1936)
	a = m.M
	h = 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		L = h
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		L = h
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		L = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = h
	goto g
x:
	a4 = 3
	a5 = l2 & a4
	if a5 == a4 {
		at = l2
		goto aj
	}
	aq = b + 80 + l2<<2
	ar = 0
ak:
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cY == 0 {
		goto ah
	}
	as = ar + 1
	if a5^as != 3 {
		aq = aq + 4
		ar = as
		goto ak
	}
	at = l2 + as
aj:
	if uint32(l2) < 3 {
		goto h
	}
	o = b + 80 + at<<2
	p = at
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cZ == 0 {
		K = p
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if c0 != 0 {
		goto am
	}
	K = p + 1
	goto c
ac:
	ap = 0
	cW = m.G1
	cX = Fn529(m, l3, aX, b+64, ap, b+80, l2, N, cW+69969, ap)
	a = m.M
	if cX < ap {
		goto e
	}
	goto x
u:
	if l2 != 3 {
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto h
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = 0
	cR = m.G1
	cS = Fn529(m, l3, aX, b+64, al, b+80, l2, N, cR+69969, al)
	a = m.M
	if cS < al {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto x
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto v
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto w
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if c1 == 0 {
		goto af
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if c2 == 0 {
		goto ag
	}
	a6 = p + 4
	if a6 != 3 {
		o = o + 16
		p = a6
		goto al
	}
	goto h
ai:
	if a8 == 0 {
		goto at
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	P = 2721
	c7 = m.G25
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	w = Fn404(m, c8, b+68, -2147483647)
	a = m.M
	if w == a9 {
		g = P
		goto a
	}
	ba = 0
	Fn406(m, w, ba, ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		g = P
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		g = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = P
	goto a
at:
	c9 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[257])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if be == 0 {
		goto au
	}
	db = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, bd)
	a = m.M
	f = db
av:
	bf = 2722
	if f == 0 {
		g = bf
		goto a
	}
	dd = m.G31
	if f == dd {
		goto y
	}
	de = m.G30
	if f == de {
		goto y
	}
	df = m.G5
	if f != df {
		goto aw
	}
y:
	dg = m.G31
	bi = base.B2i32(f == dg)
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if bi != 0 {
		goto ay
	}
	dh = m.G31
	if d == dh {
		goto A
	}
	di = m.G30
	if d == di {
		goto A
	}
	dj = m.G5
	if d != dj {
		goto az
	}
A:
	dk = m.G31
	bm = base.B2i32(d == dk)
aA:
	if bm != 0 {
		goto aB
	}
ay:
	bn = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[258])))
	av = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[259])))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dl, av, dm)
	a = m.M
	if x == 0 {
		goto aC
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		i = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
	i = x
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = m.G43
	if dQ == dR {
		goto aD
	}
	J = i
	v = 0
	ct = b + 68
	cu = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	cv = Fn404(m, J, ct, cu)
	a = m.M
	if v == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if cv != 0 {
		h = cv
		goto b
	}
	g = 2723
	goto a
au:
	dc = m.Env.PyObject_GetAttr(m, d, bd)
	a = m.M
	f = dc
	goto av
D:
	if 1073741823 < aR {
		h = aa
		goto b
	}
	co = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = co
	if co != 0 {
		h = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = aa
	goto b
E:
	dP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = dP
	aS = aQ
	aa = 0
	goto D
F:
	cn = m.G1
	Fn393(m, cn+69950, cm, cn+1936)
	a = m.M
	aQ = c
	goto E
i:
	if n == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	cl = m.G1
	Fn393(m, cl+69950, Z, cl+1936)
	a = m.M
	if I != 0 {
		aQ = I
		goto E
	}
	h = 0
	goto b
q:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		I = E
		n = G
		Z = H
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		I = E
		n = G
		Z = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	I = E
	n = G
	Z = H
	goto i
j:
	if B == 0 {
		I = A
		n = C
		Z = D
		goto i
	}
	E = A
	F = B
	G = C
	H = D
	goto q
G:
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		A = U
		B = V
		C = X
		D = Y
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		A = U
		B = V
		C = X
		D = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = U
	B = V
	C = X
	D = Y
	goto j
H:
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto I
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if aN == 0 {
		A = aL
		B = aM
		C = aO
		D = aP
		goto j
	}
	U = aL
	V = aM
	W = aN
	X = aO
	Y = aP
	goto G
r:
	T = aG
	aL = aH
	aM = 0
	aN = aI
	aO = aJ
	aP = aK
	goto H
s:
	aG = aC
	aH = aD
	aI = aE
	aJ = 0
	aK = aF
	goto r
aw:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bg <= bh {
		bi = bh
		goto ax
	}
	aC = f
	aD = bg
	aE = 0
	aF = 2722
	goto s
aB:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	if Q == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 2
J:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dr, b+64, int32(-2147483647), aw)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bt = 2724
	if e != 0 {
		goto aF
	}
	E = aw
	F = d
	G = 0
	H = bt
	goto q
az:
	bl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bl < 0 {
		g = bf
		goto a
	}
	bm = bl
	goto aA
aC:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto L
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bp, do)
	a = m.M
	if dp != 0 {
		goto aG
	}
	g = 2723
	goto a
L:
	bq = Fn415(m, av)
	a = m.M
	if bq != 0 {
		i = bq
		goto B
	}
	g = 2723
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G36
	dt = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[261])))
	if bu != ds {
		goto aH
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&1 == 0 {
		goto aI
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		k = q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bv + 1
	k = q
M:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	ay = 0
	y = Fn399(m, k, au, ay)
	a = m.M
	if y == ay {
		E = ay
		F = d
		G = k
		H = bt
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dE, b+64, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	if c != 0 {
		goto aJ
	}
	g = 2724
	goto a
d:
	if r != 0 {
		k = r
		goto M
	}
	bA = 0
	U = bA
	V = d
	W = e
	X = bA
	Y = 2724
	goto G
aK:
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bw != 0 {
		goto aL
	}
	bz = by
aM:
	dC = m.Env.PyLong_FromLong(m, bz+1)
	a = m.M
	r = dC
	goto d
aH:
	dz = m.G35
	if bu != dz {
		goto aN
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dA = m.Env.PyFloat_FromDouble(m, base.F64_add(dZ, float64(1)))
	a = m.M
	r = dA
	goto d
aI:
	bw = ax & 2
	bx = int32(uint32(ax) >> 3)
	if bx == 1 {
		goto aK
	}
	if bx != 2 {
		goto aO
	}
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	dY = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cO = dX<<30 | dY
	if bw != 0 {
		goto aP
	}
	cP = cO
aQ:
	du = m.Env.PyLong_FromLongLong(m, cP+1)
	a = m.M
	r = du
	goto d
aO:
	dv = m.G36
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, e, q)
	a = m.M
	r = dy
	goto d
aP:
	cP = 0 - cO
	goto aQ
aN:
	dB = m.Env.PyNumber_Add(m, e, q)
	a = m.M
	r = dB
	goto d
aL:
	bz = 0 - by
	goto aM
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aR:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, dG, b+64, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if l == 0 {
		cm = 2729
		goto F
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aS:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483647), az)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bQ = 2729
	if s == 0 {
		aC = l
		aD = c
		aE = az
		aF = bQ
		goto s
	}
	bR = 0
	bS = Fn635(m, l, s)
	a = m.M
	if !(bR <= bS) {
		aG = l
		aH = c
		aI = s
		aJ = bR
		aK = bQ
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if bS != 0 {
		goto aT
	}
	j = c
t:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		h = j
		goto b
	}
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	aR = cc
	aS = j
	aa = j
	goto D
aT:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
	if R == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 2
V:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, dK, b+64, int32(-2147483647), aA)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	aB = 2730
	if t == 0 {
		aC = c
		aD = c
		aE = aA
		aF = aB
		goto s
	}
	bZ = 0
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[261])))
	u = Fn552(m, t, dM, 1, bZ)
	a = m.M
	if u == 0 {
		T = c
		aL = c
		aM = t
		aN = bZ
		aO = 0
		aP = aB
		goto H
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	b2 = 0
	z = Fn399(m, u, au, b2)
	a = m.M
	if z == 0 {
		aG = c
		aH = c
		aI = b2
		aJ = u
		aK = aB
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483645), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	if S == 0 {
		cm = 2730
		goto F
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		j = S
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		j = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = S
	goto t
aD:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cp + 1
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cq + 1
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	J = aT
	v = aU
	ct = b + 64
	cu = 2
	goto aE
}
func Fn921(m *base.Module) int32 {
	a := m.M
	var aU, b, U, c, q, aV, aW, aX, aY, aZ, V, r, a0, a1, a2, a3 int32
	var a4, W, F, a5, a6, a7, a8, a9, X, G, ba, bb, bc, bd, be, Y int32
	var H, bf, bg, bh, bi, bj, Z, I, bk, bl, bm, bn, bo, aa, J, bp int32
	var bq, br, bs, bt, ab, K, bu, bv, bw, bx, by, ac, s, bz, bA, bB int32
	var bC, bD, bE, ad, d, bF, bG, ae, bH, bI, bJ, bK, af, L, bL, bM int32
	var bN, bO, bP, ag, e, bQ, bR, bS, bT, bU, bV, bW, ah, N, bX, bY int32
	var bZ, b0, b1, ai, t, b2, b3, b4, b5, b6, b7, aj, O, b8, b9, ca int32
	var cb, cc, ak, P, cd, ce, cf, cg, ch, al, u, ci, cj, ck, cl, cm int32
	var am, v, cn, co, cp, cq, cr, cs, an, w, ct, cu, cv, cw, cx, cy int32
	var ao, f, cz, cA, cB, cC, cD, cE, cF, ap, x, cG, cH, cI, cJ, cK int32
	var cL, aq, g, cM, cN, cO, cP, cQ, cR, cS, ar, y, cT, cU, cV, cW int32
	var cX, cY, as, h, cZ, c0, at, c1, c2, c3, c4, au, i, c5, c6, av int32
	var c7, c8, c9, da, aw, z, db, dc, dd, de, df, dg, ax, j, dh, di int32
	var ay, dj, dk, dl, dm, az, k, dn, do, aA, dp, dq, dr, ds, aB, A int32
	var dt, du, dv, dw, dx, dy, aC, l, dz, dA, aD, dB, dC, dD, dE, aE int32
	var B, dF, dG, dH, dI, dJ, dK, aF, C, dL, dM, dN, dO, dP, dQ, aG int32
	var n, dR, dS, dT, dU, dV, dW, dX, aH, D, dY, dZ, d0, d1, d2, d3 int32
	var aI, o, d4, d5, aJ, d6, d7, d8, d9, aK, p, ea, eb, aL, ec, ed int32
	var ee, ef, aM, E, eg, eh, ei, ej, ek, el, aN, Q, em, en, eo, ep int32
	var eq, aO, aP, aQ, S, aR, T, aS, aT, R int32
	var er, es, et int64
	aU = m.G0
	b = aU - 176
	m.G0 = b
	U = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		R = U
		goto b
	}
	q = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	er = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(er, int64(32))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266])))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267])))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	V = Fn942(m, b+156, b+160, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269]))) = V
	if V == 0 {
		goto a
	}
	r = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	es = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(es, int64(32))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272])))
	W = Fn942(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[266])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276])))
	X = Fn942(m, b+148, b+160, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277]))) = X
	if X == 0 {
		goto a
	}
	G = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[266])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[275])))
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[279])))
	Y = Fn942(m, b+144, b+160, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[280]))) = Y
	if Y == 0 {
		goto a
	}
	H = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[275])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[282])))
	Z = Fn942(m, b+140, b+160, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[283]))) = Z
	if Z == 0 {
		goto a
	}
	I = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[275])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[285])))
	aa = Fn942(m, b+136, b+160, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[286]))) = aa
	if aa == 0 {
		goto a
	}
	J = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[266])))
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[288])))
	ab = Fn942(m, b+132, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[289]))) = ab
	if ab == 0 {
		goto a
	}
	K = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[266])))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[275])))
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[291])))
	ac = Fn942(m, b+128, b+160, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[292]))) = ac
	if ac == 0 {
		goto a
	}
	s = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[266])))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	ad = Fn942(m, b+124, b+160, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	af = Fn942(m, b+120, b+160, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301]))) = af
	if af == 0 {
		goto a
	}
	L = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[266])))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[303])))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[304])))
	ag = Fn942(m, b+116, b+160, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[305]))) = ag
	if ag == 0 {
		goto a
	}
	e = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	ah = Fn942(m, b+112, b+160, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310]))) = ah
	if ah == 0 {
		goto a
	}
	N = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[266])))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[312])))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[313])))
	ai = Fn942(m, b+108, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[314]))) = ai
	if ai == 0 {
		goto a
	}
	t = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[266])))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[317])))
	aj = Fn942(m, b+104, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[318]))) = aj
	if aj == 0 {
		goto a
	}
	O = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[266])))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[320])))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[321])))
	ak = Fn942(m, b+100, b+160, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[322]))) = ak
	if ak == 0 {
		goto a
	}
	P = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	cg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[324])))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[325])))
	al = Fn942(m, b+96, b+160, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[326]))) = al
	if al == 0 {
		goto a
	}
	u = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cj
	et = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(et, int64(32))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[266])))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[328])))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[329])))
	am = Fn942(m, b+92, b+160, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[330]))) = am
	if am == 0 {
		goto a
	}
	v = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[266])))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[332])))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[333])))
	an = Fn942(m, b+88, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[334]))) = an
	if an == 0 {
		goto a
	}
	w = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[266])))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[336])))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337])))
	ao = Fn942(m, b+84, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[338]))) = ao
	if ao == 0 {
		goto a
	}
	f = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	ap = Fn942(m, b+80, b+160, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344]))) = ap
	if ap == 0 {
		goto a
	}
	x = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[346])))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[347])))
	aq = Fn942(m, b+76, b+160, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[352])))
	ar = Fn942(m, b+72, b+160, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353]))) = ar
	if ar == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[266])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[355])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[356])))
	as = Fn942(m, b+68, b+160, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[357]))) = as
	if as == 0 {
		goto a
	}
	h = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[359])))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[360])))
	au = Fn942(m, b+64, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361]))) = au
	if au == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[363])))
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	aw = Fn942(m, b+60, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[364]))) = aw
	if aw == 0 {
		goto a
	}
	z = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[366])))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[356])))
	ax = Fn942(m, b+56, b+160, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[367]))) = ax
	if ax == 0 {
		goto a
	}
	j = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = di
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370])))
	az = Fn942(m, b+52, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371]))) = az
	if az == 0 {
		goto a
	}
	k = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374])))
	aB = Fn942(m, b+48, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[375]))) = aB
	if aB == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[266])))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[377])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[378])))
	aC = Fn942(m, b+44, b+160, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[379]))) = aC
	if aC == 0 {
		goto a
	}
	l = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[381])))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382])))
	aE = Fn942(m, b+40, b+160, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[383]))) = aE
	if aE == 0 {
		goto a
	}
	B = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[266])))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[385])))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[378])))
	aF = Fn942(m, b+36, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[386]))) = aF
	if aF == 0 {
		goto a
	}
	C = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[266])))
	dP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[388])))
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[389])))
	aG = Fn942(m, b+32, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[390]))) = aG
	if aG == 0 {
		goto a
	}
	n = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[392])))
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[393])))
	aH = Fn942(m, b+28, b+160, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[394]))) = aH
	if aH == 0 {
		goto a
	}
	D = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[266])))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[396])))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[356])))
	aI = Fn942(m, b+24, b+160, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[397]))) = aI
	if aI == 0 {
		goto a
	}
	o = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d5
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[399])))
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[400])))
	aK = Fn942(m, b+20, b+160, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[401]))) = aK
	if aK == 0 {
		goto a
	}
	p = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eb
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	ec = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	ee = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[403])))
	ef = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	aM = Fn942(m, b+16, b+160, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[404]))) = aM
	if aM == 0 {
		goto a
	}
	E = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266])))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[406])))
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[407])))
	aN = Fn942(m, b+12, b+160, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[408]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[266])))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[410])))
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[411])))
	aO = Fn942(m, b+8, b+160, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[412]))) = aO
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		R = 0
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	S = 0
	if aQ == S {
		aT = S
		goto c
	}
	R = S
b:
	m.G0 = b + 176
	return R
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = aT
	goto b
a:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		R = U
		goto b
	}
	T = -1
	aS = aR + T
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		R = T
		goto b
	}
	aT = T
	goto c
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, cM, b, cN, aw, ax, aS, ay, cO, cP, D, af, cQ, cR, cS, ag int32
	var aT, c, az, cT, aU, cU, aV, cV, ah, cW, cX, cY, aW, aX, cZ, S int32
	var c0, aY, c1, aZ, c2, c3, E, a0, c4, a1, c5, a2, c6, c7, T, a3 int32
	var u, c8, c9, k, a4, a5, da, a6, db, a7, dc, dd, d, aA, de, a8 int32
	var df, a9, dg, dh, U, ba, di, dj, bb, bc, aB, V, e, bd, dk, be int32
	var dl, bf, dm, dn, f, ai, do, bg, dp, dq, dr, bh, ds, dt, bi, du int32
	var bj, bk, bl, bm, F, aC, bn, dv, dw, aD, aE, bo, bp, dx, aj, ak int32
	var Z, aF, aG, dy, bq, dz, br, dA, dB, G, bs, dC, dD, bt, bu, bv int32
	var bw, H, bx, by, bz, bA, aH, I, J, dE, K, bB, bC, aa, bD, bE int32
	var aI, dF, dG, aJ, v, bF, dH, aK, dI, aL, bG, bH, al, L, N, bI int32
	var bJ, bK, bL, bM, aM, dJ, am, bN, bO, bP, bQ, ab, l, bR, dK, bS int32
	var dL, bT, dM, dN, r, dO, bU, dP, bV, dQ, dR, s, O, dS, dT, dU int32
	var dV, bW, bX, bY, bZ, dW, b0, dX, b1, dY, dZ, t, b2, b3, d0, d1 int32
	var W, b4, aN, b5, b6, b7, C, b8, b9, aO, d2, an, ca, cb, cc, cd int32
	var ce, X, j, cf, cg, ch, ci, cj, ao, ck, cl, cm, cn, w, x, y int32
	var z, A, aP, aQ, ac, n, o, g, h, p, q, i, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, ap, aq, ar, as, cy, cz, P, Q, R, cA int32
	var cB, B, Y, at, cC, cD, au, cE, cF, cG, cH, cI, ad, av, cJ, cK int32
	var cL, ae int32
	var d3 int64
	_, _, _ = cS, cY, dr
	aR = 0
	cM = m.G0
	b = cM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	cN = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d3
	if l3 == aR {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto c
	}
	if aw == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah + 89526
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah + 98896
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ah+98279, b+16)
	a = m.M
c:
	cL = m.G1
	Fn1375(m, cL+89422, 331, cL+2201)
	a = m.M
	ae = 0
f:
	m.G0 = b + 96
	return ae
B:
	if S != 0 {
		goto U
	}
	B = 0
	Y = 333
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	cI = m.G1
	Fn1375(m, cI+89422, Y, cI+2201)
	a = m.M
	ad = 0
V:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		ae = ad
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cJ {
		ae = ad
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cK
	if cK != 0 {
		ae = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ae = ad
	goto f
W:
	cZ = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	S = cZ
	goto B
X:
	if D == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
m:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[414])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == az {
		goto W
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	S = cV
	goto B
z:
	if l2 != 1 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	c = ag
	goto m
A:
	ay = 0
	cO = m.G1
	cP = Fn1500(m, l3, l1+l2<<2, b+72, ay, b+68, l2, aw, cO+89526, ay)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cP < ay {
		goto X
	}
	if l2 != 0 {
		c = D
		goto m
	}
	if D != 0 {
		c = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 89526
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 98896
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+98279, b+48)
	a = m.M
	goto c
S:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aS {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aS + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto A
U:
	c0 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[415])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aZ == 0 {
		goto aa
	}
	c2 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	E = c2
ab:
	a0 = 0
	if E != 0 {
		goto ac
	}
	aP = a0
	aQ = 334
C:
	ac = 0
	n = ac
	o = ac
	g = ac
	h = ac
	p = aP
	q = aQ
	i = ac
a:
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto D
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	if E == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if o == 0 {
		P = n
		Q = p
		R = q
		goto r
	}
	ap = n
	aq = o
	ar = p
	as = q
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		P = ap
		Q = ar
		R = as
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		P = ap
		Q = ar
		R = as
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	P = ap
	Q = ar
	R = as
r:
	if P == 0 {
		B = Q
		Y = R
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		B = Q
		Y = R
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		B = Q
		Y = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = Q
	Y = R
	goto d
aa:
	c3 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	E = c3
	goto ab
ac:
	c4 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[416])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a2 == 0 {
		goto ae
	}
	c6 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	T = c6
af:
	a3 = 335
	if T == 0 {
		aP = a0
		aQ = a3
		goto C
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = Fn1367(m, c9, b+76, -2147483647)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	if k == 0 {
		aP = u
		aQ = a3
		goto C
	}
	da = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[418])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if a7 == 0 {
		goto ag
	}
	dc = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	d = dc
ah:
	if d != 0 {
		goto ai
	}
	aA = 0
	w = aA
	x = aA
	y = u
	z = 336
	A = aA
b:
	n = w
	o = x
	g = 0
	h = k
	p = y
	q = z
	i = A
	goto a
ae:
	c7 = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	T = c7
	goto af
ag:
	dd = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	d = dd
	goto ah
ai:
	de = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[419])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a9 == 0 {
		goto aj
	}
	dg = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	U = dg
ak:
	ba = 339
	if U == 0 {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if dj&536870912 == 0 {
		goto al
	}
	aB = 0
	V = 338
	e = m.Env.PyList_New(m, aB)
	a = m.M
	if e == aB {
		ck = aB
		cl = V
		goto H
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	dk = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[419])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bf == bd {
		goto am
	}
	dm = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	f = dm
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	ai = 0
	if f == ai {
		ao = ai
		goto g
	}
	do = m.G5
	if f != do {
		goto ao
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 20833
	dp = m.G4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, bg+98539, b)
	a = m.M
	w = ai
	x = e
	y = 0
	z = V
	A = d
	goto b
aj:
	dh = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	U = dh
	goto ak
F:
	cn = 0
	w = cn
	x = cn
	y = u
	z = ba
	A = d
	goto b
H:
	cm = 0
	w = ck
	x = cm
	y = cm
	z = cl
	A = d
	goto b
g:
	w = ao
	x = e
	y = 0
	z = V
	A = d
	goto b
s:
	w = H
	x = e
	y = bK
	z = V
	A = d
	goto b
h:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto ap
	}
	bR = 0
	n = bR
	o = bR
	g = ab
	h = k
	p = u
	q = 338
	i = d
	goto a
I:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	I = aH
	J = aH
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dE = Fn1514(m, H, bx, b+92, b+84, b+88, by)
	a = m.M
	switch dE + 1 {
	case 0:
		L = I
		N = J
		goto t
	case 1:
		goto ar
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[417])))
	aJ = Fn1367(m, dG, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	if aJ == aI {
		L = K
		N = aa
		goto t
	}
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	if v == 0 {
		L = K
		N = aa
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dH <= aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dI+aK<<2))) = v
	al = 0
w:
	if al == 0 {
		I = K
		J = aa
		goto aq
	}
	L = K
	N = aa
t:
	if N == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bK = 0
	if L != 0 {
		goto au
	}
	goto s
K:
	H = F
	bx = 0
	by = bm
	goto I
al:
	dy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[419])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if br == 0 {
		goto av
	}
	dA = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	G = dA
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	if G == 0 {
		goto F
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	bt = Fn1367(m, dD, b+76, -2147483647)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	if bt == bw {
		ck = bs
		cl = ba
		goto H
	}
	ab = bt
	goto h
am:
	dn = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	f = dn
	goto an
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = m.G9
	dt = m.G1
	if bh == ds {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[420])))
	du = m.G28
	if bh != du {
		goto ay
	}
ax:
	bj = m.Env.PyDict_Size(m, f)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk <= 1073741823 {
		goto az
	}
	Z = f
	aF = bj
	aG = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z == 0 {
		ao = ai
		goto g
	}
	H = Z
	bx = aF
	by = aG
	goto I
ay:
	if bi == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bm = 0
	F = m.Env.PyObject_VectorcallMethod(m, bi, b+72, int32(-2147483647), bm)
	a = m.M
	if F != 0 {
		goto aB
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	w = aC
	x = e
	y = aC
	z = V
	A = d
	goto b
az:
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + bl
	Z = f
	aF = bj
	aG = bl
	goto M
i:
	Z = aj
	aF = ak
	aG = 0
	goto M
aA:
	dx = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aj = dx
	ak = 0
	goto i
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dv = m.G21
	if bn == dv {
		goto K
	}
	dw = m.G20
	if bn == dw {
		goto K
	}
	aD = m.Env.PyObject_GetIter(m, F)
	a = m.M
	aE = 0
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		aj = aD
		ak = aE
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		aj = aD
		ak = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aj = aD
	ak = aE
	goto i
av:
	dB = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	G = dB
	goto aw
au:
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	w = H
	x = e
	y = bK
	z = V
	A = d
	goto b
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	Fn1344(m, J)
	a = m.M
	Fn1344(m, I)
	a = m.M
	aM = 0
	dJ = m.Env.PyList_Sort(m, e)
	a = m.M
	if dJ < aM {
		ao = aM
		goto g
	}
	am = m.Env.PyList_AsTuple(m, e)
	a = m.M
	if am == 0 {
		ao = aM
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		ab = am
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		ab = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = am
	goto h
at:
	aL = m.Env.PyList_Append(m, e, v)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		al = aL
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		al = aL
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	al = aL
	goto w
ap:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	dK = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[421])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bT == 0 {
		goto aC
	}
	dM = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	r = dM
aD:
	if r != 0 {
		goto aE
	}
	w = l
	x = 0
	y = u
	z = 341
	A = d
	goto b
aC:
	dN = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	r = dN
	goto aD
aE:
	dO = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[422])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bV == 0 {
		goto aF
	}
	dQ = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	s = dQ
aG:
	O = 342
	if s != 0 {
		goto aH
	}
	n = l
	o = 0
	g = r
	h = k
	p = u
	q = O
	i = d
	goto a
aF:
	dR = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	s = dR
	goto aG
aH:
	dS = m.G31
	if s == dS {
		goto O
	}
	dT = m.G30
	if s == dT {
		goto O
	}
	dU = m.G5
	if s != dU {
		goto aI
	}
O:
	dV = m.G31
	bX = base.B2i32(s == dV)
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if bX == 0 {
		goto aK
	}
	dW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[422])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b1 == 0 {
		goto aL
	}
	dY = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	t = dY
aM:
	if t != 0 {
		goto aN
	}
	n = l
	o = 0
	g = r
	h = k
	p = u
	q = O
	i = d
	goto a
aI:
	bW = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto aJ
	}
	n = l
	o = s
	g = r
	h = k
	p = 0
	q = O
	i = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	j = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if j != 0 {
		goto aO
	}
	n = l
	o = 0
	g = r
	h = k
	p = u
	q = 333
	i = d
	goto a
aK:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		X = cc
		goto e
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd + 1
	X = ce
	goto e
aL:
	dZ = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	t = dZ
	goto aM
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b2 + 1
aP:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	W = m.Env.PyObject_VectorcallMethod(m, d1, b+72, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b4 < 1073741824 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
y:
	if W != 0 {
		goto aR
	}
	n = l
	o = 0
	g = r
	h = k
	p = 0
	q = O
	i = d
	goto a
aQ:
	aN = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b6 = aN
aT:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto y
aS:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto y
	}
	b6 = b5
	goto aT
aR:
	C = m.Env.PySequence_List(m, W)
	a = m.M
	if C == 0 {
		n = l
		o = W
		g = r
		h = k
		p = 0
		q = O
		i = d
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	aO = 0
	d2 = m.Env.PyList_Sort(m, C)
	a = m.M
	if !(aO <= d2) {
		n = l
		o = aO
		g = r
		h = k
		p = C
		q = O
		i = d
		goto a
	}
	an = m.Env.PyList_AsTuple(m, C)
	a = m.M
	if an == 0 {
		n = l
		o = aO
		g = r
		h = k
		p = C
		q = O
		i = d
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		X = an
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		X = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	X = an
	goto e
aO:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	cg = m.Env.PyObject_Hash(m, j)
	a = m.M
	if cg == -1 {
		ap = cf
		aq = j
		ar = 0
		as = 332
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	cj = m.Env.PyLong_FromSsize_t(m, cg)
	a = m.M
	if cj != 0 {
		ad = cj
		goto V
	}
	B = 0
	Y = 332
	goto d
}
func Fn2491(m *base.Module, l0 int32) int32 {
	a := m.M
	var cg, d, ch, aA, ci, cj, ck, aB, aC, I, U, aD, aE, aF, aG, aH int32
	var aI, V, cl, cm, cn, co, W, aJ, X, aK, cp, aL, Y, cq, aM, cr int32
	var aN, aO, aP, aQ, aR, aS, aT, Z, f, A, aU, aV, aa, cs, ct, t int32
	var J, o, cu, cv, aW, aX, cw, aY, aZ, ab, B, cx, cy, ac, K, ad int32
	var ae, L, N, af, O, ag, ah, cz, cA, a0, a1, P, cB, Q, a2, a3 int32
	var cC, a4, a5, cD, C, a6, cE, a7, cF, a8, cG, a9, cH, ba, bb, bc int32
	var ai, aj, cI, cJ, cK, bd, ak, cL, be, cM, bf, cN, bg, D, bh, bi int32
	var bj, bk, cO, cP, bl, cQ, cR, cS, cT, cU, al, cV, cW, cX, cY, am int32
	var cZ, c0, bm, c1, c2, j, an, c3, c4, ao, c5, c6, c7, c8, c9, da int32
	var R, u, ap, bn, db, dc, dd, bo, bp, aq, de, e, df, dg, p, bq int32
	var dh, br, v, di, dj, dk, bs, bt, bu, bv, ar, dl, dm, dn, do, as int32
	var dp, dq, dr, ds, at, dt, du, dv, dw, E, dx, dy, dz, dA, q, dB int32
	var bw, bx, dC, dD, dE, by, bz, F, dF, dG, dH, dI, r, dJ, bA, bB int32
	var dK, dL, dM, bC, bD, G, dN, dO, dP, dQ, s, dR, bE, bF, dS, dT int32
	var dU, bG, bH, k, dV, dW, l, dX, bI, dY, bJ, dZ, d0, w, S, bK int32
	var n, bL, bM, H, d1, d2, d3, d4, x, d5, y, bN, bO, bP, bQ, bR int32
	var bS, d6, d7, d8, bT, bU, z, bV, bW, d9, ea, eb, bX, bY, bZ, b0 int32
	var b1, g, i, h, b2, b3, b4, b5, b6, au, av, b7, b8, ec, ed, ee int32
	var aw, ax, b9, ca, b, c, ef, cb, eg, eh, ay, cc, T, ei, cd, ce int32
	var ej, ek, el, em, en, eo, cf, az int32
	_, _, _, _, _ = cp, dB, dJ, dR, d5
	cg = m.G0
	d = cg - 256
	m.G0 = d
	ch = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[423])))
	if aA == 0 {
		goto x
	}
	if aA != l0 {
		goto y
	}
	az = 0
f:
	m.G0 = d + 256
	return az
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB + 1
z:
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[423]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[424]))) = I
	U = 0
	if I != 0 {
		goto A
	}
	b = 1
	c = U
a:
	ef = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[423])))
	if cb == 0 {
		goto B
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[424])))
	if c^1|base.B2i32(eh == 0) != 0 {
		T = cb
		goto C
	}
	ay = m.G1
	Fn2500(m, ay+23315, b, ay+1554)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[423])))
	if cc == 0 {
		goto c
	}
	T = cc
C:
	ei = m.G1
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[423]))) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[423])))
	if eo != 0 {
		goto D
	}
	cf = -1
E:
	az = cf
	goto f
y:
	ci = m.G1
	cj = m.G6
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetString(m, ck, ci+95589)
	a = m.M
	az = -1
	goto f
A:
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
F:
	aE = m.G1
	aF = m.Env.PyImport_AddModuleRef(m, aE+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[425]))) = aF
	if aF == 0 {
		b = 1
		c = U
		goto a
	}
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[426]))) = aH
	if aH == 0 {
		b = 1
		c = U
		goto a
	}
	aI = 0
	V = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[423])))
	cm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[425])))
	cn = m.Env.PyObject_SetAttrString(m, cl, V+83040, cm)
	a = m.M
	if !(aI <= cn) {
		b = 1
		c = aI
		goto a
	}
	co = m.G7
	W = *(*int32)(unsafe.Add(a, uint32(co)))
	if W&-65536 == 51314688 {
		goto G
	}
	aJ = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(W) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(W)>>(uint(aJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X + 23320
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X + 50801
	aK = d + 48
	cp = m.Env.PyOS_snprintf(m, aK, int32(200), X+74492, d+aJ)
	a = m.M
	aL = 1
	Y = 0
	cq = m.Env.PyErr_WarnEx(m, Y, aK, aL)
	a = m.M
	if cq < Y {
		b = aL
		c = Y
		goto a
	}
G:
	aM = 0
	cr = m.G1
	aN = m.Env.PyTuple_New(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[427]))) = aN
	if aN == 0 {
		b = 1
		c = aM
		goto a
	}
	aO = 0
	aP = m.G1
	aQ = m.Env.PyBytes_FromStringAndSize(m, aP+98896, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[428]))) = aQ
	if aQ == 0 {
		b = 1
		c = aO
		goto a
	}
	aR = 0
	aS = m.G1
	aT = m.Env.PyUnicode_FromStringAndSize(m, aS+98896, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[429]))) = aT
	if aT == 0 {
		b = 1
		c = aR
		goto a
	}
	Z = 0
	f = m.Env.PyBytes_FromStringAndSize(m, Z, int32(1029))
	a = m.M
	if f == Z {
		b = 1
		c = Z
		goto a
	}
	A = f + 16
	aU = 0
	aV = aU
	aa = aU
H:
	cs = m.G1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+292208+aa))))
	t = aV
	J = ct | 65280
	o = aa + 1
I:
	if J&1 == 0 {
		goto J
	}
	cu = m.G1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+292208+o))))
	*(*uint8)(unsafe.Add(a, uint32(A+t))) = uint8(cv)
	aW = 1
	L = t + aW
	N = o + aW
K:
	if 1029 <= uint32(L) {
		goto L
	}
	if J&512 == 0 {
		aV = L
		aa = N
		goto H
	}
	t = L
	J = int32(uint32(J) >> 1)
	o = N
	goto I
L:
	if N != 818 {
		goto M
	}
	af = 0
	O = af
	ag = af
	ah = af
N:
	cz = m.G1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+291920+O))))
	a0 = cA & 63
	a1 = 0
	P = m.Env.PyUnicode_DecodeUTF8(m, A+ag, a0, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	if P == a1 {
		Q = P
		goto g
	}
	if uint32(ah) < 17 {
		Q = P
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Q = cB
g:
	if Q != 0 {
		goto O
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	b = 1
	c = 0
	goto a
J:
	aX = o + 2
	cw = m.G1
	aY = cw + 292208 + o
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	ab = aZ & 255
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aY+1))))
	if aZ <= -1 {
		goto P
	}
	ac = aX
	K = B
	ad = ab
i:
	ae = K + 3
	if ae == 0 {
		goto Q
	}
	base.MemoryCopy(m, A+t, A+(t-(ad+K))+-3, ae)
Q:
	L = ae + t
	N = ac
	goto K
P:
	if !(base.I32_extend8_s(B) < 0) {
		ac = aX
		K = B & 31
		ad = B<<2&384 + ab
		goto i
	}
	cx = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+292208+o+2))))
	ac = o + 3
	K = cy
	ad = B<<7&16256 + ab
	goto i
M:
	ec = m.G1
	ed = m.G6
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+73750)
	a = m.M
	aw = 0
	ax = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		b = ax
		c = aw
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		b = ax
		c = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ax
	c = aw
	goto a
R:
	cD = m.G1
	C = A + a4
	a6 = m.Env.PyBytes_FromStringAndSize(m, C, int32(160))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[430]))) = a6
	if a6 == 0 {
		goto e
	}
	cE = m.G1
	a7 = m.Env.PyBytes_FromStringAndSize(m, C+160, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[431]))) = a7
	if a7 == 0 {
		goto e
	}
	cF = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, C+195, int32(154))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[432]))) = a8
	if a8 == 0 {
		goto e
	}
	cG = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, C+349, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[433]))) = a9
	if a9 == 0 {
		goto e
	}
	cH = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, C+379, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[434]))) = ba
	if ba == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ai = 104
S:
	aj = 0
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+793924+ai)))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		goto T
	}
	bd = ai + 4
	if bd != 400 {
		ai = bd
		goto S
	}
	ak = 1
	cL = m.G1
	be = m.Env.PyLong_FromLong(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[435]))) = be
	if be == 0 {
		b = ak
		c = aj
		goto a
	}
	cM = m.G1
	bf = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[436]))) = bf
	if bf == 0 {
		b = ak
		c = aj
		goto a
	}
	cN = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	bg = 1
	D = m.Env.PyTuple_Pack(m, bg, d)
	a = m.M
	if D == 0 {
		goto U
	}
	bh = m.G1
	bi = Fn2492(m, 0, bh+651984, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[437]))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		bl = bi
		goto V
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[437])))
	bl = cP
V:
	if bl != 0 {
		goto k
	}
U:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto k
	}
	b = bg
	c = 1
	goto a
O:
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(cC+793924+O+104))) = Q
	a4 = ag + a0
	a5 = ah + 1
	if a5 != 69 {
		O = O + 4
		ag = a4
		ah = a5
		goto N
	}
	goto R
e:
	au = 0
	av = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		b = av
		c = au
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		b = av
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = av
	c = au
	goto a
b:
	b6 = 1
	b = b6
	c = b6
	goto a
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if h != 0 {
		goto X
	}
	b = g
	c = 1
	goto a
T:
	b = 1
	c = aj
	goto a
k:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto b
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[438])))
	if cU == 0 {
		goto Y
	}
	al = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[423])))
	cW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[439])))
	cX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[440])))
	cY = m.Env.PyObject_SetAttr(m, cV, cW, cX)
	a = m.M
	if cY < 0 {
		goto b
	}
Y:
	am = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if am == 0 {
		goto b
	}
	cZ = m.G1
	c0 = m.Env.PyDict_GetItemString(m, am, cZ+23320)
	a = m.M
	if c0 != 0 {
		goto Z
	}
	bm = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[423])))
	c2 = m.Env.PyDict_SetItemString(m, am, bm+23320, c1)
	a = m.M
	if c2 < 0 {
		goto b
	}
Z:
	j = m.G1
	an = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[441]))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[442]))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443]))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[444]))) = j + 794300
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[445]))) = j + 794272
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[446]))) = j + 794260
	c3 = Fn2493(m)
	a = m.M
	if c3 < 0 {
		goto b
	}
	c4 = Fn2494(m)
	a = m.M
	if c4 < 0 {
		goto b
	}
	ao = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[424])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[447])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[427])))
	c8 = m.Env.PyDict_SetItem(m, c5, c6, c7)
	a = m.M
	if c8 < 0 {
		goto b
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[448])))
	R = 0
	u = Fn2495(m, da, R, R, R, R)
	a = m.M
	if u == 0 {
		b = 3
		c = 1
		goto a
	}
	ap = 0
	bn = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[424])))
	dc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[448])))
	dd = m.Env.PyDict_SetItem(m, db, dc, u)
	a = m.M
	if !(ap <= dd) {
		g = 3
		i = u
		h = ap
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	aq = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = de
	e = 1
	df = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[450])))
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[451])))
	p = Fn2495(m, df, d+48, e, dg, e)
	a = m.M
	if p == 0 {
		b = 5
		c = e
		goto a
	}
	bq = 5
	dh = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[449])))
	v = Fn2496(m, p, br)
	a = m.M
	if v == 0 {
		g = bq
		i = p
		h = ap
		goto d
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[424])))
	dk = m.Env.PyDict_SetItem(m, dj, br, v)
	a = m.M
	if !(0 <= dk) {
		g = bq
		i = p
		h = v
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ar = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[424])))
	dm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[452])))
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[453])))
	do = m.Env.PyDict_SetItem(m, dl, dm, dn)
	a = m.M
	if !(0 <= do) {
		b = 8
		c = e
		goto a
	}
	as = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[424])))
	dq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[454])))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[455])))
	ds = m.Env.PyDict_SetItem(m, dp, dq, dr)
	a = m.M
	if !(0 <= ds) {
		b = 9
		c = e
		goto a
	}
	at = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[424])))
	du = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[456])))
	dv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[457])))
	dw = m.Env.PyDict_SetItem(m, dt, du, dv)
	a = m.M
	if !(0 <= dw) {
		b = 10
		c = e
		goto a
	}
	E = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[458])))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[459])))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[424])))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[460])))
	q = Fn2497(m, E+651920, dx, dy, dz, dA)
	a = m.M
	if q == 0 {
		b = 13
		c = e
		goto a
	}
	dB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bw = 0
	bx = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[424])))
	dD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[458])))
	dE = m.Env.PyDict_SetItem(m, dC, dD, q)
	a = m.M
	if !(bw <= dE) {
		g = 13
		i = q
		h = bw
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	F = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[461])))
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[459])))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[424])))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[462])))
	r = Fn2497(m, F+651936, dF, dG, dH, dI)
	a = m.M
	if r == 0 {
		b = 24
		c = e
		goto a
	}
	dJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	bA = 0
	bB = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[424])))
	dL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[461])))
	dM = m.Env.PyDict_SetItem(m, dK, dL, r)
	a = m.M
	if !(bA <= dM) {
		g = 24
		i = r
		h = bA
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	G = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[463])))
	dO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[459])))
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[424])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[464])))
	s = Fn2497(m, G+651952, dN, dO, dP, dQ)
	a = m.M
	if s == 0 {
		b = 44
		c = e
		goto a
	}
	dR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bE = 0
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[424])))
	dT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[463])))
	dU = m.Env.PyDict_SetItem(m, dS, dT, s)
	a = m.M
	if !(bE <= dU) {
		g = 44
		i = s
		h = bE
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	k = 64
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[448])))
	l = Fn2498(m, dW)
	a = m.M
	if l == 0 {
		b = k
		c = e
		goto a
	}
	dX = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[465])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bJ == 0 {
		goto aa
	}
	dZ = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	w = dZ
ab:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == 0 {
		goto ac
	}
	if 1073741823 < S {
		goto s
	}
	bK = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	n = Fn2499(m, w, d+52, -2147483648)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if n == 0 {
		b = k
		c = e
		goto a
	}
	H = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[466])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[459])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[424])))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[467])))
	x = Fn2497(m, H+651968, d1, d2, d3, d4)
	a = m.M
	if x == 0 {
		goto ad
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	y = Fn2499(m, n, d+52, -2147483647)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if y == 0 {
		b = k
		c = e
		goto a
	}
	bR = 0
	bS = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[424])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[466])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, y)
	a = m.M
	if bR <= d8 {
		goto ae
	}
	g = 64
	i = y
	h = bR
	goto d
aa:
	d0 = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	w = d0
	goto ab
ac:
	if 1073741823 < S {
		b = k
		c = e
		goto a
	}
	b1 = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		b = k
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
	c = e
	goto a
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		b = k
		c = e
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		b = k
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = k
	c = e
	goto a
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto b
	}
	bV = 0
	bW = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[424])))
	ea = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[468])))
	eb = m.Env.PyDict_SetItem(m, d9, ea, z)
	a = m.M
	if !(bV <= eb) {
		g = 1
		i = z
		h = bV
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(b4 <= 1073741823) {
		b = g
		c = 1
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		b = g
		c = 1
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = g
	c = 1
	goto a
B:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej != 0 {
		goto c
	}
	ek = m.G1
	el = m.G3
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+23315)
	a = m.M
	goto c
D:
	cf = 0
	goto E
}
func Fn3965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, at, cD, ab, ac, au, ad, av, cE, cF, aw, cG, ax, cH, ay int32
	var ae, cI, H, cJ, cK, cL, I, az, aA, J, aB, af, ag, aC, cM, aD int32
	var cN, aE, i, f, aF, r, cO, cP, cQ, s, cR, aG, aH, aI, cS, cT int32
	var cU, K, aJ, aK, aL, aM, aN, aO, L, ah, cV, cW, cX, aP, aQ, cY int32
	var cZ, g, aR, aS, aT, aU, aV, c0, c1, N, aW, ai, aX, aY, aZ, a0 int32
	var a1, c2, a2, c3, aj, c4, y, a3, a4, c5, c6, c7, c8, c9, a5, k int32
	var da, a6, db, a7, dc, dd, l, de, a8, a9, df, dg, ak, al, ba, bb int32
	var bc, bd, be, z, t, bf, bg, bh, bi, bj, bk, bl, dh, di, bm, dj int32
	var bn, dk, c, bo, dl, am, dm, A, bp, bq, dn, do, dp, br, n, dq int32
	var bs, dr, bt, ds, dt, h, bu, bv, du, bw, dv, bx, dw, dx, o, by int32
	var dy, bz, dz, bA, dA, dB, u, bB, bC, dC, dD, an, ao, bD, bE, bF int32
	var bG, B, v, bH, bI, dE, dF, O, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var dG, bR, dH, bS, dI, dJ, bT, bU, bV, dK, dL, P, bW, bX, bY, bZ int32
	var b0, dM, ap, dN, C, b1, b2, dO, dP, dQ, b3, j, dR, b4, dS, b5 int32
	var dT, dU, p, Q, b6, dV, dW, aq, ar, b7, b8, b9, ca, cb, D, w int32
	var cc, cd, q, ce, cf, cg, ch, R, dX, ci, dY, cj, dZ, d0, ck, S int32
	var cl, cm, cn, co, cp, as, cq, E, T, U, V, cr, cs, W, X, Y int32
	var ct, cu, d, e, cv, x, F, cw, cx, Z, cy, cz, aa, cA, cB, G int32
	var d1 int64
	_, _, _ = cL, cR, cU
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	d1 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 81865
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto V
	}
	aG = s + 5792
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 1 {
		goto X
	}
	aH = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if l2 < 1 {
		goto Z
	}
	aI = s + 24710
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, s+98279, b)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	aL = m.G1
	Fn3792(m, aL+80711, 59, aL+969)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
g:
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto p
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		G = x
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		G = x
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		G = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	G = x
	goto c
a:
	cv = m.G1
	Fn3792(m, cv+80711, e, cv+969)
	a = m.M
	x = 0
	F = d
	goto g
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aN = b + 68
	aO = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[471])))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[472])))
	if ah != cV {
		goto ad
	}
	aP = 24
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(L+aP)))
	if aQ == 0 {
		goto q
	}
	cY = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, aN, -2147483646, 0)
	a = m.M
	g = cY
af:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aT = 60
	if g == 0 {
		d = i
		e = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ag:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	N = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto i
	}
	ai = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		aY = ai
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX
ah:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if N == 0 {
		d = i
		e = aT
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	c2 = m.G5
	if i != c2 {
		c = i
		goto t
	}
	a2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[474])))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[475])))
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c3, aj, c4)
	a = m.M
	if y == 0 {
		goto ai
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		k = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
	k = y
u:
	da = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[476])))
	db = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if a7 == 0 {
		goto aj
	}
	dc = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, k, a6)
	a = m.M
	l = dc
ak:
	de = m.G5
	if l != 0 {
		goto al
	}
	E = k
	T = 0
	U = de
	V = 63
v:
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if T == 0 {
		d = U
		e = V
		goto a
	}
	W = T
	X = U
	Y = V
am:
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		d = X
		e = Y
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		d = X
		e = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	d = X
	e = Y
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aF + 1
an:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto ab
	}
	cO = m.G1
	cP = m.G6
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetString(m, cQ, cO+46286)
	a = m.M
	d = i
	e = 60
	goto a
m:
	switch l2 + -1 {
	case 0:
		af = 0
		goto x
	case 1:
		goto ao
	default:
		goto U
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
n:
	cE = m.G1
	cF = Fn3958(m, l3, l1+l2<<2, b+64, b+56, l2, ab, cE+81865)
	a = m.M
	if cF < 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw != 0 {
		ae = aw
		goto ap
	}
	cG = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ax {
		goto aq
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ax + 1
aq:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	ae = ay
ap:
	if l2 != 0 {
		i = ae
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cI != 0 {
		i = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 98896
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, H+98279, b+32)
	a = m.M
	goto e
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	goto n
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto o
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	if af != 0 {
		i = af
		goto d
	}
	cM = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aD {
		goto au
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aD + 1
au:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	i = aE
	goto d
ao:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	af = J
	goto x
V:
	aG = s + 6863
	goto W
X:
	aH = 1
	goto Y
Z:
	aI = s + 98896
	goto aa
q:
	cZ = m.Env.PyObject_VectorcallDict(m, L, aN, int32(-2147483646), int32(0))
	a = m.M
	g = cZ
	goto af
ad:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+85)))
	if cW&8 == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	aP = cX
	goto ae
t:
	bo = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[474])))
	am = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[477])))
	dm = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dl, am, dm)
	a = m.M
	if A == 0 {
		goto aw
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		n = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bp + 1
	n = A
y:
	dq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[478])))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bt == 0 {
		goto ax
	}
	ds = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, bs)
	a = m.M
	h = ds
ay:
	if h != 0 {
		goto az
	}
	W = n
	X = c
	Y = 64
	goto am
ai:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto z
	}
	c5 = m.G11
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.G5
	c8 = m.Env.PyErr_GivenExceptionMatches(m, a4, c6)
	a = m.M
	if c8 != 0 {
		goto aA
	}
	d = c7
	e = 63
	goto a
z:
	c9 = m.G5
	a5 = Fn3813(m, aj)
	a = m.M
	if a5 != 0 {
		k = a5
		goto u
	}
	d = c9
	e = 63
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aj:
	dd = m.Env.PyObject_GetAttr(m, k, a6)
	a = m.M
	l = dd
	goto ak
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = m.G43
	if df == dg {
		goto aB
	}
	be = b + 68
	z = l
	t = 0
	bf = -2147483648
aC:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bh = Fn3797(m, z, be, bf)
	a = m.M
	if t == bg {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	dh = m.G5
	if bh != 0 {
		goto aD
	}
	d = dh
	e = 63
	goto a
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + 1
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	be = b + 64
	z = ak
	t = al
	bf = 1
	goto aC
aD:
	di = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < bm {
		goto D
	}
	dj = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = bn
	if bn != 0 {
		goto D
	}
	dk = m.G5
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
D:
	c = bh
	goto t
aw:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto E
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bq, do)
	a = m.M
	if dp != 0 {
		goto aG
	}
	d = c
	e = 64
	goto a
E:
	br = Fn3813(m, am)
	a = m.M
	if br != 0 {
		n = br
		goto y
	}
	d = c
	e = 64
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ax:
	dt = m.Env.PyObject_GetAttr(m, n, bs)
	a = m.M
	h = dt
	goto ay
az:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	du = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[479])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bx == 0 {
		goto aH
	}
	dw = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	o = dw
aI:
	by = 64
	if o != 0 {
		goto aJ
	}
	E = h
	T = 0
	U = c
	V = by
	goto v
aH:
	dx = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	o = dx
	goto aI
aJ:
	dy = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[480])))
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bA == 0 {
		goto aK
	}
	dA = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, o, bz)
	a = m.M
	u = dA
aL:
	if u == 0 {
		E = h
		T = o
		U = c
		V = by
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dD = m.G43
	if dC == dD {
		goto aM
	}
	B = h
	v = 0
	bH = b + 68
	bI = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	O = Fn3797(m, B, bH, bI)
	a = m.M
	if v == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if O != 0 {
		goto aO
	}
	d = c
	e = 64
	goto a
aK:
	dB = m.Env.PyObject_GetAttr(m, o, bz)
	a = m.M
	u = dB
	goto aL
aM:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD + 1
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	B = an
	v = ao
	bH = b + 64
	bI = 3
	goto aN
aO:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	dG = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[482])))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dH)+76))
	if bS == 0 {
		goto aR
	}
	dI = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, f, bR, c)
	a = m.M
	bT = dI
aS:
	if 0 <= bT {
		goto aT
	}
	d = c
	e = 65
	goto a
aR:
	dJ = m.Env.PyObject_SetAttr(m, f, bR, c)
	a = m.M
	bT = dJ
	goto aS
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
aU:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	P = m.Env.PyObject_VectorcallMethod(m, dL, b+64, int32(-2147483647), bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if P == 0 {
		d = c
		e = 66
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	b0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[474])))
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[484])))
	dN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ap, dN)
	a = m.M
	if C == 0 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b1 {
		j = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b1 + 1
	j = C
N:
	dR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[485])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if b5 == 0 {
		goto aW
	}
	dT = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, j, b4)
	a = m.M
	p = dT
aX:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if p == 0 {
		goto aY
	}
	if 1073741823 < Q {
		goto O
	}
	b6 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dW = m.G43
	if dV == dW {
		goto aZ
	}
	cb = -2147483648
	D = p
	w = 0
	cc = b + 68
a0:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	q = Fn3797(m, D, cc, cb)
	a = m.M
	if w == cd {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cg {
		goto P
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ch
	if ch != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	R = 67
	if q == 0 {
		d = c
		e = R
		goto a
	}
	dX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[486])))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dY)+76))
	if cj == 0 {
		goto a1
	}
	dZ = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, f, ci, q)
	a = m.M
	ck = dZ
a2:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if ck < 0 {
		goto a3
	}
	if 1073741823 < S {
		goto Q
	}
	cl = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		x = cm
		F = c
		goto g
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	x = co
	F = c
	goto g
aV:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto R
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b2, dP)
	a = m.M
	if dQ != 0 {
		goto a4
	}
	d = c
	e = 67
	goto a
R:
	b3 = Fn3813(m, ap)
	a = m.M
	if b3 != 0 {
		j = b3
		goto N
	}
	d = c
	e = 67
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aW:
	dU = m.Env.PyObject_GetAttr(m, j, b4)
	a = m.M
	p = dU
	goto aX
aY:
	as = 67
	if 1073741823 < Q {
		d = c
		e = as
		goto a
	}
	cq = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		d = c
		e = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = c
	e = as
	goto a
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b7 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b7 + 1
a5:
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b8 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b8 + 1
a6:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	cb = 1
	D = aq
	w = ar
	cc = b + 64
	goto a0
a1:
	d0 = m.Env.PyObject_SetAttr(m, f, ci, q)
	a = m.M
	ck = d0
	goto a2
a3:
	if 1073741823 < S {
		d = c
		e = R
		goto a
	}
	cp = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		d = c
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = c
	e = R
	goto a
}
func Fn4087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, aq, cu, D, ar, aa, as, ab, at, cv, cw, ac, au, ad, av int32
	var E, cx, cy, cz, cA, cB, aw, ae, af, ax, cC, ay, az, ag, p, q int32
	var cD, cE, cF, cG, aA, cH, c, ah, l, cI, cJ, cK, aB, aC, aD, F int32
	var ai, cL, cM, cN, aE, aF, cO, cP, g, aG, aH, aI, cQ, cR, G, aJ int32
	var aj, aK, aL, aM, aN, aO, cS, aP, cT, aQ, cU, cV, cW, cX, aR, cY int32
	var aS, cZ, aT, c0, c1, c2, c3, aU, c4, aV, c5, aW, c6, c7, r, aX int32
	var aY, c8, c9, aZ, da, a0, db, dc, d, a1, a2, a3, dd, de, df, dg int32
	var v, dh, di, H, a4, a5, a6, a7, a8, a9, ba, bb, dj, bc, dk, dl int32
	var s, bd, h, ak, dm, be, bf, al, bg, w, bh, am, bi, i, j, an int32
	var dn, bj, do, bk, dp, dq, dr, ds, bl, bm, dt, bn, du, bo, dv, dw int32
	var dx, dy, bp, I, dz, bq, dA, br, dB, dC, t, bs, bt, dD, dE, bu int32
	var dF, bv, dG, dH, f, bw, bx, dI, dJ, dK, dL, x, dM, dN, J, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, K, bH, bI, bJ, bK, bL, bM, u int32
	var L, N, dO, dP, O, bN, bO, bP, bQ, bR, bS, bT, bU, k, n, bV int32
	var P, bW, bX, bY, bZ, b0, b1, Q, b2, b3, b4, R, b5, b6, b7, S int32
	var b8, b9, ao, T, y, z, A, ca, cb, cc, cd, ce, cf, cg, ch, e int32
	var ci, ap, cj, U, V, ck, cl, o, W, cm, cn, B, X, dQ, dR, dS int32
	var Y, co, cp, Z, cq, cr, cs, C int32
	var dT int64
	_, _, _ = cz, dP, dS
	ct = m.G0
	b = ct - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	dT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	if l3 == 0 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto z
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto A
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24710
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, E+98279, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cs = m.G1
	Fn3792(m, cs+5800, 1220, cs+969)
	a = m.M
	C = 0
f:
	m.G0 = b + 96
	return C
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24710
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, X+98279, b+32)
	a = m.M
	goto d
U:
	B = p + 2
	goto b
V:
	B = p + 3
	goto b
g:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto W
	}
	cI = m.G1
	cJ = m.G6
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetString(m, cK, cI+46286)
	a = m.M
B:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(s)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = ak
	if h == ak {
		goto X
	}
	dm = m.G5
	if h != dm {
		goto Y
	}
X:
	if h == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	bi = 0
	i = bi
	j = bi
	an = ak
Z:
	Fn3793(m, s, b+92, b+88, b+84)
	a = m.M
	dn = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[489])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bk == 0 {
		goto aa
	}
	dp = m.G5
	dq = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, dp)
	a = m.M
	bl = dq
ab:
	bm = 0
	if bm <= bl {
		goto ac
	}
	k = bm
	n = 1224
c:
	bV = *(*int32)(unsafe.Add(a, uint32(s)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = an
	if P == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == b4 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		goto p
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b6
	if b6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == b7 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	if k == ao {
		e = n
		goto a
	}
	T = k
	y = ao
	z = k
	A = n
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	if y == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if z == 0 {
		e = A
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		e = A
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		e = A
		goto a
	}
	cg = z
	ch = A
ae:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	e = ch
a:
	ci = m.G1
	Fn3792(m, ci+5800, e, ci+969)
	a = m.M
	ap = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cj == ap {
		o = ap
		goto s
	}
	U = ap
	V = cj
af:
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		o = U
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	if cl != 0 {
		o = U
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	o = U
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		C = o
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cm {
		C = o
		goto f
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cn
	if cn != 0 {
		C = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	C = o
	goto f
D:
	aw = (2 - l2) & 3
	if aw == 0 {
		ag = l2
		goto ag
	}
	ae = l2
	af = b + 64 + l2<<2
	ax = aw
ah:
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if cC == 0 {
		B = ae
		goto b
	}
	ay = ae + 1
	az = ax + -1
	if az != 0 {
		ae = ay
		af = af + 4
		ax = az
		goto ah
	}
	ag = ay
ag:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ag
	q = b + 64 + ag<<2
ai:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if cD == 0 {
		B = p
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cE != 0 {
		goto aj
	}
	B = p + 1
	goto b
R:
	cA = m.G1
	cB = Fn3958(m, l3, ar, b+72, b+64, l2, D, cA+6115)
	a = m.M
	if cB < 0 {
		goto d
	}
	goto D
z:
	if l2 != 2 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto g
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	cv = m.G1
	cw = Fn3958(m, l3, ar, b+72, b+64, l2, D, cv+6115)
	a = m.M
	if cw < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto D
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto A
aj:
	cF = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cF == 0 {
		goto U
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cG == 0 {
		goto V
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto ai
	}
	goto g
W:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = b + 76
	aD = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[471])))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[472])))
	if ai != cL {
		goto ap
	}
	aE = 24
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(F+aE)))
	if aF == 0 {
		goto E
	}
	cO = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aC, -2147483646, 0)
	a = m.M
	g = cO
ar:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if g == 0 {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	G = m.Env.PyObject_VectorcallMethod(m, cR, b+72, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto t
	}
	aj = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		aL = aj
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK
at:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if G == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	cS = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[489])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if aQ == 0 {
		goto au
	}
	cU = m.G5
	cV = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, cU)
	a = m.M
	aR = cV
av:
	if 0 <= aR {
		goto aw
	}
	e = 1224
	goto a
E:
	cP = m.Env.PyObject_VectorcallDict(m, F, aC, int32(-2147483646), int32(0))
	a = m.M
	g = cP
	goto ar
ap:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+85)))
	if cM&8 == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aE = cN
	goto aq
au:
	cW = m.G5
	cX = m.Env.PyObject_SetAttr(m, c, aP, cW)
	a = m.M
	aR = cX
	goto av
aw:
	cY = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[491])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if aT == 0 {
		goto ax
	}
	c0 = m.G5
	c1 = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, c0)
	a = m.M
	aU = c1
ay:
	if 0 <= aU {
		goto az
	}
	e = 1225
	goto a
ax:
	c2 = m.G5
	c3 = m.Env.PyObject_SetAttr(m, c, aS, c2)
	a = m.M
	aU = c3
	goto ay
az:
	c4 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[492])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if aW == 0 {
		goto aA
	}
	c6 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	r = c6
aB:
	if r != 0 {
		goto aC
	}
	e = 1226
	goto a
aA:
	c7 = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	r = c7
	goto aB
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	c8 = m.G5
	if r == c8 {
		goto h
	}
	c9 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[492])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if a0 == 0 {
		goto aD
	}
	db = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	d = db
aE:
	a1 = 1227
	if d == 0 {
		e = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
aF:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = de
	df = m.G66
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	v = Fn3797(m, dg, b+76, -2147483647)
	a = m.M
	if v != 0 {
		goto aG
	}
	T = d
	y = d
	z = a3
	A = 1228
	goto ad
h:
	dj = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < bc {
		goto aH
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = bc + 1
aH:
	dl = m.G5
	U = dl
	V = c
	goto af
aD:
	dc = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	d = dc
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	H = m.Env.PyObject_VectorcallMethod(m, di, b+72, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if H == 0 {
		e = a1
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto h
Y:
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bg + 1
aI:
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if w != 0 {
		goto aJ
	}
	am = 0
L:
	i = al
	j = am
	an = h
	goto Z
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		am = w
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bh + 1
	am = w
	goto L
aa:
	dr = m.G5
	ds = m.Env.PyObject_SetAttr(m, c, bj, dr)
	a = m.M
	bl = ds
	goto ab
ac:
	dt = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[491])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bo == 0 {
		goto aK
	}
	dv = m.G5
	dw = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, dv)
	a = m.M
	bp = dw
aL:
	I = 0
	if I <= bp {
		goto aM
	}
	k = I
	n = 1225
	goto c
aK:
	dx = m.G5
	dy = m.Env.PyObject_SetAttr(m, c, bn, dx)
	a = m.M
	bp = dy
	goto aL
aM:
	dz = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[492])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if br == 0 {
		goto aN
	}
	dB = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	t = dB
aO:
	if t != 0 {
		goto aP
	}
	k = I
	n = 1226
	goto c
aN:
	dC = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	t = dC
	goto aO
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	dD = m.G5
	if t == dD {
		goto i
	}
	dE = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[492])))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bv == 0 {
		goto aQ
	}
	dG = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	f = dG
aR:
	bw = 1227
	if f == 0 {
		k = I
		n = bw
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	dK = m.G66
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	x = Fn3797(m, dL, b+76, -2147483647)
	a = m.M
	if x != 0 {
		goto aT
	}
	k = f
	n = 1228
	goto c
i:
	bG = *(*int32)(unsafe.Add(a, uint32(s)+92))
	K = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = an
	if K == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if i == 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto w
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto N
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if dO == u {
		goto N
	}
	dP = m.Env.PyException_SetTraceback(m, N, u)
	a = m.M
N:
	O = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = N
	if O == 0 {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if L == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	bR = 1222
	if u == 0 {
		e = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		e = bR
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	bU = 1222
	if bT != 0 {
		e = bU
		goto a
	}
	cg = u
	ch = bU
	goto ae
aQ:
	dH = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	f = dH
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	J = m.Env.PyObject_VectorcallMethod(m, dN, b+72, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if J == 0 {
		k = 0
		n = bw
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto i
}
func Fn4508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, cF, b, d, cG, cH, al, cI, cJ, cK, cL, am, K, cM, an, cN int32
	var cO, e, ao, ap, cP, cQ, cR, aq, ar, L, as, at, au, cS, o, av int32
	var aw, cT, cU, cV, cW, cX, ax, ay, N, cY, cZ, c0, az, c1, c2, aA int32
	var c3, c4, aB, c5, aC, O, c6, aD, c7, c8, P, c9, aE, Q, da, aF int32
	var db, dc, R, aG, dd, aH, S, de, aI, df, dg, f, aJ, aK, aL, dh int32
	var di, h, aM, T, aN, aO, aP, dj, dk, dl, dm, aQ, aR, aS, aT, dn int32
	var p, aU, aV, do, dp, dq, dr, ds, aW, U, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, V, dt, a8, du, W, dv, v, a9, ba, dw, dx int32
	var dy, bb, i, dz, bc, dA, bd, dB, dC, l, A, be, dD, dE, X, Y int32
	var bf, bg, bh, bi, w, q, bj, bk, dF, dG, dH, dI, bl, B, bm, bn int32
	var bo, bp, bq, br, r, bs, bt, dJ, dK, x, bu, bv, bw, bx, by, bz int32
	var dL, C, bA, bB, Z, dM, bC, aa, dN, bD, dO, dP, g, bE, bF, bG int32
	var dQ, dR, j, bH, ab, bI, bJ, bK, dS, dT, dU, dV, bL, ac, bM, bN int32
	var bO, bP, dW, s, bQ, bR, dX, dY, dZ, d0, d1, bS, ad, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, ae, D, d2, b4, b5, b6, d3, af int32
	var d4, y, b7, b8, d5, d6, d7, b9, k, d8, ca, d9, cb, ea, eb, n int32
	var E, cc, ec, ed, ag, ah, cd, ce, cf, cg, z, t, ch, ci, ee, ef int32
	var eg, eh, cj, F, ck, cl, cm, cn, co, cp, u, cq, cr, ei, ej, G int32
	var cs, ct, cu, cv, H, ai, cw, ek, cx, cy, cz, aj, cA, I, J, cB int32
	var cC, c, el, cD, em, cE int32
	var en, eo, ep float64
	ak = 0
	cF = m.G0
	b = cF - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cG {
	case 0:
		goto S
	case 1:
		goto T
	default:
		cE = ak
	}
U:
	m.G0 = b + 32
	return cE
n:
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cE = em
	goto U
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4355(m, l0)
	a = m.M
	goto n
a:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if el == 0 {
		goto b
	}
	cD = m.G1
	Fn4495(m)
	a = m.M
	Fn4344(m, cD+44848, c, cD+1095)
	a = m.M
	goto b
o:
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		c = J
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	goto a
p:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if bN == 0 {
		goto c
	}
	dW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[497])))
	if s == bQ {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dX = m.G36
	if bR != dX {
		goto V
	}
	dY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dY&-6 != 8 {
		goto W
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ad = base.B2i32(dZ == 1)
s:
	if ad != 0 {
		goto r
	}
W:
	bT = m.G1
	bU = bT + 808704
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[498])))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		ae = bU
		goto t
	}
	b1 = bU
	b2 = bV
	b3 = bW
X:
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3 + 1
	ae = b1
t:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d2
	if D == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	b6 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[499])))
	af = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[500])))
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, d3, af, d4)
	a = m.M
	if y == 0 {
		goto Y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		k = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b7 + 1
	k = y
u:
	d8 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[501])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cb == 0 {
		goto Z
	}
	ea = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, k, ca)
	a = m.M
	n = ea
aa:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto ab
	}
	if 1073741823 < E {
		goto v
	}
	cc = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ed = m.G43
	if ec == ed {
		goto ac
	}
	z = n
	t = 0
	ch = b | 4
	ci = -2147483645
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ee = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ef
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	cj = 0
	F = Fn4341(m, z, ch, ci, cj)
	a = m.M
	if t == cj {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if F != 0 {
		goto ae
	}
	c = 184
	goto a
af:
	ac = 180
	if 1073741823 < A {
		c = ac
		goto a
	}
	bM = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		c = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = ac
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	dM = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[503])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bD == 0 {
		goto ag
	}
	dO = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, aa, bC)
	a = m.M
	g = dO
ah:
	bE = 182
	if g == 0 {
		c = bE
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bF + 1
ai:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	j = m.Env.PyObject_VectorcallMethod(m, dR, b, int32(-2147483647), bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto h
	}
	ab = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		bJ = ab
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI
aj:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if j == 0 {
		c = bE
		goto a
	}
	dS = m.G31
	if j == dS {
		goto x
	}
	dT = m.G30
	if j == dT {
		goto x
	}
	dU = m.G5
	if j != dU {
		goto ak
	}
x:
	dV = m.G31
	bN = base.B2i32(j == dV)
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aG
	dd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[503])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	de = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aI == 0 {
		goto al
	}
	df = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, S, aH)
	a = m.M
	f = df
am:
	aJ = 178
	if f == 0 {
		c = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK + 1
an:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	h = m.Env.PyObject_VectorcallMethod(m, di, b, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto i
	}
	T = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		aO = T
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN
ao:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if h == 0 {
		c = aJ
		goto a
	}
	dj = m.G31
	if h == dj {
		goto z
	}
	dk = m.G30
	if h == dk {
		goto z
	}
	dl = m.G5
	if h != dl {
		goto ap
	}
z:
	dm = m.G31
	aR = base.B2i32(h == dm)
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aR == 0 {
		goto d
	}
	dn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[497])))
	if p == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	do = m.G36
	if aV != do {
		goto ar
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dp&-6 != 8 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	U = base.B2i32(dq == 1)
C:
	if U != 0 {
		goto B
	}
as:
	aX = m.G1
	aY = aX + 808704
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[498])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		V = aY
		goto D
	}
	a5 = aZ
	a6 = aY
	a7 = a0
at:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 1
	V = a6
D:
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	a8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[499])))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[500])))
	dv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, du, W, dv)
	a = m.M
	if v == 0 {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		i = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
	i = v
E:
	dz = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[501])))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bd == 0 {
		goto av
	}
	dB = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	l = dB
aw:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto af
	}
	if 1073741823 < A {
		goto F
	}
	be = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	dD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dE = m.G43
	if dD == dE {
		goto ax
	}
	w = l
	q = 0
	bj = b | 4
	bk = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	dF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	bl = 0
	B = Fn4341(m, w, bj, bk, bl)
	a = m.M
	if q == bl {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if B != 0 {
		goto az
	}
	c = 180
	goto a
H:
	c9 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[506])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	da = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if aF == 0 {
		goto aA
	}
	db = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, Q, aE)
	a = m.M
	R = db
aB:
	if R != 0 {
		aG = R
		goto y
	}
	c = 177
	goto a
I:
	c5 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[498])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aD == 0 {
		goto aC
	}
	c7 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, O, aC)
	a = m.M
	P = c7
aD:
	if P != 0 {
		aG = P
		goto y
	}
	c = 174
	goto a
J:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[507])))
	if cZ == 0 {
		goto H
	}
	c0 = m.G1
	az = 176
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[497])))
	aA = Fn4483(m, c1, c2, 1)
	a = m.M
	if aA < 0 {
		c = az
		goto a
	}
	if aA != 0 {
		goto H
	}
	c3 = m.G23
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aB = 0
	Fn4377(m, c4, aB, aB)
	a = m.M
	c = az
	goto a
k:
	if N != 0 {
		goto I
	}
	goto J
T:
	if l2 != 0 {
		goto aE
	}
	c = 181
	goto a
S:
	cH = m.G5
	if l2 == cH {
		goto aF
	}
	al = 171
	if l2 == 0 {
		c = al
		goto a
	}
	cI = m.G1
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetString(m, cK, cI+64609)
	a = m.M
	c = al
	goto a
aF:
	cL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[495])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if an == 0 {
		goto aG
	}
	cN = m.T0[an].(func(*base.Module, int32, int32) int32)(m, K, am)
	a = m.M
	e = cN
aH:
	ao = 172
	if e == 0 {
		c = ao
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aq = m.Env.PyObject_VectorcallMethod(m, cR, b, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto l
	}
	L = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		at = L
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto l
	}
	at = as
aJ:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if aq == 0 {
		c = ao
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aq
	cS = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[508])))
	if o == av {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cT = m.G36
	if aw != cT {
		goto aK
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cU&-6 != 8 {
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	N = base.B2i32(cV == 2)
	goto k
aG:
	cO = m.Env.PyObject_GetAttr(m, K, am)
	a = m.M
	e = cO
	goto aH
aK:
	cW = m.G35
	if aw == cW {
		en = *(*float64)(unsafe.Add(a, uint32(o)+8))
		N = base.F64_eq(en, float64(2))
		goto k
	}
	cX = m.Env.PyObject_RichCompare(m, o, av, int32(2))
	a = m.M
	ax = Fn4482(m, cX)
	a = m.M
	if 0 <= ax {
		N = ax
		goto k
	}
	c = 173
	goto a
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		Z = l2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	Z = l2
	goto g
aC:
	c8 = m.Env.PyObject_GetAttr(m, O, aC)
	a = m.M
	P = c8
	goto aD
aA:
	dc = m.Env.PyObject_GetAttr(m, Q, aE)
	a = m.M
	R = dc
	goto aB
al:
	dg = m.Env.PyObject_GetAttr(m, S, aH)
	a = m.M
	f = dg
	goto am
ap:
	aQ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto aq
	}
	I = h
	J = 178
	goto o
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bs + 1
aL:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	x = m.Env.PyObject_VectorcallMethod(m, dK, b, int32(-2147483647), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bw = 181
	if x == 0 {
		c = bw
		goto a
	}
	bx = Fn4494(m, l0, x, b+28)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	if bx == 1 {
		goto aM
	}
	if bx != 0 {
		c = bw
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Z = dL
	goto g
B:
	a1 = m.G1
	a2 = a1 + 808720
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[506])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= a4 {
		V = a2
		goto D
	}
	a5 = a3
	a6 = a2
	a7 = a4
	goto at
ar:
	dr = m.G35
	if aV == dr {
		eo = *(*float64)(unsafe.Add(a, uint32(p)+8))
		U = base.F64_eq(eo, float64(1))
		goto C
	}
	ds = m.Env.PyObject_RichCompare(m, p, aU, int32(2))
	a = m.M
	aW = Fn4482(m, ds)
	a = m.M
	if 0 <= aW {
		U = aW
		goto C
	}
	c = 179
	goto a
au:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto M
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, ba, dx)
	a = m.M
	if dy != 0 {
		goto aN
	}
	c = 180
	goto a
M:
	bb = Fn4347(m, W)
	a = m.M
	if bb != 0 {
		i = bb
		goto E
	}
	c = 180
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
av:
	dC = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	l = dC
	goto aw
ax:
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
aO:
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aP:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	w = X
	q = Y
	bj = b
	bk = 4
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
aM:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
ag:
	dP = m.Env.PyObject_GetAttr(m, aa, bC)
	a = m.M
	g = dP
	goto ah
ak:
	bL = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bL {
		bN = bL
		goto p
	}
	I = j
	J = 182
	goto o
ab:
	aj = 184
	if 1073741823 < E {
		c = aj
		goto a
	}
	cA = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		c = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = aj
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cq + 1
aQ:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	G = m.Env.PyObject_VectorcallMethod(m, ej, b, int32(-2147483647), cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if G != 0 {
		goto aR
	}
	c = 185
	goto a
r:
	bX = m.G1
	bY = bX + 808720
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[506])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= b0 {
		ae = bY
		goto t
	}
	b1 = bY
	b2 = bZ
	b3 = b0
	goto X
V:
	d0 = m.G35
	if bR == d0 {
		ep = *(*float64)(unsafe.Add(a, uint32(s)+8))
		ad = base.F64_eq(ep, float64(1))
		goto s
	}
	d1 = m.Env.PyObject_RichCompare(m, s, bQ, int32(2))
	a = m.M
	bS = Fn4482(m, d1)
	a = m.M
	if 0 <= bS {
		ad = bS
		goto s
	}
	c = 183
	goto a
Y:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto P
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b8, d6)
	a = m.M
	if d7 != 0 {
		goto aS
	}
	c = 184
	goto a
P:
	b9 = Fn4347(m, af)
	a = m.M
	if b9 != 0 {
		k = b9
		goto u
	}
	c = 184
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
Z:
	eb = m.Env.PyObject_GetAttr(m, k, ca)
	a = m.M
	n = eb
	goto aa
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cd + 1
aT:
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce + 1
aU:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	z = ag
	t = ah
	ch = b
	ci = 4
	goto ad
ae:
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < co {
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cp
	if cp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
aR:
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto R
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		cx = ai
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cx = ek
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	if H == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cy {
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	if cz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
}
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, dF, b, dG, aT, aU, bk, aV, dH, dI, L, aW, bl, aX, bm, N int32
	var dJ, bn, bo, dK, dL, dM, bp, bq, aY, br, aZ, ay, ag, ah, bs, dN int32
	var bt, dO, a0, dP, ai, bu, bv, dQ, dR, dS, dT, dU, bw, n, dV, bx int32
	var dW, by, dX, dY, o, dZ, bz, bA, bB, d0, d1, a1, a2, bC, bD, bE int32
	var bF, bG, O, aj, bH, a3, az, bI, bJ, bK, bL, d2, d3, bM, d4, bN int32
	var d5, c, bO, d6, a4, d7, ak, bP, bQ, d8, d9, ea, bR, h, eb, ec int32
	var ed, bS, bT, bU, aA, ee, a5, aB, bV, d, f, bW, ef, a6, eg, al int32
	var bX, bY, eh, ei, ej, bZ, p, ek, b0, el, b1, em, en, k, b2, b3 int32
	var b4, eo, a7, ep, am, b5, b6, eq, er, es, b7, P, et, eu, a8, a9 int32
	var b8, b9, ca, cb, cc, Q, an, cd, ce, j, cf, cg, ch, ci, cj, ck int32
	var cl, ev, ew, cm, cn, co, cp, cq, aC, ex, cr, ey, ba, aD, aE, aF int32
	var cs, g, aG, ao, i, q, ez, eA, ct, eB, bb, cu, bc, cv, bd, cw int32
	var be, cx, cy, eC, eD, eE, cz, cA, cB, cC, cD, e, aH, cE, cF, cG int32
	var eF, bf, eG, ap, cH, cI, eH, eI, eJ, cJ, r, eK, cK, eL, cL, eM int32
	var eN, s, aI, cM, cN, eO, eP, bg, bh, cO, cP, cQ, cR, cS, aq, R int32
	var cT, cU, ar, cV, cW, cX, cY, aJ, cZ, c0, c1, c2, eQ, eR, l, c3 int32
	var c4, eS, eT, eU, eV, c5, c6, c7, c8, c9, eW, as, at, au, av, aK int32
	var aL, aM, da, db, S, T, U, V, W, X, dc, dd, B, C, D, E int32
	var F, de, df, aN, aO, aP, aQ, aR, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, u, v, w, x, y, Y, Z, aa, ab, ac, dp, dq, G, H, I int32
	var J, dr, ds, ad, ae, af, bi, dt, du, dv, dw, dx, K, t, z, A int32
	var dy, dz, dA, dB, aS, dC, dD, dE, aw, ax int32
	var eX int64
	_ = dM
	bj = 0
	dF = m.G0
	b = dF - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	dG = m.G1
	eX = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX
	if l3 == bj {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT <= -1 {
		goto b
	}
	if aT == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 21655
	dJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	if -1 < l2 {
		goto ai
	}
	bn = N + 6863
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if -1 < l2 {
		goto ak
	}
	bo = N + 24710
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, N+98279, b)
	a = m.M
b:
	dE = m.G1
	Fn4709(m, dE+21641, 44, dE+1425)
	a = m.M
	aw = b
	ax = 0
e:
	m.G0 = aw + 48
	return ax
A:
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bs {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bs + 1
am:
	dN = m.G5
	if ah != dN {
		c = ah
		goto f
	}
	bt = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[512])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[513])))
	dP = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, dO, a0, dP)
	a = m.M
	if ai == 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		n = ai
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
	n = ai
B:
	dV = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[514])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if by == 0 {
		goto ao
	}
	dX = m.T0[by].(func(*base.Module, int32, int32) int32)(m, n, bx)
	a = m.M
	o = dX
ap:
	dZ = m.G5
	if o != 0 {
		goto aq
	}
	bz = 0
	aN = n
	aO = dZ
	aP = 47
	aQ = bz
	aR = bz
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dg {
		u = 0
		v = aO
		w = aP
		x = aQ
		y = aR
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dh
	di = 0
	if dh != 0 {
		u = di
		v = aO
		w = aP
		x = aQ
		y = aR
		goto a
	}
	dj = aN
	dk = di
	dl = aO
	dm = aP
	dn = aQ
	do = aR
as:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	u = dk
	v = dl
	w = dm
	x = dn
	y = do
a:
	if y == 0 {
		G = u
		H = v
		I = w
		J = x
		goto l
	}
	Y = u
	Z = v
	aa = w
	ab = x
	ac = y
m:
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dp {
		G = Y
		H = Z
		I = aa
		J = ab
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dq
	if dq != 0 {
		G = Y
		H = Z
		I = aa
		J = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = Y
	H = Z
	I = aa
	J = ab
l:
	if G == 0 {
		ad = H
		ae = I
		af = J
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		ad = H
		ae = I
		af = J
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		ad = H
		ae = I
		af = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ad = H
	ae = I
	af = J
c:
	dt = ad
	du = b
	dv = ae
	dw = af
at:
	dx = m.G1
	Fn4709(m, dx+21641, dv, dx+1425)
	a = m.M
	K = dt
	t = du
	z = dw
	A = 0
g:
	if z == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aS == 0 {
		aw = t
		ax = A
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dC {
		aw = t
		ax = A
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dD
	if dD != 0 {
		aw = t
		ax = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aw = t
	ax = A
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	ah = ag
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
	ag = ay
	goto h
au:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= br {
		ag = aY
		goto h
	}
	aZ = br
	ay = aY
	goto o
av:
	if L == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
y:
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto au
	default:
		goto ah
	}
z:
	aV = 0
	dH = m.G1
	dI = Fn4877(m, l3, l1+l2<<2, b+32, aV, b+28, l2, aT, dH+21655, aV)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dI < aV {
		goto av
	}
	if L != 0 {
		ah = L
		goto A
	}
	aW = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bl < 1073741824 {
		aZ = bl
		ay = aW
		goto o
	}
	ag = aW
	goto h
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bk + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	goto z
aw:
	aX = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bm < 1073741824 {
		aZ = bm
		ay = aX
		goto o
	}
	ag = aX
	goto h
ai:
	bn = N + 5792
	goto aj
ak:
	bo = N + 98896
	goto al
p:
	dt = bi
	du = b
	dv = 47
	dw = 0
	goto at
f:
	bO = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[512])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[515])))
	d7 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, d6, a4, d7)
	a = m.M
	if ak == 0 {
		goto ay
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bP {
		h = ak
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP + 1
	h = ak
D:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ec = m.G20
	if eb != ec {
		goto E
	}
	ed = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if ed == 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if bS <= 1073741823 {
		goto az
	}
	d = h
q:
	f = m.Env.PySet_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto aA
	}
	ad = c
	ae = 52
	af = d
	goto c
an:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aB
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.G5
	dT = m.Env.PyErr_GivenExceptionMatches(m, bv, dR)
	a = m.M
	if dT == 0 {
		bi = dS
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	dU = m.G5
	bw = Fn4712(m, a0)
	a = m.M
	if bw == 0 {
		bi = dU
		goto p
	}
	n = bw
	goto B
ao:
	dY = m.Env.PyObject_GetAttr(m, n, bx)
	a = m.M
	o = dY
	goto ap
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aC
	}
	bG = b + 36
	O = 0
	aj = o
	bH = -2147483648
aD:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	az = Fn4697(m, aj, bG, bH, a3)
	a = m.M
	if O == a3 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	d2 = m.G5
	if az == 0 {
		bi = d2
		goto p
	}
	d3 = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bM {
		c = az
		goto f
	}
	d4 = m.G5
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = bN
	if bN != 0 {
		c = az
		goto f
	}
	d5 = m.G5
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	c = az
	goto f
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bC + 1
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bD {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bD + 1
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bG = b + 32
	O = a2
	aj = a1
	bH = 1
	goto aD
I:
	ad = c
	ae = 50
	af = 0
	goto c
ay:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aG
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bQ, d9)
	a = m.M
	if ea == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bR = Fn4712(m, a4)
	a = m.M
	if bR == 0 {
		goto I
	}
	h = bR
	goto D
s:
	Y = 0
	Z = c
	aa = 52
	ab = d
	ac = f
	goto m
i:
	if B == 0 {
		u = C
		v = c
		w = D
		x = E
		y = F
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		u = C
		v = c
		w = D
		x = E
		y = F
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		u = C
		v = c
		w = D
		x = E
		y = F
		goto a
	}
	dj = B
	dk = C
	dl = c
	dm = D
	dn = E
	do = F
	goto as
j:
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dc {
		B = S
		C = T
		D = V
		E = W
		F = X
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	if dd != 0 {
		B = S
		C = T
		D = V
		E = W
		F = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = S
	C = T
	D = V
	E = W
	F = X
	goto i
J:
	if 1073741823 < a5 {
		d = aB
		goto q
	}
	bV = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		d = aB
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = aB
	goto q
E:
	bU = m.Env.PySequence_List(m, h)
	a = m.M
	if bU != 0 {
		goto aH
	}
	aA = 0
	S = aA
	T = aA
	U = h
	V = 50
	W = aA
	X = aA
	goto j
az:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	a5 = bT
	aB = h
	goto J
aH:
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = ee
	aB = bU
	goto J
aA:
	bW = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[512])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[516])))
	eg = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, ef, a6, eg)
	a = m.M
	if al == 0 {
		goto aI
	}
	bX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bX {
		p = al
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bX + 1
	p = al
K:
	ek = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[517])))
	el = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if b1 == 0 {
		goto aJ
	}
	em = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, p, b0)
	a = m.M
	k = em
aK:
	if k != 0 {
		goto aL
	}
	aN = p
	aO = c
	aP = 52
	aQ = d
	aR = f
	goto ar
aI:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto aM
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bY, ei)
	a = m.M
	if ej == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bZ = Fn4712(m, a6)
	a = m.M
	if bZ == 0 {
		goto s
	}
	p = bZ
	goto K
aJ:
	en = m.Env.PyObject_GetAttr(m, p, b0)
	a = m.M
	k = en
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	b4 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[512])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[518])))
	ep = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, eo, a7, ep)
	a = m.M
	if am == 0 {
		goto aN
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		P = am
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b5 + 1
	P = am
M:
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eu = m.G43
	if et == eu {
		goto aO
	}
	cc = b + 36
	Q = 0
	an = k
	cd = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	ce = 0
	j = Fn4697(m, an, cc, cd, ce)
	a = m.M
	if Q == ce {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto N
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	cj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if j == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = m.G20
	if cl == ev {
		goto aQ
	}
	ew = m.G21
	if cl != ew {
		goto aR
	}
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if cm <= 1073741823 {
		goto aS
	}
	g = j
	aG = 0
	ao = 0
u:
	i = 0
	q = aG
v:
	if ao != 0 {
		goto aT
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ez != eA {
		goto aU
	}
	if ct <= q {
		goto k
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eB+q<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cu < 1073741824 {
		bd = bb
		cw = cu
		goto P
	}
	be = bb
Q:
	e = be
	aH = q + 1
aV:
	if i == 0 {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto w
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cG = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[512])))
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[519])))
	eG = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, eF, bf, eG)
	a = m.M
	if ap == 0 {
		goto aW
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		r = ap
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH + 1
	r = ap
R:
	eK = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[520])))
	eL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cL == 0 {
		goto aX
	}
	eM = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, r, cK)
	a = m.M
	s = eM
aY:
	aI = 53
	if s != 0 {
		goto aZ
	}
	av = e
	aK = r
	aL = 0
	aM = aI
S:
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto T
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
T:
	if aL == 0 {
		B = aK
		C = g
		D = aM
		E = d
		F = f
		goto i
	}
	S = aK
	T = g
	U = aL
	V = aM
	W = d
	X = f
	goto j
aN:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto U
	}
	eq = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, b6, er)
	a = m.M
	if es != 0 {
		goto a0
	}
	Y = k
	Z = c
	aa = 52
	ab = d
	ac = f
	goto m
U:
	b7 = Fn4712(m, a7)
	a = m.M
	if b7 != 0 {
		P = b7
		goto M
	}
	Y = k
	Z = c
	aa = 52
	ab = d
	ac = f
	goto m
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aO:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8 + 1
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9 + 1
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cc = b + 32
	Q = a9
	an = a8
	cd = 3
	goto aP
W:
	if 1073741823 < ba {
		g = aD
		aG = aE
		ao = aF
		goto u
	}
	cs = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		g = aD
		aG = aE
		ao = aF
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = aD
	aG = aE
	ao = aF
	goto u
aR:
	cp = 52
	cq = 0
	aC = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aC != 0 {
		goto a3
	}
	S = cq
	T = 0
	U = j
	V = cp
	W = d
	X = f
	goto j
aS:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	co = 0
	ba = cn
	aD = j
	aE = co
	aF = co
	goto W
a3:
	ex = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if cr == 0 {
		S = cq
		T = aC
		U = j
		V = cp
		W = d
		X = f
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = ey
	aD = aC
	aE = -1
	aF = cr
	goto W
d:
	av = as
	aK = 0
	aL = at
	aM = au
	goto S
X:
	as = e
	at = 0
	au = 53
	goto d
a4:
	as = e
	at = aJ
	au = 52
	goto d
a5:
	cD = 52
	if i == 0 {
		u = g
		v = c
		w = cD
		x = d
		y = f
		goto a
	}
	as = i
	at = 0
	au = cD
	goto d
k:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if i != 0 {
		goto a6
	}
	K = c
	t = b
	z = d
	A = f
	goto g
aT:
	cx = m.T0[ao].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cx != 0 {
		e = cx
		aH = q
		goto aV
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto k
	}
	eC = m.G22
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = Fn4744(m, cy, eD)
	a = m.M
	if eE == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cw + 1
	be = bd
	goto Q
aU:
	if ct <= q {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+16+q<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cv {
		be = bc
		goto Q
	}
	bd = bc
	cw = cv
	goto P
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(cB <= 1073741823) {
		K = c
		t = b
		z = d
		A = f
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		K = c
		t = b
		z = d
		A = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	K = c
	t = b
	z = d
	A = f
	goto g
aW:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto a7
	}
	eH = m.G11
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cI, eI)
	a = m.M
	if eJ == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cJ = Fn4712(m, bf)
	a = m.M
	if cJ == 0 {
		goto X
	}
	r = cJ
	goto R
aX:
	eN = m.Env.PyObject_GetAttr(m, r, cK)
	a = m.M
	s = eN
	goto aY
aZ:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto Z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	eO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eP = m.G43
	if eO == eP {
		goto a8
	}
	cS = -2147483647
	aq = s
	R = 0
	cT = b + 36
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	cU = 0
	ar = Fn4697(m, aq, cT, cS, cU)
	a = m.M
	if R == cU {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto aa
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aa:
	aJ = 0
	if ar == aJ {
		as = e
		at = aJ
		au = aI
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	if ar != c {
		i = e
		q = aH
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c1 + 1
ba:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	l = m.Env.PyObject_VectorcallMethod(m, eR, b+32, int32(-2147483647), c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto ac
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if l == 0 {
		as = e
		at = aJ
		au = aI
		goto d
	}
	eS = m.G31
	if l == eS {
		goto ad
	}
	eT = m.G30
	if l == eT {
		goto ad
	}
	eU = m.G5
	if l != eU {
		goto bb
	}
ad:
	eV = m.G31
	c7 = base.B2i32(l == eV)
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if c7 != 0 {
		i = e
		q = aH
		goto v
	}
	eW = m.Env.PySet_Add(m, f, e)
	a = m.M
	if eW == 0 {
		i = e
		q = aH
		goto v
	}
	goto a4
a8:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cO + 1
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cP + 1
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	cS = 2
	aq = bg
	R = bh
	cT = b + 32
	goto a9
bb:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto bc
	}
	av = e
	aK = c5
	aL = l
	aM = aI
	goto S
}
func Fn5770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, cq, b, cr, af, ag, aH, cs, ct, z, P, cu, cv, cw, Q, aI int32
	var c, R, cx, cy, H, cz, ah, A, cA, aJ, ai, S, cB, cC, cD, aK int32
	var aL, aM, aj, aN, cE, ak, r, s, aO, aP, cF, cG, B, aQ, aR, cH int32
	var aS, T, aT, aU, aV, aW, aX, aY, aZ, a0, cI, a1, cJ, U, V, C int32
	var x, cK, a2, cL, cM, cN, cO, cP, al, cQ, a3, a4, am, cR, a5, an int32
	var a6, cS, cT, ao, a7, cU, ap, cV, I, a8, a9, cW, cX, cY, aq, cZ int32
	var ar, c0, J, c1, ba, bb, bc, bd, be, bf, K, c2, as, D, c3, bg int32
	var at, bh, au, bi, c4, av, t, u, n, bj, bk, c5, c6, o, bl, aw int32
	var bm, bn, bo, bp, c7, c8, bq, W, br, bs, bt, bu, bv, bw, bx, by int32
	var c9, da, db, dc, bz, bA, bB, E, bC, dd, X, F, y, de, bD, df int32
	var dg, dh, di, dj, ax, bE, ay, bF, dk, bG, az, bH, dl, dm, aA, aB int32
	var bI, dn, bJ, do, dp, v, aC, dq, bK, dr, bL, ds, dt, w, bM, bN int32
	var du, aD, dv, bO, dw, dx, dy, dz, G, bP, bQ, bR, dA, dB, L, bS int32
	var bT, dC, bU, bV, h, i, j, bW, Y, bX, bY, bZ, b0, dD, dE, b1 int32
	var b2, dF, dG, aE, dH, Z, dI, dJ, N, dK, b3, b4, dL, dM, k, l int32
	var b5, aa, b6, b7, b8, b9, ab, ca, cb, d, e, p, q, ac, cc, cd int32
	var ad, ce, cf, ae, cg, ch, ci, cj, ck, cl, dN, aF, cm, f, g, cn int32
	var co, cp, O int32
	var dO int64
	_, _, _ = cw, cD, dc
	aG = 0
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	cr = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[522])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	if l3 == aG {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto e
	}
	if af == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 76037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 98896
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, S+98279, b+16)
	a = m.M
e:
	cp = m.G1
	Fn5725(m, cp+76030, 32, cp+2436)
	a = m.M
	O = 0
f:
	m.G0 = b + 96
	return O
a:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		O = g
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		O = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	O = g
	goto f
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	dN = m.G1
	Fn5725(m, dN+76030, p, q)
	a = m.M
	aF = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cm == aF {
		O = aF
		goto f
	}
	f = cm
	g = aF
	goto a
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ak
	if aa == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ab = 0
	if s != 0 {
		goto Q
	}
	d = ab
	e = 0
	p = k
	q = l
	goto b
g:
	aE = m.G1
	Fn5725(m, aE+76030, U, V)
	a = m.M
	Fn5773(m, H, b+92, b+88, b+84)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	Z = 37
	dI = m.G25
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	N = Fn5724(m, dJ, b+76, -2147483647)
	a = m.M
	if N != 0 {
		goto R
	}
	k = Z
	l = aE + 2436
	goto c
S:
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[524])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[525])))
	cV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ap, cV)
	a = m.M
	if I == 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a8 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = I
V:
	c1 = m.G1
	ba = m.Env.PyObject_IsInstance(m, c, J)
	a = m.M
	if ba != -1 {
		goto W
	}
	bb = c1 + 2436
X:
	bc = 0
	d = bc
	e = bc
	p = 38
	q = bb
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
Y:
	aP = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	B = m.Env.PyObject_VectorcallMethod(m, cG, b+72, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	cH = m.G1
	if B == 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+92))
	T = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ak
	if T == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if s == 0 {
		f = c
		g = B
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		f = c
		g = B
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		f = c
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = c
	g = B
	goto a
aa:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
ac:
	cE = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	ak = A
	r = aj
	s = cE
	goto D
ad:
	if z == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+87)))
	if cy&16 == R {
		goto S
	}
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ah = cz
ae:
	A = *(*int32)(unsafe.Add(a, uint32(ah)))
	if A == 0 {
		goto af
	}
	cA = m.G5
	if A != cA {
		goto aa
	}
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aJ != 0 {
		ah = aJ
		goto ae
	}
	ai = 0
	ak = ai
	r = ai
	s = ai
	goto D
B:
	if l2 != 1 {
		goto P
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	c = Q
	goto t
C:
	cs = m.G1
	ct = Fn5771(m, l3, l1+l2<<2, b+72, b+68, l2, af, cs+76037)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ct < 0 {
		goto ad
	}
	if l2 != 0 {
		c = z
		goto t
	}
	if z != 0 {
		c = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 76037
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 98896
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, P+98279, b+48)
	a = m.M
	goto e
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto C
Z:
	aZ = 35
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	cI = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cJ = m.G85
	if a1 == 0 {
		k = aZ
		l = cI + 2436
		goto c
	}
	if B != 0 {
		goto ai
	}
	U = 35
aj:
	if B != 0 {
		goto ak
	}
	V = cH + 2436
al:
	C = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if C == x {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cK)+84))
	if a2&67108864 == 0 {
		goto am
	}
	cL = Fn5772(m, C, x)
	a = m.M
	ao = cL
F:
	if ao != 0 {
		goto g
	}
	k = U
	l = V
	goto c
ai:
	U = 0
	goto aj
ak:
	V = 0
	goto al
am:
	cM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	if -1 < cN {
		goto h
	}
	if -1 < a2 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if cO&1073741824 == 0 {
		goto h
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if cP&64 == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if al == 0 {
		goto an
	}
	cQ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if 1 <= a3 {
		goto ao
	}
	k = aZ
	l = cQ + 2436
	goto c
h:
	cT = m.Env.PyErr_GivenExceptionMatches(m, C, x)
	a = m.M
	ao = cT
	goto F
an:
	an = C
ap:
	if an == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(an)+128))
	if a6 == x {
		goto g
	}
	an = a6
	goto ap
ao:
	a4 = a3
	am = al + 16
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if cR == x {
		goto g
	}
	a5 = a4 + -1
	if a5 != 0 {
		a4 = a5
		am = am + 4
		goto ar
	}
	k = U
	l = V
	goto c
aq:
	cS = m.G14
	ao = base.B2i32(x == cS)
	goto F
W:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if ba == 0 {
		goto as
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		f = c
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	f = c
	g = c
	goto a
T:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto H
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a9, cX)
	a = m.M
	if cY != 0 {
		goto at
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	cZ = m.G1
	d = aq
	e = aq
	p = 38
	q = cZ + 2436
	goto b
H:
	ar = Fn5731(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	c0 = m.G1
	if ar != 0 {
		J = ar
		goto V
	}
	bb = c0 + 2436
	goto X
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
as:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	as = c2
au:
	D = *(*int32)(unsafe.Add(a, uint32(as)))
	if D == 0 {
		goto av
	}
	c3 = m.G5
	if D != c3 {
		goto aw
	}
av:
	bg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bg != 0 {
		as = bg
		goto au
	}
	at = 0
	av = at
	t = at
	u = at
ax:
	n = m.Env.PyMemoryView_FromObject(m, c)
	a = m.M
	if n == 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bj + 1
ay:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	o = m.Env.PyObject_VectorcallMethod(m, c6, b+72, int32(-2147483647), bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto u
	}
	aw = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bn = aw
aA:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if o == 0 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = m.G37
	if bp == c7 {
		goto aB
	}
	c8 = m.G5
	if o != c8 {
		goto aC
	}
aB:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = av
	if W == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if u == 0 {
		f = c
		g = o
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		f = c
		g = o
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		f = c
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = c
	g = o
	goto a
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bh + 1
aD:
	au = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bi + 1
aE:
	c4 = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	av = D
	t = au
	u = c4
	goto ax
i:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	bC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	dd = m.G10
	X = 41
	if bC != 0 {
		goto aF
	}
	h = 0
	i = E
	j = X
d:
	bW = *(*int32)(unsafe.Add(a, uint32(K)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = av
	if Y == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	if t == 0 {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	dD = m.G1
	if u != 0 {
		goto aG
	}
	d = h
	e = i
	p = j
	q = dD + 2436
	goto b
aC:
	by = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 23006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, by+24481, b)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto i
I:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	goto i
az:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm
	goto aA
aF:
	F = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	y = *(*int32)(unsafe.Add(a, uint32(dd)))
	if F == y {
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if bD&67108864 == 0 {
		goto aH
	}
	df = Fn5772(m, F, y)
	a = m.M
	aA = df
J:
	if aA == 0 {
		h = 0
		i = E
		j = X
		goto d
	}
z:
	aB = m.G1
	Fn5725(m, aB+76030, 41, aB+2436)
	a = m.M
	Fn5773(m, K, b+84, b+92, b+88)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[529])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bJ == 0 {
		goto aI
	}
	do = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	v = do
aJ:
	aC = 44
	if v != 0 {
		goto aK
	}
	h = 0
	i = E
	j = aC
	goto d
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if -1 < dh {
		goto j
	}
	if -1 < bD {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if di&1073741824 == 0 {
		goto j
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if dj&64 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if ax == 0 {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if 1 <= bE {
		goto aM
	}
	h = 0
	i = E
	j = X
	goto d
j:
	dm = m.Env.PyErr_GivenExceptionMatches(m, F, y)
	a = m.M
	aA = dm
	goto J
aL:
	az = F
aN:
	if az == 0 {
		goto aO
	}
	bH = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bH == y {
		goto z
	}
	az = bH
	goto aN
aM:
	ay = ax + 16
	bF = bE
aP:
	dk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dk == y {
		goto z
	}
	bG = bF + -1
	if bG != 0 {
		ay = ay + 4
		bF = bG
		goto aP
	}
	h = 0
	i = E
	j = X
	goto d
aO:
	dl = m.G14
	aA = base.B2i32(y == dl)
	goto J
aI:
	dp = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	v = dp
	goto aJ
aK:
	dq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[530])))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bL == 0 {
		goto aQ
	}
	ds = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, v, bK)
	a = m.M
	w = ds
aR:
	if w == 0 {
		h = v
		i = E
		j = aC
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	du = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[531])))
	dv = m.G5
	if aD == dv {
		goto aS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(bO)+84))
	dx = m.G17
	if bO == dx {
		goto L
	}
	if dw&268435456 == 0 {
		goto L
	}
aS:
	dy = m.Env.PyNumber_Remainder(m, aD, w)
	a = m.M
	G = dy
aT:
	if G != 0 {
		goto aU
	}
	h = 0
	i = w
	j = aC
	goto d
aQ:
	dt = m.Env.PyObject_GetAttr(m, v, bK)
	a = m.M
	w = dt
	goto aR
L:
	dz = m.Env.PyUnicode_Format(m, aD, w)
	a = m.M
	G = dz
	goto aT
aU:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	L = Fn5724(m, dB, b+76, -2147483647)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if L == 0 {
		goto A
	}
	dC = m.G5
	Fn5774(m, L, dC)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	h = bR
	i = 0
	j = 43
	goto d
aG:
	dE = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(b1 <= 1073741823) {
		d = h
		e = i
		p = j
		q = dE + 2436
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	dF = m.G1
	if b2 != 0 {
		d = h
		e = i
		p = j
		q = dF + 2436
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dG = m.G1
	d = h
	e = i
	p = j
	q = dG + 2436
	goto b
R:
	Fn5774(m, N, 0)
	a = m.M
	dK = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(b3 <= 1073741823) {
		k = Z
		l = dK + 2436
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	dL = m.G1
	if b4 != 0 {
		k = Z
		l = dL + 2436
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	dM = m.G1
	k = Z
	l = dM + 2436
	goto c
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(ca <= 1073741823) {
		d = ab
		e = 0
		p = k
		q = l
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		d = ab
		e = 0
		p = k
		q = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ab
	e = 0
	p = k
	q = l
	goto b
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, dW, b, dX, bf, bg, bG, bh, dY, dZ, z, aC, d0, d1, d2, aD int32
	var bH, bi, bI, j, bJ, aE, d3, d4, d5, bK, bL, bM, d6, bj, d7, aj int32
	var bN, bO, d8, d9, ea, bP, t, eb, ec, bk, bl, bQ, bR, bS, bT, Y int32
	var ak, bU, bV, bW, n, bX, bY, bZ, b0, b1, ed, ee, b2, b3, b4, b5 int32
	var aF, al, ef, b6, aG, eg, bm, aH, aI, aJ, b7, aK, d, am, an, e int32
	var q, f, g, h, i, eh, ei, b8, ej, bn, b9, bo, ca, cb, bp, bq int32
	var cc, cd, ek, el, em, ce, cf, cg, ch, Z, c, ci, en, eo, cj, ck int32
	var aL, cl, ep, br, aM, cm, eq, bs, aN, cn, er, co, bt, cp, cq, ao int32
	var es, et, eu, ev, cr, cs, ew, ex, ey, aO, ct, aP, cu, aQ, cv, bu int32
	var cw, bv, cx, cy, cz, cA, ap, aq, ar, as, cB, cC, k, cD, cE, ez int32
	var eA, at, w, bw, eB, cF, A, eC, aa, eD, au, eE, eF, cG, cH, cI int32
	var cJ, cK, cL, cM, l, o, r, p, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var eG, cV, eH, bx, eI, av, cW, cX, eJ, eK, eL, cY, u, eM, eN, by int32
	var bz, cZ, c0, c1, c2, aw, ab, c3, c4, c5, s, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, aR, dg, eO, eP, dh, di, bA, aS, aT, ax, ay int32
	var dj, dk, eQ, eR, eS, eT, eU, bB, aU, aV, aW, aX, bC, dl, dm, x int32
	var B, C, D, E, F, G, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var bD, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, H, I, J, K, L int32
	var N, ac, O, P, Q, R, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var az, ad, ae, af, ag, ah, ai, dH, eV, a8, bE, a9, ba, bb, bc, bd int32
	var dI, S, T, U, V, W, X, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, y, v, be, dT, dU, dV, aA, aB int32
	var eW int64
	_, _, _, _, _ = d2, d5, ev, ey, eU
	bF = 0
	dW = m.G0
	b = dW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	dX = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[532])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	if l3 == bF {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto a
	}
	if bf == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 21583
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 98896
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aE+98279, b+48)
	a = m.M
a:
	dV = m.G1
	Fn7465(m, dV+21579, 977, dV+1473)
	a = m.M
	aA = 0
	aB = b
f:
	m.G0 = aB + 128
	return aA
c:
	be = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if be == 0 {
		aA = y
		aB = v
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dT {
		aA = y
		aB = v
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dU
	if dU != 0 {
		aA = y
		aB = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aA = y
	aB = v
	goto f
ae:
	bM = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[533])))
	bj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[534])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, d6, bj, d7)
	a = m.M
	if aj == 0 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bN {
		t = aj
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bN + 1
	t = aj
G:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ec = m.G43
	if eb == ec {
		goto ag
	}
	Y = 0
	ak = t
	bU = b + 116
	bV = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	bW = 0
	n = Fn7449(m, ak, bU, bV, bW)
	a = m.M
	if Y == bW {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	if n == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ed = m.G20
	if b1 == ed {
		goto ai
	}
	ee = m.G21
	if b1 != ee {
		goto aj
	}
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b2 <= 1073741823 {
		goto ak
	}
	aK = 0
	d = n
	am = 0
l:
	an = 0
	e = an
	q = aK
	f = an
	g = an
	h = an
	i = an
d:
	if am != 0 {
		goto al
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eh != ei {
		goto am
	}
	if b8 <= q {
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ej+q<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if b9 < 1073741824 {
		cb = b9
		bp = bn
		goto I
	}
	bq = bn
J:
	Z = q + 1
	c = bq
an:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G21
	if ci == en {
		goto ao
	}
	eo = m.G20
	if ci != eo {
		goto ap
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != 4 {
		ao = cj
		goto K
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cl {
		br = ck
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl + 1
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = ep
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cm {
		bs = br
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cm + 1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = eq
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cn {
		co = bs
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cn + 1
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = er
as:
	bt = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cp <= 1073741823 {
		bv = bt
		cx = aN
		cy = aM
		cz = aL
		cA = cp
		goto L
	}
	ap = bt
	aq = aN
	ar = aM
	as = aL
M:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		l = ap
		o = aq
		r = ar
		p = as
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC == 0 {
		cI = ap
		cJ = c
		cK = aq
		cL = ar
		cM = as
		goto N
	}
	l = ap
	o = aq
	r = ar
	p = as
h:
	if i == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	eG = m.G5
	if l == eG {
		e = l
		q = Z
		g = o
		h = r
		i = p
		goto d
	}
	cV = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[533])))
	bx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[535])))
	eI = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, eH, bx, eI)
	a = m.M
	if av == 0 {
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cW {
		u = av
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cW + 1
	u = av
O:
	eM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eN = m.G43
	if eM == eN {
		goto au
	}
	aw = u
	ab = 0
	c3 = -2147483645
	c4 = b + 112 | 4
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	c5 = 0
	s = Fn7449(m, aw, c4, c3, c5)
	a = m.M
	if ab == c5 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
P:
	if s == 0 {
		goto r
	}
	if f == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dc = m.G5
	if s == dc {
		e = l
		q = Z
		f = dc
		g = o
		h = r
		i = p
		goto d
	}
	dd = 0
	de = m.Env.PySequence_Contains(m, j, s)
	a = m.M
	if dd <= de {
		goto aw
	}
	dh = 989
ax:
	di = 0
	aY = di
	aZ = dh
	a0 = p
	a1 = l
	a2 = o
	a3 = r
	a4 = d
	a5 = s
	a6 = di
	a7 = dd
t:
	H = aY
	I = aZ
	J = a0
	K = a1
	L = a2
	N = a3
	ac = a4
	O = a5
	P = 0
	Q = a6
	R = a7
u:
	dx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dx {
		goto Q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dy
	if dy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if R == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if P == 0 {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ad = I
	ae = J
	af = K
	ag = L
	ah = N
	ai = O
e:
	dH = m.G1
	Fn7465(m, dH+21579, ad, dH+1473)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = 0
	bE = eV
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
ay:
	if 1073741823 < bE {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto y
	}
	dI = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	S = a8
	T = a9
	U = ba
	V = bb
	W = bc
	X = bd
y:
	if T == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if W == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	if V == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	if U == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if X == 0 {
		y = S
		v = b
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dR {
		y = S
		v = b
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dS
	if dS != 0 {
		y = S
		v = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	y = S
	v = b
	goto c
az:
	if z == 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
D:
	bI = 0
	j = m.Env.PyList_New(m, bI)
	a = m.M
	if j != 0 {
		goto ae
	}
	bJ = m.G1
	Fn7465(m, bJ+21579, 983, bJ+1473)
	a = m.M
	y = bI
	v = b
	goto c
E:
	if l2 != 1 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	bi = aD
	goto D
F:
	bh = 0
	dY = m.G1
	dZ = Fn7598(m, l3, l1+l2<<2, b+112, bh, b+108, l2, bf, dY+21583, bh)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dZ < bh {
		goto az
	}
	if l2 != 0 {
		bi = z
		goto D
	}
	if z != 0 {
		bi = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 21583
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 98896
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aC+98279, b+80)
	a = m.M
	goto a
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	goto F
k:
	az = 0
	ad = 984
	ae = az
	af = az
	ag = az
	ah = az
	ai = az
	goto e
af:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aC
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bO, d9)
	a = m.M
	if ea == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bP = Fn7466(m, bj)
	a = m.M
	if bP == 0 {
		goto k
	}
	t = bP
	goto G
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bQ + 1
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bR + 1
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	Y = bl
	ak = bk
	bU = b + 112
	bV = 2
	goto ah
S:
	bD = 0
	aY = bD
	aZ = dq
	a0 = dr
	a1 = ds
	a2 = dt
	a3 = du
	a4 = dv
	a5 = dw
	a6 = bD
	a7 = bD
	goto t
b:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	dp = 984
	if F == 0 {
		ad = dp
		ae = B
		af = C
		ag = D
		ah = E
		ai = G
		goto e
	}
	dq = dp
	dr = B
	ds = C
	dt = D
	du = E
	dv = F
	dw = G
	goto S
U:
	if 1073741823 < bm {
		aK = aH
		d = aI
		am = aJ
		goto l
	}
	b7 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		aK = aH
		d = aI
		am = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aK = aH
	d = aI
	am = aJ
	goto l
aj:
	b5 = 0
	aF = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aF != 0 {
		goto aF
	}
	al = 0
	x = n
	B = b5
	C = al
	D = al
	E = al
	F = al
	G = al
	goto b
ak:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	b4 = 0
	bm = b3
	aH = b4
	aI = n
	aJ = b4
	goto U
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ef)+112))
	if b6 == 0 {
		aG = 0
		x = n
		B = b5
		C = aG
		D = aG
		E = aG
		F = aF
		G = aG
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = eg
	aH = -1
	aI = aF
	aJ = b6
	goto U
aG:
	aY = bB
	aZ = 984
	a0 = i
	a1 = e
	a2 = g
	a3 = h
	a4 = d
	a5 = f
	a6 = ay
	a7 = ax
	goto t
V:
	bC = 984
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dl {
		H = aU
		I = bC
		J = i
		K = e
		L = g
		N = h
		ac = d
		O = f
		P = aW
		Q = aX
		R = aV
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		H = aU
		I = bC
		J = i
		K = e
		L = g
		N = h
		ac = d
		O = f
		P = aW
		Q = aX
		R = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = aU
	I = bC
	J = i
	K = e
	L = g
	N = h
	ac = d
	O = f
	P = aW
	Q = aX
	R = aV
	goto u
i:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto W
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eQ = Fn7469(m)
	a = m.M
	if eQ != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	eR = m.G1
	eS = m.G25
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+49421, b+32)
	a = m.M
aH:
	bB = 0
	if w == bB {
		goto aG
	}
	aU = bB
	aV = ax
	aW = 0
	aX = ay
	goto V
r:
	bA = 0
	aY = bA
	aZ = 986
	a0 = p
	a1 = l
	a2 = o
	a3 = r
	a4 = d
	a5 = f
	a6 = bA
	a7 = bA
	goto t
X:
	dh = 990
	goto ax
g:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if cg <= 1073741823 {
		goto aI
	}
	S = j
	T = i
	U = e
	V = g
	W = h
	X = f
	goto y
al:
	cc = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cc != 0 {
		Z = q
		c = cc
		goto an
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto g
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn7464(m, cd, el)
	a = m.M
	if em != 0 {
		goto aJ
	}
	dq = 984
	dr = i
	ds = e
	dt = g
	du = h
	dv = d
	dw = f
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
	bq = bp
	goto J
am:
	if b8 <= q {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		bq = bo
		goto J
	}
	cb = ca
	bp = bo
	goto I
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aI:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	a8 = j
	bE = ch
	a9 = i
	ba = e
	bb = g
	bc = h
	bd = f
	goto ay
N:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	l = cI
	o = cK
	r = cL
	p = cM
	goto h
ap:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k == 0 {
		x = c
		B = i
		C = e
		D = g
		E = h
		F = d
		G = f
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	w = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto aK
	}
	bw = 0
	aS = bw
	aT = ez + 24710
	ax = bw
	ay = bw
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cA + 1
	ap = bv
	aq = cx
	ar = cy
	as = cz
	goto M
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ct {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ct + 1
aM:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cu + 1
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cv + 1
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cw {
		ap = bu
		aq = aQ
		ar = aP
		as = aO
		goto M
	}
	bv = bu
	cx = aQ
	cy = aP
	cz = aO
	cA = cw
	goto L
K:
	if ao < 5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	es = m.G1
	et = m.G25
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+98363, b)
	a = m.M
	x = c
	B = i
	C = e
	D = g
	E = h
	F = d
	G = f
	goto b
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cq == 4 {
		goto aL
	}
	ao = cq
	goto K
aP:
	if ao < 0 {
		x = c
		B = i
		C = e
		D = g
		E = h
		F = d
		G = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	cr = m.G1
	if ao == 1 {
		goto aQ
	}
	cs = 24710
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr + cs
	ew = m.G25
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cr+49421, b+16)
	a = m.M
	x = c
	B = i
	C = e
	D = g
	E = h
	F = d
	G = f
	goto b
aQ:
	cs = 98896
	goto aR
aK:
	eB = m.G1
	cF = 0
	A = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if A == 0 {
		aS = 1
		aT = eB + 98896
		ax = 0
		ay = cF
		goto i
	}
	eC = m.G1
	aa = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aa == 0 {
		aS = 2
		aT = eC + 24710
		ax = A
		ay = cF
		goto i
	}
	eD = m.G1
	au = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if au == 0 {
		aS = 3
		aT = eD + 24710
		ax = A
		ay = aa
		goto i
	}
	eE = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eF = Fn7596(m, eE, 4)
	a = m.M
	if !(0 <= eF) {
		aU = au
		aV = A
		aW = k
		aX = aa
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		l = au
		o = aa
		r = A
		p = w
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		l = au
		o = aa
		r = A
		p = w
		goto h
	}
	cI = au
	cJ = k
	cK = aa
	cL = A
	cM = w
	goto N
at:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto aS
	}
	eJ = m.G11
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cX, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cY = Fn7466(m, bx)
	a = m.M
	if cY == 0 {
		goto r
	}
	u = cY
	goto O
au:
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cZ + 1
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c0 + 1
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	aw = by
	ab = bz
	c3 = 4
	c4 = b + 112
	goto av
aw:
	if de != 0 {
		e = l
		q = Z
		f = s
		g = o
		h = r
		i = p
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if df <= aR {
		goto ab
	}
	if aR <= df>>1 {
		goto ab
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	eO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(eO+aR<<2))) = s
	e = l
	q = Z
	f = s
	g = o
	h = r
	i = p
	goto d
ab:
	eP = m.Env.PyList_Append(m, j, s)
	a = m.M
	if eP != -1 {
		e = l
		q = Z
		f = s
		g = o
		h = r
		i = p
		goto d
	}
	goto X
	goto X
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, cR, c, cS, an, ao, a2, ap, cT, cU, F, ac, cV, cW, cX, ad int32
	var a3, G, a4, cY, cZ, a5, a6, ae, c0, c1, c2, a7, a8, af, c3, a9 int32
	var ba, d, aq, bb, s, t, c4, c5, bc, c6, ar, bd, as, be, at, bf int32
	var au, bg, bh, c7, c8, c9, bi, bj, da, av, bk, db, dc, bl, b, K int32
	var bm, bn, dd, bo, de, bp, df, dg, i, aw, H, dh, L, di, dj, ax int32
	var dk, dl, dm, v, dn, do, dp, dq, dr, ay, bq, br, bs, ds, N, bt int32
	var bu, dt, ag, du, bv, dv, dw, O, bw, bx, dx, by, dy, dz, j, az int32
	var dA, P, dB, dC, aA, dD, dE, dF, w, dG, dH, dI, dJ, dK, aB, bz int32
	var bA, bB, dL, Q, bC, bD, bE, dM, dN, bF, bG, bH, bI, ah, dO, bJ int32
	var e, ai, aC, q, u, dP, dQ, bK, dR, aD, bL, aE, bM, aF, bN, aG int32
	var bO, bP, dS, dT, dU, bQ, bR, f, R, bS, bT, dV, bU, dW, bV, dX int32
	var dY, k, aH, dZ, S, d0, d1, aI, d2, d3, d4, x, d5, d6, d7, d8 int32
	var d9, aJ, bW, bX, ea, T, bY, bZ, b0, eb, ec, b1, b2, b3, b4, aj int32
	var ed, b5, aK, g, ak, I, B, ee, ef, b6, eg, aL, b7, aM, b8, aN int32
	var b9, aO, ca, cb, eh, ei, ej, cc, cd, ce, h, cf, cg, ek, ch, el int32
	var ci, em, en, l, cj, eo, U, ep, eq, aP, er, es, et, y, eu, ev int32
	var ew, ex, ey, aQ, ck, cl, ez, V, cm, cn, eA, co, eB, cp, eC, eD int32
	var W, cq, cr, cs, ct, cu, cv, cw, cx, cy, aR, aS, aT, aU, X, Y int32
	var Z, al, aV, aW, aX, cz, cA, cB, aY, n, z, r, A, o, p, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aZ, a0, C, D, cN, cO int32
	var J, E, am, cP, cQ, aa, ab int32
	var eE int64
	_, _ = cX, c2
	a1 = 0
	cR = m.G0
	c = cR - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a1
	cS = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eE
	if l3 == a1 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto b
	}
	if an == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 57239
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 98896
	c0 = m.G10
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, ae+98279, c)
	a = m.M
b:
	ba = m.G1
	Fn7966(m, ba+57202, 699, ba+1698)
	a = m.M
	aa = 0
	ab = c
e:
	m.G0 = ab + 80
	return aa
f:
	am = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if am == 0 {
		aa = J
		ab = E
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		aa = J
		ab = E
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		aa = J
		ab = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aa = J
	ab = E
	goto e
c:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		J = D
		E = c
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		J = D
		E = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	J = D
	E = c
	goto f
C:
	if aZ == 0 {
		J = a0
		E = c
		goto f
	}
	C = aZ
	D = a0
	goto c
D:
	cM = m.G1
	Fn7966(m, cM+57202, cL, cM+1698)
	a = m.M
	aZ = cK
	a0 = 0
	goto C
a:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if o == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	cK = z
	cL = A
	goto D
F:
	aY = 0
	n = aY
	z = cz
	r = cA
	A = cB
	o = aY
	p = aY
	goto a
G:
	s = 0
	t = bb
g:
	if aq != 0 {
		goto al
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 != c5 {
		goto am
	}
	if bc <= t {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c6+t<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bd < 1073741824 {
		at = ar
		bf = bd
		goto H
	}
	au = ar
I:
	b = au
	K = t + 1
an:
	if s == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	dd = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[537])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bp == 0 {
		goto ao
	}
	df = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	i = df
ap:
	aw = 703
	H = 0
	if i == H {
		al = aw
		goto x
	}
	dh = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[538])))
	di = m.G5
	if L != di {
		goto aq
	}
	dj = m.G5
	if i != dj {
		goto i
	}
	N = 1
j:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if N == 0 {
		goto ar
	}
	du = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[539])))
	if ag == 0 {
		goto as
	}
	dv = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	O = dv
at:
	if O != 0 {
		goto au
	}
	al = 704
x:
	aV = b
	aW = al
	aX = 0
K:
	n = 0
	z = aV
	r = d
	A = aW
	o = aX
	p = H
	goto a
av:
	af = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if af != 0 {
		goto aw
	}
	cK = 0
	cL = 702
	goto D
ax:
	if F == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cY = m.G20
	if a4 == cY {
		goto ay
	}
	cZ = m.G21
	if a4 != cZ {
		goto av
	}
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		a6 = 0
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	a6 = 0
az:
	d = G
	aq = a6
	bb = 0
	goto G
A:
	if l2 != 1 {
		goto ak
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	G = ad
	goto y
B:
	ap = 0
	cT = m.G1
	cU = Fn8112(m, l3, l1+l2<<2, c+64, ap, c+76, l2, an, cT+57239, ap)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cU < ap {
		goto ax
	}
	if l2 != 0 {
		G = F
		goto y
	}
	if F != 0 {
		G = F
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 57239
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 98896
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ac+98279, c+32)
	a = m.M
	goto b
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	goto B
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	if a9 != 0 {
		d = af
		aq = a9
		bb = -1
		goto G
	}
	cz = 0
	cA = af
	cB = 702
	goto F
d:
	aV = X
	aW = Y
	aX = Z
	goto K
z:
	n = aS
	z = aR
	r = d
	A = aT
	o = aU
	p = 0
	goto a
L:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	C = cw
	D = cx
	goto c
M:
	n = g
	z = h
	r = d
	A = cj
	o = e
	p = l
	goto a
aC:
	eA = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[539])))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cp == 0 {
		goto aD
	}
	eC = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, h, co)
	a = m.M
	W = eC
aE:
	if W != 0 {
		goto aF
	}
	n = g
	z = h
	r = d
	A = 710
	o = e
	p = H
	goto a
h:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	da = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[540])))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		bl = av
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bk + 1
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[540])))
	bl = dc
aG:
	aZ = s
	a0 = bl
	goto C
al:
	bg = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bg != 0 {
		b = bg
		K = t
		goto an
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto h
	}
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = Fn7990(m, bh, c8)
	a = m.M
	if c9 != 0 {
		goto aH
	}
	cz = s
	cA = d
	cB = 702
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
	au = at
	goto I
am:
	if bc <= t {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		au = as
		goto I
	}
	at = as
	bf = be
	goto H
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ao:
	dg = m.Env.PyObject_GetAttr(m, b, bo)
	a = m.M
	i = dg
	goto ap
aI:
	ds = m.Env.PyUnicode_Equal(m, i, L)
	a = m.M
	N = base.B2i32(ds != 0)
	goto j
i:
	v = m.Env.PyObject_RichCompare(m, i, L, int32(2))
	a = m.M
	if v == 0 {
		X = b
		Y = aw
		Z = i
		goto d
	}
	dn = m.G31
	if v == dn {
		goto O
	}
	do = m.G30
	if v == do {
		goto O
	}
	dp = m.G5
	if v != dp {
		goto aJ
	}
O:
	dq = m.G31
	ay = base.B2i32(v == dq)
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	bs = 0
	if bs <= ay {
		N = ay
		goto j
	}
	aR = b
	aS = bs
	aT = aw
	aU = i
	goto z
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G35
	if ax == dk {
		goto i
	}
	dl = m.G36
	if ax != dl {
		goto aL
	}
	if i != L {
		goto i
	}
	N = 1
	goto j
aL:
	dm = m.G17
	if ax != dm {
		goto i
	}
	if i != L {
		goto aI
	}
	N = 1
	goto j
aJ:
	dr = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ay = dr
	goto aK
ar:
	dx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[537])))
	if ag == 0 {
		goto aM
	}
	dy = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, by)
	a = m.M
	j = dy
aN:
	az = 705
	if j == 0 {
		al = az
		goto x
	}
	dA = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[541])))
	dB = m.G5
	if P != dB {
		goto aO
	}
	dC = m.G5
	if j != dC {
		goto k
	}
	Q = 1
l:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if Q == 0 {
		s = b
		t = K
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dM = m.G20
	if bE == dM {
		goto aP
	}
	dN = m.G21
	if bE != dN {
		goto aQ
	}
aP:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		e = b
		ai = bF
		aC = bF
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
	bH = 0
	e = b
	ai = bH
	aC = bH
R:
	q = b
	u = aC
m:
	if ai != 0 {
		goto aR
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G20
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dP != dQ {
		goto aS
	}
	if bK <= u {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dR+u<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bL < 1073741824 {
		aF = aD
		bN = bL
		goto S
	}
	aG = aD
T:
	f = aG
	R = u + 1
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	dV = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[537])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bV == 0 {
		goto aU
	}
	dX = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	k = dX
aV:
	aH = 707
	if k == 0 {
		X = f
		Y = aH
		Z = e
		goto d
	}
	dZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[542])))
	d0 = m.G5
	if S != d0 {
		goto aW
	}
	d1 = m.G5
	if k != d1 {
		goto o
	}
	T = 1
p:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if T == 0 {
		q = f
		u = R
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G20
	if b0 == eb {
		goto aX
	}
	ec = m.G21
	if b0 != ec {
		goto aY
	}
aX:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		aK = b1
		g = f
		ak = b1
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
	b3 = 0
	aK = b3
	g = f
	ak = b3
W:
	I = aK
	B = f
aZ:
	if ak != 0 {
		goto a0
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = m.G20
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ee != ef {
		goto a1
	}
	if b6 <= I {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(eg+I<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b7 < 1073741824 {
		aN = aL
		b9 = b7
		goto X
	}
	aO = aL
Y:
	ce = I + 1
	h = aO
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto Z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ek = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[537])))
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if ci == 0 {
		goto a3
	}
	em = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, h, ch)
	a = m.M
	l = em
a4:
	cj = 709
	if l != 0 {
		goto a5
	}
	n = g
	z = h
	r = d
	A = cj
	o = e
	p = H
	goto a
as:
	dw = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	O = dw
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		C = b
		D = O
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		C = b
		D = O
		goto c
	}
	cw = b
	cx = O
	cy = d
	goto L
aM:
	dz = m.Env.PyObject_GetAttr(m, b, by)
	a = m.M
	j = dz
	goto aN
a6:
	dL = m.Env.PyUnicode_Equal(m, j, P)
	a = m.M
	Q = base.B2i32(dL != 0)
	goto l
k:
	w = m.Env.PyObject_RichCompare(m, j, P, int32(2))
	a = m.M
	if w == 0 {
		X = b
		Y = az
		Z = j
		goto d
	}
	dG = m.G31
	if w == dG {
		goto aa
	}
	dH = m.G30
	if w == dH {
		goto aa
	}
	dI = m.G5
	if w != dI {
		goto a7
	}
aa:
	dJ = m.G31
	aB = base.B2i32(w == dJ)
a8:
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto ab
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	bB = 0
	if aB < bB {
		aR = b
		aS = bB
		aT = az
		aU = j
		goto z
	}
	Q = aB
	goto l
aO:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dD = m.G35
	if aA == dD {
		goto k
	}
	dE = m.G36
	if aA != dE {
		goto a9
	}
	if j != P {
		goto k
	}
	Q = 1
	goto l
a9:
	dF = m.G17
	if aA != dF {
		goto k
	}
	if j != P {
		goto a6
	}
	Q = 1
	goto l
a7:
	dK = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aB = dK
	goto a8
aQ:
	bI = 706
	ah = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if ah == 0 {
		al = bI
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	if bJ == 0 {
		X = b
		Y = bI
		Z = ah
		goto d
	}
	e = ah
	ai = bJ
	aC = -1
	goto R
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		s = q
		t = K
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		s = q
		t = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = q
	t = K
	goto g
aR:
	bO = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bO != 0 {
		f = bO
		R = u
		goto aT
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto n
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn7990(m, bP, dT)
	a = m.M
	if dU != 0 {
		goto ba
	}
	aV = q
	aW = 706
	aX = e
	goto K
S:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
	aG = aF
	goto T
aS:
	if bK <= u {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+16+u<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bM {
		aG = aE
		goto T
	}
	aF = aE
	bN = bM
	goto S
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aU:
	dY = m.Env.PyObject_GetAttr(m, f, bU)
	a = m.M
	k = dY
	goto aV
bb:
	ea = m.Env.PyUnicode_Equal(m, k, S)
	a = m.M
	T = base.B2i32(ea != 0)
	goto p
o:
	x = m.Env.PyObject_RichCompare(m, k, S, int32(2))
	a = m.M
	if x != 0 {
		goto bc
	}
	n = k
	z = f
	r = d
	A = aH
	o = e
	p = H
	goto a
aW:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d2 = m.G35
	if aI == d2 {
		goto o
	}
	d3 = m.G36
	if aI != d3 {
		goto bd
	}
	if k != S {
		goto o
	}
	T = 1
	goto p
bd:
	d4 = m.G17
	if aI != d4 {
		goto o
	}
	if k != S {
		goto bb
	}
	T = 1
	goto p
bc:
	d5 = m.G31
	if x == d5 {
		goto ac
	}
	d6 = m.G30
	if x == d6 {
		goto ac
	}
	d7 = m.G5
	if x != d7 {
		goto be
	}
ac:
	d8 = m.G31
	aJ = base.B2i32(x == d8)
bf:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto ad
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	if bX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	if aJ < 0 {
		aR = f
		aS = k
		aT = aH
		aU = e
		goto z
	}
	T = aJ
	goto p
be:
	d9 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aJ = d9
	goto bf
aY:
	b4 = 708
	aj = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aj == 0 {
		X = f
		Y = b4
		Z = e
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	if b5 != 0 {
		aK = -1
		g = aj
		ak = b5
		goto W
	}
	n = aj
	z = f
	r = d
	A = b4
	o = e
	p = H
	goto a
q:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		q = B
		u = R
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		q = B
		u = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = B
	u = R
	goto m
a0:
	ca = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ca != 0 {
		ce = I
		h = ca
		goto a2
	}
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto q
	}
	eh = m.G22
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Fn7990(m, cb, ei)
	a = m.M
	if ej != 0 {
		goto bg
	}
	n = g
	z = B
	r = d
	A = 708
	o = e
	p = H
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(aN))) = b9 + 1
	aO = aN
	goto Y
a1:
	if b6 <= I {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+16+I<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b8 {
		aO = aM
		goto Y
	}
	aN = aM
	b9 = b8
	goto X
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a3:
	en = m.Env.PyObject_GetAttr(m, h, ch)
	a = m.M
	l = en
	goto a4
a5:
	eo = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[538])))
	ep = m.G5
	if U != ep {
		goto bh
	}
	eq = m.G5
	if l != eq {
		goto r
	}
	V = 1
s:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if V == 0 {
		I = ce
		B = h
		goto aZ
	}
	goto aC
bi:
	ez = m.Env.PyUnicode_Equal(m, l, U)
	a = m.M
	V = base.B2i32(ez != 0)
	goto s
r:
	y = m.Env.PyObject_RichCompare(m, l, U, int32(2))
	a = m.M
	if y == 0 {
		goto M
	}
	eu = m.G31
	if y == eu {
		goto af
	}
	ev = m.G30
	if y == ev {
		goto af
	}
	ew = m.G5
	if y != ew {
		goto bj
	}
af:
	ex = m.G31
	aQ = base.B2i32(y == ex)
bk:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if aQ < 0 {
		goto M
	}
	V = aQ
	goto s
bh:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G35
	if aP == er {
		goto r
	}
	es = m.G36
	if aP != es {
		goto bl
	}
	if l != U {
		goto r
	}
	V = 1
	goto s
bl:
	et = m.G17
	if aP != et {
		goto r
	}
	if l != U {
		goto bi
	}
	V = 1
	goto s
bj:
	ey = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aQ = ey
	goto bk
aD:
	eD = m.Env.PyObject_GetAttr(m, h, co)
	a = m.M
	W = eD
	goto aE
aF:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ah
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		C = h
		D = W
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv == 0 {
		cw = h
		cx = W
		cy = g
		goto L
	}
	C = h
	D = W
	goto c
}
func Fn8338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aQ, c4, aa, aR, az, aS, aA, c5, c6, aB, c7, c8, c9, da int32
	var ab, db, dc, dd, aC, de, df, dg, ac, dh, di, dj, g, aT, dk, dl int32
	var dm, dn, do, ad, aU, aV, ae, aW, aX, aY, dp, aZ, Q, dq, a0, dr int32
	var ds, f, dt, du, dv, dw, a1, a2, af, a3, y, a4, a5, dx, aD, dy int32
	var R, a6, a7, dz, dA, dB, a8, a9, n, dC, ba, dD, bb, dE, dF, o int32
	var S, bc, bd, T, aE, e, dG, be, dH, bf, dI, dJ, h, bg, dK, dL int32
	var dM, dN, bh, bi, bj, bk, bl, bm, bn, aF, bo, bp, aG, bq, br, bs int32
	var bt, dO, c, d, dP, aH, bu, dQ, dR, bv, dS, dT, bw, dU, bx, dV int32
	var dW, i, dX, dY, dZ, d0, by, bz, bA, bB, bC, d1, bD, d2, aI, d3 int32
	var U, bE, bF, d4, d5, d6, bG, d7, aJ, d8, V, bH, bI, d9, ea, eb int32
	var bJ, p, ec, ed, aK, aL, bK, bL, bM, bN, z, O, bO, bP, ee, A int32
	var bQ, ag, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, q, ef, eg int32
	var aM, aN, b2, b3, b4, b5, P, B, b6, b7, eh, C, b8, ah, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, ci, cj, ck, cl, cm, ei, cn, ej, co, ek, el int32
	var j, cp, cq, em, en, D, cr, aO, cs, ct, cu, eo, cv, ep, cw, eq int32
	var er, E, cx, cy, aw, cz, cA, cB, cC, W, X, Y, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, F, k, u, v, l, w, cN, cO, cP, cQ int32
	var cR, aP, r, s, t, cS, G, H, I, J, cT, cU, K, L, N, cV int32
	var cW, cX, cY, x, ax, cZ, c0, ay, c1, c2, Z int32
	var es int64
	_, _, _, _ = da, dd, dj, do
	c3 = m.G0
	b = c3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aQ = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	es = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = es
	if l3 == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto c
	}
	if aa == 0 {
		goto v
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 68026
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 98896
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ab+98279, b+16)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	aY = m.G1
	Fn7966(m, aY+67999, 2847, aY+1698)
	a = m.M
	Z = 0
g:
	m.G0 = b + 128
	return Z
X:
	dp = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[546])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a0 == 0 {
		goto Y
	}
	dr = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	f = dr
Z:
	if f == 0 {
		goto k
	}
	dt = m.G31
	if f == dt {
		goto w
	}
	du = m.G30
	if f == du {
		goto w
	}
	dv = m.G5
	if f != dv {
		goto aa
	}
w:
	dw = m.G31
	a3 = base.B2i32(f == dw)
ab:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 != 0 {
		goto ac
	}
	if 1073741823 < y {
		goto x
	}
	a4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	a5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[547])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[548])))
	dy = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aD, dy)
	a = m.M
	if R == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		n = R
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a6 + 1
	n = R
y:
	dC = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[549])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bb == 0 {
		goto ae
	}
	dE = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, n, ba)
	a = m.M
	o = dE
af:
	if o != 0 {
		goto ag
	}
	S = 0
	ap = 2849
	aq = n
	ar = S
	as = S
	at = S
	au = S
	av = S
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		F = ap
		k = ar
		u = as
		v = at
		l = au
		w = av
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cj
	if cj == 0 {
		cG = ap
		cH = aq
		cI = ar
		cJ = as
		cK = at
		cL = au
		cM = av
		goto z
	}
	F = ap
	k = ar
	u = as
	v = at
	l = au
	w = av
d:
	if k == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	cR = m.G1
	Fn7966(m, cR+67999, F, cR+1698)
	a = m.M
	aP = 0
	if u == aP {
		K = aP
		L = v
		N = w
		goto n
	}
	G = u
	H = aP
	I = v
	J = w
h:
	cT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cT {
		K = H
		L = I
		N = J
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cU
	if cU != 0 {
		K = H
		L = I
		N = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	K = H
	L = I
	N = J
n:
	if N == 0 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cW
	if cW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if L == 0 {
		x = K
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		x = K
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		x = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = K
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		Z = x
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c1 {
		Z = x
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c2
	if c2 != 0 {
		Z = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Z = x
	goto g
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto X
	}
	aT = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT + 68026
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aT+90986, b+48)
	a = m.M
	goto c
U:
	aC = 0
	de = m.G1
	df = Fn8112(m, l3, aR, b+96, aC, b+88, l2, aa, de+68026, aC)
	a = m.M
	if df < aC {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dg != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 68026
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 98896
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ac+98279, b+64)
	a = m.M
	goto c
v:
	if l2 != 1 {
		goto W
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 68026
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aB+90986, b)
	a = m.M
	goto c
V:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	aA = 0
	c5 = m.G1
	c6 = Fn8112(m, l3, aR, b+96, aA, b+88, l2, aa, c5+68026, aA)
	a = m.M
	if c6 < aA {
		goto c
	}
	goto A
Y:
	ds = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	f = ds
	goto Z
a:
	cS = m.G1
	Fn7966(m, cS+67999, s, cS+1698)
	a = m.M
	G = e
	H = 0
	I = r
	J = t
	goto h
z:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	F = cG
	k = cI
	u = cJ
	v = cK
	l = cL
	w = cM
	goto d
q:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if cD <= 1073741823 {
		goto aj
	}
	F = W
	k = Y
	u = e
	v = d
	l = 0
	w = c
	goto d
e:
	ei = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[550])))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if co == 0 {
		goto ak
	}
	ek = m.T0[co].(func(*base.Module, int32, int32) int32)(m, g, cn)
	a = m.M
	j = ek
al:
	cp = 2856
	if j == 0 {
		r = d
		s = cp
		t = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	D = m.Env.PyObject_VectorcallMethod(m, en, b+96, int32(-2147483646), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto r
	}
	aO = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		ct = aO
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs
an:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if D == 0 {
		r = d
		s = cp
		t = c
		goto a
	}
	eo = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[550])))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cw == 0 {
		goto ao
	}
	eq = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, g, cv)
	a = m.M
	E = eq
ap:
	cx = 2856
	if E != 0 {
		goto aq
	}
	W = cx
	X = D
	Y = 0
	goto q
B:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
ar:
	ck = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl
	if cl != 0 {
		goto e
	}
	cm = ah
	goto B
s:
	if aj == 0 {
		F = ai
		k = ak
		u = al
		v = am
		l = an
		w = ao
		goto d
	}
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	av = ao
	goto ah
b:
	dG = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[552])))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bf == 0 {
		goto as
	}
	dI = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, g, be)
	a = m.M
	h = dI
at:
	if h != 0 {
		goto au
	}
	bg = 0
	r = bg
	s = 2850
	t = bg
	goto a
C:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aE
	goto b
ac:
	if 1073741823 < y {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	if y == 1073741823 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		aE = f
		goto C
	}
	e = f
	goto b
k:
	a9 = m.G1
	Fn7966(m, a9+67999, 2849, a9+1698)
	a = m.M
	x = 0
	goto i
aa:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ab
	}
	af = 0
	ai = 2849
	aj = f
	ak = a1
	al = af
	am = af
	an = af
	ao = af
	goto s
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto av
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, a7, dA)
	a = m.M
	if dB == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a8 = Fn7969(m, aD)
	a = m.M
	if a8 != 0 {
		n = a8
		goto y
	}
	goto k
ae:
	dF = m.Env.PyObject_GetAttr(m, n, ba)
	a = m.M
	o = dF
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	if T == 1073741823 {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		e = o
		goto b
	}
	aE = o
	goto C
as:
	dJ = m.Env.PyObject_GetAttr(m, g, be)
	a = m.M
	h = dJ
	goto at
au:
	dK = m.G31
	if h == dK {
		goto E
	}
	dL = m.G30
	if h == dL {
		goto E
	}
	dM = m.G5
	if h != dM {
		goto aw
	}
E:
	dN = m.G31
	bk = base.B2i32(h == dN)
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if bk == 0 {
		goto ay
	}
	bn = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[553])))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bo {
		c = aF
		goto G
	}
	br = bo
	bs = bn + 837812
	bt = aF
az:
	*(*int32)(unsafe.Add(a, uint32(bt))) = br + 1
	dO = *(*int32)(unsafe.Add(a, uint32(bs)))
	c = dO
G:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto aA
	}
	r = 0
	s = 2851
	t = c
	goto a
aw:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bh <= bi {
		bk = bi
		goto ax
	}
	bj = 0
	F = 2850
	k = h
	u = e
	v = bj
	l = bh
	w = bj
	goto d
ay:
	bp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[554])))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		c = aG
		goto G
	}
	br = bq
	bs = bp + 837808
	bt = aG
	goto az
aA:
	dP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[540])))
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bu {
		bv = aH
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bu + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[540])))
	bv = dR
aB:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bv
	dT = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[555])))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bx == 0 {
		goto aC
	}
	dV = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, Q, bw)
	a = m.M
	i = dV
aD:
	if i != 0 {
		goto aE
	}
	r = d
	s = 2852
	t = c
	goto a
aC:
	dW = m.Env.PyObject_GetAttr(m, Q, bw)
	a = m.M
	i = dW
	goto aD
aE:
	dX = m.G31
	if i == dX {
		goto H
	}
	dY = m.G30
	if i == dY {
		goto H
	}
	dZ = m.G5
	if i != dZ {
		goto aF
	}
H:
	d0 = m.G31
	bA = base.B2i32(i == d0)
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d1 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[547])))
	if bA == 0 {
		goto aH
	}
	d2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[556])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, bD, aI, d3)
	a = m.M
	if U == 0 {
		goto aI
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		q = U
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bE + 1
	q = U
J:
	ef = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eg = m.G43
	if ef == eg {
		goto aJ
	}
	P = q
	B = 0
	b6 = b + 96 | 4
	b7 = -2147483644
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	eh = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[557])))
	if C == 0 {
		cg = P
		ch = B
		goto aL
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8 + 1
aM:
	ah = m.Env.PyObject_Vectorcall(m, P, b6, b7, C)
	a = m.M
	if B == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto L
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if ah != 0 {
		goto ar
	}
	cf = 0
	cg = cf
	ch = cf
aL:
	ai = 2853
	aj = cg
	ak = ch
	al = e
	am = d
	an = 0
	ao = c
	goto s
aF:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if by <= bz {
		bA = bz
		goto aG
	}
	W = 2852
	X = i
	Y = by
	goto q
aH:
	d7 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[558])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bD, aJ, d8)
	a = m.M
	if V == 0 {
		goto aN
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		p = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bH + 1
	p = V
M:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G43
	if ec == ed {
		goto aO
	}
	z = 0
	O = p
	bO = b + 96 | 4
	bP = -2147483644
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	ee = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[557])))
	if A == 0 {
		bY = z
		bZ = O
		goto aQ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aR:
	ag = m.Env.PyObject_Vectorcall(m, O, bO, bP, A)
	a = m.M
	if z == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if ag != 0 {
		goto aS
	}
	bX = 0
	bY = bX
	bZ = bX
aQ:
	ai = 2855
	aj = bY
	ak = 0
	al = e
	am = d
	an = bZ
	ao = c
	goto s
aI:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto P
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bF, d5)
	a = m.M
	if d6 != 0 {
		goto aT
	}
	r = d
	s = 2853
	t = c
	goto a
P:
	bG = Fn7969(m, aI)
	a = m.M
	if bG != 0 {
		q = bG
		goto J
	}
	r = d
	s = 2853
	t = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aN:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bI, ea)
	a = m.M
	if eb != 0 {
		goto aU
	}
	r = d
	s = 2855
	t = c
	goto a
Q:
	bJ = Fn7969(m, aJ)
	a = m.M
	if bJ != 0 {
		p = bJ
		goto M
	}
	r = d
	s = 2855
	t = c
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aO:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
aV:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bL + 1
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	z = aL
	O = aK
	bO = b + 96
	bP = 5
	goto aP
aS:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto e
	}
	cm = ag
	goto B
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	P = aM
	B = aN
	b6 = b + 96
	b7 = 5
	goto aK
ak:
	el = m.Env.PyObject_GetAttr(m, g, cn)
	a = m.M
	j = el
	goto al
ao:
	er = m.Env.PyObject_GetAttr(m, g, cv)
	a = m.M
	E = er
	goto ap
aq:
	cy = 0
	aw = Fn8185(m, D, E, cy)
	a = m.M
	if aw == cy {
		W = cx
		X = D
		Y = E
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		G = e
		H = aw
		I = d
		J = c
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		G = e
		H = aw
		I = d
		J = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = e
	H = aw
	I = d
	J = c
	goto h
aj:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	cF = 0
	if cE != 0 {
		F = W
		k = Y
		u = e
		v = d
		l = cF
		w = c
		goto d
	}
	cG = W
	cH = X
	cI = Y
	cJ = e
	cK = d
	cL = cF
	cM = c
	goto z
}
func Fn8606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cS, b, c, cT, ax, ay, aP, cU, cV, q, ai, cW, cX, cY, aj int32
	var aQ, d, aR, cZ, aS, c0, aT, c1, ak, c2, c3, c4, aU, aV, c5, g int32
	var aW, c6, aX, c7, aY, c8, c9, r, R, da, db, h, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, dc, a9, dd, ba, de, df, e, dg, bb, dh int32
	var di, dj, bc, dk, dl, bd, dm, dn, be, bf, az, s, bg, bh, do, dp int32
	var aA, aB, bi, bj, dq, k, y, bk, bl, aC, t, bm, bn, bo, S, l int32
	var n, bp, dr, ds, aD, bq, br, aE, bs, bt, dt, u, bu, du, dv, T int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, dw, v, w, dx, aF, bF int32
	var dy, f, aG, bG, dz, bH, bI, bJ, bK, i, bL, bM, U, dA, dB, o int32
	var bN, dC, bO, dD, bP, dE, dF, j, bQ, aH, dG, bR, dH, bS, dI, dJ int32
	var z, bT, bU, dK, dL, p, bV, bW, bX, bY, bZ, aI, b0, dM, dN, b1 int32
	var dO, dP, dQ, dR, al, dS, dT, A, b2, b3, b4, aJ, b5, b6, b7, dU int32
	var B, b8, dV, dW, V, b9, ca, cb, cc, dX, dY, cd, ce, dZ, d0, d1 int32
	var cf, cg, ch, ci, cj, ck, cl, C, D, E, F, G, H, I, J, K int32
	var L, x, N, cm, cn, am, an, ao, ap, aq, ar, as, co, cp, W, X int32
	var Y, Z, aa, ab, at, cq, cr, cs, ct, cu, aK, aL, ac, aM, ad, au int32
	var cv, av, cw, cx, cy, cz, cA, cB, cC, d2, aN, cD, cE, cF, aO, cG int32
	var O, P, ae, Q, cH, cI, cJ, cK, aw, cL, cM, cN, cO, cP, cQ, cR int32
	var af, ag int32
	var d3 int64
	_, _, _, _ = cY, c4, dj, dR
	ah = 0
	cS = m.G0
	b = cS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == ah {
		af = b
		ag = ah
		goto e
	}
	cT = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	if l3 == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto a
	}
	if ax == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 63933
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 98896
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, ak+98279, b+32)
	a = m.M
a:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	cR = m.G1
	Fn8517(m, cR+63903, 69, cR+2022)
	a = m.M
	af = b
	ag = ah
e:
	m.G0 = af + 144
	return ag
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	if g != 0 {
		goto W
	}
	a6 = 0
	a7 = 76
X:
	cs = 0
	ct = a6
	cu = a7
Y:
	aK = 0
	aL = cs
	ac = aK
	aM = aK
	ad = aK
	au = ct
	cv = cu
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cw {
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cx
	if cx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
g:
	if ac == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	if ad == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	cC = m.G1
	Fn8517(m, cC+63903, cv, cC+2022)
	a = m.M
	if au != 0 {
		goto aa
	}
	O = aL
	P = b
	ae = 0
	Q = aM
w:
	if O == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	if Q == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if aw == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		af = P
		ag = ae
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		af = P
		ag = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = P
	ag = ae
	goto e
ab:
	c5 = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	g = c5
	goto v
ac:
	if q == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	cZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[560])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aT == aR {
		goto ab
	}
	c1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	g = c1
	goto v
s:
	if l2 != 1 {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	d = aj
	goto m
t:
	cU = m.G1
	cV = Fn8592(m, l3, l1+l2<<2, b+96, c, b+92, l2, ax, cU+63933, 1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cV < 0 {
		goto ac
	}
	if l2 != 0 {
		d = q
		goto m
	}
	if q != 0 {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 63933
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai + 98896
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ai+98279, b+64)
	a = m.M
	goto a
U:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	goto t
x:
	if 1073741823 < aN {
		goto y
	}
	cG = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	O = cF
	P = b
	ae = cE
	Q = cD
	goto w
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	aL = W
	ac = X
	aM = Y
	ad = Z
	au = ab
	cv = aa
	goto Z
z:
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < co {
		W = am
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cp
	if cp != 0 {
		W = am
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = am
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
	goto b
af:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	dc = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[561])))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if ba == a8 {
		goto ag
	}
	de = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	e = de
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if e != 0 {
		goto ai
	}
	cs = 0
	ct = h
	cu = 77
	goto Y
W:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
aj:
	c6 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[560])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aY == 0 {
		goto ak
	}
	c8 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, aX)
	a = m.M
	r = c8
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	if r != 0 {
		goto am
	}
	R = 0
	am = R
	an = g
	ao = R
	ap = R
	aq = R
	ar = 76
	as = R
	goto z
ak:
	c9 = m.Env.PyObject_GetAttr(m, d, aX)
	a = m.M
	r = c9
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = m.Env.PyObject_VectorcallMethod(m, db, b+96, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if h != 0 {
		goto af
	}
	a6 = a3
	a7 = 76
	goto X
ag:
	df = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	e = df
	goto ah
ai:
	dg = m.G5
	if e != dg {
		goto an
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 20833
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bb+98539, b)
	a = m.M
ao:
	bk = 0
	bl = 77
ap:
	aC = 0
	W = aC
	X = bk
	Y = aC
	Z = aC
	aa = bl
	ab = h
	goto b
D:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	l = S
	n = S
aq:
	bp = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ds = Fn8600(m, t, dr, b+128, b+132, b+136, bm)
	a = m.M
	switch ds + 1 {
	case 0:
		H = l
		I = S
		J = bp
		K = n
		L = bp
		x = t
		N = 77
		goto f
	case 1:
		goto ar
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	T = m.Env.PyObject_VectorcallMethod(m, dv, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	if T != 0 {
		goto at
	}
	by = 0
	H = aD
	I = by
	J = bx
	K = aE
	L = by
	x = t
	N = 78
f:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if I == 0 {
		W = H
		X = J
		Y = K
		Z = L
		aa = N
		ab = h
		goto b
	}
	am = H
	an = I
	ao = J
	ap = K
	aq = L
	ar = N
	as = h
	goto z
H:
	t = s
	bm = 0
	goto D
an:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = m.G9
	dl = m.G1
	if bc == dk {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[565])))
	dm = m.G28
	if bc != dm {
		goto av
	}
au:
	dn = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dn
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = e
		y = 1
		goto c
	}
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = be + bf
	k = e
	y = bf
c:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	if k != 0 {
		t = k
		bm = y
		goto D
	}
	goto ao
av:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	if bd == az {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	s = m.Env.PyObject_VectorcallMethod(m, bd, b+96, int32(-2147483647), int32(0))
	a = m.M
	if s != 0 {
		goto ax
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	bk = bg
	bl = 77
	goto ap
aw:
	dq = m.Env.PyObject_GetIter(m, e)
	a = m.M
	k = dq
	y = az
	goto c
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	do = m.G21
	if bh == do {
		goto H
	}
	dp = m.G20
	if bh == dp {
		goto H
	}
	aA = m.Env.PyObject_GetIter(m, s)
	a = m.M
	aB = 0
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		k = aA
		y = aB
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		k = aA
		y = aB
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = aA
	y = aB
	goto c
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bD = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dw = m.Env.PyDict_Size(m, c)
	a = m.M
	if bD != dw {
		cd = l
		ce = n
		goto J
	}
	v = l
	w = n
az:
	dx = m.Env.PyDict_Next(m, c, b+124, b+96, b+140)
	a = m.M
	if dx == 0 {
		goto aA
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bF {
		f = aF
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF + 1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = dy
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bG {
		bH = aG
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
	dz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bH = dz
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	if v == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bK
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	dA = m.Env.PyObject_HasAttrWithError(m, d, f)
	a = m.M
	switch dA + 1 {
	case 0:
		H = f
		I = U
		J = U
		K = i
		L = U
		x = c
		N = 80
		goto f
	case 1:
		goto aD
	default:
	}
	dU = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[563])))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b8 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	V = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if V != 0 {
		goto aF
	}
	C = f
	D = U
	E = 0
	F = i
	G = 84
d:
	H = C
	I = D
	J = E
	K = F
	L = 0
	x = c
	N = G
	goto f
at:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	l = aD
	n = aE
	goto aq
M:
	C = f
	D = 0
	E = ck
	F = i
	G = cl
	goto d
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if ci <= 1073741823 {
		goto aG
	}
	O = v
	P = b
	ae = h
	Q = w
	goto w
J:
	dZ = m.G1
	d0 = m.G6
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+42035)
	a = m.M
	cf = 0
	C = cd
	D = cf
	E = cf
	F = ce
	G = 79
	goto d
aH:
	cd = f
	ce = i
	goto J
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dB = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[566])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aI:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[560])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bP == 0 {
		goto aJ
	}
	dE = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	j = dE
aK:
	bQ = 83
	aH = 0
	if j == aH {
		C = f
		D = aH
		E = o
		F = i
		G = bQ
		goto d
	}
	dG = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[567])))
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bS == 0 {
		goto aL
	}
	dI = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, j, bR)
	a = m.M
	z = dI
aM:
	if z != 0 {
		goto aN
	}
	H = f
	I = aH
	J = o
	K = i
	L = j
	x = c
	N = bQ
	goto f
aJ:
	dF = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	j = dF
	goto aK
aL:
	dJ = m.Env.PyObject_GetAttr(m, j, bR)
	a = m.M
	z = dJ
	goto aM
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	p = m.Env.PyObject_VectorcallMethod(m, dL, b+96, int32(-2147483645), int32(0))
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bZ = 82
	aI = 0
	if p == aI {
		ck = aI
		cl = bZ
		goto M
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dM = m.G17
	if b0 == dM {
		goto aO
	}
	dN = m.G5
	if p != dN {
		b1 = m.G1
		dO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO
		dP = m.G10
		dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
		dR = m.Env.PyErr_Format(m, dQ, b1+24481, b+16)
		a = m.M
		C = f
		D = p
		E = aI
		F = i
		G = bZ
		goto d
	}
aO:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	A = Fn8511(m, dT, b+100, -2147483647, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	b4 = 81
	if A == 0 {
		ck = al
		cl = b4
		goto M
	}
	aJ = 0
	Fn8549(m, A, aJ, aJ)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	C = f
	D = aJ
	E = b7
	F = i
	G = b4
	goto d
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dY = m.Env.PyDict_Size(m, c)
	a = m.M
	if dX == dY {
		v = f
		w = i
		goto az
	}
	goto aH
aG:
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	aN = cj
	cD = w
	cE = h
	cF = v
	aO = h
	goto x
aa:
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	aN = d2
	cD = aM
	cE = 0
	cF = aL
	aO = au
	goto x
}
func Fn8825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, c, ap, cs, Q, aq, aa, ar, ab, as, ct, cu, ac, at, ad, au int32
	var R, cv, cw, cx, cy, cz, av, ae, af, aw, cA, ax, ay, ag, t, u int32
	var cB, cC, cD, cE, az, b, aA, f, cF, cG, cH, cI, aB, aC, aD, aE int32
	var cJ, aF, cK, aG, cL, cM, q, aH, cN, ah, cO, E, aI, aJ, cP, cQ int32
	var cR, aK, v, aL, aM, aN, aO, cS, cT, aP, cU, aQ, cV, aR, cW, cX int32
	var w, cY, cZ, S, aS, aT, aU, aV, aW, aX, n, aY, c0, ai, c1, F int32
	var aZ, a0, c2, c3, c4, a1, k, c5, a2, c6, a3, c7, c8, h, a4, a5 int32
	var a6, c9, da, a7, a8, aj, a9, ba, bb, db, dc, bc, dd, bd, de, df int32
	var r, be, dg, ak, dh, G, bf, bg, di, dj, dk, bh, x, bi, bj, bk int32
	var bl, dl, dm, bm, bn, dn, bo, do, bp, dp, dq, y, dr, ds, T, bq int32
	var br, bs, bt, bu, bv, g, bw, bx, dt, du, s, by, bz, bA, bB, bC int32
	var dv, al, dw, H, bD, bE, dx, dy, dz, bF, bG, dA, bH, dB, bI, dC int32
	var dD, z, dE, dF, j, bJ, bK, bL, bM, bN, bO, bP, dG, dH, U, bQ int32
	var am, bR, bS, bT, bU, bV, o, bW, bX, l, dI, bY, dJ, bZ, dK, dL int32
	var i, b0, b1, b2, dM, dN, b3, b4, an, b5, b6, b7, A, B, C, b8 int32
	var b9, I, J, K, ca, cb, cc, cd, ce, d, e, cf, cg, ao, dO, D int32
	var L, N, ch, p, V, ci, cj, W, ck, cl, O, X, dP, dQ, dR, Y int32
	var cm, cn, Z, co, cp, cq, P int32
	var dS int64
	_, _ = cx, dR
	cr = m.G0
	c = cr - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ap = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cs
	dS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dS
	if l3 == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto t
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto u
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 68399
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R + 24710
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+98279, c)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Z == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cq = m.G1
	Fn8725(m, cq+68348, 413, cq+801)
	a = m.M
	P = 0
e:
	m.G0 = c + 80
	return P
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Y == 0 {
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 68399
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 24710
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, X+98279, c+32)
	a = m.M
	goto c
U:
	O = t + 2
	goto b
V:
	O = t + 3
	goto b
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 1
W:
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cF = m.G31
	if b == cF {
		goto v
	}
	cG = m.G30
	if b == cG {
		goto v
	}
	cH = m.G5
	if b != cH {
		goto X
	}
v:
	cI = m.G31
	aC = base.B2i32(b == cI)
Y:
	if aC != 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	p = b
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W == 0 {
		P = p
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		P = p
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		P = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	P = p
	goto e
w:
	av = (2 - l2) & 3
	if av == 0 {
		ag = l2
		goto ab
	}
	ae = l2
	af = c + 72 + l2<<2
	aw = av
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if cA == 0 {
		O = ae
		goto b
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ae = ax
		af = af + 4
		aw = ay
		goto ac
	}
	ag = ax
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ag
	u = c + 72 + ag<<2
ad:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if cB == 0 {
		O = t
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cC != 0 {
		goto ae
	}
	O = t + 1
	goto b
R:
	cy = m.G1
	cz = Fn8772(m, l3, aq, c+56, c+72, l2, Q, cy+68399)
	a = m.M
	if cz < 0 {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	goto f
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	ct = m.G1
	cu = Fn8772(m, l3, aq, c+56, c+72, l2, Q, ct+68399)
	a = m.M
	if cu < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto u
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cD == 0 {
		goto U
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cE == 0 {
		goto V
	}
	az = t + 4
	if az != 2 {
		t = az
		u = u + 16
		goto ad
	}
	goto f
h:
	if 1073741823 < N {
		p = D
		goto g
	}
	ch = N + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		p = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = D
	goto g
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	D = cg
	L = ao
	N = dO
	goto h
a:
	cf = m.G1
	Fn8725(m, cf+68348, d, cf+801)
	a = m.M
	cg = 0
	ao = e
	goto x
X:
	aB = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto Y
	}
	d = 422
	e = b
	goto a
Z:
	cJ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[571])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aG == 0 {
		goto aj
	}
	cL = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	q = cL
ak:
	if q != 0 {
		goto al
	}
	d = 424
	e = b
	goto a
aa:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	D = b
	L = b
	N = aE
	goto h
aj:
	cM = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	q = cM
	goto ak
al:
	aH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[572])))
	ah = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[573])))
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ah, cO)
	a = m.M
	if E == 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		v = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aI + 1
	v = E
y:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if q != v {
		goto an
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if cT&16 != 0 {
		goto ao
	}
	n = b
l:
	aY = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[572])))
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[574])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ai, c1)
	a = m.M
	if F == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		k = F
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
	k = F
B:
	c5 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[575])))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a3 == 0 {
		goto aq
	}
	c7 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	h = c7
ar:
	if h != 0 {
		goto as
	}
	I = k
	J = 427
	K = n
C:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		d = J
		e = K
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		d = J
		e = K
		goto a
	}
	cc = I
	cd = J
	ce = K
at:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	d = cd
	e = ce
	goto a
am:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto au
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aJ, cQ)
	a = m.M
	if cR == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aK = Fn8727(m, ah)
	a = m.M
	if aK != 0 {
		v = aK
		goto y
	}
av:
	I = q
	J = 424
	K = b
	goto C
m:
	d = 427
	e = n
	goto a
an:
	dc = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[571])))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bd == 0 {
		goto aw
	}
	de = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, f, bc)
	a = m.M
	r = de
ax:
	if r != 0 {
		goto ay
	}
	d = 428
	e = b
	goto a
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
az:
	cU = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[576])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR == 0 {
		goto aA
	}
	cW = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, f, aQ)
	a = m.M
	w = cW
aB:
	if w != 0 {
		goto aC
	}
	I = b
	J = 426
	K = b
	goto C
aA:
	cX = m.Env.PyObject_GetAttr(m, f, aQ)
	a = m.M
	w = cX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	S = m.Env.PyObject_VectorcallMethod(m, cZ, c+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if S == 0 {
		d = 426
		e = b
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		n = S
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		n = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	n = S
	goto l
ap:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aD
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a0, c3)
	a = m.M
	if c4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a1 = Fn8727(m, ai)
	a = m.M
	if a1 == 0 {
		goto m
	}
	k = a1
	goto B
aq:
	c8 = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	h = c8
	goto ar
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	a7 = m.Env.PyObject_VectorcallMethod(m, da, c+56, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	aj = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		ba = aj
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9
aF:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if a7 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	D = a7
	L = n
	N = db
	goto h
aw:
	df = m.Env.PyObject_GetAttr(m, f, bc)
	a = m.M
	r = df
	goto ax
ay:
	be = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[572])))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[579])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ak, dh)
	a = m.M
	if G == 0 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		x = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	x = G
G:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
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
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	bm = dm & 268435456
	if r != x {
		goto aH
	}
	if bm != 0 {
		goto aI
	}
	g = b
o:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
aJ:
	bx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, du, c+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if s != 0 {
		goto aK
	}
	d = 437
	e = g
	goto a
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		d = B
		e = C
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		d = B
		e = C
		goto a
	}
	cc = A
	cd = B
	ce = C
	goto at
aG:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aL
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bg, dj)
	a = m.M
	if dk == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bh = Fn8727(m, ak)
	a = m.M
	if bh != 0 {
		x = bh
		goto G
	}
aM:
	A = r
	B = 428
	C = b
	goto i
p:
	dI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[582])))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bZ == 0 {
		goto aN
	}
	dK = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, l, bY)
	a = m.M
	i = dK
aO:
	if i != 0 {
		goto aP
	}
	A = l
	B = 438
	C = s
	goto i
aH:
	if bm != 0 {
		goto aQ
	}
	o = b
q:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		p = o
		goto g
	}
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	D = o
	L = o
	N = bX
	goto h
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aR:
	dn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[576])))
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bp == 0 {
		goto aS
	}
	dp = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, f, bo)
	a = m.M
	y = dp
aT:
	if y != 0 {
		goto aU
	}
	A = b
	B = 436
	C = b
	goto i
aS:
	dq = m.Env.PyObject_GetAttr(m, f, bo)
	a = m.M
	y = dq
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	T = m.Env.PyObject_VectorcallMethod(m, ds, c+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if T == 0 {
		d = 436
		e = b
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		g = T
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		g = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = T
	goto o
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bC = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[572])))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[574])))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dv, al, dw)
	a = m.M
	if H == 0 {
		goto aV
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		l = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	l = H
	goto p
aV:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto N
	}
	dx = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bE, dy)
	a = m.M
	if dz != 0 {
		goto aW
	}
	d = 438
	e = s
	goto a
N:
	bF = Fn8727(m, al)
	a = m.M
	if bF != 0 {
		l = bF
		goto p
	}
	d = 438
	e = s
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
aX:
	dA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[576])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bI == 0 {
		goto aY
	}
	dC = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, f, bH)
	a = m.M
	z = dC
aZ:
	if z != 0 {
		goto a0
	}
	A = b
	B = 441
	C = b
	goto i
aY:
	dD = m.Env.PyObject_GetAttr(m, f, bH)
	a = m.M
	z = dD
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	j = m.Env.PyObject_VectorcallMethod(m, dF, c+56, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
O:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bN = 441
	if j == 0 {
		d = bN
		e = b
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bO + 1
a1:
	bP = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	U = m.Env.PyObject_VectorcallMethod(m, dH, c+56, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto r
	}
	am = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		bS = am
		goto a2
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR
a2:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if U == 0 {
		d = bN
		e = b
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		o = U
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		o = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	o = U
	goto q
aN:
	dL = m.Env.PyObject_GetAttr(m, l, bY)
	a = m.M
	i = dL
	goto aO
aP:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b2 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	b3 = m.Env.PyObject_VectorcallMethod(m, dN, c+56, int32(-2147483646), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto s
	}
	an = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		b6 = an
		goto a4
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5
a4:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if b3 != 0 {
		cg = b3
		ao = s
		goto x
	}
	d = 438
	e = s
	goto a
}

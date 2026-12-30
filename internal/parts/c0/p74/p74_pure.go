//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p73"
	"unsafe"
)

func Fn365(m *base.Module) int32 {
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
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[253])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 84360
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 30144
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+122397, b)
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
	Fn388(m, cN+84341, 2710, cN+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 84360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 30144
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+122397, b+32)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[254])))
	a8 = Fn558(m, au, c4)
	a = m.M
	if 0 <= a8 {
		goto ai
	}
	g = 2720
a:
	cA = m.G1
	Fn388(m, cA+84341, g, cA+2351)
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
	cX = Fn524(m, l3, aX, b+64, ap, b+80, l2, N, cW+84360, ap)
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
	cS = Fn524(m, l3, aX, b+64, al, b+80, l2, N, cR+84360, al)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	P = 2721
	c7 = m.G25
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	w = Fn399(m, c8, b+68, -2147483647)
	a = m.M
	if w == a9 {
		g = P
		goto a
	}
	ba = 0
	Fn401(m, w, ba, ba)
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
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[256])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[257])))
	av = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[258])))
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
	cv = Fn399(m, J, ct, cu)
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
	Fn388(m, cn+84341, cm, cn+2351)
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
	Fn388(m, cl+84341, Z, cl+2351)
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[259])))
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
	bq = Fn410(m, av)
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
	q = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[260])))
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
	y = Fn394(m, k, au, ay)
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[261])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[259])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[259])))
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
	bS = Fn630(m, l, s)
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[259])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[260])))
	u = Fn547(m, t, dM, 1, bZ)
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
	z = Fn394(m, u, au, b2)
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[261])))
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
func Fn916(m *base.Module) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	er = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(er, int64(32))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[265])))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266])))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267])))
	V = Fn937(m, b+156, b+160, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268]))) = V
	if V == 0 {
		goto a
	}
	r = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	es = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(es, int64(32))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[265])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	W = Fn937(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[265])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	X = Fn937(m, b+148, b+160, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276]))) = X
	if X == 0 {
		goto a
	}
	G = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[265])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[274])))
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[278])))
	Y = Fn937(m, b+144, b+160, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[279]))) = Y
	if Y == 0 {
		goto a
	}
	H = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[274])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[281])))
	Z = Fn937(m, b+140, b+160, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[282]))) = Z
	if Z == 0 {
		goto a
	}
	I = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[265])))
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[274])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[284])))
	aa = Fn937(m, b+136, b+160, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[285]))) = aa
	if aa == 0 {
		goto a
	}
	J = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265])))
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[274])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	ab = Fn937(m, b+132, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[288]))) = ab
	if ab == 0 {
		goto a
	}
	K = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[265])))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[274])))
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[290])))
	ac = Fn937(m, b+128, b+160, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[291]))) = ac
	if ac == 0 {
		goto a
	}
	s = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[265])))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	ad = Fn937(m, b+124, b+160, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[295]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	af = Fn937(m, b+120, b+160, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300]))) = af
	if af == 0 {
		goto a
	}
	L = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[265])))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[302])))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[303])))
	ag = Fn937(m, b+116, b+160, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[304]))) = ag
	if ag == 0 {
		goto a
	}
	e = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	ah = Fn937(m, b+112, b+160, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309]))) = ah
	if ah == 0 {
		goto a
	}
	N = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[311])))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[312])))
	ai = Fn937(m, b+108, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[313]))) = ai
	if ai == 0 {
		goto a
	}
	t = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[265])))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	aj = Fn937(m, b+104, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[317]))) = aj
	if aj == 0 {
		goto a
	}
	O = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[265])))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[319])))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[320])))
	ak = Fn937(m, b+100, b+160, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[321]))) = ak
	if ak == 0 {
		goto a
	}
	P = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	cg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[323])))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[324])))
	al = Fn937(m, b+96, b+160, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[325]))) = al
	if al == 0 {
		goto a
	}
	u = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cj
	et = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(et, int64(32))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[327])))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[328])))
	am = Fn937(m, b+92, b+160, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[329]))) = am
	if am == 0 {
		goto a
	}
	v = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265])))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[331])))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[332])))
	an = Fn937(m, b+88, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[333]))) = an
	if an == 0 {
		goto a
	}
	w = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[265])))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[335])))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[336])))
	ao = Fn937(m, b+84, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337]))) = ao
	if ao == 0 {
		goto a
	}
	f = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	ap = Fn937(m, b+80, b+160, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343]))) = ap
	if ap == 0 {
		goto a
	}
	x = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[345])))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[346])))
	aq = Fn937(m, b+76, b+160, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[347]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[350])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	ar = Fn937(m, b+72, b+160, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[352]))) = ar
	if ar == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[265])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[354])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[355])))
	as = Fn937(m, b+68, b+160, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[356]))) = as
	if as == 0 {
		goto a
	}
	h = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[358])))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[359])))
	au = Fn937(m, b+64, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[360]))) = au
	if au == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[362])))
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[324])))
	aw = Fn937(m, b+60, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[363]))) = aw
	if aw == 0 {
		goto a
	}
	z = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265])))
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[365])))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[355])))
	ax = Fn937(m, b+56, b+160, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[366]))) = ax
	if ax == 0 {
		goto a
	}
	j = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = di
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	az = Fn937(m, b+52, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370]))) = az
	if az == 0 {
		goto a
	}
	k = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[372])))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	aB = Fn937(m, b+48, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374]))) = aB
	if aB == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[265])))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[376])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[377])))
	aC = Fn937(m, b+44, b+160, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[378]))) = aC
	if aC == 0 {
		goto a
	}
	l = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[380])))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[381])))
	aE = Fn937(m, b+40, b+160, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382]))) = aE
	if aE == 0 {
		goto a
	}
	B = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[265])))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[384])))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[377])))
	aF = Fn937(m, b+36, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[385]))) = aF
	if aF == 0 {
		goto a
	}
	C = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[265])))
	dP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[387])))
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[388])))
	aG = Fn937(m, b+32, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[389]))) = aG
	if aG == 0 {
		goto a
	}
	n = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[391])))
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[392])))
	aH = Fn937(m, b+28, b+160, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[393]))) = aH
	if aH == 0 {
		goto a
	}
	D = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[265])))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[395])))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[355])))
	aI = Fn937(m, b+24, b+160, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[396]))) = aI
	if aI == 0 {
		goto a
	}
	o = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d5
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[398])))
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[399])))
	aK = Fn937(m, b+20, b+160, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[400]))) = aK
	if aK == 0 {
		goto a
	}
	p = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eb
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	ec = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	ee = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[402])))
	ef = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[324])))
	aM = Fn937(m, b+16, b+160, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[403]))) = aM
	if aM == 0 {
		goto a
	}
	E = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265])))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[405])))
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[406])))
	aN = Fn937(m, b+12, b+160, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[407]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[265])))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[409])))
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[410])))
	aO = Fn937(m, b+8, b+160, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[411]))) = aO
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
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[412])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah + 112156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah + 122975
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ah+122397, b+16)
	a = m.M
c:
	cL = m.G1
	Fn1370(m, cL+112052, 331, cL+2711)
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
	Fn1370(m, cI+112052, Y, cI+2711)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[413])))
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
	cP = Fn1495(m, l3, l1+l2<<2, b+72, ay, b+68, l2, aw, cO+112156, ay)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 112156
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 122975
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+122397, b+48)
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
	aY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[414])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[415])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = Fn1362(m, c9, b+76, -2147483647)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[417])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[418])))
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
	be = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[418])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 25064
	dp = m.G4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, bg+122618, b)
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
	dE = Fn1509(m, H, bx, b+92, b+84, b+88, by)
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[416])))
	aJ = Fn1362(m, dG, b+76, -2147483647)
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
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[418])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	bt = Fn1362(m, dD, b+76, -2147483647)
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
	bi = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[419])))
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
	Fn1339(m, J)
	a = m.M
	Fn1339(m, I)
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
	bS = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[420])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[421])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[421])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[419])))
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
func Fn4744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, cR, b, c, cS, cT, ah, aJ, cU, cV, cW, cX, aK, ai, cY, aL int32
	var cZ, c0, B, aM, aN, c1, aO, c2, aj, c3, K, aP, aQ, c4, c5, c6 int32
	var aR, i, c7, c8, ak, al, aS, aT, aU, aV, aW, q, C, aX, c9, da int32
	var L, aY, db, aZ, a0, am, a1, a2, a3, a4, a5, N, a6, a7, dc, a8 int32
	var a9, r, dd, ba, bb, de, df, bc, d, bd, dg, be, bf, s, an, bg int32
	var bh, ao, dh, ap, o, di, W, aq, bi, bj, bk, bl, O, bm, bn, bo int32
	var bp, X, Y, bq, br, bs, bt, bu, bv, ar, bw, bx, dj, as, t, dk int32
	var by, at, bz, au, bA, dl, e, f, g, bB, dm, av, dn, P, bC, bD int32
	var do, dp, dq, bE, j, dr, bF, ds, bG, dt, du, h, aw, bH, bI, dv int32
	var bJ, ax, dw, bK, dx, dy, k, bL, dz, bM, dA, bN, dB, dC, u, bO int32
	var bP, dD, dE, Z, ay, bQ, bR, bS, bT, Q, D, bU, bV, dF, dG, dH int32
	var E, bW, bX, bY, bZ, b0, b1, dI, b2, b3, b4, b5, aa, b6, b7, b8 int32
	var b9, ca, cb, az, cc, cd, R, p, S, T, ce, cf, cg, ch, ci, cj int32
	var dJ, ck, dK, cl, dL, dM, dN, cm, dO, dP, dQ, dR, F, cn, co, cp int32
	var cq, dS, dT, aA, aB, cr, cs, aC, aD, aE, aF, ct, G, v, l, w int32
	var x, H, I, ab, dU, dV, cu, dW, dX, dY, U, n, cv, cw, cx, cy int32
	var dZ, d0, d1, d2, d3, aG, cz, cA, d4, d5, d6, d7, aH, d8, aI, d9 int32
	var ea, cB, cC, eb, cD, ac, ad, y, z, A, ae, cE, cF, cG, cH, cI int32
	var cJ, V, af, cK, cL, ag, cM, cN, ec, cO, ed, cP int32
	var cQ int64
	J = 0
	cR = m.G0
	b = cR - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cS {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		cP = J
	}
aa:
	m.G0 = b + 48
	return cP
v:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = ed
	goto aa
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto v
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cL
	if cL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cM {
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ec == 0 {
		goto e
	}
	cO = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, cO+97209, V, cO+2539)
	a = m.M
	goto e
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ae == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cG {
		goto k
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cH
	if cH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if A == 0 {
		V = y
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		V = y
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	if cJ != 0 {
		V = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	V = y
	goto c
g:
	y = ac
	z = 0
	A = ad
	goto f
w:
	y = 514
	z = 0
	A = cD
	goto f
d:
	cD = 0
	goto w
a:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < cC {
		goto e
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = cC + 1
	goto e
b:
	Fn4354(m, I)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	dU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4354(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn4354(m, G)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4354(m, dV)
	a = m.M
	cu = m.G1
	Fn4407(m, cu+96222, H, cu+2539)
	a = m.M
	Fn4680(m, l1, b+40, b+36, b+32)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	U = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if U == ab {
		goto l
	}
	n = Fn4443(m, l, U, 0)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	if n == 0 {
		goto l
	}
	dZ = m.G31
	if n == dZ {
		goto z
	}
	d0 = m.G30
	if n == d0 {
		goto z
	}
	d1 = m.G5
	if n != d1 {
		goto ab
	}
z:
	d2 = m.G31
	aG = base.B2i32(n == d2)
ac:
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		goto A
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if aG < 0 {
		goto l
	}
	if aG != 0 {
		goto ad
	}
	d4 = m.Env.PyThreadState_Get(m)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4437(m, d4, d5, d6, d7)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
l:
	Fn4706(m, l1, w, v, x)
	a = m.M
	cD = ab
	goto w
m:
	ct = 0
	G = ct
	v = aC
	l = aD
	w = aE
	x = aF
	H = 515
	I = ct
	goto b
n:
	aA = 0
	aB = 514
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		ac = aB
		ad = aA
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		ac = aB
		ad = aA
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = aB
	z = 0
	A = aA
	goto f
ae:
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetObject(m, dT, bf)
	a = m.M
	goto n
B:
	if S == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if R == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if p == 0 {
		goto a
	}
	dJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[422])))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(dK)+64))
	if cl != 0 {
		goto af
	}
	dL = m.Env.PyObject_Call(m, p, ck, int32(0))
	a = m.M
	F = dL
C:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if F == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cp {
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cq
	if cq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
ag:
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	R = e
	p = d
	S = f
	T = g
	goto B
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cQ
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cQ
	if l2 == 0 {
		aC = cb
		aD = b9
		aE = b8
		aF = ca
		goto m
	}
	R = cb
	p = b9
	S = b8
	T = ca
	goto B
Y:
	cT = m.G5
	if l2 == cT {
		goto ah
	}
	ah = 0
	aJ = 507
	if l2 == ah {
		ac = aJ
		ad = ah
		goto g
	}
	cU = m.G1
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+77816)
	a = m.M
	ac = aJ
	ad = ah
	goto g
ah:
	cX = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[423])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aL == 0 {
		goto ai
	}
	cZ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, ai, aK)
	a = m.M
	B = cZ
aj:
	if B != 0 {
		goto ak
	}
	V = 513
	goto c
ai:
	c0 = m.Env.PyObject_GetAttr(m, ai, aK)
	a = m.M
	B = c0
	goto aj
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c1 = m.G5
	if B == c1 {
		goto a
	}
	aO = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[424])))
	aj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[425])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aj, c3)
	a = m.M
	if K == 0 {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		i = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
	i = K
G:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c8 = m.G43
	if c7 == c8 {
		goto am
	}
	aW = b + 4
	q = 0
	C = i
	aX = -2147483648
an:
	c9 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	da = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	if L != 0 {
		goto ao
	}
	a6 = q
	a7 = C
ap:
	y = 514
	z = a6
	A = a7
	goto f
al:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	c4 = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, aQ, c5)
	a = m.M
	if c6 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aR = Fn4410(m, aj)
	a = m.M
	if aR == 0 {
		goto d
	}
	i = aR
	goto G
am:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	aW = b
	q = al
	C = ak
	aX = 1
	goto an
at:
	dc = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[427])))
	r = m.Env.X_PyType_Lookup(m, a8, a9)
	a = m.M
	if r == 0 {
		goto au
	}
	dd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dd)+136))
	if ba != 0 {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		d = r
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
	d = r
I:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	dg = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[428])))
	s = m.Env.X_PyType_Lookup(m, be, bf)
	a = m.M
	if s == bd {
		goto ae
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if bg != 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		ap = an
		o = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bh + 1
	ap = an
	o = s
J:
	di = m.G43
	if ap == di {
		goto ax
	}
	O = o
	bm = 0
	bn = b + 4
	bo = -2147483648
ay:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	X = Fn4403(m, O, bn, bo)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y == bp {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	if X == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = dj
az:
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	if t == 0 {
		goto aA
	}
	dk = m.G5
	if t != dk {
		goto aB
	}
aA:
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if by != 0 {
		as = by
		goto az
	}
	at = 0
	e = at
	f = at
	g = at
aC:
	bB = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[424])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[429])))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dm, av, dn)
	a = m.M
	if P == 0 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		j = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bC + 1
	j = P
N:
	dr = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[430])))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bG == 0 {
		goto aE
	}
	dt = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, j, bF)
	a = m.M
	h = dt
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	aw = 515
	if h != 0 {
		goto aG
	}
	G = j
	v = e
	l = d
	w = f
	x = g
	H = aw
	I = 0
	goto b
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aY + 1
aH:
	db = m.Env.PyObject_Vectorcall(m, C, aW, aX, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	if q == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		goto O
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a2
	if a2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != 0 {
		goto at
	}
	a6 = 0
	a7 = a3
	goto ap
av:
	bc = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, r, N, a8)
	a = m.M
	if bc == 0 {
		goto d
	}
	d = bc
	goto I
au:
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetObject(m, df, a9)
	a = m.M
	goto d
aw:
	ao = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, s, N, be)
	a = m.M
	if ao == 0 {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = dh
	o = ao
	goto J
ax:
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bi + 1
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto Q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	O = aq
	bm = W
	bn = b
	bo = 1
	goto ay
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bz + 1
aK:
	au = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bA + 1
aL:
	dl = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	e = t
	f = au
	g = dl
	goto aC
aD:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aM
	}
	do = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bD, dp)
	a = m.M
	if dq == 0 {
		aC = e
		aD = d
		aE = f
		aF = g
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bE = Fn4410(m, av)
	a = m.M
	if bE == 0 {
		aC = e
		aD = d
		aE = f
		aF = g
		goto m
	}
	j = bE
	goto N
aE:
	du = m.Env.PyObject_GetAttr(m, j, bF)
	a = m.M
	h = du
	goto aF
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto R
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	dv = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[423])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bK == 0 {
		goto aN
	}
	dx = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ax, bJ)
	a = m.M
	k = dx
aO:
	bL = 0
	if k != 0 {
		goto aP
	}
	G = 0
	v = e
	l = d
	w = f
	x = g
	H = 516
	I = bL
	goto b
aN:
	dy = m.Env.PyObject_GetAttr(m, ax, bJ)
	a = m.M
	k = dy
	goto aO
aP:
	dz = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[427])))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bN == 0 {
		goto aQ
	}
	dB = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, k, bM)
	a = m.M
	u = dB
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u != 0 {
		goto aS
	}
	G = k
	v = e
	l = d
	w = f
	x = g
	H = 516
	I = bL
	goto b
aQ:
	dC = m.Env.PyObject_GetAttr(m, k, bM)
	a = m.M
	u = dC
	goto aR
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = m.G43
	if dD == dE {
		goto aT
	}
	Q = h
	D = 0
	bU = b | 4
	bV = -2147483644
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	E = Fn4403(m, Q, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	if D == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if E != 0 {
		goto aV
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = 0
	v = e
	l = d
	w = f
	x = g
	H = aw
	I = dI
	goto b
aT:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ + 1
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bR + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	Q = Z
	D = ay
	bU = b
	bV = 5
	goto aU
aV:
	b2 = Fn4677(m, l0, E, b+44)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	if b2 == 1 {
		goto aY
	}
	if b2 == 0 {
		goto ag
	}
	G = 0
	v = e
	l = d
	w = f
	x = g
	H = aw
	I = b5
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
af:
	dM = m.G1
	dN = m.Env.Py_EnterRecursiveCall(m, dM+19140)
	a = m.M
	if dN != 0 {
		goto X
	}
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, p, ck, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cm != 0 {
		F = cm
		goto C
	}
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO != 0 {
		goto X
	}
	dP = m.G1
	dQ = m.G12
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+55227)
	a = m.M
X:
	F = 0
	goto C
ad:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4354(m, d8)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4354(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	ea = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4354(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn4706(m, l1, w, v, x)
	a = m.M
	goto a
ab:
	d3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aG = d3
	goto ac
}
func Fn4891(m *base.Module) int32 {
	a := m.M
	var A, b, n, c, o, j, B, C, D, E, p, e, F, G, H, I int32
	var J, K, q, h, L, N, O, P, Q, r, g, R, S, T, U, V int32
	var W, s, f, X, Y, Z, aa, ab, ac, ad, t, d, ae, af, ag, ah int32
	var ai, aj, ak, al, u, v, w, k, x, l, y, z, i int32
	var am int64
	A = m.G0
	b = A - 48
	m.G0 = b
	n = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = n
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	j = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[432])))
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[433])))
	E = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[434])))
	p = Fn4906(m, b+28, b+32, C, D, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[435]))) = p
	if p == o {
		goto a
	}
	e = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	am = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(am, int64(32))
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[440])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[441])))
	q = Fn4906(m, b+24, b+32, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[442]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[432])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[445])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[446])))
	r = Fn4906(m, b+20, b+32, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[447]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[432])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[450])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[451])))
	s = Fn4906(m, b+16, b+32, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[452]))) = s
	if s == 0 {
		goto a
	}
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[432])))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[450])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[455])))
	t = Fn4906(m, b+12, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[456]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[432])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[450])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[459])))
	u = Fn4906(m, b+8, b+32, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[460]))) = u
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = 0
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	k = 0
	if w == k {
		z = k
		goto c
	}
	i = k
b:
	m.G0 = b + 48
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	goto b
a:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		i = n
		goto b
	}
	l = -1
	y = x + l
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		i = l
		goto b
	}
	z = l
	goto c
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, c2, b, c3, aE, aF, a1, c4, c5, u, ad, c6, c7, c8, ae, a2 int32
	var v, a3, e, af, c9, da, db, a4, a5, dc, a6, dd, a7, de, df, i int32
	var a8, dg, dh, a9, ba, bb, ag, di, bc, bd, be, dj, aG, ah, ai, aj int32
	var bf, ak, d, R, bg, p, c, dk, dl, bh, dm, aH, bi, aI, bj, aJ int32
	var bk, aK, bl, bm, dn, do, dp, bn, bo, j, bp, dq, dr, bq, br, bs int32
	var al, ds, bt, bu, dt, aL, am, an, ao, bv, f, ap, S, q, k, du int32
	var dv, bw, dw, aM, bx, aN, by, bz, aO, aP, bA, bB, dx, dy, dz, bC int32
	var bD, bE, w, dA, dB, dC, bF, bG, bH, aq, aQ, dD, dE, dF, bI, bJ int32
	var dG, dH, l, bK, bL, bM, bN, bO, dI, dJ, ar, bP, aR, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, g, aS, bY, bZ, b0, b1, dK, dL, o, b2, b3 int32
	var aT, aU, dM, dN, dO, dP, b4, b5, b6, b7, b8, b9, ca, cb, cc, dQ int32
	var aV, as, dR, dS, dT, cd, r, ce, dU, dV, dW, cf, T, cg, ch, ci int32
	var dX, dY, U, cj, ck, at, au, cl, cm, av, aw, aW, V, W, X, cn int32
	var co, aX, x, ax, cp, cq, s, dZ, d0, d1, cr, cs, ct, h, cu, cv int32
	var d2, ay, d3, az, d4, d5, d6, d7, d8, d9, ea, eb, ec, aY, y, cw int32
	var cx, cy, ed, ee, ef, aA, cz, cA, cB, aB, aZ, eg, eh, ei, cC, cD int32
	var ej, ek, el, n, cE, cF, cG, cH, A, z, B, C, D, E, cI, cJ int32
	var aC, F, G, Y, H, I, J, cK, cL, cM, cN, Z, aa, ab, t, cO int32
	var cP, cQ, cR, cS, K, L, N, cT, O, P, Q, cU, cV, cW, cX, cY int32
	var cZ, aD, c0, c1, ac int32
	var em int64
	_, _ = c8, db
	a0 = 0
	c2 = m.G0
	b = c2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	c3 = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	if l3 == a0 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto b
	}
	if aE == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 103982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 122975
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, af+122397, b)
	a = m.M
b:
	cQ = m.G1
	Fn4905(m, cQ+103848, 29, cQ+2009)
	a = m.M
	ac = 0
e:
	m.G0 = b + 80
	return ac
k:
	if e == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if O == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if Q == 0 {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == 0 {
		ac = P
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c0 {
		ac = P
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c1
	if c1 != 0 {
		ac = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = P
	goto e
c:
	cT = m.G1
	Fn4905(m, cT+103848, L, cT+2009)
	a = m.M
	O = K
	P = a3
	Q = N
	goto k
C:
	cS = 0
	K = cS
	L = cR
	N = cS
	goto c
ad:
	dc = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[462])))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a7 == 0 {
		goto ae
	}
	de = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, v, a6)
	a = m.M
	i = de
af:
	if i != 0 {
		goto ag
	}
	cR = 33
	goto C
ah:
	if u == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	a3 = 0
	e = m.Env.PySet_New(m, a3)
	a = m.M
	if e != 0 {
		goto ad
	}
	cR = 32
	goto C
A:
	if l2 != 1 {
		goto ac
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	v = ae
	goto o
B:
	c4 = m.G1
	c5 = Fn4952(m, l3, l1+l2<<2, b+64, b+52, l2, aE, c4+103982)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c5 < 0 {
		goto ah
	}
	if l2 != 0 {
		v = u
		goto o
	}
	if u != 0 {
		v = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 103982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 122975
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ad+122397, b+32)
	a = m.M
	goto b
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	goto B
ae:
	df = m.Env.PyObject_GetAttr(m, v, a6)
	a = m.M
	i = df
	goto af
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G20
	if a8 == dg {
		goto ak
	}
	dh = m.G21
	if a8 != dh {
		goto al
	}
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a9 <= 1073741823 {
		goto am
	}
	ak = 0
	d = i
	R = 0
p:
	bg = b + 68
	p = ak
	c = 0
q:
	if R != 0 {
		goto an
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk != dl {
		goto ao
	}
	if bh <= p {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dm+p<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bi < 1073741824 {
		aJ = aH
		bk = bi
		goto D
	}
	aK = aH
E:
	x = aK
	ax = p + 1
ap:
	if c == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto aq
	}
	aC = 0
s:
	F = x
	G = aC
	Y = d
	H = 34
	I = 0
	J = 0
F:
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if G == 0 {
		Z = F
		aa = H
		ab = I
		t = J
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		Z = F
		aa = H
		ab = I
		t = J
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		Z = F
		aa = H
		ab = I
		t = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = F
	aa = H
	ab = I
	t = J
g:
	if t == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	K = Z
	L = aa
	N = ab
	goto c
d:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if B == 0 {
		Z = A
		aa = C
		ab = D
		t = E
		goto g
	}
	F = A
	G = 0
	Y = B
	H = C
	I = D
	J = E
	goto F
I:
	if 1073741823 < aG {
		ak = ah
		d = ai
		R = aj
		goto p
	}
	bf = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		ak = ah
		d = ai
		R = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ak = ah
	d = ai
	R = aj
	goto p
al:
	ag = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ag != 0 {
		goto ar
	}
	bd = 0
as:
	be = 0
	A = be
	z = i
	B = bd
	C = 33
	D = be
	E = 0
	goto d
am:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 0
	aG = ba
	ah = bb
	ai = i
	aj = bb
	goto I
at:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = dj
	ah = -1
	ai = ag
	aj = bc
	goto I
ar:
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(di)+112))
	if bc != 0 {
		goto at
	}
	bd = ag
	goto as
J:
	aX = 0
	F = c
	G = aX
	Y = cn
	H = co
	I = aX
	J = aX
	goto F
f:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	j = m.Env.PyObject_Dir(m, v)
	a = m.M
	if j != 0 {
		goto au
	}
	K = c
	L = 36
	N = 0
	goto c
an:
	bl = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bl != 0 {
		x = bl
		ax = p
		goto ap
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto f
	}
	dn = m.G22
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = Fn4953(m, bm, do)
	a = m.M
	if dp != 0 {
		goto av
	}
	cn = d
	co = 33
	goto J
D:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk + 1
	aK = aJ
	goto E
ao:
	if bh <= p {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		aK = aI
		goto E
	}
	aJ = aI
	bk = bj
	goto D
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
au:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dq = m.G20
	if bp == dq {
		goto aw
	}
	dr = m.G21
	if bp != dr {
		goto ax
	}
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq <= 1073741823 {
		goto ay
	}
	f = j
	ap = 0
	S = 0
u:
	q = ap
	k = 0
L:
	if S != 0 {
		goto az
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if du != dv {
		goto aA
	}
	if bw <= q {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dw+q<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bx < 1073741824 {
		bz = bx
		aO = aM
		goto M
	}
	aP = aM
N:
	g = aP
	aS = q + 1
aB:
	if k == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aC:
	b1 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	o = m.Env.PyObject_VectorcallMethod(m, dL, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	aT = 37
	aU = 0
	if o == aU {
		aW = aT
		goto w
	}
	dM = m.G31
	if o == dM {
		goto P
	}
	dN = m.G30
	if o == dN {
		goto P
	}
	dO = m.G5
	if o != dO {
		goto aD
	}
P:
	dP = m.G31
	b6 = base.B2i32(o == dP)
aE:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if b6 != 0 {
		q = aS
		k = g
		goto L
	}
	b9 = m.Env.PySet_Contains(m, e, g)
	a = m.M
	if -1 < b9 {
		cc = b9
		goto aF
	}
	ca = 0
	cb = Fn4954(m, e, g)
	a = m.M
	if cb < ca {
		av = aT
		aw = ca
		goto i
	}
	cc = cb
aF:
	if cc != 0 {
		q = aS
		k = g
		goto L
	}
	dQ = m.G1
	aV = 39
	as = m.Env.PyObject_Repr(m, g)
	a = m.M
	if as == 0 {
		aW = aV
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[465])))
	dS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dT = m.G17
	if dS == dT {
		r = as
		goto aG
	}
	cd = Fn4955(m, as, dR)
	a = m.M
	if cd == 0 {
		aW = aV
		goto w
	}
	r = cd
aG:
	ce = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	dW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	T = Fn4956(m, b+64, dW+41, cf<<25>>31+int32(uint32(cf)>>2)&7)
	a = m.M
	if T == 0 {
		V = aU
		W = aV
		X = r
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	U = Fn4898(m, dY, b+60, -2147483647)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	at = 38
	if U == 0 {
		av = at
		aw = ci
		goto i
	}
	au = 0
	Fn4957(m, U, au)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		av = at
		aw = au
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		av = at
		aw = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = 0
	W = at
	X = au
j:
	A = c
	z = f
	B = V
	C = W
	D = g
	E = X
	goto d
T:
	if 1073741823 < aL {
		f = am
		ap = an
		S = ao
		goto u
	}
	bv = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		f = am
		ap = an
		S = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = am
	ap = an
	S = ao
	goto u
ax:
	al = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if al != 0 {
		goto aH
	}
	cn = j
	co = 36
	goto J
ay:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	bs = 0
	aL = br
	am = j
	an = bs
	ao = bs
	goto T
aH:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	if bt == 0 {
		bu = 0
		A = c
		z = al
		B = j
		C = 36
		D = bu
		E = bu
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = dt
	am = al
	an = -1
	ao = bt
	goto T
w:
	V = aU
	W = aW
	X = 0
	goto j
i:
	V = 0
	W = av
	X = aw
	goto j
h:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto aI
	}
	dA = m.G1
	dB = m.G6
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.Env.PyErr_SetString(m, dC, dA+54429)
	a = m.M
	K = c
	L = 42
	N = k
	goto c
az:
	bA = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bA != 0 {
		g = bA
		aS = q
		goto aB
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto h
	}
	dx = m.G22
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = Fn4953(m, bB, dy)
	a = m.M
	if dz != 0 {
		goto aJ
	}
	bC = 0
	A = c
	z = f
	B = bC
	C = 36
	D = k
	E = bC
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bz + 1
	aP = aO
	goto N
aA:
	if bw <= q {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+16+q<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < by {
		aP = aN
		goto N
	}
	bz = by
	aO = aN
	goto M
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bG = b + 68
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[468])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[469])))
	if aQ != dD {
		goto aL
	}
	bI = 24
aM:
	bJ = *(*int32)(unsafe.Add(a, uint32(aq+bI)))
	if bJ == 0 {
		goto V
	}
	dG = m.T0[bJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, aq, bG, -2147483646, 0)
	a = m.M
	l = dG
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto W
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	bM = 42
	if l == 0 {
		K = c
		L = bM
		N = k
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + 1
aO:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ar = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto x
	}
	aR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		bR = aR
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ
aP:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ar == 0 {
		K = c
		L = bM
		N = k
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		O = c
		P = bV
		Q = k
		goto k
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	O = c
	P = bX
	Q = k
	goto k
V:
	dH = m.Env.PyObject_VectorcallDict(m, aq, bG, int32(-2147483646), int32(0))
	a = m.M
	l = dH
	goto aN
aL:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+85)))
	if dE&8 == 0 {
		goto V
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	bI = dF
	goto aM
aD:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto aE
	}
	V = o
	W = aT
	X = b4
	goto j
aq:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[470])))
	d1 = m.Env.PyObject_GetOptionalAttr(m, x, d0, b+64)
	a = m.M
	if d1 != 0 {
		goto aQ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cr + 1
aR:
	h = s
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	d2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[471])))
	if ay == 0 {
		goto aT
	}
	d3 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[472])))
	switch az + -128 {
	case 0:
		goto aU
	case 1:
		aY = az
		goto y
	case 2:
		goto aV
	default:
	}
	if az != 8 {
		aY = az
		goto y
	}
	d4 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	n = d4
a:
	if n == 0 {
		aC = h
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		p = ax
		c = x
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		p = ax
		c = x
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = ax
	c = x
	goto q
aQ:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != 0 {
		h = cs
		goto aS
	}
	ct = 0
	A = x
	z = s
	B = d
	C = 34
	D = ct
	E = ct
	goto d
aU:
	el = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, e, b+56, 1)
	a = m.M
	n = el
	goto a
z:
	cB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[469])))
	if aZ != eg {
		goto aW
	}
	cC = 24
aX:
	cD = *(*int32)(unsafe.Add(a, uint32(aB+cC)))
	if cD == 0 {
		goto aa
	}
	ej = m.T0[cD].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, bg, -2147483646, 0)
	a = m.M
	n = ej
	goto a
y:
	if aY&1 == 0 {
		goto z
	}
	y = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if y == 0 {
		aC = h
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[471])))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[472]))))
	if ed&2 == 0 {
		goto aZ
	}
	ee = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, e, y, 0)
	a = m.M
	aA = ee
a0:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		n = aA
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		n = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = aA
	goto a
aT:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[473])))
	if d7 != 0 {
		goto z
	}
	d8 = Fn4958(m)
	a = m.M
	if d8 < 0 {
		aC = h
		goto s
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[471])))
	if ea == 0 {
		goto z
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[472])))
	aY = ec
	goto y
aV:
	d5 = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b+56, 1, 0)
	a = m.M
	n = d5
	goto a
aZ:
	ef = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	aA = ef
	goto a0
aa:
	ek = m.Env.PyObject_VectorcallDict(m, aB, bg, int32(-2147483646), int32(0))
	a = m.M
	n = ek
	goto a
aW:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+85)))
	if eh&8 == 0 {
		goto aa
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	cC = ei
	goto aX
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cX, b, cY, al, am, aM, cZ, c0, s, S, c1, c2, c3, T, aN int32
	var o, t, aO, aP, c4, c5, h, aQ, aR, U, c6, c7, c8, aS, aT, c9 int32
	var da, db, dc, aU, aV, aW, aX, aY, dd, aZ, de, df, dg, a0, dh, an int32
	var di, J, a1, a2, dj, dk, dl, a3, k, dm, dn, ao, ap, a4, a5, a6 int32
	var a7, D, a8, K, a9, ba, E, bb, bc, bd, be, bf, do, bg, bh, bi int32
	var u, bj, dp, dq, dr, bk, bl, ds, dt, V, bm, bn, bo, bp, bq, br int32
	var du, dv, dw, dx, l, dy, aq, v, dz, bs, ar, bt, as, bu, dA, w int32
	var x, y, W, bv, dB, dC, dD, dE, bw, dF, bx, dG, dH, n, dI, by int32
	var dJ, bz, dK, dL, d, bA, bB, bC, X, bD, dM, dN, dO, dP, bE, dQ int32
	var bF, dR, dS, f, Y, bG, dT, dU, dV, dW, bH, dX, bI, dY, dZ, i int32
	var Z, d0, bJ, d1, bK, d2, d3, F, aa, bL, bM, d4, d5, ab, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, p int32
	var z, b4, b5, G, b6, at, b7, b8, b9, q, r, ca, L, cb, N, cc int32
	var c, j, cd, d6, au, d7, O, ce, cf, d8, d9, ea, cg, e, eb, ec int32
	var ed, ee, ch, ef, ci, av, cj, aw, ax, ck, cl, ay, cm, eg, P, cn int32
	var az, aA, co, eh, cp, aB, H, ei, ej, ek, ac, aC, cq, aD, cr, el int32
	var cs, aE, ct, em, cu, Q, aF, en, ad, cv, cw, eo, ep, ae, cx, cy int32
	var cz, cA, cB, cC, aG, af, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var aH, aI, aJ, aK, ag, ah, ai, aj, cN, cO, A, B, C, cP, cQ, cR int32
	var cS, g, cT, I, ak, cU, cV, cW, R int32
	var eq int64
	_, _, _, _, _, _, _, _, _ = c3, c8, dg, dr, dw, dD, dO, dV, ep
	aL = 0
	cX = m.G0
	b = cX - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	cY = m.G1
	eq = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eq
	if l3 == aL {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto d
	}
	if al == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U + 60159
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 122975
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, U+122397, b+96)
	a = m.M
d:
	cW = m.G1
	Fn6319(m, cW+60115, 251, cW+2662)
	a = m.M
	R = 0
i:
	m.G0 = b + 176
	return R
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ak == 0 {
		R = I
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		R = I
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV
	if cV != 0 {
		R = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	R = I
	goto i
a:
	cT = m.G1
	Fn6319(m, cT+60115, g, cT+2662)
	a = m.M
	I = 0
	goto k
ac:
	c9 = m.G31
	if h == c9 {
		goto z
	}
	da = m.G30
	if h == da {
		goto z
	}
	db = m.G5
	if h != db {
		goto ad
	}
z:
	dc = m.G31
	aW = base.B2i32(h == dc)
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aW == 0 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if dd != 0 {
		goto af
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 86082
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, aZ+76502, b)
	a = m.M
	g = 253
	goto a
ag:
	if s == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
ah:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aP
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	h = m.Env.PyObject_VectorcallMethod(m, c5, b+160, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if h != 0 {
		goto ac
	}
	g = 252
	goto a
x:
	if l2 != 1 {
		goto ab
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	o = T
	goto l
y:
	cZ = m.G1
	c0 = Fn6475(m, l3, l1+l2<<2, b+160, b+156, l2, al, cZ+60159)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c0 < 0 {
		goto ag
	}
	if l2 != 0 {
		o = s
		goto l
	}
	if s != 0 {
		o = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S + 60159
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S + 122975
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, S+122397, b+128)
	a = m.M
	goto d
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	goto y
C:
	g = 254
	goto a
j:
	if B == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if C == 0 {
		g = A
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		g = A
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cS
	if cS != 0 {
		g = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	g = A
	goto a
D:
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		A = ah
		B = ai
		C = aj
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO
	if cO != 0 {
		A = ah
		B = ai
		C = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	A = ah
	B = ai
	C = aj
	goto j
E:
	if aH == 0 {
		A = aI
		B = aJ
		C = aK
		goto j
	}
	ag = aH
	ah = aI
	ai = aJ
	aj = aK
	goto D
ad:
	aU = 0
	aV = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aU <= aV {
		aW = aV
		goto ae
	}
	aH = h
	aI = 252
	aJ = aU
	aK = 0
	goto E
F:
	Fn6477(m, l, x, w, y)
	a = m.M
	aH = cJ
	aI = cK
	aJ = cL
	aK = cM
	goto E
b:
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		I = cG
		goto k
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	I = cI
	goto k
af:
	a0 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[476])))
	an = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[477])))
	di = *(*int32)(unsafe.Add(a, uint32(an)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dh, an, di)
	a = m.M
	if J == 0 {
		goto ak
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		k = J
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a1 + 1
	k = J
G:
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dn = m.G43
	if dm == dn {
		goto al
	}
	D = 0
	a8 = b + 164
	K = k
	a9 = -2147483648
am:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	E = Fn6312(m, K, a8, a9)
	a = m.M
	if D == ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if E != 0 {
		goto an
	}
	g = 253
	goto a
ak:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto I
	}
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, a2, dk)
	a = m.M
	if dl != 0 {
		goto ao
	}
	g = 253
	goto a
I:
	a3 = Fn6322(m, an)
	a = m.M
	if a3 != 0 {
		k = a3
		goto G
	}
	g = 253
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
al:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a4 + 1
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	D = ap
	a8 = b + 160
	K = ao
	a9 = 1
	goto am
an:
	bf = 0
	do = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bg = Fn6508(m, do, E)
	a = m.M
	if !(bf <= bg) {
		ag = E
		ah = 253
		ai = 0
		aj = bf
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if bg == 0 {
		goto ar
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if u != 0 {
		goto as
	}
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj + 76563
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, bj+76502, b+80)
	a = m.M
	goto C
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bq != 0 {
		goto at
	}
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br + 86082
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, br+76502, b+16)
	a = m.M
	g = 255
	goto a
as:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk + 1
au:
	bl = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	V = m.Env.PyObject_VectorcallMethod(m, dt, b+160, int32(-2147483646), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if V == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto b
at:
	dx = m.G5
	if bq == dx {
		goto b
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aq = dy
av:
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	if v == 0 {
		goto aw
	}
	dz = m.G5
	if v != dz {
		goto ax
	}
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bs != 0 {
		aq = bs
		goto av
	}
	ar = 0
	w = ar
	x = ar
	y = ar
ay:
	W = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if W != 0 {
		goto az
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 66154
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bv+76502, b+32)
	a = m.M
	q = 257
c:
	r = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	if r != 0 {
		goto aA
	}
	ca = 0
	c = ca
	j = ca
o:
	cd = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[476])))
	au = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[480])))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d6, au, d7)
	a = m.M
	if O == 0 {
		goto aB
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		e = O
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ce + 1
	e = O
M:
	if c == e {
		ad = 1
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+84))
	if -1 < ec {
		goto q
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ed&64 == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ee)+84))
	if -1 < ch {
		goto N
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ef&64 == 0 {
		goto N
	}
	ci = 1
	if c == e {
		P = ci
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if av == 0 {
		goto aC
	}
	cj = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= cj {
		goto aD
	}
	cn = 0
aE:
	ad = cn
p:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if r == 0 {
		goto P
	}
	eo = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eo == j {
		goto P
	}
	ep = m.Env.PyException_SetTraceback(m, r, j)
	a = m.M
P:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = r
	if ae == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if ad != 0 {
		goto aF
	}
	aG = 0
	cJ = aG
	cK = q
	cL = aG
	cM = aG
	goto F
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bt + 1
aG:
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bu {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bu + 1
aH:
	dA = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	x = as
	y = dA
	goto ay
az:
	dE = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[481])))
	dF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bx == 0 {
		goto aI
	}
	dG = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, W, bw)
	a = m.M
	n = dG
aJ:
	if n != 0 {
		goto aK
	}
	q = 257
	goto c
aI:
	dH = m.Env.PyObject_GetAttr(m, W, bw)
	a = m.M
	n = dH
	goto aJ
aK:
	dI = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[482])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bz == 0 {
		goto aL
	}
	dK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	d = dK
aM:
	if d != 0 {
		goto aN
	}
	p = n
	z = 257
f:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if d == 0 {
		q = z
		goto c
	}
	G = z
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		q = G
		goto c
	}
	at = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		b8 = at
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		q = G
		goto c
	}
	b8 = b7
aO:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		q = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = G
	goto c
aL:
	dL = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	d = dL
	goto aM
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aP:
	X = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if X == 0 {
		bD = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD + 76563
		dM = m.G15
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, bD+76502, b+48)
		a = m.M
		G = 258
		goto R
	}
	dP = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[479])))
	dQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bF == 0 {
		goto aQ
	}
	dR = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, X, bE)
	a = m.M
	f = dR
aR:
	if f != 0 {
		goto aS
	}
	G = 258
	goto R
aQ:
	dS = m.Env.PyObject_GetAttr(m, X, bE)
	a = m.M
	f = dS
	goto aR
aS:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if Y == 0 {
		bG = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG + 66154
		dT = m.G15
		dU = *(*int32)(unsafe.Add(a, uint32(dT)))
		dV = m.Env.PyErr_Format(m, dU, bG+76502, b+64)
		a = m.M
		p = f
		z = 260
		goto f
	}
	dW = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[481])))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bI == 0 {
		goto aT
	}
	dY = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, Y, bH)
	a = m.M
	i = dY
aU:
	Z = 260
	if i == 0 {
		p = f
		z = Z
		goto f
	}
	d0 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[483])))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bK == 0 {
		goto aV
	}
	d2 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	F = d2
aW:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if F == 0 {
		goto aX
	}
	if 1073741823 < aa {
		goto T
	}
	bL = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	bM = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	ab = m.Env.PyObject_VectorcallMethod(m, d5, b+160, int32(-2147483644), int32(0))
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if ab != 0 {
		goto aY
	}
	q = 257
	goto c
aT:
	dZ = m.Env.PyObject_GetAttr(m, Y, bH)
	a = m.M
	i = dZ
	goto aU
aV:
	d3 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	F = d3
	goto aW
aX:
	if 1073741823 < aa {
		p = f
		z = Z
		goto f
	}
	b3 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		p = f
		z = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = f
	z = Z
	goto f
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	if x == 0 {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if y == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if b2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
aA:
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cb + 1
aZ:
	N = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if N == 0 {
		c = L
		j = 0
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		c = L
		j = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cc + 1
	c = L
	j = N
	goto o
aB:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a0
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cf, d9)
	a = m.M
	if ea == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cg = Fn6322(m, au)
	a = m.M
	if cg != 0 {
		e = cg
		goto M
	}
a1:
	cJ = c
	cK = 262
	cL = r
	cM = j
	goto F
q:
	en = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	ad = en
	goto p
N:
	if ch&67108864 == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= az {
		goto a2
	}
	aF = 0
Z:
	ad = aF
	goto p
e:
	cn = P
	goto aE
aC:
	ay = c
a3:
	if ay == 0 {
		goto a4
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if cm != e {
		ay = cm
		goto a3
	}
	P = ci
	goto e
aD:
	aw = av + 16
	ax = cj + -1
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(aw)))
	cl = base.B2i32(ck == e)
	if ck == e {
		P = cl
		goto e
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto a5
	}
	P = cl
	goto e
a4:
	eg = m.G14
	P = base.B2i32(e == eg)
	goto e
a2:
	aA = e + 16
	co = az
a6:
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if c == eh {
		goto a7
	}
	cp = co + -1
	if cp != 0 {
		aA = aA + 4
		co = cp
		goto a6
	}
	aB = 0
a8:
	H = *(*int32)(unsafe.Add(a, uint32(e+16+aB<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+84))
	if -1 < ej {
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if ek&64 == 0 {
		goto g
	}
	ac = 1
	if c == H {
		Q = ac
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aC == 0 {
		goto a9
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if cq < 1 {
		goto g
	}
	aD = aC + 16
	cr = cq
ba:
	el = *(*int32)(unsafe.Add(a, uint32(aD)))
	if el == H {
		Q = ac
		goto h
	}
	cs = cr + -1
	if cs == 0 {
		goto g
	}
	aD = aD + 4
	cr = cs
	goto ba
a7:
	aF = 1
	goto Z
h:
	aF = Q
	goto Z
bb:
	Q = 0
	goto h
g:
	cu = aB + 1
	if cu != az {
		aB = cu
		goto a8
	}
	goto bb
a9:
	aE = c
bc:
	if aE == 0 {
		goto bd
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if ct != H {
		aE = ct
		goto bc
	}
	Q = ac
	goto h
bd:
	em = m.G14
	if H == em {
		Q = ac
		goto h
	}
	goto g
aF:
	af = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = cD
	if af == cD {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto w
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	Fn6477(m, l, x, w, y)
	a = m.M
	goto b
}
func Fn9480(m *base.Module, l0 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[486])))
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
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[486]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[487]))) = I
	U = 0
	if I != 0 {
		goto A
	}
	b = 1
	c = U
a:
	ef = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[486])))
	if cb == 0 {
		goto B
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[487])))
	if c^1|base.B2i32(eh == 0) != 0 {
		T = cb
		goto C
	}
	ay = m.G1
	Fn9489(m, ay+27435, b, ay+1828)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[486])))
	if cc == 0 {
		goto c
	}
	T = cc
C:
	ei = m.G1
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[486]))) = 0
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
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[486])))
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
	m.Env.PyErr_SetString(m, ck, ci+119548)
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
	aF = m.Env.PyImport_AddModuleRef(m, aE+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[488]))) = aF
	if aF == 0 {
		b = 1
		c = U
		goto a
	}
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[489]))) = aH
	if aH == 0 {
		b = 1
		c = U
		goto a
	}
	aI = 0
	V = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[486])))
	cm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[488])))
	cn = m.Env.PyObject_SetAttrString(m, cl, V+104043, cm)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X + 27440
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X + 60639
	aK = d + 48
	cp = m.Env.PyOS_snprintf(m, aK, int32(200), X+90976, d+aJ)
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
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[490]))) = aN
	if aN == 0 {
		b = 1
		c = aM
		goto a
	}
	aO = 0
	aP = m.G1
	aQ = m.Env.PyBytes_FromStringAndSize(m, aP+122975, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[491]))) = aQ
	if aQ == 0 {
		b = 1
		c = aO
		goto a
	}
	aR = 0
	aS = m.G1
	aT = m.Env.PyUnicode_FromStringAndSize(m, aS+122975, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[492]))) = aT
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
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+468400+aa))))
	t = aV
	J = ct | 65280
	o = aa + 1
I:
	if J&1 == 0 {
		goto J
	}
	cu = m.G1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+468400+o))))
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
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+468112+O))))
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
	aY = cw + 468400 + o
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+468400+o+2))))
	ac = o + 3
	K = cy
	ad = B<<7&16256 + ab
	goto i
M:
	ec = m.G1
	ed = m.G6
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+89267)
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
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[493]))) = a6
	if a6 == 0 {
		goto e
	}
	cE = m.G1
	a7 = m.Env.PyBytes_FromStringAndSize(m, C+160, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[494]))) = a7
	if a7 == 0 {
		goto e
	}
	cF = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, C+195, int32(154))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[495]))) = a8
	if a8 == 0 {
		goto e
	}
	cG = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, C+349, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[496]))) = a9
	if a9 == 0 {
		goto e
	}
	cH = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, C+379, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[497]))) = ba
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+957956+ai)))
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
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[498]))) = be
	if be == 0 {
		b = ak
		c = aj
		goto a
	}
	cM = m.G1
	bf = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[499]))) = bf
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
	bi = Fn9481(m, 0, bh+808320, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[500]))) = bi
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[500])))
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
	*(*int32)(unsafe.Add(a, uint32(cC+957956+O+104))) = Q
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[501])))
	if cU == 0 {
		goto Y
	}
	al = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[486])))
	cW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[502])))
	cX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[503])))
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
	c0 = m.Env.PyDict_GetItemString(m, am, cZ+27440)
	a = m.M
	if c0 != 0 {
		goto Z
	}
	bm = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[486])))
	c2 = m.Env.PyDict_SetItemString(m, am, bm+27440, c1)
	a = m.M
	if c2 < 0 {
		goto b
	}
Z:
	j = m.G1
	an = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[504]))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[505]))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[506]))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[507]))) = j + 958332
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[508]))) = j + 958304
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[509]))) = j + 958292
	c3 = Fn9482(m)
	a = m.M
	if c3 < 0 {
		goto b
	}
	c4 = Fn9483(m)
	a = m.M
	if c4 < 0 {
		goto b
	}
	ao = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[487])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[510])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[490])))
	c8 = m.Env.PyDict_SetItem(m, c5, c6, c7)
	a = m.M
	if c8 < 0 {
		goto b
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[511])))
	R = 0
	u = Fn9484(m, da, R, R, R, R)
	a = m.M
	if u == 0 {
		b = 3
		c = 1
		goto a
	}
	ap = 0
	bn = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[487])))
	dc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[511])))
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
	de = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = de
	e = 1
	df = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[513])))
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[514])))
	p = Fn9484(m, df, d+48, e, dg, e)
	a = m.M
	if p == 0 {
		b = 5
		c = e
		goto a
	}
	bq = 5
	dh = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[512])))
	v = Fn9485(m, p, br)
	a = m.M
	if v == 0 {
		g = bq
		i = p
		h = ap
		goto d
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[487])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[487])))
	dm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[515])))
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[516])))
	do = m.Env.PyDict_SetItem(m, dl, dm, dn)
	a = m.M
	if !(0 <= do) {
		b = 8
		c = e
		goto a
	}
	as = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[487])))
	dq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[517])))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[518])))
	ds = m.Env.PyDict_SetItem(m, dp, dq, dr)
	a = m.M
	if !(0 <= ds) {
		b = 9
		c = e
		goto a
	}
	at = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[487])))
	du = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[519])))
	dv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[520])))
	dw = m.Env.PyDict_SetItem(m, dt, du, dv)
	a = m.M
	if !(0 <= dw) {
		b = 10
		c = e
		goto a
	}
	E = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[521])))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[522])))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[487])))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[523])))
	q = Fn9486(m, E+808256, dx, dy, dz, dA)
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
	dC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[487])))
	dD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[521])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[524])))
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[522])))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[487])))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[525])))
	r = Fn9486(m, F+808272, dF, dG, dH, dI)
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
	dK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[487])))
	dL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[524])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[526])))
	dO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[522])))
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[487])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[527])))
	s = Fn9486(m, G+808288, dN, dO, dP, dQ)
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
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[487])))
	dT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[526])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[511])))
	l = Fn9487(m, dW)
	a = m.M
	if l == 0 {
		b = k
		c = e
		goto a
	}
	dX = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[528])))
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
	n = Fn9488(m, w, d+52, -2147483648)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[529])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[522])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[487])))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[530])))
	x = Fn9486(m, H+808304, d1, d2, d3, d4)
	a = m.M
	if x == 0 {
		goto ad
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	y = Fn9488(m, n, d+52, -2147483647)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[487])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[529])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[487])))
	ea = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[531])))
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
	m.Env.PyErr_SetString(m, em, ek+27435)
	a = m.M
	goto c
D:
	cf = 0
	goto E
}
func Fn9558(m *base.Module) int32 {
	a := m.M
	var aO, b, T, c, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, U, V, O, a4, a5, a6, a7, W, X, P, a8, a9 int32
	var ba, bb, Y, Z, Q, bc, bd, be, bf, aa, n, bg, bh, bi, bj, bk int32
	var bl, ab, z, bm, bn, bo, bp, bq, ac, d, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, ad, g, bG, bH, bI, bJ, bK int32
	var bL, bM, ae, f, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, af, o int32
	var bX, bY, bZ, b0, b1, b2, ag, A, b3, b4, b5, b6, b7, ah, B, b8 int32
	var b9, ca, cb, cc, ai, p, cd, ce, cf, cg, ch, ci, aj, q, cj, ck int32
	var cl, cm, cn, co, ak, C, cp, cq, cr, cs, ct, al, D, cu, cv, cw int32
	var cx, cy, am, r, cz, cA, cB, cC, cD, cE, an, E, cF, cG, cH, cI int32
	var cJ, ao, s, cK, cL, cM, cN, cO, cP, ap, F, cQ, cR, cS, cT, cU int32
	var aq, G, cV, cW, cX, cY, cZ, ar, t, c0, c1, c2, c3, c4, c5, as int32
	var H, c6, c7, c8, c9, da, at, I, db, dc, dd, de, df, au, h, dg int32
	var dh, di, dj, dk, dl, dm, av, i, dn, do, dp, dq, dr, ds, dt, aw int32
	var j, du, dv, dw, dx, dy, dz, dA, ax, k, dB, dC, dD, dE, dF, dG int32
	var dH, ay, u, dI, az, dJ, dK, dL, dM, aA, v, dN, dO, dP, dQ, dR int32
	var dS, aB, l, dT, dU, dV, dW, dX, dY, dZ, aC, w, d0, d1, d2, d3 int32
	var d4, d5, aD, J, d6, d7, d8, d9, ea, aE, x, eb, ec, ed, ee, ef int32
	var eg, aF, K, eh, ei, ej, ek, el, aG, L, em, en, eo, ep, eq, aH int32
	var y, er, es, et, eu, ev, ew, aI, aJ, aK, R, aL, S, aM, aN, N int32
	var ex, ey, ez int64
	aO = m.G0
	b = aO - 224
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		N = T
		goto b
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[544])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[545])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[546])))
	U = Fn9576(m, b+156, b+160, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[547]))) = U
	if U == 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	O = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[544])))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[549])))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[550])))
	W = Fn9576(m, b+152, b+160, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[551]))) = W
	if W == V {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	P = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[544])))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[549])))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[553])))
	Y = Fn9576(m, b+148, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[554]))) = Y
	if Y == X {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	Q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[544])))
	be = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[549])))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[553])))
	aa = Fn9576(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[556]))) = aa
	if aa == Z {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[544])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[558])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[546])))
	ab = Fn9576(m, b+140, b+160, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[559]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[544])))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[562])))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[563])))
	ac = Fn9576(m, b+136, b+160, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[564]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	ex = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ex
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[544])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[575])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[576])))
	ad = Fn9576(m, b+132, b+160, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[577]))) = ad
	if ad == 0 {
		goto a
	}
	g = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ey
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[544])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[580])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[581])))
	ae = Fn9576(m, b+128, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[582]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	ez = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ez
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[544])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[583])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[584])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	af = Fn9576(m, b+124, b+160, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[586]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[544])))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[588])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[589])))
	ag = Fn9576(m, b+120, b+160, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[590]))) = ag
	if ag == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[544])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[592])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[593])))
	ah = Fn9576(m, b+116, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[594]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[544])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[596])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[593])))
	ai = Fn9576(m, b+112, b+160, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[597]))) = ai
	if ai == 0 {
		goto a
	}
	p = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[544])))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[599])))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[600])))
	aj = Fn9576(m, b+108, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[601]))) = aj
	if aj == 0 {
		goto a
	}
	q = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[544])))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[604])))
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[605])))
	ak = Fn9576(m, b+104, b+160, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[606]))) = ak
	if ak == 0 {
		goto a
	}
	C = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[544])))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[608])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[593])))
	al = Fn9576(m, b+100, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[609]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[544])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[611])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[593])))
	am = Fn9576(m, b+96, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[612]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[544])))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[615])))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[616])))
	an = Fn9576(m, b+92, b+160, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[617]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[544])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[619])))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[620])))
	ao = Fn9576(m, b+88, b+160, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[621]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[544])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[624])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[625])))
	ap = Fn9576(m, b+84, b+160, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[626]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[544])))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[628])))
	cU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[629])))
	aq = Fn9576(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[630]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[544])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[632])))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[633])))
	ar = Fn9576(m, b+76, b+160, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[634]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[544])))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[624])))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[636])))
	as = Fn9576(m, b+72, b+160, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[637]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[544])))
	c9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[628])))
	da = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[639])))
	at = Fn9576(m, b+68, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[640]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[544])))
	de = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[632])))
	df = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[639])))
	au = Fn9576(m, b+64, b+160, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[642]))) = au
	if au == 0 {
		goto a
	}
	h = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[544])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[645])))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[646])))
	av = Fn9576(m, b+60, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[647]))) = av
	if av == 0 {
		goto a
	}
	i = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[544])))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[649])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[650])))
	aw = Fn9576(m, b+56, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[651]))) = aw
	if aw == 0 {
		goto a
	}
	j = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[544])))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[653])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[654])))
	ax = Fn9576(m, b+52, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[655]))) = ax
	if ax == 0 {
		goto a
	}
	k = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[544])))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[658])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[659])))
	ay = Fn9576(m, b+48, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[660]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[544])))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[662])))
	dM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[663])))
	aA = Fn9576(m, b+44, b+160, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[664]))) = aA
	if aA == 0 {
		goto a
	}
	v = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[544])))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[666])))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[667])))
	aB = Fn9576(m, b+40, b+160, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[668]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[544])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[575])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[670])))
	aC = Fn9576(m, b+36, b+160, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[671]))) = aC
	if aC == 0 {
		goto a
	}
	w = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[544])))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[674])))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[675])))
	aD = Fn9576(m, b+32, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[676]))) = aD
	if aD == 0 {
		goto a
	}
	J = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[544])))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[580])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[678])))
	aE = Fn9576(m, b+28, b+160, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[679]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[680])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[544])))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[681])))
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[682])))
	aF = Fn9576(m, b+24, b+160, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[683]))) = aF
	if aF == 0 {
		goto a
	}
	K = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[684])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[544])))
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[685])))
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[686])))
	aG = Fn9576(m, b+20, b+160, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[687]))) = aG
	if aG == 0 {
		goto a
	}
	L = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[544])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[689])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[690])))
	aH = Fn9576(m, b+16, b+160, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[691]))) = aH
	if aH == 0 {
		goto a
	}
	y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = er
	es = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[544])))
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[693])))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[694])))
	aI = Fn9576(m, b+12, b+160, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[695]))) = aI
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		N = 0
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	R = 0
	if aK == R {
		aN = R
		goto c
	}
	N = R
b:
	m.G0 = b + 224
	return N
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aN
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		N = T
		goto b
	}
	S = -1
	aM = aL + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		N = S
		goto b
	}
	aN = S
	goto c
}
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, cC, b, c, cD, cE, ao, aH, cF, cG, cH, aI, aJ, aK, aL, aM int32
	var aN, aO, ap, aP, aQ, aR, u, aS, aq, cI, cJ, g, aT, aU, cK, cL int32
	var cM, cN, aV, aW, aX, aY, aZ, a0, j, cO, a1, cP, a2, cQ, cR, e int32
	var cS, cT, cU, cV, a3, a4, a5, a6, a7, ar, cW, cX, w, a8, as, a9 int32
	var ba, x, bb, at, cY, cZ, h, bc, bd, be, bf, bg, c0, c1, au, bh int32
	var av, bi, bj, bk, F, G, bl, bm, c2, bn, aw, c3, bo, c4, c5, d int32
	var c6, c7, D, bp, H, bq, c8, br, c9, da, db, ax, I, bs, bt, bu int32
	var bv, dc, ay, v, dd, bw, az, bx, aA, by, de, J, K, L, df, bz int32
	var aB, bA, bB, N, bC, bD, bE, dg, dh, di, bF, aC, bG, bH, dj, bI int32
	var bJ, bK, O, bL, P, bM, bN, dk, dl, Q, bO, bP, dm, bQ, aD, dn int32
	var bR, do, dp, i, bS, dq, dr, ds, R, bT, aE, bU, bV, bW, bX, bY int32
	var dt, aF, du, dv, S, dw, dx, dy, T, bZ, b0, b1, dz, dA, dB, U int32
	var b2, V, dC, dD, k, W, dE, dF, dG, dH, b3, b4, b5, b6, b7, X int32
	var b8, Y, dI, dJ, l, dK, dL, dM, dN, b9, ca, dO, dP, dQ, cb, cc int32
	var cd, y, ce, dR, Z, dS, cf, dT, cg, dU, dV, z, ch, dW, dX, ci int32
	var aa, cj, ck, cl, cm, cn, dY, dZ, d0, d1, ab, ac, ad, A, B, C int32
	var d2, ae, af, ag, ah, co, ai, aj, ak, al, cp, cq, n, o, p, q int32
	var r, am, cr, cs, s, t, E, an, ct, cu, cv, cw, cx, cy, d3, cz int32
	var aG, d4, cA, cB int32
	f = 0
	cC = m.G0
	b = cC - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cD {
	case 0:
		goto R
	case 1:
		goto S
	default:
		cA = b
		cB = f
	}
T:
	m.G0 = cA + 48
	return cB
r:
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	cA = aG
	cB = d4
	goto T
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10470(m, l0)
	a = m.M
	aG = b
	goto r
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
h:
	if t == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d3 == 0 {
		goto g
	}
	cz = m.G1
	Fn10598(m)
	a = m.M
	Fn10459(m, cz+5800, E, cz+1733)
	a = m.M
	goto g
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am == 0 {
		s = p
		t = q
		E = r
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cr {
		s = p
		t = q
		E = r
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cs
	if cs != 0 {
		s = p
		t = q
		E = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	s = p
	t = q
	E = r
	goto b
a:
	p = 0
	q = n
	r = o
	goto c
s:
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cp {
		p = ai
		q = aj
		r = ak
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cq
	if cq != 0 {
		p = ai
		q = aj
		r = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = ai
	q = aj
	r = ak
	goto c
t:
	ai = 0
	aj = co
	ak = 137
	al = d
	goto s
k:
	if ah == 0 {
		p = ae
		q = af
		r = ag
		goto c
	}
	ai = ae
	aj = af
	ak = ag
	al = ah
	goto s
u:
	O = 0
	Fn10436(m, O)
	a = m.M
	Fn10436(m, O)
	a = m.M
	Fn10436(m, O)
	a = m.M
	bL = m.G1
	Fn10459(m, bL+5779, 139, bL+1733)
	a = m.M
	Fn10594(m, l1, b+32, b+24, b+28)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bM + 1
U:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[696])))
	Q = m.Env.PyObject_VectorcallMethod(m, dl, b+40, int32(-2147483647), bN)
	a = m.M
	Fn10436(m, P)
	a = m.M
	if Q != 0 {
		goto V
	}
	ac = O
	ad = 141
l:
	A = ac
	B = 0
	C = ad
d:
	Fn10597(m, l1, bI, bJ, bK)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = A
	af = B
	ag = C
	ah = d2
	goto k
v:
	ap = aL
	aP = aM
	aQ = aN
	aR = aO
w:
	switch ap {
	case 0:
		goto W
	default:
	}
	Fn10436(m, aP)
	a = m.M
	Fn10436(m, aQ)
	a = m.M
	Fn10436(m, aR)
	a = m.M
	ap = 0
	goto w
X:
	aL = 1
	aM = aJ
	aN = aI
	aO = aK
	goto v
Y:
	aL = 0
	aM = f
	aN = f
	aO = f
	goto v
S:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto X
	}
	bI = aJ
	bJ = aI
	bK = aK
	goto u
R:
	cE = m.G5
	if l2 == cE {
		goto Y
	}
	ao = 0
	aH = 125
	if l2 == ao {
		n = ao
		o = aH
		goto a
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+77816)
	a = m.M
	n = ao
	o = aH
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bE + 1
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dg
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	bF = 0
	aC = m.Env.PyObject_VectorcallMethod(m, di, b+40, int32(-2147483646), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aC != 0 {
		goto ab
	}
	n = bF
	o = 154
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = b
	goto r
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
ad:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	g = m.Env.PyObject_VectorcallMethod(m, cJ, b+40, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if g == 0 {
		s = aq
		t = 0
		E = 133
		goto b
	}
	cK = m.G31
	if g == cK {
		goto z
	}
	cL = m.G30
	if g == cL {
		goto z
	}
	cM = m.G5
	if g != cM {
		goto ae
	}
z:
	cN = m.G31
	aX = base.B2i32(g == cN)
af:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aX == a0 {
		goto Z
	}
	cO = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[699])))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a2 == 0 {
		goto ag
	}
	cQ = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, j, a1)
	a = m.M
	e = cQ
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto ai
	}
	n = 0
	o = 134
	goto a
ag:
	cR = m.Env.PyObject_GetAttr(m, j, a1)
	a = m.M
	e = cR
	goto ah
aj:
	ae = aV
	af = 0
	ag = 133
	ah = g
	goto k
ae:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aW < aV {
		goto aj
	}
	aX = aW
	goto af
ai:
	cS = m.G31
	if e == cS {
		goto B
	}
	cT = m.G30
	if e == cT {
		goto B
	}
	cU = m.G5
	if e != cU {
		goto ak
	}
B:
	cV = m.G31
	a5 = base.B2i32(e == cV)
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	if a5 == ar {
		goto am
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[700])))
	w = Fn10453(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	a8 = 135
	if w == 0 {
		n = ar
		o = a8
		goto a
	}
	as = 0
	Fn10491(m, w, as, as)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	n = as
	o = a8
	goto a
am:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
an:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	h = m.Env.PyObject_VectorcallMethod(m, cZ, b+40, int32(-2147483647), at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	be = 136
	if h == 0 {
		n = at
		o = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ao:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[702])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	au = m.Env.PyObject_VectorcallMethod(m, c1, b+40, int32(-2147483647), bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh < 1073741824 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
n:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if au == F {
		n = F
		o = be
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	if G == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	c2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[703])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bo == 0 {
		goto aq
	}
	c4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aw, bn)
	a = m.M
	d = c4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d != 0 {
		goto as
	}
	n = F
	o = 137
	goto a
at:
	ae = a3
	af = 0
	ag = 134
	ah = e
	goto k
ak:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a4 < a3 {
		goto at
	}
	a5 = a4
	goto al
ap:
	av = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bj = av
av:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto n
au:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi
	goto av
aq:
	c5 = m.Env.PyObject_GetAttr(m, aw, bn)
	a = m.M
	d = c5
	goto ar
as:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G20
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c6 != c7 {
		goto aw
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp <= H {
		goto F
	}
	if H <= bp>>1 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bq + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c8+H<<2))) = D
f:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ay = dc
ay:
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	if v == 0 {
		goto az
	}
	dd = m.G5
	if v != dd {
		goto aA
	}
az:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bw != 0 {
		ay = bw
		goto ay
	}
	az = 0
	J = az
	K = az
	L = az
aB:
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = Fn10593(m, l0, df, b+36)
	a = m.M
	if bz == 1 {
		goto ac
	}
	if bz != 0 {
		bI = J
		bJ = K
		bK = L
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ap = 1
	aP = J
	aQ = K
	aR = L
	goto w
aw:
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	ax = 0
	I = m.Env.PyObject_VectorcallMethod(m, db, b+40, int32(-2147483646), ax)
	a = m.M
	if I == ax {
		co = ax
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto f
F:
	br = 0
	c9 = m.Env.PyList_Append(m, d, D)
	a = m.M
	if br <= c9 {
		goto f
	}
	co = br
	goto t
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bx + 1
aC:
	aA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = by + 1
aD:
	de = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	J = aA
	K = v
	L = de
	goto aB
ab:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	Fn10436(m, dj)
	a = m.M
	goto g
V:
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	Fn10595(m, l1, b+20, b+16, b+12)
	a = m.M
	dm = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[703])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bR == 0 {
		goto aE
	}
	do = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, aD, bQ)
	a = m.M
	i = do
aF:
	if i == 0 {
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bS + 1
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dq
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	R = m.Env.PyObject_VectorcallMethod(m, ds, b+40, int32(-2147483646), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto p
	}
	aE = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		bV = aE
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU
aH:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if R == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10436(m, dt)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10436(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10436(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
aI:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b2 + 1
aJ:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[698])))
	k = m.Env.PyObject_VectorcallMethod(m, dD, b+40, int32(-2147483647), V)
	a = m.M
	Fn10436(m, U)
	a = m.M
	W = 149
	if k == V {
		ac = V
		ad = W
		goto l
	}
	dE = m.G31
	if k == dE {
		goto L
	}
	dF = m.G30
	if k == dF {
		goto L
	}
	dG = m.G5
	if k != dG {
		goto aK
	}
L:
	dH = m.G31
	b5 = base.B2i32(k == dH)
aL:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if b5 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b8 + 1
aM:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[706])))
	l = m.Env.PyObject_VectorcallMethod(m, dJ, b+40, int32(-2147483647), Y)
	a = m.M
	Fn10436(m, X)
	a = m.M
	if l != 0 {
		goto aN
	}
	A = 0
	B = Y
	C = W
	goto d
aE:
	dp = m.Env.PyObject_GetAttr(m, aD, bQ)
	a = m.M
	i = dp
	goto aF
e:
	dY = m.Env.PyThreadState_Get(m)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10486(m, dY, dZ, d0, d1)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	ac = ab
	ad = 153
	goto l
N:
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if cb != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		Z = y
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ce + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = dR
aO:
	dS = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[703])))
	dT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if cg == 0 {
		goto aP
	}
	dU = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, Z, cf)
	a = m.M
	z = dU
aQ:
	ch = 152
	if z != 0 {
		goto aR
	}
	A = y
	B = Y
	C = ch
	goto d
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10597(m, l1, dO, dP, dQ)
	a = m.M
	ac = S
	ad = 144
	goto l
J:
	S = 0
	Fn10436(m, S)
	a = m.M
	Fn10436(m, S)
	a = m.M
	dw = m.G25
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn10596(m, l1, dx)
	a = m.M
	if dy == S {
		goto aS
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bZ
	if T == bZ {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10597(m, l1, dz, dA, dB)
	a = m.M
	goto aI
aK:
	b3 = 0
	b4 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b4 < b3 {
		A = b3
		B = k
		C = W
		goto d
	}
	b5 = b4
	goto aL
aN:
	dK = m.G31
	if l == dK {
		goto P
	}
	dL = m.G30
	if l == dL {
		goto P
	}
	dM = m.G5
	if l != dM {
		goto aT
	}
P:
	dN = m.G31
	cb = base.B2i32(l == dN)
	goto N
aT:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if b9 <= ca {
		cb = ca
		goto N
	}
	A = b9
	B = l
	C = W
	goto d
aP:
	dV = m.Env.PyObject_GetAttr(m, Z, cf)
	a = m.M
	z = dV
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	ci = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dX, b+40, int32(-2147483646), ci)
	a = m.M
	Fn10436(m, y)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	cl = 0
	if aa == cl {
		A = ci
		B = cl
		C = ch
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
}
func Fn10954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[708])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	d1 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[709])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 102489
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto V
	}
	aG = s + 6181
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
	aI = s + 30144
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, s+122397, b)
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
	Fn10781(m, aL+100703, 59, aL+884)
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
	Fn10781(m, cv+100703, e, cv+884)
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
	L = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[710])))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[711])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[712])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[713])))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[714])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[715])))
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
	m.Env.PyErr_SetString(m, cQ, cO+54429)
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
	cF = Fn10947(m, l3, l1+l2<<2, b+64, b+56, l2, ab, cE+102489)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 122975
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, H+122397, b+32)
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
	aG = s + 7131
	goto W
X:
	aH = 1
	goto Y
Z:
	aI = s + 122975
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
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[713])))
	am = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[716])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[717])))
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
	a5 = Fn10802(m, aj)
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
	bh = Fn10786(m, z, be, bf)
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
	br = Fn10802(m, am)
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
	bw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[718])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[719])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[720])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	O = Fn10786(m, B, bH, bI)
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
	bR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[721])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[722])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[713])))
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[723])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[724])))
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
	q = Fn10786(m, D, cc, cb)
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
	ci = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[725])))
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
	b3 = Fn10802(m, ap)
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
func Fn11076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[726])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	dT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[727])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 30144
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, E+122397, b)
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
	Fn10781(m, cs+6189, 1220, cs+884)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 30144
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, X+122397, b+32)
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
	m.Env.PyErr_SetString(m, cK, cI+54429)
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
	Fn10782(m, s, b+92, b+88, b+84)
	a = m.M
	dn = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[728])))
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
	Fn10781(m, ci+6189, e, ci+884)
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
	cB = Fn10947(m, l3, ar, b+72, b+64, l2, D, cA+6504)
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
	cw = Fn10947(m, l3, ar, b+72, b+64, l2, D, cv+6504)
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
	F = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[710])))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[711])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[729])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[728])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[730])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[731])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[731])))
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[732])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = de
	df = m.G76
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	v = Fn10786(m, dg, b+76, -2147483647)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[733])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[730])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[731])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[731])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[732])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	dK = m.G76
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	x = Fn10786(m, dL, b+76, -2147483647)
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[733])))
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
func Fn11497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11344(m, l0)
	a = m.M
	goto n
a:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if el == 0 {
		goto b
	}
	cD = m.G1
	Fn11484(m)
	a = m.M
	Fn11333(m, cD+52707, c, cD+1070)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[736])))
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
	bU = bT + 972736
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[737])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[738])))
	af = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[739])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[740])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[741])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	cj = 0
	F = Fn11330(m, z, ch, ci, cj)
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
	bC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[742])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[743])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[742])))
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[743])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[736])))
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
	aY = aX + 972736
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[737])))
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
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[738])))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[739])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[740])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[744])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	bl = 0
	B = Fn11330(m, w, bj, bk, bl)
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
	aE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[745])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[737])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[746])))
	if cZ == 0 {
		goto H
	}
	c0 = m.G1
	az = 176
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[736])))
	aA = Fn11472(m, c1, c2, 1)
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
	Fn11366(m, c4, aB, aB)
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
	m.Env.PyErr_SetString(m, cK, cI+77816)
	a = m.M
	c = al
	goto a
aF:
	cL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[734])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[735])))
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
	av = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[747])))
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
	ax = Fn11471(m, cX)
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[748])))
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
	bx = Fn11483(m, l0, x, b+28)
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
	a2 = a1 + 972752
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[745])))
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
	aW = Fn11471(m, ds)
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
	bb = Fn11336(m, W)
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[749])))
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
	bY = bX + 972752
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[745])))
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
	bS = Fn11471(m, d1)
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
	b9 = Fn11336(m, af)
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
func Fn11872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eX = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[750])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 25800
	dJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	if -1 < l2 {
		goto ai
	}
	bn = N + 7131
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if -1 < l2 {
		goto ak
	}
	bo = N + 30144
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, N+122397, b)
	a = m.M
b:
	dE = m.G1
	Fn11698(m, dE+25786, 44, dE+1643)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[751])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[752])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[753])))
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
	Fn11698(m, dx+25786, dv, dx+1643)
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
	dI = Fn11866(m, l3, l1+l2<<2, b+32, aV, b+28, l2, aT, dH+25800, aV)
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
	bn = N + 6181
	goto aj
ak:
	bo = N + 122975
	goto al
p:
	dt = bi
	du = b
	dv = 47
	dw = 0
	goto at
f:
	bO = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[751])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[754])))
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
	bw = Fn11701(m, a0)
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
	az = Fn11686(m, aj, bG, bH, a3)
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
	bR = Fn11701(m, a4)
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
	ef = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[751])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[755])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[756])))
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
	bZ = Fn11701(m, a6)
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
	eo = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[751])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[757])))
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
	j = Fn11686(m, an, cc, cd, ce)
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
	eF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[751])))
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[758])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[759])))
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
	b7 = Fn11701(m, a7)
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
	eE = Fn11733(m, cy, eD)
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
	cJ = Fn11701(m, bf)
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
	ar = Fn11686(m, aq, cT, cS, cU)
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[760])))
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
func Fn12759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dO = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[761])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 92755
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 122975
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, S+122397, b+16)
	a = m.M
e:
	cp = m.G1
	Fn12714(m, cp+92748, 32, cp+2921)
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
	Fn12714(m, dN+92748, p, q)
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
	Fn12714(m, aE+92748, U, V)
	a = m.M
	Fn12762(m, H, b+92, b+88, b+84)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[762])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	Z = 37
	dI = m.G25
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	N = Fn12713(m, dJ, b+76, -2147483647)
	a = m.M
	if N != 0 {
		goto R
	}
	k = Z
	l = aE + 2921
	goto c
S:
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[763])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[764])))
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
	bb = c1 + 2921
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
	cF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[765])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[766])))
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
	ct = Fn12760(m, l3, l1+l2<<2, b+72, b+68, l2, af, cs+92755)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 92755
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 122975
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, P+122397, b+48)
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
	cJ = m.G69
	if a1 == 0 {
		k = aZ
		l = cI + 2921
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
	V = cH + 2921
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
	cL = Fn12761(m, C, x)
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
	l = cQ + 2921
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
	q = cZ + 2921
	goto b
H:
	ar = Fn12720(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	c0 = m.G1
	if ar != 0 {
		J = ar
		goto V
	}
	bb = c0 + 2921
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[767])))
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
	q = dD + 2921
	goto b
aC:
	by = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 26586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, by+29915, b)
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
	df = Fn12761(m, F, y)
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
	Fn12714(m, aB+92748, 41, aB+2921)
	a = m.M
	Fn12762(m, K, b+84, b+92, b+88)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[768])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[769])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[770])))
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
	L = Fn12713(m, dB, b+76, -2147483647)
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
	Fn12763(m, L, dC)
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
		q = dE + 2921
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	dF = m.G1
	if b2 != 0 {
		d = h
		e = i
		p = j
		q = dF + 2921
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dG = m.G1
	d = h
	e = i
	p = j
	q = dG + 2921
	goto b
R:
	Fn12763(m, N, 0)
	a = m.M
	dK = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(b3 <= 1073741823) {
		k = Z
		l = dK + 2921
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	dL = m.G1
	if b4 != 0 {
		k = Z
		l = dL + 2921
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	dM = m.G1
	k = Z
	l = dM + 2921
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

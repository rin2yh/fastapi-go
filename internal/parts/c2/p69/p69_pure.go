//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p68"
	"unsafe"
)

func Fn204(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+643040)
	return b
}
func Fn2414(m *base.Module) int32 {
	a := m.M
	var cP, b, af, cQ, ag, ah, cR, ai, aj, ak, cS, al, am, cT, an, y int32
	var cU, cV, ao, q, cW, cX, cY, ap, aq, cZ, ar, as, c0, at, z, c1 int32
	var c2, au, A, c3, c4, av, k, c5, c6, c7, c8, aw, B, c9, da, ax int32
	var C, db, dc, ay, D, dd, de, az, aA, df, aB, E, dg, dh, aC, aD int32
	var di, aE, F, dj, aF, aG, dk, aH, G, dl, dm, aI, r, dn, do, dp int32
	var aJ, aK, dq, aL, aM, dr, aN, aO, ds, aP, H, dt, du, aQ, s, dv int32
	var dw, dx, aR, aS, dy, aT, aU, dz, aV, d, dA, dB, dC, dD, dE, dF int32
	var dG, aW, l, dH, dI, dJ, dK, aX, f, dL, dM, dN, dO, dP, dQ, aY int32
	var aZ, dR, a0, a1, dS, a2, g, dT, dU, dV, dW, dX, dY, a3, h, dZ int32
	var d0, d1, d2, d3, d4, a4, c, d5, d6, d7, d8, d9, ea, eb, a5, a6 int32
	var ec, a7, I, ed, ee, a8, J, ef, eg, a9, ba, eh, bb, bc, ei, bd int32
	var be, ej, bf, bg, ek, bh, i, el, em, en, eo, ep, eq, bi, bj, er int32
	var bk, bl, es, bm, bn, et, bo, K, eu, ev, bp, n, ew, ex, ey, ez int32
	var bq, br, eA, bs, L, eB, eC, bt, bu, eD, bv, t, eE, eF, eG, bw int32
	var N, eH, eI, bx, u, eJ, eK, eL, by, O, eM, eN, bz, bA, eO, bB int32
	var P, eP, eQ, bC, e, eR, eS, eT, eU, eV, eW, eX, bD, v, eY, eZ int32
	var e0, bE, bF, e1, bG, Q, e2, e3, bH, w, e4, e5, bI, bJ, e6, bK int32
	var bL, e7, bM, bN, e8, bO, o, e9, fa, fb, fc, bP, bQ, fd, bR, p int32
	var fe, ff, fg, fh, bS, fi, bT, fj, bU, x, fk, fl, fm, bV, R, fn int32
	var fo, bW, S, fp, fq, bX, T, fr, bY, U, fs, ft, bZ, b0, fu, b1 int32
	var fv, b2, fw, b3, V, fx, fy, b4, W, fz, fA, b5, b6, b7, b8, fB int32
	var b9, fC, ca, fD, cb, fE, cc, fF, cd, fG, ce, fH, cf, fI, cg, fJ int32
	var ch, fK, ci, fL, cj, fM, ck, fN, cl, fO, cm, fP, cn, fQ, co, fR int32
	var cp, fS, cq, fT, cr, fU, cs, fV, ct, fW, cu, fX, cv, fY, cw, fZ int32
	var cx, j, f0, f1, f2, f3, f4, f5, cy, cz, cA, f6, f7, cB, f8, f9 int32
	var cC, ga, gb, cD, X, gc, gd, cE, Y, ge, gf, cF, Z, gg, gh, cG int32
	var aa, gi, gj, cH, ab, gk, gl, cI, ac, gm, gn, cJ, ad, gp, gq, cK int32
	var ae, gr, gs, cL, cM, gt, cN, cO int32
	var gu, gv, gw, gx, gy, gz int64
	cP = m.G0
	b = cP - 48
	m.G0 = b
	af = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[1]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	ai = m.G5
	aj = m.Env.PySlice_New(m, ai, cR, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5]))) = al
	if al == 0 {
		goto a
	}
	am = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	an = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7]))) = an
	if an == 0 {
		goto a
	}
	y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cY
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[15]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18]))) = au
	if au == 0 {
		goto a
	}
	A = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))) = av
	if av == 0 {
		goto a
	}
	k = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	aw = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))) = aw
	if aw == 0 {
		goto a
	}
	B = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26]))) = ax
	if ax == 0 {
		goto a
	}
	C = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	ay = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28]))) = ay
	if ay == 0 {
		goto a
	}
	D = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31]))) = az
	if az == 0 {
		goto a
	}
	aA = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33]))) = aB
	if aB == 0 {
		goto a
	}
	E = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[38]))) = aE
	if aE == 0 {
		goto a
	}
	F = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	gu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gu
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43]))) = aH
	if aH == 0 {
		goto a
	}
	G = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	aI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	aJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	aL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[47]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[49]))) = aN
	if aN == 0 {
		goto a
	}
	aO = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[51]))) = aP
	if aP == 0 {
		goto a
	}
	H = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	aR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60]))) = aT
	if aT == 0 {
		goto a
	}
	aU = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	aV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[62]))) = aV
	if aV == 0 {
		goto a
	}
	d = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dG
	aW = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dK
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73]))) = aX
	if aX == 0 {
		goto a
	}
	f = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ
	aY = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = aY
	if aY == 0 {
		goto a
	}
	aZ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	a0 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	a2 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[78]))) = a2
	if a2 == 0 {
		goto a
	}
	g = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
	a3 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))) = a3
	if a3 == 0 {
		goto a
	}
	h = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	a4 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = a4
	if a4 == 0 {
		goto a
	}
	c = m.G1
	gv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gv
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	a5 = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ec
	a7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	a8 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92]))) = a8
	if a8 == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	bb = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[97]))) = bb
	if bb == 0 {
		goto a
	}
	bc = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ei
	bd = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[99]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	bh = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[102]))) = bh
	if bh == 0 {
		goto a
	}
	i = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	bi = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))) = bi
	if bi == 0 {
		goto a
	}
	bj = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	bk = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[107]))) = bk
	if bk == 0 {
		goto a
	}
	bl = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	bm = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[109]))) = bm
	if bm == 0 {
		goto a
	}
	bn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	bo = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[110]))) = bo
	if bo == 0 {
		goto a
	}
	K = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	bp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113]))) = bp
	if bp == 0 {
		goto a
	}
	n = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ez
	bq = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = bq
	if bq == 0 {
		goto a
	}
	br = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	bs = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[116]))) = bs
	if bs == 0 {
		goto a
	}
	L = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bt = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117]))) = bt
	if bt == 0 {
		goto a
	}
	bu = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	bv = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[119]))) = bv
	if bv == 0 {
		goto a
	}
	t = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	bw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120]))) = bw
	if bw == 0 {
		goto a
	}
	N = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122]))) = bx
	if bx == 0 {
		goto a
	}
	u = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	by = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123]))) = by
	if by == 0 {
		goto a
	}
	O = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124]))) = bz
	if bz == 0 {
		goto a
	}
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	bB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[126]))) = bB
	if bB == 0 {
		goto a
	}
	P = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	bC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128]))) = bC
	if bC == 0 {
		goto a
	}
	e = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	bD = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = bD
	if bD == 0 {
		goto a
	}
	v = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	bE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135]))) = bE
	if bE == 0 {
		goto a
	}
	bF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	bG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[136]))) = bG
	if bG == 0 {
		goto a
	}
	Q = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137]))) = bH
	if bH == 0 {
		goto a
	}
	w = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	gw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = gw
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e5
	bI = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141]))) = bI
	if bI == 0 {
		goto a
	}
	bJ = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e6
	bK = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[142]))) = bK
	if bK == 0 {
		goto a
	}
	bL = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e7
	bM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[143]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	bO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[145]))) = bO
	if bO == 0 {
		goto a
	}
	o = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fc
	bP = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	bR = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[148]))) = bR
	if bR == 0 {
		goto a
	}
	p = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fh
	bS = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = bS
	if bS == 0 {
		goto a
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fi
	bT = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[151]))) = bU
	if bU == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fm
	bV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[152]))) = bV
	if bV == 0 {
		goto a
	}
	R = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	bW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[154]))) = bW
	if bW == 0 {
		goto a
	}
	S = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	bX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[156]))) = bX
	if bX == 0 {
		goto a
	}
	T = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gx
	fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	bY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159]))) = bY
	if bY == 0 {
		goto a
	}
	U = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	bZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160]))) = bZ
	if bZ == 0 {
		goto a
	}
	b0 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	b1 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[162]))) = b1
	if b1 == 0 {
		goto a
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	b2 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	b3 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[164]))) = b3
	if b3 == 0 {
		goto a
	}
	V = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	b4 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[165]))) = b4
	if b4 == 0 {
		goto a
	}
	W = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	b5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[168]))) = b5
	if b5 == 0 {
		goto a
	}
	b6 = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gy
	b7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[169]))) = b7
	if b7 == 0 {
		goto a
	}
	b8 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	b9 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[171]))) = b9
	if b9 == 0 {
		goto a
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	ca = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	cb = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[172]))) = cb
	if cb == 0 {
		goto a
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	cc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fF
	cd = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[173]))) = cd
	if cd == 0 {
		goto a
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	ce = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cf = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[174]))) = cf
	if cf == 0 {
		goto a
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fI
	cg = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	ch = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[175]))) = ch
	if ch == 0 {
		goto a
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fK
	ci = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	cj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[177]))) = cj
	if cj == 0 {
		goto a
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	ck = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fN
	cl = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[179]))) = cl
	if cl == 0 {
		goto a
	}
	fO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fO
	cm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	cn = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[181]))) = cn
	if cn == 0 {
		goto a
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	co = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fR
	cp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[182]))) = cp
	if cp == 0 {
		goto a
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	cq = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	cr = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[183]))) = cr
	if cr == 0 {
		goto a
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	cs = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	ct = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[184]))) = ct
	if ct == 0 {
		goto a
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	cu = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	cv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[186]))) = cv
	if cv == 0 {
		goto a
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	cw = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fZ
	cx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[187]))) = cx
	if cx == 0 {
		goto a
	}
	j = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f5
	cy = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194]))) = cy
	if cy == 0 {
		goto a
	}
	cz = m.G1
	gz = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gz
	cA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[196]))) = cA
	if cA == 0 {
		goto a
	}
	f6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	f7 = m.G1
	cB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[197]))) = cB
	if cB == 0 {
		goto a
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = f8
	f9 = m.G1
	cC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[198]))) = cC
	if cC == 0 {
		goto a
	}
	ga = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = m.G1
	cD = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[199]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	cE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[202]))) = cE
	if cE == 0 {
		goto a
	}
	Y = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf
	cF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[204]))) = cF
	if cF == 0 {
		goto a
	}
	Z = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	cG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[206]))) = cG
	if cG == 0 {
		goto a
	}
	aa = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gj
	cH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[208]))) = cH
	if cH == 0 {
		goto a
	}
	ab = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	cI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[210]))) = cI
	if cI == 0 {
		goto a
	}
	ac = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	cJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[211]))) = cJ
	if cJ == 0 {
		goto a
	}
	ad = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	cK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[212]))) = cK
	if cK == 0 {
		goto a
	}
	ae = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	cL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[213]))) = cL
	if cL == 0 {
		goto a
	}
	cM = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	cN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[215]))) = cN
	if cN != 0 {
		cO = 0
		goto b
	}
a:
	cO = -1
b:
	m.G0 = b + 48
	return cO
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, ez, b, eA, aY, aZ, bp, eB, eC, F, ar, eD, eE, eF, as, bq int32
	var c, o, a0, br, V, eG, a1, G, eH, bs, a2, at, eI, eJ, eK, bt int32
	var bu, bv, a3, bw, eL, a4, p, q, bx, a5, eM, eN, eO, eP, eQ, by int32
	var au, eR, a6, w, eS, bz, W, bA, av, bB, eT, r, s, n, bC, bD int32
	var eU, eV, aw, bE, bF, eW, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, eX, bT, eY, ax, ay, H, x, eZ, bU, e0, e1, e2, e3 int32
	var e4, a7, e5, bV, bW, a8, e6, bX, a9, bY, e7, e8, ba, bZ, e9, L int32
	var b0, fa, N, b1, b2, b3, az, b4, b5, fb, b6, fc, O, b7, b8, fd int32
	var X, b9, ca, aA, fe, cb, cc, ff, cd, ce, fg, P, cf, cg, fh, bb int32
	var fi, Y, ch, ci, fj, fk, fl, cj, d, fm, ck, fn, cl, fo, fp, cm int32
	var fq, fr, fs, ft, cn, co, Z, cp, cq, aa, cr, cs, e, ab, aB, ct int32
	var cu, cv, t, cw, fu, cx, cy, cz, bc, cA, ac, cB, bd, cC, ad, ae int32
	var cD, cE, cF, cG, aC, cH, cI, cJ, cK, cL, cM, Q, aD, aE, fv, fw int32
	var aF, cN, cO, cP, cQ, cR, cS, be, fx, fy, fz, fA, af, y, z, A int32
	var B, cT, aG, cU, cV, cW, cX, cY, cZ, I, aH, bf, fB, fC, fD, c0 int32
	var fE, u, fF, fG, aI, aJ, c1, c2, c3, c4, c5, ag, R, c6, S, c7 int32
	var c8, c9, da, fH, db, dc, aK, dd, de, df, dg, dh, di, dj, f, g int32
	var h, aL, dk, dl, dm, dn, do, dp, C, i, j, dq, aM, dr, ds, dt int32
	var aN, du, dv, dw, dx, fI, J, D, fJ, dy, fK, fL, fM, fN, fO, bg int32
	var dz, dA, bh, fP, dB, bi, dC, fQ, fR, bj, fS, T, dD, dE, fT, bk int32
	var fU, ah, dF, dG, fV, fW, fX, dH, k, fY, dI, fZ, dJ, f0, f1, dK int32
	var f2, f3, f4, f5, dL, dM, ai, dN, dO, aj, dP, dQ, l, ak, aO, dR int32
	var dS, dT, v, dU, f6, dV, dW, dX, bl, dY, al, dZ, bm, d0, am, an int32
	var d1, d2, d3, d4, aP, d5, d6, d7, d8, d9, ea, U, aQ, aR, f7, f8 int32
	var aS, eb, ec, ed, ee, ef, eg, bn, f9, ao, ap, eh, aT, ei, ej, ek int32
	var el, em, en, aU, eo, ep, aV, eq, er, aW, es, et, ga, E, K, eu int32
	var ev, aX, ew, ex, ey, aq int32
	var gb int64
	_, _, _, _, _, _ = eF, eK, eO, fw, fD, f8
	bo = 0
	ez = m.G0
	b = ez - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	eA = m.G1
	gb = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gb
	if l3 == bo {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto e
	}
	if aY == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 31362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 104795
	eI = m.G13
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, at+104387, b+32)
	a = m.M
e:
	ey = m.G1
	Fn2460(m, ey+31298, 683, ey+2690)
	a = m.M
	aq = 0
g:
	m.G0 = b + 144
	return aq
W:
	bx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if bx != 0 {
		goto ax
	}
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 49154
	eM = m.G14
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, a5+50000, b)
	a = m.M
	f = c
	g = a5 + 2690
	h = 685
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		C = f
		i = g
		j = h
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dk {
		C = f
		i = g
		j = h
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dl
	if dl != 0 {
		C = f
		i = g
		j = h
		goto d
	}
	dm = aL
	dn = f
	do = g
	dp = h
ay:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	C = dn
	i = do
	j = dp
d:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM == dq {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dt
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == dt {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(V)+88))
	fI = m.G13
	if dx == dw {
		ao = i
		ap = j
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fI)))
	if J == D {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(fJ)+84))
	if dy&67108864 == 0 {
		goto az
	}
	fK = Fn2769(m, J, D)
	a = m.M
	bj = fK
X:
	if bj == 0 {
		ao = i
		ap = j
		goto h
	}
o:
	fS = m.G1
	Fn2460(m, fS+31298, j, i)
	a = m.M
	Fn2770(m, V, b+120, b+128, b+124)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dD + 1
aA:
	dE = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[217])))
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[218])))
	fU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bk, fU)
	a = m.M
	if ah == 0 {
		goto aB
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		k = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dF + 1
	k = ah
Y:
	fY = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[31])))
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if dJ == 0 {
		goto aC
	}
	f0 = m.G1
	f1 = m.Env.Py_EnterRecursiveCall(m, f0+8445)
	a = m.M
	if f1 != 0 {
		l = k
		goto b
	}
	dK = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, k, dI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dK != 0 {
		ai = dK
		goto Z
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		l = k
		goto b
	}
	f3 = m.G1
	f4 = m.G18
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	m.Env.PyErr_SetString(m, f5, f3+40250)
	a = m.M
	l = k
b:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	if l == aO {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	v = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if v == dU {
		goto aD
	}
	f6 = m.G5
	if v != f6 {
		goto aE
	}
aD:
	dV = 0
	if v == dV {
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	d0 = 0
	am = d0
	an = d0
	d1 = dV
aF:
	Fn2770(m, ak, b+132, b+136, b+140)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto aa
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d1
	if aP == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	if an == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR == 0 {
		goto ab
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if f7 == U {
		goto ab
	}
	f8 = m.Env.PyException_SetTraceback(m, aR, U)
	a = m.M
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = aR
	if aS == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	f9 = m.G1
	ao = f9 + 2690
	ap = 698
h:
	eh = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a4
	if aT == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ei {
		goto x
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ej
	if ej != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ek {
		goto y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = el
	if el != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = en
	if en != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eo {
		goto A
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ep
	if ep != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV == 0 {
		goto B
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == 0 {
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < es {
		goto C
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = et
	if et != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
C:
	ga = m.G1
	Fn2460(m, ga+31298, ap, ao)
	a = m.M
	E = 0
	K = C
i:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		aq = E
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ew {
		aq = E
		goto g
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex
	if ex != 0 {
		aq = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aq = E
	goto g
aG:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bv + 1
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bw + 1
aI:
	eL = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	a4 = G
	p = a3
	q = eL
	goto W
aJ:
	if F == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
D:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aK:
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(V)+92))
	a1 = eG
aL:
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	if G == 0 {
		goto aM
	}
	eH = m.G5
	if G != eH {
		goto aG
	}
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if bs != 0 {
		a1 = bs
		goto aL
	}
	a2 = 0
	a4 = a2
	p = a2
	q = a2
	goto W
U:
	if l2 != 1 {
		goto aw
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	c = as
	goto D
V:
	eB = m.G1
	eC = Fn2662(m, l3, l1+l2<<2, b+96, b+92, l2, aY, eB+31362)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eC < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = F
		goto D
	}
	if F != 0 {
		c = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar + 31362
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar + 104795
	eD = m.G13
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+104387, b+64)
	a = m.M
	goto e
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	goto V
ax:
	eP = m.G39
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eQ)+84))
	if bx != eP {
		goto aP
	}
	if by&134217728 == 0 {
		goto aQ
	}
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a6 = eR
aR:
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	if w == 0 {
		goto aS
	}
	eS = m.G5
	if w != eS {
		goto aT
	}
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bz != 0 {
		a6 = bz
		goto aR
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	r = W
	s = W
	n = W
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aV:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, eV, b+96, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto ad
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	eW = m.G1
	if aw == 0 {
		goto aW
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto ae
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	if s == bI {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	if r == bL {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	if n == bO {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	I = aw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if aH != 0 {
		goto aY
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf + 29194
	fB = m.G14
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, bf+50000, b+16)
	a = m.M
	db = bf + 2690
aZ:
	f = I
	g = db
	h = 696
	goto a
f:
	cT = *(*int32)(unsafe.Add(a, uint32(au)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = af
	if aG == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	if A == 0 {
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	if B == 0 {
		f = c
		g = y
		h = z
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		f = c
		g = y
		h = z
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		f = c
		g = y
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = c
	g = y
	h = z
	goto a
j:
	fg = m.G1
	Fn2460(m, fg+31298, ax, ay)
	a = m.M
	Fn2770(m, au, b+128, b+124, b+120)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
a0:
	cg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[217])))
	bb = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[218])))
	fi = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fh, bb, fi)
	a = m.M
	if Y == 0 {
		goto a1
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		d = Y
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch + 1
	d = Y
af:
	fm = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[26])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fn)+64))
	if cl == 0 {
		goto a2
	}
	fo = m.G1
	fp = m.Env.Py_EnterRecursiveCall(m, fo+8445)
	a = m.M
	if fp != 0 {
		e = d
		goto c
	}
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, d, ck, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cm != 0 {
		Z = cm
		goto ag
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		e = d
		goto c
	}
	fr = m.G1
	fs = m.G18
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+40250)
	a = m.M
	e = d
c:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if e == aB {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if t == cw {
		goto a3
	}
	fu = m.G5
	if t != fu {
		goto a4
	}
a3:
	cx = 0
	if t == cx {
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		goto K
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	if cz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	cC = 0
	ad = cC
	ae = cC
	cD = cx
a5:
	Fn2770(m, ab, b+116, b+112, b+108)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	if aC == 0 {
		goto L
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	if ae == 0 {
		goto M
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto M
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	if ad == 0 {
		goto N
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE == 0 {
		goto ai
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if fv == Q {
		goto ai
	}
	fw = m.Env.PyException_SetTraceback(m, aE, Q)
	a = m.M
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = aE
	if aF == 0 {
		goto O
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cN {
		goto O
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cO
	if cO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	if aD == 0 {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	af = fz
	y = fx + 2690
	z = 690
	A = fA
	B = fy
	goto f
aP:
	if by&268435456 == 0 {
		goto a6
	}
	I = c
	goto aX
aQ:
	bZ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[218])))
	L = Fn2441(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	if L != 0 {
		goto a7
	}
	C = c
	i = bZ + 2690
	j = 692
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bA + 1
a8:
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bB + 1
a9:
	eT = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	r = w
	s = av
	n = eT
	goto aU
aW:
	bR = 688
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	eX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(au)+88))
	eY = m.G55
	if bT == 0 {
		af = r
		y = eX + 2690
		z = bR
		A = s
		B = n
		goto f
	}
	if aw != 0 {
		goto ba
	}
	ax = 688
bb:
	if aw != 0 {
		goto bc
	}
	ay = eW + 2690
bd:
	H = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	if H == x {
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eZ)+84))
	if bU&67108864 == 0 {
		goto be
	}
	e0 = Fn2769(m, H, x)
	a = m.M
	ba = e0
aj:
	if ba != 0 {
		goto j
	}
	af = r
	y = ay
	z = ax
	A = s
	B = n
	goto f
ba:
	ax = 0
	goto bb
bc:
	ay = 0
	goto bd
be:
	e1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+84))
	if -1 < e2 {
		goto k
	}
	if -1 < bU {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if e3&1073741824 == 0 {
		goto k
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if e4&64 == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if a7 == 0 {
		goto bf
	}
	e5 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if 1 <= bV {
		goto bg
	}
	af = r
	y = e5 + 2690
	z = bR
	A = s
	B = n
	goto f
k:
	e8 = m.Env.PyErr_GivenExceptionMatches(m, H, x)
	a = m.M
	ba = e8
	goto aj
bf:
	a9 = H
bh:
	if a9 == 0 {
		goto bi
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if bY == x {
		goto j
	}
	a9 = bY
	goto bh
bg:
	bW = bV
	a8 = a7 + 16
bj:
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e6 == x {
		goto j
	}
	bX = bW + -1
	if bX != 0 {
		bW = bX
		a8 = a8 + 4
		goto bj
	}
	af = r
	y = ay
	z = ax
	A = s
	B = n
	goto f
bi:
	e7 = m.G19
	ba = base.B2i32(x == e7)
	goto aj
a7:
	b0 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[28])))
	N = Fn2496(m, L, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	b1 = 692
	if N == 0 {
		f = c
		g = b0 + 2690
		h = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto ak
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	Fn2495(m, N, az, az, az)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto al
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fb = m.G1
	f = c
	g = fb + 2690
	h = b1
	goto a
a6:
	b6 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[218])))
	O = Fn2441(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O == 0 {
		f = c
		g = b6 + 2690
		h = 694
		goto a
	}
	b7 = 694
	b8 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[31])))
	X = Fn2496(m, O, fd)
	a = m.M
	if X == 0 {
		C = c
		i = b8 + 2690
		j = b7
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	Fn2495(m, X, aA, aA, aA)
	a = m.M
	fe = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(cb <= 1073741823) {
		C = c
		i = fe + 2690
		j = b7
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	ff = m.G1
	cd = ff + 2690
	ce = 694
	if cc != 0 {
		C = c
		i = cd
		j = ce
		goto d
	}
	dm = X
	dn = c
	do = cd
	dp = ce
	goto ay
a1:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto an
	}
	fj = m.G17
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, ci, fk)
	a = m.M
	if fl != 0 {
		goto bk
	}
	e = 0
	goto c
an:
	cj = Fn2463(m, bb)
	a = m.M
	if cj != 0 {
		d = cj
		goto af
	}
	e = 0
	goto c
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	aa = 0
	Fn2495(m, Z, aa, aa, P)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		e = aa
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		e = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto c
a2:
	cn = 0
	co = m.Env.PyObject_Call(m, d, ck, cn)
	a = m.M
	if co == cn {
		e = d
		goto c
	}
	Z = co
	goto ag
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cA + 1
bl:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ac != 0 {
		goto bm
	}
	bd = 0
ap:
	ad = bd
	ae = bc
	cD = t
	goto a5
bm:
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		bd = ac
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB + 1
	bd = ac
	goto ap
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a4
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dd
	if aK == dd {
		goto R
	}
	de = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < de {
		goto R
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = df
	if df != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if q != 0 {
		goto bo
	}
	E = S
	K = I
	goto i
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		u = aH
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	u = fE
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	fF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fG = m.G22
	if fF == fG {
		goto bq
	}
	c5 = -2147483647
	ag = u
	R = 0
	c6 = b + 100
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = Fn2447(m, ag, c6, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if R == 0 {
		goto T
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto T
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fH = m.G1
	if S != 0 {
		goto bn
	}
	db = fH + 2690
	goto aZ
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c1 + 1
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c2 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto ar
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	c5 = 2
	ag = aJ
	R = aI
	c6 = b + 96
	goto br
bo:
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(di <= 1073741823) {
		E = S
		K = I
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		E = S
		K = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = S
	K = I
	goto i
az:
	fL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto l
	}
	if -1 < dy {
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fN&1073741824 == 0 {
		goto l
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fO&64 == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if bg == 0 {
		goto bu
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if dz < 1 {
		ao = i
		ap = j
		goto h
	}
	dA = dz
	bh = bg + 16
bv:
	fP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fP == D {
		goto o
	}
	dB = dA + -1
	if dB == 0 {
		ao = i
		ap = j
		goto h
	}
	dA = dB
	bh = bh + 4
	goto bv
l:
	fR = m.Env.PyErr_GivenExceptionMatches(m, J, D)
	a = m.M
	bj = fR
	goto X
bu:
	bi = J
bw:
	if bi == 0 {
		goto bx
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if dC != D {
		bi = dC
		goto bw
	}
	goto o
bx:
	fQ = m.G19
	bj = base.B2i32(D == fQ)
	goto X
aB:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto as
	}
	fV = m.G17
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, dG, fW)
	a = m.M
	if fX != 0 {
		goto by
	}
	l = 0
	goto b
as:
	dH = Fn2463(m, bk)
	a = m.M
	if dH != 0 {
		k = dH
		goto Y
	}
	l = 0
	goto b
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
at:
	aj = 0
	Fn2495(m, ai, aj, aj, T)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dP {
		l = aj
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dQ
	if dQ != 0 {
		l = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aj
	goto b
aC:
	dL = 0
	dM = m.Env.PyObject_Call(m, k, dI, dL)
	a = m.M
	if dM == dL {
		l = k
		goto b
	}
	ai = dM
	goto Z
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dY + 1
bz:
	al = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if al != 0 {
		goto bA
	}
	bm = 0
au:
	am = bm
	an = bl
	d1 = v
	goto aF
bA:
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		bm = al
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dZ + 1
	bm = al
	goto au
}
func Fn3271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, cs, fR, bL, bM, ct, bN, cu, fS, fT, cv, fU, cw, fV, cx int32
	var bO, fW, bh, fX, fY, fZ, bi, cy, cz, bj, cA, bP, bQ, cB, f0, cC int32
	var f1, cD, f, cE, bk, bR, cF, f2, cG, cH, aD, f3, T, f4, cI, cJ int32
	var cK, f5, f6, f7, bl, cL, cM, cN, f8, cO, cP, cQ, cR, cS, g, cT int32
	var cU, bS, f9, ga, gb, U, bm, gc, gd, t, cV, cW, cX, cY, cZ, ge int32
	var c0, c1, gf, bT, c2, gg, gh, c3, gi, gj, c4, bU, c5, c, gk, c6 int32
	var bV, gl, c7, gm, gn, h, bW, gp, c8, c9, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, bn, gB, bX, bo, da, j, bY, gC, db, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, bp, aE, k, gO, dc, bZ, gP int32
	var dd, gQ, gR, i, de, bq, b0, gS, df, dg, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, br, b1, g4, bs, b2, dh, p, bt, g5, g6, g7 int32
	var g8, di, bu, g9, ha, hb, dj, b3, b4, b5, dk, e, dl, dm, dn, do int32
	var dp, dq, q, dr, ds, dt, hc, hd, he, du, dv, dw, hf, hg, hh, aF int32
	var hi, hj, hk, hl, d, aG, dx, hm, b6, hn, aH, dy, dz, ho, hp, hq int32
	var dA, l, b7, dB, aI, hr, hs, ht, hu, V, W, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, hv, hw, b8, b9, dL, dM, dN, dO, X, u, dP, dQ int32
	var dR, hx, v, dS, w, dT, dU, dV, dW, dX, dY, dZ, d0, ca, d1, d2 int32
	var d3, hy, d4, cb, hz, d5, hA, hB, d6, d7, d8, d9, ea, hC, cc, hD int32
	var aJ, eb, ec, hE, hF, hG, ed, n, ee, cd, aK, hH, hI, hJ, hK, Y int32
	var ef, Z, eg, eh, hL, hM, ce, cf, ei, ej, ek, el, x, aa, em, en int32
	var cg, hN, hO, y, eo, z, ep, eq, er, es, et, eu, ev, ew, ch, ex int32
	var ey, ez, hP, eA, ci, hQ, eB, hR, hS, eC, eD, eE, eF, eG, hT, cj int32
	var hU, aL, eH, eI, hV, hW, hX, eJ, o, eK, aM, hY, hZ, h0, h1, ab int32
	var ac, eL, eM, h2, h3, ck, cl, eN, eO, eP, eQ, eR, A, eS, ad, cm int32
	var h4, h5, B, eT, C, eU, eV, eW, eX, eY, eZ, e0, e1, cn, e2, e3 int32
	var e4, bv, bw, bx, by, bz, co, h6, e5, cp, h7, e6, h8, h9, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, D, E, ff, fg, fh, fi, cq, fj, fk, fl int32
	var fm, fn, fo, fp, fq, F, G, H, I, J, K, L, N, O, fr, fs int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, ae, af, ag, ah, ai, aj, ak, al int32
	var ft, fu, aV, aW, aX, aY, aZ, a0, a1, am, an, ao, ap, aq, ar, as int32
	var fv, fw, a2, a3, a4, a5, a6, a7, at, au, av, aw, ax, ay, fx, fy int32
	var a8, a9, ba, bb, bc, bA, bB, bC, bD, bE, fz, fA, bd, be, bF, bf int32
	var fB, cr, az, aA, aB, aC, fC, fD, P, Q, R, fE, fF, bG, bH, bI int32
	var fG, S, r, s, fH, fI, fJ, fK, bJ, fL, fM, bK, fN, fO, bg int32
	var ia, fP int64
	_, _, _, _ = fZ, f3, f4, f7
	fQ = m.G0
	b = fQ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fR
	ia = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ia
	if l3 == 0 {
		goto B
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto h
	}
	if bL == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 16024
	f4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	cI = T + 4536
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	if l2 < 1 {
		goto ay
	}
	cJ = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	if l2 < 1 {
		goto aA
	}
	cK = T + 21106
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	f5 = m.G13
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, T+104387, b)
	a = m.M
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bl == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
i:
	cN = m.G1
	Fn3157(m, cN+15991, 201, cN+1858)
	a = m.M
	bg = 0
d:
	m.G0 = b + 128
	return bg
b:
	if r == 0 {
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fH {
		goto j
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fI
	if fI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	fJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fJ {
		goto E
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fK
	if fK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ == 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fL {
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fM
	if fM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		bg = s
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fN {
		bg = s
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fO
	if fO != 0 {
		bg = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bg = s
	goto d
e:
	fG = m.G1
	Fn3157(m, fG+15991, bH, fG+1858)
	a = m.M
	S = bG
	r = bI
	s = 0
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bR
	cT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cT + 1
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cU + 1
aD:
	bS = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[225])))
	gb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[226])))
	U = Fn3146(m, ga, b+96, 1, gb, 2)
	a = m.M
	if U != 0 {
		goto aE
	}
	bG = g
	bH = 208
	bI = f
	goto e
G:
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)+152))
	cO = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, bk, 0)
	a = m.M
	if cO != 0 {
		g = cO
		goto F
	}
	cP = 201
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		bG = cQ
		bH = cP
		bI = f
		goto e
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	bG = cS
	bH = cP
	bI = f
	goto e
f:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[222])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[223])))
	if cF < 1 {
		goto G
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if f2 != 16 {
		goto G
	}
	cG = m.G1
	cH = cF + -1
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[223]))) = cH
	aD = *(*int32)(unsafe.Add(a, uint32(cG+815668+cH<<2)+1196))
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = fP
	*(*int64)(unsafe.Add(a, uint32(aD))) = fP
	f3 = m.Env.PyObject_Init(m, aD, bk)
	a = m.M
	m.Env.PyObject_GC_Track(m, aD)
	a = m.M
	g = aD
	goto F
B:
	switch l2 + -1 {
	case 0:
		bP = 0
		goto H
	case 1:
		goto aF
	default:
		goto av
	}
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bi == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cy {
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cz
	if cz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto c
C:
	fS = m.G1
	fT = Fn3241(m, l3, l1+l2<<2, b+96, b+56, l2, bL, fS+16024)
	a = m.M
	if fT < 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cv != 0 {
		bO = cv
		goto aG
	}
	fU = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < cw {
		goto aH
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = cw + 1
aH:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	bO = cx
aG:
	if l2 != 0 {
		f = bO
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fW != 0 {
		f = bO
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 16024
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 104795
	fX = m.G13
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, bh+104387, b+32)
	a = m.M
	goto h
D:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	goto C
au:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ct {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ct + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	goto D
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	if bP != 0 {
		f = bP
		goto f
	}
	f0 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < cC {
		goto aL
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = cC + 1
aL:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	f = cD
	goto f
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cA + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bP = bj
	goto H
aw:
	cI = T + 5039
	goto ax
ay:
	cJ = 1
	goto az
aA:
	cK = T + 104795
	goto aB
aE:
	bm = 0
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[224])))
	t = Fn3147(m, U, gd)
	a = m.M
	if t != 0 {
		goto aN
	}
	fg = U
	fh = f
	fi = 208
aO:
	cq = 0
	fj = fg
	fk = fh
	fl = cq
	fm = bm
	fn = fi
	fo = cq
	fp = cq
aP:
	fq = 0
	F = fj
	G = fk
	H = fq
	I = fl
	J = fq
	K = fm
	L = fn
	N = fo
	O = fp
g:
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		aN = G
		aO = H
		aP = I
		aQ = J
		aR = K
		aS = L
		aT = N
		aU = O
		goto l
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		aN = G
		aO = H
		aP = I
		aQ = J
		aR = K
		aS = L
		aT = N
		aU = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aN = G
	aO = H
	aP = I
	aQ = J
	aR = K
	aS = L
	aT = N
	aU = O
l:
	if aQ == 0 {
		aV = aN
		aW = aO
		aX = aP
		aY = aR
		aZ = aS
		a0 = aT
		a1 = aU
		goto m
	}
	ae = aN
	af = aO
	ag = aP
	ah = aQ
	ai = aR
	aj = aS
	ak = aT
	al = aU
n:
	ft = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ft {
		aV = ae
		aW = af
		aX = ag
		aY = ai
		aZ = aj
		a0 = ak
		a1 = al
		goto m
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fu
	if fu != 0 {
		aV = ae
		aW = af
		aX = ag
		aY = ai
		aZ = aj
		a0 = ak
		a1 = al
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aV = ae
	aW = af
	aX = ag
	aY = ai
	aZ = aj
	a0 = ak
	a1 = al
m:
	if aW == 0 {
		a2 = aV
		a3 = aX
		a4 = aY
		a5 = aZ
		a6 = a0
		a7 = a1
		goto o
	}
	am = aV
	an = aW
	ao = aX
	ap = aY
	aq = aZ
	ar = a0
	as = a1
p:
	fv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fv {
		a2 = am
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		a7 = as
		goto o
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fw
	if fw != 0 {
		a2 = am
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		a7 = as
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	a2 = am
	a3 = ao
	a4 = ap
	a5 = aq
	a6 = ar
	a7 = as
o:
	if a3 == 0 {
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		bc = a7
		goto q
	}
	at = a2
	au = a3
	av = a4
	aw = a5
	ax = a6
	ay = a7
r:
	fx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fx {
		a8 = at
		a9 = av
		ba = aw
		bb = ax
		bc = ay
		goto q
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fy
	if fy != 0 {
		a8 = at
		a9 = av
		ba = aw
		bb = ax
		bc = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	a8 = at
	a9 = av
	ba = aw
	bb = ax
	bc = ay
q:
	if bb == 0 {
		bd = a8
		be = a9
		bF = ba
		bf = bc
		goto s
	}
	bA = a8
	bB = a9
	bC = ba
	bD = bb
	bE = bc
aQ:
	fz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fz {
		bd = bA
		be = bB
		bF = bC
		bf = bE
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fA
	if fA != 0 {
		bd = bA
		be = bB
		bF = bC
		bf = bE
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	bd = bA
	be = bB
	bF = bC
	bf = bE
s:
	fB = m.G1
	Fn3157(m, fB+15991, bF, fB+1858)
	a = m.M
	cr = 0
	if bf == cr {
		P = bd
		Q = cr
		R = be
		goto t
	}
	az = bd
	aA = cr
	aB = be
	aC = bf
u:
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		P = az
		Q = aA
		R = aB
		goto t
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		P = az
		Q = aA
		R = aB
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	P = az
	Q = aA
	R = aB
t:
	if R == 0 {
		S = g
		r = P
		s = Q
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		S = g
		r = P
		s = Q
		goto b
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		S = g
		r = P
		s = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = g
	r = P
	s = Q
	goto b
aN:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cV + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto J
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	ge = m.G5
	if f == ge {
		goto aS
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		c = f
		goto aT
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	c4 = f
	bU = c1
aU:
	if 1073741823 < bU {
		goto K
	}
	c5 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	c = c4
aT:
	gk = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[228])))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if c7 == 0 {
		goto aV
	}
	gm = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, bV, c6)
	a = m.M
	h = gm
aW:
	if h != 0 {
		goto aX
	}
	bG = g
	bH = 213
	bI = c
	goto e
aS:
	gf = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[227])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c2 {
		c3 = bT
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c2 + 1
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[227])))
	c3 = gh
aY:
	gi = m.G5
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	c4 = c3
	bU = gj
	goto aU
aV:
	gn = m.Env.PyObject_GetAttr(m, bV, c6)
	a = m.M
	h = gn
	goto aW
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gp = m.G25
	if bW != gp {
		goto aZ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c8 <= 1073741823 {
		goto a0
	}
	j = h
v:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = m.G25
	if bY != gC {
		goto a1
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		k = c
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
	k = c
L:
	gO = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[228])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dd == 0 {
		goto a2
	}
	gQ = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, bZ, dc)
	a = m.M
	i = gQ
a3:
	de = 214
	if i != 0 {
		goto a4
	}
	bq = 0
	F = k
	G = c
	H = bq
	I = bq
	J = j
	K = bm
	L = de
	N = bq
	O = bq
	goto g
M:
	if 1073741823 < bX {
		j = bo
		goto v
	}
	da = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = da
	if da != 0 {
		j = bo
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = bo
	goto v
aZ:
	gq = m.G24
	if bW != gq {
		goto a5
	}
	gr = m.G24
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+44))
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bn = gt
N:
	if bn != 0 {
		goto a6
	}
	fg = h
	fh = c
	fi = 213
	goto aO
a0:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	bX = c9
	bo = h
	goto M
a5:
	gu = m.G23
	if bW == gu {
		gv = m.G23
		gw = *(*int32)(unsafe.Add(a, uint32(gv)+44))
		gx = m.T0[gw].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bn = gx
		goto N
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[229])))
	gA = m.Env.PyObject_Format(m, h, gz)
	a = m.M
	bn = gA
	goto N
a6:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = gB
	bo = bn
	goto M
a1:
	gD = m.G24
	if bY != gD {
		goto a7
	}
	gE = m.G24
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+44))
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bp = gG
O:
	if bp != 0 {
		k = bp
		goto L
	}
	aE = 0
	ae = c
	af = aE
	ag = aE
	ah = j
	ai = aE
	aj = 213
	ak = aE
	al = aE
	goto n
a7:
	gH = m.G23
	if bY == gH {
		gI = m.G23
		gJ = *(*int32)(unsafe.Add(a, uint32(gI)+44))
		gK = m.T0[gJ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bp = gK
		goto O
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[229])))
	gN = m.Env.PyObject_Format(m, c, gM)
	a = m.M
	bp = gN
	goto O
a2:
	gR = m.Env.PyObject_GetAttr(m, bZ, dc)
	a = m.M
	i = gR
	goto a3
a4:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G25
	if b0 != gS {
		goto a8
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if df <= 1073741823 {
		goto a9
	}
	p = i
w:
	bt = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	di = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	bu = 7
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b3 = 25
	b4 = 31
	b5 = 2
	dk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = Fn3257(m, b+96, bu, g9+ha+hb+98, dj<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(dj)>>(uint(b5)%32))&bu|(di<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(di)>>(uint(b5)%32))&bu)|(dk<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(dk)>>(uint(b5)%32))&bu))
	a = m.M
	if e != 0 {
		goto ba
	}
	dC = k
	dD = p
	dE = j
	dF = bm
	dG = 213
	dH = 0
bb:
	dI = 0
	F = dC
	G = c
	H = dI
	I = dD
	J = dE
	K = dF
	L = dG
	N = dI
	O = dH
	goto g
P:
	if 1073741823 < b2 {
		p = bs
		goto w
	}
	dh = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		p = bs
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = bs
	goto w
a8:
	gT = m.G24
	if b0 != gT {
		goto bc
	}
	gU = m.G24
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	gW = m.T0[gV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	br = gW
Q:
	if br != 0 {
		goto bd
	}
	b1 = 0
	F = k
	G = c
	H = i
	I = b1
	J = j
	K = bm
	L = de
	N = b1
	O = b1
	goto g
a9:
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	bs = i
	b2 = dg
	goto P
bc:
	gX = m.G23
	if b0 == gX {
		gY = m.G23
		gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
		g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		br = g0
		goto Q
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[229])))
	g3 = m.Env.PyObject_Format(m, i, g2)
	a = m.M
	br = g3
	goto Q
bd:
	g4 = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = br
	b2 = g4
	goto P
a:
	ff = m.G1
	Fn3157(m, ff+15991, D, ff+1858)
	a = m.M
	az = c
	aA = 0
	aB = E
	aC = e
	goto u
R:
	fe = 0
	am = c
	an = q
	ao = fe
	ap = fe
	aq = ds
	ar = dv
	as = e
	goto p
be:
	dJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dJ {
		goto S
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dK
	if dK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	hv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hw = m.G22
	if hv == hw {
		goto bf
	}
	X = l
	u = 0
	dP = b + 64 | 4
	dQ = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	dR = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hx
	v = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[235])))
	if v == 0 {
		d1 = X
		d2 = u
		d3 = W
		goto bh
	}
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dS + 1
bi:
	w = m.Env.PyObject_Vectorcall(m, X, dP, dQ, v)
	a = m.M
	if u == 0 {
		goto x
	}
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto T
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dX {
		goto U
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dY
	if dY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto V
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if w != 0 {
		goto bj
	}
	ca = 0
	d1 = ca
	d2 = ca
	d3 = ca
bh:
	bv = d1
	bw = d2
	bx = 0
	by = 225
	bz = d3
W:
	co = 0
	if bv == co {
		aN = c
		aO = bw
		aP = co
		aQ = bx
		aR = d
		aS = by
		aT = bz
		aU = e
		goto l
	}
	F = bv
	G = c
	H = bw
	I = co
	J = bx
	K = d
	L = by
	N = bz
	O = e
	goto g
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto X
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto Y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto Z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		D = 217
		E = 0
		goto a
	}
	dr = 0
	ds = 217
	dt = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[236])))
	hd = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[237])))
	he = m.Env.PyDict_SetItem(m, q, hc, hd)
	a = m.M
	if !(dr <= he) {
		du = 0
		am = c
		an = q
		ao = du
		ap = dr
		aq = ds
		ar = du
		as = e
		goto p
	}
	dv = 0
	dw = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[238])))
	hg = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[239])))
	hh = m.Env.PyDict_SetItem(m, q, hf, hg)
	a = m.M
	if hh < dv {
		goto R
	}
	aF = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[240])))
	hj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[241])))
	hk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[242])))
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243])))
	d = Fn3155(m, aF+688700, hi, g, hj, hk, hl)
	a = m.M
	if d == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = q
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
	if aG == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dx = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[242])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[244])))
	hn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hm, b6, hn)
	a = m.M
	if aH == 0 {
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dy {
		l = aH
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dy + 1
	l = aH
aa:
	b7 = 0
	dB = 228
	aI = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[245])))
	hs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[241])))
	ht = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[242])))
	hu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[246])))
	V = Fn3155(m, aI+688716, hr, b7, hs, ht, hu)
	a = m.M
	if V != 0 {
		goto bl
	}
	fj = l
	fk = c
	fl = b7
	fm = d
	fn = dB
	fo = 0
	fp = e
	goto aP
bk:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto ab
	}
	ho = m.G17
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dz, hp)
	a = m.M
	if hq != 0 {
		goto bm
	}
	D = 225
	E = d
	goto a
ab:
	dA = Fn3160(m, b6)
	a = m.M
	if dA != 0 {
		l = dA
		goto aa
	}
	D = 225
	E = d
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bl:
	W = Fn3272(m, d, V)
	a = m.M
	if W != 0 {
		goto be
	}
	dC = l
	dD = b7
	dE = V
	dF = d
	dG = dB
	dH = e
	goto bb
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dL + 1
bn:
	dM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dM + 1
bo:
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	X = b8
	u = b9
	dP = b + 64
	dQ = 2
	goto bg
bp:
	h6 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[247])))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(h7)+76))
	if e6 == 0 {
		goto bq
	}
	h8 = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, cp, e5, C)
	a = m.M
	e7 = h8
br:
	e8 = 0
	if e8 <= e7 {
		goto bs
	}
	at = c
	au = C
	av = d
	aw = 236
	ax = e8
	ay = e
	goto r
bj:
	hy = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[248])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if d5 == 0 {
		goto bt
	}
	hA = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, cb, d4, w)
	a = m.M
	d6 = hA
bu:
	d7 = 0
	if d7 <= d6 {
		goto bv
	}
	at = c
	au = w
	av = d
	aw = 225
	ax = d7
	ay = e
	goto r
bt:
	hB = m.Env.PyObject_SetAttr(m, cb, d4, w)
	a = m.M
	d6 = hB
	goto bu
bv:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto ad
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	ea = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[242])))
	cc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[249])))
	hD = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hC, cc, hD)
	a = m.M
	if aJ == 0 {
		goto bw
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		n = aJ
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eb + 1
	n = aJ
ae:
	ee = 234
	cd = 0
	aK = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[245])))
	hI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[241])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[242])))
	hK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[250])))
	Y = Fn3155(m, aK+688732, hH, cd, hI, hJ, hK)
	a = m.M
	if Y != 0 {
		goto bx
	}
	ef = 0
	ae = c
	af = ef
	ag = cd
	ah = n
	ai = d
	aj = ee
	ak = ef
	al = e
	goto n
bw:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto af
	}
	hE = m.G17
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, ec, hF)
	a = m.M
	if hG != 0 {
		goto by
	}
	D = 230
	E = d
	goto a
af:
	ed = Fn3160(m, cc)
	a = m.M
	if ed != 0 {
		n = ed
		goto ae
	}
	D = 230
	E = d
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bx:
	Z = Fn3272(m, d, Y)
	a = m.M
	if Z == 0 {
		ae = c
		af = 0
		ag = cd
		ah = n
		ai = d
		aj = ee
		ak = Y
		al = e
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	hL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hM = m.G22
	if hL == hM {
		goto bz
	}
	x = 0
	aa = n
	em = b + 64 | 4
	en = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	cg = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	y = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[252])))
	if y == 0 {
		ex = x
		ey = Z
		ez = aa
		goto bB
	}
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eo + 1
bC:
	z = m.Env.PyObject_Vectorcall(m, aa, em, en, y)
	a = m.M
	if x == 0 {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	er = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto ai
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto aj
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	if z != 0 {
		goto bD
	}
	ch = 0
	ex = ch
	ey = ch
	ez = ch
bB:
	bv = ex
	bw = ey
	bx = ez
	by = 230
	bz = 0
	goto W
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ei {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ei + 1
bE:
	ej = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ej {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ej + 1
bF:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		goto ak
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	x = cf
	aa = ce
	em = b + 64
	en = 2
	goto bA
bD:
	hP = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[253])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hQ)+76))
	if eB == 0 {
		goto bG
	}
	hR = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, ci, eA, z)
	a = m.M
	eC = hR
bH:
	eD = 0
	if eD <= eC {
		goto bI
	}
	at = c
	au = z
	av = d
	aw = 230
	ax = eD
	ay = e
	goto r
bG:
	hS = m.Env.PyObject_SetAttr(m, ci, eA, z)
	a = m.M
	eC = hS
	goto bH
bI:
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eE {
		goto al
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eF
	if eF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	eG = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[242])))
	cj = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[249])))
	hU = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hT, cj, hU)
	a = m.M
	if aL == 0 {
		goto bJ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eH {
		o = aL
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eH + 1
	o = aL
am:
	eK = 0
	aM = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[245])))
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[241])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[242])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[254])))
	ab = Fn3155(m, aM+688748, hY, eK, hZ, h0, h1)
	a = m.M
	if ab != 0 {
		goto bK
	}
	bA = c
	bB = d
	bC = 240
	bD = o
	bE = e
	goto aQ
bJ:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto an
	}
	hV = m.G17
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, eI, hW)
	a = m.M
	if hX != 0 {
		goto bL
	}
	D = 236
	E = d
	goto a
an:
	eJ = Fn3160(m, cj)
	a = m.M
	if eJ != 0 {
		o = eJ
		goto am
	}
	D = 236
	E = d
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bK:
	ac = Fn3272(m, d, ab)
	a = m.M
	if ac == 0 {
		am = c
		an = ab
		ao = eK
		ap = d
		aq = 240
		ar = o
		as = e
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto ao
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eM
	if eM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	h2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h3 = m.G22
	if h2 == h3 {
		goto bM
	}
	eR = b + 64 | 4
	A = 0
	eS = -2147483647
	ad = o
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cm = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h5
	B = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[252])))
	if B == 0 {
		e2 = ac
		e3 = A
		e4 = ad
		goto bO
	}
	eT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eT {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eT + 1
bP:
	C = m.Env.PyObject_Vectorcall(m, ad, eR, eS, B)
	a = m.M
	if A == 0 {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eU {
		goto A
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eV
	if eV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	eW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	eY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eY {
		goto aq
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eZ
	if eZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e0 {
		goto ar
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e1
	if e1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ar:
	if C != 0 {
		goto bp
	}
	cn = 0
	e2 = cn
	e3 = cn
	e4 = cn
bO:
	bv = e2
	bw = 0
	bx = e3
	by = 236
	bz = e4
	goto W
bM:
	ck = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eN {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eN + 1
bQ:
	eO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eO + 1
bR:
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto as
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	eR = b + 64
	A = cl
	eS = 2
	ad = ck
	goto bN
bq:
	h9 = m.Env.PyObject_SetAttr(m, cp, e5, C)
	a = m.M
	e7 = h9
	goto br
bs:
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		goto at
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fa
	if fa != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	fb = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < fc {
		az = c
		aA = fb
		aB = d
		aC = e
		goto u
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = fc + 1
	az = c
	aA = fd
	aB = d
	aC = e
	goto u
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fM, b, bh, fN, bi, bj, b4, bk, b5, bl, b6, bm, b7, bn, fO, fP int32
	var b8, fQ, b9, fR, ca, av, fS, bo, fT, bp, fU, aO, cb, bq, br, cc int32
	var bs, cd, bt, ce, fV, cf, fW, cg, aw, fX, ch, ci, fY, fZ, f0, V int32
	var cj, f1, f2, g, f3, bu, f4, ax, ck, cl, f5, f6, f7, cm, D, f8 int32
	var f9, bv, bw, cn, co, cp, cq, ay, W, cr, cs, ct, i, cu, cv, cw int32
	var cx, bx, cy, ga, by, gb, az, cz, cA, gc, gd, ge, cB, E, gf, gg int32
	var bz, bA, cC, cD, cE, cF, cG, Q, X, cH, gh, R, cI, d, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, gi, gj, cT, cU, aP, cV, gk, bB int32
	var aQ, cW, gl, bC, aR, cX, gm, cY, bD, cZ, c0, aA, gn, gp, gq, gr int32
	var bE, c1, c2, c3, gs, gt, gu, aS, c4, aT, c5, aU, c6, bF, c7, c8 int32
	var c9, da, db, bG, aB, aC, aD, aE, dc, dd, j, de, df, gv, gw, aF int32
	var Y, bH, gx, dg, S, gy, Z, gz, aG, gA, gB, dh, di, dj, dk, dl int32
	var dm, dn, e, f, c, h, gC, do, gD, dp, gE, gF, dq, dr, gG, ds int32
	var gH, dt, gI, gJ, du, bI, gK, dv, gL, dw, gM, gN, y, dx, dy, gO int32
	var gP, bJ, aV, dz, bK, dA, dB, dC, dD, dE, gQ, dF, gR, dG, gS, gT int32
	var z, dH, dI, gU, gV, bL, aW, dJ, bM, dK, dL, dM, dN, dO, dP, gW int32
	var gX, dQ, dR, dS, aX, gY, dT, dU, l, bN, aY, dV, n, w, A, gZ int32
	var g0, dW, g1, bO, dX, bP, dY, dZ, bQ, bR, d0, d1, g2, g3, g4, d2 int32
	var d3, d4, d5, d6, d7, C, aa, d8, d9, g5, ea, g6, eb, g7, g8, B int32
	var aZ, ec, g9, ha, hb, k, ed, bS, ee, ef, eg, eh, ei, hc, hd, ej int32
	var he, ek, hf, hg, T, el, em, hh, bT, hi, aH, en, eo, hj, hk, hl int32
	var ep, ab, eq, er, es, et, hm, eu, hn, ev, ho, hp, U, ew, hq, ex int32
	var ey, ez, bU, bV, bW, a0, a1, a2, a3, eA, eB, hr, hs, ht, hu, hv int32
	var bX, bY, aI, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, eL, eM, bZ, b0, b1, b2, aJ, eN, eO, a4 int32
	var eP, eQ, eR, eS, aK, a5, a6, a7, eT, eU, eV, eW, x, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, aL, F, G, H, I, J, K, L int32
	var N, O, P, e8, e9, fa, fb, fc, fd, aM, fe, am, o, p, q, r int32
	var s, t, u, v, ff, an, ao, ap, aq, ar, as, at, au, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, a8, fu, fv, a9, fw int32
	var fx, ba, fy, fz, bb, fA, fB, b3, bc, hw, hx, hy, bd, fC, fD, be int32
	var fE, fF, bf, fG, fH, bg, fI, fJ, fK, aN int32
	var fL, hz, hA int64
	_, _, _, _, _, _ = fX, f0, gr, gu, hv, hy
	fM = m.G0
	b = fM - 160
	m.G0 = b
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	bh = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fN
	hz = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hA
	if l3 == 0 {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto k
	}
	if bi == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 20155
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 21106
	fX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto az
	}
	ch = aw + 4536
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if l2 < 3 {
		goto aB
	}
	ci = 4
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	fY = m.G13
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, aw+104387, b)
	a = m.M
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	fK = m.G1
	Fn3304(m, fK+20116, 528, fK+2006)
	a = m.M
	aN = 0
e:
	m.G0 = b + 160
	return aN
k:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fC {
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fD
	if fD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc + 20155
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc + 21106
	hw = m.G13
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, bc+104387, b+80)
	a = m.M
	goto k
b:
	cj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[259])))
	bu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[260])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bu, f4)
	a = m.M
	if ax == 0 {
		goto aD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ck {
		D = ax
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck + 1
	D = ax
P:
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f9 = m.G22
	if f8 == f9 {
		goto aE
	}
	ay = D
	W = 0
	cr = b + 132
	cs = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	ct = 0
	i = Fn3295(m, ay, cr, cs, ct)
	a = m.M
	if W == ct {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Q:
	bx = 0
	if i == bx {
		fe = bx
		goto R
	}
	cy = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[259])))
	by = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[261])))
	gb = *(*int32)(unsafe.Add(a, uint32(by)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ga, by, gb)
	a = m.M
	if az == 0 {
		goto aG
	}
	cz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cz {
		E = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cz + 1
	E = az
S:
	gf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gg = m.G22
	if gf == gg {
		goto aH
	}
	cG = b + 128 | 4
	Q = 0
	X = E
	cH = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	gh = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[262])))
	if R != 0 {
		goto aJ
	}
	cQ = Q
	cR = X
aK:
	b0 = cQ
	b1 = cR
	b2 = 0
aL:
	aJ = 0
	if b1 == aJ {
		aK = b0
		a5 = aJ
		a6 = b2
		a7 = aJ
		goto aM
	}
	eN = b0
	eO = aJ
	a4 = b1
	eP = b2
	eQ = aJ
aN:
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	aK = eN
	a5 = eO
	a6 = eP
	a7 = eQ
aM:
	eT = 0
	if aK == eT {
		goto U
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	eW = 543
	x = 0
	if eV != 0 {
		F = x
		G = x
		H = a5
		I = x
		J = eW
		K = a6
		L = x
		N = x
		O = x
		P = a7
		goto f
	}
	eX = aK
	eY = x
	eZ = x
	e0 = a5
	e1 = x
	e2 = eW
	e3 = a6
	e4 = x
	e5 = x
	e6 = x
	e7 = a7
aO:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	F = eY
	G = eZ
	H = e0
	I = e1
	J = e2
	K = e3
	L = e4
	N = e5
	O = e6
	P = e7
f:
	if K == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if P == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if H == 0 {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = F
	p = G
	q = I
	r = i
	s = J
	t = L
	u = N
	v = O
a:
	ff = m.G1
	Fn3304(m, ff+20116, s, ff+2006)
	a = m.M
	an = 0
	ao = o
	ap = p
	aq = q
	ar = r
	as = t
	at = u
	au = v
V:
	if ar == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if aq == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if at == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if ap == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if ao == 0 {
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fs {
		goto y
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft
	if ft != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 == 0 {
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fu {
		goto z
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv
	if fv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a9 == 0 {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bb == 0 {
		aN = an
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fA {
		aN = an
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fB
	if fB != 0 {
		aN = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aN = an
	goto e
K:
	switch l2 + -3 {
	case 0:
		bq = 0
		goto W
	case 1:
		goto aP
	default:
		goto ay
	}
L:
	bn = 0
	fO = m.G1
	fP = Fn3405(m, l3, l1+l2<<2, b+128, bn, b+112, l2, bi, fO+20155, bn)
	a = m.M
	if fP < bn {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b8 != 0 {
		av = b8
		goto aQ
	}
	fQ = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < b9 {
		goto aR
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = b9 + 1
aR:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	av = ca
aQ:
	if 2 < uint32(l2) {
		V = av
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fS != 0 {
		goto aS
	}
	b3 = l2
	goto o
M:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	goto L
N:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	goto M
O:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	goto N
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	goto O
aS:
	bo = l2 + 1
	if bo == 3 {
		V = av
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b+112+bo<<2)))
	if fT == 0 {
		b3 = bo
		goto o
	}
	bp = l2 + 2
	if bp == 3 {
		V = av
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b+112+bp<<2)))
	if fU == 0 {
		b3 = bp
		goto o
	}
	V = av
	goto b
W:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cc + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cd + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	if bq != 0 {
		V = bq
		goto b
	}
	fV = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cf {
		goto a0
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cf + 1
a0:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	V = cg
	goto b
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	bq = aO
	goto W
az:
	ch = aw + 5039
	goto aA
aB:
	ci = 3
	goto aC
R:
	am = 0
	o = fe
	p = am
	q = am
	r = am
	s = 542
	t = am
	u = am
	v = am
	goto a
X:
	fe = 0
	goto R
aD:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a2
	}
	f5 = m.G17
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cl, f6)
	a = m.M
	if f7 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cm = Fn3307(m, bu)
	a = m.M
	if cm == 0 {
		goto X
	}
	D = cm
	goto P
aE:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
a3:
	co = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = co + 1
a4:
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
	ay = bv
	W = bw
	cr = b + 128
	cs = 2
	goto aF
Z:
	aM = 0
	o = bx
	p = aM
	q = aM
	r = i
	s = 543
	t = aM
	u = aM
	v = aM
	goto a
aG:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto a5
	}
	gc = m.G17
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cA, gd)
	a = m.M
	if ge == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cB = Fn3307(m, by)
	a = m.M
	if cB == 0 {
		goto Z
	}
	E = cB
	goto S
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cC + 1
a6:
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
a7:
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	cG = b + 128
	Q = bA
	X = bz
	cH = 4
	goto aI
U:
	aL = 0
	F = aL
	G = aL
	H = a5
	I = eT
	J = 543
	K = a6
	L = aL
	N = aL
	O = aL
	P = a7
	goto f
a8:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G32
	if cS == gi {
		goto a9
	}
	gj = m.G37
	if cS != gj {
		goto ba
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cT != 4 {
		aA = cT
		goto ab
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cV {
		bB = cU
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cV + 1
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = gk
bb:
	aQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cW {
		bC = bB
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cW + 1
	gl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = gl
bc:
	aR = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cX {
		cY = bC
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cX + 1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gm
bd:
	bD = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if cZ <= 1073741823 {
		c8 = cZ
		c9 = aP
		da = aQ
		db = aR
		bG = bD
		goto ac
	}
	aB = aP
	aC = aQ
	aD = aR
	aE = bD
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		e = aB
		f = aC
		c = aD
		h = aE
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd == 0 {
		dj = d
		dk = aB
		dl = aC
		dm = aD
		dn = aE
		goto ae
	}
	e = aB
	f = aC
	c = aD
	h = aE
g:
	gC = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[263])))
	gD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gD)+76))
	if dp == 0 {
		goto be
	}
	gE = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, g, do, e)
	a = m.M
	dq = gE
bf:
	dr = 0
	if dr <= dq {
		goto bg
	}
	o = dr
	p = 0
	q = e
	r = i
	s = 547
	t = f
	u = c
	v = h
	goto a
aJ:
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cI + 1
bh:
	d = m.Env.PyObject_Vectorcall(m, X, cG, cH, R)
	a = m.M
	if Q == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if d != 0 {
		goto a8
	}
	cP = 0
	cQ = cP
	cR = cP
	goto aK
h:
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		F = ad
		G = ae
		H = 0
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		O = ak
		P = al
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	bZ = 0
	if eM == bZ {
		eX = ac
		eY = ad
		eZ = ae
		e0 = bZ
		e1 = af
		e2 = ag
		e3 = ah
		e4 = ai
		e5 = aj
		e6 = ak
		e7 = al
		goto aO
	}
	F = ad
	G = ae
	H = bZ
	I = af
	J = ag
	K = ah
	L = ai
	N = aj
	O = ak
	P = al
	goto f
ah:
	eK = 0
	ac = eC
	ad = eK
	ae = eK
	af = eD
	ag = eE
	ah = eF
	ai = eG
	aj = eH
	ak = eI
	al = eJ
	goto h
D:
	aI = 0
	eC = d
	eD = aI
	eE = bX
	eF = bY
	eG = aI
	eH = aI
	eI = aI
	eJ = aI
	goto ah
i:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto ai
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	hr = Fn3425(m)
	a = m.M
	if hr != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	hs = m.G1
	ht = m.G26
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, hs+41674, b+64)
	a = m.M
bi:
	b0 = a0
	b1 = Y
	b2 = a3
	goto aL
ae:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	e = dk
	f = dl
	c = dm
	h = dn
	goto g
bj:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	Y = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y != 0 {
		goto bk
	}
	bH = 0
	a0 = bH
	a1 = gv + 21106
	a2 = bH
	a3 = bH
	goto i
ak:
	bX = 543
	bY = 0
	goto D
ba:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bj
	}
	goto ak
ac:
	*(*int32)(unsafe.Add(a, uint32(bG))) = c8 + 1
	aB = c9
	aC = da
	aD = db
	aE = bG
	goto ad
bl:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4 + 1
bm:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c5 + 1
bn:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c6 + 1
bo:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= c7 {
		aB = aS
		aC = aT
		aD = aU
		aE = bF
		goto ad
	}
	c8 = c7
	c9 = aS
	da = aT
	db = aU
	bG = bF
	goto ac
ab:
	if aA < 5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	gn = m.G1
	gp = m.G26
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+104471, b+32)
	a = m.M
	goto ak
a9:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 4 {
		goto bl
	}
	aA = c0
	goto ab
bp:
	bE = 0
	c1 = 543
	if aA < bE {
		bX = c1
		bY = bE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	c2 = m.G1
	if aA == 1 {
		goto bq
	}
	c3 = 21106
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + c3
	gs = m.G26
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c2+41674, b+48)
	a = m.M
	bX = c1
	bY = bE
	goto D
bq:
	c3 = 104795
	goto br
bk:
	gx = m.G1
	dg = 0
	S = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if S == 0 {
		a0 = dg
		a1 = gx + 104795
		a2 = 1
		a3 = 0
		goto i
	}
	gy = m.G1
	Z = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Z == 0 {
		a0 = dg
		a1 = gy + 21106
		a2 = 2
		a3 = S
		goto i
	}
	gz = m.G1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aG == 0 {
		a0 = Z
		a1 = gz + 21106
		a2 = 3
		a3 = S
		goto i
	}
	gA = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gB = Fn3415(m, gA, 4)
	a = m.M
	if !(0 <= gB) {
		eN = Z
		eO = j
		a4 = Y
		eP = S
		eQ = aG
		goto aN
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		e = Y
		f = S
		c = Z
		h = aG
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		e = Y
		f = S
		c = Z
		h = aG
		goto g
	}
	dj = j
	dk = Y
	dl = S
	dm = Z
	dn = aG
	goto ae
be:
	gF = m.Env.PyObject_SetAttr(m, g, do, e)
	a = m.M
	dq = gF
	goto bf
bg:
	gG = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[264])))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	if dt == 0 {
		goto bs
	}
	gI = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, g, ds, f)
	a = m.M
	du = gI
bt:
	bI = 0
	if bI <= du {
		goto bu
	}
	o = bI
	p = 0
	q = e
	r = i
	s = 548
	t = f
	u = c
	v = h
	goto a
bs:
	gJ = m.Env.PyObject_SetAttr(m, g, ds, f)
	a = m.M
	du = gJ
	goto bt
bu:
	gK = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[265])))
	gL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dw == 0 {
		goto bv
	}
	gM = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, g, dv)
	a = m.M
	y = gM
bw:
	dx = 549
	if y != 0 {
		goto bx
	}
	o = bI
	p = 0
	q = e
	r = i
	s = dx
	t = f
	u = c
	v = h
	goto a
bv:
	gN = m.Env.PyObject_GetAttr(m, g, dv)
	a = m.M
	y = gN
	goto bw
bx:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dy + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, gP, b+128, int32(-2147483646), bJ)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto E
	}
	bK = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		dB = bK
		goto bz
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA
bz:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if aV == 0 {
		o = bJ
		p = 0
		q = e
		r = i
		s = dx
		t = f
		u = c
		v = h
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dD {
		goto al
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dE
	if dE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
al:
	gQ = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[267])))
	gR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dG == 0 {
		goto bA
	}
	gS = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, g, dF)
	a = m.M
	z = gS
bB:
	dH = 550
	if z != 0 {
		goto bC
	}
	o = bJ
	p = 0
	q = e
	r = i
	s = dH
	t = f
	u = c
	v = h
	goto a
bA:
	gT = m.Env.PyObject_GetAttr(m, g, dF)
	a = m.M
	z = gT
	goto bB
bC:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	bL = 0
	aW = m.Env.PyObject_VectorcallMethod(m, gV, b+128, int32(-2147483646), bL)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto F
	}
	bM = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		dL = bM
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto F
	}
	dL = dK
bE:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if aW == 0 {
		o = bL
		p = 0
		q = e
		r = i
		s = dH
		t = f
		u = c
		v = h
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = m.G37
	if dP == gW {
		goto bF
	}
	gX = m.G32
	if dP != gX {
		goto bG
	}
bF:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		l = c
		bN = dQ
		aY = dQ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
	dS = 0
	l = c
	bN = dS
	aY = dS
an:
	dV = 0
	n = dV
	w = dV
	A = bN
c:
	if aY != 0 {
		goto bH
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g0 = m.G37
	dW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gZ != g0 {
		goto bI
	}
	if dW <= A {
		goto j
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g1+A<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dX < 1073741824 {
		dZ = dX
		bQ = bO
		goto ao
	}
	bR = bO
ap:
	C = bR
	aa = A + 1
bJ:
	if w == 0 {
		goto G
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto G
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	g5 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[267])))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if eb == 0 {
		goto bK
	}
	g7 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, g, ea)
	a = m.M
	B = g7
bL:
	aZ = 0
	if B == aZ {
		goto aq
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ec + 1
bM:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	k = m.Env.PyObject_VectorcallMethod(m, hb, b+128, int32(-2147483645), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto H
	}
	bS = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		ef = bS
		goto bN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee
bN:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if k == 0 {
		goto aq
	}
	if n == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	hc = m.G5
	if k == hc {
		n = k
		w = C
		A = aa
		goto c
	}
	hd = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[269])))
	he = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if ek == 0 {
		goto bO
	}
	hf = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, k, ej)
	a = m.M
	T = hf
bP:
	el = 557
	if T == 0 {
		ez = el
		goto ar
	}
	em = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[259])))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[270])))
	hi = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bT, hi)
	a = m.M
	if aH == 0 {
		goto bQ
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < en {
		ab = aH
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = en + 1
	ab = aH
as:
	eq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
at:
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < es {
		goto au
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = et
	if et != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	if T == ab {
		n = k
		w = C
		A = aa
		goto c
	}
	hm = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[269])))
	hn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if ev == 0 {
		goto bR
	}
	ho = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, k, eu)
	a = m.M
	U = ho
bS:
	ew = 558
	if U == 0 {
		ez = ew
		goto ar
	}
	hq = m.Env.PyObject_SetAttr(m, g, C, U)
	a = m.M
	if hq == -1 {
		bU = ew
		bV = U
		bW = aZ
		goto J
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		n = k
		w = C
		A = aa
		goto c
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		n = k
		w = C
		A = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = k
	w = C
	A = aa
	goto c
bG:
	aX = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aX == 0 {
		o = bL
		p = 0
		q = e
		r = i
		s = 552
		t = f
		u = c
		v = h
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	if dT != 0 {
		l = aX
		bN = -1
		aY = dT
		goto an
	}
	dU = 0
	eC = aX
	eD = e
	eE = 552
	eF = dU
	eG = f
	eH = c
	eI = h
	eJ = dU
	goto ah
aq:
	ac = l
	ad = n
	ae = C
	af = e
	ag = 556
	ah = 0
	ai = f
	aj = c
	ak = h
	al = aZ
	goto h
J:
	ac = l
	ad = k
	ae = C
	af = e
	ag = bU
	ah = bV
	ai = f
	aj = c
	ak = h
	al = bW
	goto h
ar:
	bU = ez
	bV = 0
	bW = aZ
	goto J
bT:
	bU = el
	bV = 0
	bW = T
	goto J
j:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		an = d5
		ao = n
		ap = w
		aq = e
		ar = i
		as = f
		at = c
		au = h
		goto V
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	an = d7
	ao = n
	ap = w
	aq = e
	ar = i
	as = f
	at = c
	au = h
	goto V
bH:
	d0 = m.T0[aY].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if d0 != 0 {
		C = d0
		aa = A
		goto bJ
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto j
	}
	g2 = m.G27
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn3326(m, d1, g3)
	a = m.M
	if g4 != 0 {
		goto bU
	}
	d2 = 0
	ac = l
	ad = n
	ae = w
	af = e
	ag = 552
	ah = d2
	ai = f
	aj = c
	ak = h
	al = d2
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dZ + 1
	bR = bQ
	goto ap
bI:
	if dW <= A {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dY {
		bR = bP
		goto ap
	}
	dZ = dY
	bQ = bP
	goto ao
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bK:
	g8 = m.Env.PyObject_GetAttr(m, g, ea)
	a = m.M
	B = g8
	goto bL
bO:
	hg = m.Env.PyObject_GetAttr(m, k, ej)
	a = m.M
	T = hg
	goto bP
aw:
	goto bT
bQ:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bV
	}
	hj = m.G17
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, eo, hk)
	a = m.M
	if hl == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ep = Fn3307(m, bT)
	a = m.M
	if ep == 0 {
		goto aw
	}
	ab = ep
	goto as
bR:
	hp = m.Env.PyObject_GetAttr(m, k, eu)
	a = m.M
	U = hp
	goto bS
}
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, f0, b, f1, cd, ce, c2, f2, f3, D, bl, f4, f5, f6, bm, c3 int32
	var f, f7, c4, f8, c5, f9, bn, ga, gb, gc, c6, c7, gd, w, c8, ge int32
	var c9, gf, da, gg, gh, aa, x, db, dc, dd, de, gi, bo, gj, gk, E int32
	var df, gl, gm, g, dg, dh, di, dj, dk, dl, gn, gp, dm, dn, bp, do int32
	var gq, cf, bq, dp, gr, dq, cg, dr, ds, aD, gs, gt, gu, gv, ch, dt int32
	var du, dv, gw, gx, gy, br, dw, bs, dx, ci, dy, dz, dA, cj, dB, aE int32
	var aF, aG, dC, dD, l, dE, dF, gz, gA, bt, ab, dG, gB, ac, gC, aH int32
	var dH, gD, gE, aI, dI, dJ, dK, dL, dM, dN, s, t, e, dO, gF, gG int32
	var dP, ck, dQ, dR, dS, gH, gI, gJ, gK, gL, gM, gN, gO, aJ, gP, gQ int32
	var F, dT, gR, gS, d, dU, dV, dW, dX, dY, gT, gU, dZ, d0, bu, d1 int32
	var gV, cl, bv, d2, gW, cm, bw, d3, gX, d4, cn, d5, d6, aK, gY, gZ int32
	var g0, g1, co, d7, d8, d9, g2, g3, g4, bx, ea, by, eb, bz, ec, cp int32
	var ed, ee, ef, eg, cq, eh, aL, aM, aN, aO, ei, ej, i, ek, el, g5 int32
	var g6, aP, ad, cr, g7, em, G, g8, ae, g9, aQ, en, ha, hb, bA, eo int32
	var ep, eq, er, es, et, eu, j, k, h, c, ev, hc, hd, ew, cs, ex int32
	var ey, ez, he, hf, hg, hh, hi, hj, hk, hl, aR, H, hm, hn, n, eA int32
	var eB, ho, hp, q, eC, eD, hq, hr, r, y, eE, hs, ct, eF, ht, hu int32
	var eG, hv, cu, hw, eH, cv, hx, hy, cw, eI, hz, hA, hB, hC, eJ, eK int32
	var o, eL, eM, cx, hD, eN, eO, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bB, hP, bC, cy, eP, u, cz, cA, hQ, hR, eQ, eR, eS, hS int32
	var hT, hU, hV, bD, bE, bF, bG, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, bH, bI, bJ, bK, bL, bM, e4, e5, hW, hX, hY, hZ, h0, cB int32
	var cC, bN, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var I, h1, h2, v, fk, fl, h3, h4, z, cD, h5, h6, B, fm, fn, fo int32
	var bO, cE, h7, fp, h8, fq, fr, bP, h9, ia, ib, cF, cG, cH, fs, ft int32
	var bQ, fu, fv, fw, fx, fy, fz, cI, cJ, cK, fA, fB, ic, id, ie, ig int32
	var ih, cL, cM, J, cN, cO, cP, bR, bS, bT, bU, bV, p, A, K, L int32
	var N, O, P, Q, R, S, T, U, fC, fD, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, af, ag, ah, ai, aj, ak, al, am, an, ao, fE, fF int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, ap, aq, ar, as, at, au, av int32
	var aw, ax, fG, fH, a1, a2, a3, a4, a5, a6, a7, a8, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, fI, fJ, a9, ba, bb, bc, bd, be, bf, b4, b5, b6 int32
	var b7, b8, b9, ca, fK, fL, bg, cb, bh, bi, bj, V, fM, fN, fO, c0 int32
	var ay, az, aA, aB, aC, fP, fQ, W, X, Y, Z, fR, fS, fT, fU, fV int32
	var fW, C, cc, fX, fY, fZ, bk int32
	var ii int64
	var ij, ik float64
	_, _, _, _, _, _, _, _ = f6, gc, gv, gy, g1, g4, h0, ih
	c1 = 0
	f0 = m.G0
	b = f0 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	f1 = m.G1
	ii = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	if l3 == c1 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto a
	}
	if cd == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn + 39799
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 104795
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, bn+104387, b+96)
	a = m.M
a:
	fZ = m.G1
	Fn4675(m, fZ+39747, 193, fZ+1805)
	a = m.M
	bk = 0
c:
	m.G0 = b + 208
	return bk
D:
	if w != 0 {
		goto as
	}
	c8 = m.G1
	Fn4675(m, c8+39747, 195, c8+1805)
	a = m.M
	C = 0
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == 0 {
		bk = C
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fX {
		bk = C
		goto c
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY
	if fY != 0 {
		bk = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bk = C
	goto c
at:
	gd = m.Env.PyObject_GetAttr(m, f, c4)
	a = m.M
	w = gd
	goto D
au:
	if D == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c7
	if c7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
j:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[272])))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto at
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, f, c4)
	a = m.M
	w = f9
	goto D
B:
	if l2 != 1 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	f = bm
	goto j
C:
	f2 = m.G1
	f3 = Fn4803(m, l3, l1+l2<<2, b+160, b+156, l2, cd, f2+39799)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f3 < 0 {
		goto au
	}
	if l2 != 0 {
		f = D
		goto j
	}
	if D != 0 {
		f = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 39799
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 104795
	f4 = m.G13
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, bl+104387, b+128)
	a = m.M
	goto a
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto C
as:
	ge = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[273])))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if da == 0 {
		goto ax
	}
	gg = m.T0[da].(func(*base.Module, int32, int32) int32)(m, w, c9)
	a = m.M
	aa = gg
ay:
	if aa != 0 {
		goto az
	}
	x = 0
	A = w
	K = x
	L = x
	N = x
	O = 195
	P = x
	Q = x
	R = x
	S = x
	T = x
	U = x
b:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	cQ = K
	cR = L
	cS = N
	cT = R
	cU = U
	cV = O
	cW = P
	cX = S
	cY = Q
	cZ = T
aA:
	if cQ == 0 {
		aS = cR
		aT = cS
		aU = cT
		aV = cU
		aW = cV
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		goto k
	}
	af = cQ
	ag = cR
	ah = cS
	ai = cT
	aj = cU
	ak = cV
	al = cW
	am = cX
	an = cY
	ao = cZ
l:
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
k:
	if aS == 0 {
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		goto m
	}
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	au = aX
	av = aY
	aw = aZ
	ax = a0
n:
	fG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fG {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fH
	if fH != 0 {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
	a6 = av
	a7 = aw
	a8 = ax
m:
	if a1 == 0 {
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		goto o
	}
	bW = a1
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = a7
	b3 = a8
aB:
	fI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fI {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fJ
	if fJ != 0 {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	a9 = bX
	ba = bY
	bb = bZ
	bc = b0
	bd = b1
	be = b2
	bf = b3
o:
	if ba == 0 {
		bg = a9
		cb = bb
		bh = bc
		bi = bd
		bj = be
		V = bf
		goto p
	}
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
	b8 = bd
	b9 = be
	ca = bf
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fK {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fL
	if fL != 0 {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bg = b4
	cb = b6
	bh = b7
	bi = b8
	bj = b9
	V = ca
p:
	if V == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	fO = m.G1
	Fn4675(m, fO+39747, cb, fO+1805)
	a = m.M
	c0 = 0
	if bh == c0 {
		W = bg
		X = c0
		Y = bi
		Z = bj
		goto r
	}
	ay = bg
	az = c0
	aA = bh
	aB = bi
	aC = bj
s:
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
	Y = aB
	Z = aC
r:
	if Z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if Y == 0 {
		C = X
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		C = X
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		C = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = X
	goto d
ax:
	gh = m.Env.PyObject_GetAttr(m, w, c9)
	a = m.M
	aa = gh
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	gi = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != gi {
		goto aD
	}
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aE:
	gj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[274])))
	if E != 0 {
		goto aF
	}
	dk = f
aG:
	cN = dk
	cO = 196
H:
	cP = 0
	bR = cN
	bS = cP
	bT = cP
	bU = cP
	bV = cO
I:
	p = 0
	if bR == p {
		cQ = bS
		cR = bT
		cS = bU
		cT = p
		cU = p
		cV = bV
		cW = p
		cX = p
		cY = p
		cZ = p
		goto aA
	}
	A = bR
	K = bS
	L = bT
	N = bU
	O = bV
	P = p
	Q = p
	R = p
	S = p
	T = p
	U = p
	goto b
v:
	J = 0
	af = g
	ag = J
	ah = cL
	ai = J
	aj = J
	ak = cM
	al = J
	am = J
	an = J
	ao = J
	goto l
w:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	ic = Fn4685(m)
	a = m.M
	if ic != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	id = m.G1
	ie = m.G26
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+41674, b+32)
	a = m.M
aH:
	bR = cI
	bS = 0
	bT = ab
	bU = 0
	bV = 196
	goto I
x:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[277])))
	v = m.Env.PyObject_Format(m, I, h2)
	a = m.M
	if v != 0 {
		goto aI
	}
	fm = I
	fn = 0
	fo = 197
aJ:
	bO = 0
	af = fm
	ag = bO
	ah = fn
	ai = t
	aj = bO
	ak = fo
	al = e
	am = bO
	an = s
	ao = bO
	goto l
K:
	fj = m.G1
	Fn4675(m, fj+39747, fe, fj+1805)
	a = m.M
	ay = ff
	az = 0
	aA = fg
	aB = fh
	aC = fi
	goto s
aD:
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aK:
	gP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gQ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[274])))
	if F != 0 {
		goto aL
	}
	cN = f
	cO = 199
	goto H
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = m.G32
	if dl == gn {
		goto aN
	}
	gp = m.G37
	if dl != gp {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dm != 3 {
		aD = dm
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < do {
		cf = dn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = do + 1
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = gq
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		dq = cf
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dp + 1
	gr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = gr
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dr <= 1073741823 {
		dz = bq
		dA = dr
		cj = cg
		dB = bp
		goto M
	}
	aE = bq
	aF = cg
	aG = bp
N:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = aE
		t = aF
		e = aG
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD == 0 {
		dK = aE
		dL = g
		dM = aF
		dN = aG
		goto O
	}
	s = aE
	t = aF
	e = aG
e:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G24
	gG = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[276])))
	if dO != gF {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ck&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		I = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + 1
	I = e
	goto x
aF:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = df + 1
aT:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[275])))
	g = m.Env.PyObject_VectorcallMethod(m, gm, b+160, int32(-2147483647), E)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if g != 0 {
		goto aM
	}
	dk = 0
	goto aG
O:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	s = dK
	t = dM
	e = dN
	goto e
aU:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto R
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(gA)+112))
	ab = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab != 0 {
		goto aV
	}
	dG = 0
	cI = dG
	cJ = gz + 21106
	cK = dG
	goto w
S:
	cL = 0
	cM = 196
	goto v
aO:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aU
	}
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dA + 1
	aE = dz
	aF = cj
	aG = dB
	goto N
aW:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dw + 1
aX:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dx + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dy {
		aE = bs
		aF = ci
		aG = br
		goto N
	}
	dz = bs
	dA = dy
	cj = ci
	dB = br
	goto M
L:
	if aD < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gs = m.G1
	gt = m.G26
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, gs+104471, b)
	a = m.M
	goto S
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ds == 3 {
		goto aW
	}
	aD = ds
	goto L
aZ:
	ch = 0
	dt = 196
	if aD < ch {
		cL = ch
		cM = dt
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	du = m.G1
	if aD == 1 {
		goto a0
	}
	dv = 21106
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du + dv
	gw = m.G26
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, du+41674, b+16)
	a = m.M
	cL = ch
	cM = dt
	goto v
a0:
	dv = 104795
	goto a1
aV:
	gB = m.G1
	ac = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ac == 0 {
		cI = 0
		cJ = gB + 104795
		cK = 1
		goto w
	}
	gC = m.G1
	aH = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aH == 0 {
		cI = ac
		cJ = gC + 21106
		cK = 2
		goto w
	}
	dH = 0
	gD = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gE = Fn4827(m, gD, 3)
	a = m.M
	if !(dH <= gE) {
		aI = 0
		A = ac
		K = aI
		L = ab
		N = aH
		O = 196
		P = dH
		Q = aI
		R = aI
		S = aI
		T = aI
		U = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dK = ac
	dL = l
	dM = aH
	dN = ab
	goto O
f:
	if aJ != 0 {
		I = aJ
		goto x
	}
	fe = 197
	ff = t
	fg = e
	fh = 0
	fi = s
	goto K
aR:
	gM = m.G23
	if dO != gM {
		goto a2
	}
	ij = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gN = m.Env.PyFloat_FromDouble(m, base.F64_mul(ij, float64(360)))
	a = m.M
	aJ = gN
	goto f
aS:
	if ck&-8 != 8 {
		goto a3
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck&2 != 0 {
		goto a4
	}
	dS = dR
a5:
	gH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dS)*360)
	a = m.M
	aJ = gH
	goto f
a3:
	gI = m.G24
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gL = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	aJ = gL
	goto f
a4:
	dS = 0 - dR
	goto a5
a2:
	gO = m.Env.PyNumber_Multiply(m, e, dP)
	a = m.M
	aJ = gO
	goto f
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
a6:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[275])))
	d = m.Env.PyObject_VectorcallMethod(m, gS, b+160, int32(-2147483647), F)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if d == 0 {
		cN = 0
		cO = 199
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G32
	if dY == gT {
		goto a7
	}
	gU = m.G37
	if dY != gU {
		goto a8
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ != 4 {
		aK = dZ
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d1 {
		cl = d0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d1 + 1
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = gV
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		cm = cl
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = gW
ba:
	bw = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d3 {
		d4 = cm
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = gX
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d5 <= 1073741823 {
		ee = bv
		ef = d5
		eg = bw
		cq = cn
		eh = bu
		goto W
	}
	aL = bv
	aM = bw
	aN = cn
	aO = bu
X:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		j = aL
		k = aM
		h = aN
		c = aO
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej == 0 {
		eq = aL
		er = d
		es = aM
		et = aN
		eu = aO
		goto Y
	}
	j = aL
	k = aM
	h = aN
	c = aO
g:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G24
	hd = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[276])))
	if ev != hc {
		goto bc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs&1 == 0 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		H = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ex + 1
	H = c
Z:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[277])))
	n = m.Env.PyObject_Format(m, H, hn)
	a = m.M
	if n != 0 {
		goto be
	}
	e6 = H
	e7 = k
	e8 = 200
	e9 = c
	fa = h
	fb = j
	fc = 0
bf:
	fd = 0
	ap = e6
	aq = fd
	ar = e7
	as = fd
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = fc
	goto n
y:
	bN = 0
	e6 = d
	e7 = bN
	e8 = cB
	e9 = cC
	fa = bN
	fb = bN
	fc = bN
	goto bf
h:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	hW = Fn4685(m)
	a = m.M
	if hW != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	hX = m.G1
	hY = m.G26
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+41674, b+80)
	a = m.M
bg:
	bR = bJ
	bS = ad
	bT = 0
	bU = bL
	bV = 199
	goto I
Y:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	j = eq
	k = es
	h = et
	c = eu
	goto g
bh:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	ad = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad != 0 {
		goto bi
	}
	cr = 0
	bJ = cr
	bK = g5 + 21106
	bL = cr
	bM = cr
	goto h
ac:
	cB = 199
	cC = 0
	goto y
a8:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bh
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(cq))) = ef + 1
	aL = ee
	aM = eg
	aN = cq
	aO = eh
	goto X
bj:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bk:
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eb + 1
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ec {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741824 <= ed {
		aL = by
		aM = bz
		aN = cp
		aO = bx
		goto X
	}
	ee = by
	ef = ed
	eg = bz
	cq = cp
	eh = bx
	goto W
V:
	if aK < 5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	gY = m.G1
	gZ = m.G26
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+104471, b+48)
	a = m.M
	goto ac
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d6 == 4 {
		goto bj
	}
	aK = d6
	goto V
bn:
	co = 0
	d7 = 199
	if aK < co {
		cB = d7
		cC = co
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	d8 = m.G1
	if aK == 1 {
		goto bo
	}
	d9 = 21106
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8 + d9
	g2 = m.G26
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, d8+41674, b+64)
	a = m.M
	cB = d7
	cC = co
	goto y
bo:
	d9 = 104795
	goto bp
bi:
	g7 = m.G1
	em = 0
	G = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bJ = 0
		bK = g7 + 104795
		bL = em
		bM = 1
		goto h
	}
	g8 = m.G1
	ae = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ae == 0 {
		bJ = G
		bK = g8 + 21106
		bL = em
		bM = 2
		goto h
	}
	g9 = m.G1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aQ == 0 {
		bJ = G
		bK = g9 + 21106
		bL = ae
		bM = 3
		goto h
	}
	en = 0
	ha = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hb = Fn4827(m, ha, 4)
	a = m.M
	if !(en <= hb) {
		bA = 0
		A = G
		K = ad
		L = bA
		N = ae
		O = 199
		P = en
		Q = bA
		R = bA
		S = bA
		T = i
		U = aQ
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep != 0 {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	eq = G
	er = i
	es = ae
	et = aQ
	eu = ad
	goto Y
i:
	if aR != 0 {
		H = aR
		goto Z
	}
	fe = 200
	ff = k
	fg = c
	fh = h
	fi = j
	goto K
bc:
	hj = m.G23
	if ev != hj {
		goto bq
	}
	ik = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_mul(ik, float64(360)))
	a = m.M
	aR = hk
	goto i
bd:
	if cs&-8 != 8 {
		goto br
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs&2 != 0 {
		goto bs
	}
	ez = ey
bt:
	he = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ez)*360)
	a = m.M
	aR = he
	goto i
br:
	hf = m.G24
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	aR = hi
	goto i
bs:
	ez = 0 - ey
	goto bt
bq:
	hl = m.Env.PyNumber_Multiply(m, c, ew)
	a = m.M
	aR = hl
	goto i
be:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[278])))
	q = m.Env.PyObject_Format(m, j, hp)
	a = m.M
	if q == 0 {
		b4 = k
		b5 = n
		b6 = 200
		b7 = c
		b8 = h
		b9 = j
		ca = 0
		goto aC
	}
	eC = 0
	eD = 200
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[278])))
	r = m.Env.PyObject_Format(m, k, hr)
	a = m.M
	if r == 0 {
		ap = q
		aq = 0
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y == 0 {
		ap = q
		aq = r
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	hs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[279])))
	eF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eF {
		eG = ct
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eF + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[279])))
	eG = hu
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = eG
	hv = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[280])))
	hw = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hw)+64))
	if eH == 0 {
		goto bw
	}
	cv = 200
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+8445)
	a = m.M
	if hy == 0 {
		goto bx
	}
	bH = cv
	bI = 0
z:
	A = y
	K = 0
	L = q
	N = r
	O = bH
	P = c
	Q = j
	R = k
	S = h
	T = bI
	U = n
	goto b
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hD = m.G25
	if cx != hD {
		goto by
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN <= 1073741823 {
		goto bz
	}
	u = o
A:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	hQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	eS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = 25
	bE = 31
	bF = 2
	bG = 7
	eT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eU = Fn4666(m, b+160, 9, hS+hT+hU+hV+11, eR<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eR)>>(uint(bF)%32))&bG|(eQ<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eQ)>>(uint(bF)%32))&bG)|(eS<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eS)>>(uint(bF)%32))&bG)|(eT<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eT)>>(uint(bF)%32))&bG))
	a = m.M
	if eU != 0 {
		goto bA
	}
	eV = 0
	A = u
	K = eV
	L = q
	N = r
	O = 200
	P = c
	Q = j
	R = k
	S = h
	T = eV
	U = n
	goto b
bw:
	eJ = 0
	eK = m.Env.PyObject_Call(m, cu, y, eJ)
	a = m.M
	if eK != 0 {
		o = eK
		goto ae
	}
	bH = 200
	bI = eJ
	goto z
bx:
	cw = 0
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, cu, y, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		o = eI
		goto ae
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		bH = cv
		bI = cw
		goto z
	}
	hA = m.G1
	hB = m.G18
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+40250)
	a = m.M
	bH = cv
	bI = cw
	goto z
ag:
	if 1073741823 < cy {
		u = bC
		goto A
	}
	eP = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		u = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = bC
	goto A
by:
	hE = m.G24
	if cx != hE {
		goto bB
	}
	hF = m.G24
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bB = hH
ah:
	if bB != 0 {
		goto bC
	}
	af = o
	ag = q
	ah = r
	ai = k
	aj = n
	ak = 200
	al = c
	am = h
	an = j
	ao = 0
	goto l
bz:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	bC = o
	cy = eO
	goto ag
bB:
	hI = m.G23
	if cx == hI {
		hJ = m.G23
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bB = hL
		goto ah
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[281])))
	hO = m.Env.PyObject_Format(m, o, hN)
	a = m.M
	bB = hO
	goto ah
bC:
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = bB
	cy = hP
	goto ag
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ay = k
	az = eU
	aA = c
	aB = h
	aC = j
	goto s
bD:
	cE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h7
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fp
	h8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	fq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	fr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	bP = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = 25
	cG = 31
	cH = 2
	fs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ft = Fn4666(m, b+160, bP, h9+ia+ib+9, fr<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fr)>>(uint(cH)%32))&bP|(fq<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fq)>>(uint(cH)%32))&bP)|(fs<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fs)>>(uint(cH)%32))&bP))
	a = m.M
	if ft != 0 {
		goto bE
	}
	bQ = 0
	A = B
	K = z
	L = bQ
	N = v
	O = 197
	P = e
	Q = s
	R = t
	S = bQ
	T = bQ
	U = bQ
	goto b
aI:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[278])))
	z = m.Env.PyObject_Format(m, s, h4)
	a = m.M
	if z == 0 {
		cD = 0
		bW = v
		bX = t
		bY = cD
		bZ = 197
		b0 = e
		b1 = cD
		b2 = s
		b3 = cD
		goto aB
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[278])))
	B = m.Env.PyObject_Format(m, t, h6)
	a = m.M
	if B != 0 {
		goto bD
	}
	fm = z
	fn = v
	fo = 197
	goto aJ
bE:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto an
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto ap
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	ay = t
	az = ft
	aA = e
	aB = 0
	aC = s
	goto s
}
func Fn5880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dO, b, dP, aw, ax, a5, dQ, dR, C, ao, dS, dT, dU, ap, a6 int32
	var c, a7, dV, dW, a8, dX, dY, aq, dZ, d0, d1, a9, ba, d2, f, ay int32
	var d3, R, d4, d5, az, d6, d7, d8, u, d9, ea, eb, ec, ed, aA, bb int32
	var bc, ee, S, bd, be, bf, ef, aB, eg, T, bg, bh, eh, ei, ej, bi int32
	var v, ek, bj, el, bk, em, en, w, bl, bm, eo, ep, aC, aD, bn, bo int32
	var bp, bq, U, br, H, bs, o, bt, bu, bv, bw, eq, er, es, et, bx int32
	var aE, by, bz, bA, bB, eu, ev, bC, ew, ex, bD, ey, aF, ez, V, bE int32
	var bF, eA, eB, eC, bG, eD, g, eE, W, eF, eG, aG, eH, eI, eJ, bH int32
	var x, eK, eL, eM, eN, eO, aH, bI, bJ, eP, X, bK, bL, bM, eQ, aI int32
	var eR, Y, bN, bO, eS, eT, eU, bP, bQ, eV, eW, bR, eX, eY, eZ, h int32
	var e0, Z, e1, e2, aJ, e3, e4, e5, bS, y, e6, e7, e8, e9, fa, aK int32
	var bT, bU, fb, aa, bV, bW, bX, fc, aL, fd, ab, bY, bZ, fe, ff, fg int32
	var b0, b1, fh, fi, b2, fj, fk, fl, i, fm, ac, fn, fo, aM, fp, fq int32
	var fr, b3, z, fs, ft, fu, fv, fw, aN, b4, b5, fx, ad, b6, b7, b8 int32
	var fy, aO, fz, ae, b9, ca, fA, fB, fC, cb, cc, fD, fE, cd, fF, fG int32
	var fH, j, fI, af, fJ, fK, fL, aP, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var ce, cf, D, cg, ch, p, ci, fU, fV, cj, fW, fX, fY, I, fZ, f0 int32
	var aQ, aR, ck, cl, cm, cn, co, ag, J, cp, cq, cr, cs, ct, cu, cv int32
	var cw, e, f1, cx, f2, cy, f3, f4, k, aS, f5, cz, f6, cA, aT, f7 int32
	var f8, cB, f9, ga, gb, gc, cC, q, cD, cE, gd, ge, gf, gg, cF, cG int32
	var cH, cI, cJ, gh, gi, cK, gj, cL, gk, gl, aU, gm, cM, gn, gp, aV int32
	var ah, gq, gr, aW, aX, cN, cO, cP, cQ, cR, K, cS, ai, cT, cU, cV int32
	var cW, cX, cY, cZ, l, c0, gs, gt, c1, gu, gv, gw, E, c2, aj, c3 int32
	var c4, gx, gy, aY, aZ, c5, c6, c7, c8, c9, L, ak, da, db, dc, dd int32
	var de, df, dg, dh, r, di, gz, gA, dj, gB, gC, gD, N, ar, as, dk int32
	var dl, gE, gF, a0, a1, dm, dn, do, dp, dq, al, O, dr, ds, dt, du int32
	var dv, dw, dx, dy, s, t, dz, dA, at, am, au, dB, dC, F, P, Q int32
	var dD, dE, dF, A, B, G, dG, dH, dI, dJ, a2, a3, d, dK, n, av int32
	var dL, dM, dN, an int32
	var gG int64
	_, _ = dU, d1
	a4 = 0
	dO = m.G0
	b = dO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	dP = m.G1
	gG = *(*int64)(unsafe.Add(a, uint32(dP)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	if l3 == a4 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto d
	}
	if aw == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 68896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 104795
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aq+104387, b)
	a = m.M
d:
	dN = m.G1
	Fn5516(m, dN+68875, 3265, dN+2659)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
B:
	ay = 3272
	if f == 0 {
		d = ay
		goto a
	}
	d3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[287])))
	d4 = m.G5
	if R != d4 {
		goto aE
	}
	d5 = m.G5
	if f != d5 {
		goto f
	}
	S = 1
g:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if S != 0 {
		goto D
	}
	bf = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[288])))
	aB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[289])))
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aB, eg)
	a = m.M
	if T == 0 {
		goto aF
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		v = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
	v = T
E:
	ek = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[290])))
	el = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bk == 0 {
		goto aG
	}
	em = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, v, bj)
	a = m.M
	w = em
aH:
	if w != 0 {
		goto aI
	}
	at = 0
	am = v
	au = 3272
F:
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	if at == 0 {
		d = au
		goto a
	}
	F = at
	P = au
	Q = 0
h:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	dF = 0
	if Q == dF {
		d = P
		goto a
	}
	A = dF
	B = P
	G = Q
i:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if A == 0 {
		d = B
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		d = B
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		d = B
		goto a
	}
	a2 = A
	a3 = B
J:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = a3
a:
	dK = m.G1
	Fn5516(m, dK+68875, d, dK+2659)
	a = m.M
	n = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == 0 {
		an = n
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		an = n
		goto e
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		an = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	an = n
	goto e
aJ:
	d2 = m.Env.PyObject_GetItem(m, c, a8)
	a = m.M
	f = d2
	goto B
aK:
	if C == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G10
	dW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[286])))
	if a7 == dV {
		goto aL
	}
	dX = m.G38
	if a7 != dX {
		goto aJ
	}
aL:
	dY = Fn5674(m, c, a8)
	a = m.M
	f = dY
	goto B
z:
	if l2 != 1 {
		goto aD
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	c = ap
	goto r
A:
	dQ = m.G1
	dR = Fn5653(m, l3, l1+l2<<2, b+56, b+52, l2, aw, dQ+68896)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dR < 0 {
		goto aK
	}
	if l2 != 0 {
		c = C
		goto r
	}
	if C != 0 {
		c = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 68896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 104795
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ao+104387, b+32)
	a = m.M
	goto d
aC:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	goto A
b:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		d = t
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA == 0 {
		a2 = s
		a3 = t
		goto J
	}
	d = t
	goto a
aO:
	gE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gF = m.G22
	if gE == gF {
		goto aP
	}
	dq = b + 60
	al = r
	O = 0
	dr = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	ds = Fn5509(m, al, dq, dr)
	a = m.M
	if O == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dt {
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = du
	if du != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	if ds != 0 {
		n = ds
		goto c
	}
	d = 3273
	goto a
M:
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dk {
		d = as
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dl
	if dl != 0 {
		d = as
		goto a
	}
	a2 = ar
	a3 = as
	goto J
t:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = m.G10
	gA = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[291])))
	if di == gz {
		goto aR
	}
	gB = m.G38
	if di != gB {
		goto aS
	}
aR:
	gC = Fn5674(m, c, dj)
	a = m.M
	N = gC
aT:
	if N != 0 {
		goto aO
	}
	ar = r
	as = 3273
	goto M
N:
	if g != 0 {
		goto aU
	}
	d = 3274
	goto a
aV:
	eD = m.Env.PyObject_GetItem(m, c, bC)
	a = m.M
	g = eD
	goto N
D:
	bD = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[288])))
	aF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[292])))
	ez = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aF, ez)
	a = m.M
	if V == 0 {
		goto aW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		r = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
	r = V
	goto t
O:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if by != 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G10
	ev = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[286])))
	if bB == eu {
		goto aX
	}
	ew = m.G38
	if bB != ew {
		goto aV
	}
aX:
	ex = Fn5674(m, c, bC)
	a = m.M
	g = ex
	goto N
u:
	s = aE
	t = 3272
	goto b
aY:
	ee = m.Env.PyUnicode_Equal(m, f, R)
	a = m.M
	S = base.B2i32(ee != 0)
	goto g
f:
	u = m.Env.PyObject_RichCompare(m, f, R, int32(2))
	a = m.M
	if u == 0 {
		aE = f
		goto u
	}
	d9 = m.G12
	if u == d9 {
		goto Q
	}
	ea = m.G11
	if u == ea {
		goto Q
	}
	eb = m.G5
	if u != eb {
		goto aZ
	}
Q:
	ec = m.G12
	aA = base.B2i32(u == ec)
a0:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto R
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if 0 <= aA {
		S = aA
		goto g
	}
	aE = f
	goto u
aE:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d6 = m.G23
	if az == d6 {
		goto f
	}
	d7 = m.G24
	if az != d7 {
		goto a1
	}
	if f != R {
		goto f
	}
	S = 1
	goto g
a1:
	d8 = m.G25
	if az != d8 {
		goto f
	}
	if f != R {
		goto aY
	}
	S = 1
	goto g
aZ:
	ed = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aA = ed
	goto a0
aF:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto a2
	}
	eh = m.G17
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bh, ei)
	a = m.M
	if ej == 0 {
		d = ay
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bi = Fn5519(m, aB)
	a = m.M
	if bi == 0 {
		d = ay
		goto a
	}
	v = bi
	goto E
aG:
	en = m.Env.PyObject_GetAttr(m, v, bj)
	a = m.M
	w = en
	goto aH
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto S
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	eo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ep = m.G22
	if eo == ep {
		goto a3
	}
	U = w
	br = b + 60
	H = 0
	bs = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	o = Fn5509(m, U, br, bs)
	a = m.M
	if H == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto T
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if o != 0 {
		goto a5
	}
	d = 3272
	goto a
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn + 1
a6:
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
a7:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto U
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	U = aC
	br = b + 56
	H = aD
	bs = 2
	goto a4
a5:
	eq = m.G12
	if o == eq {
		goto V
	}
	er = m.G11
	if o == er {
		goto V
	}
	es = m.G5
	if o != es {
		goto a8
	}
V:
	et = m.G12
	by = base.B2i32(o == et)
	goto O
a8:
	bx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bx {
		by = bx
		goto O
	}
	aE = o
	goto u
aW:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto W
	}
	eA = m.G17
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bF, eB)
	a = m.M
	if eC != 0 {
		goto a9
	}
	d = 3273
	goto a
W:
	bG = Fn5519(m, aF)
	a = m.M
	if bG != 0 {
		r = bG
		goto t
	}
	d = 3273
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aU:
	eE = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[293])))
	eF = m.G5
	if W != eF {
		goto ba
	}
	eG = m.G5
	if g != eG {
		goto j
	}
	X = 1
k:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	if X == 0 {
		goto bb
	}
	bM = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[288])))
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[292])))
	eR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aI, eR)
	a = m.M
	if Y == 0 {
		goto bc
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		l = Y
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	l = Y
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G10
	gt = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[294])))
	if c0 == gs {
		goto bd
	}
	gu = m.G38
	if c0 != gu {
		goto be
	}
bd:
	gv = Fn5674(m, c, c1)
	a = m.M
	E = gv
bf:
	c2 = 3275
	if E != 0 {
		goto bg
	}
	at = 0
	am = l
	au = c2
	goto F
bh:
	eP = m.Env.PyUnicode_Equal(m, g, W)
	a = m.M
	X = base.B2i32(eP != 0)
	goto k
j:
	bH = 3274
	x = m.Env.PyObject_RichCompare(m, g, W, int32(2))
	a = m.M
	if x == 0 {
		s = g
		t = bH
		goto b
	}
	eK = m.G12
	if x == eK {
		goto Z
	}
	eL = m.G11
	if x == eL {
		goto Z
	}
	eM = m.G5
	if x != eM {
		goto bi
	}
Z:
	eN = m.G12
	aH = base.B2i32(x == eN)
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aa
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if aH < 0 {
		s = g
		t = bH
		goto b
	}
	X = aH
	goto k
ba:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = m.G23
	if aG == eH {
		goto j
	}
	eI = m.G24
	if aG != eI {
		goto bk
	}
	if g != W {
		goto j
	}
	X = 1
	goto k
bk:
	eJ = m.G25
	if aG != eJ {
		goto j
	}
	if g != W {
		goto bh
	}
	X = 1
	goto k
bi:
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aH = eO
	goto bj
bb:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G10
	eW = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[286])))
	if bQ == eV {
		goto bl
	}
	eX = m.G38
	if bQ != eX {
		goto bm
	}
bl:
	eY = Fn5674(m, c, bR)
	a = m.M
	h = eY
bn:
	if h != 0 {
		goto bo
	}
	d = 3276
	goto a
bc:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto ab
	}
	eS = m.G17
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, bO, eT)
	a = m.M
	if eU != 0 {
		goto bp
	}
	d = 3275
	goto a
ab:
	bP = Fn5519(m, aI)
	a = m.M
	if bP != 0 {
		l = bP
		goto Y
	}
	d = 3275
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bm:
	eZ = m.Env.PyObject_GetItem(m, c, bR)
	a = m.M
	h = eZ
	goto bn
bo:
	e0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[295])))
	e1 = m.G5
	if Z != e1 {
		goto bq
	}
	e2 = m.G5
	if h != e2 {
		goto l
	}
	aa = 1
m:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	if aa == 0 {
		goto br
	}
	bX = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[288])))
	aL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[292])))
	fd = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aL, fd)
	a = m.M
	if ab == 0 {
		goto bs
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		e = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY + 1
	e = ab
ad:
	f1 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[296])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cy == 0 {
		goto bt
	}
	f3 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	k = f3
bu:
	aS = 0
	if k != 0 {
		goto bv
	}
	A = aS
	B = 3278
	G = e
	goto i
bw:
	fb = m.Env.PyUnicode_Equal(m, h, Z)
	a = m.M
	aa = base.B2i32(fb != 0)
	goto m
l:
	bS = 3276
	y = m.Env.PyObject_RichCompare(m, h, Z, int32(2))
	a = m.M
	if y == 0 {
		s = h
		t = bS
		goto b
	}
	e6 = m.G12
	if y == e6 {
		goto ae
	}
	e7 = m.G11
	if y == e7 {
		goto ae
	}
	e8 = m.G5
	if y != e8 {
		goto bx
	}
ae:
	e9 = m.G12
	aK = base.B2i32(y == e9)
by:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto af
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if aK < 0 {
		s = h
		t = bS
		goto b
	}
	aa = aK
	goto m
bq:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e3 = m.G23
	if aJ == e3 {
		goto l
	}
	e4 = m.G24
	if aJ != e4 {
		goto bz
	}
	if h != Z {
		goto l
	}
	aa = 1
	goto m
bz:
	e5 = m.G25
	if aJ != e5 {
		goto l
	}
	if h != Z {
		goto bw
	}
	aa = 1
	goto m
bx:
	fa = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aK = fa
	goto by
br:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G10
	fi = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[286])))
	if b1 == fh {
		goto bA
	}
	fj = m.G38
	if b1 != fj {
		goto bB
	}
bA:
	fk = Fn5674(m, c, b2)
	a = m.M
	i = fk
bC:
	if i != 0 {
		goto bD
	}
	d = 3279
	goto a
bs:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto ag
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bZ, ff)
	a = m.M
	if fg != 0 {
		goto bE
	}
	d = 3278
	goto a
ag:
	b0 = Fn5519(m, aL)
	a = m.M
	if b0 != 0 {
		e = b0
		goto ad
	}
	d = 3278
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bB:
	fl = m.Env.PyObject_GetItem(m, c, b2)
	a = m.M
	i = fl
	goto bC
bD:
	fm = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[297])))
	fn = m.G5
	if ac != fn {
		goto bF
	}
	fo = m.G5
	if i != fo {
		goto n
	}
	ad = 1
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto ah
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	if ad == 0 {
		goto bG
	}
	b8 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[288])))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[292])))
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aO, fz)
	a = m.M
	if ae == 0 {
		goto bH
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		p = ae
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + 1
	p = ae
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = m.G10
	fV = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[298])))
	if ci == fU {
		goto bI
	}
	fW = m.G38
	if ci != fW {
		goto bJ
	}
bI:
	fX = Fn5674(m, c, cj)
	a = m.M
	I = fX
bK:
	if I != 0 {
		goto bL
	}
	ar = p
	as = 3280
	goto M
bM:
	fx = m.Env.PyUnicode_Equal(m, i, ac)
	a = m.M
	ad = base.B2i32(fx != 0)
	goto o
n:
	b3 = 3279
	z = m.Env.PyObject_RichCompare(m, i, ac, int32(2))
	a = m.M
	if z == 0 {
		s = i
		t = b3
		goto b
	}
	fs = m.G12
	if z == fs {
		goto aj
	}
	ft = m.G11
	if z == ft {
		goto aj
	}
	fu = m.G5
	if z != fu {
		goto bN
	}
aj:
	fv = m.G12
	aN = base.B2i32(z == fv)
bO:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto ak
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	if aN < 0 {
		s = i
		t = b3
		goto b
	}
	ad = aN
	goto o
bF:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G23
	if aM == fp {
		goto n
	}
	fq = m.G24
	if aM != fq {
		goto bP
	}
	if i != ac {
		goto n
	}
	ad = 1
	goto o
bP:
	fr = m.G25
	if aM != fr {
		goto n
	}
	if i != ac {
		goto bM
	}
	ad = 1
	goto o
bN:
	fw = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	aN = fw
	goto bO
bG:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G10
	fE = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[286])))
	if cc == fD {
		goto bQ
	}
	fF = m.G38
	if cc != fF {
		goto bR
	}
bQ:
	fG = Fn5674(m, c, cd)
	a = m.M
	j = fG
bS:
	if j != 0 {
		goto bT
	}
	d = 3281
	goto a
bH:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto al
	}
	fA = m.G17
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ca, fB)
	a = m.M
	if fC != 0 {
		goto bU
	}
	d = 3280
	goto a
al:
	cb = Fn5519(m, aO)
	a = m.M
	if cb != 0 {
		p = cb
		goto ai
	}
	d = 3280
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bR:
	fH = m.Env.PyObject_GetItem(m, c, cd)
	a = m.M
	j = fH
	goto bS
bT:
	fI = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[299])))
	fJ = m.G5
	if af != fJ {
		goto bV
	}
	fK = m.G5
	fL = m.G12
	if j != fK {
		goto p
	}
	D = fL
q:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		n = D
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = D
	goto c
p:
	cf = m.Env.PyObject_RichCompare(m, j, af, int32(2))
	a = m.M
	if cf != 0 {
		D = cf
		goto q
	}
	s = j
	t = 3281
	goto b
bV:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fM = m.G23
	if aP == fM {
		goto p
	}
	fN = m.G24
	if aP != fN {
		goto bW
	}
	fO = m.G12
	if j == af {
		D = fO
		goto q
	}
	goto p
bW:
	fP = m.G25
	if aP != fP {
		goto p
	}
	fQ = m.G12
	if j == af {
		D = fQ
		goto q
	}
	fR = m.G11
	fS = m.G12
	fT = m.Env.PyUnicode_Equal(m, j, af)
	a = m.M
	if fT != 0 {
		goto bX
	}
	ce = fR
bY:
	D = ce
	goto q
bX:
	ce = fS
	goto bY
bJ:
	fY = m.Env.PyObject_GetItem(m, c, cj)
	a = m.M
	I = fY
	goto bK
bL:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f0 = m.G22
	if fZ == f0 {
		goto bZ
	}
	co = b + 60
	ag = p
	J = 0
	cp = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	cq = Fn5509(m, ag, co, cp)
	a = m.M
	if J == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		goto an
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	if cq != 0 {
		n = cq
		goto c
	}
	d = 3280
	goto a
bZ:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ck {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ck + 1
b1:
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cl {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cl + 1
b2:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto ao
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	co = b + 56
	ag = aQ
	J = aR
	cp = 2
	goto b0
bt:
	f4 = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	k = f4
	goto bu
bv:
	f5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[300])))
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f6)+64))
	if cA == 0 {
		goto b3
	}
	aT = 3278
	f7 = m.G1
	f8 = m.Env.Py_EnterRecursiveCall(m, f7+8445)
	a = m.M
	if f8 != 0 {
		F = k
		P = aT
		Q = e
		goto h
	}
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, k, cz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cB != 0 {
		q = cB
		goto ap
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		F = k
		P = aT
		Q = e
		goto h
	}
	ga = m.G1
	gb = m.G18
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+40250)
	a = m.M
	F = k
	P = aT
	Q = e
	goto h
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		goto aq
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	gd = m.G12
	if q == gd {
		goto ar
	}
	ge = m.G11
	if q == ge {
		goto ar
	}
	gf = m.G5
	if q != gf {
		goto b4
	}
ar:
	gg = m.G12
	cG = base.B2i32(q == gg)
b5:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto as
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G38
	gi = m.G10
	cK = base.B2i32(cJ == gi) | base.B2i32(cJ == gh)
	if cG == 0 {
		goto b6
	}
	gj = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[301])))
	if cK == 0 {
		goto b7
	}
	gk = Fn5674(m, c, cL)
	a = m.M
	aU = gk
b8:
	if aU != 0 {
		ah = aU
		goto at
	}
	A = aS
	B = 3278
	G = e
	goto i
b3:
	cC = m.Env.PyObject_Call(m, k, cz, int32(0))
	a = m.M
	if cC != 0 {
		q = cC
		goto ap
	}
	F = k
	P = 3278
	Q = e
	goto h
b4:
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cF {
		cG = cF
		goto b5
	}
	A = q
	B = 3278
	G = e
	goto i
at:
	gq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = m.G22
	if gq == gr {
		goto b9
	}
	cR = b + 60
	K = 0
	cS = -2147483647
	ai = e
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	cT = Fn5509(m, ai, cR, cS)
	a = m.M
	if K == 0 {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cU {
		goto x
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cV
	if cV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto au
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	if cT != 0 {
		n = cT
		goto c
	}
	d = 3278
	goto a
b6:
	gm = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[302])))
	if cK == 0 {
		goto cb
	}
	gn = Fn5674(m, c, cM)
	a = m.M
	aV = gn
cc:
	if aV != 0 {
		ah = aV
		goto at
	}
	A = aS
	B = 3278
	G = e
	goto i
b7:
	gl = m.Env.PyObject_GetItem(m, c, cL)
	a = m.M
	aU = gl
	goto b8
cb:
	gp = m.Env.PyObject_GetItem(m, c, cM)
	a = m.M
	aV = gp
	goto cc
b9:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cN + 1
cd:
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cO + 1
ce:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto aw
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	cR = b + 56
	K = aX
	cS = 2
	ai = aW
	goto ca
be:
	gw = m.Env.PyObject_GetItem(m, c, c1)
	a = m.M
	E = gw
	goto bf
bg:
	aj = Fn5647(m, E, -1, 1)
	a = m.M
	if aj == 0 {
		at = E
		am = l
		au = c2
		goto F
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c3 {
		goto ax
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c4
	if c4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G22
	if gx == gy {
		goto cf
	}
	c9 = b + 60
	L = 0
	ak = l
	da = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	db = Fn5509(m, ak, c9, da)
	a = m.M
	if L == 0 {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto y
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < de {
		goto ay
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ay:
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto az
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	if db != 0 {
		n = db
		goto c
	}
	d = 3275
	goto a
cf:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c5 + 1
ch:
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c6 + 1
ci:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto aA
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	c9 = b + 56
	L = aZ
	ak = aY
	da = 2
	goto cg
aS:
	gD = m.Env.PyObject_GetItem(m, c, dj)
	a = m.M
	N = gD
	goto aT
aP:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dm {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + 1
cj:
	dn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dn {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dn + 1
ck:
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	dq = b + 56
	al = a0
	O = a1
	dr = 2
	goto aQ
}
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, ep, b, bH, ap, bI, aL, bJ, aM, bK, aN, bL, eq, er, aO, bM int32
	var aP, bN, aQ, bO, aq, es, et, eu, ev, ew, bP, bQ, aR, aS, ex, aT int32
	var aU, V, W, ey, ez, eA, eB, bR, v, bS, eC, aV, eD, eE, aW, aX int32
	var bT, bU, bV, bW, aa, X, bX, bY, f, bZ, b0, b1, b2, b3, b4, eF int32
	var eG, b5, eH, eI, eJ, k, b6, eK, ab, eL, eM, aY, eN, eO, eP, w int32
	var eQ, eR, eS, eT, eU, aZ, b7, b8, b9, ca, a0, eV, ac, cb, cc, cd int32
	var eW, eX, ce, eY, eZ, e0, a1, ar, cf, d, cg, e1, e2, ch, e3, e4 int32
	var e5, c, ad, a2, e6, ae, e7, e8, a3, e9, fa, fb, fc, ci, x, fd int32
	var fe, ff, fg, fh, a4, cj, ck, cl, cm, fi, af, fj, fk, a5, fl, fm int32
	var fn, cn, y, fo, fp, fq, fr, fs, a6, co, cp, cq, ft, ag, cr, cs int32
	var a7, fu, fv, s, a8, fw, ct, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, as, z, cu, fI, fJ, fK, cv, cw, Y, cx, cy, fL, fM, a9 int32
	var ba, cz, cA, cB, cC, Z, cD, K, cE, cF, fN, L, cG, ah, cH, cI int32
	var cJ, cK, cL, cM, bb, cN, cO, ai, cP, cQ, cR, cS, cT, bc, bd, cU int32
	var cV, cW, fO, cX, fP, cY, fQ, fR, g, fS, cZ, fT, fU, fV, c0, fW int32
	var c1, fX, fY, c2, fZ, c3, c4, c5, c6, N, c7, f0, f1, be, bf, c8 int32
	var c9, f2, at, au, av, bg, bh, e, da, db, dc, dd, de, i, j, f3 int32
	var f4, bi, df, f5, bj, bk, dg, f6, dh, f7, bl, f8, bm, di, f9, bn int32
	var ga, gb, bo, dj, dk, bp, dl, bq, dm, dn, gc, gd, ge, aw, do, dp int32
	var dq, dr, ds, dt, du, gf, gg, gh, h, gi, gj, aj, ak, dv, al, dw int32
	var dx, dy, ax, gk, gl, gm, gn, gp, dz, dA, dB, gq, A, dC, dD, dE int32
	var gr, br, O, am, dF, gs, dG, dH, gt, gu, gv, gw, gx, bs, bt, bu int32
	var dI, dJ, t, u, dK, dL, dM, dN, gy, gz, gA, l, n, o, p, q int32
	var r, dO, dP, bv, bw, dQ, dR, dS, P, G, H, I, dT, dU, dV, dW int32
	var dX, dY, ay, bx, by, bz, bA, bB, bC, bD, dZ, d0, d1, bE, B, C int32
	var D, E, F, d2, gB, az, aA, bF, aB, aC, aD, d3, Q, R, S, T int32
	var U, d4, d5, d6, d7, d8, d9, ea, eb, J, aE, ec, ed, aF, ee, ef int32
	var aG, eg, eh, an, aH, gC, gD, gE, aI, ei, ej, aJ, ek, el, aK, em int32
	var en, eo, ao int32
	var gF, gG int64
	_, _, _, _, _, _ = eu, fV, gq, gv, gA, gE
	bG = 0
	ep = m.G0
	b = ep - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bH = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gG
	if l3 == bG {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto N
	}
	bI = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 21106
	es = m.G13
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, aq+104387, b+64)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aJ == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aK == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	eo = m.G1
	Fn5905(m, eo+89742, 142, eo+1278)
	a = m.M
	ao = 0
i:
	m.G0 = b + 176
	return ao
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aI == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 21106
	gC = m.G13
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aH+104387, b+96)
	a = m.M
	goto g
ax:
	an = W + 2
	goto e
ay:
	an = W + 3
	goto e
az:
	an = l2 + aS
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bS + 1
aA:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eE = m.G22
	if eD == eE {
		goto aB
	}
	aa = v
	X = 0
	bX = b + 132
	bY = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	f = Fn5898(m, aa, bX, bY)
	a = m.M
	if X == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	if f != 0 {
		goto aD
	}
	b3 = m.G1
	Fn5905(m, b3+89742, 143, b3+1278)
	a = m.M
	J = 0
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		ao = J
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eg {
		ao = J
		goto i
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eh
	if eh != 0 {
		ao = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ao = J
	goto i
R:
	bP = 3
	bQ = l2 & bP
	if bQ == bP {
		aU = l2
		goto aE
	}
	aR = b + 144 + l2<<2
	aS = 0
aF:
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ex == 0 {
		goto az
	}
	aT = aS + 1
	if bQ^aT != 3 {
		aR = aR + 4
		aS = aT
		goto aF
	}
	aU = l2 + aT
aE:
	if uint32(l2) < 3 {
		goto j
	}
	V = b + 144 + aU<<2
	W = aU
aG:
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if ey == 0 {
		an = W
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ez != 0 {
		goto aH
	}
	an = W + 1
	goto e
au:
	ev = m.G1
	ew = Fn5962(m, l3, bI, b+128, b+144, l2, ap, ev+91764)
	a = m.M
	if ew < 0 {
		goto g
	}
	goto R
N:
	if l2 != 3 {
		goto aw
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bN {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bO + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	goto j
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bL {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bL + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	eq = m.G1
	er = Fn5962(m, l3, bI, b+128, b+144, l2, ap, eq+91764)
	a = m.M
	if er < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto R
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	goto O
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bJ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bJ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	goto P
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if eA == 0 {
		goto ax
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if eB == 0 {
		goto ay
	}
	bR = W + 4
	if bR != 3 {
		V = V + 16
		W = bR
		goto aG
	}
	goto j
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bT + 1
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	aa = aW
	X = aX
	bX = b + 128
	bY = 2
	goto aC
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G10
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[305])))
	if b4 == eF {
		goto aQ
	}
	eH = m.G38
	if b4 != eH {
		goto aR
	}
aQ:
	eI = Fn5972(m, f, b5)
	a = m.M
	k = eI
aS:
	b6 = 148
	if k != 0 {
		goto aT
	}
	d0 = 0
	d1 = b6
aU:
	bE = 0
	B = d0
	C = bE
	D = bE
	E = d1
	F = bE
c:
	d2 = m.G1
	Fn5905(m, d2+89742, E, d2+1278)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	az = B
	aA = C
	bF = gB
	aB = D
	aC = 0
	aD = F
aV:
	if 1073741823 < bF {
		Q = az
		R = aA
		S = aB
		T = aC
		U = aD
		goto y
	}
	d3 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		Q = az
		R = aA
		S = aB
		T = aC
		U = aD
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = az
	R = aA
	S = aB
	T = aC
	U = aD
y:
	if Q == 0 {
		goto z
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto z
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if R == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto A
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	if S == 0 {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	if U == 0 {
		J = T
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ea {
		J = T
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eb
	if eb != 0 {
		J = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	J = T
	goto k
aR:
	eJ = m.Env.PyObject_GetItem(m, f, b5)
	a = m.M
	k = eJ
	goto aS
aT:
	eK = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[306])))
	eL = m.G5
	if ab != eL {
		goto aW
	}
	eM = m.G5
	if k != eM {
		goto l
	}
	ac = 1
m:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if ac == 0 {
		goto aX
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eW = m.G10
	eX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[307])))
	if cd == eW {
		goto aY
	}
	eY = m.G38
	if cd != eY {
		goto aZ
	}
aY:
	eZ = Fn5972(m, f, ce)
	a = m.M
	a1 = eZ
a0:
	ar = 0
	if a1 != 0 {
		d = a1
		goto C
	}
	B = ar
	C = ar
	D = ar
	E = b6
	F = ar
	goto c
D:
	dZ = 0
	B = d
	C = dZ
	D = dZ
	E = bD
	F = c
	goto c
E:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	B = bx
	C = by
	D = bz
	E = bB
	F = bC
	goto c
f:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto U
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if G == 0 {
		goto F
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dV {
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if H == 0 {
		bD = I
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		bD = I
		goto D
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dY
	ay = 0
	if dY != 0 {
		B = d
		C = ay
		D = ay
		E = I
		F = c
		goto c
	}
	bx = d
	by = ay
	bz = ay
	bA = H
	bB = I
	bC = c
	goto E
V:
	dS = 0
	P = dQ
	G = dS
	H = dS
	I = dR
	goto f
G:
	B = d
	C = bv
	D = 0
	E = bw
	F = c
	goto c
a:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if dO <= 1073741823 {
		goto a1
	}
	B = p
	C = l
	D = n
	E = q
	F = r
	goto c
a2:
	eV = m.Env.PyUnicode_Equal(m, k, ab)
	a = m.M
	ac = base.B2i32(eV != 0)
	goto m
l:
	w = m.Env.PyObject_RichCompare(m, k, ab, int32(2))
	a = m.M
	if w != 0 {
		goto a3
	}
	ca = 0
a4:
	a0 = 0
	l = a0
	n = a0
	o = k
	p = ca
	q = 148
	r = a0
	goto a
aW:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eN = m.G23
	if aY == eN {
		goto l
	}
	eO = m.G24
	if aY != eO {
		goto a5
	}
	if k != ab {
		goto l
	}
	ac = 1
	goto m
a5:
	eP = m.G25
	if aY != eP {
		goto l
	}
	if k != ab {
		goto a2
	}
	ac = 1
	goto m
a3:
	eQ = m.G12
	if w == eQ {
		goto W
	}
	eR = m.G11
	if w == eR {
		goto W
	}
	eS = m.G5
	if w != eS {
		goto a6
	}
W:
	eT = m.G12
	aZ = base.B2i32(w == eT)
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	b9 = 0
	if b9 <= aZ {
		ac = aZ
		goto m
	}
	ca = b9
	goto a4
a6:
	eU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aZ = eU
	goto a7
C:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e1 = m.G10
	e2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[305])))
	if cg == e1 {
		goto a8
	}
	e3 = m.G38
	if cg != e3 {
		goto a9
	}
a8:
	e4 = Fn5972(m, d, ch)
	a = m.M
	c = e4
ba:
	if c != 0 {
		goto bb
	}
	d0 = d
	d1 = 149
	goto aU
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		d = f
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
	d = f
	goto C
aZ:
	e0 = m.Env.PyObject_GetItem(m, f, ce)
	a = m.M
	a1 = e0
	goto a0
a9:
	e5 = m.Env.PyObject_GetItem(m, d, ch)
	a = m.M
	c = e5
	goto ba
bb:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	a2 = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if ad == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 2
	if 1073741821 < ad {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	e6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[308])))
	e7 = m.G5
	if ae != e7 {
		goto bc
	}
	e8 = m.G5
	if c != e8 {
		goto o
	}
H:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto I
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	fO = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[309])))
	fP = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cY == cW {
		goto bd
	}
	fQ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, aV, cX)
	a = m.M
	g = fQ
be:
	if g != 0 {
		goto bf
	}
	bv = 0
	bw = 153
	goto G
J:
	l = bc
	n = 0
	o = c
	p = d
	q = bd
	r = c
	goto a
Y:
	bc = 0
	bd = cT
	goto J
Z:
	if cm == 0 {
		goto H
	}
	fi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[310])))
	fj = m.G5
	if af != fj {
		goto bg
	}
	fk = m.G5
	if c != fk {
		goto p
	}
	ag = 0
q:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if ag == 0 {
		goto I
	}
	a7 = 150
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[311])))
	s = Fn5894(m, fv)
	a = m.M
	if s == 0 {
		bD = a7
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G25
	if a8 != fw {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		z = c
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct + 1
	z = c
ab:
	cu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	fK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = fK + 36
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Y = Fn5973(m, b+128, 3, cv, cw<<25>>31+int32(uint32(cw)>>2)&7)
	a = m.M
	if Y != 0 {
		goto bi
	}
	P = s
	G = z
	H = 0
	I = 151
	goto f
o:
	ci = 149
	x = m.Env.PyObject_RichCompare(m, c, ae, int32(3))
	a = m.M
	if x == 0 {
		cT = ci
		goto Y
	}
	fd = m.G12
	if x == fd {
		goto ac
	}
	fe = m.G11
	if x == fe {
		goto ac
	}
	ff = m.G5
	if x != ff {
		goto bj
	}
ac:
	fg = m.G12
	a4 = base.B2i32(x == fg)
bk:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	cl = 0
	if a4 < cl {
		bc = cl
		bd = ci
		goto J
	}
	cm = a4
	goto Z
bc:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G23
	if a3 == e9 {
		goto o
	}
	fa = m.G24
	if a3 != fa {
		goto bl
	}
	if c == ae {
		goto H
	}
	goto o
bl:
	fb = m.G25
	if a3 != fb {
		goto o
	}
	if c == ae {
		goto H
	}
	fc = m.Env.PyUnicode_Equal(m, c, ae)
	a = m.M
	cm = base.B2i32(fc == 0)
	goto Z
bj:
	fh = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	a4 = fh
	goto bk
bm:
	ft = m.Env.PyUnicode_Equal(m, c, af)
	a = m.M
	ag = base.B2i32(ft == 0)
	goto q
p:
	cn = 149
	y = m.Env.PyObject_RichCompare(m, c, af, int32(3))
	a = m.M
	if y == 0 {
		cT = cn
		goto Y
	}
	fo = m.G12
	if y == fo {
		goto ae
	}
	fp = m.G11
	if y == fp {
		goto ae
	}
	fq = m.G5
	if y != fq {
		goto bn
	}
ae:
	fr = m.G12
	a6 = base.B2i32(y == fr)
bo:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto af
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cq = 0
	if a6 < cq {
		bc = cq
		bd = cn
		goto J
	}
	ag = a6
	goto q
bg:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G23
	if a5 == fl {
		goto p
	}
	fm = m.G24
	if a5 != fm {
		goto bp
	}
	if c != af {
		goto p
	}
	ag = 0
	goto q
bp:
	fn = m.G25
	if a5 != fn {
		goto p
	}
	if c != af {
		goto bm
	}
	ag = 0
	goto q
bn:
	fs = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	a6 = fs
	goto bo
bh:
	fx = m.G24
	if a8 != fx {
		goto bq
	}
	fy = m.G24
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
	fA = m.T0[fz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = fA
ag:
	if as != 0 {
		z = as
		goto ab
	}
	dQ = s
	dR = 151
	goto V
bq:
	fB = m.G23
	if a8 == fB {
		fC = m.G23
		fD = *(*int32)(unsafe.Add(a, uint32(fC)+44))
		fE = m.T0[fD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		as = fE
		goto ag
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[314])))
	fH = m.Env.PyObject_Format(m, c, fG)
	a = m.M
	as = fH
	goto ag
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	fL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fM = m.G22
	if fL == fM {
		goto br
	}
	Z = s
	cD = b + 164
	K = 0
	cE = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	cF = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	L = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[316])))
	if L == 0 {
		goto bt
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
bu:
	ah = m.Env.PyObject_Vectorcall(m, Z, cD, cE, L)
	a = m.M
	Fn5883(m, K)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto ak
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	if cM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bb = 0
	if ah == bb {
		bv = bb
		bw = a7
		goto G
	}
	Fn5974(m, ah, 0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		bv = bb
		bw = a7
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	ai = 0
	cP = 150
	if cO == ai {
		bx = d
		by = ai
		bz = ai
		bA = ah
		bB = cP
		bC = c
		goto E
	}
	B = d
	C = ai
	D = ai
	E = cP
	F = c
	goto c
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
bw:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	Z = a9
	cD = b + 160
	K = ba
	cE = 2
	goto bs
bt:
	cQ = 0
	if K == cQ {
		goto K
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	P = Z
	G = cQ
	H = Y
	I = 150
	goto f
bd:
	fR = m.Env.PyObject_GetAttr(m, aV, cX)
	a = m.M
	g = fR
	goto be
bf:
	fS = m.G5
	if g == fS {
		cZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 14935
		fT = m.G4
		fU = *(*int32)(unsafe.Add(a, uint32(fT)))
		fV = m.Env.PyErr_Format(m, fU, cZ+104551, b)
		a = m.M
		c0 = 0
		fW = m.G5
		P = fW
		G = c0
		H = c0
		I = 153
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fX = m.G10
	fY = m.G1
	if c1 == fX {
		goto bx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[317])))
	fZ = m.G38
	if c1 != fZ {
		goto by
	}
bx:
	c3 = m.Env.PyDict_Size(m, g)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c4 <= 1073741823 {
		goto bz
	}
	av = g
	bg = 1
	bh = c3
am:
	if av != 0 {
		e = av
		da = bg
		db = bh
		goto an
	}
	dQ = g
	dR = 153
	goto V
an:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	de = 0
	i = de
	j = de
bA:
	if da == 0 {
		goto bB
	}
	f3 = m.Env.PyDict_Size(m, e)
	a = m.M
	if db != f3 {
		goto bC
	}
	f4 = m.Env.PyDict_Next(m, e, b+172, b+128, b+160)
	a = m.M
	if f4 == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	df = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < df {
		bj = bi
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = df + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = f5
bD:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dg {
		t = bk
		u = bj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dg + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	t = f6
	u = bj
d:
	if j == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	gy = m.Env.PyObject_SetItem(m, d, u, t)
	a = m.M
	if 0 <= gy {
		i = t
		j = u
		goto bA
	}
	l = u
	n = t
	o = e
	p = d
	q = 154
	r = c
	goto a
ap:
	e = N
	da = 0
	db = 0
	goto an
by:
	if c2 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	c6 = 0
	N = m.Env.PyObject_VectorcallMethod(m, c2, b+128, int32(-2147483647), c6)
	a = m.M
	if N != 0 {
		goto bF
	}
	P = g
	G = c6
	H = 0
	I = 153
	goto f
bz:
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + c5
	av = g
	bg = c5
	bh = c3
	goto am
r:
	av = at
	bg = au
	bh = 0
	goto am
bE:
	f2 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	at = f2
	au = 0
	goto r
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f0 = m.G32
	if c7 == f0 {
		goto ap
	}
	f1 = m.G37
	if c7 == f1 {
		goto ap
	}
	be = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bf = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		at = be
		au = bf
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		at = be
		au = bf
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	at = be
	au = bf
	goto r
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gz = m.G1
	gA = m.Env.PyErr_Format(m, dz, gz+104471, b+48)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = ax
	r = c
	goto a
s:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+87)))
	if gj&4 == 0 {
		goto bH
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aj != 2 {
		goto bI
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dv + 1
bJ:
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dw + 1
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		t = al
		u = ak
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy != 0 {
		t = al
		u = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = al
	u = ak
	goto d
bC:
	gf = m.G1
	gg = m.G6
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	m.Env.PyErr_SetString(m, gh, gf+38454)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
b:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if dt <= 1073741823 {
		goto bL
	}
	Q = d
	R = j
	S = i
	T = f
	U = c
	goto y
bB:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f7 = m.G32
	if dh != f7 {
		goto bM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f8 <= bl {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl + 1
	bm = *(*int32)(unsafe.Add(a, uint32(e+16+bl<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bm)))
	if di < 1073741824 {
		dk = di
		bp = bm
		goto ar
	}
	h = bm
	goto s
bN:
	dl = m.Env.PyIter_Next(m, e)
	a = m.M
	if dl != 0 {
		h = dl
		goto s
	}
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	if dm == 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto b
	}
	gc = m.G27
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = Fn5968(m, dn, gd)
	a = m.M
	if ge != 0 {
		goto bO
	}
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dk + 1
	h = bp
	goto s
bM:
	f9 = m.G37
	if dh != f9 {
		goto bN
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ga = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga <= bn {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn + 1
	gb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(gb+bn<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dj {
		h = bo
		goto s
	}
	dk = dj
	bp = bo
	goto ar
bO:
	aw = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+88)) = do
	if aw == do {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto b
bL:
	du = dt + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	az = d
	aA = j
	bF = du
	aB = i
	aC = f
	aD = c
	goto aV
bH:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A != 0 {
		goto bP
	}
	dC = 0
	bs = dC
	bt = dC
	bu = h
as:
	Fn5883(m, A)
	a = m.M
	Fn5883(m, bt)
	a = m.M
	Fn5883(m, bs)
	a = m.M
	Fn5883(m, bu)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
bI:
	ax = 153
	if aj < 0 {
		l = j
		n = i
		o = e
		p = d
		q = ax
		r = c
		goto a
	}
	gk = m.G5
	if h == gk {
		gl = m.G1
		gm = m.G13
		gn = *(*int32)(unsafe.Add(a, uint32(gm)))
		m.Env.PyErr_SetString(m, gn, gl+52642)
		a = m.M
		l = j
		n = i
		o = e
		p = d
		q = ax
		r = c
		goto a
	}
	gp = m.G26
	dz = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1 < uint32(aj) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	dA = m.G1
	if aj == 1 {
		goto bQ
	}
	dB = 21106
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dA + dB
	gq = m.Env.PyErr_Format(m, dz, dA+41674, b+32)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = ax
	r = c
	goto a
bQ:
	dB = 104795
	goto bR
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		t = am
		u = O
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		t = am
		u = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = am
	u = O
	goto d
bP:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	gr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gr)+112))
	O = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if O != 0 {
		goto bT
	}
	dF = 0
bU:
	gs = Fn5975(m)
	a = m.M
	if gs != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = m.G1
	if O != 0 {
		goto bW
	}
	dH = 21106
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG + dH
	gt = m.G26
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, dG+41674, b+16)
	a = m.M
bV:
	bs = 0
	bt = O
	bu = 0
	goto as
bY:
	gw = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	gx = Fn5976(m, gw, 2)
	a = m.M
	if gx == 0 {
		goto bS
	}
	bs = am
	bt = O
	bu = 0
	goto as
bT:
	am = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if am != 0 {
		goto bY
	}
	dF = 1
	goto bU
bW:
	dH = 104795
	goto bX
a1:
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		B = p
		C = l
		D = n
		E = q
		F = r
		goto c
	}
	bx = p
	by = l
	bz = n
	bA = o
	bB = q
	bC = r
	goto E
}
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, f0, b, f1, cd, ce, c2, f2, f3, D, bl, f4, f5, f6, bm, c3 int32
	var f, f7, c4, f8, c5, f9, bn, ga, gb, gc, c6, c7, gd, w, c8, ge int32
	var c9, gf, da, gg, gh, aa, x, db, dc, dd, de, gi, bo, gj, gk, E int32
	var df, gl, gm, g, dg, dh, di, dj, dk, dl, gn, gp, dm, dn, bp, do int32
	var gq, cf, bq, dp, gr, dq, cg, dr, ds, aD, gs, gt, gu, gv, ch, dt int32
	var du, dv, gw, gx, gy, br, dw, bs, dx, ci, dy, dz, dA, cj, dB, aE int32
	var aF, aG, dC, dD, l, dE, dF, gz, gA, bt, ab, dG, gB, ac, gC, aH int32
	var dH, gD, gE, aI, dI, dJ, dK, dL, dM, dN, s, t, e, dO, gF, gG int32
	var dP, ck, dQ, dR, dS, gH, gI, gJ, gK, gL, gM, gN, gO, aJ, gP, gQ int32
	var F, dT, gR, gS, d, dU, dV, dW, dX, dY, gT, gU, dZ, d0, bu, d1 int32
	var gV, cl, bv, d2, gW, cm, bw, d3, gX, d4, cn, d5, d6, aK, gY, gZ int32
	var g0, g1, co, d7, d8, d9, g2, g3, g4, bx, ea, by, eb, bz, ec, cp int32
	var ed, ee, ef, eg, cq, eh, aL, aM, aN, aO, ei, ej, i, ek, el, g5 int32
	var g6, aP, ad, cr, g7, em, G, g8, ae, g9, aQ, en, ha, hb, bA, eo int32
	var ep, eq, er, es, et, eu, j, k, h, c, ev, hc, hd, ew, cs, ex int32
	var ey, ez, he, hf, hg, hh, hi, hj, hk, hl, aR, H, hm, hn, n, eA int32
	var eB, ho, hp, q, eC, eD, hq, hr, r, y, eE, hs, ct, eF, ht, hu int32
	var eG, hv, cu, hw, eH, cv, hx, hy, cw, eI, hz, hA, hB, hC, eJ, eK int32
	var o, eL, eM, cx, hD, eN, eO, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bB, hP, bC, cy, eP, u, cz, cA, hQ, hR, eQ, eR, eS, hS int32
	var hT, hU, hV, bD, bE, bF, bG, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, bH, bI, bJ, bK, bL, bM, e4, e5, hW, hX, hY, hZ, h0, cB int32
	var cC, bN, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var I, h1, h2, v, fk, fl, h3, h4, z, cD, h5, h6, B, fm, fn, fo int32
	var bO, cE, h7, fp, h8, fq, fr, bP, h9, ia, ib, cF, cG, cH, fs, ft int32
	var bQ, fu, fv, fw, fx, fy, fz, cI, cJ, cK, fA, fB, ic, id, ie, ig int32
	var ih, cL, cM, J, cN, cO, cP, bR, bS, bT, bU, bV, p, A, K, L int32
	var N, O, P, Q, R, S, T, U, fC, fD, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, af, ag, ah, ai, aj, ak, al, am, an, ao, fE, fF int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, ap, aq, ar, as, at, au, av int32
	var aw, ax, fG, fH, a1, a2, a3, a4, a5, a6, a7, a8, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, fI, fJ, a9, ba, bb, bc, bd, be, bf, b4, b5, b6 int32
	var b7, b8, b9, ca, fK, fL, bg, cb, bh, bi, bj, V, fM, fN, fO, c0 int32
	var ay, az, aA, aB, aC, fP, fQ, W, X, Y, Z, fR, fS, fT, fU, fV int32
	var fW, C, cc, fX, fY, fZ, bk int32
	var ii int64
	var ij, ik float64
	_, _, _, _, _, _, _, _ = f6, gc, gv, gy, g1, g4, h0, ih
	c1 = 0
	f0 = m.G0
	b = f0 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	f1 = m.G1
	ii = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	if l3 == c1 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto a
	}
	if cd == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn + 39799
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 104795
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, bn+104387, b+96)
	a = m.M
a:
	fZ = m.G1
	Fn7028(m, fZ+39775, 153, fZ+1830)
	a = m.M
	bk = 0
c:
	m.G0 = b + 208
	return bk
D:
	if w != 0 {
		goto as
	}
	c8 = m.G1
	Fn7028(m, c8+39775, 157, c8+1830)
	a = m.M
	C = 0
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == 0 {
		bk = C
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fX {
		bk = C
		goto c
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY
	if fY != 0 {
		bk = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bk = C
	goto c
at:
	gd = m.Env.PyObject_GetAttr(m, f, c4)
	a = m.M
	w = gd
	goto D
au:
	if D == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c7
	if c7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
j:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[319])))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto at
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, f, c4)
	a = m.M
	w = f9
	goto D
B:
	if l2 != 1 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	f = bm
	goto j
C:
	f2 = m.G1
	f3 = Fn7161(m, l3, l1+l2<<2, b+160, b+156, l2, cd, f2+39799)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f3 < 0 {
		goto au
	}
	if l2 != 0 {
		f = D
		goto j
	}
	if D != 0 {
		f = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 39799
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 104795
	f4 = m.G13
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, bl+104387, b+128)
	a = m.M
	goto a
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto C
as:
	ge = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[320])))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if da == 0 {
		goto ax
	}
	gg = m.T0[da].(func(*base.Module, int32, int32) int32)(m, w, c9)
	a = m.M
	aa = gg
ay:
	if aa != 0 {
		goto az
	}
	x = 0
	A = w
	K = x
	L = x
	N = x
	O = 157
	P = x
	Q = x
	R = x
	S = x
	T = x
	U = x
b:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	cQ = K
	cR = L
	cS = N
	cT = R
	cU = U
	cV = O
	cW = P
	cX = S
	cY = Q
	cZ = T
aA:
	if cQ == 0 {
		aS = cR
		aT = cS
		aU = cT
		aV = cU
		aW = cV
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		goto k
	}
	af = cQ
	ag = cR
	ah = cS
	ai = cT
	aj = cU
	ak = cV
	al = cW
	am = cX
	an = cY
	ao = cZ
l:
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
k:
	if aS == 0 {
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		goto m
	}
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	au = aX
	av = aY
	aw = aZ
	ax = a0
n:
	fG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fG {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fH
	if fH != 0 {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
	a6 = av
	a7 = aw
	a8 = ax
m:
	if a1 == 0 {
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		goto o
	}
	bW = a1
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = a7
	b3 = a8
aB:
	fI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fI {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fJ
	if fJ != 0 {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	a9 = bX
	ba = bY
	bb = bZ
	bc = b0
	bd = b1
	be = b2
	bf = b3
o:
	if ba == 0 {
		bg = a9
		cb = bb
		bh = bc
		bi = bd
		bj = be
		V = bf
		goto p
	}
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
	b8 = bd
	b9 = be
	ca = bf
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fK {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fL
	if fL != 0 {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bg = b4
	cb = b6
	bh = b7
	bi = b8
	bj = b9
	V = ca
p:
	if V == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	fO = m.G1
	Fn7028(m, fO+39775, cb, fO+1830)
	a = m.M
	c0 = 0
	if bh == c0 {
		W = bg
		X = c0
		Y = bi
		Z = bj
		goto r
	}
	ay = bg
	az = c0
	aA = bh
	aB = bi
	aC = bj
s:
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
	Y = aB
	Z = aC
r:
	if Z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if Y == 0 {
		C = X
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		C = X
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		C = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = X
	goto d
ax:
	gh = m.Env.PyObject_GetAttr(m, w, c9)
	a = m.M
	aa = gh
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	gi = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != gi {
		goto aD
	}
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aE:
	gj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[321])))
	if E != 0 {
		goto aF
	}
	dk = f
aG:
	cN = dk
	cO = 158
H:
	cP = 0
	bR = cN
	bS = cP
	bT = cP
	bU = cP
	bV = cO
I:
	p = 0
	if bR == p {
		cQ = bS
		cR = bT
		cS = bU
		cT = p
		cU = p
		cV = bV
		cW = p
		cX = p
		cY = p
		cZ = p
		goto aA
	}
	A = bR
	K = bS
	L = bT
	N = bU
	O = bV
	P = p
	Q = p
	R = p
	S = p
	T = p
	U = p
	goto b
v:
	J = 0
	af = g
	ag = J
	ah = cL
	ai = J
	aj = J
	ak = cM
	al = J
	am = J
	an = J
	ao = J
	goto l
w:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	ic = Fn7038(m)
	a = m.M
	if ic != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	id = m.G1
	ie = m.G26
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+41674, b+32)
	a = m.M
aH:
	bR = cI
	bS = 0
	bT = ab
	bU = 0
	bV = 158
	goto I
x:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[324])))
	v = m.Env.PyObject_Format(m, I, h2)
	a = m.M
	if v != 0 {
		goto aI
	}
	fm = I
	fn = 0
	fo = 159
aJ:
	bO = 0
	af = fm
	ag = bO
	ah = fn
	ai = t
	aj = bO
	ak = fo
	al = e
	am = bO
	an = s
	ao = bO
	goto l
K:
	fj = m.G1
	Fn7028(m, fj+39775, fe, fj+1830)
	a = m.M
	ay = ff
	az = 0
	aA = fg
	aB = fh
	aC = fi
	goto s
aD:
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aK:
	gP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gQ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[321])))
	if F != 0 {
		goto aL
	}
	cN = f
	cO = 161
	goto H
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = m.G32
	if dl == gn {
		goto aN
	}
	gp = m.G37
	if dl != gp {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dm != 3 {
		aD = dm
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < do {
		cf = dn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = do + 1
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = gq
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		dq = cf
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dp + 1
	gr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = gr
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dr <= 1073741823 {
		dz = bq
		dA = dr
		cj = cg
		dB = bp
		goto M
	}
	aE = bq
	aF = cg
	aG = bp
N:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = aE
		t = aF
		e = aG
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD == 0 {
		dK = aE
		dL = g
		dM = aF
		dN = aG
		goto O
	}
	s = aE
	t = aF
	e = aG
e:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G24
	gG = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[323])))
	if dO != gF {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ck&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		I = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + 1
	I = e
	goto x
aF:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = df + 1
aT:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[322])))
	g = m.Env.PyObject_VectorcallMethod(m, gm, b+160, int32(-2147483647), E)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if g != 0 {
		goto aM
	}
	dk = 0
	goto aG
O:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	s = dK
	t = dM
	e = dN
	goto e
aU:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto R
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(gA)+112))
	ab = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab != 0 {
		goto aV
	}
	dG = 0
	cI = dG
	cJ = gz + 21106
	cK = dG
	goto w
S:
	cL = 0
	cM = 158
	goto v
aO:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aU
	}
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dA + 1
	aE = dz
	aF = cj
	aG = dB
	goto N
aW:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dw + 1
aX:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dx + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dy {
		aE = bs
		aF = ci
		aG = br
		goto N
	}
	dz = bs
	dA = dy
	cj = ci
	dB = br
	goto M
L:
	if aD < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gs = m.G1
	gt = m.G26
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, gs+104471, b)
	a = m.M
	goto S
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ds == 3 {
		goto aW
	}
	aD = ds
	goto L
aZ:
	ch = 0
	dt = 158
	if aD < ch {
		cL = ch
		cM = dt
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	du = m.G1
	if aD == 1 {
		goto a0
	}
	dv = 21106
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du + dv
	gw = m.G26
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, du+41674, b+16)
	a = m.M
	cL = ch
	cM = dt
	goto v
a0:
	dv = 104795
	goto a1
aV:
	gB = m.G1
	ac = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ac == 0 {
		cI = 0
		cJ = gB + 104795
		cK = 1
		goto w
	}
	gC = m.G1
	aH = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aH == 0 {
		cI = ac
		cJ = gC + 21106
		cK = 2
		goto w
	}
	dH = 0
	gD = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gE = Fn7185(m, gD, 3)
	a = m.M
	if !(dH <= gE) {
		aI = 0
		A = ac
		K = aI
		L = ab
		N = aH
		O = 158
		P = dH
		Q = aI
		R = aI
		S = aI
		T = aI
		U = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dK = ac
	dL = l
	dM = aH
	dN = ab
	goto O
f:
	if aJ != 0 {
		I = aJ
		goto x
	}
	fe = 159
	ff = t
	fg = e
	fh = 0
	fi = s
	goto K
aR:
	gM = m.G23
	if dO != gM {
		goto a2
	}
	ij = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gN = m.Env.PyFloat_FromDouble(m, base.F64_mul(ij, float64(360)))
	a = m.M
	aJ = gN
	goto f
aS:
	if ck&-8 != 8 {
		goto a3
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck&2 != 0 {
		goto a4
	}
	dS = dR
a5:
	gH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dS)*360)
	a = m.M
	aJ = gH
	goto f
a3:
	gI = m.G24
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gL = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	aJ = gL
	goto f
a4:
	dS = 0 - dR
	goto a5
a2:
	gO = m.Env.PyNumber_Multiply(m, e, dP)
	a = m.M
	aJ = gO
	goto f
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
a6:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[322])))
	d = m.Env.PyObject_VectorcallMethod(m, gS, b+160, int32(-2147483647), F)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if d == 0 {
		cN = 0
		cO = 161
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G32
	if dY == gT {
		goto a7
	}
	gU = m.G37
	if dY != gU {
		goto a8
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ != 4 {
		aK = dZ
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d1 {
		cl = d0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d1 + 1
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = gV
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		cm = cl
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = gW
ba:
	bw = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d3 {
		d4 = cm
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = gX
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d5 <= 1073741823 {
		ee = bv
		ef = d5
		eg = bw
		cq = cn
		eh = bu
		goto W
	}
	aL = bv
	aM = bw
	aN = cn
	aO = bu
X:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		j = aL
		k = aM
		h = aN
		c = aO
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej == 0 {
		eq = aL
		er = d
		es = aM
		et = aN
		eu = aO
		goto Y
	}
	j = aL
	k = aM
	h = aN
	c = aO
g:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G24
	hd = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[323])))
	if ev != hc {
		goto bc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs&1 == 0 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		H = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ex + 1
	H = c
Z:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[324])))
	n = m.Env.PyObject_Format(m, H, hn)
	a = m.M
	if n != 0 {
		goto be
	}
	e6 = H
	e7 = k
	e8 = 162
	e9 = c
	fa = h
	fb = j
	fc = 0
bf:
	fd = 0
	ap = e6
	aq = fd
	ar = e7
	as = fd
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = fc
	goto n
y:
	bN = 0
	e6 = d
	e7 = bN
	e8 = cB
	e9 = cC
	fa = bN
	fb = bN
	fc = bN
	goto bf
h:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	hW = Fn7038(m)
	a = m.M
	if hW != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	hX = m.G1
	hY = m.G26
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+41674, b+80)
	a = m.M
bg:
	bR = bJ
	bS = ad
	bT = 0
	bU = bL
	bV = 161
	goto I
Y:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	j = eq
	k = es
	h = et
	c = eu
	goto g
bh:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	ad = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad != 0 {
		goto bi
	}
	cr = 0
	bJ = cr
	bK = g5 + 21106
	bL = cr
	bM = cr
	goto h
ac:
	cB = 161
	cC = 0
	goto y
a8:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bh
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(cq))) = ef + 1
	aL = ee
	aM = eg
	aN = cq
	aO = eh
	goto X
bj:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bk:
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eb + 1
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ec {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741824 <= ed {
		aL = by
		aM = bz
		aN = cp
		aO = bx
		goto X
	}
	ee = by
	ef = ed
	eg = bz
	cq = cp
	eh = bx
	goto W
V:
	if aK < 5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	gY = m.G1
	gZ = m.G26
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+104471, b+48)
	a = m.M
	goto ac
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d6 == 4 {
		goto bj
	}
	aK = d6
	goto V
bn:
	co = 0
	d7 = 161
	if aK < co {
		cB = d7
		cC = co
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	d8 = m.G1
	if aK == 1 {
		goto bo
	}
	d9 = 21106
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8 + d9
	g2 = m.G26
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, d8+41674, b+64)
	a = m.M
	cB = d7
	cC = co
	goto y
bo:
	d9 = 104795
	goto bp
bi:
	g7 = m.G1
	em = 0
	G = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bJ = 0
		bK = g7 + 104795
		bL = em
		bM = 1
		goto h
	}
	g8 = m.G1
	ae = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ae == 0 {
		bJ = G
		bK = g8 + 21106
		bL = em
		bM = 2
		goto h
	}
	g9 = m.G1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aQ == 0 {
		bJ = G
		bK = g9 + 21106
		bL = ae
		bM = 3
		goto h
	}
	en = 0
	ha = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hb = Fn7185(m, ha, 4)
	a = m.M
	if !(en <= hb) {
		bA = 0
		A = G
		K = ad
		L = bA
		N = ae
		O = 161
		P = en
		Q = bA
		R = bA
		S = bA
		T = i
		U = aQ
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep != 0 {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	eq = G
	er = i
	es = ae
	et = aQ
	eu = ad
	goto Y
i:
	if aR != 0 {
		H = aR
		goto Z
	}
	fe = 162
	ff = k
	fg = c
	fh = h
	fi = j
	goto K
bc:
	hj = m.G23
	if ev != hj {
		goto bq
	}
	ik = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_mul(ik, float64(360)))
	a = m.M
	aR = hk
	goto i
bd:
	if cs&-8 != 8 {
		goto br
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs&2 != 0 {
		goto bs
	}
	ez = ey
bt:
	he = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ez)*360)
	a = m.M
	aR = he
	goto i
br:
	hf = m.G24
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	aR = hi
	goto i
bs:
	ez = 0 - ey
	goto bt
bq:
	hl = m.Env.PyNumber_Multiply(m, c, ew)
	a = m.M
	aR = hl
	goto i
be:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[325])))
	q = m.Env.PyObject_Format(m, j, hp)
	a = m.M
	if q == 0 {
		b4 = k
		b5 = n
		b6 = 162
		b7 = c
		b8 = h
		b9 = j
		ca = 0
		goto aC
	}
	eC = 0
	eD = 162
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[325])))
	r = m.Env.PyObject_Format(m, k, hr)
	a = m.M
	if r == 0 {
		ap = q
		aq = 0
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y == 0 {
		ap = q
		aq = r
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	hs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[326])))
	eF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eF {
		eG = ct
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eF + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[326])))
	eG = hu
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = eG
	hv = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[327])))
	hw = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hw)+64))
	if eH == 0 {
		goto bw
	}
	cv = 162
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+8445)
	a = m.M
	if hy == 0 {
		goto bx
	}
	bH = cv
	bI = 0
z:
	A = y
	K = 0
	L = q
	N = r
	O = bH
	P = c
	Q = j
	R = k
	S = h
	T = bI
	U = n
	goto b
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hD = m.G25
	if cx != hD {
		goto by
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN <= 1073741823 {
		goto bz
	}
	u = o
A:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	hQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	eS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = 25
	bE = 31
	bF = 2
	bG = 7
	eT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eU = Fn7019(m, b+160, 9, hS+hT+hU+hV+11, eR<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eR)>>(uint(bF)%32))&bG|(eQ<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eQ)>>(uint(bF)%32))&bG)|(eS<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eS)>>(uint(bF)%32))&bG)|(eT<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eT)>>(uint(bF)%32))&bG))
	a = m.M
	if eU != 0 {
		goto bA
	}
	eV = 0
	A = u
	K = eV
	L = q
	N = r
	O = 162
	P = c
	Q = j
	R = k
	S = h
	T = eV
	U = n
	goto b
bw:
	eJ = 0
	eK = m.Env.PyObject_Call(m, cu, y, eJ)
	a = m.M
	if eK != 0 {
		o = eK
		goto ae
	}
	bH = 162
	bI = eJ
	goto z
bx:
	cw = 0
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, cu, y, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		o = eI
		goto ae
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		bH = cv
		bI = cw
		goto z
	}
	hA = m.G1
	hB = m.G18
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+40250)
	a = m.M
	bH = cv
	bI = cw
	goto z
ag:
	if 1073741823 < cy {
		u = bC
		goto A
	}
	eP = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		u = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = bC
	goto A
by:
	hE = m.G24
	if cx != hE {
		goto bB
	}
	hF = m.G24
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bB = hH
ah:
	if bB != 0 {
		goto bC
	}
	af = o
	ag = q
	ah = r
	ai = k
	aj = n
	ak = 162
	al = c
	am = h
	an = j
	ao = 0
	goto l
bz:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	bC = o
	cy = eO
	goto ag
bB:
	hI = m.G23
	if cx == hI {
		hJ = m.G23
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bB = hL
		goto ah
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[328])))
	hO = m.Env.PyObject_Format(m, o, hN)
	a = m.M
	bB = hO
	goto ah
bC:
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = bB
	cy = hP
	goto ag
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ay = k
	az = eU
	aA = c
	aB = h
	aC = j
	goto s
bD:
	cE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h7
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fp
	h8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	fq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	fr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	bP = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = 25
	cG = 31
	cH = 2
	fs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ft = Fn7019(m, b+160, bP, h9+ia+ib+9, fr<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fr)>>(uint(cH)%32))&bP|(fq<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fq)>>(uint(cH)%32))&bP)|(fs<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fs)>>(uint(cH)%32))&bP))
	a = m.M
	if ft != 0 {
		goto bE
	}
	bQ = 0
	A = B
	K = z
	L = bQ
	N = v
	O = 159
	P = e
	Q = s
	R = t
	S = bQ
	T = bQ
	U = bQ
	goto b
aI:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[325])))
	z = m.Env.PyObject_Format(m, s, h4)
	a = m.M
	if z == 0 {
		cD = 0
		bW = v
		bX = t
		bY = cD
		bZ = 159
		b0 = e
		b1 = cD
		b2 = s
		b3 = cD
		goto aB
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[325])))
	B = m.Env.PyObject_Format(m, t, h6)
	a = m.M
	if B != 0 {
		goto bD
	}
	fm = z
	fn = v
	fo = 159
	goto aJ
bE:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto an
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto ap
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	ay = t
	az = ft
	aA = e
	aB = 0
	aC = s
	goto s
}
func Fn8481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ft, b, bk, fu, bl, bm, bY, bn, bZ, bo, b0, bp, fv, fw, b1, fx int32
	var b2, fy, b3, ai, fz, bq, fA, br, fB, bs, b4, bt, b5, bu, b6, fC int32
	var b7, fD, b8, a1, fE, fF, fG, l, b9, ca, c, cb, fH, fI, fJ, fK int32
	var cc, cd, ce, cf, cg, ch, w, ci, fL, cj, fM, ck, fN, fO, f, a2 int32
	var fP, cl, fQ, fR, fS, cm, fT, fU, cn, fV, co, cp, cq, cr, D, cs int32
	var ct, fW, fX, bv, bw, cu, cv, fY, a3, a4, bx, by, aj, cw, cx, n int32
	var cy, cz, E, x, y, ak, fZ, a5, cA, cB, cC, d, cD, cE, f0, cF int32
	var f1, cG, f2, f3, i, cH, f4, f5, f6, f7, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, f8, bz, f9, al, cS, cT, ga, gb, gc, cU, g, gd int32
	var cV, ge, cW, gf, gg, j, gh, cX, gi, cY, gj, gk, k, gl, cZ, gm int32
	var c0, gn, gp, o, gq, c1, gr, c2, gs, gt, z, gu, c3, gv, c4, gw int32
	var gx, F, gy, gz, a6, bA, c5, c6, c7, c8, O, c9, da, db, gA, gB int32
	var G, dc, gC, a7, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, am, P, gD, dt, du, p, dv, gE, dw, gF, dx, gG int32
	var gH, H, dy, gI, gJ, gK, e, dz, dA, dB, dC, dD, dE, gL, gM, dF int32
	var dG, an, dH, gN, dI, bB, dJ, dK, ao, gO, gP, gQ, gR, bC, dL, dM int32
	var dN, gS, gT, gU, ap, dO, bD, dP, dQ, dR, bE, aq, ar, dS, dT, h int32
	var dU, dV, gV, bF, Q, as, dW, gW, gX, dX, dY, dZ, d0, R, d1, d2 int32
	var d3, d4, d5, A, I, d6, gY, d7, gZ, d8, g0, g1, J, S, g2, K int32
	var d9, g3, g4, ea, eb, ec, ed, ee, ef, eg, eh, ei, T, ej, ek, el int32
	var em, en, g5, eo, ep, g6, g7, g8, bG, bH, L, bI, bJ, U, bK, bL int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, eE int32
	var eF, aK, eG, eH, a8, N, V, B, W, X, Y, Z, aa, ab, ac, ad int32
	var eI, eJ, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, eK, eL, eM, eN, C, q, ae, af int32
	var ag, ah, r, s, t, u, v, a9, eO, eP, ba, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, aW, aX, aY, aZ, e5, e6 int32
	var e7, e8, e9, fa, bb, fb, fc, bc, fd, fe, bd, ff, fg, be, fh, fi int32
	var bX, bf, g9, ha, hb, bg, fj, fk, bh, fl, fm, bi, fn, fo, bj, fp int32
	var fq, fr, a0 int32
	var fs, hc, hd int64
	_, _, _, _, _, _ = fG, fS, gR, gU, g8, hb
	ft = m.G0
	b = ft - 192
	m.G0 = b
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fs
	bk = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fu
	hc = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hd
	if l3 == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto j
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1 + 49612
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1 + 21106
	fE = m.G13
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, a1+104387, b+64)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh == 0 {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fl {
		goto k
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fm
	if fm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bi == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	fr = m.G1
	Fn8287(m, fr+49582, 786, fr+1665)
	a = m.M
	a0 = 0
g:
	m.G0 = b + 192
	return a0
j:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg == 0 {
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fj {
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf + 49612
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 21106
	g9 = m.G13
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bf+104387, b+96)
	a = m.M
	goto j
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	fH = m.G12
	if l == fH {
		goto N
	}
	fI = m.G11
	if l == fI {
		goto N
	}
	fJ = m.G5
	if l != fJ {
		goto aG
	}
N:
	fK = m.G12
	ce = base.B2i32(l == fK)
aH:
	if ce == 0 {
		goto aI
	}
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		p = cf
		goto O
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	p = ch
O:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
aJ:
	gE = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[335])))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dx == 0 {
		goto aK
	}
	gG = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	H = gG
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	if H != 0 {
		goto aM
	}
	dy = 0
	dX = c
	dY = dy
	dZ = 804
	d0 = dy
aN:
	R = 0
	aL = dX
	aM = dY
	aN = p
	aO = R
	aP = R
	aQ = dZ
	aR = d0
	aS = R
	aT = R
	aU = R
	aV = R
P:
	eK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eK {
		q = aM
		ae = aN
		af = aO
		ag = aP
		ah = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eL
	if eL != 0 {
		q = aM
		ae = aN
		af = aO
		ag = aP
		ah = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	q = aM
	ae = aN
	af = aO
	ag = aP
	ah = aQ
	r = aR
	s = aS
	t = aT
	u = aU
	v = aV
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a9 == 0 {
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eO {
		goto o
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eP
	if eP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ba == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eQ {
		goto p
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eR
	if eR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eS {
		goto q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eT
	if eT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto v
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	e4 = m.G1
	Fn8287(m, e4+49582, ah, e4+1665)
	a = m.M
	aW = 0
	aX = ae
	aY = af
	aZ = ag
aO:
	if aX == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	if aY == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if aZ == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto A
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fe
	if fe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd == 0 {
		goto B
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ff {
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	if fg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if be == 0 {
		a0 = aW
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fh {
		a0 = aW
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fi
	if fi != 0 {
		a0 = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	a0 = aW
	goto g
J:
	if l2 != 3 {
		goto aF
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b6 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	fC = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b7 {
		goto aS
	}
	fD = m.G11
	*(*int32)(unsafe.Add(a, uint32(fD))) = b7 + 1
aS:
	b8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	l = b8
	goto b
K:
	bp = 0
	fv = m.G1
	fw = Fn8405(m, l3, l1+l2<<2, b+144, bp, b+128, l2, bl, fv+49612, bp)
	a = m.M
	if fw < bp {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 != 0 {
		ai = b1
		goto aT
	}
	fx = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < b2 {
		goto aU
	}
	fy = m.G11
	*(*int32)(unsafe.Add(a, uint32(fy))) = b2 + 1
aU:
	b3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b3
	ai = b3
aT:
	if 2 < uint32(l2) {
		l = ai
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if fz != 0 {
		goto aV
	}
	bX = l2
	goto n
L:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b0 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	goto K
M:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	goto L
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	goto M
aV:
	bq = l2 + 1
	if bq == 3 {
		l = ai
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b+128+bq<<2)))
	if fA == 0 {
		bX = bq
		goto n
	}
	br = l2 + 2
	if br == 3 {
		l = ai
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b+128+br<<2)))
	if fB == 0 {
		bX = br
		goto n
	}
	l = ai
	goto b
Q:
	C = 0
	q = eM
	ae = C
	af = C
	ag = C
	ah = eN
	r = C
	s = C
	t = C
	u = C
	v = C
	goto c
aG:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cc <= cd {
		ce = cd
		goto aH
	}
	eM = cc
	eN = 787
	goto Q
R:
	if bM == 0 {
		q = bN
		ae = bO
		af = bP
		ag = bQ
		ah = bR
		r = bS
		s = bT
		t = bU
		u = bV
		v = bW
		goto c
	}
	aL = bM
	aM = bN
	aN = bO
	aO = bP
	aP = bQ
	aQ = bR
	aR = bS
	aS = bT
	aT = bU
	aU = bV
	aV = bW
	goto P
a:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto S
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	bM = Z
	bN = V
	bO = W
	bP = 0
	bQ = 0
	bR = X
	bS = Y
	bT = aa
	bU = ab
	bV = ac
	bW = ad
	goto R
h:
	N = 0
	V = N
	B = w
	W = a8
	X = 800
	Y = N
	Z = N
	aa = N
	ab = N
	ac = N
	ad = N
	goto a
T:
	if aD == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	aK = 0
	if aC == aK {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eG {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eH
	if eH != 0 {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	V = aB
	B = w
	W = aK
	X = aE
	Y = aF
	Z = n
	aa = aG
	ab = aH
	ac = aI
	ad = aJ
	goto a
d:
	aB = au
	aC = d
	aD = a5
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	goto T
U:
	at = 0
	au = eC
	av = eD
	aw = at
	ax = at
	ay = at
	az = at
	aA = at
	goto d
V:
	au = ex
	av = ey
	aw = ez
	ax = E
	ay = eA
	az = eB
	aA = 0
	goto d
W:
	ex = et
	ey = eu
	ez = ev
	eA = ew
	eB = 0
	goto V
X:
	et = eq
	eu = er
	ev = es
	ew = 0
	goto W
D:
	eq = bK
	er = bL
	es = 0
	goto X
Y:
	bK = 0
	bL = 792
	goto D
aI:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		eM = 0
		eN = 791
		goto Q
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ci
	fL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[336])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if ck == ci {
		goto aZ
	}
	fN = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	f = fN
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	a2 = 0
	if f == a2 {
		a8 = a2
		goto h
	}
	fP = m.G5
	if f != fP {
		goto a1
	}
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 14935
	fQ = m.G4
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, cl+104551, b)
	a = m.M
	a8 = a2
	goto h
aZ:
	fO = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	f = fO
	goto a0
a1:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fT = m.G10
	fU = m.G1
	if cm == fT {
		goto a2
	}
	cn = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[337])))
	fV = m.G38
	if cm != fV {
		goto a3
	}
a2:
	co = m.Env.PyDict_Size(m, f)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if cp <= 1073741823 {
		goto a4
	}
	bx = co
	by = 1
	aj = f
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	if aj == 0 {
		a8 = a2
		goto h
	}
	cw = bx
	cx = by
	n = aj
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = E
	x = E
	y = E
ab:
	ak = 0
	fZ = Fn8436(m, n, cw, b+188, b+180, b+184, cx)
	a = m.M
	switch fZ + 1 {
	case 0:
		aB = ak
		aC = x
		aD = y
		aE = 800
		aF = ak
		aG = E
		aH = ak
		aI = ak
		aJ = ak
		goto T
	case 1:
		goto a6
	default:
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if y == 0 {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC
	d = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if x == cC {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	f0 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[338])))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cG == 0 {
		goto a7
	}
	f2 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, d, cF)
	a = m.M
	i = f2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	cH = 801
	if i != 0 {
		goto a9
	}
	bK = 0
	bL = cH
	goto D
ac:
	cw = 0
	cx = cr
	n = D
	goto a5
a3:
	if cn == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	cr = 0
	D = m.Env.PyObject_VectorcallMethod(m, cn, b+144, int32(-2147483647), cr)
	a = m.M
	if D != 0 {
		goto bb
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cs
	a8 = cs
	goto h
a4:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + cq
	bx = co
	by = cq
	aj = f
	goto Z
i:
	bx = a3
	by = 0
	aj = a4
	goto Z
ba:
	fY = m.Env.PyObject_GetIter(m, f)
	a = m.M
	a3 = 0
	a4 = fY
	goto i
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fW = m.G32
	if ct == fW {
		goto ac
	}
	fX = m.G37
	if ct == fX {
		goto ac
	}
	bv = m.Env.PyObject_GetIter(m, D)
	a = m.M
	bw = 0
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		a3 = bw
		a4 = bv
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		a3 = bw
		a4 = bv
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	a3 = bw
	a4 = bv
	goto i
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cP
	if cM == cP {
		x = d
		y = a5
		goto ab
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[339])))
	bz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[340])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bz, f9)
	a = m.M
	if al == cQ {
		goto bc
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		g = al
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cS + 1
	g = al
af:
	gd = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[341])))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cW == 0 {
		goto bd
	}
	gf = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	j = gf
be:
	if j != 0 {
		goto bf
	}
	bK = g
	bL = 793
	goto D
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	Fn8256(m, y)
	a = m.M
	Fn8256(m, x)
	a = m.M
	p = w
	goto O
a7:
	f3 = m.Env.PyObject_GetAttr(m, d, cF)
	a = m.M
	i = f3
	goto a8
a9:
	f4 = m.G12
	if i == f4 {
		goto ah
	}
	f5 = m.G11
	if i == f5 {
		goto ah
	}
	f6 = m.G5
	if i != f6 {
		goto bg
	}
ah:
	f7 = m.G12
	cM = base.B2i32(i == f7)
	goto ad
bg:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cI <= cJ {
		cM = cJ
		goto ad
	}
	eC = cI
	eD = cH
	goto U
bc:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bh
	}
	ga = m.G17
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cT, gb)
	a = m.M
	if gc == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cU = Fn8290(m, bz)
	a = m.M
	if cU == 0 {
		goto Y
	}
	g = cU
	goto af
bd:
	gg = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	j = gg
	goto be
bf:
	gh = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[342])))
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cY == 0 {
		goto bi
	}
	gj = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, d, cX)
	a = m.M
	k = gj
bj:
	if k != 0 {
		goto bk
	}
	eq = g
	er = 794
	es = j
	goto X
bi:
	gk = m.Env.PyObject_GetAttr(m, d, cX)
	a = m.M
	k = gk
	goto bj
bk:
	gl = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[343])))
	gm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c0 == 0 {
		goto bl
	}
	gn = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, d, cZ)
	a = m.M
	o = gn
bm:
	if o != 0 {
		goto bn
	}
	et = g
	eu = 796
	ev = j
	ew = k
	goto W
bl:
	gp = m.Env.PyObject_GetAttr(m, d, cZ)
	a = m.M
	o = gp
	goto bm
bn:
	gq = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[344])))
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if c2 == 0 {
		goto bo
	}
	gs = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	z = gs
bp:
	if z != 0 {
		goto bq
	}
	ex = g
	ey = 797
	ez = j
	eA = k
	eB = o
	goto V
bo:
	gt = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	z = gt
	goto bp
bq:
	gu = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[345])))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if c4 == 0 {
		goto br
	}
	gw = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	F = gw
bs:
	if F != 0 {
		goto bt
	}
	au = g
	av = 798
	aw = j
	ax = E
	ay = k
	az = o
	aA = z
	goto d
br:
	gx = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	F = gx
	goto bs
bt:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gz = m.G22
	if gy == gz {
		goto bu
	}
	O = g
	c9 = 0
	da = -2147483648
	db = b + 144 | 4
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	gA = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	gB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[346])))
	if G != 0 {
		goto bw
	}
	au = O
	av = 792
	aw = j
	ax = F
	ay = k
	az = o
	aA = z
	goto d
bu:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c5 + 1
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c6 + 1
by:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	O = bA
	c9 = a6
	da = 1
	db = b + 144
	goto bv
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dc + 1
bz:
	gC = m.Env.PyObject_Vectorcall(m, O, db, da, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gC
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a7 == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	am = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if am == 0 {
		P = 0
		au = P
		av = 792
		aw = P
		ax = P
		ay = P
		az = P
		aA = P
		goto d
	}
	gD = m.Env.PyDict_SetItem(m, w, a5, am)
	a = m.M
	if gD != 0 {
		eC = 0
		eD = 792
		goto U
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	x = d
	y = a5
	goto ab
aK:
	gH = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	H = gH
	goto aL
H:
	U = 0
	V = U
	B = e
	W = p
	X = bI
	Y = U
	Z = U
	aa = bJ
	ab = U
	ac = U
	ad = U
	goto a
I:
	L = 0
	q = bG
	ae = p
	af = L
	ag = L
	ah = bH
	r = L
	s = L
	t = L
	u = L
	v = L
	goto c
ar:
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ek {
		goto as
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = el
	if el != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	em = 804
	en = 0
	g5 = Fn8426(m)
	a = m.M
	if g5 != 0 {
		bG = en
		bH = em
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	eo = m.G1
	if Q != 0 {
		goto bA
	}
	ep = 21106
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo + ep
	g6 = m.G26
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eo+41674, b+48)
	a = m.M
	bG = en
	bH = em
	goto I
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d6 + 1
bC:
	gY = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[335])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if d8 == 0 {
		goto bD
	}
	g0 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	J = g0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J
	if J != 0 {
		goto bF
	}
	S = 0
	aL = c
	aM = S
	aN = p
	aO = A
	aP = I
	aQ = 810
	aR = S
	aS = S
	aT = S
	aU = S
	aV = S
	goto P
at:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	A = d4
	I = d5
	goto e
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		A = Q
		I = as
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		A = Q
		I = as
		goto e
	}
	d3 = h
	d4 = Q
	d5 = as
	goto at
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	e = m.Env.PyObject_VectorcallMethod(m, gK, b+144, int32(-2147483643), int32(0))
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto av
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	if e == 0 {
		bG = dD
		bH = 804
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gL = m.G32
	if dE == gL {
		goto bH
	}
	gM = m.G37
	if dE != gM {
		goto bI
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dF != 2 {
		ao = dF
		goto aw
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		dI = dG
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dH + 1
	gN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dI = gN
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dJ <= 1073741823 {
		dQ = dJ
		dR = an
		bE = bB
		goto ax
	}
	aq = an
	ar = bB
ay:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		A = aq
		I = ar
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		d3 = e
		d4 = aq
		d5 = ar
		goto at
	}
	A = aq
	I = ar
	goto e
bK:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto az
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	gV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	Q = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	if Q != 0 {
		goto bL
	}
	ej = 0
	goto ar
aA:
	bI = 804
	bJ = 0
	goto H
bI:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto bK
	}
	goto aA
ax:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ + 1
	aq = dR
	ar = bE
	goto ay
bM:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ap
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO + 1
bN:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741824 <= dP {
		aq = ap
		ar = bD
		goto ay
	}
	dQ = dP
	dR = ap
	bE = bD
	goto ax
aw:
	if ao < 3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	gO = m.G1
	gP = m.G26
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+104471, b+16)
	a = m.M
	goto aA
bH:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dK == 2 {
		goto bM
	}
	ao = dK
	goto aw
bO:
	bC = 0
	dL = 804
	if ao < bC {
		bI = dL
		bJ = bC
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	dM = m.G1
	if ao == 1 {
		goto bP
	}
	dN = 21106
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dM + dN
	gS = m.G26
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, dM+41674, b+32)
	a = m.M
	bI = dL
	bJ = bC
	goto H
bP:
	dN = 104795
	goto bQ
bL:
	as = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if as == 0 {
		ej = 1
		goto ar
	}
	dW = 0
	gW = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	gX = Fn8424(m, gW)
	a = m.M
	if dW <= gX {
		goto bG
	}
	dX = as
	dY = h
	dZ = 804
	d0 = dW
	goto aN
bD:
	g1 = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	J = g1
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	g2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[348])))
	if K == 0 {
		ei = c
		goto bR
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d9 + 1
bS:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[349])))
	ea = m.Env.PyObject_VectorcallMethod(m, g4, b+144, int32(-2147483647), K)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto aB
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	ed = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ed {
		goto aC
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ee
	if ee != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eg {
		goto aD
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eh
	if eh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	if ea != 0 {
		aW = ea
		aX = p
		aY = A
		aZ = I
		goto aO
	}
	ei = ef
bR:
	T = 0
	bM = ei
	bN = T
	bO = p
	bP = A
	bQ = I
	bR = 806
	bS = T
	bT = T
	bU = T
	bV = T
	bW = T
	goto R
bA:
	ep = 104795
	goto bB
}
func Fn9397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eC, b, bp, eD, aC, bq, aV, br, aW, bs, eE, eF, aX, bt, aY, bu int32
	var aD, eG, eH, eI, eJ, eK, bv, aZ, a0, bw, eL, bx, by, a1, J, K int32
	var eM, eN, eO, eP, bz, bA, a2, s, eQ, eR, L, bB, eS, eT, i, a3 int32
	var ae, bC, bD, bE, d, eU, bF, eV, bG, eW, eX, g, bH, eY, a4, eZ int32
	var af, bI, bJ, e0, e1, e2, bK, k, e3, e4, e5, e6, bL, e7, e8, bM int32
	var ag, e9, fa, a5, a6, bN, bO, bP, bQ, ah, bR, N, bS, l, bT, bU int32
	var bV, bW, bX, bY, fb, fc, fd, fe, bZ, b0, b1, b2, b3, ff, b4, fg int32
	var b5, fh, fi, a7, b6, b7, c, fj, b8, fk, b9, fl, fm, j, aE, fn int32
	var fo, fp, fq, ca, cb, cc, cd, ce, cf, fr, a8, fs, ai, cg, ch, ft int32
	var fu, fv, ci, t, fw, fx, a9, ba, cj, ck, cl, cm, aj, cn, O, co int32
	var n, cp, cq, cr, cs, fy, fz, fA, fB, ct, cu, cv, cw, cx, cy, fC int32
	var bb, fD, ak, cz, cA, fE, fF, fG, cB, cC, fH, bc, fI, al, cD, cE int32
	var fJ, fK, fL, cF, u, fM, fN, bd, be, cG, cH, cI, cJ, cK, am, P int32
	var cL, o, cM, cN, cO, cP, cQ, fO, fP, fQ, fR, cR, cS, cT, cU, cV int32
	var cW, fS, fT, v, fU, fV, bf, bg, cX, cY, cZ, c0, c1, Q, c2, aF int32
	var fW, x, c3, R, c4, c5, c6, c7, c8, c9, da, aG, db, dc, dd, de int32
	var df, fX, bh, fY, an, dg, dh, fZ, f0, f1, di, p, dj, f2, bi, f3 int32
	var ao, dk, dl, f4, f5, f6, dm, S, f7, f8, bj, bk, dn, do, dp, dq int32
	var dr, ap, ds, T, q, dt, du, dv, dw, dx, dy, f9, ga, gb, gc, dz int32
	var dA, dB, dC, dD, dE, gd, ge, aH, dF, dG, dH, dI, dJ, U, V, W int32
	var X, r, gf, dK, gg, dL, gh, gi, y, gj, gk, bl, bm, dM, dN, dO int32
	var dP, Y, dQ, z, dR, gl, A, dS, Z, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, aI, d2, d3, d4, d5, aq, ar, as, at, au, d6, d7, aJ, av int32
	var aw, B, d8, d9, ea, eb, bn, bo, h, ec, aK, aL, aM, aN, ed, ee int32
	var ax, ay, az, aa, ab, ac, ad, ef, eg, aO, aP, C, eh, ei, ej, ek int32
	var el, e, f, em, D, E, F, en, eo, G, H, I, ep, eq, er, es int32
	var w, aQ, et, eu, aR, ev, ew, aA, aS, gm, gn, gp, aT, ex, ey, aU int32
	var ez, eA, eB, aB int32
	var gq int64
	_, _ = eI, gp
	eC = m.G0
	b = eC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bp = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eD
	gq = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gq
	if l3 == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto f
	}
	if aC == 0 {
		goto C
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto D
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 55963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 21106
	eG = m.G13
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aD+104387, b)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ez {
		goto n
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eA
	if eA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	eB = m.G1
	Fn9234(m, eB+55944, 369, eB+2736)
	a = m.M
	aB = 0
h:
	m.G0 = b + 80
	return aB
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey
	if ey != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 55963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 21106
	gm = m.G13
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aS+104387, b+32)
	a = m.M
	goto f
aF:
	aA = J + 2
	goto c
aG:
	aA = J + 3
	goto c
i:
	bA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[353])))
	L = Fn9220(m, eR, b+64, 1)
	a = m.M
	if L != 0 {
		goto aH
	}
	bB = m.G1
	Fn9234(m, bB+55944, 381, bB+2736)
	a = m.M
	w = 0
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		aB = w
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		aB = w
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew
	if ew != 0 {
		aB = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aB = w
	goto h
E:
	bv = (2 - l2) & 3
	if bv == 0 {
		a1 = l2
		goto aI
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bw = bv
aJ:
	eL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eL == 0 {
		aA = aZ
		goto c
	}
	bx = aZ + 1
	by = bw + -1
	if by != 0 {
		aZ = bx
		a0 = a0 + 4
		bw = by
		goto aJ
	}
	a1 = bx
aI:
	if uint32(l2+1) < 3 {
		goto i
	}
	J = a1
	K = b + 56 + a1<<2
aK:
	eM = *(*int32)(unsafe.Add(a, uint32(K)))
	if eM == 0 {
		aA = J
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eN != 0 {
		goto aL
	}
	aA = J + 1
	goto c
aC:
	eJ = m.G1
	eK = Fn9374(m, l3, bq, b+64, b+56, l2, aC, eJ+55963)
	a = m.M
	if eK < 0 {
		goto f
	}
	goto E
C:
	if l2 != 2 {
		goto aE
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto i
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	eE = m.G1
	eF = Fn9374(m, l3, bq, b+64, b+56, l2, aC, eE+55963)
	a = m.M
	if eF < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto E
aD:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto D
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eO == 0 {
		goto aF
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eP == 0 {
		goto aG
	}
	bz = J + 4
	if bz != 2 {
		J = bz
		K = K + 16
		goto aK
	}
	goto i
aH:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[352])))
	i = Fn9221(m, L, eT)
	a = m.M
	if i != 0 {
		goto aQ
	}
	a3 = 0
	aq = 381
	ar = L
	as = a3
	at = a3
	au = a3
F:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aJ = aq
	av = as
	aw = at
	B = au
p:
	if B == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	ea = m.G1
	Fn9234(m, ea+55944, aJ, ea+2736)
	a = m.M
	eb = 0
	if i != 0 {
		D = av
		E = eb
		F = aw
		goto d
	}
	G = av
	H = eb
	I = aw
r:
	if I == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if G == 0 {
		w = H
		goto j
	}
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		w = H
		goto j
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		w = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = H
	goto j
d:
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		G = D
		H = E
		I = F
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		G = D
		H = E
		I = F
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = D
	H = E
	I = F
	goto r
a:
	em = m.G1
	Fn9234(m, em+55944, f, em+2736)
	a = m.M
	D = e
	E = bE
	F = d
	goto d
G:
	e = 0
	f = el
	goto a
H:
	D = ek
	E = 0
	F = d
	goto d
k:
	if C == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	ej = m.G1
	Fn9234(m, ej+55944, aO, ej+2736)
	a = m.M
	ek = aP
	goto H
l:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aO = ab
	aP = ac
	C = ad
	goto k
m:
	if ax == 0 {
		aO = ay
		aP = c
		C = az
		goto k
	}
	aa = ax
	ab = ay
	ac = c
	ad = az
	goto l
I:
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ee
	if ee != 0 {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ax = aK
	ay = aL
	az = aN
	goto m
aR:
	aK = Y
	aL = 390
	aM = y
	aN = z
	goto I
b:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if ec <= 1073741823 {
		goto aS
	}
	D = c
	E = h
	F = h
	goto d
u:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	h = bo
	goto b
aQ:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	if ae == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	bE = 0
	d = m.Env.PySet_New(m, bE)
	a = m.M
	if d == 0 {
		el = 383
		goto G
	}
	eU = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[354])))
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bG == 0 {
		goto aT
	}
	eW = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, s, bF)
	a = m.M
	g = eW
aU:
	if g != 0 {
		goto aV
	}
	el = 385
	goto G
aT:
	eX = m.Env.PyObject_GetAttr(m, s, bF)
	a = m.M
	g = eX
	goto aU
aV:
	bH = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[355])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[356])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a4, eZ)
	a = m.M
	if af == 0 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		k = af
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
	k = af
K:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[357])))
	e5 = m.Env.PyObject_GetOptionalAttr(m, g, e4, b+64)
	a = m.M
	if e5 != 0 {
		goto aX
	}
	e6 = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < bL {
		goto aY
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = bL + 1
aY:
	e8 = m.G5
	ag = e8
aZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fa = m.G22
	if e9 == fa {
		goto a0
	}
	ah = k
	bR = b + 68
	N = 0
	bS = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	l = Fn9244(m, ah, bR, bS)
	a = m.M
	if N == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	if l != 0 {
		goto a2
	}
	e = g
	f = 386
	goto a
aW:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto N
	}
	e0 = m.G17
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bJ, e1)
	a = m.M
	if e2 != 0 {
		goto a3
	}
	e = g
	f = 386
	goto a
N:
	bK = Fn9237(m, a4)
	a = m.M
	if bK != 0 {
		k = bK
		goto K
	}
	e = g
	f = 386
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aX:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		ag = bM
		goto aZ
	}
	aa = k
	ab = 386
	ac = g
	ad = 0
	goto l
a0:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bN + 1
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	ah = a5
	bR = b + 64
	N = a6
	bS = 3
	goto a1
a2:
	fb = m.G12
	if l == fb {
		goto P
	}
	fc = m.G11
	if l == fc {
		goto P
	}
	fd = m.G5
	if l != fd {
		goto a6
	}
P:
	fe = m.G12
	b1 = base.B2i32(l == fe)
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if b1 == 0 {
		c = g
		goto R
	}
	ff = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[357])))
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b5 == 0 {
		goto a8
	}
	fh = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, g, b4)
	a = m.M
	a7 = fh
a9:
	if a7 != 0 {
		goto ba
	}
	e = g
	f = 387
	goto a
x:
	gf = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[358])))
	gg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dL == 0 {
		goto bb
	}
	gh = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, s, dK)
	a = m.M
	y = gh
bc:
	if y != 0 {
		goto bd
	}
	aa = r
	ab = 390
	ac = c
	ad = 0
	goto l
e:
	if V == 0 {
		aJ = U
		av = W
		aw = d
		B = X
		goto p
	}
	aq = U
	ar = V
	as = W
	at = d
	au = X
	goto F
a6:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a7
	}
	U = 386
	V = l
	W = g
	X = bZ
	goto e
R:
	fj = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[358])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b9 == 0 {
		goto be
	}
	fl = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, b8)
	a = m.M
	j = fl
bf:
	aE = 389
	if j == 0 {
		e = c
		f = aE
		goto a
	}
	fn = m.G12
	if j == fn {
		goto S
	}
	fo = m.G11
	if j == fo {
		goto S
	}
	fp = m.G5
	if j != fp {
		goto bg
	}
S:
	fq = m.G12
	cc = base.B2i32(j == fq)
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if cc == 0 {
		goto U
	}
	cf = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[355])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[356])))
	fs = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a8, fs)
	a = m.M
	if ai == 0 {
		goto bi
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg + 1
	t = ai
V:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fx = m.G22
	if fw == fx {
		goto bj
	}
	aj = t
	cn = b + 68
	O = 0
	co = -2147483646
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	n = Fn9244(m, aj, cn, co)
	a = m.M
	if O == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if n == 0 {
		e = c
		f = aE
		goto a
	}
	fy = m.G12
	if n == fy {
		goto X
	}
	fz = m.G11
	if n == fz {
		goto X
	}
	fA = m.G5
	if n != fA {
		goto bl
	}
X:
	fB = m.G12
	cv = base.B2i32(n == fB)
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if cv != 0 {
		goto U
	}
	cy = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[355])))
	bb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[359])))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bb, fD)
	a = m.M
	if ak == 0 {
		goto bn
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = ak
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz + 1
	r = ak
	goto x
a8:
	fi = m.Env.PyObject_GetAttr(m, g, b4)
	a = m.M
	a7 = fi
	goto a9
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	c = a7
	goto R
be:
	fm = m.Env.PyObject_GetAttr(m, s, b8)
	a = m.M
	j = fm
	goto bf
bg:
	ca = 0
	cb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ca <= cb {
		cc = cb
		goto bh
	}
	U = 389
	V = j
	W = c
	X = ca
	goto e
U:
	cC = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[355])))
	bc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[356])))
	fI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bc, fI)
	a = m.M
	if al == 0 {
		goto bo
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		u = al
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cD + 1
	u = al
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fN = m.G22
	if fM == fN {
		goto bp
	}
	cK = b + 68
	am = u
	P = 0
	cL = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	o = Fn9244(m, am, cK, cL)
	a = m.M
	if P == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cQ = 391
	if o == 0 {
		e = c
		f = cQ
		goto a
	}
	fO = m.G12
	if o == fO {
		goto ac
	}
	fP = m.G11
	if o == fP {
		goto ac
	}
	fQ = m.G5
	if o != fQ {
		goto br
	}
ac:
	fR = m.G12
	cT = base.B2i32(o == fR)
bs:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto ad
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if cT == 0 {
		goto ae
	}
	cW = m.Env.PySequence_Contains(m, a2, c)
	a = m.M
	if cW < 0 {
		e = c
		f = cQ
		goto a
	}
	if cW != 0 {
		goto ae
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[360])))
	v = Fn9222(m, fT)
	a = m.M
	if v != 0 {
		goto bt
	}
	e = c
	f = 392
	goto a
bi:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bu
	}
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, ch, fu)
	a = m.M
	if fv == 0 {
		e = c
		f = aE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	ci = Fn9237(m, a8)
	a = m.M
	if ci == 0 {
		e = c
		f = aE
		goto a
	}
	t = ci
	goto V
bj:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bw:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto af
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	aj = a9
	cn = b + 64
	O = ba
	co = 3
	goto bk
bl:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bm
	}
	U = 389
	V = n
	W = c
	X = ct
	goto e
bn:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ag
	}
	fE = m.G17
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cA, fF)
	a = m.M
	if fG != 0 {
		goto bx
	}
	e = c
	f = 390
	goto a
ag:
	cB = Fn9237(m, bb)
	a = m.M
	if cB != 0 {
		r = cB
		goto x
	}
	e = c
	f = 390
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bo:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ah
	}
	fJ = m.G17
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cE, fK)
	a = m.M
	if fL != 0 {
		goto by
	}
	e = c
	f = 391
	goto a
ah:
	cF = Fn9237(m, bc)
	a = m.M
	if cF != 0 {
		u = cF
		goto aa
	}
	e = c
	f = 391
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bp:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	be = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cG + 1
bz:
	cH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cH + 1
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	cK = b + 64
	am = bd
	P = be
	cL = 3
	goto bq
br:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bs
	}
	ax = o
	ay = 391
	az = cR
	goto m
ae:
	df = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[355])))
	bh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[356])))
	fY = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bh, fY)
	a = m.M
	if an == 0 {
		goto bB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		p = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dg + 1
	p = an
aj:
	dj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[355])))
	bi = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[361])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if ao == 0 {
		goto bC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		S = ao
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk + 1
	S = ao
ak:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f8 = m.G22
	if f7 == f8 {
		goto bD
	}
	dr = b + 68
	ap = p
	ds = -2147483646
	T = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	q = Fn9244(m, ap, dr, ds)
	a = m.M
	if T == 0 {
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	if q != 0 {
		goto bF
	}
	e = c
	f = 393
	goto a
bt:
	fU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fV = m.G22
	if fU == fV {
		goto bG
	}
	c1 = b + 68
	Q = v
	c2 = -2147483647
	aF = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	fW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[362])))
	if x == 0 {
		c9 = Q
		da = aF
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c3 + 1
bJ:
	R = m.Env.PyObject_Vectorcall(m, Q, c1, c2, x)
	a = m.M
	Fn9202(m, aF)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if R != 0 {
		goto bK
	}
	c8 = 0
	c9 = c8
	da = c8
bI:
	U = 392
	V = c9
	W = c
	X = da
	goto e
bG:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cX + 1
bL:
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bM:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto ap
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	c1 = b + 64
	Q = bf
	c2 = 2
	aF = bg
	goto bH
bK:
	aG = m.Env.PyNumber_InPlaceOr(m, d, R)
	a = m.M
	if aG == 0 {
		aa = R
		ab = 392
		ac = c
		ad = 0
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto aq
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		h = aG
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de == 0 {
		bn = d
		bo = aG
		goto u
	}
	h = aG
	goto b
bB:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto ar
	}
	fZ = m.G17
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dh, f0)
	a = m.M
	if f1 != 0 {
		goto bN
	}
	e = c
	f = 393
	goto a
ar:
	di = Fn9237(m, bh)
	a = m.M
	if di != 0 {
		p = di
		goto aj
	}
	e = c
	f = 393
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
as:
	dJ = 0
	aK = dJ
	aL = 393
	aM = p
	aN = dJ
	goto I
bC:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bO
	}
	f4 = m.G17
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dl, f5)
	a = m.M
	if f6 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dm = Fn9237(m, bi)
	a = m.M
	if dm == 0 {
		goto as
	}
	S = dm
	goto ak
bD:
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dn + 1
bP:
	do = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < do {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = do + 1
bQ:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	dr = b + 64
	ap = bj
	ds = 3
	T = bk
	goto bE
bF:
	f9 = m.G12
	if q == f9 {
		goto au
	}
	ga = m.G11
	if q == ga {
		goto au
	}
	gb = m.G5
	if q != gb {
		goto bR
	}
au:
	gc = m.G12
	dB = base.B2i32(q == gc)
bS:
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto av
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if dB != 0 {
		goto bT
	}
	h = d
	goto b
bR:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bS
	}
	U = 393
	V = q
	W = c
	X = dz
	goto e
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dE + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aH = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483646), int32(0))
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto aw
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if aH == 0 {
		e = c
		f = 394
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(dH <= 1073741823) {
		h = d
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dI
	if dI != 0 {
		h = d
		goto b
	}
	bn = aH
	bo = d
	goto u
bb:
	gi = m.Env.PyObject_GetAttr(m, s, dK)
	a = m.M
	y = gi
	goto bc
bd:
	gj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gk = m.G22
	if gj == gk {
		goto bV
	}
	Y = r
	dQ = b + 68
	z = 0
	dR = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	gl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[362])))
	if A == 0 {
		goto aR
	}
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dS + 1
bX:
	Z = m.Env.PyObject_Vectorcall(m, Y, dQ, dR, A)
	a = m.M
	if z == 0 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dT {
		goto B
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dU
	if dU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto az
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if Z != 0 {
		goto bY
	}
	d1 = m.G1
	Fn9234(m, d1+55944, 390, d1+2736)
	a = m.M
	ek = c
	goto H
bV:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dM + 1
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto aA
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	Y = bl
	dQ = b + 64
	z = bm
	dR = 2
	goto bW
bY:
	aI = m.Env.PyNumber_InPlaceOr(m, d, Z)
	a = m.M
	if aI == 0 {
		aq = 390
		ar = Z
		as = c
		at = d
		au = 0
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		h = aI
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 == 0 {
		bn = d
		bo = aI
		goto u
	}
	h = aI
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = ec + 1
	D = c
	E = h
	F = h
	goto d
}

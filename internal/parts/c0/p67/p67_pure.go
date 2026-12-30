//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p66"
	"unsafe"
)

func Fn296(m *base.Module) int32 {
	a := m.M
	var cM, b, f, cN, cO, aP, g, cP, cQ, aQ, h, cR, cS, aR, i, cT int32
	var cU, aS, j, cV, cW, aT, k, cX, cY, aU, l, cZ, c0, aV, n, c1 int32
	var c2, aW, o, c3, c4, aX, p, c5, c6, aY, q, c7, c8, aZ, r, c9 int32
	var da, a0, a1, a2, s, db, dc, a3, t, dd, de, a4, u, df, dg, a5 int32
	var v, dh, di, a6, w, dj, dk, a7, x, dl, dm, a8, y, dn, do, a9 int32
	var z, dp, dq, ba, A, dr, ds, bb, B, dt, du, bc, C, dv, dw, bd int32
	var be, bf, bg, D, dx, dy, bh, bi, bj, bk, E, dz, dA, bl, bm, bn int32
	var bo, F, dB, dC, bp, G, dD, dE, bq, H, dF, dG, br, I, dH, dI int32
	var bs, J, dJ, dK, bt, K, dL, dM, bu, L, dN, dO, bv, N, dP, dQ int32
	var bw, O, dR, dS, bx, P, dT, dU, by, Q, dV, dW, bz, R, dX, dY int32
	var bA, S, dZ, d0, bB, T, d1, d2, bC, U, d3, d4, bD, V, d5, d6 int32
	var bE, W, d7, d8, bF, X, d9, ea, bG, Y, eb, ec, bH, Z, ed, ee int32
	var bI, aa, ef, eg, bJ, ab, eh, ei, bK, ac, ej, ek, bL, ad, el, em int32
	var bM, ae, en, eo, bN, af, ep, eq, bO, ag, er, es, bP, bQ, bR, ah int32
	var et, eu, bS, ai, ev, ew, bT, aj, ex, ey, bU, ak, ez, eA, bV, al int32
	var eB, eC, bW, am, eD, eE, bX, an, eF, eG, bY, ao, eH, eI, bZ, ap int32
	var eJ, eK, b0, c, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, b1 int32
	var b2, fc, b3, e, fd, fe, ff, fg, b4, aq, fh, fi, b5, ar, fj, fk int32
	var b6, as, fl, fm, b7, b8, b9, ca, at, fn, fo, cb, au, fp, fq, cc int32
	var av, fr, fs, cd, aw, ft, fu, ce, cf, cg, ch, ax, fv, fw, ci, ay int32
	var fx, fy, cj, az, fz, fA, ck, aA, fB, fC, cl, aB, fD, fE, cm, cn int32
	var co, cp, aC, fF, fG, cq, aD, fH, fI, cr, aE, fJ, fK, cs, aF, fL int32
	var fM, ct, aG, fN, fO, cu, cv, cw, aH, fP, fQ, cx, cy, cz, cA, aI int32
	var fR, fS, cB, aJ, fT, fU, cC, aK, fV, fW, cD, cE, cF, aL, fX, fY int32
	var cG, d, fZ, f0, f1, f2, f3, f4, cH, aM, f5, f6, cI, aN, f7, f8 int32
	var cJ, aO, f9, ga, cK, cL int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt int64
	cM = m.G0
	b = cM - 192
	m.G0 = b
	f = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	aP = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = aP
	if aP == 0 {
		goto a
	}
	g = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = aQ
	if aQ == 0 {
		goto a
	}
	h = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))) = aR
	if aR == 0 {
		goto a
	}
	i = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	aS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = aS
	if aS == 0 {
		goto a
	}
	j = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	aT = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = aT
	if aT == 0 {
		goto a
	}
	k = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	aU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = aU
	if aU == 0 {
		goto a
	}
	l = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	aV = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = aV
	if aV == 0 {
		goto a
	}
	n = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	aW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = aW
	if aW == 0 {
		goto a
	}
	o = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	aX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = aX
	if aX == 0 {
		goto a
	}
	p = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	aY = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = aY
	if aY == 0 {
		goto a
	}
	q = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	aZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23]))) = aZ
	if aZ == 0 {
		goto a
	}
	r = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	a0 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	gb = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	a2 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[27]))) = a2
	if a2 == 0 {
		goto a
	}
	s = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	a3 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = a3
	if a3 == 0 {
		goto a
	}
	t = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	a4 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31]))) = a4
	if a4 == 0 {
		goto a
	}
	u = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	a5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33]))) = a5
	if a5 == 0 {
		goto a
	}
	v = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	a6 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35]))) = a6
	if a6 == 0 {
		goto a
	}
	w = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	a7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37]))) = a7
	if a7 == 0 {
		goto a
	}
	x = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	a8 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39]))) = a8
	if a8 == 0 {
		goto a
	}
	y = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41]))) = a9
	if a9 == 0 {
		goto a
	}
	z = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	ba = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43]))) = ba
	if ba == 0 {
		goto a
	}
	A = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	bb = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45]))) = bb
	if bb == 0 {
		goto a
	}
	B = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	bc = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48]))) = bc
	if bc == 0 {
		goto a
	}
	C = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	bd = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[50]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	bg = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52]))) = bg
	if bg == 0 {
		goto a
	}
	D = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	bh = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53]))) = bh
	if bh == 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55]))) = bk
	if bk == 0 {
		goto a
	}
	E = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dA
	bl = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56]))) = bl
	if bl == 0 {
		goto a
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	bo = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[58]))) = bo
	if bo == 0 {
		goto a
	}
	F = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	bp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60]))) = bp
	if bp == 0 {
		goto a
	}
	G = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	bq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63]))) = bq
	if bq == 0 {
		goto a
	}
	H = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	br = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65]))) = br
	if br == 0 {
		goto a
	}
	I = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	bs = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68]))) = bs
	if bs == 0 {
		goto a
	}
	J = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	bt = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))) = bt
	if bt == 0 {
		goto a
	}
	K = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	bu = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73]))) = bu
	if bu == 0 {
		goto a
	}
	L = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	bv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[75]))) = bv
	if bv == 0 {
		goto a
	}
	N = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dQ
	bw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78]))) = bw
	if bw == 0 {
		goto a
	}
	O = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80]))) = bx
	if bx == 0 {
		goto a
	}
	P = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	by = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83]))) = by
	if by == 0 {
		goto a
	}
	Q = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85]))) = bz
	if bz == 0 {
		goto a
	}
	R = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	bA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[87]))) = bA
	if bA == 0 {
		goto a
	}
	S = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	bB = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	bC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91]))) = bC
	if bC == 0 {
		goto a
	}
	U = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	bD = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92]))) = bD
	if bD == 0 {
		goto a
	}
	V = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	bE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	bF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[96]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	bG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98]))) = bG
	if bG == 0 {
		goto a
	}
	Y = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99]))) = bH
	if bH == 0 {
		goto a
	}
	Z = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	bI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[101]))) = bI
	if bI == 0 {
		goto a
	}
	aa = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	bJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102]))) = bJ
	if bJ == 0 {
		goto a
	}
	ab = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ei
	bK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104]))) = bK
	if bK == 0 {
		goto a
	}
	ac = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	bL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105]))) = bL
	if bL == 0 {
		goto a
	}
	ad = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	bM = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107]))) = bM
	if bM == 0 {
		goto a
	}
	ae = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eo
	bN = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[108]))) = bN
	if bN == 0 {
		goto a
	}
	af = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	bO = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[110]))) = bO
	if bO == 0 {
		goto a
	}
	ag = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	es = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	bP = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[111]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	gc = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(gc, int64(32))
	bR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[113]))) = bR
	if bR == 0 {
		goto a
	}
	ah = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eu
	bS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[114]))) = bS
	if bS == 0 {
		goto a
	}
	ai = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	bT = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[116]))) = bT
	if bT == 0 {
		goto a
	}
	aj = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117]))) = bU
	if bU == 0 {
		goto a
	}
	ak = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eA
	bV = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119]))) = bV
	if bV == 0 {
		goto a
	}
	al = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[120]))) = bW
	if bW == 0 {
		goto a
	}
	am = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eE
	bX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[123]))) = bX
	if bX == 0 {
		goto a
	}
	an = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eG
	bY = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[124]))) = bY
	if bY == 0 {
		goto a
	}
	ao = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	bZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[126]))) = bZ
	if bZ == 0 {
		goto a
	}
	ap = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	b0 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[127]))) = b0
	if b0 == 0 {
		goto a
	}
	c = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eL
	gd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = gd
	eM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eP
	ge = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ge
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eR
	gf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = gf
	eS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eS
	gg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	eT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eW
	gj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gj
	eX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eY
	gk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gk
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	gl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gm
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fb
	b1 = m.Env.PyTuple_FromArray(m, b, int32(47))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = b1
	if b1 == 0 {
		goto a
	}
	b2 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	b3 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[167]))) = b3
	if b3 == 0 {
		goto a
	}
	e = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	b4 = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172]))) = b4
	if b4 == 0 {
		goto a
	}
	aq = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fi
	b5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[174]))) = b5
	if b5 == 0 {
		goto a
	}
	ar = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk
	b6 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[177]))) = b6
	if b6 == 0 {
		goto a
	}
	as = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fm
	b7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[178]))) = b7
	if b7 == 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ca = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[179]))) = ca
	if ca == 0 {
		goto a
	}
	at = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	cb = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[181]))) = cb
	if cb == 0 {
		goto a
	}
	au = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	cc = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[183]))) = cc
	if cc == 0 {
		goto a
	}
	av = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	cd = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[185]))) = cd
	if cd == 0 {
		goto a
	}
	aw = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	ce = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[188]))) = ce
	if ce == 0 {
		goto a
	}
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	ch = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[189]))) = ch
	if ch == 0 {
		goto a
	}
	ax = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fw
	ci = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[191]))) = ci
	if ci == 0 {
		goto a
	}
	ay = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	cj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[192]))) = cj
	if cj == 0 {
		goto a
	}
	az = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	ck = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[194]))) = ck
	if ck == 0 {
		goto a
	}
	aA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	cl = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[195]))) = cl
	if cl == 0 {
		goto a
	}
	aB = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	cm = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[198]))) = cm
	if cm == 0 {
		goto a
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[199]))) = cp
	if cp == 0 {
		goto a
	}
	aC = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	cq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[202]))) = cq
	if cq == 0 {
		goto a
	}
	aD = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fI
	cr = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[204]))) = cr
	if cr == 0 {
		goto a
	}
	aE = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fK
	cs = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[206]))) = cs
	if cs == 0 {
		goto a
	}
	aF = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	ct = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[207]))) = ct
	if ct == 0 {
		goto a
	}
	aG = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fO
	cu = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[209]))) = cu
	if cu == 0 {
		goto a
	}
	cv = m.G1
	gn = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(gn, int64(32))
	cw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[210]))) = cw
	if cw == 0 {
		goto a
	}
	aH = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	cx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[211]))) = cx
	if cx == 0 {
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	cA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[212]))) = cA
	if cA == 0 {
		goto a
	}
	aI = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	cB = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[214]))) = cB
	if cB == 0 {
		goto a
	}
	aJ = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	cC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[215]))) = cC
	if cC == 0 {
		goto a
	}
	aK = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	cD = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[218]))) = cD
	if cD == 0 {
		goto a
	}
	cE = m.G1
	gp = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(gp, int64(32))
	cF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[219]))) = cF
	if cF == 0 {
		goto a
	}
	aL = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	cG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[220]))) = cG
	if cG == 0 {
		goto a
	}
	d = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f0
	gq = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gt
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f4
	cH = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230]))) = cH
	if cH == 0 {
		goto a
	}
	aM = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f6
	cI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[231]))) = cI
	if cI == 0 {
		goto a
	}
	aN = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f8
	cJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[234]))) = cJ
	if cJ == 0 {
		goto a
	}
	aO = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ga
	cK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[235]))) = cK
	if cK != 0 {
		cL = 0
		goto b
	}
a:
	cL = -1
b:
	m.G0 = b + 192
	return cL
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, ff, e, fg, bm, bn, b2, bo, fh, fi, Y, aS, fj, fk, fl, aT int32
	var b3, B, fm, b4, fn, b5, fo, aU, fp, fq, fr, b6, b7, fs, D, b8 int32
	var ft, b9, fu, ca, fv, fw, Z, cb, bp, cc, cd, ce, aj, k, cf, cg int32
	var ch, ci, cj, fx, fy, ck, bq, fz, cl, cm, fA, fB, fC, fD, fE, fF int32
	var fG, fH, cn, co, fI, b, cp, cq, cr, fJ, fK, cs, fL, fM, ct, cu int32
	var aV, fN, fO, cv, cw, fP, fQ, ak, br, cx, cy, cz, fR, fS, fT, fU int32
	var fV, fW, fX, fY, cA, fZ, bs, f0, ax, cB, cC, f1, f2, f3, cD, C int32
	var f4, f5, bt, bu, cE, cF, cG, cH, al, ay, cI, cJ, d, cK, cL, cM int32
	var cN, cO, f6, cP, f7, cQ, f8, f9, c, ga, cR, gb, cS, gc, gd, f int32
	var aW, ge, cT, cU, gf, gg, gh, cV, gi, cW, cX, cY, gj, bv, am, gk int32
	var gl, gm, an, cZ, c0, bw, q, c1, c2, gn, gp, c3, c4, c5, gq, bx int32
	var aX, c6, j, c7, gr, gs, c8, by, c9, da, db, gt, gu, gv, gw, gx int32
	var gy, gz, gA, r, gB, gC, dc, dd, ao, gD, gE, gF, ap, de, df, dg int32
	var dh, s, di, dj, dk, gG, gH, dl, dm, dn, do, gI, bz, aY, dp, i int32
	var dq, dr, ds, aq, dt, E, du, dv, dw, gJ, gK, aZ, gL, gM, dx, gN int32
	var dy, dz, gO, gP, dA, aa, dB, l, dC, dD, dE, dF, dG, gQ, gR, dH int32
	var bA, gS, dI, dJ, gT, gU, gV, gW, gX, gY, gZ, g0, dK, dL, g1, ab int32
	var dM, dN, dO, bB, bC, bD, ar, dP, g2, bE, bF, a0, dQ, n, dR, dS int32
	var h, g3, g4, g5, dT, g6, dU, dV, dW, g7, g8, dX, o, g9, ha, hb int32
	var dY, dZ, hc, d0, d1, hd, he, hf, d2, hg, d3, d4, hh, hi, hj, hk int32
	var g, d5, d6, d7, d8, d9, hl, hm, as, bG, ea, eb, ec, hn, ho, hp int32
	var hq, hr, hs, ht, hu, ed, ee, hv, at, bH, ef, eg, eh, bI, bJ, au int32
	var p, hw, hx, ei, ej, ek, hy, a1, bK, el, F, em, en, eo, ep, az int32
	var eq, er, bL, es, a2, et, ac, eu, ev, ew, av, ex, ey, bM, ez, a3 int32
	var eA, aA, aB, bN, bO, bP, bQ, a4, a5, a6, a7, a8, a9, eB, eC, aw int32
	var ba, eD, eE, eF, eG, eH, eI, eJ, eK, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, bb, bc, bd, be, aC, bf, bg, bh, bi, bj, eL, eM, G, H int32
	var I, J, K, L, N, O, P, eN, eO, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, t, u, v, w, x, y, z, A, eP, eQ, aL, aM, aN, bk, aO int32
	var aP, aQ, eR, b0, Q, R, S, T, U, V, W, eS, eT, ad, ae, af int32
	var ag, ah, ai, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, X, bl, e4 int32
	var e5, e6, aR int32
	var hz, hA, hB, e7, e8, hC, hD, e9, fa, hE, hF, fb, fc, hG, hH, fd int64
	var fe int64
	var hI, hJ, hK, hL, hM, hN float64
	_, _ = fl, fr
	b1 = 0
	ff = m.G0
	e = ff - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = b1
	fg = m.G1
	hz = *(*int64)(unsafe.Add(a, uint32(fg)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = hz
	if l3 == b1 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto c
	}
	if bm == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 70398
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU + 2478
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU + 98896
	fp = m.G10
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aU+98279, e)
	a = m.M
c:
	e6 = m.G1
	Fn393(m, e6+70379, 3307, e6+1936)
	a = m.M
	aR = 0
k:
	m.G0 = e + 64
	return aR
P:
	if D != 0 {
		goto aH
	}
	b8 = m.G1
	Fn393(m, b8+70379, 3319, b8+1936)
	a = m.M
	X = 0
l:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if bl == 0 {
		aR = X
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e4 {
		aR = X
		goto k
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e5
	if e5 != 0 {
		aR = X
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aR = X
	goto k
aI:
	fs = m.Env.PyObject_GetAttr(m, B, b4)
	a = m.M
	D = fs
	goto P
aJ:
	if Y == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if b7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto c
q:
	fm = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[237])))
	fn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if b5 == 0 {
		goto aI
	}
	fo = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, B, b4)
	a = m.M
	D = fo
	goto P
N:
	if l2 != 1 {
		goto aG
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aT
	B = aT
	goto q
O:
	bo = 0
	fh = m.G1
	fi = Fn529(m, l3, l1+l2<<2, e+56, bo, e+52, l2, bm, fh+70398, bo)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if fi < bo {
		goto aJ
	}
	if l2 != 0 {
		B = Y
		goto q
	}
	if Y != 0 {
		B = Y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aS + 70398
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aS + 2478
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aS + 98896
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aS+98279, e+32)
	a = m.M
	goto c
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b2 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bn
	goto O
aH:
	ft = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[238])))
	fu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if ca == 0 {
		goto aM
	}
	fv = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, B, b9)
	a = m.M
	Z = fv
aN:
	cb = 3319
	bp = 0
	if Z == bp {
		goto Q
	}
	cc = m.Env.PyObject_Size(m, Z)
	a = m.M
	if cc == -1 {
		eC = Z
		goto R
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	aj = m.Env.PyLong_FromSsize_t(m, cc)
	a = m.M
	if aj == 0 {
		goto Q
	}
	k = Fn630(m, D, aj)
	a = m.M
	if k == 0 {
		eC = aj
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	ch = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fx = m.G36
	fy = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[239])))
	if cj != fx {
		goto aO
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bq&1 == 0 {
		goto aP
	}
	fz = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	b = fz
e:
	if b != 0 {
		goto aQ
	}
	en = k
	eo = 0
	ep = 3319
aR:
	az = 0
	t = en
	u = eo
	v = az
	w = az
	x = ep
	y = az
	z = az
	A = az
a:
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eP {
		aL = u
		aM = v
		aN = w
		bk = x
		aO = y
		aP = z
		aQ = A
		goto r
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eQ
	if eQ != 0 {
		aL = u
		aM = v
		aN = w
		bk = x
		aO = y
		aP = z
		aQ = A
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aL = u
	aM = v
	aN = w
	bk = x
	aO = y
	aP = z
	aQ = A
r:
	eR = m.G1
	Fn393(m, eR+70379, bk, eR+1936)
	a = m.M
	b0 = 0
	if aL == b0 {
		ad = aM
		ae = aN
		af = b0
		ag = aO
		ah = aP
		ai = aQ
		goto s
	}
	Q = aL
	R = aM
	S = aN
	T = b0
	U = aO
	V = aP
	W = aQ
f:
	eS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eS {
		ad = R
		ae = S
		af = T
		ag = U
		ah = V
		ai = W
		goto s
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eT
	if eT != 0 {
		ad = R
		ae = S
		af = T
		ag = U
		ah = V
		ai = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ad = R
	ae = S
	af = T
	ag = U
	ah = V
	ai = W
s:
	if ae == 0 {
		goto t
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto t
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	if ai == 0 {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		goto u
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eX
	if eX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	if ag == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eZ
	if eZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e0 {
		goto w
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e1
	if e1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ah == 0 {
		X = af
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e2 {
		X = af
		goto l
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e3
	if e3 != 0 {
		X = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	X = af
	goto l
aM:
	fw = m.Env.PyObject_GetAttr(m, B, b9)
	a = m.M
	Z = fw
	goto aN
m:
	if aD == 0 {
		aL = aE
		aM = aF
		aN = aG
		bk = aH
		aO = aI
		aP = aJ
		aQ = aK
		goto r
	}
	t = aD
	u = aE
	v = aF
	w = aG
	x = aH
	y = aI
	z = aJ
	A = aK
	goto a
d:
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eN {
		aD = G
		aE = H
		aF = J
		aG = K
		aH = L
		aI = N
		aJ = O
		aK = P
		goto m
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	if eO != 0 {
		aD = G
		aE = H
		aF = J
		aG = K
		aH = L
		aI = N
		aJ = O
		aK = P
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aD = G
	aE = H
	aF = J
	aG = K
	aH = L
	aI = N
	aJ = O
	aK = P
	goto m
x:
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eL {
		goto V
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eM
	if eM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	if bd == 0 {
		aD = bb
		aE = bc
		aF = be
		aG = bf
		aH = bg
		aI = bh
		aJ = bi
		aK = bj
		goto m
	}
	G = bb
	H = bc
	I = bd
	J = be
	K = bf
	L = bg
	N = bh
	O = bi
	P = bj
	goto d
y:
	bb = bR
	bc = bS
	bd = 0
	be = bT
	aC = bU
	bf = bV
	bg = bW
	bh = bX
	bi = bY
	bj = bZ
	goto x
W:
	eK = 0
	bR = eK
	bS = eD
	bT = eE
	bU = eF
	bV = eG
	bW = eH
	bX = eI
	bY = eK
	bZ = eJ
	goto y
Q:
	ba = 0
	eD = bp
	eE = ba
	eF = D
	eG = ba
	eH = cb
	eI = ba
	eJ = ba
	goto W
R:
	aw = 0
	bb = aw
	bc = bp
	bd = eC
	be = aw
	aC = D
	bf = aw
	bg = cb
	bh = aw
	bi = aw
	bj = aw
	goto x
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cl != 0 {
		goto aT
	}
	co = cn
aU:
	fI = m.Env.PyLong_FromLong(m, co+-1)
	a = m.M
	b = fI
	goto e
aO:
	fF = m.G35
	if cj != fF {
		goto aV
	}
	hI = *(*float64)(unsafe.Add(a, uint32(k)+8))
	fG = m.Env.PyFloat_FromDouble(m, base.F64_add(hI, float64(-1)))
	a = m.M
	b = fG
	goto e
aP:
	cl = bq & 2
	cm = int32(uint32(bq) >> 3)
	if cm == 1 {
		goto aS
	}
	if cm != 2 {
		goto aW
	}
	hA = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	hB = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	e7 = hA<<30 | hB
	if cl != 0 {
		goto aX
	}
	e8 = e7
aY:
	fA = m.Env.PyLong_FromLongLong(m, e8+-1)
	a = m.M
	b = fA
	goto e
aW:
	fB = m.G36
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+48))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fE = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, k, ck)
	a = m.M
	b = fE
	goto e
aX:
	e8 = 0 - e7
	goto aY
aV:
	fH = m.Env.PyNumber_Subtract(m, k, ck)
	a = m.M
	b = fH
	goto e
aT:
	co = 0 - cn
	goto aU
n:
	eB = m.G1
	Fn393(m, eB+70379, a4, eB+1936)
	a = m.M
	Q = b
	R = a5
	S = a6
	T = cr
	U = a7
	V = a8
	W = a9
	goto f
z:
	bQ = 0
	a4 = bN
	a5 = bQ
	a6 = bO
	a7 = bQ
	a8 = bQ
	a9 = bP
	goto n
g:
	bN = aA
	bO = aB
	bP = 0
	goto z
X:
	aA = eA
	aB = 0
	goto g
aZ:
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto Y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	bM = 0
	ez = m.Env.PyLong_FromSsize_t(m, eu+-1)
	a = m.M
	if ez == bM {
		goto a0
	}
	a3 = 0
	Q = b
	R = a3
	S = bM
	T = ez
	U = a3
	V = a3
	W = a3
	goto f
Z:
	av = 0
	G = av
	H = b
	I = ev
	J = av
	K = av
	L = ew
	N = av
	O = av
	P = av
	goto d
A:
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if eu != -1 {
		goto aZ
	}
	ev = ac
	ew = 3322
	goto Z
aa:
	aA = 3325
	aB = et
	goto g
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	bL = 0
	es = m.Env.PyLong_FromSsize_t(m, em+-1)
	a = m.M
	if es == bL {
		et = bL
		goto aa
	}
	a2 = 0
	Q = b
	R = a2
	S = bL
	T = es
	U = a2
	V = a2
	W = a2
	goto f
aQ:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	cr = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[239])))
	cs = Fn600(m, b, fK)
	a = m.M
	if !(cr <= cs) {
		eA = 3320
		goto X
	}
	if cs == 0 {
		goto a2
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fM = m.G17
	if fL != fM {
		goto a3
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ct {
		ac = b
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ct + 1
	ac = b
	goto A
a2:
	aV = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[240])))
	cv = Fn563(m, b, fO)
	a = m.M
	if aV <= cv {
		goto a4
	}
	aA = 3323
	aB = aV
	goto g
a3:
	cu = m.Env.PyObject_Str(m, b)
	a = m.M
	if cu != 0 {
		ac = cu
		goto A
	}
	eA = 3322
	goto X
a4:
	if cv == 0 {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fP = m.G36
	fQ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[241])))
	if cw != fP {
		goto a6
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br&1 == 0 {
		goto a7
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		p = ak
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx + 1
	p = ak
ad:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G17
	if hw != hx {
		goto a8
	}
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if ei <= 1073741823 {
		goto a9
	}
	F = p
B:
	em = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if em != -1 {
		goto a1
	}
	en = F
	eo = b
	ep = 3325
	goto aR
h:
	if au == 0 {
		et = aV
		goto aa
	}
	p = au
	goto ad
ae:
	aA = 3326
	aB = aV
	goto g
C:
	a4 = bI
	a5 = bJ
	a6 = d
	a7 = f
	a8 = 0
	a9 = c
	goto n
af:
	eD = b
	eE = 0
	eF = eh
	eG = d
	eH = 3330
	eI = f
	eJ = c
	goto W
o:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dR == -1 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dS == -1 {
		goto D
	}
	h = m.Env.PyLong_FromSsize_t(m, dR-dS)
	a = m.M
	if h == 0 {
		goto D
	}
	g3 = m.G5
	if j == g3 {
		goto ag
	}
	g4 = m.G5
	if n == g4 {
		goto ag
	}
	g5 = m.G30
	if j == n {
		o = g5
		goto E
	}
	dT = m.Env.PyUnicode_Compare(m, j, n)
	a = m.M
	if dT != -1 {
		goto ah
	}
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto ah
	}
	dW = 0
ba:
	bR = dW
	bS = b
	bT = j
	bU = h
	bV = d
	bW = 3332
	bX = f
	bY = n
	bZ = c
	goto y
ai:
	if 1073741823 < bF {
		n = a0
		goto o
	}
	dQ = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ
	if dQ != 0 {
		n = a0
		goto o
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	n = a0
	goto o
F:
	dP = m.Env.PyObject_Str(m, ar)
	a = m.M
	if dP != 0 {
		goto bb
	}
	t = ar
	u = b
	v = j
	w = d
	x = 3331
	y = f
	z = bw
	A = c
	goto a
G:
	a4 = bB
	a5 = bC
	a6 = d
	a7 = f
	a8 = bD
	a9 = c
	goto n
bc:
	ao = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if ao != 0 {
		goto bd
	}
	bI = 3334
	bJ = 0
	goto C
aj:
	am = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if am != 0 {
		goto be
	}
	bI = 3330
	bJ = 0
	goto C
H:
	if bv == 0 {
		goto bc
	}
	goto aj
bf:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cy != 0 {
		goto bg
	}
	cY = 0 - cX
bh:
	gj = m.Env.PyLong_FromLong(m, cY+-1)
	a = m.M
	au = gj
	goto h
a5:
	cA = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[242])))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[243])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bs, f0)
	a = m.M
	if ax == 0 {
		goto bi
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cB {
		C = ax
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cB + 1
	C = ax
ak:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f5 = m.G43
	if f4 == f5 {
		goto bj
	}
	al = 0
	ay = C
	cI = e + 60
	cJ = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = al
	d = Fn404(m, ay, cI, cJ)
	a = m.M
	if al == 0 {
		goto I
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	cM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cM {
		goto al
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN
	if cN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
al:
	cO = 0
	if d != 0 {
		goto bl
	}
	bN = 3326
	bO = 0
	bP = cO
	goto z
a6:
	fW = m.G35
	if cw != fW {
		goto bm
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	fX = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(-1), hJ))
	a = m.M
	au = fX
	goto h
a7:
	cy = br & 2
	cz = int32(uint32(br) >> 3)
	if cz == 1 {
		goto bf
	}
	if cz != 2 {
		goto bn
	}
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	hD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	e9 = hC<<30 | hD
	if cy != 0 {
		goto bo
	}
	fa = 0 - e9
bp:
	fR = m.Env.PyLong_FromLongLong(m, fa+-1)
	a = m.M
	au = fR
	goto h
bn:
	fS = m.G36
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+48))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fV = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ak, b)
	a = m.M
	au = fV
	goto h
bo:
	fa = e9
	goto bp
bm:
	fY = m.Env.PyNumber_Subtract(m, ak, b)
	a = m.M
	au = fY
	goto h
bi:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bq
	}
	f1 = m.G11
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, cC, f2)
	a = m.M
	if f3 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cD = Fn415(m, bs)
	a = m.M
	if cD == 0 {
		goto ae
	}
	C = cD
	goto ak
bj:
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cE {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cE + 1
br:
	cF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cF + 1
bs:
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto am
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	al = bu
	ay = bt
	cI = e + 56
	cJ = 2
	goto bk
bl:
	f6 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[244])))
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cQ == 0 {
		goto bt
	}
	f8 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	c = f8
bu:
	if c != 0 {
		goto bv
	}
	bN = 3327
	bO = d
	bP = cO
	goto z
bt:
	f9 = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	c = f9
	goto bu
bv:
	ga = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[245])))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cS == 0 {
		goto bw
	}
	gc = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	f = gc
bx:
	if f != 0 {
		goto by
	}
	aW = 0
	t = c
	u = b
	v = aW
	w = d
	x = 3327
	y = aW
	z = aW
	A = aW
	goto a
bw:
	gd = m.Env.PyObject_GetAttr(m, d, cR)
	a = m.M
	f = gd
	goto bx
by:
	ge = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[246])))
	if b == cT {
		goto aj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = m.G36
	if cU == gf {
		gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bv = gg & 1
		goto H
	}
	gh = m.G35
	if cU == gh {
		hK = *(*float64)(unsafe.Add(a, uint32(b)+8))
		bv = base.F64_eq(hK, float64(0))
		goto H
	}
	cV = 0
	gi = m.Env.PyObject_RichCompare(m, b, cT, int32(2))
	a = m.M
	cW = Fn428(m, gi)
	a = m.M
	if cV <= cW {
		bv = cW
		goto H
	}
	bI = 3328
	bJ = cV
	goto C
bg:
	cY = cX
	goto bh
be:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[247])))
	gm = m.G5
	an = m.Env.PyNumber_Power(m, gl, am, gm)
	a = m.M
	if an == 0 {
		eh = am
		goto af
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto an
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	bw = 0
	q = Fn399(m, c, an, bw)
	a = m.M
	if q == 0 {
		t = an
		u = b
		v = 0
		w = d
		x = 3330
		y = f
		z = bw
		A = c
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto ao
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	gn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gp = m.G17
	if gn != gp {
		goto bz
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c3 <= 1073741823 {
		goto bA
	}
	j = q
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = m.G36
	gs = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[248])))
	if c7 != gr {
		goto bB
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by&1 == 0 {
		goto bC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		ar = c
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	ar = c
	goto F
ap:
	if 1073741823 < bx {
		j = aX
		goto J
	}
	c6 = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		j = aX
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = aX
	goto J
bz:
	c5 = m.Env.PyObject_Str(m, q)
	a = m.M
	if c5 == 0 {
		eh = q
		goto af
	}
	gq = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = gq
	aX = c5
	goto ap
bA:
	c4 = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	bx = c4
	aX = q
	goto ap
p:
	if r != 0 {
		goto bD
	}
	bB = 3331
	bC = j
	bD = 0
	goto G
bB:
	gy = m.G35
	if c7 != gy {
		goto bE
	}
	hL = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gz = m.Env.PyFloat_FromDouble(m, base.F64_mul(hL, float64(231)))
	a = m.M
	r = gz
	goto p
bC:
	if by&-8 != 8 {
		goto bF
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by&2 != 0 {
		goto bG
	}
	db = da
bH:
	gt = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(db)*231)
	a = m.M
	r = gt
	goto p
bF:
	gu = m.G36
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+48))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	gx = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c8, c)
	a = m.M
	r = gx
	goto p
bG:
	db = 0 - da
	goto bH
bE:
	gA = m.Env.PyNumber_Multiply(m, c8, c)
	a = m.M
	r = gA
	goto p
bD:
	gB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gC = m.G17
	if gB != gC {
		ar = r
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(dc <= 1073741823) {
		n = r
		goto o
	}
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	bE = r
	bF = dd
	a0 = r
	goto ai
bd:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[247])))
	gF = m.G5
	ap = m.Env.PyNumber_Power(m, gE, ao, gF)
	a = m.M
	if ap == 0 {
		de = 0
		t = ao
		u = b
		v = de
		w = d
		x = 3334
		y = f
		z = de
		A = c
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	dh = 0
	s = Fn399(m, ap, c, dh)
	a = m.M
	if s == 0 {
		di = 0
		G = dh
		H = b
		I = ap
		J = di
		K = d
		L = 3334
		N = f
		O = di
		P = c
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	gG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gH = m.G17
	if gG != gH {
		goto bI
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if dl <= 1073741823 {
		goto bJ
	}
	i = s
K:
	dq = 3335
	dr = 0
	ds = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ds == -1 {
		bB = dq
		bC = i
		bD = dr
		goto G
	}
	aq = m.Env.PyLong_FromSsize_t(m, ds)
	a = m.M
	if aq == 0 {
		bB = dq
		bC = i
		bD = dr
		goto G
	}
	dt = 3335
	E = Fn649(m, aq, f)
	a = m.M
	if E != 0 {
		goto bK
	}
	du = 0
	G = du
	H = b
	I = aq
	J = i
	K = d
	L = dt
	N = f
	O = du
	P = c
	goto d
as:
	if 1073741823 < bz {
		i = aY
		goto K
	}
	dp = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		i = aY
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = aY
	goto K
bI:
	dn = m.Env.PyObject_Str(m, s)
	a = m.M
	if dn != 0 {
		goto bL
	}
	do = 0
	t = s
	u = b
	v = do
	w = d
	x = 3334
	y = f
	z = do
	A = c
	goto a
bJ:
	dm = dl + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	bz = dm
	aY = s
	goto as
bL:
	gI = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = gI
	aY = dn
	goto as
bK:
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	gJ = m.G5
	gK = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[249])))
	if i == gJ {
		goto au
	}
	gL = m.G5
	if aZ == gL {
		goto au
	}
	gM = m.G30
	if i == aZ {
		aa = gM
		goto L
	}
	dx = m.Env.PyUnicode_Compare(m, i, aZ)
	a = m.M
	if dx != -1 {
		goto av
	}
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN == 0 {
		goto av
	}
	t = E
	u = b
	v = i
	w = d
	x = 3335
	y = f
	z = 0
	A = c
	goto a
L:
	dB = 0
	l = Fn399(m, E, aa, dB)
	a = m.M
	if l != 0 {
		goto bM
	}
	G = E
	H = b
	I = aa
	J = i
	K = d
	L = dt
	N = f
	O = dB
	P = c
	goto d
av:
	gO = m.G30
	gP = m.G31
	if dx < 0 {
		goto bN
	}
	dA = gO
bO:
	aa = dA
	goto L
au:
	dy = 0
	dz = m.Env.PyObject_RichCompare(m, i, aZ, dy)
	a = m.M
	if dz != 0 {
		aa = dz
		goto L
	}
	t = E
	u = b
	v = i
	w = d
	x = 3335
	y = f
	z = dy
	A = c
	goto a
bN:
	dA = gP
	goto bO
bM:
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dE {
		goto ax
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dF
	if dF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ax:
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gQ = m.G36
	gR = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[239])))
	if dG != gQ {
		goto bP
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bA&1 == 0 {
		goto bQ
	}
	gS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ab = gS
i:
	if ab != 0 {
		goto bR
	}
	dM = 0
	bR = dM
	bS = b
	bT = i
	bU = l
	bV = d
	bW = 3335
	bX = f
	bY = dM
	bZ = c
	goto y
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dI != 0 {
		goto bT
	}
	dL = dK
bU:
	g1 = m.Env.PyLong_FromLong(m, dL+-1)
	a = m.M
	ab = g1
	goto i
bP:
	gY = m.G35
	if dG != gY {
		goto bV
	}
	hM = *(*float64)(unsafe.Add(a, uint32(l)+8))
	gZ = m.Env.PyFloat_FromDouble(m, base.F64_add(hM, float64(-1)))
	a = m.M
	ab = gZ
	goto i
bQ:
	dI = bA & 2
	dJ = int32(uint32(bA) >> 3)
	if dJ == 1 {
		goto bS
	}
	if dJ != 2 {
		goto bW
	}
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	fb = hE<<30 | hF
	if dI != 0 {
		goto bX
	}
	fc = fb
bY:
	gT = m.Env.PyLong_FromLongLong(m, fc+-1)
	a = m.M
	ab = gT
	goto i
bW:
	gU = m.G36
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	gX = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, l, dH)
	a = m.M
	ab = gX
	goto i
bX:
	fc = 0 - fb
	goto bY
bV:
	g0 = m.Env.PyNumber_Subtract(m, l, dH)
	a = m.M
	ab = g0
	goto i
bT:
	dL = 0 - dK
	goto bU
bR:
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	Q = b
	R = i
	S = d
	T = ab
	U = f
	V = 0
	W = c
	goto f
bb:
	g2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = ar
	bF = g2
	a0 = dP
	goto ai
D:
	a4 = 3332
	a5 = j
	a6 = d
	a7 = f
	a8 = n
	a9 = c
	goto n
E:
	g9 = m.G5
	if h == g9 {
		goto bZ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hb = m.G36
	if ha != hb {
		goto M
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dY) {
		goto b0
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(dZ) {
		goto az
	}
	hc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d0 = hc * (1 - dZ&3)
	if d0 != 0 {
		goto b1
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d1 + 1
	g = h
b:
	if g != 0 {
		goto b2
	}
	bb = o
	bc = b
	bd = 0
	be = j
	aC = h
	bf = d
	bg = 3332
	bh = f
	bi = n
	bj = c
	goto x
ah:
	g7 = m.G30
	g8 = m.G31
	if dT < 0 {
		goto b3
	}
	dX = g7
b4:
	o = dX
	goto E
ag:
	dU = 0
	dV = m.Env.PyObject_RichCompare(m, j, n, dU)
	a = m.M
	if dV != 0 {
		o = dV
		goto E
	}
	dW = dU
	goto ba
b3:
	dX = g8
	goto b4
bZ:
	hj = m.G5
	hk = m.Env.PyNumber_Subtract(m, hj, o)
	a = m.M
	g = hk
	goto b
M:
	hi = Fn426(m, h, o, 0)
	a = m.M
	g = hi
	goto b
az:
	hg = m.G36
	d3 = *(*int32)(unsafe.Add(a, uint32(hg)+48))
	if d3 == 0 {
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto M
	}
	hh = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, h, o)
	a = m.M
	g = hh
	goto b
b0:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if hf&1 == 0 {
		goto az
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d2 + 1
	g = h
	goto b
b1:
	hd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	he = m.Env.PyLong_FromSsize_t(m, hd*(1-dY&3)-d0)
	a = m.M
	g = he
	goto b
b2:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d5 {
		goto aA
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d6
	if d6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aA:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto aB
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hl = m.G36
	hm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[250])))
	if d9 != hl {
		goto b5
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bG&1 == 0 {
		goto b6
	}
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		bH = as
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ea + 1
	bH = as
aC:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	Q = b
	R = j
	S = d
	T = bH
	U = f
	V = n
	W = c
	goto f
j:
	if at != 0 {
		bH = at
		goto aC
	}
	G = 0
	H = b
	I = g
	J = j
	K = d
	L = 3332
	N = f
	O = n
	P = c
	goto d
b7:
	ed = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eb != 0 {
		goto b8
	}
	ee = ed
b9:
	hv = m.Env.PyLong_FromLong(m, ee+2)
	a = m.M
	at = hv
	goto j
b5:
	hs = m.G35
	if d9 != hs {
		goto ca
	}
	hN = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ht = m.Env.PyFloat_FromDouble(m, base.F64_add(hN, float64(2)))
	a = m.M
	at = ht
	goto j
b6:
	eb = bG & 2
	ec = int32(uint32(bG) >> 3)
	if ec == 1 {
		goto b7
	}
	if ec != 2 {
		goto cb
	}
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hH = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fd = hG<<30 | hH
	if eb != 0 {
		goto cc
	}
	fe = fd
cd:
	hn = m.Env.PyLong_FromLongLong(m, fe+2)
	a = m.M
	at = hn
	goto j
cb:
	ho = m.G36
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+48))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	at = hr
	goto j
cc:
	fe = 0 - fd
	goto cd
ca:
	hu = m.Env.PyNumber_Add(m, g, as)
	a = m.M
	at = hu
	goto j
b8:
	ee = 0 - ed
	goto b9
aE:
	if 1073741823 < bK {
		F = a1
		goto B
	}
	el = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = el
	if el != 0 {
		F = a1
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = a1
	goto B
a8:
	ek = m.Env.PyObject_Str(m, p)
	a = m.M
	if ek != 0 {
		goto ce
	}
	ev = p
	ew = 3325
	goto Z
a9:
	ej = ei + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	a1 = p
	bK = ej
	goto aE
ce:
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = ek
	bK = hy
	goto aE
a0:
	aA = 3322
	aB = bM
	goto g
}
func Fn2326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d3, b, c, d4, d5, bf, d6, d7, d8, d9, bg, aR, ea, bh, eb int32
	var ec, B, bi, bj, ed, ac, ee, bk, K, ef, eg, eh, aS, u, bl, ei int32
	var ej, ek, bm, C, bn, bo, aT, el, em, L, bp, bq, br, ad, aU, bs int32
	var bt, en, bu, eo, bv, ep, eq, D, bw, bx, er, by, es, N, et, ae int32
	var eu, ev, ew, bz, i, bA, ex, ey, ez, bB, E, af, bC, ag, eA, eB int32
	var O, bD, bE, aV, aW, bF, bG, v, bH, bI, eC, eD, P, bJ, bK, bL int32
	var bM, eE, bN, aX, eF, bO, eG, eH, h, bP, bQ, bR, eI, eJ, n, bS int32
	var aY, bT, bU, bV, bW, eK, bX, aZ, eL, bY, eM, eN, bZ, b0, b1, eO int32
	var a0, o, eP, b2, Q, b3, ah, b4, eQ, b5, a1, a2, eR, b6, a3, eS int32
	var b7, eT, eU, F, b8, b9, ca, a4, cb, cc, ai, cd, ce, cf, eV, eW int32
	var w, eX, eY, R, G, cg, H, ch, S, aj, ci, eZ, e0, p, e1, cj int32
	var e2, ck, e3, e4, I, cl, cm, e5, cn, co, ak, cp, al, cq, a5, e6 int32
	var e7, am, cr, cs, an, ct, a6, e8, e9, ao, cu, cv, ap, cw, a7, fa int32
	var fb, T, cx, cy, cz, a8, cA, cB, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, cC, cD, fl, cE, fm, fn, aq, q, cF, cG, cH, fo, fp, fq, fr int32
	var fs, ft, fu, cI, x, U, V, cJ, fv, fw, ar, cK, cL, cM, cN, as int32
	var at, au, cO, cP, W, X, Y, Z, av, aw, y, z, cQ, ax, fx, ay int32
	var az, cR, cS, cT, cU, cV, cW, g, A, aA, cX, cY, cZ, c0, c1, aB int32
	var c2, c3, c4, aC, c5, c6, c7, j, a9, fy, c8, c9, da, ba, db, aa int32
	var dc, bb, dd, k, l, de, fz, df, bc, fA, dg, fB, fC, fD, fE, dh int32
	var di, r, dj, dk, dl, dm, dn, do, aD, dp, dq, aE, dr, ds, aF, aG int32
	var dt, du, dv, dw, dx, dy, dz, dA, J, aH, aI, fF, fG, aJ, dB, dC int32
	var dD, dE, dF, dG, ab, dH, dI, aK, dJ, dK, aL, dL, dM, fH, dN, bd int32
	var fI, dO, fJ, fK, fL, fM, dP, dQ, dR, fN, dS, dT, aM, aN, dU, dV int32
	var d, e, aO, dW, dX, s, t, aP, dY, dZ, fO, d0, aQ, fP, d1, d2 int32
	var be int64
	_, _ = fw, fG
	f = 0
	d3 = m.G0
	b = d3 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d4 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		d1 = b
		d2 = f
	}
aj:
	m.G0 = d1 + 80
	return d2
g:
	fP = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	d1 = aQ
	d2 = fP
	goto aj
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	aQ = b
	goto g
b:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP == 0 {
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dY {
		goto h
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dZ
	if dZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
h:
	fO = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if fO == 0 {
		goto e
	}
	d0 = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, d0+31639, t, d0+1003)
	a = m.M
	goto e
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO == 0 {
		s = d
		t = e
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dW {
		s = d
		t = e
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dX
	if dX != 0 {
		s = d
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	s = d
	t = e
	goto b
J:
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		d = l1
		e = aN
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dV
	if dV != 0 {
		d = l1
		e = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	d = l1
	e = aN
	goto a
K:
	if ab == 0 {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dH {
		goto i
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI
	if dI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aK == 0 {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dJ {
		goto j
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dK
	if dK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dL {
		goto k
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dM
	if dM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	fH = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[251])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(fI)+76))
	if dO == 0 {
		goto ak
	}
	fJ = m.G5
	fK = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, bd, dN, fJ)
	a = m.M
	dP = fK
al:
	if dP < 0 {
		goto am
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < dR {
		goto e
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = dR + 1
	goto e
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fx
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ax == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	if az == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if ay == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == A {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	if y == cZ {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aB == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC == c4 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	j = *(*int32)(unsafe.Add(a, uint32(c7)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c7))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	if j == a9 {
		goto an
	}
	fy = m.G5
	if j != fy {
		goto ao
	}
an:
	c8 = 0
	if j == c8 {
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto s
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	dd = 0
	k = dd
	l = dd
	de = c8
ap:
	Fn1959(m, g, b+40, b+44, b+48)
	a = m.M
	fz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[251])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fA)+76))
	if dg == 0 {
		goto aq
	}
	fB = m.G5
	fC = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, bc, df, fB)
	a = m.M
	dh = fC
ar:
	di = *(*int32)(unsafe.Add(a, uint32(g)+92))
	r = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = de
	if -1 < dh {
		goto as
	}
	if r == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if l == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto w
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aE == 0 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dr {
		goto x
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ds
	if ds != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	aF = 391
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aG == 0 {
		d = g
		e = aF
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dt {
		d = g
		e = aF
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = du
	if du != 0 {
		d = g
		e = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = g
	e = aF
	goto a
c:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = av
	*(*int32)(unsafe.Add(a, uint32(Z))) = av
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	aw = W
	y = av
	z = 389
	goto f
L:
	cJ = m.Env.PyThreadState_Get(m)
	a = m.M
	if U == 0 {
		goto M
	}
	fv = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if fv == x {
		goto M
	}
	fw = m.Env.PyException_SetTraceback(m, U, x)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(cJ)+88))
	*(*int32)(unsafe.Add(a, uint32(cJ)+88)) = U
	if ar == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cK {
		goto y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cL
	if cL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if V == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	as = b + 72
	at = b + 52
	au = b + 68
	if x == 0 {
		W = l1
		X = as
		Y = at
		Z = au
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		W = l1
		X = as
		Y = at
		Z = au
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		W = l1
		X = as
		Y = at
		Z = au
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	W = l1
	X = as
	Y = at
	Z = au
	goto c
at:
	if 1073741823 < af {
		d = l1
		e = N
		goto a
	}
	cI = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		d = l1
		e = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = l1
	e = N
	goto a
d:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn1910(m, q)
	a = m.M
	cF = b + 24
	cG = b + 20
	cH = b + 16
	Fn2327(m, aq, cF, cG, cH)
	a = m.M
	Fn1959(m, aq, b+36, b+32, b+28)
	a = m.M
	fo = m.Env.PyThreadState_Get(m)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2003(m, fo, fp, fq, fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1960(m, aq, fs, ft, fu)
	a = m.M
	Fn1910(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	Fn1910(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn1910(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	W = aq
	X = cH
	Y = cG
	Z = cF
	goto c
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = be
	fl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = be
	fm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	if l2 != 0 {
		x = cD
		U = cE
		V = cC
		goto L
	}
	goto d
A:
	w = 0
	Fn1910(m, w)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1910(m, eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1910(m, eY)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	if R == w {
		S = w
		aj = w
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg + 1
au:
	H = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	if H != 0 {
		goto av
	}
	S = G
	aj = 0
B:
	ci = 383
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[252])))
	p = Fn1962(m, e0)
	a = m.M
	if p != 0 {
		goto aw
	}
	aw = l1
	y = 0
	z = ci
	goto f
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eV
	if l2 != 0 {
		ab = cf
		goto K
	}
	goto A
ag:
	d5 = m.G5
	if l2 == d5 {
		goto ax
	}
	bf = 371
	if l2 == 0 {
		d = l1
		e = bf
		goto a
	}
	d6 = m.G1
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+64609)
	a = m.M
	d = l1
	e = bf
	goto a
ax:
	d9 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[251])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bh == 0 {
		goto ay
	}
	eb = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, aR, bg)
	a = m.M
	B = eb
az:
	if B != 0 {
		goto aA
	}
	d = l1
	e = 372
	goto a
ay:
	ec = m.Env.PyObject_GetAttr(m, aR, bg)
	a = m.M
	B = ec
	goto az
aA:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ed = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == ed {
		goto aB
	}
	ee = m.G1
	bk = 374
	K = m.Env.PyObject_Repr(m, ac)
	a = m.M
	if K == 0 {
		s = l1
		t = bk
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[253])))
	eg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eh = m.G17
	if eg != eh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	u = K
aD:
	bl = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	ek = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	C = Fn2311(m, b+56, 3, ek+51, bm<<25>>31+int32(uint32(bm)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	if C != 0 {
		goto aE
	}
	d = l1
	e = 374
	goto a
aB:
	en = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[256])))
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bv == 0 {
		goto aF
	}
	ep = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, ac, bu)
	a = m.M
	D = ep
aG:
	if D != 0 {
		goto aH
	}
	d = l1
	e = 375
	goto a
aC:
	aS = Fn2310(m, K, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	if aS == 0 {
		s = l1
		t = bk
		goto b
	}
	u = aS
	goto aD
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	el = m.G6
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	L = Fn1968(m, em, b+12, -2147483647, aT)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	ad = 373
	if L == br {
		d = l1
		e = ad
		goto a
	}
	aU = 0
	Fn2007(m, L, aU, aU, aU)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bs {
		d = l1
		e = ad
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bt
	if bt != 0 {
		d = l1
		e = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = l1
	e = ad
	goto a
aF:
	eq = m.Env.PyObject_GetAttr(m, ac, bu)
	a = m.M
	D = eq
	goto aG
aH:
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	er = m.G5
	if D != er {
		goto aI
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	es = m.G1
	N = 376
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = m.Env.PyObject_Repr(m, et)
	a = m.M
	if ae == by {
		d = l1
		e = N
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[253])))
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ew = m.G17
	if ev == ew {
		i = ae
		goto aJ
	}
	bz = Fn2310(m, ae, eu)
	a = m.M
	if bz == 0 {
		d = l1
		e = N
		goto a
	}
	i = bz
aJ:
	bA = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	E = Fn2311(m, b+56, 3, ez+17, bB<<25>>31+int32(uint32(bB)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if E == 0 {
		goto at
	}
	if 1073741823 < af {
		goto R
	}
	bC = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	eA = m.G6
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	O = Fn1968(m, eB, b+12, -2147483647, ag)
	a = m.M
	Fn1910(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto S
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if O != 0 {
		goto aK
	}
	s = l1
	t = 376
	goto b
aI:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bH + 1
aL:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	P = m.Env.PyObject_VectorcallMethod(m, eD, b+56, int32(-2147483647), bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if P != 0 {
		goto aM
	}
	s = l1
	t = 378
	goto b
aK:
	aV = 0
	Fn2007(m, O, aV, aV, aV)
	a = m.M
	aW = 376
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		d = l1
		e = aW
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		d = l1
		e = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = l1
	e = aW
	goto a
aM:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	eE = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[259])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bO == 0 {
		goto aN
	}
	eG = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, aX, bN)
	a = m.M
	h = eG
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	bP = 379
	if h == 0 {
		d = l1
		e = bP
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ + 1
aP:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	n = m.Env.PyObject_VectorcallMethod(m, eJ, b+56, int32(-2147483647), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if bS < 1073741824 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
C:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	if n == bW {
		d = l1
		e = bP
		goto a
	}
	eK = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[251])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if bY == 0 {
		goto aR
	}
	eM = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, aZ, bX, n)
	a = m.M
	bZ = eM
aS:
	if 0 <= bZ {
		goto aT
	}
	aM = n
	aN = 379
	goto J
aN:
	eH = m.Env.PyObject_GetAttr(m, aX, bN)
	a = m.M
	h = eH
	goto aO
aQ:
	aY = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bU = aY
aV:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto C
aU:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT
	goto aV
aR:
	eN = m.Env.PyObject_SetAttr(m, aZ, bX, n)
	a = m.M
	bZ = eN
	goto aS
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a0 = eO
aW:
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	if o == 0 {
		goto aX
	}
	eP = m.G5
	if o != eP {
		goto aY
	}
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if b2 != 0 {
		a0 = b2
		goto aW
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	b5 = Q
	a1 = Q
	a2 = Q
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	eR = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[251])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b7 == 0 {
		goto a0
	}
	eT = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, a3, b6)
	a = m.M
	F = eT
a1:
	if F == 0 {
		goto A
	}
	b8 = Fn2298(m, l0, F, b+76)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if b8 == 1 {
		goto a2
	}
	if b8 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cb {
		goto X
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cc
	if cc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ab = a1
	goto K
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b3 + 1
a3:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b4 + 1
a4:
	eQ = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	b5 = o
	a1 = ah
	a2 = eQ
	goto aZ
a0:
	eU = m.Env.PyObject_GetAttr(m, a3, b6)
	a = m.M
	F = eU
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto D
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aQ = b
	goto g
av:
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ch {
		S = G
		aj = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ch + 1
	S = G
	aj = H
	goto B
aw:
	e1 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[261])))
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if ck == 0 {
		goto a5
	}
	e3 = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, p, cj)
	a = m.M
	I = e3
a6:
	if I == 0 {
		aw = l1
		y = p
		z = ci
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	e5 = Fn2008(m, S, I)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	Fn2003(m, l1, S, R, aj)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if e5 != 0 {
		goto a7
	}
	aw = l1
	y = ak
	z = 382
	goto f
a5:
	e4 = m.Env.PyObject_GetAttr(m, p, cj)
	a = m.M
	I = e4
	goto a6
a7:
	cp = m.G1
	Fn1958(m, cp+31612, 382, cp+1003)
	a = m.M
	Fn1959(m, l1, b+68, b+52, b+72)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cq + 1
a8:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[262])))
	am = m.Env.PyObject_VectorcallMethod(m, e7, b+56, int32(-2147483647), a5)
	a = m.M
	Fn1910(m, al)
	a = m.M
	if am == a5 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ct + 1
a9:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[263])))
	ao = m.Env.PyObject_VectorcallMethod(m, e9, b+56, int32(-2147483647), a6)
	a = m.M
	Fn1910(m, an)
	a = m.M
	if ao == a6 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cw {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cw + 1
ba:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[264])))
	T = m.Env.PyObject_VectorcallMethod(m, fb, b+56, int32(-2147483647), a7)
	a = m.M
	Fn1910(m, ap)
	a = m.M
	if T == a7 {
		goto d
	}
	cx = Fn2298(m, l0, T, b+76)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto ac
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	if cx == 1 {
		goto bb
	}
	if cx != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cA {
		goto ad
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cB
	if cB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x = fc
	U = fd
	V = fe
	goto L
bb:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aQ = b
	goto g
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < db {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = db + 1
bc:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aa != 0 {
		goto bd
	}
	bb = 0
ae:
	k = bb
	l = ba
	de = j
	goto ap
bd:
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		bb = aa
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dc + 1
	bb = aa
	goto ae
aq:
	fD = m.G5
	fE = m.Env.PyObject_SetAttr(m, bc, df, fD)
	a = m.M
	dh = fE
	goto ar
as:
	if r == 0 {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto E
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if l == 0 {
		goto F
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto F
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto G
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == 0 {
		goto af
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if fF == J {
		goto af
	}
	fG = m.Env.PyException_SetTraceback(m, aI, J)
	a = m.M
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = aI
	if aJ == 0 {
		goto H
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	if aH == 0 {
		goto I
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dD {
		goto I
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dE
	if dE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	if J == 0 {
		d = g
		e = z
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		d = g
		e = z
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		d = g
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = g
	e = z
	goto a
ak:
	fL = m.G5
	fM = m.Env.PyObject_SetAttr(m, bd, dN, fL)
	a = m.M
	dP = fM
	goto al
am:
	dS = 391
	dT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dT == 0 {
		d = l1
		e = dS
		goto a
	}
	aM = dT
	aN = dS
	goto J
}
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, e9, b, fa, aV, aW, bz, fb, fc, N, as, fd, fe, ff, at, bA int32
	var d, F, fg, aX, O, fh, bB, aY, au, fi, fj, fk, bC, bD, bE, aZ int32
	var bF, fl, P, u, x, a0, y, k, v, fm, bG, fn, bH, fo, fp, A int32
	var fq, fr, fs, ft, bI, bJ, bK, bL, fu, bM, fv, bN, fw, fx, Q, bO int32
	var e, bP, bQ, bR, bS, bT, fy, bU, fz, bV, fA, fB, B, bW, bX, fC int32
	var fD, f, bY, a1, bZ, b0, b1, b2, b3, b4, b5, av, fE, fF, b6, fG int32
	var fH, c, b7, b8, b9, ca, cb, a2, fI, cc, cd, aa, fJ, w, ce, cf int32
	var fK, cg, fL, ch, fM, fN, i, ab, S, fO, fP, ci, cj, a3, ck, cl int32
	var fQ, fR, fS, fT, cm, ac, a4, cn, co, fU, cp, cq, cr, cs, ad, a5 int32
	var ct, cu, cv, cw, fV, cx, cy, fW, cz, ae, a6, cA, cB, C, cC, cD int32
	var cE, cF, fX, cG, fY, cH, fZ, f0, G, R, cI, cJ, cK, f1, cL, f2 int32
	var cM, f3, f4, cN, cO, cP, f5, cQ, f6, cR, f7, f8, z, a7, aw, f9 int32
	var cS, cT, cU, cV, af, a8, cW, cX, cY, cZ, c0, ga, c1, c2, gb, gc int32
	var gd, T, c3, c4, ge, c5, gf, c6, gg, gh, g, c7, c8, gi, gj, c9 int32
	var gk, da, a9, gl, gm, gn, gp, db, dc, gq, gr, dd, gs, de, gt, df int32
	var gu, gv, dg, gw, gx, dh, di, gy, dj, ba, gz, bb, gA, dk, dl, gB int32
	var gC, dm, dn, gD, do, gE, dp, gF, dq, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, H, gS, dr, ds, dt, du, dv, dw, gT, gU, gV int32
	var gW, gX, ax, bc, dx, ay, bd, be, dy, gY, dz, gZ, dA, g0, g1, dB int32
	var dC, bf, dD, dE, az, bg, dF, dG, bh, bi, bj, dH, dI, dJ, l, n int32
	var o, p, q, dK, aA, aB, aC, aD, aE, aF, dL, dM, ag, ah, ai, aj int32
	var ak, dN, aG, aH, aI, aJ, aK, dO, dP, r, s, t, D, I, dQ, dR int32
	var U, dS, al, dT, h, E, dU, g2, bk, g3, am, dV, dW, g4, g5, g6 int32
	var dX, j, g7, g8, g9, ha, dY, hb, dZ, bl, d0, bm, bn, d1, d2, bo int32
	var d3, hc, an, d4, bp, bq, d5, hd, d6, br, V, he, hf, hg, aL, bs int32
	var d7, bt, d8, hh, d9, bu, ea, hi, eb, ao, bv, hj, aM, ec, ed, hk int32
	var hl, aN, ee, ef, eg, eh, ei, ej, aO, aP, ek, el, em, en, aQ, eo int32
	var ep, eq, er, es, et, eu, ev, ew, J, K, L, ex, bw, hm, hn, aR int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, ap, eH, aS, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, aq, eQ, eR, eS, eT, aT, eU, eV, eW, eX, eY, W int32
	var X, Y, Z, eZ, e0, e1, e2, e3, e4, aU, e5, e6, e7, ar int32
	var ho int64
	var e8, bx, hp float64
	_, _, _, _, _ = ff, fk, gO, gX, hl
	by = 0
	e9 = m.G0
	b = e9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	fa = m.G1
	ho = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ho
	if l3 == by {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto d
	}
	if aV == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 58446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 98896
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, au+98279, b+32)
	a = m.M
d:
	e7 = m.G1
	Fn4117(m, e7+58417, 710, e7+1880)
	a = m.M
	ar = 0
k:
	m.G0 = b + 112
	return ar
Z:
	a0 = 0
	y = a0
	k = a0
	v = a0
q:
	fm = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[266])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if bH == 0 {
		goto aG
	}
	fo = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	A = fo
aH:
	if A != 0 {
		goto aI
	}
	bh = 712
aa:
	bi = v
	bj = bh
ab:
	dH = 0
	dI = bi
	dJ = bj
aJ:
	l = dH
	n = k
	o = dI
	p = y
	q = dJ
a:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dK == 0 {
		ag = l
		ah = n
		ai = o
		aj = p
		ak = q
		goto r
	}
	aA = l
	aB = n
	aC = o
	aD = p
	aE = q
	aF = dK
aK:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		ak = aE
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dM
	if dM != 0 {
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		ak = aE
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ag = aA
	ah = aB
	ai = aC
	aj = aD
	ak = aE
r:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	if ag == dN {
		r = ah
		s = ai
		t = aj
		D = ak
		goto c
	}
	aG = ag
	aH = ah
	aI = ai
	aJ = aj
	aK = ak
aL:
	dO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dO {
		r = aH
		s = aI
		t = aJ
		D = aK
		goto c
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dP
	if dP != 0 {
		r = aH
		s = aI
		t = aJ
		D = aK
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	r = aH
	s = aI
	t = aJ
	D = aK
c:
	I = *(*int32)(unsafe.Add(a, uint32(F)+88))
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	if I != 0 {
		goto aM
	}
	dR = 0
	h = dR
	E = dR
s:
	dU = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[267])))
	bk = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[268])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bk, g3)
	a = m.M
	if am == 0 {
		goto aN
	}
	dV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dV {
		j = am
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dV + 1
	j = am
ac:
	if h == j {
		aM = 1
		goto t
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if -1 < g8 {
		goto u
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if g9&64 == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(ha)+84))
	if -1 < dY {
		goto ad
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if hb&64 == 0 {
		goto ad
	}
	dZ = 1
	if h == j {
		an = dZ
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bl == 0 {
		goto aO
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if 1 <= d0 {
		goto aP
	}
	d4 = 0
aQ:
	aM = d4
t:
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ec {
		goto ae
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ed
	if ed != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if I == 0 {
		goto af
	}
	hk = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if hk == E {
		goto af
	}
	hl = m.Env.PyException_SetTraceback(m, I, E)
	a = m.M
af:
	aN = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = I
	if aN == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ei {
		goto x
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ej
	if ej != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	if aM == aO {
		eF = aO
		eG = D
		ap = aO
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)+88))
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ek
	if aP == ek {
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		goto y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	en = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = P
	if aQ == 0 {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eo {
		goto z
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ep
	if ep != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto A
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if x == 0 {
		goto ah
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < es {
		goto ah
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = et
	if et != 0 {
		J = t
		K = r
		L = s
		goto g
	}
	eu = t
	ev = r
	ew = s
aR:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	J = eu
	K = ev
	L = ew
g:
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ex + 1
aS:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	aR = m.Env.PyObject_VectorcallMethod(m, hn, b+96, int32(-2147483647), bw)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto ai
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if aR != 0 {
		goto aT
	}
	aq = bw
	eQ = 724
	eR = J
	eS = K
	eT = L
aU:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto B
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eU {
		goto B
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	if aq == 0 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	eY = m.G1
	Fn4117(m, eY+58417, eQ, eY+1880)
	a = m.M
	W = 0
	X = eR
	Y = eS
	Z = eT
aj:
	if Z == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if X == 0 {
		goto E
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto E
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	if Y == 0 {
		goto F
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto F
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	if e4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aU == 0 {
		ar = W
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e5 {
		ar = W
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e6
	if e6 != 0 {
		ar = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ar = W
	goto k
aV:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bE + 1
aW:
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
aX:
	fl = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	u = aZ
	x = fl
	goto Z
aY:
	if N == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aX = fg
aZ:
	O = *(*int32)(unsafe.Add(a, uint32(aX)))
	if O == 0 {
		goto a0
	}
	fh = m.G5
	if O != fh {
		goto aV
	}
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bB != 0 {
		aX = bB
		goto aZ
	}
	aY = 0
	P = aY
	u = aY
	x = aY
	goto Z
X:
	if l2 != 1 {
		goto aF
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	d = at
	goto G
Y:
	fb = m.G1
	fc = Fn4188(m, l3, l1+l2<<2, b+96, b+92, l2, aV, fb+58446)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fc < 0 {
		goto aY
	}
	if l2 != 0 {
		d = N
		goto G
	}
	if N != 0 {
		d = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as + 58446
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as + 98896
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, as+98279, b+64)
	a = m.M
	goto d
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	goto Y
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = P
	if aS == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if u == 0 {
		goto I
	}
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto I
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eL
	if eL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	eM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eM {
		goto J
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eN
	if eN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	if ap == 0 {
		goto K
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eO {
		goto K
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eP
	if eP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	aq = eF
	eQ = eG
	eR = t
	eS = r
	eT = s
	goto aU
ah:
	J = t
	K = r
	L = s
	goto g
ak:
	dH = 0
	dI = v
	dJ = bg
	goto aJ
a3:
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bh = bg
	goto aa
aG:
	fp = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	A = fp
	goto aH
aI:
	fq = m.G31
	if A == fq {
		goto al
	}
	fr = m.G30
	if A == fr {
		goto al
	}
	fs = m.G5
	if A != fs {
		goto a4
	}
al:
	ft = m.G31
	bJ = base.B2i32(A == ft)
a5:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto am
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	if bJ == 0 {
		goto a6
	}
	fu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[266])))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if bN == 0 {
		goto a7
	}
	fw = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	Q = fw
a8:
	if Q != 0 {
		goto a9
	}
	bh = 713
	goto aa
an:
	goto a3
a4:
	bI = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= bI {
		bJ = bI
		goto a5
	}
	az = A
	bg = 712
	goto an
ao:
	y = f
	k = c
	v = e
	goto q
ap:
	if 1073741823 < bd {
		goto aq
	}
	dy = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	gY = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[270])))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if dA == 0 {
		goto ba
	}
	g0 = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, d, dz, be)
	a = m.M
	dB = g0
bb:
	dC = 0
	if dB < dC {
		l = dC
		n = c
		o = e
		p = f
		q = c7
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dD {
		goto ar
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dE
	if dE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ao
l:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	bd = ay
	be = g
	goto ap
L:
	dx = bc + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dx
	ay = dx
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aG = g
	aH = ax
	aI = e
	aJ = f
	aK = 721
	goto aL
as:
	gT = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gT
	gU = m.G1
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, gU+67404, b+16)
	a = m.M
	r = c
	s = e
	t = f
	D = 717
	goto c
a6:
	if u == 0 {
		goto M
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto M
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if P == 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	if x == 0 {
		J = y
		K = k
		L = v
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		J = y
		K = k
		L = v
		goto g
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw == 0 {
		eu = y
		ev = k
		ew = v
		goto aR
	}
	J = y
	K = k
	L = v
	goto g
a7:
	fx = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	Q = fx
	goto a8
a9:
	bO = 0
	e = Fn4262(m, Q, bO, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e == 0 {
		az = Q
		bg = 713
		goto an
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto at
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	if v == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	fy = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[271])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if bV == bT {
		goto bc
	}
	fA = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	B = fA
bd:
	bW = 714
	if B == 0 {
		bi = e
		bj = bW
		goto ab
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	f = m.Env.PyObject_VectorcallMethod(m, fD, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto P
	}
	a1 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		b0 = a1
		goto bf
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ
bf:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if f == 0 {
		bi = e
		bj = bW
		goto ab
	}
	if y == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	b4 = 715
	b5 = m.Env.PyObject_Size(m, e)
	a = m.M
	if b5 != -1 {
		goto bg
	}
	r = k
	s = e
	t = f
	D = b4
	goto c
bc:
	fB = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	B = fB
	goto bd
bg:
	av = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	if av == 0 {
		r = k
		s = e
		t = f
		D = b4
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fF = m.G36
	if fE == fF {
		c = av
		goto au
	}
	b6 = 0
	fG = Fn4284(m, b+108)
	a = m.M
	if b6 <= fG {
		goto bh
	}
	l = b6
	n = k
	o = e
	p = f
	q = 715
	goto a
au:
	if k == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	ca = Fn4285(m, f, c)
	a = m.M
	if b9 <= ca {
		goto bi
	}
	r = c
	s = e
	t = f
	D = 716
	goto c
bh:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = fH
	goto au
bi:
	if ca == 0 {
		goto bj
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cb)+56))
	if a2 == 0 {
		goto as
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if fI == 0 {
		goto as
	}
	cc = 717
	cd = m.G5
	aa = m.Env.PySlice_New(m, f, cd, cd)
	a = m.M
	if aa == 0 {
		r = c
		s = e
		t = f
		D = cc
		goto c
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	w = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto av
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w == 0 {
		r = c
		s = e
		t = f
		D = cc
		goto c
	}
	fK = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[266])))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if ch == 0 {
		goto bk
	}
	fM = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	i = fM
bl:
	ab = 717
	if i != 0 {
		goto bm
	}
	l = 0
	n = c
	o = e
	p = f
	q = ab
	goto a
bj:
	f5 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[266])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cR == 0 {
		goto bn
	}
	f7 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, d, cQ)
	a = m.M
	z = f7
bo:
	a7 = 720
	if z != 0 {
		goto bp
	}
	l = 0
	n = c
	o = e
	p = f
	q = a7
	goto a
bk:
	fN = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	i = fN
	goto bl
bm:
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fO = m.G20
	if S != fO {
		goto bq
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fP == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
br:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = w
	ck = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto aw
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	fX = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[270])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cH == 0 {
		goto bs
	}
	fZ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, cG)
	a = m.M
	G = fZ
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if G != 0 {
		goto bu
	}
	r = c
	s = e
	t = f
	D = 718
	goto c
b:
	if C < 0 {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	goto S
n:
	cz = 0
	ae = m.Env.PyLong_FromSsize_t(m, cz)
	a = m.M
	if ae == cz {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	a6 = m.Env.PyObject_SetItem(m, i, ae, w)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		C = a6
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		C = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	C = a6
	goto b
bq:
	fQ = m.G9
	if S != fQ {
		goto bv
	}
	fR = m.G9
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	cm = 0
	ac = m.Env.PyLong_FromSsize_t(m, cm)
	a = m.M
	if ac == cm {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	a4 = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, i, ac, w)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		C = a4
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		C = a4
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = a4
	goto b
bv:
	fU = *(*int32)(unsafe.Add(a, uint32(S)+84))
	cp = fU & 96
	if cp == 32 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if cq == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if cr == 0 {
		goto T
	}
	cs = 0
	ad = m.Env.PyLong_FromSsize_t(m, cs)
	a = m.M
	if ad == cs {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	a5 = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, i, ad, w)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		C = a5
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		C = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = a5
	goto b
T:
	cv = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if cv == 0 {
		goto bw
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if cw != 0 {
		fV = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, w)
		a = m.M
		C = fV
		goto b
	}
bw:
	if cp != 32 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if cx == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if cy == 0 {
		goto n
	}
	fW = Fn4286(m, i, cy, 0, w)
	a = m.M
	C = fW
	goto b
bs:
	f0 = m.Env.PyObject_GetAttr(m, d, cG)
	a = m.M
	G = f0
	goto bt
bu:
	R = Fn4272(m, G, f, 1)
	a = m.M
	if R == 0 {
		aA = 0
		aB = c
		aC = e
		aD = f
		aE = 718
		aF = G
		goto aK
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto ay
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	f1 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[270])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f2)+76))
	if cM == cK {
		goto bx
	}
	f3 = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, d, cL, R)
	a = m.M
	cN = f3
by:
	if 0 <= cN {
		goto bz
	}
	l = R
	n = c
	o = e
	p = f
	q = 718
	goto a
bx:
	f4 = m.Env.PyObject_SetAttr(m, d, cL, R)
	a = m.M
	cN = f4
	goto by
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		y = f
		k = c
		v = e
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		y = f
		k = c
		v = e
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto ao
bn:
	f8 = m.Env.PyObject_GetAttr(m, d, cQ)
	a = m.M
	z = f8
	goto bo
bp:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	cS = f9 & 96
	if cS == 32 {
		goto U
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if cT == 0 {
		goto U
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if cU == 0 {
		goto U
	}
	cV = 0
	af = m.Env.PyLong_FromSsize_t(m, cV)
	a = m.M
	if af == cV {
		l = z
		n = c
		o = e
		p = f
		q = a7
		goto a
	}
	a8 = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, z, af, 0)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		T = a8
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	if cX != 0 {
		T = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	T = a8
h:
	if T < 0 {
		l = z
		n = c
		o = e
		p = f
		q = a7
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto az
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[270])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto bA
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	g = gg
bB:
	c7 = 721
	if g != 0 {
		goto bC
	}
	l = 0
	n = c
	o = e
	p = f
	q = c7
	goto a
U:
	cY = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	if cY == 0 {
		goto bD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if cZ != 0 {
		c0 = 0
		ga = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, z, c0, c0)
		a = m.M
		T = ga
		goto h
	}
bD:
	if cS != 32 {
		goto aA
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if c1 == 0 {
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if c2 != 0 {
		gb = Fn4287(m, z, c2, 0)
		a = m.M
		T = gb
		goto h
	}
aA:
	gc = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	gd = Fn4288(m, z, gc)
	a = m.M
	T = gd
	goto h
bA:
	gh = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	g = gh
	goto bB
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = m.G35
	if c8 != gi {
		goto bE
	}
	gj = m.G5
	if c == gj {
		goto bF
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c9) {
		goto bG
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = gk * (1 - c9&3)
	if da != 0 {
		goto bH
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 < 1073741824 {
		bc = a9
		goto L
	}
	ay = a9
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	if H == 0 {
		ax = c
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = gS
	be = H
	goto ap
bE:
	gw = m.G36
	if c8 != gw {
		goto bI
	}
	gx = m.G5
	if c == gx {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dh) {
		goto bJ
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(di) {
		goto aB
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = gy * (1 - di&3)
	if dj != 0 {
		goto bK
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= ba {
		ay = ba
		goto l
	}
	bc = ba
	goto L
bF:
	gn = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gp)+48))
	if db == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if dc == 0 {
		goto o
	}
	gq = m.G41
	gr = m.G5
	dd = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, g, gr)
	a = m.M
	if gq != dd {
		H = dd
		goto e
	}
	gs = m.G41
	de = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < de {
		goto o
	}
	gt = m.G41
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = df
	if df != 0 {
		goto o
	}
	gu = m.G41
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
o:
	gv = m.G1
	dg = m.G5
	Fn4229(m, g, dg, gv+98234, 1)
	a = m.M
	ax = dg
	goto m
W:
	hp = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gm = m.Env.PyFloat_FromDouble(m, base.F64_sub(hp, bx))
	a = m.M
	H = gm
	goto e
bH:
	bx = base.F64_convert_i32_s(da)
	goto W
bG:
	e8 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(e8, float64(-1)) != 0 {
		bx = e8
		goto W
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		bx = float64(-1)
		goto W
	}
	ax = c
	goto m
bK:
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gR = m.Env.PyLong_FromSsize_t(m, gQ*(1-dh&3)-dj)
	a = m.M
	H = gR
	goto e
bI:
	gP = m.Env.PyNumber_InPlaceSubtract(m, g, c)
	a = m.M
	H = gP
	goto e
V:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gC)+48))
	if dm == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto p
	}
	gD = m.G41
	do = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	if gD != do {
		H = do
		goto e
	}
	gE = m.G41
	dp = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < dp {
		goto p
	}
	gF = m.G41
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = dq
	if dq != 0 {
		goto p
	}
	gG = m.G41
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15661
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+98679, b)
	a = m.M
	ax = c
	goto m
aB:
	gA = m.G36
	dk = *(*int32)(unsafe.Add(a, uint32(gA)+48))
	if dk == 0 {
		goto V
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if dl == 0 {
		goto V
	}
	gB = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	H = gB
	goto e
bJ:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gz&1 == 0 {
		goto aB
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if bb < 1073741824 {
		bc = bb
		goto L
	}
	ay = bb
	goto l
ba:
	g1 = m.Env.PyObject_SetAttr(m, d, dz, be)
	a = m.M
	dB = g1
	goto bb
aM:
	U = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dS + 1
bL:
	al = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if al == 0 {
		h = U
		E = 0
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dT {
		h = U
		E = al
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dT + 1
	h = U
	E = al
	goto s
aN:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bM
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dW, g5)
	a = m.M
	if g6 == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dX = Fn4133(m, bk)
	a = m.M
	if dX != 0 {
		j = dX
		goto ac
	}
bN:
	eF = I
	eG = 722
	ap = E
	goto ag
u:
	hj = m.Env.PyErr_GivenExceptionMatches(m, h, j)
	a = m.M
	aM = hj
	goto t
ad:
	if dY&67108864 == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= bp {
		goto bO
	}
	bv = 0
aC:
	aM = bv
	goto t
f:
	d4 = an
	goto aQ
aO:
	bo = h
bP:
	if bo == 0 {
		goto bQ
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if d3 != j {
		bo = d3
		goto bP
	}
	an = dZ
	goto f
aP:
	bm = bl + 16
	bn = d0 + -1
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	d2 = base.B2i32(d1 == j)
	if d1 == j {
		an = d2
		goto f
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bR
	}
	an = d2
	goto f
bQ:
	hc = m.G14
	an = base.B2i32(j == hc)
	goto f
bO:
	bq = j + 16
	d5 = bp
bS:
	hd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if h == hd {
		goto bT
	}
	d6 = d5 + -1
	if d6 != 0 {
		bq = bq + 4
		d5 = d6
		goto bS
	}
	br = 0
bU:
	V = *(*int32)(unsafe.Add(a, uint32(j+16+br<<2)))
	he = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+84))
	if -1 < hf {
		goto i
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hg&64 == 0 {
		goto i
	}
	aL = 1
	if h == V {
		ao = aL
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bs == 0 {
		goto bV
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if d7 < 1 {
		goto i
	}
	bt = bs + 16
	d8 = d7
bW:
	hh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if hh == V {
		ao = aL
		goto j
	}
	d9 = d8 + -1
	if d9 == 0 {
		goto i
	}
	bt = bt + 4
	d8 = d9
	goto bW
bT:
	bv = 1
	goto aC
j:
	bv = ao
	goto aC
bX:
	ao = 0
	goto j
i:
	eb = br + 1
	if eb != bp {
		br = eb
		goto bU
	}
	goto bX
bV:
	bu = h
bY:
	if bu == 0 {
		goto bZ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if ea != V {
		bu = ea
		goto bY
	}
	ao = aL
	goto j
bZ:
	hi = m.G14
	if V == hi {
		ao = aL
		goto j
	}
	goto i
aT:
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto aD
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aD:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		W = eC
		X = J
		Y = K
		Z = L
		goto aj
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	W = eE
	X = J
	Y = K
	Z = L
	goto aj
}
func Fn6052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, e6, b, b1, aX, b2, bq, b3, br, b4, bs, b5, e7, e8, bt, b6 int32
	var bu, b7, bv, b8, aY, e9, fa, fb, fc, fd, b9, ca, bw, bx, fe, by int32
	var bz, an, ao, ff, fg, fh, fi, cb, i, h, cc, e, cd, ce, bA, cf int32
	var ap, cg, fj, ch, ci, v, bB, cj, az, o, ck, cl, aA, cm, cn, co int32
	var cp, cq, cr, cs, aB, ct, fk, cu, cv, aZ, bC, cw, d, cx, cy, cz int32
	var cA, aC, cB, cC, cD, cE, cF, aD, cG, fl, cH, cI, bD, w, cJ, aE int32
	var p, cK, cL, aF, cM, cN, cO, cP, cQ, cR, cS, a0, cT, fm, cU, cV int32
	var bE, a1, cW, k, cX, cY, cZ, c0, aG, bF, q, t, x, u, c1, fn int32
	var fo, fp, fq, bG, fr, fs, ft, fu, c, r, c2, bH, a2, bI, fv, bJ int32
	var c3, fw, fx, c4, c5, fy, bK, c6, fz, fA, fB, aH, fC, c7, fD, fE int32
	var fF, fG, fH, bL, c8, c9, bM, da, fI, fJ, fK, fL, bN, fM, fN, bO int32
	var fO, fP, E, bP, bQ, aq, db, dc, a3, dd, de, df, f, dg, ar, dh int32
	var g, di, dj, dk, bR, dl, dm, dn, as, j, do, dp, dq, dr, ds, dt int32
	var du, dv, at, n, dw, dx, aI, dy, dz, F, dA, dB, fQ, fR, fS, fT int32
	var bS, fU, fV, fW, dC, fX, fY, fZ, f0, bT, f1, f2, f3, f4, G, dD int32
	var a4, dE, dF, f5, H, dG, dH, a5, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, l, dT, f6, f7, f8, f9, bU, ga, gb, gc, gd, s, dU int32
	var dV, dW, ge, gf, gg, gh, bV, gi, gj, gk, gl, I, dX, dY, dZ, d0 int32
	var a6, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, a7 int32
	var ef, bW, eg, eh, ei, ej, ek, el, em, en, bX, y, z, A, B, C int32
	var D, aJ, aK, aL, aM, aN, aO, aP, J, K, L, N, O, P, Q, R int32
	var bY, au, av, S, T, U, aw, V, W, X, Y, Z, ax, ay, aa, ab int32
	var eo, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ep, eq, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bj, eJ, eK, bk, eL, eM int32
	var bl, eN, eO, aQ, bm, gm, gn, gp, bn, eP, eQ, bo, eR, eS, bp, eT int32
	var eU, eV, aR int32
	var gq, gr int64
	var gs, eW, aS, gt, gu, gv, eX, aT, gw, eY, gx, eZ, aU, aV, gy, e0 float64
	var aW, gz, e1, am, bZ, e2, e3, e4, e5 float64
	_, _ = fb, gp
	b0 = 0
	e6 = m.G0
	b = e6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	gq = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gr
	if l3 == b0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto f
	}
	if aX == 0 {
		goto M
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 21568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 24710
	e9 = m.G10
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, aY+98279, b)
	a = m.M
g:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo == 0 {
		goto t
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eR {
		goto t
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eS
	if eS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bp == 0 {
		goto u
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eT {
		goto u
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eU
	if eU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
u:
	eV = m.G1
	Fn5999(m, eV+21559, 75, eV+864)
	a = m.M
	aR = 0
h:
	m.G0 = b + 96
	return aR
f:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bn == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + 21568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm + 24710
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, bm+98279, b+32)
	a = m.M
	goto f
as:
	aQ = ao + 2
	goto d
at:
	aQ = ao + 3
	goto d
au:
	aQ = l2 + bx
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
av:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cd + 1
aw:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ce + 1
ax:
	bA = 0
	cf = Fn6053(m, h, e)
	a = m.M
	if bA <= cf {
		goto ay
	}
	ap = 0
	cm = e
	cn = ap
	co = ap
	cp = ap
	cq = ap
	cr = ap
	cs = ap
az:
	aB = 0
	au = aB
	av = cm
	S = aB
	T = cn
	U = aB
	aw = 76
	V = co
	W = cp
	X = cq
	Y = cr
	Z = cs
	ax = h
	ay = i
	aa = aB
	ab = aB
e:
	Fn5992(m, ax)
	a = m.M
	Fn5992(m, ay)
	a = m.M
	Fn5992(m, av)
	a = m.M
	Fn5992(m, au)
	a = m.M
	eo = m.G1
	Fn5999(m, eo+21559, aw, eo+864)
	a = m.M
	if S == 0 {
		ac = T
		ad = U
		ae = bA
		af = V
		ag = W
		ah = X
		ai = Y
		aj = Z
		ak = aa
		al = ab
		goto v
	}
	a8 = S
	a9 = T
	ba = U
	bb = bA
	bc = V
	bd = W
	be = X
	bf = Y
	bg = Z
	bh = aa
	bi = ab
aA:
	ep = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ep {
		ac = a9
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		aj = bg
		ak = bh
		al = bi
		goto v
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eq
	if eq != 0 {
		ac = a9
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		aj = bg
		ak = bh
		al = bi
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	ac = a9
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
	aj = bg
	ak = bh
	al = bi
v:
	if ad == 0 {
		goto w
	}
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		goto w
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ev {
		goto y
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ew
	if ew != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto z
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if af == 0 {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ez {
		goto A
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eA
	if eA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if ag == 0 {
		goto B
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eB {
		goto B
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eC
	if eC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto C
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE
	if eE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ai == 0 {
		goto D
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto D
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eG
	if eG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if aj == 0 {
		goto E
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eH {
		goto E
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eI
	if eI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj == 0 {
		goto F
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eJ {
		goto F
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eK
	if eK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bk == 0 {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
G:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bl == 0 {
		aR = ae
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eN {
		aR = ae
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eO
	if eO != 0 {
		aR = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aR = ae
	goto h
P:
	b9 = 3
	ca = l2 & b9
	if ca == b9 {
		bz = l2
		goto aB
	}
	bw = b + 80 + l2<<2
	bx = 0
aC:
	fe = *(*int32)(unsafe.Add(a, uint32(bw)))
	if fe == 0 {
		goto au
	}
	by = bx + 1
	if ca^by != 3 {
		bw = bw + 4
		bx = by
		goto aC
	}
	bz = l2 + by
aB:
	if uint32(l2) < 3 {
		goto i
	}
	an = b + 80 + bz<<2
	ao = bz
aD:
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	if ff == 0 {
		aQ = ao
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if fg != 0 {
		goto aE
	}
	aQ = ao + 1
	goto d
ap:
	fc = m.G1
	fd = Fn6039(m, l3, b2, b+64, b+80, l2, aX, fc+21568)
	a = m.M
	if fd < 0 {
		goto f
	}
	goto P
M:
	if l2 != 3 {
		goto ar
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b7 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	goto i
N:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b5 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b5 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	e7 = m.G1
	e8 = Fn6039(m, l3, b2, b+64, b+80, l2, aX, e7+21568)
	a = m.M
	if e8 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto P
O:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b4 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	goto N
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	goto O
aE:
	fh = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if fh == 0 {
		goto as
	}
	fi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if fi == 0 {
		goto at
	}
	cb = ao + 4
	if cb != 3 {
		an = an + 16
		ao = cb
		goto aD
	}
	goto i
aL:
	if cl == 0 {
		goto aM
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ct + 1
aN:
	fk = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = i
	bC = fk
aO:
	if 1073741823 < bC {
		d = aZ
		goto H
	}
	cw = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		d = aZ
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = aZ
H:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto Q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto R
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
	if aC == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cB + 1
aP:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cC + 1
aQ:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
aR:
	cE = 0
	cF = Fn6054(m, h, e)
	a = m.M
	if cE <= cF {
		goto aS
	}
	aD = 0
	cM = cE
	cN = aD
	cO = aD
	cP = aD
	cQ = aD
	cR = aD
	cS = e
aT:
	a0 = 0
	au = i
	av = a0
	S = d
	T = cM
	U = a0
	aw = 77
	V = cN
	W = cO
	X = cP
	Y = cQ
	Z = cR
	ax = h
	ay = cS
	aa = a0
	ab = a0
	goto e
ay:
	if cf == 0 {
		goto aU
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cg + 1
aV:
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	v = h
	bB = fj
aW:
	if 1073741823 < bB {
		goto S
	}
	cj = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		o = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	if az == 1073741823 {
		o = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		o = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = v
j:
	ck = 0
	cl = Fn6053(m, i, o)
	a = m.M
	if ck <= cl {
		goto aL
	}
	aA = 0
	cm = o
	cn = ck
	co = aA
	cp = aA
	cq = aA
	cr = aA
	cs = aA
	goto az
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		o = e
		goto j
	}
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	v = e
	bB = ci
	goto aW
aM:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(cu <= 1073741823) {
		d = o
		goto H
	}
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	aZ = o
	bC = cv
	goto aO
aX:
	if cL == 0 {
		goto aY
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cT + 1
aZ:
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	bE = fm
	a1 = i
a0:
	if 1073741823 < bE {
		k = a1
		goto J
	}
	cW = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		k = a1
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = a1
J:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
	if aG == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bF = 0
	q = Fn6041(m, d, k)
	a = m.M
	if q != 0 {
		goto a1
	}
	t = 0
	au = t
	av = t
	S = d
	T = t
	U = k
	aw = 78
	V = bF
	W = t
	X = t
	Y = t
	Z = t
	ax = t
	ay = t
	aa = t
	ab = t
	goto e
aS:
	if cF == 0 {
		goto a2
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cG + 1
a3:
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = fl
	w = h
a4:
	if 1073741823 < bD {
		goto V
	}
	cJ = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		p = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	if aE == 1073741823 {
		p = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		p = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = w
k:
	cK = 0
	cL = Fn6054(m, i, p)
	a = m.M
	if cK <= cL {
		goto aX
	}
	aF = 0
	cM = aF
	cN = cK
	cO = aF
	cP = aF
	cQ = aF
	cR = aF
	cS = p
	goto aT
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		p = e
		goto k
	}
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	bD = cI
	w = e
	goto a4
aY:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(cU <= 1073741823) {
		k = p
		goto J
	}
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	bE = cV
	a1 = p
	goto a0
a1:
	x = Fn6042(m, d, k)
	a = m.M
	if x == 0 {
		u = 0
		au = u
		av = u
		S = d
		T = u
		U = k
		aw = 79
		V = bF
		W = u
		X = u
		Y = u
		Z = u
		ax = u
		ay = u
		aa = u
		ab = q
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fn = m.G35
	fo = m.G1
	if c1 != fn {
		goto a5
	}
	gs = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aS = gs
l:
	fu = m.Env.PyFloat_FromDouble(m, base.F64_mul(aS, float64(0.5)))
	a = m.M
	c = fu
a6:
	if c == 0 {
		goto W
	}
	r = 0
	c2 = Fn6055(m, k, d)
	a = m.M
	if r <= c2 {
		goto a7
	}
	bH = 0
	y = c
	z = 81
	A = bH
	B = bH
	C = bH
	D = r
a:
	aJ = y
	aK = z
	aL = A
	aM = B
	aN = C
	aO = D
	aP = 0
m:
	J = aJ
	K = aK
	L = aL
	N = aM
	O = aN
	P = aO
	Q = aP
	R = 0
b:
	bY = 0
	au = bY
	av = bY
	S = d
	T = J
	U = k
	aw = K
	V = L
	W = N
	X = O
	Y = P
	Z = Q
	ax = R
	ay = bY
	aa = x
	ab = q
	goto e
X:
	bX = 0
	y = el
	z = em
	A = en
	B = bX
	C = bX
	D = bX
	goto a
W:
	el = 0
	em = 80
	en = bF
	goto X
a5:
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[275])))
	fq = m.G36
	if c1 != fq {
		goto a8
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bG&1 != 0 {
		aS = float64(0)
		goto l
	}
	if 15 < uint32(bG) {
		goto a9
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = base.F64_convert_i32_s(fr * (1 - bG&2))
	goto l
a8:
	ft = m.Env.PyNumber_TrueDivide(m, q, fp)
	a = m.M
	c = ft
	goto a6
a9:
	eW = m.Env.PyLong_AsDouble(m, q)
	a = m.M
	if base.F64_ne(eW, float64(-1)) != 0 {
		aS = eW
		goto l
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		aS = float64(-1)
		goto l
	}
	goto W
a7:
	if c2 == 0 {
		goto ba
	}
	a2 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a2 != 0 {
		goto bb
	}
	bI = 0
	y = c
	z = 82
	A = bI
	B = bI
	C = bI
	D = r
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = ef
	a8 = d
	a9 = c
	ba = k
	bb = bW
	bc = eg
	bd = eh
	be = ei
	bf = ej
	bg = ek
	bh = x
	bi = q
	goto aA
Z:
	a7 = 0
	ef = ee
	bW = a2
	eg = a7
	eh = a7
	ei = a7
	ej = a7
	ek = 0
	goto Y
ba:
	fB = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[276])))
	fC = m.G5
	if aH == fC {
		goto aa
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G35
	if c7 != fD {
		goto bc
	}
	gt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gu = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	if base.F64_le(gt, gu) != 0 {
		goto L
	}
bd:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = m.G35
	fJ = m.G1
	if da != fI {
		goto be
	}
	gv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aT = gv
n:
	fP = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(2), aT))
	a = m.M
	E = fP
bf:
	bP = 86
	if E != 0 {
		goto bg
	}
	bQ = 0
	y = c
	z = bP
	A = bQ
	B = bQ
	C = bQ
	D = r
	goto a
bb:
	fv = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[277])))
	c3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c3 {
		c4 = bJ
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c3 + 1
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[277])))
	c4 = fx
bh:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = c
	fy = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[277])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c6 {
		ee = bK
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c6 + 1
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[277])))
	ee = fA
	goto Z
ab:
	J = c
	K = ed
	L = f
	N = g
	O = j
	P = n
	Q = 0
	R = aI
	goto b
ac:
	ec = 0
	au = ec
	av = d4
	S = d
	T = c
	U = k
	aw = d5
	V = d6
	W = d7
	X = d8
	Y = d9
	Z = ea
	ax = eb
	ay = ec
	aa = x
	ab = q
	goto e
c:
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f6 = m.G35
	f7 = m.G1
	if dT != f6 {
		goto bj
	}
	gy = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aW = gy
o:
	gd = m.Env.PyFloat_FromDouble(m, base.F64_div(aW, float64(6)))
	a = m.M
	s = gd
bk:
	dU = 96
	if s != 0 {
		goto bl
	}
	dV = dU
bm:
	J = c
	K = dV
	L = f
	N = g
	O = j
	P = n
	Q = l
	R = aI
	goto b
ad:
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	l = dR
	goto c
bn:
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		l = a5
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		l = a5
		goto c
	}
	dR = a5
	dS = H
	goto ad
ae:
	d4 = dI
	d5 = dJ
	d6 = dK
	d7 = dL
	d8 = dM
	d9 = dN
	ea = dO
	eb = 0
	goto ac
bo:
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	dv = 89
	at = Fn6042(m, d, i)
	a = m.M
	if at == 0 {
		y = c
		z = dv
		A = f
		B = g
		C = j
		D = r
		goto a
	}
	n = m.Env.PyNumber_TrueDivide(m, at, x)
	a = m.M
	if n != 0 {
		goto bp
	}
	J = c
	K = dv
	L = f
	N = g
	O = j
	P = r
	Q = 0
	R = at
	goto b
ag:
	ds = 0
	dI = do
	dJ = dp
	dK = dq
	dL = dr
	dM = ds
	dN = r
	dO = ds
	goto ae
bq:
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ah:
	dn = 88
	as = Fn6042(m, d, h)
	a = m.M
	if as != 0 {
		goto br
	}
	y = c
	z = dn
	A = f
	B = g
	C = 0
	D = r
	goto a
ai:
	bR = 0
	J = c
	K = di
	L = dj
	N = bR
	O = bR
	P = r
	Q = bR
	R = dk
	goto b
p:
	dg = 87
	ar = Fn6042(m, d, e)
	a = m.M
	if ar != 0 {
		goto bs
	}
	dh = 0
	y = c
	z = dg
	A = f
	B = dh
	C = dh
	D = r
	goto a
L:
	c9 = m.Env.PyNumber_TrueDivide(m, x, q)
	a = m.M
	if c9 != 0 {
		f = c9
		goto p
	}
	bM = 0
	y = c
	z = 84
	A = bM
	B = bM
	C = bM
	D = r
	goto a
aj:
	c8 = 0
	if c8 <= bL {
		goto bt
	}
	el = c
	em = 83
	en = c8
	goto X
aa:
	fG = m.Env.PyObject_RichCompare(m, c, aH, int32(1))
	a = m.M
	fH = Fn6050(m, fG)
	a = m.M
	bL = fH
	goto aj
bc:
	fE = m.G36
	if c7 != fE {
		goto aa
	}
	if c == aH {
		goto L
	}
	fF = Fn6056(m, c, aH)
	a = m.M
	bL = fF
	goto aj
bt:
	if bL == 0 {
		goto bd
	}
	goto L
be:
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[275])))
	fL = m.G36
	if da != fL {
		goto bu
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN&1 != 0 {
		aT = float64(0)
		goto n
	}
	if 15 < uint32(bN) {
		goto bv
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = base.F64_convert_i32_s(fM * (1 - bN&2))
	goto n
bu:
	fO = m.Env.PyNumber_Subtract(m, fK, d)
	a = m.M
	E = fO
	goto bf
bv:
	eX = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(eX, float64(-1)) != 0 {
		aT = eX
		goto n
	}
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		aT = float64(-1)
		goto n
	}
	bO = 0
	y = c
	z = 86
	A = bO
	B = bO
	C = bO
	D = r
	goto a
bg:
	aq = Fn6042(m, E, k)
	a = m.M
	if aq == 0 {
		di = bP
		dj = 0
		dk = E
		goto ai
	}
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	a3 = m.Env.PyNumber_TrueDivide(m, x, aq)
	a = m.M
	if a3 == 0 {
		dd = 0
		do = aq
		dp = bP
		dq = dd
		dr = dd
		goto ag
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		f = a3
		goto p
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		f = a3
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	f = a3
	goto p
bs:
	g = m.Env.PyNumber_TrueDivide(m, ar, x)
	a = m.M
	if g != 0 {
		goto bq
	}
	di = dg
	dj = f
	dk = ar
	goto ai
br:
	j = m.Env.PyNumber_TrueDivide(m, as, x)
	a = m.M
	if j != 0 {
		goto bo
	}
	do = as
	dp = dn
	dq = f
	dr = g
	goto ag
bp:
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
al:
	aI = 0
	dy = Fn6055(m, e, d)
	a = m.M
	if !(aI <= dy) {
		ed = 90
		goto ab
	}
	if dy == 0 {
		goto bw
	}
	dz = Fn6042(m, n, j)
	a = m.M
	if dz != 0 {
		l = dz
		goto c
	}
	ed = 91
	goto ab
bw:
	F = 0
	dA = Fn6055(m, h, d)
	a = m.M
	if !(F <= dA) {
		aJ = c
		aK = 92
		aL = f
		aM = g
		aN = j
		aO = n
		aP = F
		goto m
	}
	if dA == 0 {
		goto bx
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fQ = m.G35
	fR = m.G1
	if dB != fQ {
		goto by
	}
	gw = *(*float64)(unsafe.Add(a, uint32(g)+8))
	aV = gw
q:
	f5 = m.Env.PyFloat_FromDouble(m, base.F64_add(aV, float64(2)))
	a = m.M
	H = f5
bz:
	dG = 93
	if H != 0 {
		goto bA
	}
	dH = dG
bB:
	aJ = c
	aK = dH
	aL = f
	aM = g
	aN = j
	aO = n
	aP = F
	goto m
bA:
	a5 = Fn6042(m, H, n)
	a = m.M
	if a5 != 0 {
		goto bn
	}
	dI = H
	dJ = dG
	dK = f
	dL = g
	dM = j
	dN = n
	dO = F
	goto ae
bx:
	dC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fX = m.G35
	fY = m.G1
	if dC != fX {
		goto bC
	}
	gx = *(*float64)(unsafe.Add(a, uint32(j)+8))
	aU = gx
r:
	f4 = m.Env.PyFloat_FromDouble(m, base.F64_add(aU, float64(4)))
	a = m.M
	G = f4
bD:
	dD = 95
	if G == 0 {
		dH = dD
		goto bB
	}
	a4 = Fn6042(m, G, g)
	a = m.M
	if a4 != 0 {
		goto bE
	}
	J = c
	K = dD
	L = f
	N = g
	O = j
	P = n
	Q = F
	R = G
	goto b
by:
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[275])))
	fT = m.G36
	if dB != fT {
		goto bF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bS&1 != 0 {
		aV = float64(0)
		goto q
	}
	if 15 < uint32(bS) {
		goto bG
	}
	fU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = base.F64_convert_i32_s(fU * (1 - bS&2))
	goto q
bF:
	fW = m.Env.PyNumber_Add(m, fS, g)
	a = m.M
	H = fW
	goto bz
bG:
	eY = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(eY, float64(-1)) != 0 {
		aV = eY
		goto q
	}
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		aV = float64(-1)
		goto q
	}
	aJ = c
	aK = 93
	aL = f
	aM = g
	aN = j
	aO = n
	aP = F
	goto m
bC:
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[278])))
	f0 = m.G36
	if dC != f0 {
		goto bH
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bT&1 != 0 {
		aU = float64(0)
		goto r
	}
	if 15 < uint32(bT) {
		goto bI
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = base.F64_convert_i32_s(f1 * (1 - bT&2))
	goto r
bH:
	f3 = m.Env.PyNumber_Add(m, fZ, j)
	a = m.M
	G = f3
	goto bD
bI:
	eZ = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(eZ, float64(-1)) != 0 {
		aU = eZ
		goto r
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		aU = float64(-1)
		goto r
	}
	aJ = c
	aK = 95
	aL = f
	aM = g
	aN = j
	aO = n
	aP = F
	goto m
bE:
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		l = a4
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		l = a4
		goto c
	}
	dR = a4
	dS = G
	goto ad
bl:
	dW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ge = m.G35
	gf = m.G1
	if dW != ge {
		goto bJ
	}
	gz = *(*float64)(unsafe.Add(a, uint32(s)+8))
	am = gz
s:
	bZ = base.F64_copysign(base.F64_sub(am, base.F64_trunc(am)), am)
	e2 = float64(0)
	if base.F64_lt(bZ, e2) != 0 {
		goto bK
	}
	e3 = e2
bL:
	e4 = float64(0)
	if base.F64_ne(bZ, e4) != 0 {
		goto bM
	}
	e5 = e4
bN:
	gl = m.Env.PyFloat_FromDouble(m, e5)
	a = m.M
	I = gl
bO:
	if I == 0 {
		goto am
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	a6 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a6 != 0 {
		goto bP
	}
	J = c
	K = 97
	L = f
	N = g
	O = j
	P = n
	Q = I
	R = aI
	goto b
bj:
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[279])))
	f9 = m.G36
	if dT != f9 {
		goto bQ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bU&1 != 0 {
		aW = float64(0)
		goto o
	}
	if 15 < uint32(bU) {
		goto bR
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = base.F64_convert_i32_s(ga * (1 - bU&2))
	goto o
bQ:
	gc = m.Env.PyNumber_TrueDivide(m, l, f8)
	a = m.M
	s = gc
	goto bk
bR:
	e0 = m.Env.PyLong_AsDouble(m, l)
	a = m.M
	if base.F64_ne(e0, float64(-1)) != 0 {
		aW = e0
		goto o
	}
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		aW = float64(-1)
		goto o
	}
	dV = 96
	goto bm
am:
	d4 = s
	d5 = dU
	d6 = f
	d7 = g
	d8 = j
	d9 = n
	ea = l
	eb = aI
	goto ac
bJ:
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[280])))
	gh = m.G36
	if dW != gh {
		goto bS
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bV&1 != 0 {
		am = float64(0)
		goto s
	}
	if 15 < uint32(bV) {
		goto bT
	}
	gi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	am = base.F64_convert_i32_s(gi * (1 - bV&2))
	goto s
bS:
	gk = m.Env.PyNumber_Remainder(m, s, gg)
	a = m.M
	I = gk
	goto bO
bT:
	e1 = m.Env.PyLong_AsDouble(m, s)
	a = m.M
	if base.F64_ne(e1, float64(-1)) != 0 {
		am = e1
		goto s
	}
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		am = float64(-1)
		goto s
	}
	goto am
bK:
	e3 = float64(1)
	goto bL
bM:
	e5 = base.F64_add(bZ, e3)
	goto bN
bP:
	d1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d1 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = I
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = c
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d3 + 1
bW:
	ef = f
	bW = a6
	eg = f
	eh = g
	ei = j
	ej = n
	ek = I
	goto Y
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, dS, b, bh, ai, bi, aI, bj, aJ, bk, aK, bl, dT, dU, aL, bm int32
	var aM, bn, aN, bo, aj, dV, dW, dX, dY, dZ, bp, bq, aO, aP, d0, aQ int32
	var aR, P, Q, d1, d2, d3, d4, br, d5, e, j, aS, y, bs, d6, d7 int32
	var aT, d8, d9, ea, eb, ec, bt, bu, bv, bw, bx, ed, ee, ak, ef, eg int32
	var eh, ei, ej, ek, k, u, by, bz, el, em, bA, bB, bC, en, aU, al int32
	var bD, c, bE, eo, ep, am, eq, er, es, et, eu, ev, f, bF, ew, ex int32
	var bG, ey, bH, bI, ez, eA, eB, eC, bJ, bK, eD, eE, bL, eF, bM, eG int32
	var bN, eH, eI, bO, eJ, eK, bP, bQ, eL, bR, bS, eM, eN, eO, bT, eP int32
	var bU, bV, eQ, eR, bW, bX, eS, bY, eT, bZ, eU, b0, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, E, e5, T, U, an, ao, aV, ap, b1, h int32
	var b2, e6, e7, e8, e9, aW, fa, fb, fc, fd, F, b3, b4, b5, g, b6 int32
	var b7, b8, b9, ca, cb, cc, l, cd, fe, ff, fg, fh, aX, fi, fj, fk int32
	var fl, G, ce, cf, i, cg, ch, ci, cj, fm, fn, fo, fp, aY, fq, fr int32
	var fs, ft, H, V, ck, cl, n, cm, cn, co, fu, fv, fw, fx, aZ, fy int32
	var fz, fA, fB, I, cp, cq, o, cr, cs, fC, fD, fE, ct, a0, cu, cv int32
	var cw, cx, fF, fG, fH, fI, fJ, fK, cy, cz, cA, cB, fL, W, fM, a1 int32
	var cC, cD, d, fN, cE, cF, fO, fP, fQ, cG, fR, cH, a2, X, cI, cJ int32
	var cK, fS, cL, cM, fT, fU, fV, fW, cN, fX, cO, a3, R, cP, cQ, cR int32
	var fY, cS, cT, fZ, f0, f1, f2, cU, f3, cV, a4, Y, cW, cX, cY, a5 int32
	var f4, f5, cZ, Z, c0, c1, c2, a6, f6, f7, c3, S, c4, c5, c6, a7 int32
	var f8, f9, c7, aa, c8, c9, da, db, dc, dd, aq, ar, C, as, at, z int32
	var A, B, a8, de, ab, df, dg, dh, di, dj, dk, a9, ba, bb, bc, au int32
	var v, w, p, q, r, x, s, t, dl, bd, av, aw, ax, ay, az, aA int32
	var dm, dn, J, K, L, N, O, do, dp, dq, dr, ds, dt, du, dv, D int32
	var aB, dw, dx, aC, dy, dz, aD, dA, dB, ac, aE, ga, gb, gc, aF, dC int32
	var dD, aG, dE, dF, aH, dG, dH, dI, ad int32
	var gd, ge, gf, gg, dJ, dK, dL, dM int64
	var gh, be, gi, gj, gk, gl, dN, bf, gm, gn, dO, ae, gp, dP, af, gq float64
	var dQ, ag, gr, dR, ah, gs, gt, gu float64
	_, _, _ = dX, e3, gc
	bg = 0
	dS = m.G0
	b = dS - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bh = m.G1
	gd = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	if l3 == bg {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto g
	}
	if ai == 0 {
		goto K
	}
	bi = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 75366
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aj+98279, b+16)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dE {
		goto t
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dF
	if dF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dG {
		goto u
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dH
	if dH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	dI = m.G1
	Fn5999(m, dI+75357, 145, dI+864)
	a = m.M
	ad = 0
i:
	m.G0 = b + 112
	return ad
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF == 0 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dC {
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dD
	if dD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 75366
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 24710
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aE+98279, b+48)
	a = m.M
	goto g
am:
	ac = Q + 2
	goto f
an:
	ac = Q + 3
	goto f
ao:
	ac = l2 + aP
	goto f
j:
	d5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aS = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[277])))
	if j == aS {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = m.G35
	if bs != d6 {
		goto ap
	}
	gh = *(*float64)(unsafe.Add(a, uint32(j)+8))
	be = gh
O:
	bw = base.F64_eq(be, float64(0))
aq:
	if bw != 0 {
		goto N
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = m.G35
	ee = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[279])))
	if bx != ed {
		goto ar
	}
	ef = m.G5
	if ak == ef {
		goto as
	}
	gi = *(*float64)(unsafe.Add(a, uint32(ak)+8))
	gj = *(*float64)(unsafe.Add(a, uint32(y)+8))
	eg = m.Env.PyFloat_FromDouble(m, base.F64_mul(gi, gj))
	a = m.M
	k = eg
v:
	u = 0
	by = 148
	if k != 0 {
		goto at
	}
	bz = 0
	a9 = bz
	ba = bz
	bb = by
	bc = u
P:
	au = 0
	v = a9
	w = ba
	p = au
	q = au
	r = au
	x = bb
	s = bc
	t = au
a:
	Fn5992(m, w)
	a = m.M
	Fn5992(m, v)
	a = m.M
	dl = m.G1
	Fn5999(m, dl+75357, x, dl+864)
	a = m.M
	bd = 0
	if p == bd {
		J = bd
		K = q
		L = r
		N = s
		O = t
		goto w
	}
	av = bd
	aw = p
	ax = q
	ay = r
	az = s
	aA = t
au:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		J = av
		K = ax
		L = ay
		N = az
		O = aA
		goto w
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		J = av
		K = ax
		L = ay
		N = az
		O = aA
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	J = av
	K = ax
	L = ay
	N = az
	O = aA
w:
	if K == 0 {
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	if L == 0 {
		goto y
	}
	dq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dq {
		goto y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dr
	if dr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ds {
		goto z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dt
	if dt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if N == 0 {
		D = J
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < du {
		D = J
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dv
	if dv != 0 {
		D = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = J
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		ad = D
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dA {
		ad = D
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB
	if dB != 0 {
		ad = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ad = D
	goto i
Q:
	bp = 3
	bq = l2 & bp
	if bq == bp {
		aR = l2
		goto av
	}
	aO = b + 96 + l2<<2
	aP = 0
aw:
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if d0 == 0 {
		goto ao
	}
	aQ = aP + 1
	if bq^aQ != 3 {
		aO = aO + 4
		aP = aQ
		goto aw
	}
	aR = l2 + aQ
av:
	if uint32(l2) < 3 {
		goto j
	}
	P = b + 96 + aR<<2
	Q = aR
ax:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if d1 == 0 {
		ac = Q
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if d2 != 0 {
		goto ay
	}
	ac = Q + 1
	goto f
aj:
	dY = m.G1
	dZ = Fn6039(m, l3, bi, b+80, b+96, l2, ai, dY+75366)
	a = m.M
	if dZ < 0 {
		goto g
	}
	goto Q
K:
	if l2 != 3 {
		goto al
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bm + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	goto j
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	dT = m.G1
	dU = Fn6039(m, l3, bi, b+80, b+96, l2, ai, dT+75366)
	a = m.M
	if dU < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Q
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	goto L
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	goto M
ay:
	d3 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if d3 == 0 {
		goto am
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if d4 == 0 {
		goto an
	}
	br = Q + 4
	if br != 3 {
		P = P + 16
		Q = br
		goto ax
	}
	goto j
aF:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = di + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = e
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dj + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dk + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = e
	D = ab
	goto k
R:
	dh = 0
	a9 = df
	ba = dh
	bb = dg
	bc = dh
	goto P
N:
	ab = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ab != 0 {
		goto aF
	}
	df = 0
	dg = 147
	goto R
S:
	bu = 0
	bv = Fn6050(m, bt)
	a = m.M
	if bu <= bv {
		bw = bv
		goto aq
	}
	df = bu
	dg = 146
	goto R
aJ:
	ec = m.Env.PyObject_RichCompare(m, j, aS, int32(2))
	a = m.M
	bt = ec
	goto S
aK:
	d9 = m.G35
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+100))
	eb = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, aS, j, 2)
	a = m.M
	bt = eb
	goto S
ap:
	d7 = m.G36
	if bs != d7 {
		goto aJ
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aT&1 != 0 {
		be = float64(0)
		goto O
	}
	if 15 < uint32(aT) {
		goto aK
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = base.F64_convert_i32_s(d8 * (1 - aT&2))
	goto O
ar:
	ei = m.G36
	if bx != ei {
		goto aL
	}
	ej = Fn6074(m, y, ak)
	a = m.M
	k = ej
	goto v
as:
	eh = Fn6073(m, y)
	a = m.M
	k = eh
	goto v
aL:
	ek = m.Env.PyNumber_Multiply(m, y, ak)
	a = m.M
	k = ek
	goto v
at:
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	em = m.G36
	if el != em {
		goto aM
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if bA <= 1073741823 {
		goto aN
	}
	c = k
C:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eo = m.G35
	ep = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[279])))
	if bE != eo {
		goto aO
	}
	eq = m.G5
	if am == eq {
		goto aP
	}
	gk = *(*float64)(unsafe.Add(a, uint32(am)+8))
	gl = *(*float64)(unsafe.Add(a, uint32(y)+8))
	er = m.Env.PyFloat_FromDouble(m, base.F64_mul(gk, gl))
	a = m.M
	f = er
D:
	if f != 0 {
		goto aQ
	}
	T = 0
	U = c
l:
	an = 0
	v = T
	w = an
	p = U
	q = an
	r = an
	x = 149
	s = u
	t = an
	goto a
T:
	if 1073741823 < aU {
		c = al
		goto C
	}
	bD = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		c = al
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = al
	goto C
aM:
	bC = m.Env.PyNumber_Long(m, k)
	a = m.M
	if bC != 0 {
		goto aR
	}
	a9 = 0
	ba = k
	bb = by
	bc = u
	goto P
aN:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	aU = bB
	al = k
	goto T
aR:
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = en
	al = bC
	goto T
aO:
	et = m.G36
	if bE != et {
		goto aS
	}
	eu = Fn6074(m, y, am)
	a = m.M
	f = eu
	goto D
aP:
	es = Fn6073(m, y)
	a = m.M
	f = es
	goto D
aS:
	ev = m.Env.PyNumber_Multiply(m, y, am)
	a = m.M
	f = ev
	goto D
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e6 = m.G35
	e7 = m.G1
	if b2 != e6 {
		goto aT
	}
	gn = *(*float64)(unsafe.Add(a, uint32(j)+8))
	ae = gn
m:
	fd = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), ae))
	a = m.M
	F = fd
aU:
	b3 = 150
	if F != 0 {
		goto aV
	}
	b4 = b3
aW:
	b5 = 0
	b6 = b5
	b7 = b5
	b8 = b4
aX:
	b9 = 0
	v = b6
	w = b7
	p = c
	q = h
	r = b9
	x = b8
	s = u
	t = b9
	goto a
U:
	if 1073741823 < aV {
		h = ap
		goto d
	}
	b1 = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		h = ap
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = ap
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	aV = ao
	ap = f
	goto U
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ew = m.G35
	if bF != ew {
		goto aY
	}
	ex = m.G5
	if c == ex {
		goto aZ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bG) {
		goto a0
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = ey * (1 - bG&3)
	if bH != 0 {
		goto a1
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if bI <= 1073741823 {
		goto a2
	}
	h = f
	goto d
e:
	if E == 0 {
		T = f
		U = c
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = e5
	ap = E
	goto U
aY:
	eJ = m.G36
	if bF != eJ {
		goto a3
	}
	eK = m.G5
	if c == eK {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bP) {
		goto a4
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bQ) {
		goto V
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = eL * (1 - bQ&3)
	if bR != 0 {
		goto a5
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS <= 1073741823 {
		goto a6
	}
	h = f
	goto d
aZ:
	eB = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eC)+48))
	if bJ == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto n
	}
	eD = m.G41
	eE = m.G5
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, f, eE)
	a = m.M
	if eD != bL {
		E = bL
		goto e
	}
	eF = m.G41
	bM = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bM {
		goto n
	}
	eG = m.G41
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = bN
	if bN != 0 {
		goto n
	}
	eH = m.G41
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
n:
	eI = m.G1
	bO = m.G5
	Fn6047(m, f, bO, eI+98234)
	a = m.M
	T = f
	U = bO
	goto l
G:
	gm = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_sub(gm, bf))
	a = m.M
	E = eA
	goto e
a1:
	bf = base.F64_convert_i32_s(bH)
	goto G
a0:
	dN = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dN, float64(-1)) != 0 {
		bf = dN
		goto G
	}
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		bf = float64(-1)
		goto G
	}
	T = f
	U = c
	goto l
a2:
	ao = bI + 1
	goto E
a3:
	e4 = m.Env.PyNumber_Subtract(m, f, c)
	a = m.M
	E = e4
	goto e
F:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eR)+48))
	if bW == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto o
	}
	eS = m.G41
	bY = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	if eS != bY {
		E = bY
		goto e
	}
	eT = m.G41
	bZ = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < bZ {
		goto o
	}
	eU = m.G41
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = b0
	if b0 != 0 {
		goto o
	}
	eV = m.G41
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eX
	e0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	e1 = m.G10
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, e0+98679, b)
	a = m.M
	T = f
	U = c
	goto l
V:
	eP = m.G36
	bU = *(*int32)(unsafe.Add(a, uint32(eP)+48))
	if bU == 0 {
		goto F
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if bV == 0 {
		goto F
	}
	eQ = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	E = eQ
	goto e
a4:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eO&1 == 0 {
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT <= 1073741823 {
		goto a7
	}
	h = f
	goto d
a5:
	eM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eN = m.Env.PyLong_FromSsize_t(m, eM*(1-bP&3)-bR)
	a = m.M
	E = eN
	goto e
a6:
	ao = bS + 1
	goto E
a7:
	ao = bT + 1
	goto E
a8:
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	cc = 151
	l = Fn6070(m, j, h)
	a = m.M
	if l != 0 {
		goto a9
	}
	a8 = 0
X:
	de = 0
	v = a8
	w = de
	p = c
	q = h
	r = g
	x = cc
	s = u
	t = de
	goto a
aV:
	g = Fn6070(m, e, F)
	a = m.M
	if g != 0 {
		goto a8
	}
	b6 = 0
	b7 = F
	b8 = b3
	goto aX
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[280])))
	e9 = m.G36
	if b2 != e9 {
		goto ba
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aW&1 != 0 {
		ae = float64(0)
		goto m
	}
	if 15 < uint32(aW) {
		goto bb
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = base.F64_convert_i32_s(fa * (1 - aW&2))
	goto m
ba:
	fc = m.Env.PyNumber_Subtract(m, e8, j)
	a = m.M
	F = fc
	goto aU
bb:
	dO = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(dO, float64(-1)) != 0 {
		ae = dO
		goto m
	}
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		ae = float64(-1)
		goto m
	}
	b4 = 150
	goto aW
a9:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fe = m.G35
	ff = m.G1
	if cd != fe {
		goto bc
	}
	gp = *(*float64)(unsafe.Add(a, uint32(l)+8))
	af = gp
p:
	fl = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), af))
	a = m.M
	G = fl
bd:
	if G == 0 {
		a8 = l
		goto X
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	i = Fn6070(m, e, G)
	a = m.M
	if i != 0 {
		goto be
	}
	cg = 0
	v = cg
	w = G
	p = c
	q = h
	r = g
	x = cc
	s = u
	t = cg
	goto a
bc:
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[280])))
	fh = m.G36
	if cd != fh {
		goto bf
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aX&1 != 0 {
		af = float64(0)
		goto p
	}
	if 15 < uint32(aX) {
		goto bg
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	af = base.F64_convert_i32_s(fi * (1 - aX&2))
	goto p
bf:
	fk = m.Env.PyNumber_Subtract(m, fg, l)
	a = m.M
	G = fk
	goto bd
bg:
	dP = m.Env.PyLong_AsDouble(m, l)
	a = m.M
	if base.F64_ne(dP, float64(-1)) != 0 {
		af = dP
		goto p
	}
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		af = float64(-1)
		goto p
	}
	a8 = l
	goto X
be:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fm = m.G35
	fn = m.G1
	if cj != fm {
		goto bh
	}
	gq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ag = gq
q:
	ft = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), ag))
	a = m.M
	H = ft
bi:
	V = 152
	if H != 0 {
		goto bj
	}
	ck = V
bk:
	cl = 0
	v = cl
	w = cl
	p = c
	q = h
	r = g
	x = ck
	s = u
	t = i
	goto a
bj:
	n = Fn6070(m, j, H)
	a = m.M
	if n != 0 {
		goto bl
	}
	v = H
	w = 0
	p = c
	q = h
	r = g
	x = V
	s = u
	t = i
	goto a
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[280])))
	fp = m.G36
	if cj != fp {
		goto bm
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aY&1 != 0 {
		ag = float64(0)
		goto q
	}
	if 15 < uint32(aY) {
		goto bn
	}
	fq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = base.F64_convert_i32_s(fq * (1 - aY&2))
	goto q
bm:
	fs = m.Env.PyNumber_Subtract(m, fo, h)
	a = m.M
	H = fs
	goto bi
bn:
	dQ = m.Env.PyLong_AsDouble(m, h)
	a = m.M
	if base.F64_ne(dQ, float64(-1)) != 0 {
		ag = dQ
		goto q
	}
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		ag = float64(-1)
		goto q
	}
	ck = 152
	goto bk
bl:
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fu = m.G35
	fv = m.G1
	if co != fu {
		goto bo
	}
	gr = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ah = gr
r:
	fB = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), ah))
	a = m.M
	I = fB
bp:
	if I != 0 {
		goto bq
	}
	v = 0
	w = n
	p = c
	q = h
	r = g
	x = V
	s = u
	t = i
	goto a
bo:
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[280])))
	fx = m.G36
	if co != fx {
		goto br
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aZ&1 != 0 {
		ah = float64(0)
		goto r
	}
	if 15 < uint32(aZ) {
		goto bs
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = base.F64_convert_i32_s(fy * (1 - aZ&2))
	goto r
br:
	fA = m.Env.PyNumber_Subtract(m, fw, n)
	a = m.M
	I = fA
	goto bp
bs:
	dR = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(dR, float64(-1)) != 0 {
		ah = dR
		goto r
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		ah = float64(-1)
		goto r
	}
	v = 0
	w = n
	p = c
	q = h
	r = g
	x = V
	s = u
	t = i
	goto a
bq:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto ab
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	o = Fn6070(m, e, I)
	a = m.M
	if o == 0 {
		v = I
		w = 0
		p = c
		q = h
		r = g
		x = V
		s = u
		t = i
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G36
	fE = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[283])))
	if fC != fD {
		goto bt
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0&1 == 0 {
		goto bu
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		d = c
		goto bv
	}
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	a1 = cv
	cC = c
bw:
	if 1073741823 < a1 {
		goto ad
	}
	cD = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	d = cC
bv:
	fN = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[284])))
	if d == cE {
		goto bx
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G36
	if cF != fO {
		goto by
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = fP & 1
ae:
	if a2 == 0 {
		goto bz
	}
bx:
	X = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if X != 0 {
		goto bA
	}
	as = d
	at = 155
H:
	z = 0
	A = as
	B = at
b:
	v = z
	w = 0
	p = A
	q = h
	r = g
	x = B
	s = o
	t = i
	goto a
s:
	if W != 0 {
		goto bB
	}
	as = c
	at = 153
	goto H
bC:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cw != 0 {
		goto bD
	}
	cz = cy
bE:
	cA = 6
	cB = base.I32_rem_s(cz, cA)
	fL = m.Env.PyLong_FromLong(m, cB>>31&cA+cB)
	a = m.M
	W = fL
	goto s
bt:
	fK = m.Env.PyNumber_Remainder(m, c, ct)
	a = m.M
	W = fK
	goto s
bu:
	cw = a0 & 2
	cx = int32(uint32(a0) >> 3)
	if cx == 1 {
		goto bC
	}
	if cx != 2 {
		goto bF
	}
	gf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dJ = gf<<30 | gg
	if cw != 0 {
		goto bG
	}
	dK = dJ
bH:
	dL = 6
	dM = base.I64_rem_s(dK, dL)
	fF = m.Env.PyLong_FromLongLong(m, dM>>63&dL+dM)
	a = m.M
	W = fF
	goto s
bF:
	fG = m.G36
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+48))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	fJ = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	W = fJ
	goto s
bG:
	dK = 0 - dJ
	goto bH
bD:
	cz = 0 - cy
	goto bE
bB:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = fM
	cC = W
	goto bw
c:
	av = C
	aw = d
	ax = h
	ay = g
	az = o
	aA = i
	goto au
I:
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = g
	C = ar
	goto c
bz:
	fS = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[285])))
	if d == cL {
		goto bI
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = m.G36
	if cM != fT {
		goto bJ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fU&-6 != 8 {
		goto af
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = base.B2i32(fV == 1)
ag:
	if a3 == 0 {
		goto af
	}
bI:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R != 0 {
		goto bK
	}
	as = d
	at = 157
	goto H
by:
	fQ = m.G35
	if cF == fQ {
		gs = *(*float64)(unsafe.Add(a, uint32(d)+8))
		a2 = base.F64_eq(gs, float64(0))
		goto ae
	}
	cG = 0
	fR = m.Env.PyObject_RichCompare(m, d, cE, int32(2))
	a = m.M
	cH = Fn6050(m, fR)
	a = m.M
	if cG <= cH {
		a2 = cH
		goto ae
	}
	z = cG
	A = d
	B = 154
	goto b
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = e
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = o
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		ar = X
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
	ar = X
	goto I
af:
	fY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[286])))
	if d == cS {
		goto bN
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fZ = m.G36
	if cT != fZ {
		goto bO
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f0&-6 != 8 {
		goto ah
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = base.B2i32(f1 == 2)
ai:
	if a4 == 0 {
		goto ah
	}
bN:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto bP
	}
	as = d
	at = 159
	goto H
bJ:
	fW = m.G35
	if cM == fW {
		gt = *(*float64)(unsafe.Add(a, uint32(d)+8))
		a3 = base.F64_eq(gt, float64(1))
		goto ag
	}
	cN = 0
	fX = m.Env.PyObject_RichCompare(m, d, cL, int32(2))
	a = m.M
	cO = Fn6050(m, fX)
	a = m.M
	if cN <= cO {
		a3 = cO
		goto ag
	}
	z = cN
	A = d
	B = 156
	goto b
bK:
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cP + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = i
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		ar = R
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cR + 1
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = g
	C = R
	goto c
ah:
	a5 = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[287])))
	cZ = Fn6077(m, d, f5, 3)
	a = m.M
	if a5 <= cZ {
		goto bS
	}
	z = a5
	A = d
	B = 160
	goto b
bO:
	f2 = m.G35
	if cT == f2 {
		gu = *(*float64)(unsafe.Add(a, uint32(d)+8))
		a4 = base.F64_eq(gu, float64(2))
		goto ai
	}
	cU = 0
	f3 = m.Env.PyObject_RichCompare(m, d, cS, int32(2))
	a = m.M
	cV = Fn6050(m, f3)
	a = m.M
	if cU <= cV {
		a4 = cV
		goto ai
	}
	z = cU
	A = d
	B = 158
	goto b
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cW + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = g
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cX + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = e
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cY + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = o
	C = Y
	goto c
bS:
	if cZ == 0 {
		goto bW
	}
	Z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Z != 0 {
		goto bX
	}
	z = a5
	A = d
	B = 161
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = e
	C = aq
	goto c
bW:
	a6 = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[288])))
	c3 = Fn6077(m, d, f7, 4)
	a = m.M
	if a6 <= c3 {
		goto bY
	}
	z = a6
	A = d
	B = 162
	goto b
bX:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c0 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c1 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = i
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		aq = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
	aq = Z
	goto J
bY:
	if c3 == 0 {
		goto b1
	}
	S = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if S != 0 {
		goto b2
	}
	z = a6
	A = d
	B = 163
	goto b
b1:
	a7 = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[289])))
	c7 = Fn6077(m, d, f9, 5)
	a = m.M
	if a7 <= c7 {
		goto b3
	}
	z = a7
	A = d
	B = 164
	goto b
b2:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c4 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = o
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c5 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = g
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		aq = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = e
	C = S
	goto c
b3:
	if c7 == 0 {
		goto b6
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto b7
	}
	z = a7
	A = d
	B = 165
	goto b
b6:
	db = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		C = db
		goto c
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	C = dd
	goto c
b7:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c8 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c8 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = e
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c9 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = g
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = da + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = i
	C = aa
	goto c
}
func Fn6360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eS, b, bp, eT, ao, bq, aO, br, aP, bs, eU, bt, eV, aQ, bu, aR int32
	var bv, ap, eW, eX, eY, eZ, bw, e0, bx, aS, aT, by, e1, bz, bA, aU int32
	var L, N, e2, e3, e4, e5, bB, bC, x, s, e6, aV, e7, U, bD, bE int32
	var e8, e9, fa, bF, y, bG, bH, bI, fb, bJ, fc, aW, fd, V, bK, bL int32
	var fe, ff, fg, bM, j, fh, fi, aX, aY, bN, bO, bP, bQ, O, W, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, fj, aZ, fk, X, b0, b1, fl, fm int32
	var fn, b2, z, b3, b4, b5, b6, b7, b8, b9, ca, fo, a0, fp, Y, cb int32
	var cc, fq, fr, fs, cd, k, ft, fu, a1, a2, ce, cf, cg, ch, P, Z int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aq, cs, fv, ct, cu, A int32
	var fw, fx, cv, cw, cx, cy, B, cz, fy, aa, fz, fA, fB, fC, fD, ab int32
	var cA, cB, fE, fF, c, cC, cD, ac, cE, cF, cG, cH, fG, a3, fH, ad int32
	var cI, cJ, fI, fJ, fK, cK, cL, cM, cN, C, cO, cP, cQ, cR, fL, cS int32
	var fM, a4, fN, ae, cT, cU, fO, fP, fQ, cV, fR, a5, fS, af, cW, cX int32
	var fT, fU, fV, cY, D, cZ, c0, c1, c2, c3, fW, a6, fX, ag, c4, c5 int32
	var fY, fZ, f0, c6, f1, a7, f2, c7, f3, f4, f5, f6, Q, a8, f7, f8 int32
	var ah, c8, c9, da, db, dc, dd, de, df, dg, l, f9, ga, a9, ba, dh int32
	var di, dj, dk, E, R, dl, dm, gb, gc, F, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, n, gd, ge, bb, bc, dy, dz, dA, dB, S, G int32
	var dC, dD, gf, gg, H, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var ai, aj, ak, al, dP, f, t, dQ, gh, gi, dR, dS, ar, dT, gj, dU int32
	var h, dV, bd, i, o, gk, gl, dW, gm, be, dX, bf, dY, bg, dZ, bh int32
	var d0, d1, gn, gp, gq, d2, d3, d4, d5, p, as, d6, d7, gr, d8, gs int32
	var d9, gt, gu, g, ea, gv, gw, eb, at, ec, gx, gy, gz, gA, au, ed int32
	var ee, ef, eg, eh, ei, av, bi, bj, bk, aw, ax, ay, az, ej, aA, aB int32
	var aC, aD, aE, aF, ek, el, em, en, eo, ep, eq, er, es, et, q, r int32
	var I, J, T, K, eu, ev, ew, ex, ey, ez, bl, eA, gB, bm, aG, aH int32
	var bn, aI, eB, d, e, eC, eD, eE, u, v, w, eF, eG, eH, eI, aJ int32
	var eJ, eK, aK, eL, eM, am, aL, gC, gD, gE, aM, eN, eO, aN, eP, eQ int32
	var eR, an int32
	var gF, bo int64
	_, _, _ = eY, fw, gE
	eS = m.G0
	b = eS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bp = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	gF = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gF
	if l3 == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto d
	}
	if ao == 0 {
		goto D
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto E
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 19639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 24710
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, ap+98279, b)
	a = m.M
e:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ
	if eQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	eR = m.G1
	Fn6214(m, eR+19614, 149, eR+2050)
	a = m.M
	an = 0
f:
	m.G0 = b + 80
	return an
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eN {
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eO
	if eO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 19639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 24710
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aL+98279, b+32)
	a = m.M
	goto d
ay:
	am = L + 2
	goto b
az:
	am = L + 3
	goto b
g:
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[292])))
	aV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[293])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aV, e7)
	a = m.M
	if U == 0 {
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		y = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bD + 1
	y = U
F:
	bG = Fn6361(m, x, y)
	a = m.M
	if 0 <= bG {
		goto aB
	}
	b5 = y
	b6 = 0
	b7 = 150
aC:
	aw = b5
	ax = b6
	ay = b7
	az = 0
m:
	ej = 0
	aA = aw
	aB = ej
	aC = ej
	aD = ax
	aE = ay
	aF = az
aD:
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ek <= 1073741823 {
		goto aE
	}
	q = aB
	r = 0
	I = aC
	J = aD
	T = aE
	K = aF
c:
	if q == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	ey = m.G1
	Fn6214(m, ey+19614, T, ey+2050)
	a = m.M
	if J == 0 {
		eD = I
		eE = K
		goto G
	}
	ez = I
	bl = J
	eA = K
aF:
	gB = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = gB
	aG = 0
	aH = ez
	bn = bl
	aI = eA
aG:
	if 1073741823 < bm {
		u = aG
		v = aH
		w = aI
		goto h
	}
	eB = bm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eB
	if eB != 0 {
		u = aG
		v = aH
		w = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	u = aG
	v = aH
	w = aI
h:
	if w == 0 {
		goto p
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto p
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eG
	if eG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	eH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eH {
		goto q
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eI
	if eI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		goto r
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eJ {
		goto r
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eK
	if eK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK == 0 {
		an = u
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eL {
		an = u
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM
	if eM != 0 {
		an = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	an = u
	goto f
H:
	bx = (2 - l2) & 3
	if bx == 0 {
		aU = l2
		goto aH
	}
	aS = l2
	aT = b + 56 + l2<<2
	by = bx
aI:
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if e1 == 0 {
		am = aS
		goto b
	}
	bz = aS + 1
	bA = by + -1
	if bA != 0 {
		aS = bz
		aT = aT + 4
		by = bA
		goto aI
	}
	aU = bz
aH:
	if uint32(l2+1) < 3 {
		goto g
	}
	L = aU
	N = b + 56 + aU<<2
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if e2 == 0 {
		am = L
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if e3 != 0 {
		goto aK
	}
	am = L + 1
	goto b
av:
	eZ = m.G1
	bw = 0
	e0 = Fn6335(m, l3, bq, b+64, b+56, l2, ao, eZ+19639, bw)
	a = m.M
	if e0 < bw {
		goto d
	}
	goto H
D:
	if l2 != 2 {
		goto ax
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bu + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto g
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	eU = m.G1
	bt = 0
	eV = Fn6335(m, l3, bq, b+64, b+56, l2, ao, eU+19639, bt)
	a = m.M
	if eV < bt {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto H
aw:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto E
aK:
	e4 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if e4 == 0 {
		goto ay
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if e5 == 0 {
		goto az
	}
	bB = L + 4
	if bB != 2 {
		L = bB
		N = N + 16
		goto aJ
	}
	goto g
G:
	u = 0
	v = eD
	w = eE
	goto h
a:
	eC = m.G1
	Fn6214(m, eC+19614, d, eC+2050)
	a = m.M
	eD = 0
	eE = e
	goto G
I:
	d = 150
	e = 0
	goto a
aA:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aP
	}
	e8 = m.G11
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bE, e9)
	a = m.M
	if fa == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bF = Fn6217(m, aV)
	a = m.M
	if bF == 0 {
		goto I
	}
	y = bF
	goto F
J:
	d = 151
	e = 0
	goto a
K:
	d = 152
	e = 0
	goto a
L:
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	q = eo
	r = ep
	I = eq
	J = er
	T = es
	K = et
	goto c
M:
	d = 153
	e = 0
	goto a
aQ:
	aw = ar
	ax = f
	ay = 165
	az = t
	goto m
s:
	aA = h
	aB = bi
	aC = bj
	aD = f
	aE = bk
	aF = t
	goto aD
aR:
	eh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eh <= 1073741823 {
		goto aS
	}
	q = aj
	r = ak
	I = dP
	J = 0
	T = al
	K = c
	goto c
i:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gh = m.G20
	if dQ == gh {
		goto aT
	}
	gi = m.G21
	if dQ != gi {
		goto aU
	}
aT:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		dS = 0
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dR + 1
	dS = 0
aV:
	h = s
	dV = 0
	bd = dS
aW:
	i = 0
	o = dV
t:
	if bd != 0 {
		goto aX
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gl = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gk != gl {
		goto aY
	}
	if dW <= o {
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	be = *(*int32)(unsafe.Add(a, uint32(gm+o<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if dX < 1073741824 {
		bg = be
		dZ = dX
		goto N
	}
	bh = be
O:
	p = bh
	as = o + 1
aZ:
	if i == 0 {
		goto u
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto u
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	gr = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[294])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if d9 == 0 {
		goto a0
	}
	gt = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, p, d8)
	a = m.M
	g = gt
a1:
	ea = 166
	if g != 0 {
		goto a2
	}
	bi = 0
	bj = p
	bk = ea
	goto s
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if b4 == 0 {
		goto a4
	}
	ca = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[292])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[295])))
	fp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a0, fp)
	a = m.M
	if Y == 0 {
		goto a5
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		k = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
	k = Y
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fu = m.G43
	if ft == fu {
		goto a6
	}
	P = 0
	Z = k
	ci = b + 68
	cj = -2147483648
a7:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cl = Fn6204(m, Z, ci, cj)
	a = m.M
	if P == ck {
		goto v
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		goto v
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cn
	if cn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	cq = 0
	if cl != 0 {
		f = cl
		t = cq
		goto i
	}
	d = 153
	e = cq
	goto a
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	fb = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[292])))
	if bG == 0 {
		goto a8
	}
	fc = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[296])))
	fd = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, aW, fd)
	a = m.M
	if V == 0 {
		goto a9
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		j = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	j = V
T:
	fh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fi = m.G43
	if fh == fi {
		goto ba
	}
	O = 0
	W = j
	bR = b + 68
	bS = -2147483648
bb:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bU = Fn6204(m, W, bR, bS)
	a = m.M
	if O == bT {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	bZ = 0
	if bU != 0 {
		f = bU
		t = bZ
		goto i
	}
	d = 151
	e = bZ
	goto a
a8:
	fj = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[297])))
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, aZ, fk)
	a = m.M
	if X == 0 {
		goto bc
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		z = X
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b0 + 1
	z = X
V:
	b3 = 0
	b4 = Fn6361(m, x, z)
	a = m.M
	if b3 <= b4 {
		goto a3
	}
	b5 = z
	b6 = b3
	b7 = 152
	goto aC
a9:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto bd
	}
	fe = m.G11
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bL, ff)
	a = m.M
	if fg == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	bM = Fn6217(m, aW)
	a = m.M
	if bM == 0 {
		goto J
	}
	j = bM
	goto T
ba:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bN + 1
be:
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bf:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	O = aY
	W = aX
	bR = b + 64
	bS = 1
	goto bb
bc:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto bg
	}
	fl = m.G11
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, b1, fm)
	a = m.M
	if fn == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	b2 = Fn6217(m, aZ)
	a = m.M
	if b2 == 0 {
		goto K
	}
	z = b2
	goto V
a4:
	cr = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[298])))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[299])))
	if cs < 1 {
		goto X
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fv != 28 {
		goto X
	}
	ct = m.G1
	cu = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[299]))) = cu
	A = *(*int32)(unsafe.Add(a, uint32(ct+821588+cu<<2)+1624))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bo
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(A))) = bo
	fw = m.Env.PyObject_Init(m, A, aq)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	B = A
bh:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cz + 1
bi:
	fy = m.G2
	aa = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[300])))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[301])))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[302])))
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[303])))
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[304])))
	ab = Fn6363(m, fz, fy+3536, fA, B, fB, fC, fD)
	a = m.M
	if ab == 0 {
		ac = B
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	c = Fn6204(m, fF, b+68, -2147483647)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	if c != 0 {
		goto bj
	}
	d = 155
	e = 0
	goto a
a5:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bk
	}
	fq = m.G11
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cc, fr)
	a = m.M
	if fs == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cd = Fn6217(m, a0)
	a = m.M
	if cd == 0 {
		goto M
	}
	k = cd
	goto Q
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ce {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ce + 1
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cf {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cf + 1
bm:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	P = a2
	Z = a1
	ci = b + 64
	cj = 1
	goto a7
ab:
	dP = 0
	if ai != 0 {
		goto aR
	}
	q = aj
	r = ak
	I = dP
	J = 0
	T = al
	K = c
	goto c
y:
	gd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ge = m.G43
	if gd == ge {
		goto bn
	}
	S = n
	G = 0
	dC = b + 68
	dD = -2147483647
bo:
	gf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	gg = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[306])))
	if H == 0 {
		dN = S
		dO = G
		goto bp
	}
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dE + 1
bq:
	dF = m.Env.PyObject_Vectorcall(m, S, dC, dD, H)
	a = m.M
	if G == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto ac
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dJ
	if dJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto ad
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	if dF != 0 {
		f = dF
		t = c
		goto i
	}
	dM = 0
	dN = dM
	dO = dM
bp:
	ai = dN
	aj = dO
	ak = 0
	al = 159
	goto ab
A:
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ga = m.G43
	if f9 == ga {
		goto br
	}
	E = 0
	R = l
	dl = b + 68
	dm = -2147483647
bs:
	gb = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	gc = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[306])))
	if F == 0 {
		dw = E
		dx = R
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dn + 1
bu:
	do = m.Env.PyObject_Vectorcall(m, R, dl, dm, F)
	a = m.M
	if E == 0 {
		goto B
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		goto B
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dq
	if dq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dr {
		goto ae
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ds
	if ds != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	if do != 0 {
		f = do
		t = c
		goto i
	}
	dv = 0
	dw = dv
	dx = dv
bt:
	ai = dw
	aj = 0
	ak = dx
	al = 161
	goto ab
ag:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	d = df
	e = dg
	goto a
C:
	cO = 0
	cP = Fn6361(m, x, C)
	a = m.M
	if cO <= cP {
		goto bv
	}
	aw = C
	ax = cO
	ay = 158
	az = c
	goto m
bw:
	cL = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cL
	cM = 0
	cN = 156
	if cL != 0 {
		d = cN
		e = cM
		goto a
	}
	de = ac
	df = cN
	dg = cM
	goto ag
bj:
	cH = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[292])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[307])))
	fH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fG, a3, fH)
	a = m.M
	if ad == 0 {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		C = ad
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI + 1
	C = ad
	goto C
x:
	cE = 156
	cF = m.G1
	Fn6214(m, cF+27899, cE, cF+2050)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cG <= 1073741823 {
		goto bw
	}
	d = cE
	e = 0
	goto a
X:
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	cv = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, aq, 0)
	a = m.M
	if cv != 0 {
		B = cv
		goto bh
	}
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		ac = cw
		goto x
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	ac = cy
	goto x
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ah
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cJ, fJ)
	a = m.M
	if fK != 0 {
		goto by
	}
	d = 158
	e = c
	goto a
ah:
	cK = Fn6217(m, a3)
	a = m.M
	if cK != 0 {
		C = cK
		goto C
	}
	d = 158
	e = c
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bv:
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	fL = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[292])))
	if cP == 0 {
		goto bz
	}
	fM = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[308])))
	fN = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, cS, a4, fN)
	a = m.M
	if ae == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		n = ae
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT + 1
	n = ae
	goto y
bz:
	fR = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[309])))
	fS = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, cS, a5, fS)
	a = m.M
	if af == 0 {
		goto bB
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		D = af
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cW + 1
	D = af
aj:
	cZ = 0
	c0 = Fn6361(m, x, D)
	a = m.M
	if cZ <= c0 {
		goto bC
	}
	aw = D
	ax = cZ
	ay = 160
	az = c
	goto m
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ak
	}
	fO = m.G11
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, cU, fP)
	a = m.M
	if fQ != 0 {
		goto bD
	}
	d = 159
	e = c
	goto a
ak:
	cV = Fn6217(m, a4)
	a = m.M
	if cV != 0 {
		n = cV
		goto y
	}
	d = 159
	e = c
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bB:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto al
	}
	fT = m.G11
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cX, fU)
	a = m.M
	if fV != 0 {
		goto bE
	}
	d = 160
	e = c
	goto a
al:
	cY = Fn6217(m, a5)
	a = m.M
	if cY != 0 {
		D = cY
		goto aj
	}
	d = 160
	e = c
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bC:
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c1 {
		goto am
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c2
	if c2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	if c0 == 0 {
		goto bF
	}
	c3 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[292])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[308])))
	fX = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a6, fX)
	a = m.M
	if ag == 0 {
		goto bG
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		l = ag
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c4 + 1
	l = ag
	goto A
bF:
	f1 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[310])))
	f2 = m.G5
	if a7 == f2 {
		goto bH
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	f4 = m.G17
	if c7 == f4 {
		goto an
	}
	if f3&268435456 == 0 {
		goto an
	}
bH:
	f5 = m.Env.PyNumber_Remainder(m, a7, x)
	a = m.M
	Q = f5
bI:
	a8 = 163
	if Q == 0 {
		d = a8
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	f7 = m.G25
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ah = Fn6204(m, f8, b+68, -2147483647)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto ao
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if ah == 0 {
		d = a8
		e = c
		goto a
	}
	da = 0
	Fn6248(m, ah, da, da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < db {
		d = a8
		e = c
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc
	dd = 163
	if dc != 0 {
		d = dd
		e = c
		goto a
	}
	de = ah
	df = dd
	dg = c
	goto ag
bG:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto ap
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, c5, fZ)
	a = m.M
	if f0 != 0 {
		goto bJ
	}
	d = 161
	e = c
	goto a
ap:
	c6 = Fn6217(m, a6)
	a = m.M
	if c6 != 0 {
		l = c6
		goto A
	}
	d = 161
	e = c
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
an:
	f6 = m.Env.PyUnicode_Format(m, a7, x)
	a = m.M
	Q = f6
	goto bI
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dh + 1
bK:
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
bL:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto aq
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	E = ba
	R = a9
	dl = b + 64
	dm = 2
	goto bs
bn:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dy {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dy + 1
bM:
	dz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dz + 1
bN:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto ar
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	S = bb
	G = bc
	dC = b + 64
	dD = 2
	goto bo
aU:
	ar = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if ar == 0 {
		dT = m.G1
		Fn6214(m, dT+19614, 165, dT+2050)
		a = m.M
		ez = 0
		bl = f
		eA = t
		goto aF
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if dU == 0 {
		goto aQ
	}
	h = ar
	dV = -1
	bd = dU
	goto aW
j:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d4 <= 1073741823 {
		goto bO
	}
	u = f
	v = i
	w = t
	goto h
aX:
	d0 = m.T0[bd].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if d0 != 0 {
		p = d0
		as = o
		goto aZ
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto j
	}
	gn = m.G22
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = Fn6237(m, d1, gp)
	a = m.M
	if gq != 0 {
		goto bP
	}
	bi = 0
	bj = i
	bk = 165
	goto s
N:
	*(*int32)(unsafe.Add(a, uint32(bg))) = dZ + 1
	bh = bg
	goto O
aY:
	if dW <= o {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+16+o<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dY {
		bh = bf
		goto O
	}
	bg = bf
	dZ = dY
	goto N
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bO:
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	bm = d5
	aG = f
	aH = i
	bn = f
	aI = t
	goto aG
a0:
	gu = m.Env.PyObject_GetAttr(m, p, d8)
	a = m.M
	g = gu
	goto a1
a2:
	gv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gw = m.G20
	if gv != gw {
		goto bQ
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eb <= at {
		goto at
	}
	if at <= eb>>1 {
		goto at
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ec + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at + 1
	gx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gx+at<<2))) = f
k:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		i = p
		o = as
		goto t
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eg
	if eg != 0 {
		i = p
		o = as
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = p
	o = as
	goto t
bS:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto k
au:
	bi = g
	bj = p
	bk = ea
	goto s
bQ:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	au = m.Env.PyObject_VectorcallMethod(m, gA, b+64, int32(-2147483646), int32(0))
	a = m.M
	if au != 0 {
		goto bS
	}
	goto au
at:
	gy = m.Env.PyList_Append(m, g, f)
	a = m.M
	if gy < 0 {
		goto au
	}
	goto k
aS:
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei
	av = 0
	if ei != 0 {
		q = aj
		r = ak
		I = av
		J = av
		T = al
		K = c
		goto c
	}
	en = ai
	eo = aj
	ep = ak
	eq = av
	er = av
	es = al
	et = c
	goto L
aE:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = el
	em = 0
	if el != 0 {
		q = aB
		r = em
		I = aC
		J = aD
		T = aE
		K = aF
		goto c
	}
	en = aA
	eo = aB
	ep = em
	eq = aC
	er = aD
	es = aE
	et = aF
	goto L
}
func Fn7625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gy, b, c9, gz, a6, da, ci, db, cj, dc, ck, gA, gB, cl, dd, cm int32
	var de, a7, gC, gD, gE, cn, gF, gG, df, co, cp, dg, gH, dh, di, cq int32
	var an, ao, gI, gJ, gK, gL, dj, ap, az, gM, gN, gO, gP, dk, dl, dm int32
	var gQ, a8, gR, dn, gS, gT, c, do, d, a9, cr, dp, aA, cs, gU, gV int32
	var dq, gW, gX, ct, gY, gZ, dr, g0, ds, g1, g2, g3, g4, A, dt, du int32
	var dv, i, g5, cu, dw, dx, cv, ba, aB, t, aq, bb, u, f, dy, dz int32
	var g6, g7, dA, g8, g9, e, dB, dC, dD, dE, dF, dG, dH, ha, hb, hc int32
	var hd, h, aC, cw, dI, he, hf, ar, cx, dJ, dK, dL, hg, hh, hi, hj int32
	var hk, hl, hm, hn, dM, dN, ho, as, v, dO, dP, dQ, dR, hp, hq, hr int32
	var hs, j, dS, dT, dU, dV, dW, dX, dY, dZ, ht, cy, hu, aD, d0, d1 int32
	var hv, hw, hx, d2, V, d3, d4, d5, d6, at, hy, cz, W, hz, d7, cA int32
	var d8, cB, d9, hA, X, o, p, ea, eb, hB, cC, hC, aE, ec, ed, hD int32
	var hE, hF, ee, w, hG, hH, bc, cD, ef, eg, eh, ei, aF, ej, ek, el int32
	var em, B, bd, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var cE, hI, hJ, eA, eB, be, bf, eC, eD, cF, eE, hK, k, hL, Y, hM int32
	var r, hN, hO, hP, aG, cG, cH, eF, eG, cI, cJ, eH, cK, hQ, cL, eI int32
	var hR, eJ, cM, eK, cN, cO, eL, eM, cP, eN, hS, q, bg, hT, hU, eO int32
	var bh, eP, eQ, eR, hV, eS, hW, eT, eU, eV, bi, eW, eX, eY, eZ, hX int32
	var aH, e0, hY, e1, hZ, h0, e2, bj, e3, e4, e5, e6, cQ, e7, e8, e9 int32
	var cR, fa, aI, g, fb, fc, h1, h2, aJ, fd, fe, ff, fg, fh, h3, au int32
	var cS, h4, h5, bk, fi, fj, fk, fl, fm, cT, fn, fo, fp, l, n, x int32
	var aK, fq, fr, h6, h7, y, fs, ft, aL, fu, fv, bl, fw, h8, h9, fx int32
	var fy, fz, fA, ia, ib, z, fB, fC, fD, fE, bm, fF, ic, id, fG, fH int32
	var cU, ie, fI, ig, ih, cV, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, C, D, E, F, G, H, I, fJ, av, aw, fK, ax, ay, fL, ii int32
	var ij, ik, fM, fN, fO, fP, il, im, fQ, aM, by, bz, bA, bB, bC, bD int32
	var bE, bF, fR, fS, Z, aa, ab, ac, ad, ae, af, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, J, K, L, N, O, P, Q, R int32
	var S, T, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, f6, f7, bQ, bR int32
	var bS, bT, bU, bV, bW, ag, bX, f8, f9, cW, cX, cY, cZ, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, ga, c0, c1, c2, c3, c4, c5, c6, bY, in int32
	var bZ, b0, b1, b2, b3, b4, b5, c7, c8, gb, aW, aX, aY, aZ, a0, a1 int32
	var a2, b6, b7, b8, b9, ca, cb, cc, gc, gd, ah, ai, aj, ak, al, am int32
	var ge, gf, gg, gh, gi, gj, gk, gl, U, s, cd, gm, gn, ce, gp, gq int32
	var a3, cf, io, ip, iq, cg, gr, gs, ch, gt, gu, gv, a4, a5 int32
	var ir, is, it, gw, gx int64
	var iu float64
	_, _ = gE, iq
	gy = m.G0
	b = gy - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	c9 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gz
	ir = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ir
	if l3 == 0 {
		goto U
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto g
	}
	if a6 == 0 {
		goto U
	}
	da = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto V
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 3425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 24710
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a7+98279, b)
	a = m.M
h:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ch == 0 {
		goto s
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gt {
		goto s
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gu
	if gu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
s:
	gv = m.G1
	Fn7465(m, gv+3421, 219, gv+1473)
	a = m.M
	a4 = 0
	a5 = b
i:
	m.G0 = a5 + 96
	return a4
g:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cg == 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gr {
		goto h
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gs
	if gs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf + 3425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf + 24710
	io = m.G10
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, cf+98279, b+32)
	a = m.M
	goto g
aI:
	a3 = an + 2
	goto e
aJ:
	a3 = an + 3
	goto e
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gM = m.G31
	if az == gM {
		goto W
	}
	gN = m.G30
	if az == gN {
		goto W
	}
	gO = m.G5
	if az != gO {
		goto aK
	}
W:
	gP = m.G31
	dm = base.B2i32(az == gP)
aL:
	gQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dm == 0 {
		goto aM
	}
	gR = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[314])))
	if a8 == 0 {
		goto aN
	}
	gS = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ap, dn)
	a = m.M
	c = gS
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	do = 0
	if c != 0 {
		goto aP
	}
	cY = do
	cZ = 221
X:
	aN = 0
	aO = aN
	aP = aN
	aQ = b
	aR = aN
	aS = aN
	aT = cY
	aU = cZ
	aV = aN
k:
	ga = m.G1
	Fn7465(m, ga+3421, aU, ga+1473)
	a = m.M
	c0 = aO
	c1 = aP
	c2 = 0
	c3 = aQ
	c4 = aR
	c5 = aS
	c6 = aT
	bY = aV
aQ:
	if bY == 0 {
		aW = c0
		aX = c1
		aY = c2
		aZ = c3
		a0 = c4
		a1 = c5
		a2 = c6
		goto t
	}
	in = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = c0
	b0 = c1
	b1 = c2
	b2 = c3
	b3 = c4
	b4 = c5
	b5 = c6
	c7 = in
	c8 = bY
aR:
	if 1073741823 < c7 {
		aW = bZ
		aX = b0
		aY = b1
		aZ = b2
		a0 = b3
		a1 = b4
		a2 = b5
		goto t
	}
	gb = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = gb
	if gb != 0 {
		aW = bZ
		aX = b0
		aY = b1
		aZ = b2
		a0 = b3
		a1 = b4
		a2 = b5
		goto t
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	aW = bZ
	aX = b0
	aY = b1
	aZ = b2
	a0 = b3
	a1 = b4
	a2 = b5
t:
	if a1 == 0 {
		ah = aW
		ai = aX
		aj = aY
		ak = aZ
		al = a0
		am = a2
		goto u
	}
	b6 = aW
	b7 = aX
	b8 = aY
	b9 = aZ
	ca = a0
	cb = a1
	cc = a2
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gc {
		ah = b6
		ai = b7
		aj = b8
		ak = b9
		al = ca
		am = cc
		goto u
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gd
	if gd != 0 {
		ah = b6
		ai = b7
		aj = b8
		ak = b9
		al = ca
		am = cc
		goto u
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	ah = b6
	ai = b7
	aj = b8
	ak = b9
	al = ca
	am = cc
u:
	if ai == 0 {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ge {
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf
	if gf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gg {
		goto w
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gh
	if gh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	gi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gi {
		goto x
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gj
	if gj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if am == 0 {
		U = aj
		s = ak
		goto l
	}
	gk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gk {
		U = aj
		s = ak
		goto l
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gl
	if gl != 0 {
		U = aj
		s = ak
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	U = aj
	s = ak
l:
	cd = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if cd == 0 {
		goto y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gm {
		goto y
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gn
	if gn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if ce == 0 {
		a4 = U
		a5 = s
		goto i
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gp {
		a4 = U
		a5 = s
		goto i
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gq
	if gq != 0 {
		a4 = U
		a5 = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	a4 = U
	a5 = s
	goto i
Y:
	df = (2 - l2) & 3
	if df == 0 {
		cq = l2
		goto aT
	}
	co = l2
	cp = b + 56 + l2<<2
	dg = df
aU:
	gH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if gH == 0 {
		a3 = co
		goto e
	}
	dh = co + 1
	di = dg + -1
	if di != 0 {
		co = dh
		cp = cp + 4
		dg = di
		goto aU
	}
	cq = dh
aT:
	if uint32(l2+1) < 3 {
		goto j
	}
	an = cq
	ao = b + 56 + cq<<2
aV:
	gI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if gI == 0 {
		a3 = an
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if gJ != 0 {
		goto aW
	}
	a3 = an + 1
	goto e
aF:
	cn = 0
	gF = m.G1
	gG = Fn7598(m, l3, da, b+64, cn, b+56, l2, a6, gF+3425, cn)
	a = m.M
	if gG < cn {
		goto g
	}
	goto Y
U:
	if l2 != 2 {
		goto aH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dd + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	de = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < de {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = de + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	goto j
V:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dc {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dc + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	ck = 0
	gA = m.G1
	gB = Fn7598(m, l3, da, b+64, ck, b+56, l2, a6, gA+3425, ck)
	a = m.M
	if gB < ck {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto Y
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < db {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = db + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	goto V
aW:
	gK = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if gK == 0 {
		goto aI
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if gL == 0 {
		goto aJ
	}
	dj = an + 4
	if dj != 2 {
		an = dj
		ao = ao + 16
		goto aV
	}
	goto j
aK:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if dk <= dl {
		dm = dl
		goto aL
	}
	cY = dk
	cZ = 220
	goto X
z:
	cX = 0
	aO = cX
	aP = cX
	aQ = b
	aR = cX
	aS = d
	aT = cW
	aU = 224
	aV = c
	goto k
m:
	if ag == 0 {
		goto A
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		goto A
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	aO = bU
	aP = bQ
	aQ = bR
	aR = bX
	aS = bS
	aT = bT
	aU = bV
	aV = bW
	goto k
Z:
	f6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f6 {
		bQ = bG
		bR = bH
		bS = bI
		bT = bJ
		bU = bK
		bV = bL
		bW = bM
		ag = bO
		bX = bP
		goto m
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = f7
	if f7 != 0 {
		bQ = bG
		bR = bH
		bS = bI
		bT = bJ
		bU = bK
		bV = bL
		bW = bM
		ag = bO
		bX = bP
		goto m
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	bW = bM
	ag = bO
	bX = bP
	goto m
b:
	if R == 0 {
		bQ = J
		bR = K
		bS = L
		bT = N
		bU = O
		bV = P
		bW = Q
		ag = S
		bX = T
		goto m
	}
	bG = J
	bH = K
	bI = L
	bJ = N
	bK = O
	bL = P
	bM = Q
	bN = R
	bO = S
	bP = T
	goto Z
aa:
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	J = fV
	K = fX
	L = fY
	N = fZ
	O = f0
	P = f1
	Q = f2
	R = f3
	S = f4
	T = f5
	goto b
n:
	if aa == 0 {
		J = Z
		K = b
		L = d
		N = ab
		O = ac
		P = ad
		Q = c
		R = i
		S = ae
		T = af
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fT {
		J = Z
		K = b
		L = d
		N = ab
		O = ac
		P = ad
		Q = c
		R = i
		S = ae
		T = af
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fU
	if fU != 0 {
		J = Z
		K = b
		L = d
		N = ab
		O = ac
		P = ad
		Q = c
		R = i
		S = ae
		T = af
		goto b
	}
	fV = Z
	fW = aa
	fX = b
	fY = d
	fZ = ab
	f0 = ac
	f1 = ad
	f2 = c
	f3 = i
	f4 = ae
	f5 = af
	goto aa
ab:
	fR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fR {
		Z = bz
		aa = bA
		ab = bB
		ac = bC
		ad = bD
		ae = bE
		af = bF
		goto n
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fS
	if fS != 0 {
		Z = bz
		aa = bA
		ab = bB
		ac = bC
		ad = bD
		ae = bE
		af = bF
		goto n
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	Z = bz
	aa = bA
	ab = bB
	ac = bC
	ad = bD
	ae = bE
	af = bF
	goto n
ac:
	aM = 0
	by = A
	bz = dv
	bA = aM
	bB = aM
	bC = aM
	bD = 224
	bE = aM
	bF = aM
	goto ab
ad:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto ae
	}
	ii = m.G22
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = Fn7464(m, fL, ij)
	a = m.M
	if ik != 0 {
		goto a1
	}
	bG = aw
	bH = b
	bI = d
	bJ = ay
	bK = av
	bL = 224
	bM = c
	bN = i
	bO = 0
	bP = ax
	goto Z
a2:
	av = l
	aw = e
	fK = base.B2i32(aK == 0)
	ax = n
	ay = x
	goto ad
c:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fJ == 0 {
		Z = C
		aa = D
		ab = E
		ac = F
		ad = G
		ae = H
		af = I
		goto n
	}
	by = fJ
	bz = C
	bA = D
	bB = E
	bC = F
	bD = G
	bE = H
	bF = I
	goto ab
o:
	C = e
	D = bt
	E = bv
	F = bs
	G = bw
	H = bx
	I = bu
	goto c
p:
	bs = bn
	bt = 0
	bu = bo
	bv = bp
	bw = bq
	bx = br
	goto o
af:
	C = e
	D = 0
	E = f
	F = h
	G = 226
	H = aC
	I = j
	goto c
aM:
	ie = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[315])))
	if a8 == 0 {
		goto a3
	}
	ig = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ap, fI)
	a = m.M
	cV = ig
a4:
	if cV != 0 {
		U = cV
		s = b
		goto l
	}
	cY = 0
	cZ = 240
	goto X
aN:
	gT = m.Env.PyObject_GetAttr(m, ap, dn)
	a = m.M
	c = gT
	goto aO
aP:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d == 0 {
		a9 = 0
		aO = a9
		aP = a9
		aQ = b
		aR = a9
		aS = a9
		aT = do
		aU = 222
		aV = c
		goto k
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	dp = m.Env.PyObject_Size(m, c)
	a = m.M
	if dp == -1 {
		cW = cr
		goto z
	}
	aA = m.Env.PyLong_FromSsize_t(m, dp)
	a = m.M
	if aA == 0 {
		cW = cr
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	cs = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gV
	dq = b + 64 | 4
	gW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[318])))
	gX = m.G53
	ct = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if gW != ct {
		goto a5
	}
	dr = 24
a6:
	g0 = m.G53
	ds = *(*int32)(unsafe.Add(a, uint32(g0+dr)))
	if ds == 0 {
		goto ag
	}
	g1 = m.G53
	g2 = m.T0[ds].(func(*base.Module, int32, int32, int32, int32) int32)(m, g1, dq, -2147483645, 0)
	a = m.M
	A = g2
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	if A != 0 {
		goto a8
	}
	cW = 0
	goto z
ag:
	g3 = m.G53
	g4 = m.Env.PyObject_VectorcallDict(m, g3, dq, int32(-2147483645), int32(0))
	a = m.M
	A = g4
	goto a7
a5:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if gY&8 == 0 {
		goto ag
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	dr = gZ
	goto a6
a8:
	dv = 0
	i = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if i == dv {
		goto ac
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	if cu == 0 {
		goto ac
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto ai
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cv
	if cv == 0 {
		ba = 0
		av = ba
		aw = ba
		fK = 1
		ax = ba
		ay = ba
		goto ad
	}
	aB = 0
	t = aB
	aq = aB
	bb = cv
	u = aB
	f = aB
	dy = aB
a9:
	dz = m.G5
	if bb == dz {
		e = dz
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	g7 = m.G36
	if g6 == g7 {
		e = bb
		goto B
	}
	dA = 0
	g8 = Fn7626(m, b+92)
	a = m.M
	if dA <= g8 {
		goto ba
	}
	C = aq
	D = 0
	E = f
	F = t
	G = 224
	H = dA
	I = u
	goto c
B:
	if aq == 0 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dC
	if dC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+56))
	if dG == dD {
		goto aj
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dH == 0 {
		goto aj
	}
	ha = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	h = ha
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aC = 0
	cw = 225
	if h == aC {
		bn = t
		bo = u
		bp = f
		bq = cw
		br = aC
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	he = m.G36
	hf = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[319])))
	if dI != he {
		goto bb
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cx&1 == 0 {
		goto bc
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		v = ar
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ + 1
	v = ar
al:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+52))
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)+56))
	if dQ == 0 {
		goto am
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if dR == 0 {
		goto am
	}
	hp = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	j = hp
an:
	if j == 0 {
		bs = t
		bt = v
		bu = u
		bv = f
		bw = cw
		bx = aC
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	if t == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
	if u == dW {
		goto E
	}
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dX {
		goto E
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	dZ = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[320])))
	cy = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[321])))
	hu = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ht, cy, hu)
	a = m.M
	if aD == 0 {
		goto bd
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		V = aD
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0 + 1
	V = aD
ap:
	d3 = 0
	d4 = Fn7627(m, h, V)
	a = m.M
	if d3 <= d4 {
		goto be
	}
	C = e
	D = d3
	E = f
	F = h
	G = 226
	H = V
	I = j
	goto c
ba:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = g9
	goto B
aj:
	if dF == 0 {
		goto bf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if hb != 0 {
		hc = Fn7617(m, c, e)
		a = m.M
		h = hc
		goto ak
	}
bf:
	hd = Fn7618(m, c, e)
	a = m.M
	h = hd
	goto ak
f:
	if as == 0 {
		bn = t
		bo = u
		bp = f
		bq = cw
		br = aC
		goto p
	}
	v = as
	goto al
bg:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dK != 0 {
		goto bh
	}
	dN = dM
bi:
	ho = m.Env.PyLong_FromLong(m, dN+1)
	a = m.M
	as = ho
	goto f
bb:
	hl = m.G35
	if dI != hl {
		goto bj
	}
	iu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hm = m.Env.PyFloat_FromDouble(m, base.F64_add(iu, float64(1)))
	a = m.M
	as = hm
	goto f
bc:
	dK = cx & 2
	dL = int32(uint32(cx) >> 3)
	if dL == 1 {
		goto bg
	}
	if dL != 2 {
		goto bk
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gw = is<<30 | it
	if dK != 0 {
		goto bl
	}
	gx = gw
bm:
	hg = m.Env.PyLong_FromLongLong(m, gx+1)
	a = m.M
	as = hg
	goto f
bk:
	hh = m.G36
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+48))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	as = hk
	goto f
bl:
	gx = 0 - gw
	goto bm
bj:
	hn = m.Env.PyNumber_Add(m, e, ar)
	a = m.M
	as = hn
	goto f
bh:
	dN = 0 - dM
	goto bi
am:
	if dP == 0 {
		goto bn
	}
	hq = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	if hq != 0 {
		hr = Fn7617(m, c, v)
		a = m.M
		j = hr
		goto an
	}
bn:
	hs = Fn7618(m, c, v)
	a = m.M
	j = hs
	goto an
bd:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bo
	}
	hv = m.G11
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, d1, hw)
	a = m.M
	if hx == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	d2 = Fn7466(m, cy)
	a = m.M
	if d2 == 0 {
		goto af
	}
	V = d2
	goto ap
be:
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		goto aq
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d6
	if d6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	if d4 == 0 {
		fp = f
		goto ar
	}
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(at)+92))
	cz = hy
bp:
	W = *(*int32)(unsafe.Add(a, uint32(cz)))
	if W == 0 {
		goto bq
	}
	hz = m.G5
	if W != hz {
		goto br
	}
bq:
	d7 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if d7 != 0 {
		cz = d7
		goto bp
	}
	cA = 0
	X = cA
	o = cA
	p = cA
bs:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ea
	eb = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[320])))
	cC = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[322])))
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hB, cC, hC)
	a = m.M
	if aE == ea {
		goto bt
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		w = aE
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ec + 1
	w = aE
as:
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hH = m.G43
	if hG == hH {
		goto bu
	}
	aF = w
	ej = 0
	ek = -2147483646
	el = b + 68
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	em = 0
	B = Fn7449(m, aF, el, ek, em)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bd == em {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < en {
		goto F
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eo
	if eo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
at:
	if B == 0 {
		goto bw
	}
	if f == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if p == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if X == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	if o == 0 {
		goto J
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto J
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ez = m.G31
	cE = base.B2i32(B == ez)
	if B == ez {
		be = cE
		goto K
	}
	hI = m.G30
	if B == hI {
		be = cE
		goto K
	}
	hJ = m.G5
	if B == hJ {
		be = cE
		goto K
	}
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eB < eA {
		goto bx
	}
	be = eB
K:
	aI = be
	g = B
q:
	if aI == 0 {
		fp = g
		goto ar
	}
	fb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fb + 1
by:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fc
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aJ = m.Env.PyObject_VectorcallMethod(m, h2, b+64, int32(-2147483647), fc)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ff = 233
	if aJ != 0 {
		goto bz
	}
	fg = 0
	C = e
	D = fg
	E = g
	F = h
	G = ff
	H = fg
	I = j
	goto c
r:
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fq + 1
bA:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fr
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	y = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483647), fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto av
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	aL = 0
	fu = 236
	if y == aL {
		bn = l
		bo = n
		bp = x
		bq = fu
		br = aL
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fv <= bl {
		goto aw
	}
	if bl <= fv>>1 {
		goto aw
	}
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fw + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h8+bl<<2))) = y
bC:
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fz + 1
bD:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	z = m.Env.PyObject_VectorcallMethod(m, ib, b+64, int32(-2147483647), fA)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fB {
		goto ay
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	fD = 237
	if z == 0 {
		bn = l
		bo = n
		bp = x
		bq = fD
		br = aL
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fE <= bm {
		goto az
	}
	if bm <= fE>>1 {
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fF + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bm + 1
	ic = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ic+bm<<2))) = z
bF:
	fG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aA:
	cU = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cU
	if cU == 0 {
		goto a2
	}
	t = l
	aq = e
	bb = cU
	u = n
	f = x
	dy = aK
	goto a9
ar:
	l = h
	n = j
	x = fp
	aK = dy
	goto r
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d8 + 1
bG:
	cB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
bH:
	hA = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	o = hA
	p = cB
	goto bs
bx:
	C = e
	D = 0
	E = B
	F = h
	G = 232
	H = eA
	I = j
	goto c
d:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cF
	eE = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if eE == cF {
		k = cF
		goto bI
	}
	hK = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	k = hK
bI:
	hL = m.G25
	Y = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = m.G6
	if k == Y {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(hM)))
	if k == r {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if -1 < hO {
		goto aB
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if hP&64 == 0 {
		goto aB
	}
	if Y == 0 {
		goto bJ
	}
	aG = 1
	if k == Y {
		q = aG
		goto a
	}
	if k == r {
		q = aG
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cG != 0 {
		goto bK
	}
	cH = k
bL:
	if cH == 0 {
		goto bM
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if eF != Y {
		cH = eF
		goto bL
	}
	q = aG
a:
	bg = q
M:
	eO = bg
bN:
	if eO == 0 {
		goto bO
	}
L:
	bh = *(*int32)(unsafe.Add(a, uint32(at)+88))
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = eP
	if bh == eP {
		goto N
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eQ {
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eR
	if eR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	hV = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < eS {
		goto bP
	}
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(hW))) = eS + 1
bP:
	if f == 0 {
		goto O
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	eV = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = X
	if bi == 0 {
		goto P
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eW {
		goto P
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eX
	if eX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	if p == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	hX = m.G5
	aH = 0
	if o == aH {
		aI = aH
		g = hX
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	hY = m.G5
	if 1073741823 < e0 {
		aI = aH
		g = hY
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	hZ = m.G5
	if e1 != 0 {
		aI = aH
		g = hZ
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h0 = m.G5
	aI = aH
	g = h0
	goto q
bt:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bQ
	}
	hD = m.G11
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, ed, hE)
	a = m.M
	if hF == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	ee = Fn7466(m, cC)
	a = m.M
	if ee == 0 {
		goto d
	}
	w = ee
	goto as
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	cD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ef {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ef + 1
bR:
	eg = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eg {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eg + 1
bS:
	eh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eh {
		goto aC
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ei
	if ei != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	aF = cD
	ej = bc
	ek = 3
	el = b + 64
	goto bv
bw:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bf == 0 {
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eC {
		goto d
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eD
	if eD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = X
	if bj == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e5 {
		goto S
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e6
	if e6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	cQ = 0
	e7 = 228
	if o == cQ {
		J = e
		K = b
		L = d
		N = f
		O = h
		P = e7
		Q = c
		R = i
		S = cQ
		T = j
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		J = e
		K = b
		L = d
		N = f
		O = h
		P = e7
		Q = c
		R = i
		S = cQ
		T = j
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e9
	cR = 0
	fa = 228
	if e9 == cR {
		fV = e
		fW = o
		fX = b
		fY = d
		fZ = f
		f0 = h
		f1 = fa
		f2 = c
		f3 = i
		f4 = cR
		f5 = j
		goto aa
	}
	J = e
	K = b
	L = d
	N = f
	O = h
	P = fa
	Q = c
	R = i
	S = cR
	T = j
	goto b
aB:
	hT = m.Env.PyErr_GivenExceptionMatches(m, k, Y)
	a = m.M
	if hT != 0 {
		goto L
	}
	hU = m.Env.PyErr_GivenExceptionMatches(m, k, r)
	a = m.M
	eO = hU
	goto bN
bJ:
	eJ = 1
	if k == r {
		q = eJ
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cM == 0 {
		goto bT
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if 1 <= eK {
		goto bU
	}
	bg = 0
	goto M
bM:
	hQ = m.G14
	if Y == hQ {
		q = aG
		goto a
	}
	cL = k
bV:
	if cL == 0 {
		goto bW
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if eI != r {
		cL = eI
		goto bV
	}
	q = aG
	goto a
bK:
	eG = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if !(1 <= eG) {
		bg = 0
		goto M
	}
	cI = cG + 16
	cJ = eG + -1
bX:
	eH = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = base.B2i32(eH == Y) | base.B2i32(eH == r)
	if cK != 0 {
		q = cK
		goto a
	}
	if cJ != 0 {
		cI = cI + 4
		cJ = cJ + -1
		goto bX
	}
	q = cK
	goto a
bW:
	hR = m.G14
	bg = base.B2i32(r == hR)
	goto M
bT:
	cP = k
bY:
	if cP == 0 {
		goto bZ
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if eN != r {
		cP = eN
		goto bY
	}
	q = eJ
	goto a
bU:
	cN = cM + 16
	cO = eK + -1
b0:
	eL = *(*int32)(unsafe.Add(a, uint32(cN)))
	eM = base.B2i32(eL == r)
	if eL == r {
		q = eM
		goto a
	}
	if cO != 0 {
		cN = cN + 4
		cO = cO + -1
		goto b0
	}
	q = eM
	goto a
bZ:
	hS = m.G14
	q = base.B2i32(r == hS)
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fh {
		au = g
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fh + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	au = h3
b1:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[325])))
	bk = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483647), cS)
	a = m.M
	if au == cS {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fk
	if bk == 0 {
		C = e
		D = fk
		E = g
		F = h
		G = ff
		H = aJ
		I = j
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto aD
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	cT = 1
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		l = aJ
		n = bk
		x = g
		aK = cT
		goto r
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		l = aJ
		n = bk
		x = g
		aK = cT
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = aJ
	n = bk
	x = g
	aK = cT
	goto r
aw:
	h9 = m.Env.PyList_Append(m, d, y)
	a = m.M
	if h9 == -1 {
		bs = l
		bt = y
		bu = n
		bv = x
		bw = fu
		bx = aL
		goto o
	}
	goto bC
az:
	id = m.Env.PyList_Append(m, d, z)
	a = m.M
	if id == -1 {
		bs = l
		bt = z
		bu = n
		bv = x
		bw = fD
		bx = aL
		goto o
	}
	goto bF
a3:
	ih = m.Env.PyObject_GetAttr(m, ap, fI)
	a = m.M
	cV = ih
	goto a4
ae:
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto aE
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	if fK == 0 {
		goto b2
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if fO <= 1073741823 {
		goto b3
	}
	b6 = av
	b7 = aw
	b8 = c
	b9 = b
	ca = ax
	cb = d
	cc = ay
	goto aS
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
b2:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[326])))
	fQ = m.Env.PyBytes_Join(m, im, d)
	a = m.M
	if fQ != 0 {
		c0 = av
		c1 = aw
		c2 = fQ
		c3 = b
		c4 = ax
		c5 = d
		c6 = ay
		bY = c
		goto aQ
	}
	aO = av
	aP = aw
	aQ = b
	aR = ax
	aS = d
	aT = ay
	aU = 238
	aV = c
	goto k
b3:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fP
	bZ = av
	b0 = aw
	b1 = c
	b2 = b
	b3 = ax
	b4 = d
	b5 = ay
	c7 = fP
	c8 = c
	goto aR
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, f, bl, T, p, U, g, bm, G, V, bn, bo, v, r, W, bp int32
	var bq, br, H, X, bs, bt, Y, Z, aa, ab, y, ac, bu, ad, d, I int32
	var ae, b, q, bv, bw, af, bx, J, ag, K, ah, ai, L, N, aj, ak int32
	var by, bz, bA, al, am, an, ao, ap, z, A, aq, ar, as, B, at, au int32
	var av, bB, bC, s, O, aw, ax, ay, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var az, aA, bL, t, n, aB, aC, bM, bN, aD, bO, bP, bQ, aE, C, D int32
	var bR, bS, bT, c, bU, o, bV, bW, aF, bX, aG, bY, aH, aI, aJ, bZ int32
	var aK, aL, b0, b1, aM, b2, aN, aO, b3, aP, aQ, b4, aR, b5, aS, b6 int32
	var aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, w, aU, ch, P, E int32
	var Q, aV, e, ci, cj, ck, cl, aW, aX, aY, aZ, a0, F, cm, R, a1 int32
	var cn, co, a2, a3, a4, a5, h, i, j, k, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, u, S, cp, bg, x, bh int32
	var cq, cr, bi, bj int64
	var cs float64
	_, _, _ = br, bQ, cf
	bk = m.G0
	f = bk - 48
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bl != 0 {
		bh = 0
		goto C
	}
	T = 636
	if l2 == 0 {
		u = T
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 0
	g = m.Env.PyList_New(m, U)
	a = m.M
	if g == U {
		u = T
		goto b
	}
	bm = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[316])))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		v = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[316])))
	v = bo
D:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if r != 0 {
		goto E
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 91938
	bp = m.G27
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, W+11032, f)
	a = m.M
	H = 0
	h = 636
	i = H
	j = H
	k = v
	l = H
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if l == 0 {
		u = h
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		u = h
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		u = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = h
b:
	S = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == S {
		x = S
		goto d
	}
	bg = m.G1
	Fn7662(m)
	a = m.M
	Fn7465(m, bg+29334, u, bg+1473)
	a = m.M
	x = S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7482(m, l0)
	a = m.M
	bh = x
C:
	m.G0 = f + 48
	return bh
E:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = m.G20
	if X == bs {
		goto F
	}
	bt = m.G21
	if X != bt {
		goto G
	}
F:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		Z = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	Z = 0
H:
	d = r
	I = Z
	ae = 0
I:
	b = v
	q = ae
l:
	if I != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if af <= q {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bx+q<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag < 1073741824 {
		ai = ag
		L = J
		goto q
	}
	N = J
r:
	ap = N
	z = q + 1
L:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	if A == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
M:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	if B == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G36
	bC = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[319])))
	if av != bB {
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O&1 == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	n = s
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN != 0 {
		goto P
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD + 51175
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aD+63452, f+16)
	a = m.M
	aE = 0
	h = 637
	i = aE
	j = d
	k = n
	l = aE
	goto a
u:
	h = a3
	i = a4
	j = a5
	k = a2
	l = 0
	goto a
G:
	aa = 636
	ab = 0
	y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if y == 0 {
		ac = 0
		h = aa
		i = ab
		j = ac
		k = v
		l = ac
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if ad == 0 {
		a2 = v
		a3 = aa
		a4 = ab
		a5 = y
		goto u
	}
	d = y
	I = ad
	ae = -1
	goto I
v:
	a2 = b
	a3 = 636
	a4 = 0
	a5 = d
	goto u
w:
	h = 636
	i = 0
	j = d
	k = n
	l = C
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		x = g
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	x = g
	goto d
J:
	aj = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aj != 0 {
		ap = aj
		z = q
		goto L
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto e
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn7464(m, ak, bz)
	a = m.M
	if bA == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
	N = L
	goto r
K:
	if af <= q {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		N = K
		goto r
	}
	ai = ah
	L = K
	goto q
c:
	if t == 0 {
		goto v
	}
	n = t
	goto s
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax != 0 {
		goto R
	}
	aA = az
S:
	bL = m.Env.PyLong_FromLong(m, aA+1)
	a = m.M
	t = bL
	goto c
N:
	bI = m.G35
	if av != bI {
		goto T
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(cs, float64(1)))
	a = m.M
	t = bJ
	goto c
O:
	ax = O & 2
	ay = int32(uint32(O) >> 3)
	if ay == 1 {
		goto Q
	}
	if ay != 2 {
		goto U
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bi = cq<<30 | cr
	if ax != 0 {
		goto V
	}
	bj = bi
W:
	bD = m.Env.PyLong_FromLongLong(m, bj+1)
	a = m.M
	t = bD
	goto c
U:
	bE = m.G36
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	t = bH
	goto c
V:
	bj = 0 - bi
	goto W
T:
	bK = m.Env.PyNumber_Add(m, b, s)
	a = m.M
	t = bK
	goto c
R:
	aA = 0 - az
	goto S
P:
	C = 0
	D = 637
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[319])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = m.Env.PyNumber_Lshift(m, bS, bT)
	a = m.M
	if c == 0 {
		h = D
		i = 0
		j = d
		k = n
		l = C
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	o = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = m.G36
	if bV != bW {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G36
	if aF != bX {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(aG) {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = bY * (1 - aG&3)
	if aH != 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
aa:
	aU = o
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aU
	Q = ch
ac:
	if 1073741823 < Q {
		e = E
		goto f
	}
	aV = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		e = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = E
f:
	ci = m.G31
	if e == ci {
		goto y
	}
	cj = m.G30
	if e == cj {
		goto y
	}
	ck = m.G5
	if e != ck {
		goto ad
	}
y:
	cl = m.G31
	aY = base.B2i32(e == cl)
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aY == 0 {
		b = n
		q = z
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm <= R {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cn+R<<2))) = F
	b = n
	q = z
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	E = c
	Q = P
	goto ac
g:
	if w == 0 {
		h = D
		i = c
		j = d
		k = n
		l = C
		goto a
	}
	aU = w
	goto ab
X:
	cg = m.Env.PyNumber_And(m, o, c)
	a = m.M
	w = cg
	goto g
o:
	aP = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	if aP == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	if aQ == 0 {
		goto h
	}
	b4 = m.G41
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	if b4 != aR {
		w = aR
		goto g
	}
	b5 = m.G41
	aS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aS {
		goto h
	}
	b6 = m.G41
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT
	if aT != 0 {
		goto h
	}
	b7 = m.G41
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 38
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = b9
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 44
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+98679, f+32)
	a = m.M
	h = D
	i = c
	j = d
	k = n
	l = C
	goto a
B:
	b2 = m.G36
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if aO == 0 {
		goto o
	}
	b3 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	w = b3
	goto g
Y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b1&1 == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto ah
	}
	e = c
	goto f
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aJ) {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = bZ * (1 - aJ&3)
	if aK != 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 1073741823 {
		goto aj
	}
	e = c
	goto f
ai:
	b0 = m.Env.PyLong_FromSsize_t(m, aK&aH)
	a = m.M
	w = b0
	goto g
aj:
	P = aL + 1
	goto A
ah:
	P = aM + 1
	goto A
ad:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW <= aX {
		aY = aX
		goto ae
	}
	h = D
	i = aW
	j = d
	k = n
	l = e
	goto a
af:
	co = m.Env.PyList_Append(m, g, F)
	a = m.M
	if co == 0 {
		b = n
		q = z
		goto l
	}
	goto w
	goto w
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, bq, et, ao, br, aU, bs, aV, eu, ev, aW, ew, ex, ey, ez int32
	var ap, eA, eB, eC, aX, eD, eE, eF, aq, eG, eH, eI, bt, bu, eJ, eK int32
	var eL, eM, eN, ar, bv, bw, as, bx, by, bz, bA, p, eO, aY, eP, Y int32
	var bB, bC, eQ, eR, eS, bD, q, eT, bE, eU, bF, eV, eW, d, bG, aZ int32
	var bH, bI, bJ, eX, a0, eY, Z, bK, bL, eZ, e0, e1, bM, r, e2, bN int32
	var e3, bO, e4, e5, e, at, bP, bQ, bR, e6, a1, e7, aa, bS, bT, e8 int32
	var e9, fa, bU, s, fb, bV, fc, bW, fd, fe, n, bX, bY, ff, bZ, fg int32
	var b0, fh, fi, O, fj, fk, a2, a3, b1, b2, b3, b4, ab, b5, P, b6 int32
	var fl, fm, b7, E, b8, b9, ca, cb, cc, cd, ac, a4, ce, fn, a5, fo int32
	var ad, cf, cg, fp, fq, fr, ch, t, fs, ci, ft, cj, fu, fv, o, ck int32
	var cl, fw, cm, fx, cn, fy, fz, a6, co, fA, fB, fC, fD, a7, cp, a8 int32
	var cq, cr, Q, cs, fE, fF, a9, ba, ct, cu, cv, cw, ae, cx, R, cy int32
	var cz, bb, cA, cB, cC, cD, cE, cF, cG, S, cH, fG, fH, fI, bc, bd int32
	var cI, cJ, cK, cL, cM, T, cN, af, cO, c, cP, cQ, cR, cS, cT, cU int32
	var fJ, cV, fK, cW, fL, fM, j, fN, fO, fP, fQ, cX, cY, cZ, c0, c1 int32
	var c2, fR, be, fS, ag, c3, c4, fT, fU, fV, c5, u, fW, c6, fX, c7 int32
	var fY, fZ, f, c8, c9, da, db, f0, bf, f1, ah, dc, dd, f2, f3, f4 int32
	var de, v, f5, df, f6, dg, f7, f8, g, U, dh, di, f9, dj, ga, dk int32
	var gb, gc, bg, dl, gd, ge, gf, gg, bh, dm, bi, dn, do, V, gh, gi int32
	var gj, bj, bk, dp, dq, dr, ds, W, dt, ai, du, dv, k, dw, dx, dy int32
	var dz, dA, dB, gk, gl, dC, au, dD, gm, gn, gp, gq, av, dE, dF, dG int32
	var dH, gr, dI, gs, dJ, gt, gu, h, gv, gw, dK, aw, dL, gx, gy, gz int32
	var gA, ax, dM, dN, dO, dP, dQ, gB, F, dR, gC, gD, dS, dT, dU, dV int32
	var dW, bl, bm, bn, G, H, C, I, dX, dY, ay, az, aj, aA, aB, aC int32
	var dZ, d0, X, J, K, d1, d2, w, d3, bo, d4, d5, d6, d7, d8, d9 int32
	var aD, aE, aF, aG, ea, x, y, z, i, A, l, B, eb, ec, ed, ee int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ef, eg, L, ak, N, aR int32
	var eh, ei, ej, ek, el, bp, al, am, em, en, D, aS, eo, ep, aT, eq int32
	var er, an int32
	var gE int64
	_, _, _, _ = ez, eC, eI, eN
	es = m.G0
	b = es - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	gE = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gE
	if l3 == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 70936
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 98896
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ap+98279, b+16)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	bz = m.G1
	Fn9448(m, bz+70834, 225, bz+741)
	a = m.M
	an = 0
g:
	m.G0 = b + 112
	return an
aA:
	bA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[330])))
	aY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[331])))
	eP = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aY, eP)
	a = m.M
	if Y == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
A:
	eT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[332])))
	eU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bF == 0 {
		goto aC
	}
	eV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	d = eV
aD:
	bG = 242
	if d != 0 {
		goto aE
	}
	aZ = 0
	az = aZ
	aj = q
	aA = aZ
	aB = aZ
	aC = bG
B:
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	X = 0
	if aB == X {
		aH = az
		aI = X
		aJ = aA
		aK = X
		aL = aC
		goto D
	}
	x = az
	y = X
	z = X
	i = X
	A = aA
	l = aB
	B = aC
b:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if i == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aH = x
	aI = y
	aJ = A
	aK = z
	aL = B
D:
	if aH == 0 {
		L = aI
		ak = aJ
		N = aK
		aR = aL
		goto o
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ef {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg != 0 {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aN
	ak = aO
	N = aP
	aR = aQ
o:
	if L == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	el = m.G1
	Fn9448(m, el+70834, aR, el+741)
	a = m.M
	bp = 0
	if ak == bp {
		D = bp
		goto h
	}
	al = bp
	am = ak
F:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		D = al
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		D = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	D = al
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT == 0 {
		an = D
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eq {
		an = D
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = er
	if er != 0 {
		an = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	an = D
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto f
G:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt != 0 {
		goto aA
	}
	bu = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 70936
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bu+90986, b+48)
	a = m.M
	goto c
ax:
	aX = 0
	eD = m.G1
	eE = Fn9537(m, l3, br, b+96, aX, b+88, l2, ao, eD+70936, aX)
	a = m.M
	if eE < aX {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eF != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 70936
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 98896
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+98279, b+64)
	a = m.M
	goto c
z:
	if l2 != 1 {
		goto az
	}
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 70936
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, aW+90986, b)
	a = m.M
	goto c
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = 0
	eu = m.G1
	ev = Fn9537(m, l3, br, b+96, aV, b+88, l2, ao, eu+70936, aV)
	a = m.M
	if ev < aV {
		goto c
	}
	goto G
i:
	ea = 0
	x = aD
	y = aE
	z = aF
	i = ea
	A = ea
	l = d
	B = aG
	goto b
H:
	aD = 0
	aE = d7
	aF = d8
	aG = d9
	goto i
I:
	d6 = 0
	d7 = d6
	d8 = d6
	d9 = 243
	goto H
J:
	d5 = 0
	aD = e
	aE = d5
	aF = d5
	aG = 244
	goto i
K:
	d4 = 0
	x = e
	y = d4
	z = d4
	i = E
	A = ac
	l = d
	B = 245
	goto b
s:
	x = e
	y = o
	z = bo
	i = E
	A = 0
	l = d
	B = 245
	goto b
a:
	d3 = m.G1
	Fn9448(m, d3+70834, w, d3+741)
	a = m.M
	al = 0
	am = c
	goto F
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d1 {
		w = K
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d2
	if d2 != 0 {
		w = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = K
	goto a
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if cZ == 0 {
		goto j
	}
	c2 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[330])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[331])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if ag == 0 {
		goto aH
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c3 {
		u = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	u = ag
N:
	fW = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[333])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c7 == 0 {
		goto aI
	}
	fY = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, u, c6)
	a = m.M
	f = fY
aJ:
	if f != 0 {
		goto aK
	}
	c8 = 0
	aM = u
	aN = c8
	aO = c
	aP = c8
	aQ = 249
	goto aF
t:
	cY = m.G1
	Fn9448(m, cY+70834, 242, cY+741)
	a = m.M
	D = 0
	goto h
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aL
	}
	eQ = m.G11
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, bC, eR)
	a = m.M
	if eS == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bD = Fn9455(m, aY)
	a = m.M
	if bD == 0 {
		goto t
	}
	q = bD
	goto A
aC:
	eW = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	d = eW
	goto aD
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bJ = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[330])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[331])))
	eY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a0, eY)
	a = m.M
	if Z == 0 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		r = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bK + 1
	r = Z
P:
	e2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[334])))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bO == 0 {
		goto aN
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	e = e4
aO:
	if e != 0 {
		goto aP
	}
	at = 0
	x = at
	y = at
	z = at
	i = r
	A = at
	l = d
	B = 243
	goto b
aM:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aQ
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bL, e0)
	a = m.M
	if e1 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bM = Fn9455(m, a0)
	a = m.M
	if bM == 0 {
		goto I
	}
	r = bM
	goto P
aN:
	e5 = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	e = e5
	goto aO
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bR = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[330])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[331])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a1, e7)
	a = m.M
	if aa == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		s = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS + 1
	s = aa
R:
	fb = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[335])))
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bW == 0 {
		goto aS
	}
	fd = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, s, bV)
	a = m.M
	n = fd
aT:
	if n != 0 {
		goto aU
	}
	aD = e
	aE = s
	aF = 0
	aG = 244
	goto i
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aV
	}
	e8 = m.G11
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bT, e9)
	a = m.M
	if fa == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bU = Fn9455(m, a1)
	a = m.M
	if bU == 0 {
		goto J
	}
	s = bU
	goto R
aS:
	fe = m.Env.PyObject_GetAttr(m, s, bV)
	a = m.M
	n = fe
	goto aT
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[336])))
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aW
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	O = fh
aX:
	if O != 0 {
		goto aY
	}
	aD = e
	aE = 0
	aF = n
	aG = 244
	goto i
aW:
	fi = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	O = fi
	goto aX
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fk = m.G43
	if fj == fk {
		goto aZ
	}
	ab = n
	b5 = b + 100
	P = 0
	b6 = -2147483646
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	b7 = 0
	E = Fn9439(m, ab, b5, b6, b7)
	a = m.M
	if P == b7 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	ac = 0
	if E != 0 {
		goto a1
	}
	a4 = 0
	x = e
	y = a4
	z = a4
	i = a4
	A = ac
	l = d
	B = 244
	goto b
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b2 + 1
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	ab = a2
	b5 = b + 96
	P = a3
	b6 = 3
	goto a0
a1:
	ce = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[330])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[331])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if ad == 0 {
		goto a4
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		t = ad
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	t = ad
W:
	fs = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[335])))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cj == 0 {
		goto a5
	}
	fu = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	o = fu
a6:
	if o != 0 {
		goto a7
	}
	x = e
	y = 0
	z = t
	i = E
	A = ac
	l = d
	B = 245
	goto b
a4:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a8
	}
	fp = m.G11
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cg, fq)
	a = m.M
	if fr == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	ch = Fn9455(m, a5)
	a = m.M
	if ch == 0 {
		goto K
	}
	t = ch
	goto W
a5:
	fv = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	o = fv
	goto a6
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[338])))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if cn == 0 {
		goto a9
	}
	fy = m.G1
	fz = m.Env.Py_EnterRecursiveCall(m, fy+15237)
	a = m.M
	if fz == 0 {
		goto ba
	}
	x = e
	y = o
	z = 0
	i = E
	A = ac
	l = d
	B = 245
	goto b
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Q = m.Env.PyList_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto bb
	}
	x = e
	y = 0
	z = a8
	i = E
	A = ac
	l = d
	B = 243
	goto b
a9:
	a7 = 0
	cp = m.Env.PyObject_Call(m, o, cm, a7)
	a = m.M
	if cp == a7 {
		bo = a7
		goto s
	}
	a8 = cp
	goto Y
ba:
	a6 = 0
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, o, cm, a6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if co != 0 {
		a8 = co
		goto Y
	}
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA != 0 {
		bo = a6
		goto s
	}
	fB = m.G1
	fC = m.G12
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	m.Env.PyErr_SetString(m, fD, fB+46857)
	a = m.M
	bo = a6
	goto s
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = m.G43
	if fE == fF {
		goto bc
	}
	ae = e
	cx = b + 100
	R = 0
	cy = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	cz = 0
	bb = Fn9439(m, ae, cx, cy, cz)
	a = m.M
	if R == cz {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	if bb != 0 {
		goto be
	}
	cG = 0
	d7 = cG
	d8 = cG
	d9 = 243
	goto H
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cu {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu + 1
bg:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	ae = a9
	cx = b + 96
	R = ba
	cy = 2
	goto bd
be:
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S == 0 {
		cH = 0
		az = cH
		aj = bb
		aA = cH
		aB = d
		aC = bG
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bb
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = m.G43
	if fH == fI {
		goto bh
	}
	cM = -2147483647
	T = 0
	cN = b + 100
	af = d
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	cO = 0
	c = Fn9439(m, af, cN, cM, cO)
	a = m.M
	if T == cO {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if c == 0 {
		goto t
	}
	fJ = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[339])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cW == 0 {
		goto bj
	}
	fL = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, p, cV)
	a = m.M
	j = fL
bk:
	if j != 0 {
		goto bl
	}
	w = 247
	goto a
bh:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bm:
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bn:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cM = 2
	T = bd
	cN = b + 96
	af = bc
	goto bi
bj:
	fM = m.Env.PyObject_GetAttr(m, p, cV)
	a = m.M
	j = fM
	goto bk
bl:
	fN = m.G31
	if j == fN {
		goto ag
	}
	fO = m.G30
	if j == fO {
		goto ag
	}
	fP = m.G5
	if j != fP {
		goto bo
	}
ag:
	fQ = m.G31
	cZ = base.B2i32(j == fQ)
	goto L
bo:
	cX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cX {
		cZ = cX
		goto L
	}
	J = j
	K = 247
	goto e
d:
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	ay = 0
	if H == ay {
		aH = G
		aI = ay
		aJ = c
		aK = ay
		aL = I
		goto D
	}
	az = G
	aj = H
	aA = c
	aB = ay
	aC = I
	goto B
x:
	G = 0
	H = bl
	C = bm
	I = bn
	goto d
ai:
	bl = 0
	bm = f
	bn = 249
	goto x
j:
	gr = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[339])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dJ == 0 {
		goto bp
	}
	gt = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, p, dI)
	a = m.M
	h = gt
bq:
	if h != 0 {
		goto br
	}
	w = 250
	goto a
aH:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aj
	}
	fT = m.G11
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c4, fU)
	a = m.M
	if fV != 0 {
		goto bs
	}
	w = 249
	goto a
aj:
	c5 = Fn9455(m, be)
	a = m.M
	if c5 != 0 {
		u = c5
		goto N
	}
	w = 249
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aI:
	fZ = m.Env.PyObject_GetAttr(m, u, c6)
	a = m.M
	f = fZ
	goto aJ
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	db = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[330])))
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[331])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bf, f1)
	a = m.M
	if ah == 0 {
		goto bt
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		v = ah
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	v = ah
al:
	f5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[340])))
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dg == 0 {
		goto bu
	}
	f7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, v, df)
	a = m.M
	g = f7
bv:
	U = 249
	if g != 0 {
		goto bw
	}
	G = v
	H = 0
	C = f
	I = U
	goto d
bt:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	f2 = m.G11
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dd, f3)
	a = m.M
	if f4 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	de = Fn9455(m, bf)
	a = m.M
	if de == 0 {
		goto ai
	}
	v = de
	goto al
bu:
	f8 = m.Env.PyObject_GetAttr(m, v, df)
	a = m.M
	g = f8
	goto bv
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	f9 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[341])))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ga)+64))
	if dk == 0 {
		goto by
	}
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+15237)
	a = m.M
	if gc != 0 {
		bl = g
		bm = f
		bn = U
		goto x
	}
	bg = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, g, dj, bg)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		bi = dl
		goto an
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		G = bg
		H = g
		C = f
		I = U
		goto d
	}
	ge = m.G1
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+46857)
	a = m.M
	G = bg
	H = g
	C = f
	I = U
	goto d
an:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bz
	}
	G = bi
	H = 0
	C = f
	I = U
	goto d
by:
	bh = 0
	dm = m.Env.PyObject_Call(m, g, dj, bh)
	a = m.M
	if dm == bh {
		G = bh
		H = g
		C = f
		I = U
		goto d
	}
	bi = dm
	goto an
bz:
	gh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bi
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G43
	if gi == gj {
		goto bA
	}
	W = 0
	dt = b + 100
	ai = f
	du = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	dv = 0
	k = Fn9439(m, ai, dt, du, dv)
	a = m.M
	if W == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	if k != 0 {
		goto bC
	}
	w = 249
	goto a
bA:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dp {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp + 1
bD:
	dq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dq + 1
bE:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	W = bk
	dt = b + 96
	ai = bj
	du = 2
	goto bB
bC:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gl = m.G20
	if gk != gl {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dC <= au {
		goto as
	}
	if au <= dC>>1 {
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gm+au<<2))) = k
k:
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto j
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dH
	if dH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
bF:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gq, b+96, int32(-2147483646), int32(0))
	a = m.M
	if av != 0 {
		goto bH
	}
	J = k
	K = 248
	goto e
as:
	gn = m.Env.PyList_Append(m, c, k)
	a = m.M
	if 0 <= gn {
		goto k
	}
	J = k
	K = 248
	goto e
bH:
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto k
bp:
	gu = m.Env.PyObject_GetAttr(m, p, dI)
	a = m.M
	h = gu
	goto bq
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G20
	if gv != gw {
		goto bI
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK <= aw {
		goto at
	}
	if aw <= dK>>1 {
		goto at
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dL + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gx+aw<<2))) = h
l:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	gB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[343])))
	if F == 0 {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dR + 1
bM:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[344])))
	dS = m.Env.PyObject_VectorcallMethod(m, gD, b+96, int32(-2147483647), F)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	if dS != 0 {
		al = dS
		am = c
		goto F
	}
	w = 251
	goto a
bI:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, gA, b+96, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto bN
	}
	J = h
	K = 250
	goto e
at:
	gy = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= gy {
		goto l
	}
	J = h
	K = 250
	goto e
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bL:
	bl = 0
	bm = c
	bn = 251
	goto x
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, b, bj, fG, bk, bl, b6, bm, b7, bn, b8, bo, b9, bp, fH, fI int32
	var ca, fJ, aO, cb, aP, cc, fK, cd, fL, ce, aQ, fM, bq, fN, br, aR int32
	var cf, cg, aS, ch, bs, bt, bu, ci, bv, cj, fO, aT, ck, bw, fP, cl int32
	var fQ, cm, az, fR, cn, co, fS, fT, fU, p, B, ac, q, g, cp, bx int32
	var cq, cr, cs, fV, by, ct, fW, fX, aA, cu, fY, C, cv, fZ, f0, l int32
	var cw, cx, cy, cz, cA, bz, cB, f1, f2, cC, cD, cE, cF, cG, aU, cH int32
	var f3, cI, f4, bA, aV, aW, aX, cJ, aY, e, aB, cK, cL, ad, ae, c int32
	var af, h, D, i, f5, f6, cM, f7, bB, cN, bC, cO, cP, bD, bE, cQ int32
	var cR, f8, f9, ga, cS, cT, cU, cV, gb, gc, ag, cW, cX, cY, cZ, c0 int32
	var c1, gd, ge, c2, c3, c4, f, E, c5, gf, gg, c6, c7, aZ, c8, gh int32
	var c9, bF, da, db, aC, gi, gj, gk, gl, dc, dd, de, gm, gn, gp, a0 int32
	var df, bG, dg, dh, di, bH, aD, aE, dj, dk, n, dl, dm, gq, bI, F int32
	var aF, gr, gs, dn, do, dp, dq, dr, d, j, ds, dt, du, dv, dw, dx int32
	var gt, gu, G, dy, dz, dA, dB, gv, gw, ah, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, gx, gy, gz, gA, dL, dM, dN, gB, dO, gC, bJ, gD, aG int32
	var dP, dQ, gE, gF, gG, dR, r, gH, gI, bK, bL, dS, dT, dU, dV, aH int32
	var ai, dW, dX, a1, dY, dZ, d0, d1, d2, d3, gJ, bM, gK, aI, d4, d5 int32
	var gL, gM, gN, d6, s, gO, d7, gP, d8, gQ, gR, o, d9, ea, eb, ec int32
	var gS, bN, gT, aJ, ed, ee, gU, gV, gW, ef, t, gX, gY, bO, bP, eg int32
	var eh, ei, ej, ek, aK, aj, el, bQ, em, en, eo, ep, ak, eq, er, gZ int32
	var g0, bR, bS, es, et, eu, ev, al, ew, ex, aL, a2, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bT, eO, eP, eQ int32
	var eR, eS, g1, eT, eU, g2, g3, g4, bU, bV, bW, bX, bY, bZ, eV, am int32
	var an, ao, ap, aq, ar, as, at, eW, eX, b0, b1, b2, b3, b4, b5, a3 int32
	var a4, a5, a6, a7, a8, a9, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, e9 int32
	var fa, W, X, Y, Z, aa, ab, fb, fc, fd, fe, v, w, x, y, z int32
	var A, ff, au, av, aw, ax, ay, fg, fh, fi, fj, fk, fl, k, u, ba int32
	var fm, fn, bb, fo, fp, bc, fq, fr, bd, fs, ft, fu, be, g5, g6, g7 int32
	var bf, fv, fw, bg, fx, fy, bh, fz, fA, bi, fB, fC, fD, aM, aN int32
	var fE, g8, g9 int64
	_, _, _, _, _, _ = fR, fU, gl, gp, g4, g7
	fF = m.G0
	b = fF - 160
	m.G0 = b
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fE
	bj = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fG
	g8 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g9
	if l3 == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto l
	}
	if bk == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 44758
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 24710
	fR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aC
	}
	cn = az + 5792
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	if l2 < 2 {
		goto aE
	}
	co = 4
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, az+98279, b)
	a = m.M
f:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto m
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bh == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bi == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	fD = m.G1
	Fn9771(m, fD+44736, 796, fD+2156)
	a = m.M
	aM = b
	aN = 0
g:
	m.G0 = aM + 160
	return aN
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 44758
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 24710
	g5 = m.G10
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, be+98279, b+80)
	a = m.M
	goto l
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	q = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cp = m.Env.PySequence_Contains(m, g, p)
	a = m.M
	if q <= cp {
		goto aG
	}
	bx = 0
	v = b
	w = q
	x = 804
	y = bx
	z = bx
	A = bx
a:
	ff = m.G1
	Fn9771(m, ff+44736, x, ff+2156)
	a = m.M
	au = v
	av = w
	aw = y
	ax = z
	ay = A
M:
	if aw == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if ax == 0 {
		goto q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	if ay == 0 {
		k = au
		u = av
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		k = au
		u = av
		goto c
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fl
	if fl != 0 {
		k = au
		u = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = au
	u = av
c:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if ba == 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if bb == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+152))
	if bc == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if bd == 0 {
		aM = k
		aN = u
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fs {
		aM = k
		aN = u
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft
	if ft != 0 {
		aM = k
		aN = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aM = k
	aN = u
	goto g
G:
	br = 0
	switch l2 + -2 {
	case 0:
		bs = br
		bt = br
		goto N
	case 1:
		cg = br
		goto O
	case 2:
		goto aH
	default:
		goto aB
	}
H:
	bp = 0
	fH = m.G1
	fI = Fn9873(m, l3, l1+l2<<2, b+112, bp, b+144, l2, bk, fH+44758, bp)
	a = m.M
	if fI < bp {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		aP = ca
		goto aI
	}
	fJ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[348])))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = aO
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc != 0 {
		aQ = cc
		goto aK
	}
	fK = m.G31
	cd = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cd {
		goto aL
	}
	fL = m.G31
	*(*int32)(unsafe.Add(a, uint32(fL))) = cd + 1
aL:
	ce = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	aQ = ce
aK:
	if 1 < uint32(l2) {
		p = aP
		B = aQ
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fM == 0 {
		fu = l2
		goto L
	}
	bq = l2 + 1
	if bq == 2 {
		p = aP
		B = aQ
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+144+bq<<2)))
	if fN == 0 {
		fu = bq
		goto L
	}
	p = aP
	B = aQ
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	goto H
J:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b8 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	goto J
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	goto K
N:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	if bs != 0 {
		bw = bs
		goto aS
	}
	fO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[348])))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ck + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	bw = aT
aS:
	if bt != 0 {
		p = bw
		B = bt
		goto b
	}
	fP = m.G31
	cl = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cl {
		goto aU
	}
	fQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cl + 1
aU:
	cm = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	p = bw
	B = cm
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ch {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ch + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	bs = aS
	bt = cg
	goto N
aH:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cf + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	cg = aR
	goto O
aC:
	cn = az + 6863
	goto aD
aE:
	co = 2
	goto aF
aG:
	if cp != 0 {
		goto aX
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		k = b
		u = cq
		goto c
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	k = b
	u = cs
	goto c
aX:
	fV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[349])))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		aA = by
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[349])))
	aA = fX
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fY = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[350])))
	if C != 0 {
		goto a0
	}
	cA = g
a1:
	bz = 0
	b0 = cA
	b1 = bz
	b2 = bz
	b3 = bz
	b4 = aA
a2:
	b5 = 0
	if b0 == b5 {
		goto a3
	}
	a3 = b0
	a4 = 0
	a5 = b1
	a6 = b4
	a7 = b2
	a8 = b3
	a9 = b5
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eY <= 1073741823 {
		goto a5
	}
	H = a4
	I = a5
	J = 807
	K = a6
	L = a7
	N = a8
	O = a9
d:
	if I == 0 {
		W = H
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		goto u
	}
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	V = O
h:
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	W = P
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
u:
	if W == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if ab == 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = b
	w = q
	x = X
	y = Y
	z = Z
	A = aa
	goto a
a3:
	H = 0
	I = b1
	J = 807
	K = b4
	L = b2
	N = b3
	O = b5
	goto d
P:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	H = e2
	I = e3
	J = e4
	K = e5
	L = e6
	N = e7
	O = e8
	goto d
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f1 = m.G20
	if cB == f1 {
		goto a7
	}
	f2 = m.G21
	if cB != f2 {
		goto a8
	}
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if cC <= 1073741823 {
		goto a9
	}
	aY = 0
	e = l
	aB = 0
w:
	cK = b + 112 | 4
	cL = 0
	ad = cL
	ae = aY
	c = aA
	af = cL
e:
	h = ad
	D = ae
	i = af
ba:
	if aB != 0 {
		goto bb
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f5 != f6 {
		goto bc
	}
	if cM <= D {
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f7+D<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cN < 1073741824 {
		cP = cN
		bD = bB
		goto Q
	}
	bE = bB
R:
	f = bE
	E = D + 1
bd:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G21
	if c5 == gf {
		goto be
	}
	gg = m.G20
	if c5 != gg {
		goto bf
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c6 != 2 {
		aC = c6
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		c9 = c7
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c8 + 1
	gh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = gh
bg:
	bF = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bF)))
	if da <= 1073741823 {
		dh = aZ
		di = da
		bH = bF
		goto T
	}
	aD = aZ
	aE = bF
U:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		d = aD
		j = aE
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk == 0 {
		dp = aD
		dq = f
		dr = aE
		goto V
	}
	d = aD
	j = aE
j:
	if h == 0 {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto x
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dw + 1
bh:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	G = m.Env.PyObject_VectorcallMethod(m, gu, b+112, int32(-2147483647), dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if G != 0 {
		goto bi
	}
	bT = 808
X:
	eO = 0
	eP = bT
bj:
	P = eO
	Q = e
	R = eP
	S = c
	T = d
	U = j
	V = 0
	goto h
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cv + 1
bk:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[352])))
	l = m.Env.PyObject_VectorcallMethod(m, f0, b+112, int32(-2147483647), C)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	if l != 0 {
		goto a6
	}
	cA = 0
	goto a1
k:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		H = an
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX == 0 {
		e1 = am
		e2 = an
		e3 = ao
		e4 = ap
		e5 = aq
		e6 = ar
		e7 = as
		e8 = at
		goto P
	}
	H = an
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	goto d
z:
	eV = 0
	am = bU
	an = eV
	ao = bV
	ap = bW
	aq = bX
	ar = bY
	as = bZ
	at = eV
	goto k
aa:
	if 1073741823 < bA {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	cJ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aY = aV
	e = aW
	aB = aX
	goto w
a8:
	cF = 807
	cG = 0
	aU = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aU != 0 {
		goto bl
	}
	cH = 0
	bU = l
	bV = cH
	bW = cF
	bX = aA
	bY = cG
	bZ = cH
	goto z
a9:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	cE = 0
	bA = cD
	aV = cE
	aW = l
	aX = cE
	goto aa
bl:
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f3)+112))
	if cI == 0 {
		bU = l
		bV = aU
		bW = cF
		bX = aA
		bY = cG
		bZ = 0
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = f4
	aV = -1
	aW = aU
	aX = cI
	goto aa
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	g1 = Fn9908(m)
	a = m.M
	if g1 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eT = m.G1
	if F != 0 {
		goto bn
	}
	eU = 24710
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT + eU
	g2 = m.G25
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eT+49421, b+64)
	a = m.M
bm:
	b0 = F
	b1 = e
	b2 = h
	b3 = i
	b4 = c
	goto a2
ad:
	eN = 0
	am = eL
	an = eN
	ao = e
	ap = eM
	aq = c
	ar = d
	as = j
	at = eN
	goto k
ae:
	am = eH
	an = eI
	ao = e
	ap = eJ
	aq = c
	ar = d
	as = j
	at = eK
	goto k
A:
	bT = 810
	goto X
B:
	bT = 812
	goto X
bp:
	P = 0
	Q = e
	R = 813
	S = c
	T = d
	U = j
	V = o
	goto h
bq:
	gx = m.G31
	if c == gx {
		goto af
	}
	gy = m.G30
	if c == gy {
		goto af
	}
	gz = m.G5
	if c != gz {
		goto br
	}
af:
	gA = m.G31
	dN = base.B2i32(c == gA)
bs:
	gB = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[353])))
	if dN != 0 {
		goto bt
	}
	gC = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[354])))
	gD = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bJ, gD)
	a = m.M
	if aG == 0 {
		goto bu
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		r = aG
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dP + 1
	r = aG
ag:
	gH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gI = m.G43
	if gH == gI {
		goto bv
	}
	aH = r
	ai = 0
	dW = -2147483645
	dX = cK
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	a1 = Fn9763(m, aH, dX, dW)
	a = m.M
	if ai == 0 {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	if a1 == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	eG = a1
bx:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = d
	ae = E
	c = eG
	af = j
	goto e
i:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cV + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, gc, b+112, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	if ag != 0 {
		goto bz
	}
	v = b
	w = q
	x = 814
	y = c
	z = h
	A = i
	goto a
bb:
	cQ = m.T0[aB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cQ != 0 {
		f = cQ
		E = D
		goto bd
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto i
	}
	f8 = m.G22
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn9795(m, cR, f9)
	a = m.M
	if ga != 0 {
		goto bA
	}
	cS = 0
	P = cS
	Q = e
	R = 807
	S = c
	T = h
	U = i
	V = cS
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
	bE = bD
	goto R
bc:
	if cM <= D {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+16+D<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		bE = bC
		goto R
	}
	cP = cO
	bD = bC
	goto Q
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bz:
	cY = 0
	cZ = Fn9925(m, c, ag)
	a = m.M
	if !(cY <= cZ) {
		P = cY
		Q = ag
		R = 814
		S = c
		T = h
		U = i
		V = 0
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ak:
	if cZ == 0 {
		goto al
	}
	gd = m.Env.PyObject_DelItem(m, g, p)
	a = m.M
	if 0 <= gd {
		goto bB
	}
	v = b
	w = q
	x = 815
	y = c
	z = h
	A = i
	goto a
al:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		au = b
		av = c2
		aw = c
		ax = h
		ay = i
		goto M
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	au = b
	av = c4
	aw = c
	ax = h
	ay = i
	goto M
bB:
	ge = m.Env.PyObject_SetItem(m, g, p, c)
	a = m.M
	if 0 <= ge {
		goto al
	}
	v = b
	w = q
	x = 816
	y = c
	z = h
	A = i
	goto a
V:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	d = dp
	j = dr
	goto j
bC:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	gq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	F = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if F != 0 {
		goto bD
	}
	eQ = 0
	goto ab
an:
	bU = f
	bV = e
	bW = 807
	bX = c
	bY = h
	bZ = i
	goto z
bf:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bC
	}
	goto an
T:
	*(*int32)(unsafe.Add(a, uint32(bH))) = di + 1
	aD = dh
	aE = bH
	goto U
bE:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = df + 1
bF:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= dg {
		aD = a0
		aE = bG
		goto U
	}
	dh = a0
	di = dg
	bH = bG
	goto T
S:
	if aC < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gi = m.G1
	gj = m.G25
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+98363, b+32)
	a = m.M
	goto an
be:
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if db == 2 {
		goto bE
	}
	aC = db
	goto S
bG:
	dc = 0
	if aC < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dd = m.G1
	if aC == 1 {
		goto bI
	}
	de = 24710
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd + de
	gm = m.G25
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dd+49421, b+48)
	a = m.M
bH:
	am = f
	an = dc
	ao = e
	ap = 807
	aq = c
	ar = h
	as = i
	at = 0
	goto k
bI:
	de = 98896
	goto bJ
bD:
	aF = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aF == 0 {
		eQ = 1
		goto ab
	}
	gr = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gs = Fn9907(m, gr, 2)
	a = m.M
	if !(0 <= gs) {
		a3 = F
		a4 = aF
		a5 = e
		a6 = c
		a7 = h
		a8 = i
		a9 = n
		goto a4
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		d = F
		j = aF
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do != 0 {
		d = F
		j = aF
		goto j
	}
	dp = F
	dq = n
	dr = aF
	goto V
bi:
	dA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA + 1
bK:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	ah = m.Env.PyObject_VectorcallMethod(m, gw, b+112, int32(-2147483647), dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto ao
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dE = 808
	if ah == 0 {
		eL = G
		eM = dE
		goto ad
	}
	dF = 0
	dG = Fn9925(m, G, ah)
	a = m.M
	if dG < dF {
		eH = G
		eI = ah
		eJ = dE
		eK = dF
		goto ae
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	if dG == 0 {
		h = d
		D = E
		i = j
		goto ba
	}
	goto bq
br:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bs
	}
	eO = dL
	eP = 809
	goto bj
D:
	goto bp
bt:
	gJ = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[356])))
	gK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bM, gK)
	a = m.M
	if aI == 0 {
		goto bL
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		s = aI
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4 + 1
	s = aI
ar:
	gO = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[357])))
	gP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d8 == 0 {
		goto bM
	}
	gQ = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, s, d7)
	a = m.M
	o = gQ
bN:
	d9 = 812
	if o == 0 {
		eL = s
		eM = d9
		goto ad
	}
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	ec = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[353])))
	bN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[354])))
	gT = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bN, gT)
	a = m.M
	if aJ == 0 {
		goto bO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ed {
		t = aJ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed + 1
	t = aJ
at:
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gY = m.G43
	if gX == gY {
		goto bP
	}
	ek = -2147483645
	aK = t
	aj = 0
	el = cK
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	bQ = Fn9763(m, aK, el, ek)
	a = m.M
	if aj == 0 {
		goto E
	}
	em = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < em {
		goto E
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = en
	if en != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto au
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	if bQ == 0 {
		goto D
	}
	ak = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto bR
	}
	eH = bQ
	eI = 0
	eJ = d9
	eK = o
	goto ae
bu:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bS
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dQ, gF)
	a = m.M
	if gG == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dR = Fn9774(m, bJ)
	a = m.M
	if dR == 0 {
		goto A
	}
	r = dR
	goto ag
bv:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dS + 1
bT:
	dT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dT + 1
bU:
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	aH = bK
	ai = bL
	dW = 4
	dX = b + 112
	goto bw
bL:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bV
	}
	gL = m.G11
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, d5, gM)
	a = m.M
	if gN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	d6 = Fn9774(m, bM)
	a = m.M
	if d6 == 0 {
		goto B
	}
	s = d6
	goto ar
bM:
	gR = m.Env.PyObject_GetAttr(m, s, d7)
	a = m.M
	o = gR
	goto bN
bO:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bW
	}
	gU = m.G11
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, ee, gV)
	a = m.M
	if gW == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ef = Fn9774(m, bN)
	a = m.M
	if ef == 0 {
		goto D
	}
	t = ef
	goto at
bP:
	bO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eg + 1
bX:
	eh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eh + 1
bY:
	ei = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ek = 4
	aK = bO
	aj = bP
	el = b + 112
	goto bQ
bR:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eq + 1
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(er))) = c
	gZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g0 = m.G43
	if gZ == g0 {
		goto b0
	}
	al = 0
	ew = -2147483647
	ex = b + 116
	aL = o
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	a2 = Fn9763(m, aL, ex, ew)
	a = m.M
	if al == 0 {
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto F
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
F:
	eA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto ay
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	if a2 == 0 {
		goto B
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eG = a2
	goto bx
b0:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	al = bS
	ew = 2
	ex = b + 112
	aL = bR
	goto b1
bn:
	eU = 98896
	goto bo
a5:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eZ
	e0 = 807
	if eZ != 0 {
		H = a4
		I = a5
		J = e0
		K = a6
		L = a7
		N = a8
		O = a9
		goto d
	}
	e1 = a3
	e2 = a4
	e3 = a5
	e4 = e0
	e5 = a6
	e6 = a7
	e7 = a8
	e8 = a9
	goto P
}

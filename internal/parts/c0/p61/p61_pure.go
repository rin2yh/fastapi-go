//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p60"
	"unsafe"
)

func Fn291(m *base.Module) int32 {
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
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 86342
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU + 3254
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU + 125401
	fp = m.G10
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aU+124823, e)
	a = m.M
c:
	e6 = m.G1
	Fn389(m, e6+86323, 3307, e6+2451)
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
	Fn389(m, b8+86323, 3319, b8+2451)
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
	fi = Fn526(m, l3, l1+l2<<2, e+56, bo, e+52, l2, bm, fh+86342, bo)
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
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aS + 86342
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aS + 3254
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aS + 125401
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aS+124823, e+32)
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
	k = Fn627(m, D, aj)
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
	Fn389(m, eR+86323, bk, eR+2451)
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
	Fn389(m, eB+86323, a4, eB+2451)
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
	cs = Fn597(m, b, fK)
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
	cv = Fn560(m, b, fO)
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
	d = Fn400(m, ay, cI, cJ)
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
	cD = Fn411(m, bs)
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
	cW = Fn424(m, gi)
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
	q = Fn395(m, c, an, bw)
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
	s = Fn395(m, ap, c, dh)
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
	E = Fn646(m, aq, f)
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
	l = Fn395(m, E, aa, dB)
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
	hi = Fn422(m, h, o, 0)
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
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, eG, b, d, eH, eI, bv, eJ, eK, eL, bw, eM, aI, eN, U, bx int32
	var by, eO, eP, eQ, bz, bA, bB, k, eR, bC, eS, bD, eT, eU, L, ay int32
	var bE, bF, eV, bG, bH, V, eW, eX, eY, eZ, bI, bJ, bK, e0, e1, az int32
	var e2, e3, W, aJ, bL, bM, X, e4, e5, e6, e7, bN, bO, e8, bP, e9 int32
	var aK, fa, Y, bQ, bR, fb, fc, fd, bS, fe, aL, ff, Z, bT, bU, fg int32
	var fh, fi, bV, l, fj, bW, fk, bX, fl, fm, N, bY, bZ, fn, b0, b1 int32
	var t, fo, aM, b2, fp, fq, b3, aN, b4, fr, b5, fs, aO, b6, ft, fu int32
	var b7, aP, b8, fv, b9, e, O, fw, fx, ca, cb, f, cc, fy, aQ, fz int32
	var aa, cd, ce, fA, fB, fC, cf, n, fD, cg, fE, ch, fF, fG, g, aR int32
	var ci, cj, ck, cl, fH, aS, fI, ab, cm, cn, fJ, fK, fL, co, o, fM int32
	var cp, fN, cq, fO, fP, p, aA, cr, cs, ct, fQ, aT, fR, ac, cu, cv int32
	var fS, fT, fU, cw, q, fV, cx, fW, cy, fX, fY, y, cz, cA, z, cB int32
	var cC, cD, cE, fZ, f0, aU, aV, cF, cG, cH, cI, u, A, cJ, cK, f1 int32
	var f2, f3, B, cL, ad, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, f4, aB, c2, c3, aW, c4, f5, aX, f6, ae, c5 int32
	var c6, f7, f8, f9, c7, c8, h, c9, ga, aY, gb, af, da, db, gc, gd int32
	var ge, dc, v, dd, aZ, gf, P, a0, ag, de, df, gg, gh, a1, a2, dg int32
	var dh, di, dj, ah, Q, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var a3, dv, dw, aC, gi, a4, C, aD, aE, dx, ai, dy, gj, a5, gk, aj int32
	var dz, dA, gl, gm, gn, dB, dC, r, gp, gq, a6, a7, dD, dE, dF, dG int32
	var ak, dH, R, dI, dJ, j, dK, dL, dM, dN, a8, dO, gr, gs, gt, gu int32
	var gv, gw, al, dP, a9, dQ, dR, dS, dT, dU, dV, gx, aF, dW, dX, ba int32
	var dY, gy, bb, gz, am, dZ, d0, gA, gB, gC, d1, i, d2, gD, bc, gE int32
	var an, d3, d4, gF, gG, gH, d5, S, gI, gJ, bd, be, d6, d7, d8, d9 int32
	var ao, T, ea, eb, gK, ec, ed, ee, ef, eg, eh, ei, aG, ej, ek, el int32
	var em, en, eo, bf, bg, bh, bi, bj, ep, bk, aH, bl, bm, bn, bo, eq int32
	var er, ap, D, E, s, F, G, H, I, es, et, bp, bq, br, aq, bs int32
	var bt, eu, ev, ar, as, at, au, av, ew, ex, aw, ax, J, K, ey, ez int32
	var eA, eB, w, x, eC, eD, c, gL, eE, gM, eF int32
	bu = 0
	eG = m.G0
	b = eG - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eH {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		eF = bu
	}
aF:
	m.G0 = b + 32
	return eF
g:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eF = gM
	goto aF
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3462(m, l0)
	a = m.M
	goto g
a:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gL == 0 {
		goto c
	}
	eE = m.G1
	Fn3657(m)
	a = m.M
	Fn3449(m, eE+15738, c, eE+1025)
	a = m.M
	goto c
d:
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eC {
		c = x
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eD
	if eD != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = x
	goto a
f:
	if J == 0 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto h
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	if K == 0 {
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eA {
		goto i
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eB
	if eB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	if aw == 0 {
		c = ax
		goto a
	}
	w = aw
	x = ax
	goto d
j:
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		aw = as
		ax = at
		J = au
		K = av
		goto f
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		aw = as
		ax = at
		J = au
		K = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aw = as
	ax = at
	J = au
	K = av
	goto f
y:
	if aq == 0 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eu {
		goto k
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ev
	if ev != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	if bp == 0 {
		aw = bq
		ax = br
		J = bs
		K = bt
		goto f
	}
	ar = bp
	as = bq
	at = br
	au = bs
	av = bt
	goto j
b:
	es = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < es {
		goto z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	if et != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bp = D
	bq = H
	br = E
	aq = F
	bs = G
	bt = I
	goto y
A:
	eq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
B:
	ap = 0
	if bm == ap {
		bp = bk
		bq = ap
		br = bl
		aq = bn
		bs = bo
		bt = ap
		goto y
	}
	D = bk
	E = bl
	s = bm
	F = bn
	G = bo
	H = ap
	I = ap
	goto b
l:
	ep = 0
	D = bf
	E = bg
	s = bh
	F = bi
	G = bj
	H = ep
	I = ep
	goto b
C:
	eo = 0
	bf = eo
	bg = em
	bh = e
	bi = en
	bj = eo
	goto l
D:
	em = 514
	en = f
	goto C
E:
	bf = 0
	bg = 515
	bh = e
	bi = f
	bj = g
	goto l
F:
	el = 0
	D = el
	E = aA
	s = e
	F = f
	G = g
	H = el
	I = p
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ba
	dY = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[251])))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[258])))
	gz = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bb, gz)
	a = m.M
	if am == 0 {
		goto aG
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dZ {
		i = am
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ + 1
	i = am
G:
	d2 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[251])))
	bc = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[259])))
	gE = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bc, gE)
	a = m.M
	if an == 0 {
		goto aH
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d3 {
		S = an
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d3 + 1
	S = an
H:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gJ = m.G43
	if gI == gJ {
		goto aI
	}
	ao = i
	T = 0
	ea = -2147483646
	eb = b + 4
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	gK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gK
	ec = Fn3439(m, ao, eb, ea)
	a = m.M
	if T == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	ef = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ef {
		goto I
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eg
	if eg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	eh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eh {
		goto J
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ei
	if ei != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	if ec != 0 {
		goto aK
	}
	c = 527
	goto a
o:
	gp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gq = m.G43
	if gp == gq {
		goto aL
	}
	ak = r
	dH = b + 4
	R = 0
	dI = -2147483648
aM:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	j = Fn3439(m, ak, dH, dI)
	a = m.M
	if R == dJ {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dM {
		goto K
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dN
	if dN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	a8 = 524
	if j == 0 {
		c = a8
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dO + 1
aN:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gt
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	al = m.Env.PyObject_VectorcallMethod(m, gw, b, int32(-2147483643), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		goto q
	}
	a9 = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		dR = a9
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto q
	}
	dR = dQ
aO:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dS
	if dS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if al == 0 {
		c = a8
		goto a
	}
	dT = Fn3668(m, l0, al, b+28)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dU {
		goto L
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dV
	if dV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	if dT == 1 {
		goto aP
	}
	if dT != 0 {
		c = a8
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ba = gx
	goto m
aQ:
	if 1073741823 < aE {
		c = aC
		goto a
	}
	dC = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		c = aC
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = aC
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	dy = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[251])))
	a5 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[256])))
	gk = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gj, a5, gk)
	a = m.M
	if aj == 0 {
		goto aR
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dz {
		r = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dz + 1
	r = aj
	goto o
r:
	c9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[251])))
	aY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[260])))
	gb = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, ga, aY, gb)
	a = m.M
	if af == 0 {
		goto aS
	}
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < da {
		v = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = da + 1
	v = af
M:
	dd = 517
	aZ = 0
	gf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = Fn3640(m, gf, aZ, aZ)
	a = m.M
	if P != 0 {
		goto aT
	}
	ar = v
	as = h
	at = dd
	au = aZ
	av = 0
	goto j
aU:
	c8 = 510
	if u != 0 {
		bk = z
		aH = u
		bl = c8
		bm = A
		bn = f
		bo = g
		goto A
	}
	bf = z
	bg = c8
	bh = A
	bi = f
	bj = g
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW
	c4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[251])))
	aX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[258])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f5, aX, f6)
	a = m.M
	if ae == 0 {
		goto aV
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		h = ae
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5 + 1
	h = ae
	goto r
t:
	eR = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[253])))
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bD == 0 {
		goto aW
	}
	eT = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, k, bC)
	a = m.M
	L = eT
aX:
	if L != 0 {
		goto aY
	}
	ay = 0
	bk = ay
	aH = k
	bl = 506
	bm = ay
	bn = ay
	bo = ay
	goto A
aE:
	if l2 != 0 {
		goto aZ
	}
	c = 524
	goto a
aD:
	if l2 != 0 {
		goto a0
	}
	c = 510
	goto a
aC:
	eI = m.G5
	if l2 == eI {
		goto a1
	}
	bv = 484
	if l2 == 0 {
		c = bv
		goto a
	}
	eJ = m.G1
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+79133)
	a = m.M
	c = bv
	goto a
a1:
	bw = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[251])))
	aI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[252])))
	eN = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aI, eN)
	a = m.M
	if U == 0 {
		goto a2
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		k = U
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bx + 1
	k = U
	goto t
a2:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto N
	}
	eO = m.G11
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, by, eP)
	a = m.M
	if eQ != 0 {
		goto a3
	}
	c = 506
	goto a
N:
	bz = Fn3452(m, aI)
	a = m.M
	if bz != 0 {
		k = bz
		goto t
	}
	c = 506
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
a0:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bA {
		aW = l2
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA + 1
	aW = l2
	goto s
aZ:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bB {
		ba = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB + 1
	ba = l2
	goto m
aW:
	eU = m.Env.PyObject_GetAttr(m, k, bC)
	a = m.M
	L = eU
	goto aX
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	if eV != L {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eW = m.G31
	if V == eW {
		goto R
	}
	eX = m.G30
	if V == eX {
		goto R
	}
	eY = m.G5
	if V != eY {
		goto a4
	}
R:
	eZ = m.G31
	bJ = base.B2i32(V == eZ)
a5:
	if bJ != 0 {
		goto Q
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e1
	az = 507
	e2 = m.G25
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	W = Fn3439(m, e3, b+4, -2147483647)
	a = m.M
	if W == bK {
		c = az
		goto a
	}
	aJ = 0
	Fn3484(m, W, aJ, aJ, aJ)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		c = az
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bM
	if bM != 0 {
		c = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	c = az
	goto a
Q:
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e4 = m.G31
	if X == e4 {
		goto S
	}
	e5 = m.G30
	if X == e5 {
		goto S
	}
	e6 = m.G5
	if X != e6 {
		goto a6
	}
S:
	e7 = m.G31
	bO = base.B2i32(X == e7)
a7:
	e8 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[251])))
	if bO == 0 {
		goto a8
	}
	e9 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[262])))
	fa = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, bP, aK, fa)
	a = m.M
	if Y == 0 {
		goto a9
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		e = Y
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bQ + 1
	e = Y
T:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fx = m.G17
	if fw != fx {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		f = O
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ca + 1
	f = O
U:
	cc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[251])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[263])))
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aQ, fz)
	a = m.M
	if aa == 0 {
		goto bb
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		n = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
	n = aa
V:
	fD = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[264])))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if ch == 0 {
		goto bc
	}
	fF = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, n, cg)
	a = m.M
	g = fF
bd:
	aR = 0
	if g != 0 {
		goto be
	}
	ci = 0
	D = n
	E = 514
	s = e
	F = f
	G = ci
	H = aR
	I = ci
	goto b
a4:
	bI = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if 0 <= bI {
		bJ = bI
		goto a5
	}
	c = 506
	goto a
a6:
	bN = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto a7
	}
	c = 509
	goto a
a8:
	fe = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[252])))
	ff = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, bP, aL, ff)
	a = m.M
	if Z == 0 {
		goto bf
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		l = Z
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bT + 1
	l = Z
W:
	fj = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[254])))
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if bX == 0 {
		goto bg
	}
	fl = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, l, bW)
	a = m.M
	N = fl
bh:
	if N != 0 {
		goto bi
	}
	w = l
	x = 519
	goto d
a9:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto X
	}
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, bR, fc)
	a = m.M
	if fd != 0 {
		goto bj
	}
	c = 510
	goto a
X:
	bS = Fn3452(m, aK)
	a = m.M
	if bS != 0 {
		e = bS
		goto T
	}
	c = 510
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bf:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto Y
	}
	fg = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, bU, fh)
	a = m.M
	if fi != 0 {
		goto bk
	}
	c = 519
	goto a
Y:
	bV = Fn3452(m, aL)
	a = m.M
	if bV != 0 {
		l = bV
		goto W
	}
	c = 519
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bg:
	fm = m.Env.PyObject_GetAttr(m, l, bW)
	a = m.M
	N = fm
	goto bh
bi:
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto Z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b0 {
		goto aa
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b1
	if b1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if fn != N {
		goto bl
	}
	if t != 0 {
		goto bm
	}
	c = 520
	goto a
bl:
	if t != 0 {
		goto bn
	}
	c = 522
	goto a
bm:
	fo = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[265])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b2 {
		b3 = aM
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2 + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[265])))
	b3 = fq
bo:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b3
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b4 {
		b5 = aN
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b4 + 1
	fr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b5 = fr
bp:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b5
	ai = t
	goto e
bn:
	fs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[255])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		b7 = aO
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[255])))
	b7 = fu
bq:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b7
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b8 {
		b9 = aP
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b8 + 1
	fv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b9 = fv
br:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b9
	ai = t
	goto e
ba:
	cb = m.Env.PyObject_Str(m, O)
	a = m.M
	if cb != 0 {
		f = cb
		goto U
	}
	em = 511
	en = 0
	goto C
bb:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto bs
	}
	fA = m.G11
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ce, fB)
	a = m.M
	if fC == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cf = Fn3452(m, aQ)
	a = m.M
	if cf == 0 {
		goto D
	}
	n = cf
	goto V
bc:
	fG = m.Env.PyObject_GetAttr(m, n, cg)
	a = m.M
	g = fG
	goto bd
be:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	cl = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[251])))
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[263])))
	fI = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fH, aS, fI)
	a = m.M
	if ab == 0 {
		goto bt
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		o = ab
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm + 1
	o = ab
ac:
	fM = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[266])))
	fN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cq == 0 {
		goto bu
	}
	fO = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, o, cp)
	a = m.M
	p = fO
bv:
	aA = 515
	if p != 0 {
		goto bw
	}
	D = o
	E = aA
	s = e
	F = f
	G = g
	H = aR
	I = 0
	goto b
bt:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bx
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cn, fK)
	a = m.M
	if fL == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	co = Fn3452(m, aS)
	a = m.M
	if co == 0 {
		goto E
	}
	o = co
	goto ac
bu:
	fP = m.Env.PyObject_GetAttr(m, o, cp)
	a = m.M
	p = fP
	goto bv
bw:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto ad
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	ct = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[251])))
	aT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[263])))
	fR = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aT, fR)
	a = m.M
	if ac == 0 {
		goto by
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		q = ac
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu + 1
	q = ac
ae:
	fV = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[267])))
	fW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cy == 0 {
		goto bz
	}
	fX = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, q, cx)
	a = m.M
	y = fX
bA:
	if y == 0 {
		D = q
		E = aA
		s = e
		F = f
		G = g
		H = aR
		I = p
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	z = Fn3689(m, p, y)
	a = m.M
	if z != 0 {
		goto bB
	}
	D = 0
	E = aA
	s = e
	F = f
	G = g
	H = y
	I = p
	goto b
by:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bC
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cv, fT)
	a = m.M
	if fU == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cw = Fn3452(m, aT)
	a = m.M
	if cw == 0 {
		goto F
	}
	q = cw
	goto ae
bz:
	fY = m.Env.PyObject_GetAttr(m, q, cx)
	a = m.M
	y = fY
	goto bA
bB:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto ah
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f0 = m.G43
	if fZ == f0 {
		goto bD
	}
	u = 0
	A = e
	cJ = b | 4
	cK = -2147483646
bE:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	f3 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[268])))
	if B == 0 {
		goto aU
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
bF:
	ad = m.Env.PyObject_Vectorcall(m, A, cJ, cK, B)
	a = m.M
	if u == 0 {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto aj
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		goto ak
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cT
	if cT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto al
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cV
	if cV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	cY = 510
	if ad == 0 {
		c = cY
		goto a
	}
	cZ = Fn3668(m, l0, ad, b+28)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		goto an
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c1
	if c1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	if cZ == 1 {
		goto bG
	}
	if cZ != 0 {
		c = cY
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aW = f4
	goto s
bD:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cF {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cF + 1
bH:
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cG {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cG + 1
bI:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto ao
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	u = aV
	A = aU
	cJ = b
	cK = 3
	goto bE
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c2 {
		goto v
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c3
	if c3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
aV:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto ap
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, c6, f8)
	a = m.M
	if f9 != 0 {
		goto bJ
	}
	c = 517
	goto a
ap:
	c7 = Fn3452(m, aX)
	a = m.M
	if c7 != 0 {
		h = c7
		goto r
	}
	c = 517
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
aS:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto aq
	}
	gc = m.G11
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, db, gd)
	a = m.M
	if ge != 0 {
		goto bK
	}
	w = h
	x = 517
	goto d
aq:
	dc = Fn3452(m, aY)
	a = m.M
	if dc != 0 {
		v = dc
		goto M
	}
	w = h
	x = 517
	goto d
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aT:
	a0 = 0
	ag = Fn3640(m, P, a0, a0)
	a = m.M
	if ag == 0 {
		ar = v
		as = h
		at = dd
		au = P
		av = a0
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < de {
		goto ar
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = df
	if df != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	gg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G43
	if gg == gh {
		goto bL
	}
	ah = h
	Q = 0
	dk = -2147483646
	dl = b + 4
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	dm = Fn3439(m, ah, dl, dk)
	a = m.M
	if Q == 0 {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dn {
		goto w
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = do
	if do != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	dp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dp {
		goto as
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	dr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	dt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dt {
		goto au
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = du
	if du != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	if dm != 0 {
		goto bN
	}
	c = 517
	goto a
bL:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dg {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dg + 1
bO:
	dh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dh + 1
bP:
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < di {
		goto av
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	ah = a1
	Q = a2
	dk = 3
	dl = b
	goto bM
bN:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dm
	dv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dv {
		goto aw
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dw
	if dw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	aC = 518
	gi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = 0
	C = Fn3640(m, gi, a4, a4)
	a = m.M
	if C == a4 {
		c = aC
		goto a
	}
	aD = Fn3640(m, C, -1, 1)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		goto aQ
	}
	if 1073741823 < aE {
		ai = aD
		goto e
	}
	dx = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		ai = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ai = aD
	goto e
aR:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto ax
	}
	gl = m.G11
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dA, gm)
	a = m.M
	if gn != 0 {
		goto bQ
	}
	c = 524
	goto a
ax:
	dB = Fn3452(m, a5)
	a = m.M
	if dB != 0 {
		r = dB
		goto o
	}
	c = 524
	goto a
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
aL:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dD {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dD + 1
bR:
	dE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE + 1
bS:
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto ay
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	ak = a6
	dH = b
	R = a7
	dI = 1
	goto aM
aP:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto g
aG:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto az
	}
	gA = m.G11
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, d0, gB)
	a = m.M
	if gC != 0 {
		goto bT
	}
	c = 527
	goto a
az:
	d1 = Fn3452(m, bb)
	a = m.M
	if d1 != 0 {
		i = d1
		goto G
	}
	c = 527
	goto a
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
aH:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto aA
	}
	gF = m.G11
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, d4, gG)
	a = m.M
	if gH != 0 {
		goto bU
	}
	w = i
	x = 527
	goto d
aA:
	d5 = Fn3452(m, bc)
	a = m.M
	if d5 != 0 {
		S = d5
		goto H
	}
	w = i
	x = 527
	goto d
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
aI:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d6 + 1
bV:
	d7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < d7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = d7 + 1
bW:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d8 {
		goto aB
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d9
	if d9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	ao = bd
	T = be
	ea = 3
	eb = b
	goto aJ
aK:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ec
	if aG == 0 {
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ej {
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ek
	if ek != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto c
}
func Fn4585(m *base.Module) int32 {
	a := m.M
	var bc, b, ae, c, B, bd, be, bf, bg, bh, bi, af, ag, W, bj, bk int32
	var bl, bm, ah, r, bn, bo, bp, bq, br, bs, ai, C, bt, bu, bv, bw int32
	var bx, by, aj, ak, X, bz, bA, bB, bC, al, s, bD, bE, bF, bG, bH int32
	var bI, am, O, bJ, bK, bL, bM, bN, an, P, bO, bP, bQ, bR, bS, ao int32
	var t, bT, bU, bV, bW, bX, bY, bZ, ap, aq, Y, b0, b1, b2, b3, ar int32
	var D, b4, b5, b6, b7, b8, b9, as, E, ca, cb, cc, cd, ce, cf, at int32
	var Q, cg, ch, ci, cj, ck, au, R, cl, cm, cn, co, cp, av, F, cq int32
	var cr, cs, ct, cu, cv, aw, G, cw, cx, cy, cz, cA, cB, ax, u, cC int32
	var cD, cE, cF, cG, cH, cI, ay, S, cJ, cK, cL, cM, cN, az, H, cO int32
	var cP, cQ, cR, cS, cT, aA, I, cU, cV, cW, cX, cY, cZ, aB, J, c0 int32
	var c1, c2, c3, c4, c5, aC, v, c6, c7, c8, c9, da, db, dc, aD, K int32
	var dd, de, df, dg, dh, di, aE, L, dj, dk, dl, dm, dn, do, aF, w int32
	var dp, dq, dr, ds, dt, du, dv, aG, N, dw, dx, dy, dz, dA, dB, aH int32
	var aI, Z, dC, dD, dE, dF, aJ, x, dG, dH, dI, dJ, dK, dL, aK, T int32
	var dM, dN, dO, dP, dQ, aL, o, dR, dS, dT, dU, dV, dW, dX, dY, aM int32
	var p, dZ, d0, d1, d2, d3, d4, d5, d6, aN, q, d7, d8, d9, ea, eb int32
	var ec, ed, ee, aO, y, ef, eg, eh, ei, ej, ek, el, aP, z, em, en int32
	var eo, ep, eq, er, es, aQ, A, et, eu, ev, ew, ex, ey, ez, aR, aS int32
	var aa, eA, eB, eC, eD, aT, aU, ab, eE, eF, eG, eH, aV, j, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, aW, k, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, aX, l, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, aY, d, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aZ, e, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, a0, f, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, a1, g, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, a2, h, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, a3, i, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, a4, U, gL, gM int32
	var gN, gO, gP, a5, n, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, a6 int32
	var a7, a8, ac, a9, ad, ba, bb, V int32
	var g0, g1, g2 int64
	bc = m.G0
	b = bc - 240
	m.G0 = b
	ae = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		V = ae
		goto b
	}
	B = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[274])))
	af = Fn4634(m, b+188, b+192, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[275]))) = af
	if af == 0 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[272])))
	bl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[277])))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[278])))
	ah = Fn4634(m, b+184, b+192, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[279]))) = ah
	if ah == ag {
		goto a
	}
	r = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bn
	g0 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g0
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[283])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[284])))
	ai = Fn4634(m, b+180, b+192, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[285]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[272])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	by = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[274])))
	aj = Fn4634(m, b+176, b+192, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[287]))) = aj
	if aj == 0 {
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	X = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	bB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[277])))
	bC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[289])))
	al = Fn4634(m, b+172, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[290]))) = al
	if al == ak {
		goto a
	}
	s = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	g1 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g1
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	am = Fn4634(m, b+168, b+192, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292]))) = am
	if am == 0 {
		goto a
	}
	O = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[272])))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[294])))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[295])))
	an = Fn4634(m, b+164, b+192, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[296]))) = an
	if an == 0 {
		goto a
	}
	P = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[272])))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[298])))
	bS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[295])))
	ao = Fn4634(m, b+160, b+192, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[299]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[272])))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[303])))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[304])))
	ap = Fn4634(m, b+156, b+192, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[305]))) = ap
	if ap == 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	Y = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[272])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[277])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[307])))
	ar = Fn4634(m, b+152, b+192, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[308]))) = ar
	if ar == aq {
		goto a
	}
	D = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[311])))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[312])))
	as = Fn4634(m, b+148, b+192, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[313]))) = as
	if as == 0 {
		goto a
	}
	E = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[315])))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[316])))
	at = Fn4634(m, b+144, b+192, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[317]))) = at
	if at == 0 {
		goto a
	}
	Q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[272])))
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[319])))
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[304])))
	au = Fn4634(m, b+140, b+192, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[320]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[272])))
	co = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[322])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323])))
	av = Fn4634(m, b+136, b+192, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324]))) = av
	if av == 0 {
		goto a
	}
	F = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[272])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[327])))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[328])))
	aw = Fn4634(m, b+132, b+192, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[329]))) = aw
	if aw == 0 {
		goto a
	}
	G = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[272])))
	cA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[331])))
	cB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[332])))
	ax = Fn4634(m, b+128, b+192, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[333]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[337])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[338])))
	ay = Fn4634(m, b+124, b+192, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[339]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[272])))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[341])))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[342])))
	az = Fn4634(m, b+120, b+192, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[343]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[272])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[345])))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[346])))
	aA = Fn4634(m, b+116, b+192, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[347]))) = aA
	if aA == 0 {
		goto a
	}
	I = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[272])))
	cY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[349])))
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[350])))
	aB = Fn4634(m, b+112, b+192, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[351]))) = aB
	if aB == 0 {
		goto a
	}
	J = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[272])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[349])))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[353])))
	aC = Fn4634(m, b+108, b+192, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[354]))) = aC
	if aC == 0 {
		goto a
	}
	v = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272])))
	db = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[349])))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[357])))
	aD = Fn4634(m, b+104, b+192, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[358]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[272])))
	dh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[361])))
	di = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[362])))
	aE = Fn4634(m, b+100, b+192, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[363]))) = aE
	if aE == 0 {
		goto a
	}
	L = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[272])))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[361])))
	do = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[365])))
	aF = Fn4634(m, b+96, b+192, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[366]))) = aF
	if aF == 0 {
		goto a
	}
	w = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[272])))
	du = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[361])))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[368])))
	aG = Fn4634(m, b+92, b+192, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[369]))) = aG
	if aG == 0 {
		goto a
	}
	N = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[272])))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[273])))
	dB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[274])))
	aH = Fn4634(m, b+88, b+192, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[372]))) = aH
	if aH == 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aI
	Z = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[272])))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[277])))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[374])))
	aJ = Fn4634(m, b+84, b+192, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[375]))) = aJ
	if aJ == aI {
		goto a
	}
	x = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	g2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g2
	dH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[272])))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[283])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	aK = Fn4634(m, b+80, b+192, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[377]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[272])))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[379])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[380])))
	aL = Fn4634(m, b+76, b+192, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[381]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	dX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[387])))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[388])))
	aM = Fn4634(m, b+72, b+192, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[389]))) = aM
	if aM == 0 {
		goto a
	}
	p = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[272])))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[387])))
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[388])))
	aN = Fn4634(m, b+68, b+192, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[391]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[272])))
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[387])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[393])))
	aO = Fn4634(m, b+64, b+192, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[394]))) = aO
	if aO == 0 {
		goto a
	}
	y = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272])))
	ek = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[396])))
	el = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[397])))
	aP = Fn4634(m, b+60, b+192, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[398]))) = aP
	if aP == 0 {
		goto a
	}
	z = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = em
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[272])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[396])))
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[397])))
	aQ = Fn4634(m, b+56, b+192, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[400]))) = aQ
	if aQ == 0 {
		goto a
	}
	A = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[272])))
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[396])))
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[402])))
	aR = Fn4634(m, b+52, b+192, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[403]))) = aR
	if aR == 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	aa = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[272])))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[405])))
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[406])))
	aT = Fn4634(m, b+48, b+192, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[407]))) = aT
	if aT == aS {
		goto a
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aU
	ab = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[272])))
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[409])))
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[410])))
	aV = Fn4634(m, b+44, b+192, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[411]))) = aV
	if aV == aU {
		goto a
	}
	j = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[272])))
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[418])))
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[419])))
	aW = Fn4634(m, b+40, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[420]))) = aW
	if aW == 0 {
		goto a
	}
	k = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[272])))
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[418])))
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[422])))
	aX = Fn4634(m, b+36, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[423]))) = aX
	if aX == 0 {
		goto a
	}
	l = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	fj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[418])))
	fk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[425])))
	aY = Fn4634(m, b+32, b+192, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[426]))) = aY
	if aY == 0 {
		goto a
	}
	d = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[418])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[430])))
	aZ = Fn4634(m, b+28, b+192, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[431]))) = aZ
	if aZ == 0 {
		goto a
	}
	e = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[418])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[433])))
	a0 = Fn4634(m, b+24, b+192, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[434]))) = a0
	if a0 == 0 {
		goto a
	}
	f = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[418])))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[436])))
	a1 = Fn4634(m, b+20, b+192, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[437]))) = a1
	if a1 == 0 {
		goto a
	}
	g = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[418])))
	gh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[440])))
	a2 = Fn4634(m, b+16, b+192, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[441]))) = a2
	if a2 == 0 {
		goto a
	}
	h = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	gv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[418])))
	gw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440])))
	a3 = Fn4634(m, b+12, b+192, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[443]))) = a3
	if a3 == 0 {
		goto a
	}
	i = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[418])))
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[445])))
	a4 = Fn4634(m, b+8, b+192, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[446]))) = a4
	if a4 == 0 {
		goto a
	}
	U = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[272])))
	gO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[448])))
	gP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[449])))
	a5 = Fn4634(m, b+4, b+192, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[450]))) = a5
	if a5 == 0 {
		goto a
	}
	n = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272])))
	gY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[418])))
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[453])))
	a6 = Fn4634(m, b, b+192, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[454]))) = a6
	if a6 == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		V = 0
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	ac = 0
	if a8 == ac {
		bb = ac
		goto c
	}
	V = ac
b:
	m.G0 = b + 240
	return V
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = bb
	goto b
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		V = ae
		goto b
	}
	ad = -1
	ba = a9 + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		V = ad
		goto b
	}
	bb = ad
	goto c
}
func Fn7347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, eg, b, c, eh, ei, bg, ej, ek, el, bh, bi, em, aD, en, O int32
	var bj, bk, eo, ep, eq, aE, aF, aG, aH, bl, bm, er, es, bn, et, bo int32
	var bp, eu, w, aI, ev, bq, br, bs, ew, ex, ey, ez, eA, aJ, aK, P int32
	var bt, Q, eB, bu, eC, eD, eE, eF, eG, bv, eH, bw, bx, x, y, z int32
	var by, bz, bA, eI, ae, bB, bC, aL, af, bD, bE, aM, aN, bF, eJ, j int32
	var eK, eL, bG, R, eM, bH, eN, eO, eP, eQ, eR, ag, aO, bI, bJ, bK int32
	var bL, S, A, bM, bN, eS, eT, B, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var eU, eV, ah, bW, bX, aP, aQ, bY, bZ, aR, b0, eW, T, eX, ai, b1 int32
	var b2, eY, b3, b4, b5, b6, eZ, e0, b7, b8, b9, aj, C, ca, cb, cc int32
	var cd, e1, k, e2, e3, ak, al, ce, cf, cg, ch, U, D, ci, cj, e4 int32
	var aS, ck, cl, cm, cn, e5, e6, e7, aT, p, e8, co, aU, cp, aV, cq int32
	var e9, q, r, s, cr, fa, aW, fb, V, cs, ct, fc, fd, fe, cu, W int32
	var cv, ff, E, cw, cx, cy, cz, cA, cB, fg, aX, F, G, H, cC, cD int32
	var cE, cF, cG, cH, cI, e, f, g, I, fh, fi, fj, aY, aZ, fk, l int32
	var fl, fm, a0, a1, cJ, cK, cL, cM, cN, X, a2, cO, Y, cP, cQ, cR int32
	var cS, cT, a3, cU, cV, am, t, u, cW, cX, fn, a4, cY, cZ, a5, c0 int32
	var c1, a6, c2, c3, c4, an, c5, c6, c7, c8, c9, da, db, fo, fp, fq int32
	var ao, ap, aq, ar, dc, dd, fr, a7, fs, Z, de, df, ft, fu, fv, a8 int32
	var n, fw, fx, as, at, dg, dh, di, dj, aa, J, dk, dl, dm, K, dn int32
	var do, dp, dq, dr, ds, dt, au, du, dv, a9, dw, dx, ba, dy, fy, dz int32
	var dA, dB, fz, bb, fA, ab, dC, dD, fB, fC, fD, bc, o, fE, fF, av int32
	var aw, dE, dF, dG, dH, ac, L, dI, dJ, dK, N, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, bd, dU, dV, dW, ax, dX, dY, d, ay, dZ, d0, v int32
	var az, d1, d2, aA, d3, d4, fG, d5, fH, be, d6, fI, ad, aB, d7, d8 int32
	var fJ, d9, ea, eb, ec, fK, fL, ed, ee, ef, aC, i int32
	var bf int64
	_ = eA
	h = 0
	eg = m.G0
	b = eg - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eh {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto ar
	default:
		i = h
	}
b:
	m.G0 = b + 32
	return i
d:
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d6 {
		ad = be
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d6 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = fI
as:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto k
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	fJ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[455])))
	if d9 == 0 {
		goto at
	}
	ea = m.G1
	eb = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[455]))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(ea+966500+eb<<2+2488)))
	m.Env.X_Py_NewReference(m, ec)
	a = m.M
	aC = ec
au:
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ad
	m.Env.PyObject_GC_Track(m, aC)
	a = m.M
	i = aC
	goto b
e:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = fH
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	goto e
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az == 0 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d1 {
		goto l
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d2
	if d2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aA == 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fG == 0 {
		goto c
	}
	Fn7332(m, 1)
	a = m.M
	d5 = m.G1
	Fn7068(m, d5+72255, v, d5+1506)
	a = m.M
	goto c
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay == 0 {
		v = d
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dZ {
		v = d
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d0
	if d0 != 0 {
		v = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	v = d
	goto f
av:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
F:
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto d
G:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dy {
		dz = ba
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dy + 1
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dz = fy
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dz
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[456])))
	bb = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[457])))
	fA = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bb, fA)
	a = m.M
	if ab == dA {
		goto ax
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	o = ab
az:
	fE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fF = m.G43
	if fE == fF {
		goto aA
	}
	ac = o
	L = 0
	dI = b + 8
	dJ = -2147483648
aB:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = Fn7060(m, ac, dI, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	if L == dK {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dP
	dQ = 166
	if N == dP {
		d = dQ
		goto a
	}
	dR = Fn7328(m, l0, N, b+28)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dS {
		goto I
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dT
	if dT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if dR == 1 {
		goto av
	}
	if dR != 0 {
		d = dQ
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dU {
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dV
	if dV != 0 {
		goto d
	}
	dW = bd
	goto F
aC:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dc
	dd = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[456])))
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[458])))
	fs = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a7, fs)
	a = m.M
	if Z == dc {
		goto aD
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = de + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	n = Z
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = m.G43
	if fw == fx {
		goto aG
	}
	aa = n
	J = 0
	dk = b + 8
	dl = -2147483648
aH:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = Fn7060(m, aa, dk, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	if J == dm {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if K != 0 {
		goto aI
	}
	v = 164
	goto f
h:
	Fn7336(m, l1, aq, ap, ar)
	a = m.M
	d = ao
	goto a
aJ:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fp
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	fq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fq
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
i:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		goto aK
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = cX + 1
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c2 {
		goto M
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = c3
	if c3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
M:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = am
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c5
	if an == c5 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if u == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
g:
	I = 0
	Fn7023(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	Fn7023(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	Fn7023(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	fh = m.G63
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = Fn7330(m, l1, fi)
	a = m.M
	if fj != 0 {
		goto aL
	}
	Fn7336(m, l1, f, e, g)
	a = m.M
	d = 159
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	if G == cC {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cF {
		goto u
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cG
	if cG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if H == 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI == 0 {
		dW = H
		goto F
	}
	goto d
N:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e3 = m.G43
	if e2 == e3 {
		goto aM
	}
	U = k
	D = 0
	ci = b + 8
	cj = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e4
	aS = Fn7060(m, U, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	if D == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if aS != 0 {
		goto aO
	}
	d = 156
	goto a
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		goto c
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = cd + 1
	goto c
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b0 {
		T = aR
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b0 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = eW
aP:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eX
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	eY = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[455])))
	if b3 == 0 {
		goto aQ
	}
	b4 = m.G1
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[455]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+966500+b5<<2+2488)))
	m.Env.X_Py_NewReference(m, b6)
	a = m.M
	aj = b6
aR:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = T
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	i = aj
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	eS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eT
	B = Fn7060(m, S, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if A == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	bS = 171
	if B == 0 {
		d = bS
		goto a
	}
	bT = Fn7328(m, l0, B, b+28)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bT == 1 {
		goto aS
	}
	if bT != 0 {
		d = bS
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = eU
	goto w
aT:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bI + 1
aU:
	bJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	S = aO
	A = ag
	bM = b + 4
	bN = 3
	goto R
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bG == 0 {
		d = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if R == 0 {
		d = z
		goto a
	}
	eM = m.G63
	bH = *(*int32)(unsafe.Add(a, uint32(eM)))
	if R == bH {
		C = x
		goto j
	}
	eN = m.G22
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.G29
	if R == eO {
		d = z
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if R == eQ {
		d = z
		goto a
	}
	eR = Fn7105(m, R, bH)
	a = m.M
	if eR != 0 {
		C = x
		goto j
	}
	d = z
	goto a
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	if af == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto A
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bE
	if bE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bF {
		j = aN
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bF + 1
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = eJ
aX:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eL = m.G43
	if eK == eL {
		goto aT
	}
	S = j
	A = aM
	bM = b + 8
	bN = -2147483646
	goto R
B:
	y = Fn7349(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = 170
	if y == 0 {
		d = z
		goto a
	}
	by = Fn7328(m, l0, y, b+28)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto V
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if by == 1 {
		goto aY
	}
	if by != 0 {
		goto aW
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aL = eI
	goto z
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	if l2 != 0 {
		x = bx
		goto B
	}
	d = 172
	goto a
aq:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH
	if l2 != 0 {
		goto aZ
	}
	d = 171
	goto a
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	if l2 != 0 {
		goto a0
	}
	P = 170
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		d = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if Q == 0 {
		d = P
		goto a
	}
	eB = m.G63
	bu = *(*int32)(unsafe.Add(a, uint32(eB)))
	if Q == bu {
		C = aK
		goto j
	}
	eC = m.G22
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.G29
	if Q == eD {
		d = P
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if Q == eF {
		d = P
		goto a
	}
	eG = Fn7105(m, Q, bu)
	a = m.M
	if eG == 0 {
		d = P
		goto a
	}
	C = aK
	goto j
ao:
	if l2 != 0 {
		goto a1
	}
	d = 168
	goto a
an:
	if l2 != 0 {
		goto d
	}
	d = 166
	goto a
am:
	if l2 != 0 {
		goto G
	}
	d = 164
	goto a
al:
	er = *(*int32)(unsafe.Add(a, uint32(c)+36))
	es = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bf
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	et = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bf
	bo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = et
	if l2 != 0 {
		am = bp
		t = bn
		u = bo
		goto i
	}
	ao = 161
	ap = bp
	aq = bn
	ar = bo
	goto h
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bl
	if l2 == bl {
		e = aF
		f = aG
		g = aH
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		aX = l2
		F = aF
		G = aG
		H = aH
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + 1
	aX = l2
	F = aF
	G = aG
	H = aH
	goto s
aj:
	ei = m.G5
	if l2 == ei {
		goto a2
	}
	bg = 150
	if l2 == 0 {
		d = bg
		goto a
	}
	ej = m.G1
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	m.Env.PyErr_SetString(m, el, ej+34790)
	a = m.M
	d = bg
	goto a
a2:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	bi = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[456])))
	aD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[459])))
	en = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, em, aD, en)
	a = m.M
	if O == bh {
		goto a3
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	k = O
	goto N
a3:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto W
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bk, ep)
	a = m.M
	if eq != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = 156
	goto a
W:
	aE = Fn7071(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	if aE != 0 {
		k = aE
		goto N
	}
	d = 156
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a1:
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[460])))
	if aI != ev {
		goto a6
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bq + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = w
	goto B
a6:
	br = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if br == 0 {
		goto a8
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if bs != 0 {
		goto a9
	}
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	ex = m.G1
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, ex+30653, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = 170
	goto a
a9:
	aJ = m.T0[bs].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	if aJ != 0 {
		x = aJ
		goto B
	}
	d = 170
	goto a
a0:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		aL = l2
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv + 1
	aL = l2
	goto z
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bw {
		aP = l2
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bw + 1
	aP = l2
	goto w
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto e
aS:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eV
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	goto e
aQ:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[461])))
	b7 = m.Env.X_PyObject_GC_New(m, e0)
	a = m.M
	if b7 != 0 {
		aj = b7
		goto aR
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		i = h
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = h
	goto b
aM:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce + 1
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cf {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cf + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	U = al
	D = ak
	ci = b + 4
	cj = 2
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e6 = m.G5
	if e5 != e6 {
		goto aC
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = e7
bc:
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	if p == 0 {
		goto bd
	}
	e8 = m.G5
	if p != e8 {
		goto be
	}
bd:
	co = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if co != 0 {
		aT = co
		goto bc
	}
	aU = 0
	q = aU
	r = aU
	s = aU
bf:
	cr = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[456])))
	aW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[462])))
	fb = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aW, fb)
	a = m.M
	if V == 0 {
		goto bg
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cs + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = V
bi:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	ff = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	E = Fn7060(m, W, b+8, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cy
	if E == cy {
		e = q
		f = r
		g = s
		goto g
	}
	cz = Fn7328(m, l0, E, b+28)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	if cz == 1 {
		goto bj
	}
	if cz != 0 {
		e = q
		f = r
		g = s
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aX = fg
	F = q
	G = r
	H = s
	goto s
be:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cp + 1
bk:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cq {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cq + 1
bl:
	e9 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	r = aV
	s = e9
	goto bf
bg:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bm
	}
	fc = m.G11
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, ct, fd)
	a = m.M
	if fe == 0 {
		e = q
		f = r
		g = s
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cu = Fn7071(m, aW)
	a = m.M
	if cu == 0 {
		e = q
		f = r
		g = s
		goto g
	}
	W = cu
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
aL:
	aY = m.G1
	Fn7068(m, aY+72239, 159, aY+1506)
	a = m.M
	Fn7331(m, l1, b+24, b+20, b+16)
	a = m.M
	aZ = 161
	fk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[463])))
	l = Fn7058(m, fk)
	a = m.M
	if l == 0 {
		ao = aZ
		ap = e
		aq = f
		ar = g
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fm = m.G43
	if fl == fm {
		goto bn
	}
	cN = b + 8
	X = l
	a2 = 0
	cO = -2147483648
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	Y = Fn7060(m, X, cN, cO)
	a = m.M
	Fn7023(m, a2)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	if Y == 0 {
		ao = aZ
		ap = e
		aq = f
		ar = g
		goto h
	}
	cR = Fn7328(m, l0, Y, b+28)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	if cR == 1 {
		goto aJ
	}
	if cR != 0 {
		ao = aZ
		ap = e
		aq = f
		ar = g
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cU {
		am = e
		t = f
		u = g
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV
	if cV != 0 {
		am = e
		t = f
		u = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	am = e
	t = f
	u = g
	goto i
bn:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cJ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cJ + 1
bp:
	cK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cK + 1
bq:
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	cN = b + 4
	X = a0
	a2 = a1
	cO = 1
	goto bo
aD:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ad
	}
	ft = m.G11
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, df, fu)
	a = m.M
	if fv != 0 {
		goto br
	}
	v = 164
	goto f
ad:
	a8 = Fn7071(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	if a8 != 0 {
		n = a8
		goto aF
	}
	v = 164
	goto f
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aG:
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
bs:
	dh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dh {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dh + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	aa = at
	J = as
	dk = b + 4
	dl = 1
	goto aH
aI:
	dr = Fn7328(m, l0, K, b+28)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if dr == 1 {
		goto bu
	}
	if dr != 0 {
		d = 164
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dw {
		goto ag
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dx
	if dx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto G
bu:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dv
	if dv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
ax:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto ah
	}
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, dD, fC)
	a = m.M
	if fD != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 166
	goto a
ah:
	bc = Fn7071(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	if bc != 0 {
		o = bc
		goto az
	}
	d = 166
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aA:
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dE + 1
bw:
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	ac = aw
	L = av
	dI = b + 4
	dJ = 1
	goto aB
at:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[461])))
	ed = m.Env.X_PyObject_GC_New(m, fL)
	a = m.M
	if ed != 0 {
		aC = ed
		goto au
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		i = h
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = h
	goto b
}
func Fn7938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eJ, b, bA, eK, aA, bB, a8, bC, a9, bD, eL, eM, ba, bE, bb, bF int32
	var aB, eN, eO, eP, eQ, eR, bG, bc, bd, bH, eS, bI, bJ, be, aa, ab int32
	var eT, eU, eV, eW, bK, eX, bL, R, e, eY, bM, eZ, e0, u, f, e1 int32
	var e2, e3, e4, bN, bO, bP, bQ, bR, bS, e5, e6, ah, ai, bT, bU, aj int32
	var bV, e7, bW, e8, bX, e9, fa, A, fb, bY, fc, bZ, fd, fe, v, b0 int32
	var b1, ff, fg, fh, fi, b2, b3, b4, b5, b6, b7, b8, c, d, fj, b9 int32
	var fk, ca, fl, fm, B, fn, cb, fo, cc, fp, fq, w, cd, ce, cf, fr int32
	var fs, ft, fu, cg, ch, ci, cj, ck, fv, aC, fw, aD, fx, fy, C, fz int32
	var cl, fA, cm, fB, fC, s, cn, co, cp, fD, fE, S, cq, fF, fG, g int32
	var cr, cs, ct, cu, cv, cw, bf, cx, fH, fI, cy, cz, aE, cA, fJ, cB int32
	var bg, cC, cD, ak, fK, fL, fM, fN, bh, cE, cF, cG, fO, fP, fQ, aF int32
	var cH, bi, cI, cJ, bj, cK, al, am, cL, cM, t, cN, cO, fR, bk, L int32
	var an, fS, fT, cP, cQ, cR, cS, cT, n, o, cU, cV, cW, cX, fU, cY int32
	var fV, cZ, fW, fX, x, c0, c1, c2, fY, fZ, y, c3, bl, c4, c5, c6 int32
	var f0, f1, f2, f3, c7, c8, f4, f5, D, f6, c9, f7, da, f8, f9, T int32
	var db, dc, dd, de, df, p, ga, dg, gb, dh, gc, gd, E, ge, di, gf int32
	var dj, gg, gh, r, dk, dl, gi, bm, dm, gj, ao, bn, dn, bo, do, dp int32
	var dq, dr, ap, ds, bp, bq, br, gk, gl, bs, dt, gm, gn, gp, gq, bt int32
	var gr, gs, aq, du, aG, ar, dv, dw, dx, dy, gt, dz, gu, dA, gv, gw int32
	var F, gx, dB, gy, dC, gz, gA, q, dD, dE, gB, gC, dF, aH, dG, gD int32
	var gE, gF, gG, aI, dH, dI, dJ, dK, dL, dM, dN, dO, gH, gI, as, bu int32
	var dP, dQ, dR, dS, dT, dU, gJ, dV, gK, dW, gL, gM, dX, dY, dZ, gN int32
	var gO, aJ, d0, d1, d2, d3, d4, d5, d6, d7, aK, d8, d9, ea, eb, gP int32
	var ec, ed, gQ, gR, gS, bv, bw, bx, by, bz, at, aL, aM, aN, aO, aP int32
	var ee, ef, ac, ad, ae, af, ag, eg, eh, ei, gT, gU, au, aQ, ej, av int32
	var ek, el, aw, em, en, eo, ep, eq, z, N, O, P, Q, er, es, G int32
	var H, I, J, U, V, W, X, et, eu, aR, aS, aT, aU, h, i, j int32
	var k, l, ev, aV, aW, aX, aY, aZ, a0, a1, a2, ew, ex, K, Y, Z int32
	var ey, ez, a3, eA, eB, a4, eC, eD, ax, a5, gV, gW, gX, a6, eE, eF int32
	var a7, eG, eH, eI, ay, az int32
	var gY int64
	_, _, _, _, _ = eP, fN, fQ, gS, gX
	eJ = m.G0
	b = eJ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bA = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eK
	gY = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gY
	if l3 == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto z
	}
	bB = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto A
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 13216
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 30796
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aB+124823, b+48)
	a = m.M
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a7 == 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eG {
		goto p
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eH
	if eH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	eI = m.G1
	Fn7794(m, eI+13172, 224, eI+729)
	a = m.M
	ay = b
	az = 0
h:
	m.G0 = ay + 128
	return az
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == 0 {
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eE {
		goto g
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eF
	if eF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5 + 13216
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5 + 30796
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, a5+124823, b+80)
	a = m.M
	goto f
au:
	ax = aa + 2
	goto d
av:
	ax = aa + 3
	goto d
i:
	eX = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[466])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bM == 0 {
		goto aw
	}
	eZ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	u = eZ
ax:
	f = 0
	if u != 0 {
		goto ay
	}
	aQ = 236
q:
	ej = 0
	h = b
	i = ej
	j = ej
	k = f
	l = aQ
a:
	ev = m.G1
	Fn7794(m, ev+13172, l, ev+729)
	a = m.M
	aV = h
	aW = i
	aX = j
	aY = k
B:
	if aW == 0 {
		K = aV
		Y = aX
		Z = aY
		goto r
	}
	aZ = aV
	a0 = aW
	a1 = aX
	a2 = aY
az:
	ew = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ew {
		K = aZ
		Y = a1
		Z = a2
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ex
	if ex != 0 {
		K = aZ
		Y = a1
		Z = a2
		goto r
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	K = aZ
	Y = a1
	Z = a2
r:
	if Y == 0 {
		goto s
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ey {
		goto s
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez
	if ez != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+120))
	if a3 == 0 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eA {
		goto t
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eB
	if eB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+124))
	if a4 == 0 {
		ay = K
		az = Z
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		ay = K
		az = Z
		goto h
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		ay = K
		az = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ay = K
	az = Z
	goto h
C:
	bG = (2 - l2) & 3
	if bG == 0 {
		be = l2
		goto aA
	}
	bc = l2
	bd = b + 120 + l2<<2
	bH = bG
aB:
	eS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if eS == 0 {
		ax = bc
		goto d
	}
	bI = bc + 1
	bJ = bH + -1
	if bJ != 0 {
		bc = bI
		bd = bd + 4
		bH = bJ
		goto aB
	}
	be = bI
aA:
	if uint32(l2+1) < 3 {
		goto i
	}
	aa = be
	ab = b + 120 + be<<2
aC:
	eT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eT == 0 {
		ax = aa
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if eU != 0 {
		goto aD
	}
	ax = aa + 1
	goto d
ar:
	eQ = m.G1
	eR = Fn7905(m, l3, bB, b+104, b+120, l2, aA, eQ+13216)
	a = m.M
	if eR < 0 {
		goto f
	}
	goto C
z:
	if l2 != 2 {
		goto at
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bE + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	goto i
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bD + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	eL = m.G1
	eM = Fn7905(m, l3, bB, b+104, b+120, l2, aA, eL+13216)
	a = m.M
	if eM < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto C
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bC + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	goto A
aD:
	eV = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if eV == 0 {
		goto au
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if eW == 0 {
		goto av
	}
	bK = aa + 4
	if bK != 2 {
		aa = bK
		ab = ab + 16
		goto aC
	}
	goto i
aw:
	e0 = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	u = e0
	goto ax
j:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = b
	i = aR
	j = aT
	k = f
	l = aU
	goto a
e:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		h = b
		i = U
		j = W
		k = f
		l = X
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		h = b
		i = U
		j = W
		k = f
		l = X
		goto a
	}
	aR = U
	aS = V
	aT = W
	aU = X
	goto j
b:
	if H == 0 {
		h = b
		i = G
		j = I
		k = f
		l = J
		goto a
	}
	U = G
	V = H
	W = I
	X = J
	goto e
c:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	G = N
	H = Q
	I = O
	J = P
	goto b
E:
	eq = 0
	z = en
	N = eo
	O = eq
	P = ep
	Q = eq
	goto c
aI:
	av = 0
	Fn7828(m, au, av, av, av)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ek {
		h = b
		i = av
		j = av
		k = f
		l = ei
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = el
	aw = 0
	em = 239
	if el == aw {
		aR = aw
		aS = au
		aT = aw
		aU = em
		goto j
	}
	h = b
	i = aw
	j = aw
	k = f
	l = em
	goto a
ay:
	e1 = m.G31
	if u == e1 {
		goto F
	}
	e2 = m.G30
	if u == e2 {
		goto F
	}
	e3 = m.G5
	if u != e3 {
		goto aJ
	}
F:
	e4 = m.G31
	bP = base.B2i32(u == e4)
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if bP == 0 {
		goto aL
	}
	bS = 237
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[467])))
	ah = Fn7786(m, e6)
	a = m.M
	if ah == 0 {
		aQ = bS
		goto q
	}
	ai = 0
	Fn7828(m, ah, ai, ai, ai)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bT {
		h = b
		i = ai
		j = ai
		k = f
		l = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bU
	aj = 0
	bV = 237
	if bU == aj {
		aR = aj
		aS = ah
		aT = aj
		aU = bV
		goto j
	}
	h = b
	i = aj
	j = aj
	k = f
	l = bV
	goto a
aJ:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bN <= bO {
		bP = bO
		goto aK
	}
	en = u
	eo = bN
	ep = 236
	goto E
aL:
	e7 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[468])))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if bX == 0 {
		goto aM
	}
	e9 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, e, bW)
	a = m.M
	A = e9
aN:
	if A != 0 {
		goto aO
	}
	aQ = 238
	goto q
aM:
	fa = m.Env.PyObject_GetAttr(m, e, bW)
	a = m.M
	A = fa
	goto aN
aO:
	fb = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[469])))
	fc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bZ == 0 {
		goto aP
	}
	fd = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, A, bY)
	a = m.M
	v = fd
aQ:
	if v != 0 {
		goto aR
	}
	en = A
	eo = 0
	ep = 238
	goto E
aP:
	fe = m.Env.PyObject_GetAttr(m, A, bY)
	a = m.M
	v = fe
	goto aQ
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto H
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	ff = m.G31
	if v == ff {
		goto I
	}
	fg = m.G30
	if v == fg {
		goto I
	}
	fh = m.G5
	if v != fh {
		goto aS
	}
I:
	fi = m.G31
	b5 = base.B2i32(v == fi)
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if b5 == 0 {
		goto aU
	}
	b8 = 0
	c = b8
	d = b8
aV:
	fj = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[468])))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if ca == 0 {
		goto aW
	}
	fl = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, e, b9)
	a = m.M
	B = fl
aX:
	if B != 0 {
		goto aY
	}
	h = b
	i = d
	j = c
	k = f
	l = 241
	goto a
aU:
	ei = 239
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[470])))
	au = Fn7786(m, gU)
	a = m.M
	if au != 0 {
		goto aI
	}
	aQ = ei
	goto q
k:
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eg {
		G = ad
		H = ae
		I = af
		J = ag
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eh
	if eh != 0 {
		G = ad
		H = ae
		I = af
		J = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = ad
	H = ae
	I = af
	J = ag
	goto b
u:
	ee = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	if aL == 0 {
		G = aM
		H = aN
		I = aO
		J = aP
		goto b
	}
	ac = aL
	ad = aM
	ae = aN
	af = aO
	ag = aP
	goto k
L:
	if bv == 0 {
		G = bw
		H = bx
		I = by
		J = bz
		goto b
	}
	at = bv
	aL = 0
	aM = bw
	aN = bx
	aO = by
	aP = bz
	goto u
aS:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if b2 <= b3 {
		b5 = b3
		goto aT
	}
	b4 = 0
	bv = v
	bw = b2
	bx = b4
	by = b4
	bz = 238
	goto L
M:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	eb = 242
	gP = Fn7916(m)
	a = m.M
	if gP != 0 {
		G = d
		H = L
		I = c
		J = eb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	ec = m.G1
	if L != 0 {
		goto aZ
	}
	ed = 30796
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec + ed
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, ec+60307, b+32)
	a = m.M
	G = d
	H = L
	I = c
	J = eb
	goto b
l:
	h = b
	i = o
	j = n
	k = f
	l = aK
	goto a
a1:
	gJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[471])))
	gK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	if dW == 0 {
		goto a2
	}
	gL = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, n, dV, R)
	a = m.M
	dX = gL
a3:
	if 0 <= dX {
		goto a4
	}
	aK = 244
	goto l
aW:
	fm = m.Env.PyObject_GetAttr(m, e, b9)
	a = m.M
	B = fm
	goto aX
aY:
	fn = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[472])))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cc == 0 {
		goto a5
	}
	fp = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, B, cb)
	a = m.M
	w = fp
a6:
	if w != 0 {
		goto a7
	}
	cd = 0
	at = B
	aL = cd
	aM = d
	aN = cd
	aO = c
	aP = 241
	goto u
a5:
	fq = m.Env.PyObject_GetAttr(m, B, cb)
	a = m.M
	w = fq
	goto a6
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	fr = m.G31
	if w == fr {
		goto P
	}
	fs = m.G30
	if w == fs {
		goto P
	}
	ft = m.G5
	if w != ft {
		goto a8
	}
P:
	fu = m.G31
	ci = base.B2i32(w == fu)
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	fv = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[468])))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if ci == 0 {
		goto ba
	}
	if aD == 0 {
		goto bb
	}
	fx = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	C = fx
bc:
	if C != 0 {
		goto bd
	}
	h = b
	i = d
	j = c
	k = f
	l = 242
	goto a
a8:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cg <= ch {
		ci = ch
		goto a9
	}
	z = w
	N = d
	O = c
	P = 241
	Q = cg
	goto c
R:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto S
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if dS != 0 {
		c = n
		d = o
		goto aV
	}
	goto a1
ba:
	if aD == 0 {
		goto be
	}
	f4 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	D = f4
bf:
	if D != 0 {
		goto bg
	}
	h = b
	i = d
	j = c
	k = f
	l = 248
	goto a
bb:
	fy = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	C = fy
	goto bc
bd:
	fz = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[472])))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if cm == 0 {
		goto bh
	}
	fB = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, C, cl)
	a = m.M
	s = fB
bi:
	if s != 0 {
		goto bj
	}
	ac = C
	ad = d
	ae = 0
	af = c
	ag = 242
	goto k
bh:
	fC = m.Env.PyObject_GetAttr(m, C, cl)
	a = m.M
	s = fC
	goto bi
bj:
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cp + 1
bk:
	fD = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	fE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[473])))
	if S == 0 {
		bf = s
		goto bl
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cq + 1
bm:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[474])))
	g = m.Env.PyObject_VectorcallMethod(m, fG, b+104, int32(-2147483647), S)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if g != 0 {
		goto bn
	}
	bf = 0
bl:
	bv = bf
	bw = d
	bx = bf
	by = c
	bz = 242
	goto L
bn:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fH = m.G21
	if cx == fH {
		goto bo
	}
	fI = m.G20
	if cx != fI {
		goto bp
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		ak = cy
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		cB = cz
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cA + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fJ
bq:
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cC <= 1073741823 {
		cJ = cC
		bj = bg
		cK = aE
		goto Y
	}
	al = bg
	am = aE
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		n = al
		o = am
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cR = g
		cS = al
		cT = am
		goto aa
	}
	n = al
	o = am
m:
	if d == 0 {
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto v
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	fU = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[475])))
	fV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cZ == 0 {
		goto br
	}
	fW = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, n, cY)
	a = m.M
	x = fW
bs:
	c0 = 243
	if x == 0 {
		aK = c0
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c1 + 1
bt:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	y = m.Env.PyObject_VectorcallMethod(m, fZ, b+104, int32(-2147483647), c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto x
	}
	bl = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		c5 = bl
		goto bu
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4
bu:
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if y == 0 {
		aK = c0
		goto l
	}
	f0 = m.G31
	if y == f0 {
		goto ab
	}
	f1 = m.G30
	if y == f1 {
		goto ab
	}
	f2 = m.G5
	if y != f2 {
		goto bv
	}
ab:
	f3 = m.G31
	dS = base.B2i32(y == f3)
	goto R
aa:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	n = cS
	o = cT
	goto m
bw:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	fR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	L = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if L != 0 {
		goto bx
	}
	d8 = 0
	goto M
ad:
	z = g
	N = d
	O = c
	P = 242
	Q = 0
	goto c
bp:
	t = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if t != 0 {
		goto bw
	}
	goto ad
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cJ + 1
	al = bj
	am = cK
	goto Z
by:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH + 1
bz:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cI {
		al = bi
		am = aF
		goto Z
	}
	cJ = cI
	bj = bi
	cK = aF
	goto Y
X:
	if ak < 3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fK = m.G1
	fL = m.G25
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, fK+124907, b)
	a = m.M
	goto ad
bo:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto by
	}
	ak = cD
	goto X
bA:
	bh = 0
	cE = 242
	if ak < bh {
		z = g
		N = d
		O = c
		P = cE
		Q = bh
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	cF = m.G1
	if ak != 0 {
		goto bB
	}
	cG = 30796
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	fO = m.G25
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, cF+60307, b+16)
	a = m.M
	z = g
	N = d
	O = c
	P = cE
	Q = bh
	goto c
bB:
	cG = 125401
	goto bC
bx:
	an = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if an == 0 {
		d8 = 1
		goto M
	}
	fS = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	fT = Fn7915(m, fS)
	a = m.M
	if !(0 <= fT) {
		at = t
		aL = an
		aM = d
		aN = L
		aO = c
		aP = 242
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cP {
		n = an
		o = L
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	if cQ != 0 {
		n = an
		o = L
		goto m
	}
	cR = t
	cS = an
	cT = L
	goto aa
br:
	fX = m.Env.PyObject_GetAttr(m, n, cY)
	a = m.M
	x = fX
	goto bs
bv:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if c7 <= c8 {
		dS = c8
		goto R
	}
	z = y
	N = o
	O = n
	P = 243
	Q = c7
	goto c
be:
	f5 = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	D = f5
	goto bf
bg:
	f6 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[477])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	da = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if da == 0 {
		goto bD
	}
	f8 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, D, c9)
	a = m.M
	T = f8
bE:
	if T != 0 {
		goto bF
	}
	z = D
	N = d
	O = c
	P = 248
	Q = 0
	goto c
bD:
	f9 = m.Env.PyObject_GetAttr(m, D, c9)
	a = m.M
	T = f9
	goto bE
bF:
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	dd = m.Env.PyObject_Size(m, T)
	a = m.M
	if dd == -1 {
		U = d
		V = T
		W = c
		X = 248
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto af
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	p = m.Env.PyLong_FromSsize_t(m, dd)
	a = m.M
	if p == 0 {
		h = b
		i = d
		j = c
		k = f
		l = 248
		goto a
	}
	ga = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[468])))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dh == 0 {
		goto bG
	}
	gc = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, e, dg)
	a = m.M
	E = gc
bH:
	if E != 0 {
		goto bI
	}
	U = d
	V = p
	W = c
	X = 248
	goto e
bG:
	gd = m.Env.PyObject_GetAttr(m, e, dg)
	a = m.M
	E = gd
	goto bH
bI:
	ge = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[478])))
	gf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dj == 0 {
		goto bJ
	}
	gg = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, E, di)
	a = m.M
	r = gg
bK:
	if r != 0 {
		goto bL
	}
	z = E
	N = d
	O = c
	P = 248
	Q = p
	goto c
bJ:
	gh = m.Env.PyObject_GetAttr(m, E, di)
	a = m.M
	r = gh
	goto bK
bL:
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	gi = m.G5
	if p == gi {
		goto ah
	}
	bm = 0
	if p == r {
		ar = bm
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gj = m.G36
	if dm != gj {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ao != bn {
		goto bN
	}
	ap = int32(uint32(ao) >> 3)
bO:
	if ap == 0 {
		ar = bm
		goto n
	}
	if ap == 1 {
		goto bP
	}
	ds = ap<<2 + 8
	bp = p + ds
	bq = ap
	br = r + ds
bQ:
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	gl = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = gk - gl
	if uint32(bq) < 2 {
		aq = bs
		goto ai
	}
	dt = -4
	if bs == 0 {
		bp = bp + dt
		bq = bq + -1
		br = br + dt
		goto bQ
	}
	aq = bs
ai:
	if aq == 0 {
		ar = bm
		goto n
	}
	if ao&2 != 0 {
		goto bR
	}
	du = aq
bS:
	aG = du
y:
	ar = int32(uint32(aG) >> 31)
n:
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	if ar == 0 {
		goto bT
	}
	gt = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[468])))
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if dA == 0 {
		goto bU
	}
	gv = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, e, dz)
	a = m.M
	F = gv
bV:
	if F != 0 {
		goto bW
	}
	h = b
	i = d
	j = c
	k = f
	l = 249
	goto a
bP:
	gr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aq = gr - gs
	goto ai
al:
	if 0 <= bt {
		ar = bt
		goto n
	}
	ac = r
	ad = d
	ae = p
	af = c
	ag = 248
	goto k
ah:
	gp = m.Env.PyObject_RichCompare(m, p, r, int32(0))
	a = m.M
	gq = Fn7930(m, gp)
	a = m.M
	bt = gq
	goto al
bM:
	gm = m.G35
	if dm != gm {
		goto ah
	}
	gn = Fn7939(m, p, r)
	a = m.M
	bt = gn
	goto al
bN:
	dn = 3
	bo = ao & dn
	do = bn & dn
	if !(uint32(bo) <= uint32(do)) {
		aG = -1
		goto y
	}
	if !(uint32(do) <= uint32(bo)) {
		aG = 1
		goto y
	}
	dp = 3
	dq = int32(uint32(ao) >> (uint(dp) % 32))
	dr = (dq - int32(uint32(bn)>>(uint(dp)%32))) * (1 - bo)
	if dr != 0 {
		aG = dr
		goto y
	}
	ap = dq
	goto bO
bR:
	du = 0 - aq
	goto bS
bT:
	dO = 251
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[479])))
	as = Fn7786(m, gI)
	a = m.M
	if as == 0 {
		h = b
		i = d
		j = c
		k = f
		l = dO
		goto a
	}
	bu = 0
	Fn7828(m, as, bu, bu, bu)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dP {
		h = b
		i = d
		j = c
		k = f
		l = dO
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dQ
	dR = 251
	if dQ != 0 {
		h = b
		i = d
		j = c
		k = f
		l = dR
		goto a
	}
	aR = d
	aS = as
	aT = c
	aU = dR
	goto j
bU:
	gw = m.Env.PyObject_GetAttr(m, e, dz)
	a = m.M
	F = gw
	goto bV
bW:
	gx = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[477])))
	gy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dC == 0 {
		goto bX
	}
	gz = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, F, dB)
	a = m.M
	q = gz
bY:
	if q != 0 {
		goto bZ
	}
	ac = F
	ad = d
	ae = 0
	af = c
	ag = 249
	goto k
bX:
	gA = m.Env.PyObject_GetAttr(m, F, dB)
	a = m.M
	q = gA
	goto bY
bZ:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gC = m.G20
	if gB != gC {
		goto b0
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dF <= aH {
		goto an
	}
	if aH <= dF>>1 {
		goto an
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dG + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aH + 1
	gD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(gD+aH<<2))) = R
o:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		goto ao
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		aV = b
		aW = d
		aX = c
		aY = dL
		goto B
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	aV = b
	aW = d
	aX = c
	aY = dN
	goto B
b0:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	aI = m.Env.PyObject_VectorcallMethod(m, gG, b+104, int32(-2147483646), int32(0))
	a = m.M
	if aI != 0 {
		goto b2
	}
	U = d
	V = q
	W = c
	X = 249
	goto e
an:
	gE = m.Env.PyList_Append(m, q, R)
	a = m.M
	if 0 <= gE {
		goto o
	}
	U = d
	V = q
	W = c
	X = 249
	goto e
b2:
	dH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto o
a2:
	gM = m.Env.PyObject_SetAttr(m, n, dV, R)
	a = m.M
	dX = gM
	goto a3
a4:
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dY + 1
b3:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dZ
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	aJ = m.Env.PyObject_VectorcallMethod(m, gO, b+104, int32(-2147483647), dZ)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if aJ == 0 {
		aK = 245
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	d4 = m.G5
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < d5 {
		d7 = d4
		goto b4
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5 + 1
	d7 = d6
b4:
	aZ = b
	a0 = o
	a1 = n
	a2 = d7
	goto az
aZ:
	ed = 125401
	goto a0
}
func Fn11263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, e2, b, aX, aq, bW, aY, bX, aZ, bY, a0, bZ, a1, b0, a2, b1 int32
	var e3, e4, a3, b2, a4, b3, a5, b4, a6, b5, a7, b6, ar, e5, e6, e7 int32
	var e8, e9, b7, a8, b8, a9, fa, b9, ca, ba, Q, R, fb, fc, fd, fe int32
	var cb, z, bb, w, d, F, cc, cd, ff, fg, x, ce, cf, cg, ch, ci int32
	var fh, fi, fj, fk, as, cj, ck, cl, cm, cn, co, cp, e, bc, y, fl int32
	var bd, J, fm, cq, be, cr, bf, cs, fn, h, K, i, ct, cu, bg, fo int32
	var cv, U, fp, V, cw, cx, fq, fr, A, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, c, fs, ft, fu, fv, fw, cJ, cK, at, W, fx, f int32
	var fy, L, fz, s, fA, fB, fC, X, bh, bi, cL, cM, bj, bk, cN, bl int32
	var fD, bm, cO, fE, cP, bn, cQ, bo, bp, cR, cS, bq, cT, fF, k, au int32
	var fG, fH, fI, fJ, av, cU, N, cV, cW, cX, fK, cY, fL, fM, g, fN int32
	var O, fO, t, fP, fQ, fR, Y, br, bs, cZ, c0, bt, bu, c1, bv, fS int32
	var bw, c2, fT, c3, bx, c4, by, bz, c5, c6, bA, c7, fU, l, aw, fV int32
	var fW, c8, c9, da, S, ax, ay, fX, fY, az, db, dc, dd, de, aA, Z int32
	var aB, aC, aD, df, dg, fZ, f0, f1, dh, j, di, dj, f2, f3, aE, dk int32
	var dl, dm, dn, f4, do, f5, bB, dp, dq, bC, dr, ds, dt, bD, du, dv int32
	var dw, dx, aF, dy, dz, dA, dB, aa, f6, dC, f7, dD, f8, f9, aG, dE int32
	var dF, ga, gb, gc, gd, ge, gf, bE, ab, ac, ad, ae, af, bF, ag, ah int32
	var dG, aH, dH, dI, dJ, dK, ai, dL, dM, dN, dO, bG, dP, dQ, n, gg int32
	var gh, dR, gi, gj, gk, aI, bH, dS, dT, dU, dV, dW, aj, dX, bI, bJ int32
	var bK, gl, gm, bL, dY, gn, gp, bM, dZ, gq, gr, bN, P, d0, d1, d2 int32
	var d3, gs, gt, gu, d4, ak, d5, d6, d7, d8, T, gv, gw, d9, ea, bO int32
	var eb, ec, gx, gy, gz, gA, bP, al, bQ, ed, ee, gB, ef, eg, eh, bR int32
	var am, bS, ei, ej, ek, el, gC, em, en, gD, bT, an, bU, eo, ep, u int32
	var eq, er, es, et, eu, aJ, o, p, q, r, aK, ev, ew, G, H, v int32
	var I, aL, ex, ey, ez, eA, eB, B, C, D, eC, eD, eE, eF, E, aM int32
	var eG, eH, aN, eI, eJ, aO, eK, eL, aP, eM, eN, aQ, eO, eP, ao, aR int32
	var gE, gF, gG, aS, eQ, eR, aT, eS, eT, aU, eU, eV, aV, eW, eX, aW int32
	var eY, eZ, e0, ap int32
	var e1, gH, gI, gJ int64
	_, _, _, _ = e7, fw, fY, gG
	bV = 0
	e2 = m.G0
	b = e2 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e1
	aX = m.G1
	gH = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gJ
	if l3 == bV {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto l
	}
	if aq == 0 {
		goto V
	}
	bW = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 55663
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 30796
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ar+124823, b+16)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == 0 {
		goto s
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto s
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aU == 0 {
		goto t
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eU {
		goto t
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eV
	if eV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV == 0 {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto u
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aW == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eZ
	if eZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	e0 = m.G1
	Fn11032(m, e0+55617, 565, e0+933)
	a = m.M
	ap = 0
n:
	m.G0 = b + 176
	return ap
l:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 55663
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 30796
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aR+124823, b+48)
	a = m.M
	goto l
aB:
	ao = R + 2
	goto g
aC:
	ao = R + 3
	goto g
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aD:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	x = m.Env.PyObject_VectorcallMethod(m, fg, b+80, int32(-2147483647), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = 566
	if x != 0 {
		goto aE
	}
	ci = 0
	o = ci
	p = ci
	q = cg
	r = ch
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aK == 0 {
		G = o
		H = p
		v = q
		I = r
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		G = o
		H = p
		v = q
		I = r
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		G = o
		H = p
		v = q
		I = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	G = o
	H = p
	v = q
	I = r
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aL == 0 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto w
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ez {
		goto x
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eA
	if eA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	eB = m.G1
	Fn11032(m, eB+55617, I, eB+933)
	a = m.M
	B = 0
	C = G
	D = H
h:
	if C == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if D == 0 {
		E = B
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		E = B
		goto i
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		E = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = B
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		goto z
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eG {
		goto z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eH
	if eH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eI {
		goto A
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aQ == 0 {
		ap = E
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		ap = E
		goto n
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		ap = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ap = E
	goto n
ab:
	b7 = (1 - l2) & 3
	if b7 == 0 {
		ba = l2
		goto aF
	}
	a8 = b + 112 + l2<<2
	b8 = b7
	a9 = l2
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fa == 0 {
		ao = a9
		goto g
	}
	b9 = a9 + 1
	ca = b8 + -1
	if ca != 0 {
		a8 = a8 + 4
		b8 = ca
		a9 = b9
		goto aG
	}
	ba = b9
aF:
	if uint32(l2+-2) < 3 {
		goto o
	}
	Q = b + 112 + ba<<2
	R = ba
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fb == 0 {
		ao = R
		goto g
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fc != 0 {
		goto aI
	}
	ao = R + 1
	goto g
ay:
	e8 = m.G1
	e9 = Fn11199(m, l3, bW, b+80, b+112, l2, aq, e8+55663)
	a = m.M
	if e9 < 0 {
		goto l
	}
	goto ab
V:
	if l2 != 5 {
		goto aA
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b4 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b5 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b5 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b6 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	goto o
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b1 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	e3 = m.G1
	e4 = Fn11199(m, l3, bW, b+80, b+112, l2, aq, e3+55663)
	a = m.M
	if e4 < 0 {
		goto l
	}
	if 4 < uint32(l2) {
		goto o
	}
	goto ab
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	goto W
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	goto X
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	goto Y
az:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	goto Z
aI:
	fd = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fd == 0 {
		goto aB
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fe == 0 {
		goto aC
	}
	cb = R + 4
	if cb != 5 {
		Q = Q + 16
		R = cb
		goto aH
	}
	goto o
aE:
	fh = m.G31
	if x == fh {
		goto ac
	}
	fi = m.G30
	if x == fi {
		goto ac
	}
	fj = m.G5
	if x != fj {
		goto aT
	}
ac:
	fk = m.G31
	ck = base.B2i32(x == fk)
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	if ck == 0 {
		goto aV
	}
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		E = cn
		goto i
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	E = cp
	goto i
aT:
	as = 0
	cj = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if cj < as {
		o = as
		p = as
		q = as
		r = ch
		goto d
	}
	ck = cj
	goto aU
aV:
	e = Fn11264(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if e == 0 {
		bc = 0
		G = bc
		H = bc
		v = bc
		I = 569
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bd = fl
aW:
	J = *(*int32)(unsafe.Add(a, uint32(bd)))
	if J == 0 {
		goto aX
	}
	fm = m.G5
	if J != fm {
		goto aY
	}
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if cq != 0 {
		bd = cq
		goto aW
	}
	be = 0
	h = be
	K = be
	i = be
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ct + 1
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cu)+56))
	if bg == 0 {
		goto ae
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if fo == 0 {
		goto ae
	}
	cv = m.G5
	U = m.Env.PySlice_New(m, e, cv, cv)
	a = m.M
	if U == 0 {
		goto D
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	V = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, bb, U)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto af
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if V == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	A = m.Env.PyObject_VectorcallMethod(m, fr, b+80, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto ag
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto ah
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	if A == cC {
		goto a1
	}
	if h == 0 {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if K == 0 {
		goto F
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	c = Fn11265(m, e, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto a2
	}
	G = e
	H = A
	v = 0
	I = 580
	goto e
aY:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a3:
	bf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cs + 1
a4:
	fn = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	h = bf
	K = J
	i = fn
	goto aZ
a2:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto ai
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	if dO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	dP = 582
	dQ = m.Env.PyObject_Size(m, bb)
	a = m.M
	if dQ != -1 {
		goto a5
	}
	G = c
	H = A
	v = bG
	I = dP
	goto e
p:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	W = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if W == at {
		f = at
		goto a6
	}
	fx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = fx
a6:
	fy = m.G80
	L = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = m.G79
	if f == L {
		N = W
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(fz)))
	if f == s {
		N = W
		goto H
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+84))
	if -1 < fB {
		goto aj
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fC&64 == 0 {
		goto aj
	}
	if L == 0 {
		goto a7
	}
	X = 1
	if f == L {
		k = X
		goto a
	}
	if f == s {
		k = X
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bh != 0 {
		goto a8
	}
	bi = f
a9:
	if bi == 0 {
		goto ba
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cL != L {
		bi = cL
		goto a9
	}
	k = X
a:
	au = k
I:
	av = W
	cU = au
bb:
	if cU == 0 {
		goto bc
	}
	N = av
H:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = cV
	if N == cV {
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto J
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	fK = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cY {
		goto ak
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cY + 1
ak:
	dx = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = K
	if aF == 0 {
		goto K
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	aa = 0
	f6 = m.G5
	if i == aa {
		B = f6
		C = e
		D = aa
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	f7 = m.G5
	if 1073741823 < dC {
		B = f7
		C = e
		D = aa
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	f8 = m.G5
	if dD != 0 {
		B = f8
		C = e
		D = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f9 = m.G5
	B = f9
	C = e
	D = aa
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto p
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto p
ae:
	fs = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = m.G1
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ft+82676, b)
	a = m.M
	goto D
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto p
al:
	dG = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = K
	if aH == 0 {
		goto M
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dH {
		goto M
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dI
	if dI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	if h == 0 {
		goto N
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	ai = 0
	if i == ai {
		o = e
		p = ai
		q = ag
		r = ah
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		o = e
		p = ai
		q = ag
		r = ah
		goto d
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		o = e
		p = ai
		q = ag
		r = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = e
	p = ai
	q = ag
	r = ah
	goto d
j:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF
	*(*int32)(unsafe.Add(a, uint32(ae))) = bF
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	ag = ac
	ah = af
	goto al
bd:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	Fn11228(m, aG, b+148, b+144, b+140)
	a = m.M
	Fn11033(m, aG, b+160, b+156, b+152)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11034(m, aG, ga, gb, gc)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn11078(m, aG, gd, ge, gf)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	ab = b + 140
	ac = j
	ad = b + 144
	ae = b + 148
	af = 577
	goto j
bc:
	if av != 0 {
		goto be
	}
	g = 0
bf:
	fN = m.G75
	O = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = m.G76
	if g == O {
		goto O
	}
	t = *(*int32)(unsafe.Add(a, uint32(fO)))
	if g == t {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto an
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fR&64 == 0 {
		goto an
	}
	if O == 0 {
		goto bg
	}
	Y = 1
	if g == O {
		l = Y
		goto b
	}
	if g == t {
		l = Y
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if br != 0 {
		goto bh
	}
	bs = g
bi:
	if bs == 0 {
		goto bj
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if cZ != O {
		bs = cZ
		goto bi
	}
	l = Y
b:
	aw = l
P:
	c8 = aw
bk:
	if c8 == 0 {
		goto bl
	}
O:
	c9 = m.G1
	Fn11032(m, c9+55617, 571, c9+933)
	a = m.M
	Fn11033(m, y, b+172, b+164, b+168)
	a = m.M
	da = m.Env.PyThreadState_Get(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ay == 0 {
		goto ao
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if fX == S {
		goto ao
	}
	fY = m.Env.PyException_SetTraceback(m, ay, S)
	a = m.M
ao:
	az = *(*int32)(unsafe.Add(a, uint32(da)+88))
	*(*int32)(unsafe.Add(a, uint32(da)+88)) = ay
	if az == 0 {
		goto Q
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	if ax == 0 {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = de
	if de != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	aA = 575
	Z = 0
	aB = b + 168
	aC = b + 164
	aD = b + 172
	if S == Z {
		ab = aB
		ac = Z
		ad = aC
		ae = aD
		af = aA
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		ab = aB
		ac = Z
		ad = aC
		ae = aD
		af = aA
		goto j
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		ab = aB
		ac = Z
		ad = aC
		ae = aD
		af = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ab = aB
	ac = Z
	ad = aC
	ae = aD
	af = aA
	goto j
aj:
	fG = m.Env.PyErr_GivenExceptionMatches(m, f, L)
	a = m.M
	if fG == 0 {
		goto bm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y)+88))
	N = fH
	goto H
a7:
	cP = 1
	if f == s {
		k = cP
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bn == 0 {
		goto bn
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if 1 <= cQ {
		goto bo
	}
	au = 0
	goto I
ba:
	fD = m.G14
	if L == fD {
		k = X
		goto a
	}
	bm = f
bp:
	if bm == 0 {
		goto bq
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cO != s {
		bm = cO
		goto bp
	}
	k = X
	goto a
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if !(1 <= cM) {
		au = 0
		goto I
	}
	bj = bh + 16
	bk = cM + -1
br:
	cN = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = base.B2i32(cN == L) | base.B2i32(cN == s)
	if bl != 0 {
		k = bl
		goto a
	}
	if bk != 0 {
		bj = bj + 4
		bk = bk + -1
		goto br
	}
	k = bl
	goto a
bq:
	fE = m.G14
	au = base.B2i32(s == fE)
	goto I
bn:
	bq = f
bs:
	if bq == 0 {
		goto bt
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	if cT != s {
		bq = cT
		goto bs
	}
	k = cP
	goto a
bo:
	bo = bn + 16
	bp = cQ + -1
bu:
	cR = *(*int32)(unsafe.Add(a, uint32(bo)))
	cS = base.B2i32(cR == s)
	if cR == s {
		k = cS
		goto a
	}
	if bp != 0 {
		bo = bo + 4
		bp = bp + -1
		goto bu
	}
	k = cS
	goto a
bt:
	fF = m.G14
	k = base.B2i32(s == fF)
	goto a
bm:
	fI = m.Env.PyErr_GivenExceptionMatches(m, f, s)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+88))
	av = fJ
	cU = fI
	goto bb
be:
	fM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g = fM
	goto bf
bl:
	fZ = m.G70
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn11031(m, y, f0)
	a = m.M
	if f1 != 0 {
		goto bv
	}
	ag = 0
	ah = 571
	goto al
an:
	fV = m.Env.PyErr_GivenExceptionMatches(m, g, O)
	a = m.M
	if fV != 0 {
		goto O
	}
	fW = m.Env.PyErr_GivenExceptionMatches(m, g, t)
	a = m.M
	c8 = fW
	goto bk
bg:
	c3 = 1
	if g == t {
		l = c3
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bx == 0 {
		goto bw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= c4 {
		goto bx
	}
	aw = 0
	goto P
bj:
	fS = m.G14
	if O == fS {
		l = Y
		goto b
	}
	bw = g
by:
	if bw == 0 {
		goto bz
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if c2 != t {
		bw = c2
		goto by
	}
	l = Y
	goto b
bh:
	c0 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if !(1 <= c0) {
		aw = 0
		goto P
	}
	bt = br + 16
	bu = c0 + -1
bA:
	c1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = base.B2i32(c1 == O) | base.B2i32(c1 == t)
	if bv != 0 {
		l = bv
		goto b
	}
	if bu != 0 {
		bt = bt + 4
		bu = bu + -1
		goto bA
	}
	l = bv
	goto b
bz:
	fT = m.G14
	aw = base.B2i32(t == fT)
	goto P
bw:
	bA = g
bB:
	if bA == 0 {
		goto bC
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if c7 != t {
		bA = c7
		goto bB
	}
	l = c3
	goto b
bx:
	by = bx + 16
	bz = c4 + -1
bD:
	c5 = *(*int32)(unsafe.Add(a, uint32(by)))
	c6 = base.B2i32(c5 == t)
	if c5 == t {
		l = c6
		goto b
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bD
	}
	l = c6
	goto b
bC:
	fU = m.G14
	l = base.B2i32(t == fU)
	goto b
bv:
	dh = m.G1
	Fn11032(m, dh+55617, 571, dh+933)
	a = m.M
	Fn11033(m, y, b+168, b+164, b+172)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = di + 1
bE:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, f3, b+80, int32(-2147483646), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aE == 0 {
		goto bd
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aq:
	f4 = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < do {
		goto bG
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = do + 1
bG:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dp {
		goto ar
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dq
	if dq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	if dt < 1073741824 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto ak
bH:
	bD = dt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dv = bD
bJ:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dw
	if dw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto S
bI:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto S
	}
	dv = du
	goto bJ
a5:
	n = m.Env.PyLong_FromSsize_t(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	if n == 0 {
		G = c
		H = A
		v = bG
		I = dP
		goto e
	}
	gg = m.G5
	if n != gg {
		goto bK
	}
	gh = m.G5
	if c != gh {
		goto at
	}
	P = 1
f:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto au
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	if P == d2 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d3 + 1
bM:
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	d4 = 0
	ak = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483646), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ak != 0 {
		goto bN
	}
	o = c
	p = A
	q = d4
	r = 583
	goto d
T:
	P = base.B2i32(bN == 0)
	goto f
bO:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = gq - gr
	goto T
aw:
	dZ = 0
	if dZ <= bM {
		P = bM
		goto f
	}
	o = c
	p = A
	q = dZ
	r = 582
	goto d
at:
	gn = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	gp = Fn11229(m, gn)
	a = m.M
	bM = gp
	goto aw
bK:
	if c == n {
		P = 1
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = m.G35
	if dR == gi {
		gj = Fn11223(m, c, n)
		a = m.M
		bM = gj
		goto aw
	}
	gk = m.G36
	if dR != gk {
		goto at
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aI != bH {
		goto bP
	}
	aj = int32(uint32(aI) >> 3)
bQ:
	if aj == 0 {
		P = 1
		goto f
	}
	if aj == 1 {
		goto bO
	}
	dX = aj<<2 + 8
	bI = aj
	bJ = n + dX
	bK = c + dX
bR:
	gl = *(*int32)(unsafe.Add(a, uint32(bK)))
	gm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = gl - gm
	if uint32(bI) < 2 {
		bN = bL
		goto T
	}
	dY = -4
	if bL == 0 {
		bI = bI + -1
		bJ = bJ + dY
		bK = bK + dY
		goto bR
	}
	bN = bL
	goto T
bP:
	dS = 3
	dT = aI & dS
	if dT != bH&dS {
		P = 0
		goto f
	}
	dU = 0
	dV = 3
	dW = int32(uint32(aI) >> (uint(dV) % 32))
	if base.B2i32(dW-int32(uint32(bH)>>(uint(dV)%32)) != dU)&base.B2i32(dT != 1) != 0 {
		P = dU
		goto f
	}
	aj = dW
	goto bQ
q:
	o = c
	p = A
	q = aJ
	r = 585
	goto d
k:
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < es {
		eu = er
		goto bS
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	eu = et
bS:
	B = eu
	C = c
	D = A
	goto h
bL:
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gv = m.G20
	if T != gv {
		goto bT
	}
	gw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gw == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 + 1
bU:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = c
	eb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eb {
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ec
	if ec != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto k
bN:
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto ax
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto k
c:
	eq = 0
	if u < eq {
		aJ = eq
		goto q
	}
	goto k
r:
	bT = 0
	an = m.Env.PyLong_FromSsize_t(m, bT)
	a = m.M
	if an == bT {
		aJ = bT
		goto q
	}
	bU = m.Env.PyObject_SetItem(m, z, an, c)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eo {
		u = bU
		goto c
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ep
	if ep != 0 {
		u = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	u = bU
	goto c
bT:
	gx = m.G9
	if T != gx {
		goto bV
	}
	gy = m.G9
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+56))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	bP = 0
	al = m.Env.PyLong_FromSsize_t(m, bP)
	a = m.M
	if al == bP {
		aJ = bP
		goto q
	}
	bQ = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, z, al, c)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		u = bQ
		goto c
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ee
	if ee != 0 {
		u = bQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	u = bQ
	goto c
bV:
	gB = *(*int32)(unsafe.Add(a, uint32(T)+84))
	ef = gB & 96
	if ef == 32 {
		goto U
	}
	eg = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if eg == 0 {
		goto U
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if eh == 0 {
		goto U
	}
	bR = 0
	am = m.Env.PyLong_FromSsize_t(m, bR)
	a = m.M
	if am == bR {
		aJ = bR
		goto q
	}
	bS = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, z, am, c)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ei {
		u = bS
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ej
	if ej != 0 {
		u = bS
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	u = bS
	goto c
U:
	ek = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if ek == 0 {
		goto bW
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	if el != 0 {
		gC = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, z, 0, c)
		a = m.M
		u = gC
		goto c
	}
bW:
	if ef != 32 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if em == 0 {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if en == 0 {
		goto r
	}
	gD = Fn11266(m, z, en, 0, c)
	a = m.M
	u = gD
	goto c
}
func Fn11524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ho = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[489])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 70821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 125401
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, au+124823, b+32)
	a = m.M
d:
	e7 = m.G1
	Fn11358(m, e7+70792, 710, e7+2301)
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
	bG = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[490])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[491])))
	bk = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[492])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[493])))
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
	Fn11358(m, eY+70792, eQ, eY+2301)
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
	fc = Fn11429(m, l3, l1+l2<<2, b+96, b+92, l2, aV, fb+70821)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as + 70821
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as + 125401
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, as+124823, b+64)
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
	bM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[490])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[494])))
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
	gX = m.Env.PyErr_Format(m, gW, gU+82676, b+16)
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
	e = Fn11503(m, Q, bO, bO)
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
	bU = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[495])))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[496])))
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
	fG = Fn11525(m, b+108)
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
	ca = Fn11526(m, f, c)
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
	cg = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[490])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[490])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[494])))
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
	fW = Fn11527(m, i, cy, 0, w)
	a = m.M
	C = fW
	goto b
bs:
	f0 = m.Env.PyObject_GetAttr(m, d, cG)
	a = m.M
	G = f0
	goto bt
bu:
	R = Fn11513(m, G, f, 1)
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
	cL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[494])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[494])))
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
		gb = Fn11528(m, z, c2, 0)
		a = m.M
		T = gb
		goto h
	}
aA:
	gc = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	gd = Fn11529(m, z, gc)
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
	Fn11470(m, g, dg, gv+124778, 1)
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
	gO = m.Env.PyErr_Format(m, gN, gL+125184, b)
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
	dX = Fn11374(m, bk)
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
func Fn12474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, a1, b, a2, D, E, K, a3, a4, j, x, a5, a6, a7, y, L int32
	var p, N, c, a8, O, a9, P, ba, bb, l, Q, R, bc, bd, S, be int32
	var T, bf, bg, h, U, bh, F, bi, q, V, W, bj, bk, bl, X, i int32
	var bm, Y, bn, Z, bo, bp, k, aa, ab, ac, ad, ae, af, ag, bq, br int32
	var d, bs, ah, bt, ai, bu, bv, e, aj, bw, ak, z, al, am, bx, an int32
	var ao, by, bz, ap, bA, aq, bB, ar, bC, bD, r, as, at, au, bE, av int32
	var A, aw, ax, bF, ay, az, bG, bH, aA, aB, aC, bI, aD, bJ, aE, bK int32
	var bL, aF, aG, s, G, aH, aI, aJ, aK, H, aL, t, u, v, aM, aN int32
	var f, g, aO, I, aP, aQ, aR, n, o, aS, aT, aU, aV, B, aW, aX int32
	var aY, aZ, C, bM, bN, bO, a0, w int32
	var bP int64
	_, _ = a7, bO
	J = 0
	a1 = m.G0
	b = a1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	a2 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == J {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 34875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 125401
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+124823, b)
	a = m.M
b:
	a0 = m.G1
	Fn12351(m, a0+34850, 133, a0+847)
	a = m.M
	w = 0
d:
	m.G0 = b + 64
	return w
B:
	if j == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
C:
	c = p
g:
	a8 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[498])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if P == 0 {
		goto D
	}
	ba = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	l = ba
E:
	if l != 0 {
		goto F
	}
	f = 0
	g = 135
a:
	aO = m.G1
	Fn12351(m, aO+34850, g, aO+847)
	a = m.M
	n = f
	o = 0
m:
	if n == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		w = o
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		w = o
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		w = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = o
	goto d
k:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	p = y
	goto f
l:
	a3 = m.G1
	a4 = Fn12446(m, l3, l1+l2<<2, b+56, b+52, l2, D, a3+34875)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a4 < 0 {
		goto B
	}
	if l2 != 0 {
		p = j
		goto f
	}
	if j != 0 {
		p = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 34875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 125401
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+124823, b+32)
	a = m.M
	goto b
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
o:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		n = I
		o = aP
		goto m
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	n = I
	o = aR
	goto m
i:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		f = t
		g = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		f = t
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
	g = v
	goto a
p:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if s == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	H = 0
	aL = 136
	if G == H {
		f = H
		g = aL
		goto a
	}
	t = H
	u = G
	v = aL
	goto i
r:
	s = aG
	G = 0
	goto p
s:
	aG = 0
	goto r
I:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G71
	if au != bE {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
K:
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	if A == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bI = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[498])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if aE == 0 {
		goto L
	}
	bK = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, d)
	a = m.M
	aF = bK
M:
	if 0 <= aF {
		I = d
		goto o
	}
	f = d
	g = 139
	goto a
D:
	bb = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	l = bb
	goto E
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto u
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bc = m.G5
	if l == bc {
		I = 0
		goto o
	}
	bd = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[498])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if T == 0 {
		goto N
	}
	bf = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = bf
O:
	if h != 0 {
		goto P
	}
	f = 0
	g = 136
	goto a
N:
	bg = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = bg
	goto O
P:
	U = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[499])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[500])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, F, bi)
	a = m.M
	if q == 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		i = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	i = q
v:
	bm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[501])))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if Z == 0 {
		goto R
	}
	bo = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, i, Y)
	a = m.M
	k = bo
S:
	if k == 0 {
		aG = i
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto w
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ac = m.Env.PyObject_IsInstance(m, h, k)
	a = m.M
	if ac != -1 {
		goto T
	}
	s = 0
	G = k
	goto p
Q:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto U
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, W, bk)
	a = m.M
	if bl == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	X = Fn12354(m, F)
	a = m.M
	if X == 0 {
		goto s
	}
	i = X
	goto v
R:
	bp = m.Env.PyObject_GetAttr(m, i, Y)
	a = m.M
	k = bp
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto x
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto y
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if ac == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G71
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	d = Fn12350(m, br, b+60, -2147483648)
	a = m.M
	if d != 0 {
		goto W
	}
	f = 0
	g = 137
	goto a
c:
	goto I
V:
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[498])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ar == 0 {
		goto X
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	r = bC
Y:
	if r != 0 {
		goto Z
	}
	f = 0
	g = 141
	goto a
W:
	bs = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[498])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ai == 0 {
		goto aa
	}
	bu = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	e = bu
ab:
	if e != 0 {
		goto ac
	}
	f = d
	g = 138
	goto a
aa:
	bv = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	e = bv
	goto ab
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G71
	if aj != bw {
		goto ad
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
ae:
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	if z == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
ad:
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[498])))
	ao = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	if ao == 0 {
		goto af
	}
	by = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, d, an, e)
	a = m.M
	ap = by
ag:
	if ap != -1 {
		goto c
	}
	t = d
	u = e
	v = 138
	goto i
af:
	bz = m.Env.PyObject_SetAttr(m, d, an, e)
	a = m.M
	ap = bz
	goto ag
X:
	bD = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	r = bD
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		c = r
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		c = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = r
	goto g
J:
	bF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[502])))
	az = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if az == 0 {
		goto ah
	}
	bG = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, e)
	a = m.M
	aA = bG
ai:
	if aA != -1 {
		goto e
	}
	t = d
	u = e
	v = 138
	goto i
ah:
	bH = m.Env.PyObject_SetAttr(m, d, ay, e)
	a = m.M
	aA = bH
	goto ai
L:
	bL = m.Env.PyObject_SetAttr(m, c, aD, d)
	a = m.M
	aF = bL
	goto M
}
func Fn13323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gd = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[504])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 93853
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 30796
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aj+124823, b+16)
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
	Fn13246(m, dI+93844, 145, dI+828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 93853
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 30796
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aE+124823, b+48)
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
	aS = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[505])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[506])))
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
	Fn13239(m, w)
	a = m.M
	Fn13239(m, v)
	a = m.M
	dl = m.G1
	Fn13246(m, dl+93844, x, dl+828)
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
	dZ = Fn13286(m, l3, bi, b+80, b+96, l2, ai, dY+93853)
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
	dU = Fn13286(m, l3, bi, b+80, b+96, l2, ai, dT+93853)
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
	bv = Fn13297(m, bt)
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
	ej = Fn13321(m, y, ak)
	a = m.M
	k = ej
	goto v
as:
	eh = Fn13320(m, y)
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
	am = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[506])))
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
	eu = Fn13321(m, y, am)
	a = m.M
	f = eu
	goto D
aP:
	es = Fn13320(m, y)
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
	Fn13294(m, f, bO, eI+124778)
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
	e3 = m.Env.PyErr_Format(m, e2, e0+125184, b)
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
	l = Fn13317(m, j, h)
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
	g = Fn13317(m, e, F)
	a = m.M
	if g != 0 {
		goto a8
	}
	b6 = 0
	b7 = F
	b8 = b3
	goto aX
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[507])))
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
	i = Fn13317(m, e, G)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[507])))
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
	n = Fn13317(m, j, H)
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[507])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[507])))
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
	o = Fn13317(m, e, I)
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
	ct = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[508])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[509])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[510])))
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
	cH = Fn13297(m, fR)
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
	cS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[511])))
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
	cO = Fn13297(m, fX)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[512])))
	cZ = Fn13324(m, d, f5, 3)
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
	cV = Fn13297(m, f3)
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[513])))
	c3 = Fn13324(m, d, f7, 4)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[514])))
	c7 = Fn13324(m, d, f9, 5)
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
func Fn13608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eT = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	gF = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[516])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 24020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 30796
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, ap+124823, b)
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
	Fn13461(m, eR+23995, 149, eR+2597)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 24020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 30796
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aL+124823, b+32)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[517])))
	aV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[518])))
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
	bG = Fn13609(m, x, y)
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
	Fn13461(m, ey+23995, T, ey+2597)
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
	e0 = Fn13583(m, l3, bq, b+64, b+56, l2, ao, eZ+24020, bw)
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
	eV = Fn13583(m, l3, bq, b+64, b+56, l2, ao, eU+24020, bt)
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
	Fn13461(m, eC+23995, d, eC+2597)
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
	bF = Fn13464(m, aV)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[519])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[517])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[520])))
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
	cl = Fn13451(m, Z, ci, cj)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[517])))
	if bG == 0 {
		goto a8
	}
	fc = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[521])))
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
	bU = Fn13451(m, W, bR, bS)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[522])))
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
	b4 = Fn13609(m, x, z)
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
	bM = Fn13464(m, aW)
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
	b2 = Fn13464(m, aZ)
	a = m.M
	if b2 == 0 {
		goto K
	}
	z = b2
	goto V
a4:
	cr = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[523])))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[524])))
	if cs < 1 {
		goto X
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fv != 28 {
		goto X
	}
	ct = m.G1
	cu = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[524]))) = cu
	A = *(*int32)(unsafe.Add(a, uint32(ct+1015044+cu<<2)+1624))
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
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[525])))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[526])))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[527])))
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[528])))
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[529])))
	ab = Fn13611(m, fz, fy+8257, fA, B, fB, fC, fD)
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	c = Fn13451(m, fF, b+68, -2147483647)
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
	cd = Fn13464(m, a0)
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
	H = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[531])))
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
	F = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[531])))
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
	cP = Fn13609(m, x, C)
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
	fG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[517])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[532])))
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
	Fn13461(m, cF+32985, cE, cF+2597)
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
	cK = Fn13464(m, a3)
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
	cS = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[517])))
	if cP == 0 {
		goto bz
	}
	fM = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[533])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[534])))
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
	c0 = Fn13609(m, x, D)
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
	cV = Fn13464(m, a4)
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
	cY = Fn13464(m, a5)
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
	fW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[517])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[533])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[535])))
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
	ah = Fn13451(m, f8, b+68, -2147483647)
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
	Fn13495(m, ah, da, da)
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
	c6 = Fn13464(m, a6)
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
		Fn13461(m, dT+23995, 165, dT+2597)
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
	gq = Fn13484(m, d1, gp)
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[536])))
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

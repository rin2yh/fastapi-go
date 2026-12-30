//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p59"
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
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3450(m, l0)
	a = m.M
	goto g
a:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gL == 0 {
		goto c
	}
	eE = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, eE+15581, c, eE+1025)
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
	gy = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[236])))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[243])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[236])))
	bc = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[244])))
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
	ec = Fn3427(m, ao, eb, ea)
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
	j = Fn3427(m, ak, dH, dI)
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
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[242])))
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
	dT = Fn3655(m, l0, al, b+28)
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
	gj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[236])))
	a5 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[241])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[236])))
	aY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[245])))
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
	P = Fn3627(m, gf, aZ, aZ)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[236])))
	aX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[243])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[238])))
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
	m.Env.PyErr_SetString(m, eL, eJ+78268)
	a = m.M
	c = bv
	goto a
a1:
	bw = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[236])))
	aI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[237])))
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
	bz = Fn3440(m, aI)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e1
	az = 507
	e2 = m.G25
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	W = Fn3427(m, e3, b+4, -2147483647)
	a = m.M
	if W == bK {
		c = az
		goto a
	}
	aJ = 0
	Fn3472(m, W, aJ, aJ, aJ)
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
	bP = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[236])))
	if bO == 0 {
		goto a8
	}
	e9 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[247])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[236])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[248])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[249])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[237])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[239])))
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
	bS = Fn3440(m, aK)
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
	bV = Fn3440(m, aL)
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
	aM = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[250])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b2 {
		b3 = aM
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2 + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[250])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[240])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		b7 = aO
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[240])))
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
	cf = Fn3440(m, aQ)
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
	fH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[236])))
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[248])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[251])))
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
	co = Fn3440(m, aS)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[236])))
	aT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[248])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[252])))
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
	z = Fn3676(m, p, y)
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
	cw = Fn3440(m, aT)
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
	B = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[253])))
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
	cZ = Fn3655(m, l0, ad, b+28)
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
	c7 = Fn3440(m, aX)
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
	dc = Fn3440(m, aY)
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
	ag = Fn3627(m, P, a0, a0)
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
	dm = Fn3427(m, ah, dl, dk)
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
	C = Fn3627(m, gi, a4, a4)
	a = m.M
	if C == a4 {
		c = aC
		goto a
	}
	aD = Fn3627(m, C, -1, 1)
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
	dB = Fn3440(m, a5)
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
	d1 = Fn3440(m, bb)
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
	d5 = Fn3440(m, bc)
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
func Fn6543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, dU, dV, dW, dX, aR, aS int64
	var dY, b, as, dZ, W, aT, at, aU, au, aV, av, aW, aw, aX, d0, d1 int32
	var ax, aY, ay, aZ, az, a0, aA, a1, X, d2, d3, d4, d5, d6, a2, a3 int32
	var aB, a4, aC, d7, a5, a6, aD, z, A, d8, d9, ea, eb, a7, a8, ec int32
	var ed, ee, c, a9, ef, ba, eg, eh, bb, ei, bc, ej, ek, r, el, em int32
	var bd, be, u, en, bf, bg, eo, bh, e, ep, bi, bj, v, bk, bl, bm int32
	var Y, eq, w, bn, er, Z, aE, bo, bp, bq, br, L, B, bs, bt, bu int32
	var N, bv, bw, bx, by, bz, bA, bB, bC, bD, aa, es, aF, x, et, bE int32
	var aG, bF, aH, bG, eu, y, g, h, ev, ew, ex, bH, ey, bI, ez, eA int32
	var i, bJ, eB, eC, eD, eE, eF, bK, eG, eH, bL, eI, aI, bM, eJ, eK int32
	var eL, eM, eN, bN, bO, bP, eO, eP, aJ, eQ, eR, eS, eT, bQ, eU, bR int32
	var eV, eW, t, eX, eY, eZ, bS, bT, bU, e0, e1, aK, e2, e3, bV, e4 int32
	var bW, e5, e6, f, e7, bX, e8, e9, bY, aL, fa, bZ, b0, fb, fc, fd int32
	var fe, ff, fg, fh, fi, b1, b2, fj, j, b3, b4, b5, fk, b6, fl, b7 int32
	var fm, fn, b8, fo, b9, ca, fp, cb, fq, cc, fr, fs, p, ft, fu, fv int32
	var fw, fx, cd, fy, ce, cf, cg, fz, fA, ch, fB, ci, fC, fD, O, fE int32
	var fF, cj, fG, ck, fH, cl, fI, cm, fJ, cn, fK, fL, fM, fN, co, fO int32
	var cp, fP, cq, fQ, fR, cr, P, cs, ct, cu, cv, cw, cx, fS, cy, fT int32
	var cz, fU, fV, fW, cA, fX, fY, fZ, f0, C, cB, cC, cD, cE, aM, Q int32
	var R, cF, f1, cG, f2, f3, k, l, ab, cH, cI, s, aN, ac, cJ, cK int32
	var cL, D, E, F, G, f4, cM, f5, f6, f7, cN, f8, f9, ga, gb, q int32
	var cO, cP, cQ, cR, gc, gd, ge, gf, gg, aO, cS, cT, gh, aP, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, ad, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, d, gi, gj, gk, gl, dc, dd, de, gm, H, gn, gp, df, S, dg int32
	var dh, di, dj, dk, dl, dm, dn, ae, do, dp, dq, dr, af, ds, dt, n int32
	var o, ag, du, dv, I, J, ah, dw, dx, ai, dy, dz, dA, T, K, dB int32
	var dC, aj, dD, dE, ak, dF, dG, al, dH, dI, am, dJ, dK, U, an, gq int32
	var gr, gs, ao, dL, dM, ap, dN, dO, aq, dP, dQ, ar, dR, dS, dT, V int32
	var gt float64
	_, _ = d4, gs
	aQ = 0
	dY = m.G0
	b = dY - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	as = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dZ
	dU = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	if l3 == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto L
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 30434
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, X+123345, b)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dR {
		goto m
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS
	if dS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	dT = m.G1
	Fn6319(m, dT+98281, 586, dT+2770)
	a = m.M
	V = 0
i:
	m.G0 = b + 128
	return V
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto h
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 30434
	gq = m.G10
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, an+123345, b+32)
	a = m.M
	goto g
ax:
	U = A + 2
	goto d
ay:
	U = A + 3
	goto d
j:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	ef = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ba {
		goto az
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = ba + 1
az:
	eh = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[257])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bc == 0 {
		goto aA
	}
	ej = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	r = ej
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	el = m.G5
	if r != 0 {
		goto aC
	}
	I = el
	J = 593
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dy {
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz
	if dz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	dA = m.G1
	Fn6319(m, dA+98281, J, dA+2770)
	a = m.M
	T = I
	K = 0
P:
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		V = K
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		V = K
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		V = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = K
	goto i
R:
	a2 = 0
	a3 = (a2 - l2) & 3
	if a3 == a2 {
		aD = l2
		goto aD
	}
	aB = b + 96 + l2<<2
	a4 = a3
	aC = l2
aE:
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if d7 == 0 {
		U = aC
		goto d
	}
	a5 = aC + 1
	a6 = a4 + -1
	if a6 != 0 {
		aB = aB + 4
		a4 = a6
		aC = a5
		goto aE
	}
	aD = a5
aD:
	if uint32(l2+-1) < 3 {
		goto j
	}
	z = b + 96 + aD<<2
	A = aD
aF:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d8 == 0 {
		U = A
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if d9 != 0 {
		goto aG
	}
	U = A + 1
	goto d
au:
	d5 = m.G1
	d6 = Fn6475(m, l3, aT, b+64, b+96, l2, W, d5+98671)
	a = m.M
	if d6 < 0 {
		goto g
	}
	goto R
L:
	if l2 != 4 {
		goto aw
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto j
M:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	d0 = m.G1
	d1 = Fn6475(m, l3, aT, b+64, b+96, l2, W, d0+98671)
	a = m.M
	if d1 < 0 {
		goto g
	}
	if 3 < uint32(l2) {
		goto j
	}
	goto R
N:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	goto M
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	goto N
av:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aU + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto O
aG:
	ea = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ea == 0 {
		goto ax
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if eb == 0 {
		goto ay
	}
	a7 = 4
	a8 = A + a7
	if a8 != a7 {
		z = z + 16
		A = a8
		goto aF
	}
	goto j
aA:
	ek = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	r = ek
	goto aB
aC:
	em = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[258])))
	u = m.Env.X_PyType_Lookup(m, bd, be)
	a = m.M
	if u == 0 {
		goto aP
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(en)+136))
	if bf != 0 {
		goto aQ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		e = u
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	e = u
S:
	ep = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[259])))
	v = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if v == 0 {
		goto aR
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+136))
	if bl != 0 {
		goto aS
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	w = v
	bn = bk
aU:
	er = m.G43
	if bn == er {
		goto aV
	}
	L = w
	B = 0
	bs = b + 68
	bt = -2147483648
aW:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	N = Fn6312(m, L, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	if B == bu {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if N == bz {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto U
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aF = es
aX:
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	if x == 0 {
		goto aY
	}
	et = m.G5
	if x != et {
		goto aZ
	}
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bE != 0 {
		aF = bE
		goto aX
	}
	aG = 0
	y = aG
	g = aG
	h = aG
a0:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[260])))
	if ew == 0 {
		goto u
	}
	ex = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[261])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bI == 0 {
		goto a1
	}
	ez = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	i = ez
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	bJ = 594
	eB = m.G5
	if i == 0 {
		k = bJ
		l = eB
		goto a
	}
	eC = m.G31
	if i == eC {
		goto W
	}
	eD = m.G30
	if i == eD {
		goto W
	}
	eE = m.G5
	if i != eE {
		goto a3
	}
W:
	eF = m.G31
	bN = base.B2i32(i == eF)
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bN != 0 {
		goto a5
	}
	eO = m.G23
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aJ = 0
	Fn6354(m, eP, aJ, aJ, aJ)
	a = m.M
	eQ = m.G5
	k = bJ
	l = eQ
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == 0 {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	s = l
	aN = k
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	cL = m.G1
	Fn6319(m, cL+98281, aN, cL+2770)
	a = m.M
	Fn6478(m, aa, b+120, b+124, b+116)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if G == 0 {
		goto x
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f4)+64))
	if cM != 0 {
		goto a6
	}
	f5 = m.Env.PyObject_Call(m, e, G, int32(0))
	a = m.M
	q = f5
Z:
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	if q == 0 {
		goto x
	}
	gc = m.G31
	if q == gc {
		goto ac
	}
	gd = m.G30
	if q == gd {
		goto ac
	}
	ge = m.G5
	if q != ge {
		goto a7
	}
ac:
	gf = m.G31
	aO = base.B2i32(q == gf)
a8:
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	if aO < 0 {
		goto x
	}
	if aO != 0 {
		goto a9
	}
	gh = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6349(m, gh, D, E, F)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
x:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = y
	if ae == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	if h == 0 {
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	af = 593
	if g == 0 {
		n = s
		o = af
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		n = s
		o = af
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		n = s
		o = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = s
	o = af
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ag == 0 {
		I = n
		J = o
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < du {
		I = n
		J = o
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv
	if dv != 0 {
		I = n
		J = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	I = n
	J = o
	goto e
c:
	gi = m.G31
	if d == gi {
		goto ae
	}
	gj = m.G30
	if d == gj {
		goto ae
	}
	gk = m.G5
	if d != gk {
		goto ba
	}
ae:
	gl = m.G31
	dd = base.B2i32(d == gl)
bb:
	if dd == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		H = d
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
	gm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	H = gm
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[258])))
	df = 0
	S = m.Env.PyObject_VectorcallMethod(m, gp, b+64, int32(-2147483644), df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	if H == df {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto A
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if S != 0 {
		goto bd
	}
	I = d
	J = 603
	goto e
ag:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	d = da
	goto c
B:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	f1 = m.G5
	if 1073741823 < cF {
		k = R
		l = f1
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	f2 = m.G5
	if cG != 0 {
		k = R
		l = f2
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f3 = m.G5
	k = R
	l = f3
	goto a
be:
	k = 600
	l = O
	goto a
C:
	n = aM
	o = 593
	goto b
u:
	e3 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[262])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bW == 0 {
		goto bf
	}
	e5 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	f = e5
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	e7 = m.G5
	if f != 0 {
		goto bh
	}
	k = 596
	l = e7
	goto a
aP:
	eL = m.G4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetObject(m, eM, be)
	a = m.M
	eN = m.G5
	aM = eN
	goto C
aQ:
	eo = m.G5
	bh = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, u, r, bd)
	a = m.M
	if bh == 0 {
		aM = eo
		goto C
	}
	e = bh
	goto S
t:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	eI = m.G5
	aI = 593
	if 1073741823 < bL {
		n = eI
		o = aI
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	eJ = m.G5
	if bM != 0 {
		n = eJ
		o = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	eK = m.G5
	n = eK
	o = aI
	goto b
aR:
	eG = m.G4
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetObject(m, eH, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto t
aS:
	Y = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, v, r, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	if Y == 0 {
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	w = Y
	bn = eq
	goto aU
aV:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bo {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bo + 1
bi:
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto ah
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	L = Z
	B = aE
	bs = b + 64
	bt = 1
	goto aW
aZ:
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bF + 1
bk:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + 1
bl:
	eu = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	g = eu
	h = aH
	goto a0
a1:
	eA = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	i = eA
	goto a2
a3:
	bK = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bK {
		bN = bK
		goto a4
	}
	Q = i
	R = 594
	goto B
a5:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[260])))
	if eS == 0 {
		goto u
	}
	eT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[262])))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bR == 0 {
		goto bm
	}
	eV = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	t = eV
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	eX = m.G5
	if t != 0 {
		goto bo
	}
	k = 595
	l = eX
	goto a
bm:
	eW = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	t = eW
	goto bn
bo:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[263])))
	bS = Fn6544(m, t, eZ)
	a = m.M
	if !(0 <= bS) {
		Q = t
		R = 595
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto ai
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bS != 0 {
		goto u
	}
	e0 = m.G23
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aK = 0
	Fn6354(m, e1, aK, aK, aK)
	a = m.M
	e2 = m.G5
	k = 595
	l = e2
	goto a
bf:
	e6 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	f = e6
	goto bg
bh:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e8 = m.G36
	e9 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[264])))
	if bX != e8 {
		goto bp
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aL&1 == 0 {
		goto bq
	}
	fa = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	j = fa
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j != 0 {
		goto br
	}
	Q = f
	R = 596
	goto B
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bZ != 0 {
		goto bt
	}
	b2 = b1
bu:
	fj = m.Env.PyLong_FromLong(m, b2+-1)
	a = m.M
	j = fj
	goto f
bp:
	fg = m.G35
	if bX != fg {
		goto bv
	}
	gt = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fh = m.Env.PyFloat_FromDouble(m, base.F64_add(gt, float64(-1)))
	a = m.M
	j = fh
	goto f
bq:
	bZ = aL & 2
	b0 = int32(uint32(aL) >> 3)
	if b0 == 1 {
		goto bs
	}
	if b0 != 2 {
		goto bw
	}
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	aR = dW<<30 | dX
	if bZ != 0 {
		goto bx
	}
	aS = aR
by:
	fb = m.Env.PyLong_FromLongLong(m, aS+-1)
	a = m.M
	j = fb
	goto f
bw:
	fc = m.G36
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	ff = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, f, bY)
	a = m.M
	j = ff
	goto f
bx:
	aS = 0 - aR
	goto by
bv:
	fi = m.Env.PyNumber_InPlaceSubtract(m, f, bY)
	a = m.M
	j = fi
	goto f
bt:
	b2 = 0 - b1
	goto bu
br:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto aj
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	fk = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[262])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fl)+76))
	if b7 == b5 {
		goto bz
	}
	fm = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, j)
	a = m.M
	b8 = fm
bA:
	fo = m.G5
	if 0 <= b8 {
		goto bB
	}
	k = 596
	l = fo
	goto a
bz:
	fn = m.Env.PyObject_SetAttr(m, c, b6, j)
	a = m.M
	b8 = fn
	goto bA
bB:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto ak
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	fp = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[262])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cc == 0 {
		goto bC
	}
	fr = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	p = fr
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	ft = m.G5
	if p != 0 {
		goto bE
	}
	s = ft
	aN = 597
	goto Y
bC:
	fs = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	p = fs
	goto bD
bE:
	fu = m.G31
	if p == fu {
		goto al
	}
	fv = m.G30
	if p == fv {
		goto al
	}
	fw = m.G5
	if p != fw {
		goto bF
	}
al:
	fx = m.G31
	ce = base.B2i32(p == fx)
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto am
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fz = m.G5
	if ce != 0 {
		P = fz
		goto an
	}
	fA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[261])))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if ci == 0 {
		goto bH
	}
	fC = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	O = fC
bI:
	fE = m.G5
	if O != 0 {
		goto bJ
	}
	s = fE
	aN = 598
	goto Y
bF:
	cd = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	fy = m.G5
	if 0 <= cd {
		ce = cd
		goto bG
	}
	k = 597
	l = fy
	goto a
an:
	if h == 0 {
		goto D
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto D
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if y == 0 {
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	fS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[265])))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if cz != 0 {
		goto bK
	}
	fU = m.Env.PyObject_Call(m, e, cy, int32(0))
	a = m.M
	C = fU
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto ap
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if C == 0 {
		aM = P
		goto C
	}
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		d = P
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		d = P
		goto c
	}
	da = P
	db = C
	goto ag
bH:
	fD = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	O = fD
	goto bI
bJ:
	fF = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < cj {
		goto aq
	}
	fG = m.G5
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = ck
	if ck != 0 {
		goto aq
	}
	fH = m.G5
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
aq:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	fI = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[261])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fJ)+76))
	if cn == cl {
		goto bL
	}
	fK = m.G5
	fL = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, fK)
	a = m.M
	co = fL
bM:
	if 0 <= co {
		goto bN
	}
	k = 599
	l = O
	goto a
bL:
	fM = m.G5
	fN = m.Env.PyObject_SetAttr(m, c, cm, fM)
	a = m.M
	co = fN
	goto bM
bN:
	fO = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[266])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fP)+76))
	if cq == 0 {
		goto bO
	}
	fQ = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, 0)
	a = m.M
	cr = fQ
bP:
	if cr < 0 {
		goto be
	}
	P = O
	goto an
bO:
	fR = m.Env.PyObject_SetAttr(m, c, cp, int32(0))
	a = m.M
	cr = fR
	goto bP
bK:
	fV = m.G1
	fW = m.Env.Py_EnterRecursiveCall(m, fV+19374)
	a = m.M
	if fW != 0 {
		goto ar
	}
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, e, cy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cA != 0 {
		C = cA
		goto ao
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto ar
	}
	fY = m.G1
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+55649)
	a = m.M
ar:
	C = 0
	goto ao
a6:
	f6 = m.G1
	f7 = m.Env.Py_EnterRecursiveCall(m, f6+19374)
	a = m.M
	if f7 != 0 {
		goto as
	}
	cN = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, e, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cN != 0 {
		q = cN
		goto Z
	}
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 != 0 {
		goto as
	}
	f9 = m.G1
	ga = m.G12
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetString(m, gb, f9+55649)
	a = m.M
as:
	q = 0
	goto Z
a7:
	gg = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aO = gg
	goto a8
a9:
	if D == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	if E == cW {
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	if F == cZ {
		goto I
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c1
	if c1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = y
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	if ad == c3 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c4 {
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c5
	if c5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if g == 0 {
		d = s
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		d = s
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		d = s
		goto c
	}
	da = s
	db = g
	goto ag
ba:
	dc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dc {
		dd = dc
		goto bb
	}
	n = d
	o = 602
	goto b
af:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		T = d
		K = dk
		goto P
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	T = d
	K = dm
	goto P
bd:
	di = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto af
}
func Fn7110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[267])))
	if d9 == 0 {
		goto at
	}
	ea = m.G1
	eb = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[267]))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(ea+948980+eb<<2+2488)))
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
	Fn6845(m, l0)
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
	Fn7095(m, 1)
	a = m.M
	d5 = m.G1
	Fn6832(m, d5+71390, v, d5+1506)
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
	fz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[268])))
	bb = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[269])))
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
	N = Fn6824(m, ac, dI, dJ)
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
	dR = Fn7091(m, l0, N, b+28)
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
	fr = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[268])))
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[270])))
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
	K = Fn6824(m, aa, dk, dl)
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
	Fn7099(m, l1, aq, ap, ar)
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
	Fn6787(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	Fn6787(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	Fn6787(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	fh = m.G63
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = Fn7093(m, l1, fi)
	a = m.M
	if fj != 0 {
		goto aL
	}
	Fn7099(m, l1, f, e, g)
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
	aS = Fn6824(m, U, ci, cj)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[267])))
	if b3 == 0 {
		goto aQ
	}
	b4 = m.G1
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[267]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+948980+b5<<2+2488)))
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
	B = Fn6824(m, S, bM, bN)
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
	bT = Fn7091(m, l0, B, b+28)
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
	eR = Fn6869(m, R, bH)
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
	y = Fn7112(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = 170
	if y == 0 {
		d = z
		goto a
	}
	by = Fn7091(m, l0, y, b+28)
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
	eG = Fn6869(m, Q, bu)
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
	m.Env.PyErr_SetString(m, el, ej+34428)
	a = m.M
	d = bg
	goto a
a2:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	bi = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[268])))
	aD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[271])))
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
	aE = Fn6835(m, aD)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[272])))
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
	eA = m.Env.PyErr_Format(m, ez, ex+30297, b)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[273])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[268])))
	aW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[274])))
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
	E = Fn6824(m, W, b+8, -2147483647)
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
	cz = Fn7091(m, l0, E, b+28)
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
	cu = Fn6835(m, aW)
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
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
aL:
	aY = m.G1
	Fn6832(m, aY+71374, 159, aY+1506)
	a = m.M
	Fn7094(m, l1, b+24, b+20, b+16)
	a = m.M
	aZ = 161
	fk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[275])))
	l = Fn6822(m, fk)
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
	Y = Fn6824(m, X, cN, cO)
	a = m.M
	Fn6787(m, a2)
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
	cR = Fn7091(m, l0, Y, b+28)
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
	a8 = Fn6835(m, a7)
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
	dr = Fn7091(m, l0, K, b+28)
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
	bc = Fn6835(m, bb)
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
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[273])))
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
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aF, b, h, aG, aH, E, aI, aJ, aK, F, aL, u, aM, n, G int32
	var H, aN, aO, aP, I, g, aQ, aR, v, w, J, K, L, N, i, o int32
	var O, P, aS, e, Q, R, S, T, j, d, U, aT, aU, aV, V, aW int32
	var aX, aY, p, aZ, a0, a1, a2, k, q, a3, a4, x, y, W, X, Y int32
	var Z, l, r, aa, ab, ac, ad, ae, af, ag, ah, ai, a5, aj, z, a6 int32
	var ak, a7, a8, f, A, al, a9, ba, bb, bc, s, am, B, an, ao, ap int32
	var aq, ar, as, C, at, au, av, aw, bd, t, ax, ay, az, aA, aB, aC int32
	var c, be, aD, bf, aE int32
	D = 0
	aF = m.G0
	b = aF - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aE = D
	}
v:
	m.G0 = b + 16
	return aE
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = bf
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto k
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == 0 {
		goto b
	}
	aD = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, aD+67846, c, aD+1478)
	a = m.M
	goto b
c:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if d == 0 {
		c = j
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		c = j
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = j
	goto a
w:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
d:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		goto b
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = aw + 1
	goto b
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = m.G43
	if aQ == aR {
		goto x
	}
	i = 0
	o = g
	O = -2147483647
	P = b + 4
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	e = Fn7949(m, o, P, O)
	a = m.M
	if i == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	j = 378
	if e == 0 {
		c = j
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto c
	}
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[278])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[279])))
	aV = m.Env.PyDict_SetItem(m, d, aT, aU)
	a = m.M
	if aV < 0 {
		goto c
	}
	V = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[280])))
	aX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[281])))
	aY = m.Env.PyDict_SetItem(m, d, aW, aX)
	a = m.M
	if aY < 0 {
		goto c
	}
	p = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[283])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[284])))
	k = Fn7955(m, p+794352, 8, aZ, h, a0, a1, a2)
	a = m.M
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G43
	if a3 == a4 {
		goto z
	}
	l = 0
	r = e
	aa = b + 4
	ab = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	ac = Fn7949(m, r, aa, ab)
	a = m.M
	if l == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if ac == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[285])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto B
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, z, aj)
	a = m.M
	f = a7
C:
	A = 394
	if f == 0 {
		c = A
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	s = m.Env.PyObject_VectorcallMethod(m, bc, b, int32(-2147483645), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto j
	}
	B = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		ao = B
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto j
	}
	ao = an
E:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if s == 0 {
		c = A
		goto a
	}
	aq = Fn8133(m, l0, s, b+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aq == 1 {
		goto w
	}
	if aq != 0 {
		c = A
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
u:
	if l2 != 0 {
		goto d
	}
	c = 394
	goto a
t:
	aH = m.G5
	if l2 == aH {
		goto F
	}
	E = 373
	if l2 == 0 {
		c = E
		goto a
	}
	aI = m.G1
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+78268)
	a = m.M
	c = E
	goto a
F:
	F = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276])))
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, u, aM)
	a = m.M
	if n == 0 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		g = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	g = n
	goto f
G:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto q
	}
	aN = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, H, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	c = 378
	goto a
q:
	I = Fn7960(m, u)
	a = m.M
	if I != 0 {
		g = I
		goto f
	}
	c = 378
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
I:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
J:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto r
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	i = w
	o = v
	O = 2
	P = b
	goto y
z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
K:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
L:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	l = y
	r = x
	aa = b
	ab = 2
	goto A
B:
	a8 = m.Env.PyObject_GetAttr(m, z, aj)
	a = m.M
	f = a8
	goto C
}
func Fn9315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8975(m, l0)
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
	Fn9279(m)
	a = m.M
	Fn8947(m, d0+36506, t, d0+967)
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
	dN = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[287])))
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
	Fn8948(m, g, b+40, b+44, b+48)
	a = m.M
	fz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[287])))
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
	Fn8899(m, q)
	a = m.M
	cF = b + 24
	cG = b + 20
	cH = b + 16
	Fn9316(m, aq, cF, cG, cH)
	a = m.M
	Fn8948(m, aq, b+36, b+32, b+28)
	a = m.M
	fo = m.Env.PyThreadState_Get(m)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8992(m, fo, fp, fq, fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn8949(m, aq, fs, ft, fu)
	a = m.M
	Fn8899(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	Fn8899(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn8899(m, q)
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
	Fn8899(m, w)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn8899(m, eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8899(m, eY)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[288])))
	p = Fn8951(m, e0)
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
	m.Env.PyErr_SetString(m, d8, d6+78268)
	a = m.M
	d = l1
	e = bf
	goto a
ax:
	d9 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[287])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[289])))
	eg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eh = m.G17
	if eg != eh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	u = K
aD:
	bl = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	ek = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	C = Fn9300(m, b+56, 3, ek+51, bm<<25>>31+int32(uint32(bm)>>2)&7)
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
	bu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[292])))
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
	aS = Fn9299(m, K, ef)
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
	L = Fn8957(m, em, b+12, -2147483647, aT)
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
	Fn8996(m, L, aU, aU, aU)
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
	eu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[289])))
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ew = m.G17
	if ev == ew {
		i = ae
		goto aJ
	}
	bz = Fn9299(m, ae, eu)
	a = m.M
	if bz == 0 {
		d = l1
		e = N
		goto a
	}
	i = bz
aJ:
	bA = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	E = Fn9300(m, b+56, 3, ez+17, bB<<25>>31+int32(uint32(bB)>>2)&7)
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
	O = Fn8957(m, eB, b+12, -2147483647, ag)
	a = m.M
	Fn8899(m, ag)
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[294])))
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
	Fn8996(m, O, aV, aV, aV)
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
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[295])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[296])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[287])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[287])))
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
	b8 = Fn9287(m, l0, F, b+76)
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
	cj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[297])))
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
	e5 = Fn8997(m, S, I)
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
	Fn8992(m, l1, S, R, aj)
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
	Fn8947(m, cp+36479, 382, cp+967)
	a = m.M
	Fn8948(m, l1, b+68, b+52, b+72)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[298])))
	am = m.Env.PyObject_VectorcallMethod(m, e7, b+56, int32(-2147483647), a5)
	a = m.M
	Fn8899(m, al)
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
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[299])))
	ao = m.Env.PyObject_VectorcallMethod(m, e9, b+56, int32(-2147483647), a6)
	a = m.M
	Fn8899(m, an)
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[300])))
	T = m.Env.PyObject_VectorcallMethod(m, fb, b+56, int32(-2147483647), a7)
	a = m.M
	Fn8899(m, ap)
	a = m.M
	if T == a7 {
		goto d
	}
	cx = Fn9287(m, l0, T, b+76)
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
func Fn10979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, e4, b, c, e5, e6, bx, e7, e8, e9, fa, ah, fb, by, bz, fc int32
	var ai, fd, fe, aO, C, ff, bA, aP, bB, aQ, bC, fg, o, p, q, bD int32
	var aR, bE, fh, r, fi, fj, O, P, bF, bG, aS, bH, bI, D, aj, w int32
	var ak, bJ, aT, bK, bL, bM, bN, aU, bO, bP, E, bQ, bR, fk, fl, aV int32
	var bS, bT, X, fm, fn, fo, fp, bU, bV, bW, bX, aW, bY, bZ, b0, e int32
	var b1, fq, fr, fs, ft, fu, fv, fw, fx, fy, x, b2, fz, fA, aX, b3 int32
	var b4, b5, b6, aY, b7, b8, b9, fB, fC, fD, fE, fF, fG, y, fH, ca int32
	var fI, fJ, aZ, cb, cc, cd, ce, a0, cf, cg, ch, fK, a1, z, fL, ci int32
	var Y, cj, al, ck, fM, am, an, a2, fN, cl, a3, cm, cn, Z, aa, ab int32
	var ac, co, cp, cq, ao, cr, cs, ct, ap, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, aq, cD, cE, cF, cG, cH, cI, cJ, cK, Q, fO, fP, fQ, cL int32
	var ar, cM, cN, fR, fS, as, cO, cP, fT, cQ, fU, a4, fV, cR, cS, fW int32
	var fX, fY, fZ, a5, a6, i, F, f, g, at, cT, cU, cV, au, cW, cX int32
	var cY, av, cZ, c0, a7, c1, f0, d, f1, G, f2, j, f3, f4, f5, ad int32
	var a8, a9, c2, c3, ba, bb, c4, bc, f6, bd, c5, f7, c6, be, c7, bf int32
	var bg, c8, c9, bh, da, f8, h, aw, f9, ga, db, dc, dd, R, ax, ay int32
	var gb, gc, az, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, gd, H, A, ge, dt, gf, gg, gh, gi, gj, bi, du, bj, dv int32
	var gk, dw, bk, dx, gl, gm, bl, dy, S, dz, gn, dA, bm, gp, dB, gq int32
	var gr, k, dC, gs, gt, gu, gv, dD, dE, dF, dG, bn, T, dH, gw, gx int32
	var gy, gz, gA, gB, gC, bo, dI, dJ, dK, gD, gE, dL, gF, gG, gH, dM int32
	var gI, gJ, dN, gK, gL, gM, aA, dO, gN, dP, gO, gP, aB, dQ, dR, bp int32
	var dS, dT, dU, aC, dV, dW, dX, dY, dZ, aD, d0, d1, d2, aE, d3, d4 int32
	var d5, d6, d7, d8, d9, l, n, s, aF, ea, eb, ec, t, bq, gQ, ed int32
	var ee, br, ef, ae, eg, bs, eh, af, ei, ag, bt, ej, ek, el, em, aG int32
	var en, eo, ep, eq, er, es, U, aH, aI, gR, gS, aJ, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, I, J int32
	var K, L, N, bu, u, B, eL, aK, eM, eN, eO, eP, eQ, eR, V, W int32
	var aL, eS, eT, aM, eU, eV, aN, eW, eX, gT, eY, eZ, e0, e1, gU, bv int32
	var gV, e2, e3 int32
	var bw, gW int64
	_, _ = gc, gS
	v = 0
	e4 = m.G0
	b = e4 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e5 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		e2 = b
		e3 = v
	}
ay:
	m.G0 = e2 + 80
	return e3
R:
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	e2 = bv
	e3 = gV
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10810(m, l0)
	a = m.M
	bv = b
	goto R
b:
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		goto h
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = e1 + 1
	goto h
S:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	goto b
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aN == 0 {
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eW {
		goto n
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eX
	if eX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	gT = *(*int32)(unsafe.Add(a, uint32(V)+88))
	if gT == 0 {
		goto h
	}
	eY = m.G1
	Fn10982(m)
	a = m.M
	Fn10781(m, eY+114931, W, eY+933)
	a = m.M
	goto h
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == cV {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == cY {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == a7 {
		d = a7
		goto az
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	d = f0
az:
	f1 = m.G74
	G = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = m.G75
	if d == G {
		goto r
	}
	j = *(*int32)(unsafe.Add(a, uint32(f2)))
	if d == j {
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+84))
	if -1 < f4 {
		goto T
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if f5&64 == 0 {
		goto T
	}
	if G == 0 {
		goto aA
	}
	ad = 1
	if d == G {
		h = ad
		goto a
	}
	if d == j {
		h = ad
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a8 != 0 {
		goto aB
	}
	a9 = d
aC:
	if a9 == 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if c2 != G {
		a9 = c2
		goto aC
	}
	h = ad
a:
	aw = h
s:
	db = aw
aE:
	if db == 0 {
		goto aF
	}
r:
	dc = m.G1
	Fn10781(m, dc+114885, i, dc+933)
	a = m.M
	Fn10782(m, l1, b+68, b+64, b+72)
	a = m.M
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto U
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if gb == R {
		goto U
	}
	gc = m.Env.PyException_SetTraceback(m, ay, R)
	a = m.M
U:
	az = *(*int32)(unsafe.Add(a, uint32(dd)+88))
	*(*int32)(unsafe.Add(a, uint32(dd)+88)) = ay
	if az == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	di = 253
	dj = b + 72
	dk = b + 64
	dl = b + 68
	if R == 0 {
		I = l1
		J = dl
		K = dj
		L = di
		N = dk
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		I = l1
		J = dl
		K = dj
		L = di
		N = dk
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	do = b + 72
	dp = b + 64
	dq = b + 68
	dr = 253
	if dn == 0 {
		eF = l1
		eG = dq
		eH = do
		eI = R
		eJ = dr
		eK = dp
		goto V
	}
	I = l1
	J = dq
	K = do
	L = dr
	N = dp
f:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	u = I
	B = L
i:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = F
	if aK == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		V = u
		W = B
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		V = u
		W = B
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		V = u
		W = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	V = u
	W = B
	goto d
W:
	Q = 0
	Fn10759(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn10759(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	Fn10759(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	fO = m.G70
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn10780(m, l1, fP)
	a = m.M
	if fQ != 0 {
		goto aG
	}
	a6 = 242
X:
	Fn10783(m, l1, cF, cK, cG)
	a = m.M
	i = a6
	F = cH
	f = cI
	g = cJ
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		goto x
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cE
	if cE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bv = b
	goto R
Y:
	if Z == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == cq {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == ct {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	if cv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	if ab == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	if aa == 0 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	if ac == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		goto b
	}
	eZ = ac
	goto S
Z:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b0 == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aJ:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gW = *(*int64)(unsafe.Add(a, uint32(c)+36))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	fx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fx
	fy = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	if x == 0 {
		goto aK
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b2 + 1
aL:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[302])))
	aX = m.Env.PyObject_VectorcallMethod(m, fA, b, int32(-2147483644), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if aX != 0 {
		goto aM
	}
aK:
	i = 230
	F = o
	f = p
	g = q
	goto e
ax:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bw
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bw
	bY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	if l2 != 0 {
		Z = aW
		aa = bV
		ab = bW
		ac = bX
		goto Y
	}
	cF = aW
	cG = bY
	cH = bV
	cI = bW
	cJ = bX
	cK = bZ
	goto W
aw:
	e6 = m.G5
	if l2 == e6 {
		goto aN
	}
	bx = 219
	if l2 == 0 {
		V = l1
		W = bx
		goto d
	}
	e7 = m.G1
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetString(m, e9, e7+78268)
	a = m.M
	V = l1
	W = bx
	goto d
aN:
	fa = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(fa)))
	if ah < 1073741824 {
		goto aO
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fb
	ai = c + 24
ac:
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aO = fe
aP:
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	if C == 0 {
		goto aQ
	}
	ff = m.G5
	if C != ff {
		goto aR
	}
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bA != 0 {
		aO = bA
		goto aP
	}
	aP = 0
	o = aP
	p = aP
	q = aP
aS:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		r = aR
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
	fh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = fh
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	fi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fj = m.G43
	if fi == fj {
		goto aU
	}
	D = r
	aj = b + 4
	w = bD
	ak = -2147483648
D:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aT = Fn10786(m, D, aj, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if w == bJ {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bM {
		goto ad
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aT != 0 {
		goto aV
	}
	i = 227
	F = o
	f = p
	g = q
	goto e
aO:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(by))) = ah + 1
	bz = c + 24
	if ah == 1073741823 {
		ai = bz
		goto ac
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = ah + 2
	ai = bz
	goto ac
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bB + 1
aW:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bC + 1
aX:
	fg = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	o = C
	p = aQ
	q = fg
	goto aS
aU:
	O = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	aS = 1
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		D = P
		aj = b
		w = O
		ak = aS
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		D = P
		aj = b
		w = O
		ak = aS
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = P
	aj = b
	w = O
	ak = aS
	goto D
aV:
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aT
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ae
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP
	if bP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ + 1
a0:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aV = m.Env.PyObject_VectorcallMethod(m, fl, b, int32(-2147483647), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto af
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aV == 0 {
		i = 228
		F = o
		f = p
		g = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fm = m.G31
	if X == fm {
		goto ag
	}
	fn = m.G30
	if X == fn {
		goto ag
	}
	fo = m.G5
	if X != fo {
		goto a1
	}
ag:
	fp = m.G31
	b0 = base.B2i32(X == fp)
	goto Z
a1:
	bU = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= bU {
		b0 = bU
		goto Z
	}
	i = 229
	F = o
	f = p
	g = q
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a1 = fK
a2:
	z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if z == 0 {
		goto a3
	}
	fL = m.G5
	if z != fL {
		goto a4
	}
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if ci != 0 {
		a1 = ci
		goto a2
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	am = Y
	an = Y
	a2 = Y
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	fN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cl = Fn10981(m, l0, fN, b+76)
	a = m.M
	if cl == 1 {
		goto aH
	}
	if cl != 0 {
		cF = am
		cG = an
		cH = o
		cI = p
		cJ = q
		cK = a2
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Z = am
	aa = o
	ab = p
	ac = q
	goto Y
ai:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto g
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b9 + 1
a6:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	fF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fG = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH
	if y == 0 {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a8:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[305])))
	aZ = m.Env.PyObject_VectorcallMethod(m, fJ, b, int32(-2147483645), y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aj
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto ak
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aZ != 0 {
		goto a9
	}
a7:
	i = 237
	F = o
	f = p
	g = q
	goto e
aM:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = b8
	if b8 == 0 {
		ch = aY
		goto ai
	}
	goto g
a9:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	cf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cf {
		goto g
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cg
	if cg != 0 {
		goto g
	}
	ch = a0
	goto ai
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cj + 1
ba:
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ck + 1
bb:
	fM = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	am = al
	an = fM
	a2 = z
	goto a5
aG:
	cL = m.G1
	Fn10781(m, cL+114885, 242, cL+933)
	a = m.M
	Fn10782(m, l1, b+72, b+64, b+68)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
bc:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[306])))
	as = m.Env.PyObject_VectorcallMethod(m, fS, b, int32(-2147483647), cN)
	a = m.M
	Fn10759(m, ar)
	a = m.M
	if as == 0 {
		a6 = 244
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		goto al
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	fT = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cQ {
		goto bd
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cQ + 1
bd:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fV
	cR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cR {
		goto am
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cS
	if cS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
am:
	fW = m.Env.PyThreadState_Get(m)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10827(m, fW, fX, fY, fZ)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = 249
	goto X
V:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	I = eF
	J = eG
	K = eH
	L = eJ
	N = eK
	goto f
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gd = m.G70
	if ds == 0 {
		u = l1
		B = i
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	A = *(*int32)(unsafe.Add(a, uint32(gd)))
	if H == A {
		goto F
	}
	ge = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ge)+84))
	if dt&67108864 == 0 {
		goto be
	}
	gf = Fn10800(m, H, A)
	a = m.M
	bl = gf
an:
	if bl == 0 {
		u = l1
		B = i
		goto i
	}
F:
	dy = m.G1
	Fn10781(m, dy+114885, i, dy+933)
	a = m.M
	Fn10782(m, l1, b+72, b+64, b+68)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	gn = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[307])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dB == 0 {
		goto bg
	}
	gq = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bm, dA)
	a = m.M
	k = gq
bh:
	dC = 255
	if k != 0 {
		goto bi
	}
	l = 0
	n = dC
c:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	if l == aF {
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	ec = *(*int32)(unsafe.Add(a, uint32(s)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ec)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = bq
	if t == bq {
		goto bj
	}
	gQ = m.G5
	if t != gQ {
		goto bk
	}
bj:
	if t == 0 {
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	eh = 0
	af = eh
	ei = bq
	ag = eh
bl:
	Fn10782(m, s, b+52, b+56, b+60)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ej {
		goto ao
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ek
	if ek != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ao:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	em = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = ei
	if aG == el {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	if af == 0 {
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ep {
		goto J
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eq
	if eq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	if ag == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto ap
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if gR == U {
		goto ap
	}
	gS = m.Env.PyException_SetTraceback(m, aI, U)
	a = m.M
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = aI
	if aJ == 0 {
		goto L
	}
	et = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto M
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ex = b + 60
	ey = b + 56
	ez = b + 52
	if U == 0 {
		I = s
		J = ez
		K = ex
		L = n
		N = ey
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		I = s
		J = ez
		K = ex
		L = n
		N = ey
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	eC = b + 60
	eD = b + 56
	eE = b + 52
	if eB != 0 {
		I = s
		J = eE
		K = eC
		L = n
		N = eD
		goto f
	}
	eF = s
	eG = eE
	eH = eC
	eI = U
	eJ = n
	eK = eD
	goto V
T:
	f9 = m.Env.PyErr_GivenExceptionMatches(m, d, G)
	a = m.M
	if f9 != 0 {
		goto r
	}
	ga = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	db = ga
	goto aE
aA:
	c6 = 1
	if d == j {
		h = c6
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if be == 0 {
		goto bm
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= c7 {
		goto bn
	}
	aw = 0
	goto s
aD:
	f6 = m.G14
	if G == f6 {
		h = ad
		goto a
	}
	bd = d
bo:
	if bd == 0 {
		goto bp
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if c5 != j {
		bd = c5
		goto bo
	}
	h = ad
	goto a
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if !(1 <= c3) {
		aw = 0
		goto s
	}
	ba = a8 + 16
	bb = c3 + -1
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = base.B2i32(c4 == G) | base.B2i32(c4 == j)
	if bc != 0 {
		h = bc
		goto a
	}
	if bb != 0 {
		ba = ba + 4
		bb = bb + -1
		goto bq
	}
	h = bc
	goto a
bp:
	f7 = m.G14
	aw = base.B2i32(j == f7)
	goto s
bm:
	bh = d
br:
	if bh == 0 {
		goto bs
	}
	da = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if da != j {
		bh = da
		goto br
	}
	h = c6
	goto a
bn:
	bf = be + 16
	bg = c7 + -1
bt:
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c9 = base.B2i32(c8 == j)
	if c8 == j {
		h = c9
		goto a
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bt
	}
	h = c9
	goto a
bs:
	f8 = m.G14
	h = base.B2i32(j == f8)
	goto a
be:
	gg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+84))
	if -1 < gh {
		goto j
	}
	if -1 < dt {
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if gi&1073741824 == 0 {
		goto j
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if gj&64 == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bi == 0 {
		goto bu
	}
	du = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if du < 1 {
		u = l1
		B = i
		goto i
	}
	bj = bi + 16
	dv = du
bv:
	gk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if gk == A {
		goto F
	}
	dw = dv + -1
	if dw == 0 {
		u = l1
		B = i
		goto i
	}
	bj = bj + 4
	dv = dw
	goto bv
j:
	gm = m.Env.PyErr_GivenExceptionMatches(m, H, A)
	a = m.M
	bl = gm
	goto an
bu:
	bk = H
bw:
	if bk == 0 {
		goto bx
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if dx != A {
		bk = dx
		goto bw
	}
	goto F
bx:
	gl = m.G14
	bl = base.B2i32(A == gl)
	goto an
bg:
	gr = m.Env.PyObject_GetAttr(m, bm, dA)
	a = m.M
	k = gr
	goto bh
bi:
	gs = m.G31
	if k == gs {
		goto aq
	}
	gt = m.G30
	if k == gt {
		goto aq
	}
	gu = m.G5
	if k != gu {
		goto by
	}
aq:
	gv = m.G31
	dE = base.B2i32(k == gv)
bz:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if dE == 0 {
		goto k
	}
	bn = 257
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto bA
	}
	l = 0
	n = bn
	goto c
by:
	dD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dD < 0 {
		l = k
		n = dC
		goto c
	}
	dE = dD
	goto bz
k:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
as:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == dU {
		goto N
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto at
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dZ
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == dZ {
		goto O
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto O
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = F
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	if aE == d3 {
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d4 {
		goto P
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d5
	if d5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	if f == 0 {
		goto Q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto Q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if g == 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 == 0 {
		eZ = g
		goto S
	}
	goto b
bA:
	dH = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[308])))
	gx = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[309])))
	gy = m.Env.PyDict_SetItem(m, T, gw, gx)
	a = m.M
	if gy < 0 {
		l = T
		n = bn
		goto c
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[310])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gC = m.Env.PyDict_SetItem(m, T, gA, gB)
	a = m.M
	if gC < 0 {
		l = T
		n = bn
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	dI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = m.G5
	if dK == gD {
		goto bB
	}
	gE = m.G1
	dL = 0
	gF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[311])))
	gH = m.Env.PyObject_SetItem(m, gF, gG, dK)
	a = m.M
	if !(dL <= gH) {
		l = dL
		n = 262
		goto c
	}
bB:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gI = m.G5
	if dM == gI {
		goto bC
	}
	gJ = m.G1
	dN = 0
	gK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[312])))
	gM = m.Env.PyObject_SetItem(m, gK, gL, dM)
	a = m.M
	if !(dN <= gM) {
		l = dN
		n = 264
		goto c
	}
bC:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dO + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	dP = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[313])))
	aB = m.Env.PyObject_VectorcallMethod(m, gP, b, int32(-2147483646), dP)
	a = m.M
	Fn10759(m, aA)
	a = m.M
	if aB == 0 {
		l = dP
		n = 265
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto k
bk:
	br = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ef {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ef + 1
bE:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ae != 0 {
		goto bF
	}
	bs = 0
av:
	af = br
	ei = t
	ag = bs
	goto bl
bF:
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eg {
		bs = ae
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eg + 1
	bs = ae
	goto av
}
func Fn11011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gH = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[316])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 54985
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 30434
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ar+123345, b+16)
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
	Fn10781(m, e0+54939, 565, e0+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 54985
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 30434
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aR+123345, b+48)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[317])))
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
	Fn10781(m, eB+54939, I, eB+933)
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
	e9 = Fn10947(m, l3, bW, b+80, b+112, l2, aq, e8+54985)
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
	e4 = Fn10947(m, l3, bW, b+80, b+112, l2, aq, e3+54985)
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
	e = Fn11012(m, z)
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
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[318])))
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
	c = Fn11013(m, e, A)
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
	fw = m.Env.PyErr_Format(m, fv, ft+81690, b)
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
	Fn10976(m, aG, b+148, b+144, b+140)
	a = m.M
	Fn10782(m, aG, b+160, b+156, b+152)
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
	Fn10783(m, aG, ga, gb, gc)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10827(m, aG, gd, ge, gf)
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
	fN = m.G74
	O = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = m.G75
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
	Fn10781(m, c9+54939, 571, c9+933)
	a = m.M
	Fn10782(m, y, b+172, b+164, b+168)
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
	f1 = Fn10780(m, y, f0)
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
	Fn10781(m, dh+54939, 571, dh+933)
	a = m.M
	Fn10782(m, y, b+168, b+164, b+172)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[319])))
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
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[320])))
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
	gp = Fn10977(m, gn)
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
		gj = Fn10971(m, c, n)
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
	gD = Fn11014(m, z, en, 0, c)
	a = m.M
	u = gD
	goto c
}
func Fn12637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eA, b, bz, eB, as, bA, aW, bB, aX, bC, aY, eC, eD, aZ, bD, a0 int32
	var bE, at, eE, eF, eG, a1, eH, eI, bF, a2, a3, bG, eJ, bH, bI, a4 int32
	var U, V, eK, eL, eM, eN, bJ, e, l, n, eO, bK, eP, bL, eQ, eR int32
	var I, bM, bN, bO, bP, bQ, a5, eS, eT, bR, bS, bT, bU, bV, bW, c int32
	var A, eU, eV, eW, bX, bY, bZ, au, a6, eX, eY, eZ, b0, b1, e0, e1 int32
	var f, b2, b3, a7, b4, b5, e2, e3, av, b6, a8, b7, b8, b9, a9, ca int32
	var cb, e4, e5, cc, e6, cd, e7, e8, o, ce, cf, cg, ch, e9, fa, fb int32
	var fc, d, ci, cj, fd, ck, fe, cl, ff, fg, J, cm, fh, cn, co, cp int32
	var B, fi, ba, K, fj, cq, bb, cr, bc, cs, fk, L, p, u, ct, fl int32
	var bd, fm, ad, cu, cv, fn, fo, fp, be, N, fq, cw, fr, cx, fs, ft int32
	var q, aw, cy, cz, fu, fv, W, ae, cA, cB, bf, bg, cC, cD, C, ax int32
	var O, ay, cE, D, cF, cG, cH, cI, cJ, fw, cK, fx, cL, fy, fz, P int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, fA, bh, fB, af, cV, cW, fC int32
	var fD, fE, cX, r, fF, cY, fG, cZ, fH, fI, s, az, c0, fJ, fK, X int32
	var Y, c1, c2, bi, bj, c3, c4, Q, E, aA, aB, c5, ag, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, j, aC, dk, dl, k int32
	var dm, aD, dn, do, dp, aE, dq, dr, ds, Z, fL, F, G, fM, dt, fN int32
	var fO, fP, fQ, fR, bk, du, bl, dv, fS, dw, bm, dx, fT, fU, bn, dy int32
	var aF, dz, aG, dA, dB, bo, fV, v, fW, t, fX, dC, fY, fZ, f0, f1 int32
	var f2, dD, bp, dE, bq, br, dF, dG, bs, dH, f3, ah, dI, f4, bt, dJ int32
	var w, dK, dL, f5, f6, H, f7, dM, f8, dN, f9, ga, x, dO, dP, gb int32
	var gc, ai, aj, dQ, dR, bu, bv, dS, dT, R, ak, aH, aI, gd, ge, aJ int32
	var dU, dV, bw, aK, dW, dX, gf, gg, gh, gi, gj, gk, aa, aL, dY, dZ int32
	var d0, d1, gl, bx, gm, gn, d2, aM, d3, d4, d5, d6, d7, d8, y, d9 int32
	var ea, eb, aN, ec, ed, ee, ef, g, h, i, aO, eg, eh, ab, ac, al int32
	var aP, ei, ej, aQ, ek, el, em, by, am, an, ao, en, eo, S, T, z int32
	var ep, eq, aR, er, es, aS, et, eu, ap, aT, gp, gq, gr, aU, ev, ew int32
	var aV, ex, ey, ez, aq, ar int32
	var gs int64
	_, _ = eG, gr
	eA = m.G0
	b = eA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bz = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	gs = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gs
	if l3 == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto I
	}
	bA = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto J
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 61812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 30434
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, at+123345, b)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ex {
		goto p
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ey
	if ey != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	ez = m.G1
	Fn12445(m, ez+61709, 463, ez+903)
	a = m.M
	aq = 0
	ar = b
i:
	m.G0 = ar + 128
	return aq
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ev {
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
	if ew != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 61812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 30434
	gp = m.G10
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, aT+123345, b+32)
	a = m.M
	goto g
av:
	ap = U + 2
	goto e
aw:
	ap = U + 3
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	eO = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[323])))
	eP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bL == n {
		goto ax
	}
	eQ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	I = eQ
ay:
	if I != 0 {
		goto az
	}
	bM = 0
	g = bM
	h = bM
	i = 465
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		ab = g
		ac = h
		al = i
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		ab = g
		ac = h
		al = i
		goto k
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	if eh != 0 {
		ab = g
		ac = h
		al = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ab = g
	ac = h
	al = i
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	em = m.G1
	Fn12445(m, em+61709, al, em+903)
	a = m.M
	by = 0
	if ac == by {
		S = ab
		T = by
		z = b
		goto s
	}
	am = ab
	an = by
	ao = ac
K:
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < en {
		S = am
		T = an
		z = b
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo
	if eo != 0 {
		S = am
		T = an
		z = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	S = am
	T = an
	z = b
s:
	if S == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if aR == 0 {
		goto u
	}
	er = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < er {
		goto u
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = es
	if es != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if aS == 0 {
		aq = T
		ar = z
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < et {
		aq = T
		ar = z
		goto i
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eu
	if eu != 0 {
		aq = T
		ar = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aq = T
	ar = z
	goto i
L:
	bF = (2 - l2) & 3
	if bF == 0 {
		a4 = l2
		goto aA
	}
	a2 = l2
	a3 = b + 56 + l2<<2
	bG = bF
aB:
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eJ == 0 {
		ap = a2
		goto e
	}
	bH = a2 + 1
	bI = bG + -1
	if bI != 0 {
		a2 = bH
		a3 = a3 + 4
		bG = bI
		goto aB
	}
	a4 = bH
aA:
	if uint32(l2+1) < 3 {
		goto j
	}
	U = a4
	V = b + 56 + a4<<2
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(V)))
	if eK == 0 {
		ap = U
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if eL != 0 {
		goto aD
	}
	ap = U + 1
	goto e
as:
	a1 = 0
	eH = m.G1
	eI = Fn12564(m, l3, bA, b+64, a1, b+56, l2, as, eH+61812, a1)
	a = m.M
	if eI < a1 {
		goto g
	}
	goto L
I:
	if l2 != 2 {
		goto au
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bD + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bE + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	goto j
J:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = 0
	eC = m.G1
	eD = Fn12564(m, l3, bA, b+64, aY, b+56, l2, as, eC+61812, aY)
	a = m.M
	if eD < aY {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto L
at:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	goto J
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if eM == 0 {
		goto av
	}
	eN = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if eN == 0 {
		goto aw
	}
	bJ = U + 4
	if bJ != 2 {
		U = bJ
		V = V + 16
		goto aC
	}
	goto j
ax:
	eR = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	I = eR
	goto ay
az:
	bN = m.Env.PySequence_Contains(m, I, e)
	a = m.M
	if 0 <= bN {
		goto aI
	}
	aN = I
	ec = 0
	ed = 465
aJ:
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto M
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	g = 0
	h = ec
	i = ed
	goto a
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if bN != 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aL:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bR = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483647), a5)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bR != 0 {
		c = bR
		goto v
	}
	ab = a5
	ac = 0
	al = 466
	goto k
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	if A != 0 {
		goto aM
	}
	eU = m.G1
	eV = m.G6
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	m.Env.PyErr_SetString(m, eW, eU+54851)
	a = m.M
	g = 0
	h = c
	i = 470
	goto a
aK:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		c = bU
		goto v
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	c = bW
	goto v
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bX + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bY = b + 68
	bZ = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[325])))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[326])))
	if a6 != eX {
		goto aO
	}
	b0 = 24
aP:
	b1 = *(*int32)(unsafe.Add(a, uint32(au+b0)))
	if b1 == 0 {
		goto P
	}
	e0 = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, au, bY, -2147483646, 0)
	a = m.M
	f = e0
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	b4 = 470
	if f == a7 {
		g = a7
		h = c
		i = b4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	av = m.Env.PyObject_VectorcallMethod(m, e3, b+64, int32(-2147483646), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b6 < 1073741824 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
w:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	if av == a9 {
		g = a9
		h = c
		i = b4
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	e4 = m.G5
	if c != e4 {
		goto aT
	}
	y = 0
c:
	d9 = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ea {
		am = y
		an = d9
		ao = c
		goto K
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = ea + 1
	am = y
	an = eb
	ao = c
	goto K
P:
	e1 = m.Env.PyObject_VectorcallDict(m, au, bY, int32(-2147483646), int32(0))
	a = m.M
	f = e1
	goto aQ
aO:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+85)))
	if eY&8 == 0 {
		goto P
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	b0 = eZ
	goto aP
aS:
	a8 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b8 = a8
aV:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto w
aU:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7
	goto aV
aT:
	e5 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[323])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cd == 0 {
		goto aW
	}
	e7 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	o = e7
aX:
	if o != 0 {
		goto aY
	}
	g = 0
	h = c
	i = 473
	goto a
aW:
	e8 = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	o = e8
	goto aX
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+56))
	if cg == 0 {
		goto S
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		goto S
	}
	e9 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, o, e)
	a = m.M
	d = e9
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	if d != 0 {
		goto aZ
	}
	aN = o
	ec = c
	ed = 473
	goto aJ
S:
	if cf == 0 {
		goto a0
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if fa != 0 {
		fb = Fn12638(m, o, e)
		a = m.M
		d = fb
		goto T
	}
a0:
	fc = Fn12639(m, o, e)
	a = m.M
	d = fc
	goto T
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	fd = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[323])))
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cl == 0 {
		goto a1
	}
	ff = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l, ck)
	a = m.M
	J = ff
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	cm = 474
	if J == 0 {
		g = d
		h = c
		i = cm
		goto a
	}
	fh = m.Env.PyObject_DelItem(m, J, e)
	a = m.M
	if fh < 0 {
		g = d
		h = c
		i = cm
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	cp = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ba = fi
a3:
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	if K == 0 {
		goto a4
	}
	fj = m.G5
	if K != fj {
		goto a5
	}
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if cq != 0 {
		ba = cq
		goto a3
	}
	bb = 0
	L = bb
	p = bb
	u = bb
a6:
	ct = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[328])))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[329])))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bd, fm)
	a = m.M
	if ad == 0 {
		goto a7
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	N = ad
a9:
	fq = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[330])))
	fr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cx == 0 {
		goto ba
	}
	fs = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, N, cw)
	a = m.M
	q = fs
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	aw = 476
	if q == 0 {
		j = aw
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fv = m.G43
	if fu == fv {
		goto bc
	}
	C = 0
	ax = -2147483647
	O = q
	ay = cp
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	cE = 0
	D = Fn12434(m, O, ay, ax, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if C == cE {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto X
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	if D == cJ {
		j = aw
		goto b
	}
	fw = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[331])))
	fx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cL == 0 {
		goto bd
	}
	fy = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, D, cK)
	a = m.M
	P = fy
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	if P == 0 {
		j = aw
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = Fn12584(m, P, d)
	a = m.M
	if cP < cO {
		j = aw
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	if cP == cS {
		goto aa
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[328])))
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[329])))
	fB = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fA, bh, fB)
	a = m.M
	if af == cT {
		goto bf
	}
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		r = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cV + 1
	r = af
ab:
	fF = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[332])))
	fG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cZ == 0 {
		goto bg
	}
	fH = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, r, cY)
	a = m.M
	s = fH
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto bi
	}
	if 1073741823 < az {
		goto ac
	}
	c0 = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	fJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fK = m.G43
	if fJ == fK {
		goto bj
	}
	Q = s
	E = 0
	aA = -2147483647
	aB = cp
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	c5 = 0
	ag = Fn12434(m, Q, aB, aA, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if E == c5 {
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c6 {
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ag != 0 {
		goto bk
	}
	k = 477
d:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == dm {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = do
	if do != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == dp {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	Z = *(*int32)(unsafe.Add(a, uint32(B)+88))
	fL = m.G68
	if Z == ds {
		aL = k
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	G = *(*int32)(unsafe.Add(a, uint32(fL)))
	if F != G {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = 0
	aG = Z
bm:
	dA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = L
	if aM == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if u == 0 {
		y = d
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		y = d
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d8
	if d8 != 0 {
		y = d
		goto c
	}
bn:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = d
	goto c
a1:
	fg = m.Env.PyObject_GetAttr(m, l, ck)
	a = m.M
	J = fg
	goto a2
a5:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cr + 1
bo:
	bc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cs {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cs + 1
bp:
	fk = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	p = bc
	u = fk
	goto a6
a7:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto ae
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cv, fo)
	a = m.M
	if fp != 0 {
		goto bq
	}
	k = 476
	goto d
ae:
	be = Fn12448(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	if be != 0 {
		N = be
		goto a9
	}
	k = 476
	goto d
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
ba:
	ft = m.Env.PyObject_GetAttr(m, N, cw)
	a = m.M
	q = ft
	goto bb
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		k = j
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dk {
		k = j
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl
	if dl != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	k = j
	goto d
bc:
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA + 1
br:
	cB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cB {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cB + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	bf = 2
	bg = b + 64
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		C = ae
		ax = bf
		O = W
		ay = bg
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	if cD != 0 {
		C = ae
		ax = bf
		O = W
		ay = bg
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	C = ae
	ax = bf
	O = W
	ay = bg
	goto x
bd:
	fz = m.Env.PyObject_GetAttr(m, D, cK)
	a = m.M
	P = fz
	goto be
bi:
	if az <= 1073741823 {
		goto bt
	}
	k = 477
	goto d
aa:
	if p == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if u == 0 {
		y = d
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		y = d
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh == 0 {
		goto bn
	}
	y = d
	goto c
bf:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto af
	}
	fC = m.G11
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cW, fD)
	a = m.M
	if fE != 0 {
		goto bu
	}
	j = 477
	goto b
af:
	cX = Fn12448(m, bh)
	a = m.M
	if cX != 0 {
		r = cX
		goto ab
	}
	j = 477
	goto b
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bg:
	fI = m.Env.PyObject_GetAttr(m, r, cY)
	a = m.M
	s = fI
	goto bh
bj:
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c1 + 1
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	bi = 2
	bj = b + 64
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		Q = Y
		E = X
		aA = bi
		aB = bj
		goto z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		Q = Y
		E = X
		aA = bi
		aB = bj
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Q = Y
	E = X
	aA = bi
	aB = bj
	goto z
bk:
	da = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto aa
bt:
	di = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	dj = 477
	if di != 0 {
		j = dj
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = dj
	goto b
bx:
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dY {
		goto ah
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dZ
	if dZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ah:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12417(m, gl)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	gm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12417(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	gn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12417(m, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	goto m
l:
	Fn12574(m, B, p, L, u)
	a = m.M
	g = d
	h = c
	i = aL
	goto a
aj:
	fW = m.G67
	t = *(*int32)(unsafe.Add(a, uint32(fW)))
	if v == t {
		goto by
	}
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if dC&67108864 == 0 {
		goto bz
	}
	fY = Fn12571(m, v, t)
	a = m.M
	bt = fY
ak:
	if bt == 0 {
		aL = k
		goto l
	}
by:
	dJ = m.G1
	Fn12445(m, dJ+61709, k, dJ+903)
	a = m.M
	Fn12582(m, B, b+116, b+124, b+120)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dK + 1
bA:
	dL = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[333])))
	H = Fn12432(m, f6)
	a = m.M
	if H == dL {
		bw = dL
		goto al
	}
	f7 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[334])))
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dN == 0 {
		goto bB
	}
	f9 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, H, dM)
	a = m.M
	x = f9
bC:
	if x != 0 {
		goto bD
	}
	bw = H
al:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn12417(m, bw)
	a = m.M
	Fn12583(m, aK, b+100, b+96, b+92)
	a = m.M
	Fn12582(m, aK, b+112, b+108, b+104)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto am
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12574(m, aK, gf, gg, gh)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12473(m, aK, gi, gj, gk)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	aL = 481
	goto l
an:
	if bo == 0 {
		aL = k
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	v = fV
	goto aj
bl:
	fM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if dt&67108864 == 0 {
		goto bE
	}
	fN = Fn12571(m, F, G)
	a = m.M
	bn = fN
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if bn == 0 {
		bo = dy
		goto an
	}
	aF = dy
ap:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = dz
	if aF == dz {
		goto m
	}
	aG = aF
	goto bm
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto n
	}
	if -1 < dt {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if fQ&1073741824 == 0 {
		goto n
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if fR&64 == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if bk == 0 {
		goto bF
	}
	du = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if du < 1 {
		v = F
		goto aj
	}
	bl = bk + 16
	dv = du
bG:
	fS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fS == G {
		aF = Z
		goto ap
	}
	dw = dv + -1
	if dw == 0 {
		bo = Z
		goto an
	}
	bl = bl + 4
	dv = dw
	goto bG
n:
	fU = m.Env.PyErr_GivenExceptionMatches(m, F, G)
	a = m.M
	bn = fU
	goto ao
bF:
	bm = F
bH:
	if bm == 0 {
		goto bI
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if dx != G {
		bm = dx
		goto bH
	}
	aF = Z
	goto ap
bI:
	fT = m.G14
	bn = base.B2i32(G == fT)
	goto ao
bz:
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if -1 < f0 {
		goto o
	}
	if -1 < dC {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if f1&1073741824 == 0 {
		goto o
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if f2&64 == 0 {
		goto o
	}
	dD = 1
	if v == t {
		ah = dD
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if bp == 0 {
		goto bJ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if 1 <= dE {
		goto bK
	}
	dI = 0
bL:
	bt = dI
	goto ak
o:
	f4 = m.Env.PyErr_GivenExceptionMatches(m, v, t)
	a = m.M
	bt = f4
	goto ak
f:
	dI = ah
	goto bL
bJ:
	bs = v
bM:
	if bs == 0 {
		goto bN
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dH != t {
		bs = dH
		goto bM
	}
	ah = dD
	goto f
bK:
	bq = bp + 16
	br = dE + -1
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(bq)))
	dG = base.B2i32(dF == t)
	if dF == t {
		ah = dG
		goto f
	}
	if br != 0 {
		bq = bq + 4
		br = br + -1
		goto bO
	}
	ah = dG
	goto f
bN:
	f3 = m.G14
	ah = base.B2i32(t == f3)
	goto f
bB:
	ga = m.Env.PyObject_GetAttr(m, H, dM)
	a = m.M
	x = ga
	goto bC
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	gb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gc = m.G43
	if gb == gc {
		goto bP
	}
	R = x
	ak = 0
	aH = -2147483645
	aI = b + 64 | 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ge
	aJ = Fn12434(m, R, aI, aH, 0)
	a = m.M
	Fn12417(m, ak)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dU {
		goto ar
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dV
	if dV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	if aJ != 0 {
		goto bx
	}
	bw = 0
	goto al
bP:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dQ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dQ + 1
bQ:
	dR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dR + 1
bR:
	bu = 4
	bv = b + 64
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		R = ai
		ak = aj
		aH = bu
		aI = bv
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		R = ai
		ak = aj
		aH = bu
		aI = bv
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	R = ai
	ak = aj
	aH = bu
	aI = bv
	goto H
}
func Fn13041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gq = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[337])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 25973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 30434
	e9 = m.G10
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, aY+123345, b)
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
	Fn12988(m, eV+25964, 75, eV+828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + 25973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm + 30434
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, bm+123345, b+32)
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
	cf = Fn13042(m, h, e)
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
	Fn12981(m, ax)
	a = m.M
	Fn12981(m, ay)
	a = m.M
	Fn12981(m, av)
	a = m.M
	Fn12981(m, au)
	a = m.M
	eo = m.G1
	Fn12988(m, eo+25964, aw, eo+828)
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
	fd = Fn13028(m, l3, b2, b+64, b+80, l2, aX, fc+25973)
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
	e8 = Fn13028(m, l3, b2, b+64, b+80, l2, aX, e7+25973)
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
	cF = Fn13043(m, h, e)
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
	cl = Fn13042(m, i, o)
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
	q = Fn13030(m, d, k)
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
	cL = Fn13043(m, i, p)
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
	x = Fn13031(m, d, k)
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
	c2 = Fn13044(m, k, d)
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
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[338])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[339])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[340])))
	c3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c3 {
		c4 = bJ
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c3 + 1
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[340])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[340])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c6 {
		ee = bK
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c6 + 1
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[340])))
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
	at = Fn13031(m, d, i)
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
	as = Fn13031(m, d, h)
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
	ar = Fn13031(m, d, e)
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
	fH = Fn13039(m, fG)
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
	fF = Fn13045(m, c, aH)
	a = m.M
	bL = fF
	goto aj
bt:
	if bL == 0 {
		goto bd
	}
	goto L
be:
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[338])))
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
	aq = Fn13031(m, E, k)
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
	dy = Fn13044(m, e, d)
	a = m.M
	if !(aI <= dy) {
		ed = 90
		goto ab
	}
	if dy == 0 {
		goto bw
	}
	dz = Fn13031(m, n, j)
	a = m.M
	if dz != 0 {
		l = dz
		goto c
	}
	ed = 91
	goto ab
bw:
	F = 0
	dA = Fn13044(m, h, d)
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
	a5 = Fn13031(m, H, n)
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
	a4 = Fn13031(m, G, g)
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[338])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[341])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[342])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[343])))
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
func Fn13065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gd = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[345])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 92738
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 30434
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aj+123345, b+16)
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
	Fn12988(m, dI+92729, 145, dI+828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 92738
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 30434
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aE+123345, b+48)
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
	aS = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[340])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[342])))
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
	Fn12981(m, w)
	a = m.M
	Fn12981(m, v)
	a = m.M
	dl = m.G1
	Fn12988(m, dl+92729, x, dl+828)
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
	dZ = Fn13028(m, l3, bi, b+80, b+96, l2, ai, dY+92738)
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
	dU = Fn13028(m, l3, bi, b+80, b+96, l2, ai, dT+92738)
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
	bv = Fn13039(m, bt)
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
	ej = Fn13063(m, y, ak)
	a = m.M
	k = ej
	goto v
as:
	eh = Fn13062(m, y)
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
	am = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[342])))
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
	eu = Fn13063(m, y, am)
	a = m.M
	f = eu
	goto D
aP:
	es = Fn13062(m, y)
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
	Fn13036(m, f, bO, eI+123300)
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
	e3 = m.Env.PyErr_Format(m, e2, e0+123706, b)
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
	l = Fn13059(m, j, h)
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
	g = Fn13059(m, e, F)
	a = m.M
	if g != 0 {
		goto a8
	}
	b6 = 0
	b7 = F
	b8 = b3
	goto aX
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[343])))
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
	i = Fn13059(m, e, G)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[343])))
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
	n = Fn13059(m, j, H)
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[343])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[343])))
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
	o = Fn13059(m, e, I)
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
	ct = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[346])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[347])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[348])))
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
	cH = Fn13039(m, fR)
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
	cS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[349])))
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
	cO = Fn13039(m, fX)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[350])))
	cZ = Fn13066(m, d, f5, 3)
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
	cV = Fn13039(m, f3)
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[351])))
	c3 = Fn13066(m, d, f7, 4)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[352])))
	c7 = Fn13066(m, d, f9, 5)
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

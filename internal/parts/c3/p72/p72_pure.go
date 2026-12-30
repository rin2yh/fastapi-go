//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p71"
	"unsafe"
)

func Fn240(m *base.Module) int32 {
	a := m.M
	var bc, b, af, c, G, bd, be, bf, bg, bh, ag, H, bi, bj, bk, bl int32
	var bm, ah, I, bn, bo, bp, bq, br, ai, J, bs, bt, bu, bv, bw, aj int32
	var K, bx, by, bz, bA, bB, ak, L, bC, bD, bE, bF, bG, al, N, bH int32
	var bI, bJ, bK, bL, am, an, aa, bM, bN, bO, bP, ao, ap, ab, bQ, bR int32
	var bS, bT, aq, O, bU, bV, bW, bX, ar, t, bY, bZ, b0, b1, b2, b3 int32
	var as, at, ac, b4, b5, b6, b7, au, p, b8, b9, ca, cb, cc, cd, ce int32
	var av, e, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, aw, f, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, ax, u, cL, cM, cN, cO, cP, cQ, ay, i, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, az, j, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, aA, P, df, dg, dh, di, dj, aB int32
	var Q, dk, dl, dm, dn, do, aC, l, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, aD, g, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var aE, R, dL, dM, dN, dO, dP, aF, n, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, aG, q, dY, dZ, aH, d0, d1, d2, d3, aI, S, d4, d5, d6, d7 int32
	var d8, aJ, o, d9, ea, eb, ec, ed, ee, ef, eg, aK, T, eh, ei, ej int32
	var ek, el, aL, r, em, en, eo, ep, eq, er, es, aM, d, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aN int32
	var U, eL, eM, eN, eO, eP, aO, V, eQ, eR, eS, eT, eU, aP, W, eV int32
	var eW, eX, eY, eZ, aQ, k, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, aR, X, fb, fc, fd, fe, ff, aS, v, fg, fh, fi, fj, fk, fl int32
	var aT, w, fm, fn, fo, fp, fq, fr, aU, s, fs, ft, fu, fv, fw, fx int32
	var fy, aV, x, fz, fA, fB, fC, fD, fE, aW, y, fF, fG, fH, fI, fJ int32
	var fK, aX, z, fL, fM, fN, fO, fP, fQ, aY, Y, fR, fS, fT, fU, fV int32
	var aZ, A, fW, fX, fY, fZ, f0, f1, a0, B, f2, f3, f4, f5, f6, f7 int32
	var a1, C, f8, f9, ga, gb, gc, gd, a2, D, ge, gf, gg, gh, gi, gj int32
	var a3, E, gk, gl, gm, gn, gp, gq, a4, F, gr, gs, gt, gu, gv, gw int32
	var a5, h, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, a6 int32
	var a7, a8, ad, a9, ae, ba, bb, Z int32
	var gK int64
	bc = m.G0
	b = bc - 272
	m.G0 = b
	af = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Z = af
		goto b
	}
	G = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	ag = Fn266(m, b+204, b+208, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5]))) = ag
	if ag == 0 {
		goto a
	}
	H = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	ah = Fn266(m, b+200, b+208, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10]))) = ah
	if ah == 0 {
		goto a
	}
	I = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	ai = Fn266(m, b+196, b+208, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12]))) = ai
	if ai == 0 {
		goto a
	}
	J = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	aj = Fn266(m, b+192, b+208, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14]))) = aj
	if aj == 0 {
		goto a
	}
	K = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	ak = Fn266(m, b+188, b+208, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))) = ak
	if ak == 0 {
		goto a
	}
	L = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	al = Fn266(m, b+184, b+208, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18]))) = al
	if al == 0 {
		goto a
	}
	N = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	am = Fn266(m, b+180, b+208, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))) = am
	if am == 0 {
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	aa = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	ao = Fn266(m, b+176, b+208, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24]))) = ao
	if ao == an {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ap
	ab = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	aq = Fn266(m, b+172, b+208, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[28]))) = aq
	if aq == ap {
		goto a
	}
	O = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	ar = Fn266(m, b+168, b+208, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	as = Fn266(m, b+164, b+208, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))) = as
	if as == 0 {
		goto a
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = at
	ac = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[41])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	au = Fn266(m, b+160, b+208, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[43]))) = au
	if au == at {
		goto a
	}
	p = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	av = Fn266(m, b+156, b+208, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	aw = Fn266(m, b+152, b+208, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	ax = Fn266(m, b+148, b+208, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	ay = Fn266(m, b+144, b+208, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75]))) = ay
	if ay == 0 {
		goto a
	}
	i = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	az = Fn266(m, b+140, b+208, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))) = az
	if az == 0 {
		goto a
	}
	j = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	de = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	aA = Fn266(m, b+136, b+208, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	di = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[91])))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	aB = Fn266(m, b+132, b+208, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	aC = Fn266(m, b+128, b+208, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97]))) = aC
	if aC == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	aD = Fn266(m, b+124, b+208, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	aE = Fn266(m, b+120, b+208, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
	dP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[112])))
	aF = Fn266(m, b+116, b+208, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[113]))) = aF
	if aF == 0 {
		goto a
	}
	n = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	aG = Fn266(m, b+112, b+208, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118]))) = aG
	if aG == 0 {
		goto a
	}
	q = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dZ
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aH
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	aI = Fn266(m, b+108, b+208, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123]))) = aI
	if aI == 0 {
		goto a
	}
	S = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[111])))
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	aJ = Fn266(m, b+104, b+208, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126]))) = aJ
	if aJ == 0 {
		goto a
	}
	o = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	aK = Fn266(m, b+100, b+208, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	el = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	aL = Fn266(m, b+96, b+208, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134]))) = aL
	if aL == 0 {
		goto a
	}
	r = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	en = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	aM = Fn266(m, b+92, b+208, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137]))) = aM
	if aM == 0 {
		goto a
	}
	d = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	aN = Fn266(m, b+88, b+208, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))) = aN
	if aN == 0 {
		goto a
	}
	U = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	eO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[111])))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[146])))
	aO = Fn266(m, b+84, b+208, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147]))) = aO
	if aO == 0 {
		goto a
	}
	V = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	eT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[111])))
	eU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	aP = Fn266(m, b+80, b+208, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	eY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[111])))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[152])))
	aQ = Fn266(m, b+76, b+208, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[153]))) = aQ
	if aQ == 0 {
		goto a
	}
	k = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	fa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fa
	aR = Fn266(m, b+72, b+208, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	fe = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[167])))
	ff = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
	aS = Fn266(m, b+68, b+208, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[169]))) = aS
	if aS == 0 {
		goto a
	}
	v = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	aT = Fn266(m, b+64, b+208, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172]))) = aT
	if aT == 0 {
		goto a
	}
	w = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	fr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	aU = Fn266(m, b+60, b+208, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175]))) = aU
	if aU == 0 {
		goto a
	}
	s = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	fx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	fy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	aV = Fn266(m, b+56, b+208, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180]))) = aV
	if aV == 0 {
		goto a
	}
	x = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	fD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	fE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	aW = Fn266(m, b+52, b+208, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185]))) = aW
	if aW == 0 {
		goto a
	}
	y = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	aX = Fn266(m, b+48, b+208, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	fP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	aY = Fn266(m, b+44, b+208, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190]))) = aY
	if aY == 0 {
		goto a
	}
	Y = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[192])))
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[193])))
	aZ = Fn266(m, b+40, b+208, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[194]))) = aZ
	if aZ == 0 {
		goto a
	}
	A = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	a0 = Fn266(m, b+36, b+208, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[196]))) = a0
	if a0 == 0 {
		goto a
	}
	B = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	a1 = Fn266(m, b+32, b+208, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199]))) = a1
	if a1 == 0 {
		goto a
	}
	C = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	a2 = Fn266(m, b+28, b+208, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	gi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[203])))
	a3 = Fn266(m, b+24, b+208, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204]))) = a3
	if a3 == 0 {
		goto a
	}
	E = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	a4 = Fn266(m, b+20, b+208, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[206]))) = a4
	if a4 == 0 {
		goto a
	}
	F = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[81])))
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[208])))
	a5 = Fn266(m, b+16, b+208, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[209]))) = a5
	if a5 == 0 {
		goto a
	}
	h = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	a6 = Fn266(m, b+12, b+208, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216]))) = a6
	if a6 == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		Z = 0
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	ad = 0
	if a8 == ad {
		bb = ad
		goto c
	}
	Z = ad
b:
	m.G0 = b + 272
	return Z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = bb
	goto b
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		Z = af
		goto b
	}
	ae = -1
	ba = a9 + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		Z = ae
		goto b
	}
	bb = ae
	goto c
}
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e0, b, bn, e1, aJ, b2, bo, b3, bp, b4, bq, b5, br, b6, bs, e2 int32
	var e3, bt, b7, bu, b8, bv, b9, bw, ca, aK, e4, e5, e6, bx, e7, e8 int32
	var cb, cc, by, cd, bz, e9, ce, cf, bA, O, P, fa, fb, fc, fd, cg int32
	var ch, c, e, ci, bB, fe, ff, d, cj, ck, cl, fg, fh, cm, cn, aL int32
	var co, fi, bC, aM, cp, fj, bD, aN, cq, fk, cr, bE, cs, ct, ah, fl int32
	var fm, fn, fo, cu, cv, fp, fq, fr, aO, cw, aP, cx, aQ, cy, bF, cz int32
	var bG, cA, cB, cC, cD, ai, aj, ak, al, cE, cF, f, cG, cH, fs, ft int32
	var am, Q, bH, fu, cI, x, fv, R, fw, an, cJ, fx, fy, s, cK, cL int32
	var cM, cN, cO, cP, cQ, g, j, k, l, cR, fz, fA, fB, fC, cS, cT int32
	var S, cU, bI, cV, cW, cX, bJ, q, cY, fD, fE, cZ, fF, fG, fH, t int32
	var y, c0, fI, fJ, c1, fK, fL, fM, h, c2, fN, fO, c3, fP, fQ, fR int32
	var i, c4, c5, c6, fS, fT, c7, fU, fV, fW, n, c8, fX, fY, c9, fZ int32
	var f0, f1, r, da, f2, f3, db, f4, f5, f6, u, dc, f7, f8, dd, f9 int32
	var ga, gb, z, gc, gd, bK, bL, de, df, dg, dh, di, T, dj, A, ge int32
	var B, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, o, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, aR, aS, aT, aU, ea, eb, gf, gg, gh, gi int32
	var gj, p, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var ec, ed, U, V, v, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ee, ef, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, eg int32
	var eh, aD, C, D, E, a8, F, G, H, aE, aF, aG, I, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, b1, a9, ba, bb int32
	var bc, bd, ex, ey, J, K, L, N, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, w, be, eI, eJ, bf, eK, eL, bg, eM, eN, bh, eO, eP, aH, bi int32
	var gk, gl, gm, bj, eQ, eR, bk, eS, eT, bl, eU, eV, bm, eW, eX, eY int32
	var aI int32
	var eZ, gn, gp int64
	_, _, _, _, _ = e6, fo, fr, gj, gm
	e0 = m.G0
	b = e0 - 176
	m.G0 = b
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	bn = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	gn = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gp
	if l3 == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto b
	}
	if aJ == 0 {
		goto F
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 40610
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 20997
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aK+99579, b+48)
	a = m.M
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm == 0 {
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eW {
		goto n
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eX
	if eX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	eY = m.G1
	Fn265(m, eY+40582, 288, eY+1573)
	a = m.M
	aI = 0
d:
	m.G0 = b + 176
	return aI
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bj == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eQ {
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eR
	if eR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 40610
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi + 20997
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, bi+99579, b+80)
	a = m.M
	goto b
aj:
	aH = P + 2
	goto a
ak:
	aH = P + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
al:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ff, b+128, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if d == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G32
	if cl == fg {
		goto am
	}
	fh = m.G31
	if cl != fh {
		goto an
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 4 {
		ah = cm
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < co {
		bC = cn
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = fi
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cp {
		bD = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cp + 1
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = fj
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		cr = bD
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = fk
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs <= 1073741823 {
		bG = bE
		cA = cs
		cB = aL
		cC = aM
		cD = aN
		goto L
	}
	ai = bE
	aj = aL
	ak = aM
	al = aN
M:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		g = ai
		j = aj
		k = ak
		l = al
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cM = ai
		cN = d
		cO = aj
		cP = ak
		cQ = al
		goto N
	}
	g = ai
	j = aj
	k = ak
	l = al
g:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
ar:
	fz = m.G9
	if g == fz {
		goto O
	}
	fA = m.G10
	if g == fA {
		goto O
	}
	fB = m.G5
	if g != fB {
		goto as
	}
O:
	fC = m.G9
	cU = base.B2i32(g == fC)
at:
	if cU == 0 {
		goto au
	}
	bI = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if cV < 1073741824 {
		cX = cV
		bJ = bI
		goto P
	}
	q = bI
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G11
	fE = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[51])))
	if cY == fD {
		goto av
	}
	fF = m.G33
	if cY != fF {
		goto aw
	}
av:
	fG = Fn431(m, c, cZ)
	a = m.M
	t = fG
ax:
	if t != 0 {
		goto ay
	}
	y = 0
	U = k
	V = e
	v = q
	W = y
	X = y
	Y = y
	Z = 298
	aa = y
	ab = y
	ac = y
	ad = g
	ae = l
	af = j
	ag = y
h:
	if v == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if V == 0 {
		aD = U
		C = W
		D = X
		E = Y
		a8 = Z
		F = aa
		G = ab
		H = ac
		aE = ad
		aF = ae
		aG = af
		I = ag
		goto p
	}
	aV = U
	aW = V
	aX = W
	aY = X
	aZ = Y
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = ac
	a4 = ad
	a5 = ae
	a6 = af
	a7 = ag
az:
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aD = aV
	C = aX
	D = aY
	E = aZ
	a8 = a0
	F = a1
	G = a2
	H = a3
	aE = a4
	aF = a5
	aG = a6
	I = a7
p:
	if I == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if D == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto u
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < es {
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = et
	if et != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	ew = m.G1
	Fn265(m, ew+40582, a8, ew+1573)
	a = m.M
	b1 = 0
	if aG == b1 {
		J = aD
		K = b1
		L = aE
		N = aF
		goto x
	}
	a9 = aD
	ba = b1
	bb = aE
	bc = aF
	bd = aG
aA:
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	J = a9
	K = ba
	L = bb
	N = bc
x:
	if J == 0 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ez {
		goto y
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eA
	if eA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eB {
		goto z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eC
	if eC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if L == 0 {
		w = K
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eD {
		w = K
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eE
	if eE != 0 {
		w = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	w = K
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eI {
		goto A
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bh == 0 {
		aI = w
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eO {
		aI = w
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eP
	if eP != 0 {
		aI = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aI = w
	goto d
R:
	cb = 0
	cc = (cb - l2) & 3
	if cc == cb {
		bA = l2
		goto aB
	}
	by = b + 112 + l2<<2
	cd = cc
	bz = l2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if e9 == 0 {
		aH = bz
		goto a
	}
	ce = bz + 1
	cf = cd + -1
	if cf != 0 {
		by = by + 4
		cd = cf
		bz = ce
		goto aC
	}
	bA = ce
aB:
	if uint32(l2+-1) < 3 {
		goto e
	}
	O = b + 112 + bA<<2
	P = bA
aD:
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if fa == 0 {
		aH = P
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fb != 0 {
		goto aE
	}
	aH = P + 1
	goto a
ag:
	bx = 0
	e7 = m.G1
	e8 = Fn393(m, l3, b2, b+128, bx, b+112, l2, aJ, e7+40610, bx)
	a = m.M
	if e8 < bx {
		goto b
	}
	goto R
F:
	if l2 != 4 {
		goto ai
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b7 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b8 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ca {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ca + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	goto e
G:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	bs = 0
	e2 = m.G1
	e3 = Fn393(m, l3, b2, b+128, bs, b+112, l2, aJ, e2+40610, bs)
	a = m.M
	if e3 < bs {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto R
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b5 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	goto G
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	goto H
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	goto I
aE:
	fc = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fc == 0 {
		goto aj
	}
	fd = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fd == 0 {
		goto ak
	}
	cg = 4
	ch = P + cg
	if ch != cg {
		O = O + 16
		P = ch
		goto aD
	}
	goto e
f:
	eH = m.G1
	Fn265(m, eH+40582, 294, eH+1573)
	a = m.M
	w = 0
	goto i
j:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto f
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
D:
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	U = ao
	V = ap
	v = aq
	W = ar
	X = as
	Y = at
	Z = au
	aa = av
	ab = aw
	ac = ax
	ad = ay
	ae = az
	af = aA
	ag = aB
	goto h
S:
	if b0 == 0 {
		U = bM
		V = bN
		v = bO
		W = bP
		X = bQ
		Y = bR
		Z = bS
		aa = bT
		ab = bU
		ac = bV
		ad = bW
		ae = bX
		af = bY
		ag = bZ
		goto h
	}
	ao = bM
	ap = bN
	aq = bO
	ar = bP
	as = bQ
	at = bR
	au = bS
	av = bT
	aw = bU
	ax = bV
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	goto D
k:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	gf = Fn411(m)
	a = m.M
	if gf != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	gg = m.G1
	gh = m.G26
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+42843, b+32)
	a = m.M
aN:
	p = 0
	bM = p
	bN = aS
	bO = aU
	bP = p
	bQ = p
	bR = p
	bS = 294
	bT = p
	bU = p
	bV = p
	bW = p
	bX = p
	bY = p
	bZ = 0
	b0 = Q
	goto S
N:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	g = cM
	j = cO
	k = cP
	l = cQ
	goto g
an:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f == 0 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	Q = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Q != 0 {
		goto aO
	}
	bH = 0
	aR = bH
	aS = bH
	aT = fs + 20997
	aU = bH
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cA + 1
	ai = bG
	aj = cB
	ak = cC
	al = cD
	goto M
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cw + 1
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx + 1
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cy {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cy + 1
aS:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= cz {
		ai = bF
		aj = aO
		ak = aP
		al = aQ
		goto M
	}
	bG = bF
	cA = cz
	cB = aO
	cC = aP
	cD = aQ
	goto L
K:
	if ah < 5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	fl = m.G1
	fm = m.G26
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+99663, b)
	a = m.M
	goto j
am:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct == 4 {
		goto aP
	}
	ah = ct
	goto K
aT:
	if ah < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	cu = m.G1
	if ah == 1 {
		goto aU
	}
	cv = 20997
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu + cv
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, cu+42843, b+16)
	a = m.M
	goto j
aU:
	cv = 100125
	goto aV
aO:
	fu = m.G1
	cI = 0
	x = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aR = 1
		aS = cI
		aT = fu + 100125
		aU = 0
		goto k
	}
	fv = m.G1
	R = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		aR = 2
		aS = cI
		aT = fv + 20997
		aU = x
		goto k
	}
	fw = m.G1
	an = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if an == 0 {
		aR = 3
		aS = R
		aT = fw + 20997
		aU = x
		goto k
	}
	cJ = 0
	fx = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	fy = Fn414(m, fx, 4)
	a = m.M
	if !(cJ <= fy) {
		s = 0
		ao = s
		ap = R
		aq = x
		ar = f
		as = cJ
		at = s
		au = 294
		av = s
		aw = s
		ax = s
		ay = s
		az = s
		aA = s
		aB = an
		aC = Q
		goto D
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cM = an
	cN = f
	cO = Q
	cP = x
	cQ = R
	goto N
as:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cS <= cT {
		cU = cT
		goto at
	}
	S = 0
	aV = k
	aW = e
	aX = cS
	aY = S
	aZ = S
	a0 = 297
	a1 = S
	a2 = S
	a3 = S
	a4 = g
	a5 = l
	a6 = j
	a7 = S
	goto az
P:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
	q = bJ
	goto Q
au:
	cW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cW {
		q = bB
		goto Q
	}
	cX = cW
	bJ = bB
	goto P
aw:
	fH = m.Env.PyObject_GetItem(m, c, cZ)
	a = m.M
	t = fH
	goto ax
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = m.G11
	fJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[52])))
	if c0 == fI {
		goto aW
	}
	fK = m.G33
	if c0 != fK {
		goto aX
	}
aW:
	fL = Fn431(m, c, c1)
	a = m.M
	h = fL
aY:
	if h != 0 {
		goto aZ
	}
	c4 = 0
	c5 = 299
a0:
	dS = c4
	dT = 0
	dU = c5
a1:
	dV = dS
	dW = dT
	dX = 0
	dY = dU
a2:
	dZ = dV
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = 0
a3:
	d4 = dZ
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = 0
a4:
	ao = k
	ap = e
	aq = q
	ar = d4
	as = d5
	at = d6
	au = d7
	av = d8
	aw = d9
	ax = 0
	ay = g
	az = l
	aA = j
	aB = 0
	aC = t
	goto D
aX:
	fM = m.Env.PyObject_GetItem(m, c, c1)
	a = m.M
	h = fM
	goto aY
a5:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G11
	fT = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[57])))
	if c6 == fS {
		goto a6
	}
	fU = m.G33
	if c6 != fU {
		goto a7
	}
a6:
	fV = Fn431(m, c, c7)
	a = m.M
	n = fV
a8:
	if n != 0 {
		goto a9
	}
	dS = h
	dT = i
	dU = 304
	goto a1
aZ:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = m.G11
	fO = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[53])))
	if c2 == fN {
		goto ba
	}
	fP = m.G33
	if c2 != fP {
		goto bb
	}
ba:
	fQ = Fn431(m, c, c3)
	a = m.M
	i = fQ
bc:
	if i != 0 {
		goto a5
	}
	c4 = h
	c5 = 300
	goto a0
bb:
	fR = m.Env.PyObject_GetItem(m, c, c3)
	a = m.M
	i = fR
	goto bc
a7:
	fW = m.Env.PyObject_GetItem(m, c, c7)
	a = m.M
	n = fW
	goto a8
a9:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G11
	fY = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[58])))
	if c8 == fX {
		goto bd
	}
	fZ = m.G33
	if c8 != fZ {
		goto be
	}
bd:
	f0 = Fn431(m, c, c9)
	a = m.M
	r = f0
bf:
	if r != 0 {
		goto bg
	}
	dV = h
	dW = i
	dX = n
	dY = 305
	goto a2
be:
	f1 = m.Env.PyObject_GetItem(m, c, c9)
	a = m.M
	r = f1
	goto bf
bg:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = m.G11
	f3 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[59])))
	if da == f2 {
		goto bh
	}
	f4 = m.G33
	if da != f4 {
		goto bi
	}
bh:
	f5 = Fn431(m, c, db)
	a = m.M
	u = f5
bj:
	if u != 0 {
		goto bk
	}
	dZ = h
	d0 = i
	d1 = n
	d2 = 306
	d3 = r
	goto a3
bi:
	f6 = m.Env.PyObject_GetItem(m, c, db)
	a = m.M
	u = f6
	goto bj
bk:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = m.G11
	f8 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[60])))
	if dc == f7 {
		goto bl
	}
	f9 = m.G33
	if dc != f9 {
		goto bm
	}
bl:
	ga = Fn431(m, c, dd)
	a = m.M
	z = ga
bn:
	if z != 0 {
		goto bo
	}
	d4 = h
	d5 = i
	d6 = n
	d7 = 307
	d8 = r
	d9 = u
	goto a4
bm:
	gb = m.Env.PyObject_GetItem(m, c, dd)
	a = m.M
	z = gb
	goto bn
bo:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G23
	if gc == gd {
		goto bp
	}
	di = b + 128 | 4
	T = e
	dj = -2147483647
	A = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ge = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[220])))
	if B != 0 {
		goto br
	}
	dI = T
	dJ = q
	dK = h
	dL = i
	dM = n
	dN = r
	dO = u
	dP = z
	dQ = A
	dR = t
bs:
	bM = k
	bN = dI
	bO = dJ
	bP = dK
	bQ = dL
	bR = dM
	bS = 296
	bT = dN
	bU = dO
	bV = dP
	bW = g
	bX = l
	bY = j
	bZ = dQ
	b0 = dR
	goto S
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < de {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = de + 1
bt:
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < df {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = df + 1
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto V
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	di = b + 128
	T = bK
	dj = 2
	A = bL
	goto bq
bv:
	a9 = k
	ba = dl
	bb = g
	bc = l
	bd = j
	goto aA
br:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dk + 1
bw:
	dl = m.Env.PyObject_Vectorcall(m, T, di, dj, B)
	a = m.M
	if A == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto W
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto Y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if dl != 0 {
		goto bv
	}
	o = 0
	dI = o
	dJ = o
	dK = o
	dL = o
	dM = o
	dN = o
	dO = o
	dP = o
	dQ = o
	dR = o
	goto bs
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bE, eX, aE, bF, aV, bG, aW, bH, eY, eZ, aX, bI, aY, bJ int32
	var aF, e0, e1, e2, e3, e4, bK, aZ, a0, bL, e5, bM, bN, a1, ag, ah int32
	var e6, e7, e8, e9, bO, bP, d, an, fa, a2, fb, ao, bQ, bR, fc, fd int32
	var fe, bS, F, ff, fg, a3, a4, bT, bU, bV, bW, ai, bX, ap, bY, fh int32
	var z, bZ, b0, b1, b2, b3, fi, fj, b4, b5, aG, b6, fk, b7, b8, b9 int32
	var ca, k, a5, c, G, fl, fm, cb, fn, a6, cc, a7, cd, a8, ce, a9 int32
	var cf, cg, fo, fp, fq, ch, ci, cj, aH, ck, fr, cl, cm, P, fs, ft int32
	var cn, co, cp, cq, Q, cr, fu, aq, fv, fw, fx, fy, fz, e, cs, ct int32
	var cu, fA, ba, fB, ar, cv, as, cw, cx, cy, cz, cA, cB, cC, fC, fD int32
	var fE, cD, f, fF, cE, fG, cF, fH, fI, g, H, R, cG, fJ, bb, fK int32
	var at, cH, cI, fL, fM, fN, cJ, A, fO, fP, cK, cL, au, I, cM, cN int32
	var cO, cP, fQ, fR, fS, fT, i, aI, cQ, cR, cS, cT, fU, cU, fV, cV int32
	var fW, fX, l, bc, fY, cW, fZ, cX, f0, f1, B, aJ, f2, cY, f3, cZ int32
	var f4, f5, C, bd, f6, c0, f7, c1, f8, f9, J, c2, ga, c3, gb, c4 int32
	var gc, gd, L, ge, c5, gf, c6, gg, gh, S, gi, gj, be, bf, c7, c8 int32
	var c9, da, db, aj, T, dc, gk, U, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var D, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aK, dL, dM, dN, dO int32
	var dP, dQ, h, aL, dR, dS, gl, dT, gm, dU, gn, gp, K, bg, dV, dW int32
	var dX, dY, dZ, gq, gr, gs, gt, j, d0, d1, gu, gv, d2, aM, d3, gw int32
	var d4, gx, gy, gz, d5, aN, d6, d7, d8, d9, ea, bh, bi, bj, bk, bl int32
	var av, bm, bn, bo, eb, ec, N, bp, bq, br, bs, bt, bu, bv, aw, bw int32
	var bx, by, bz, bA, ed, ee, n, o, p, q, r, s, t, u, v, w int32
	var x, y, ef, eg, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, ak, al, am, eB, bB, bC, bD, eC, eD, eE, eF, eG, ax int32
	var ay, az, aO, aA, eH, eI, eJ, eK, eL, eM, O, E, aP, eN, eO, aQ int32
	var eP, eQ, aB, aR, gA, gB, gC, aS, eR, eS, aT, eT, eU, eV, aC, aD int32
	var gD, aU int64
	_, _, _ = e2, fs, gC
	eW = m.G0
	b = eW - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bE = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	gD = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	if l3 == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto e
	}
	if aE == 0 {
		goto D
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto E
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 67752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 20997
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aF+99579, b)
	a = m.M
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto k
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
k:
	eV = m.G1
	Fn589(m, eV+67733, 954, eV+2522)
	a = m.M
	aC = 0
	aD = b
g:
	m.G0 = aD + 112
	return aC
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto f
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 67752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 20997
	gA = m.G15
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, aR+99579, b+32)
	a = m.M
	goto e
av:
	aB = ag + 2
	goto b
aw:
	aB = ag + 3
	goto b
h:
	bP = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fa = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[223])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[224])))
	fb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a2, fb)
	a = m.M
	if ao == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bQ {
		F = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bQ + 1
	F = ao
F:
	ff = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = m.G23
	if ff == fg {
		goto ay
	}
	ai = 0
	bX = -2147483647
	ap = F
	bY = b + 68
az:
	fh = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	z = Fn599(m, ap, bY, bX)
	a = m.M
	if ai == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	if z == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fi = m.G31
	if b3 == fi {
		goto aA
	}
	fj = m.G32
	if b3 != fj {
		goto aB
	}
aA:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		b5 = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b4 + 1
	b5 = 0
aC:
	ca = 0
	k = an
	a5 = b5
aD:
	c = 0
	G = ca
n:
	if a5 != 0 {
		goto aE
	}
	fl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fm = m.G31
	cb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl != fm {
		goto aF
	}
	if cb <= G {
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fn+G<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cc < 1073741824 {
		a8 = a6
		ce = cc
		goto H
	}
	a9 = a6
I:
	h = a9
	aL = G + 1
aG:
	if c == 0 {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto o
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	gl = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[225])))
	gm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if dU == 0 {
		goto aH
	}
	gn = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, h, dT)
	a = m.M
	K = gn
aI:
	bg = 961
	dV = 0
	if K != 0 {
		goto aJ
	}
	bh = k
	bi = h
	bj = bg
	bk = dV
J:
	bl = 0
	av = bh
	bm = bi
	bn = bj
	bo = bk
K:
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eb {
		goto L
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ec
	if ec != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	N = 0
	bp = N
	bq = N
	br = N
	bs = bl
	bt = bm
	bu = 0
	bv = bn
	aw = bo
	bw = N
	bx = N
	by = N
	bz = N
	bA = N
aK:
	if aw == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if bs == 0 {
		V = bp
		W = bq
		X = br
		Y = bt
		Z = bu
		aa = bv
		ab = bw
		ac = bx
		ad = by
		ae = bz
		af = bA
		goto q
	}
	n = bp
	o = bq
	p = br
	q = bs
	r = bt
	s = bu
	t = bv
	u = bw
	v = bx
	w = by
	x = bz
	y = bA
a:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		V = n
		W = o
		X = p
		Y = r
		Z = s
		aa = t
		ab = u
		ac = v
		ad = w
		ae = x
		af = y
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		V = n
		W = o
		X = p
		Y = r
		Z = s
		aa = t
		ab = u
		ac = v
		ad = w
		ae = x
		af = y
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	V = n
	W = o
	X = p
	Y = r
	Z = s
	aa = t
	ab = u
	ac = v
	ad = w
	ae = x
	af = y
q:
	if ab == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	if W == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ae == 0 {
		goto v
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ep {
		goto v
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eq
	if eq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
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
	if ac == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if V == 0 {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ex = V
	ey = Y
	ez = Z
	eA = aa
aL:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	ak = ey
	al = ez
	am = eA
c:
	eB = m.G1
	Fn589(m, eB+67733, am, eB+2522)
	a = m.M
	eD = b
	eE = ak
	eF = z
	eG = al
aM:
	ax = 0
	ay = eD
	az = eE
	aO = eF
	aA = eG
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if az == 0 {
		goto y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eJ {
		goto y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eK
	if eK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	if aA == 0 {
		O = ax
		E = ay
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eL {
		O = ax
		E = ay
		goto j
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eM
	if eM != 0 {
		O = ax
		E = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	O = ax
	E = ay
j:
	aP = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if aP == 0 {
		goto z
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		goto z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if aQ == 0 {
		aC = O
		aD = E
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eP {
		aC = O
		aD = E
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eQ
	if eQ != 0 {
		aC = O
		aD = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aC = O
	aD = E
	goto g
N:
	bK = (2 - l2) & 3
	if bK == 0 {
		a1 = l2
		goto aO
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bL = bK
aP:
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if e5 == 0 {
		aB = aZ
		goto b
	}
	bM = aZ + 1
	bN = bL + -1
	if bN != 0 {
		aZ = bM
		a0 = a0 + 4
		bL = bN
		goto aP
	}
	a1 = bM
aO:
	if uint32(l2+1) < 3 {
		goto h
	}
	ag = a1
	ah = b + 56 + a1<<2
aQ:
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if e6 == 0 {
		aB = ag
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if e7 != 0 {
		goto aR
	}
	aB = ag + 1
	goto b
as:
	e3 = m.G1
	e4 = Fn729(m, l3, bF, b+64, b+56, l2, aE, e3+67752)
	a = m.M
	if e4 < 0 {
		goto e
	}
	goto N
D:
	if l2 != 2 {
		goto au
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	eY = m.G1
	eZ = Fn729(m, l3, bF, b+64, b+56, l2, aE, eY+67752)
	a = m.M
	if eZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto N
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto E
aR:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if e8 == 0 {
		goto av
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if e9 == 0 {
		goto aw
	}
	bO = ag + 4
	if bO != 2 {
		ag = bO
		ah = ah + 16
		goto aQ
	}
	goto h
A:
	eC = m.G1
	Fn589(m, eC+67733, bB, eC+2522)
	a = m.M
	eD = b
	eE = bC
	eF = z
	eG = bD
	goto aM
m:
	b9 = m.G1
	Fn589(m, b9+67733, 959, b9+2522)
	a = m.M
	O = 0
	E = b
	goto j
ax:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aW
	}
	fc = m.G18
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bR, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bS = Fn592(m, a2)
	a = m.M
	if bS == 0 {
		goto m
	}
	F = bS
	goto F
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	ai = a4
	bX = 2
	ap = a3
	bY = b + 64
	goto az
aB:
	aG = m.Env.PyObject_GetIter(m, an)
	a = m.M
	if aG == 0 {
		b6 = 0
		bB = 960
		bC = b6
		bD = b6
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fk)+112))
	if b7 != 0 {
		ca = -1
		k = aG
		a5 = b7
		goto aD
	}
	b8 = 0
	bh = aG
	bi = b8
	bj = 960
	bk = b8
	goto J
i:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto P
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	cj = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[226])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[227])))
	if ck < 1 {
		goto Q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fr != 32 {
		goto Q
	}
	cl = m.G1
	cm = ck + -1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[227]))) = cm
	P = *(*int32)(unsafe.Add(a, uint32(cl+837332+cm<<2)+2248))
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(P))) = aU
	fs = m.Env.PyObject_Init(m, P, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	Q = P
aZ:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cr + 1
a0:
	fu = m.G2
	aq = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[228])))
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[229])))
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[230])))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[231])))
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[232])))
	e = Fn782(m, fv, fu+216, fw, Q, fx, fy, fz)
	a = m.M
	if e == 0 {
		as = Q
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	cu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[223])))
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[233])))
	fB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fA, ba, fB)
	a = m.M
	if ar == 0 {
		goto a1
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		f = ar
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cv + 1
	f = ar
S:
	fF = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[234])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cF == 0 {
		goto a2
	}
	fH = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	g = fH
a3:
	H = 0
	if g != 0 {
		goto a4
	}
	R = 0
	n = H
	o = R
	p = R
	q = f
	r = c
	s = e
	t = 965
	u = R
	v = R
	w = R
	x = R
	y = R
	goto a
aE:
	cf = m.T0[a5].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cf != 0 {
		h = cf
		aL = G
		goto aG
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto i
	}
	fo = m.G27
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = Fn614(m, cg, fp)
	a = m.M
	if fq != 0 {
		goto a5
	}
	bh = k
	bi = c
	bj = 960
	bk = 0
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ce + 1
	a9 = a8
	goto I
aF:
	if cb <= G {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k+16+G<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cd {
		a9 = a7
		goto I
	}
	a8 = a7
	ce = cd
	goto H
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
a1:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto T
	}
	fC = m.G18
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cC, fD)
	a = m.M
	if fE != 0 {
		goto a6
	}
	bB = 964
	bC = c
	bD = e
	goto A
B:
	cw = 962
	cx = m.G1
	Fn589(m, cx+25033, cw, cx+2522)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		ak = c
		al = 0
		am = cw
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	cA = 962
	cB = 0
	if cz != 0 {
		ak = c
		al = cB
		am = cA
		goto c
	}
	ex = as
	ey = c
	ez = cB
	eA = cA
	goto aL
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	cn = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if cn != 0 {
		Q = cn
		goto aZ
	}
	co = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < cp {
		as = co
		goto B
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp + 1
	as = cq
	goto B
T:
	cD = Fn592(m, ba)
	a = m.M
	if cD != 0 {
		f = cD
		goto S
	}
	bB = 964
	bC = c
	bD = e
	goto A
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a2:
	fI = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	g = fI
	goto a3
a4:
	cG = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[223])))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[235])))
	fK = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bb, fK)
	a = m.M
	if at == 0 {
		goto a7
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		A = at
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cH + 1
	A = at
U:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = m.G32
	if fO != fP {
		goto a8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		I = e
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
	I = e
V:
	cM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+56))
	if cO == 0 {
		goto W
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cP == 0 {
		goto W
	}
	fQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, A, I)
	a = m.M
	i = fQ
X:
	if i != 0 {
		goto a9
	}
	aI = 0
	n = H
	o = I
	p = A
	q = f
	r = c
	s = e
	t = 966
	u = g
	v = aI
	w = aI
	x = aI
	y = aI
	goto a
Y:
	dQ = 0
	n = H
	o = dQ
	p = dQ
	q = f
	r = c
	s = e
	t = dL
	u = g
	v = dM
	w = dN
	x = dO
	y = dP
	goto a
Z:
	aK = 0
	dL = 966
	dM = aK
	dN = aK
	dO = aK
	dP = aK
	goto Y
a7:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ba
	}
	fL = m.G18
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cI, fM)
	a = m.M
	if fN == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cJ = Fn592(m, bb)
	a = m.M
	if cJ == 0 {
		goto Z
	}
	A = cJ
	goto U
a8:
	cL = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if cL != 0 {
		I = cL
		goto V
	}
	au = 0
	n = H
	o = au
	p = A
	q = f
	r = c
	s = e
	t = 966
	u = g
	v = au
	w = au
	x = au
	y = au
	goto a
W:
	if cN == 0 {
		goto bb
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if fR != 0 {
		fS = Fn593(m, A, I)
		a = m.M
		i = fS
		goto X
	}
bb:
	fT = Fn594(m, A, I)
	a = m.M
	i = fT
	goto X
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto aa
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	fU = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[236])))
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cV == 0 {
		goto bc
	}
	fW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, d, cU)
	a = m.M
	l = fW
bd:
	if l != 0 {
		goto be
	}
	bc = 0
	dL = 967
	dM = bc
	dN = bc
	dO = bc
	dP = i
	goto Y
bc:
	fX = m.Env.PyObject_GetAttr(m, d, cU)
	a = m.M
	l = fX
	goto bd
be:
	fY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[237])))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cX == 0 {
		goto bf
	}
	f0 = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, cW)
	a = m.M
	B = f0
bg:
	if B != 0 {
		goto bh
	}
	aJ = 0
	n = H
	o = l
	p = aJ
	q = f
	r = c
	s = e
	t = 968
	u = g
	v = aJ
	w = aJ
	x = aJ
	y = i
	goto a
bf:
	f1 = m.Env.PyObject_GetAttr(m, d, cW)
	a = m.M
	B = f1
	goto bg
bh:
	f2 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[238])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cZ == 0 {
		goto bi
	}
	f4 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	C = f4
bj:
	if C != 0 {
		goto bk
	}
	bd = 0
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 969
	u = g
	v = bd
	w = bd
	x = bd
	y = i
	goto a
bi:
	f5 = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	C = f5
	goto bj
bk:
	f6 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[239])))
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if c1 == 0 {
		goto bl
	}
	f8 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, c0)
	a = m.M
	J = f8
bm:
	if J != 0 {
		goto bn
	}
	c2 = 0
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 970
	u = g
	v = c2
	w = c2
	x = C
	y = i
	goto a
bl:
	f9 = m.Env.PyObject_GetAttr(m, d, c0)
	a = m.M
	J = f9
	goto bm
bn:
	ga = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[240])))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c4 == 0 {
		goto bo
	}
	gc = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	L = gc
bp:
	if L != 0 {
		goto bq
	}
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 971
	u = g
	v = 0
	w = J
	x = C
	y = i
	goto a
bo:
	gd = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	L = gd
	goto bp
bq:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[241])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto br
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	S = gg
bs:
	if S != 0 {
		goto bt
	}
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 972
	u = g
	v = L
	w = J
	x = C
	y = i
	goto a
br:
	gh = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	S = gh
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G23
	if gi == gj {
		goto bu
	}
	db = -2147483648
	aj = f
	T = 0
	dc = b + 64 | 4
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	gk = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[242])))
	if U != 0 {
		goto bw
	}
	dB = S
	dC = l
	dD = B
	dE = aj
	dF = T
	dG = g
	dH = L
	dI = J
	dJ = C
	dK = i
bx:
	bp = dB
	bq = dC
	br = dD
	bs = dE
	bt = c
	bu = e
	bv = 964
	aw = dF
	bw = dG
	bx = dH
	by = dI
	bz = dJ
	bA = dK
	goto aK
bu:
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c7 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c7 + 1
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	db = 1
	aj = be
	T = bf
	dc = b + 64
	goto bv
bw:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dd + 1
bA:
	de = m.Env.PyObject_Vectorcall(m, aj, dc, db, U)
	a = m.M
	if T == 0 {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto af
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	dz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	if de != 0 {
		ax = de
		ay = b
		az = c
		aO = z
		aA = e
		goto aN
	}
	D = 0
	dB = D
	dC = D
	dD = D
	dE = D
	dF = D
	dG = D
	dH = D
	dI = D
	dJ = D
	dK = D
	goto bx
aH:
	gp = m.Env.PyObject_GetAttr(m, h, dT)
	a = m.M
	K = gp
	goto aI
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+52))
	dY = *(*int32)(unsafe.Add(a, uint32(dW)+56))
	if dY == 0 {
		goto an
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto an
	}
	gq = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, z, K)
	a = m.M
	j = gq
ao:
	if j != 0 {
		goto bB
	}
	bl = K
	av = k
	bm = h
	bn = bg
	bo = dV
	goto K
an:
	if dX == 0 {
		goto bC
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	if gr != 0 {
		gs = Fn593(m, z, K)
		a = m.M
		j = gs
		goto ao
	}
bC:
	gt = Fn594(m, z, K)
	a = m.M
	j = gt
	goto ao
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	gu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gv = m.G31
	if gu != gv {
		goto bD
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d2 <= aM {
		goto aq
	}
	if aM <= d2>>1 {
		goto aq
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d3 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM + 1
	gw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+aM<<2))) = h
d:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d9 {
		c = h
		G = aL
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		c = h
		G = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = h
	G = aL
	goto n
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d8
	if d8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
ar:
	bl = d6
	av = k
	bm = h
	bn = bg
	bo = j
	goto K
bD:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d5 = 0
	aN = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483646), d5)
	a = m.M
	if aN != 0 {
		goto bF
	}
	d6 = d5
	goto ar
aq:
	d4 = 0
	gx = m.Env.PyList_Append(m, j, h)
	a = m.M
	if gx < d4 {
		d6 = d4
		goto ar
	}
	goto d
	goto d
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, bJ, es, az, bK, bd, bL, be, bM, et, eu, bf, bN, bg, bO int32
	var aA, ev, ew, ex, ey, ez, bP, bh, bi, bQ, eA, bR, bS, bj, W, X int32
	var eB, eC, eD, eE, bT, E, z, bU, eF, eG, bV, bW, bk, Y, eH, bl int32
	var aB, bX, w, aC, bY, bZ, ak, eI, eJ, eK, eL, b0, eM, b1, b2, b3 int32
	var b4, al, b5, eN, eO, eP, b6, b7, b8, C, bm, b9, eQ, eR, ca, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, bn, am, cb, N, cc, e0, e1, cd, e2 int32
	var ce, aD, F, an, e3, cf, cg, e4, e5, e6, e7, e8, e9, fa, fb, ch int32
	var ci, cj, fc, G, e, c, Z, ao, fd, aa, ck, cl, t, fe, bo, cm int32
	var cn, co, bp, cp, cq, K, aE, f, ab, cr, ff, fg, cs, fh, fi, g int32
	var ct, cu, cv, cw, cx, cy, cz, fj, fk, fl, fm, u, O, fn, fo, cA int32
	var cB, cC, fp, bq, aF, cD, r, cE, cF, cG, fq, fr, fs, cH, cI, cJ int32
	var cK, ft, fu, fv, fw, fx, fy, fz, fA, ap, D, fB, fC, fD, aG, br int32
	var cL, cM, cN, cO, cP, aq, cQ, cR, bs, bt, bu, fE, fF, cS, cT, fG int32
	var fH, P, cU, cV, cW, fI, fJ, cX, bv, cY, cZ, c0, c1, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, ar, fS, bw, aH, c2, d, fT, fU, ac, fV, as int32
	var bx, c3, by, c4, c5, c6, c7, at, c8, c9, bz, bA, bB, fW, fX, bC int32
	var da, H, fY, fZ, f0, f1, f2, bD, db, dc, f3, f4, au, dd, aI, de int32
	var df, f5, f6, dg, bE, f7, dh, di, f8, f9, ga, gb, gc, gd, ge, gf int32
	var dj, dk, gg, I, dl, dm, h, gh, gi, dn, gj, do, dp, dq, gk, dr int32
	var ds, gl, gm, dt, gn, du, dv, gp, gq, dw, dx, gr, dy, gs, dz, gt int32
	var dA, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, x, dB, dC, bF int32
	var A, y, B, dD, gF, gG, gH, dE, dF, dG, gI, gJ, ad, gK, gL, v int32
	var dH, dI, gM, gN, gO, gP, dJ, dK, dL, gQ, gR, L, gS, dM, gT, dN int32
	var gU, gV, ae, dO, dP, av, bG, dQ, dR, dS, dT, af, ag, ah, ai, aj int32
	var bH, aJ, aK, aL, aM, aN, aO, aP, aQ, dU, dV, aR, aS, aT, aU, aV int32
	var aW, aX, aY, k, j, l, n, s, o, p, q, i, aZ, dW, dX, dY int32
	var dZ, d0, bI, a0, a1, a2, a3, a4, a5, a6, a7, d1, d2, Q, J, R int32
	var S, T, U, V, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, a8, ed int32
	var ee, a9, ef, eg, aw, ba, gW, gX, gY, bb, eh, ei, bc, ej, ek, el int32
	var ax, ay int32
	var gZ, g0, g1, g2, em, en, g3, g4, g5, eo, ep int64
	var g6, eq, g7 float64
	_, _, _ = ex, gC, gY
	er = m.G0
	b = er - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bJ = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	gZ = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gZ
	if l3 == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto i
	}
	if az == 0 {
		goto L
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 8749
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 20997
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, aA+99579, b+16)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	el = m.G1
	Fn942(m, el+8713, 1024, el+1742)
	a = m.M
	ax = b
	ay = 0
k:
	m.G0 = ax + 112
	return ay
i:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bb == 0 {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eh {
		goto j
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ei
	if ei != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba + 8749
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba + 20997
	gW = m.G15
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ba+99579, b+48)
	a = m.M
	goto i
ar:
	aw = W + 2
	goto e
as:
	aw = W + 3
	goto e
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = Fn941(m, E, -1, 1)
	a = m.M
	if z != 0 {
		goto at
	}
	bU = 0
	b1 = bU
	b2 = 1029
	b3 = bU
au:
	b4 = 0
	af = b4
	ag = b1
	ah = b2
	ai = b3
	aj = b4
f:
	bH = 0
	k = bH
	j = b
	l = af
	n = ag
	s = ah
	o = ai
	p = bH
	q = aj
	i = bH
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if aZ == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	d0 = m.G1
	Fn942(m, d0+8713, s, d0+1742)
	a = m.M
	bI = 0
	if n == bI {
		Q = k
		J = j
		R = l
		S = bI
		T = o
		U = p
		V = q
		goto v
	}
	a0 = k
	a1 = j
	a2 = l
	a3 = n
	a4 = bI
	a5 = o
	a6 = p
	a7 = q
av:
	d1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d1 {
		Q = a0
		J = a1
		R = a2
		S = a4
		T = a5
		U = a6
		V = a7
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d2
	if d2 != 0 {
		Q = a0
		J = a1
		R = a2
		S = a4
		T = a5
		U = a6
		V = a7
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	Q = a0
	J = a1
	R = a2
	S = a4
	T = a5
	U = a6
	V = a7
v:
	if T == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		goto x
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d6
	if d6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d7 {
		goto y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d8
	if d8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if Q == 0 {
		goto z
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eb {
		goto A
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ec
	if ec != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+96))
	if a8 == 0 {
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+100))
	if a9 == 0 {
		ax = J
		ay = S
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ef {
		ax = J
		ay = S
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eg
	if eg != 0 {
		ax = J
		ay = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ax = J
	ay = S
	goto k
N:
	bP = (2 - l2) & 3
	if bP == 0 {
		bj = l2
		goto aw
	}
	bh = l2
	bi = b + 96 + l2<<2
	bQ = bP
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if eA == 0 {
		aw = bh
		goto e
	}
	bR = bh + 1
	bS = bQ + -1
	if bS != 0 {
		bh = bR
		bi = bi + 4
		bQ = bS
		goto ax
	}
	bj = bR
aw:
	if uint32(l2+1) < 3 {
		goto l
	}
	W = bj
	X = b + 96 + bj<<2
ay:
	eB = *(*int32)(unsafe.Add(a, uint32(X)))
	if eB == 0 {
		aw = W
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if eC != 0 {
		goto az
	}
	aw = W + 1
	goto e
ao:
	ey = m.G1
	ez = Fn1153(m, l3, bK, b+80, b+96, l2, az, ey+8749)
	a = m.M
	if ez < 0 {
		goto i
	}
	goto N
L:
	if l2 != 2 {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto l
M:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bM + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	et = m.G1
	eu = Fn1153(m, l3, bK, b+80, b+96, l2, az, et+8749)
	a = m.M
	if eu < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto N
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bL + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	goto M
az:
	eD = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if eD == 0 {
		goto ar
	}
	eE = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if eE == 0 {
		goto as
	}
	bT = W + 4
	if bT != 2 {
		W = bT
		X = X + 16
		goto ay
	}
	goto l
m:
	k = aR
	j = aS
	l = aU
	n = aT
	s = aV
	o = aW
	p = aX
	q = aY
	i = 0
	goto a
O:
	dU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dU {
		aR = aJ
		aS = b
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aP
		aY = aQ
		goto m
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dV
	if dV != 0 {
		aR = aJ
		aS = b
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aP
		aY = aQ
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aR = aJ
	aS = b
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	goto m
P:
	dT = 0
	af = aC
	ag = w
	ah = bY
	ai = dT
	aj = dT
	goto f
g:
	Z = 1032
	if G == 0 {
		af = aC
		ag = w
		ah = Z
		ai = e
		aj = c
		goto f
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	fd = m.G49
	aa = Fn931(m, fd, b+84, -2147483647, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if aa == 0 {
		af = ao
		ag = w
		ah = Z
		ai = e
		aj = c
		goto f
	}
	t = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	if t == 0 {
		af = ao
		ag = w
		ah = Z
		ai = e
		aj = c
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if bo != 0 {
		goto aE
	}
	cm = 0
	k = cm
	j = b
	l = ao
	n = w
	s = Z
	o = e
	p = cm
	q = c
	i = t
	goto a
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cf != 0 {
		goto aG
	}
	cj = ci
aH:
	fc = m.Env.PyLong_FromLong(m, cj+-1)
	a = m.M
	G = fc
	e = F
	c = an
	goto g
aI:
	e9 = m.G34
	if cc != e9 {
		goto aJ
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(N)+8))
	fa = m.Env.PyFloat_FromDouble(m, base.F64_add(g6, float64(-1)))
	a = m.M
	ch = fa
aK:
	G = ch
	e = N
	c = am
	goto g
R:
	if aD&1 == 0 {
		goto aL
	}
	e3 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	G = e3
	e = F
	c = an
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am != 0 {
		goto aM
	}
	af = aC
	ag = w
	ah = 1031
	ai = N
	aj = 0
	goto f
C:
	am = bn
	cb = b8
	N = C
	goto S
aN:
	eY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eZ = m.Env.PyLong_FromLong(m, eY&1)
	a = m.M
	bn = eZ
	goto C
aO:
	eX = m.Env.PyNumber_Remainder(m, al, b6)
	a = m.M
	am = eX
	cb = b5
	N = al
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bm&1 == 0 {
		goto aP
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[246])))
	ce = eR
	aD = bm
	F = C
	an = C
	goto R
aR:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = al + 4
	eN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eO = m.G12
	eP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[247])))
	if eN != eO {
		goto aO
	}
	b7 = b6
	b8 = b5
	C = al
	goto T
at:
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eG = m.G12
	if eF != eG {
		goto aS
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if bV <= 1073741823 {
		goto aT
	}
	w = z
D:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	bY = 1030
	bZ = m.Env.PyObject_Size(m, E)
	a = m.M
	if bZ == -1 {
		goto P
	}
	ak = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	if ak == 0 {
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eJ = m.G12
	if eI != eJ {
		goto aU
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[247])))
	b7 = eL
	b8 = ak + 4
	C = ak
	goto T
U:
	if 1073741823 < bl {
		w = aB
		goto D
	}
	bX = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		w = aB
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	w = aB
	goto D
aS:
	bk = m.Env.PyNumber_Long(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	if bk != 0 {
		goto aV
	}
	Y = 0
	aJ = Y
	aK = z
	aL = Y
	aM = Y
	aN = 1029
	aO = Y
	aP = Y
	aQ = Y
	goto O
aT:
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	bl = bW
	aB = z
	goto U
aV:
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = eH
	aB = bk
	goto U
aU:
	b0 = 0
	eM = Fn1284(m, b+108)
	a = m.M
	if b0 <= eM {
		goto aR
	}
	b1 = w
	b2 = bY
	b3 = b0
	goto au
aP:
	ca = int32(uint32(bm) >> 3)
	if ca == 1 {
		goto aN
	}
	if ca == 2 {
		g0 = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
		eS = m.Env.PyLong_FromLongLong(m, g0&1)
		a = m.M
		bn = eS
		goto C
	}
	eT = m.G12
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+48))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eW = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, C, b7)
	a = m.M
	bn = eW
	goto C
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e0 = m.G12
	e1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[246])))
	if cc != e0 {
		goto aI
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ce = cd
	aD = e2
	F = N
	an = am
	goto R
aL:
	cf = aD & 2
	cg = int32(uint32(aD) >> 3)
	if cg == 1 {
		goto aF
	}
	if cg != 2 {
		goto aW
	}
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	em = g1<<30 | g2
	if cf != 0 {
		goto aX
	}
	en = em
aY:
	e4 = m.Env.PyLong_FromLongLong(m, en+-1)
	a = m.M
	G = e4
	e = F
	c = an
	goto g
aW:
	e5 = m.G12
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+48))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e8 = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, F, ce)
	a = m.M
	G = e8
	e = F
	c = an
	goto g
aX:
	en = 0 - em
	goto aY
aJ:
	fb = m.Env.PyNumber_Subtract(m, N, cd)
	a = m.M
	ch = fb
	goto aK
aG:
	cj = 0 - ci
	goto aH
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bp != 0 {
		goto aZ
	}
	cp = 0
	A = cp
	y = w
	B = cp
a0:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto W
	}
	gF = m.G27
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = Fn972(m, dD, gG)
	a = m.M
	if gH != 0 {
		goto a1
	}
	k = A
	j = b
	l = B
	n = y
	s = Z
	o = e
	p = 0
	q = c
	i = t
	goto a
aZ:
	cq = 0
	K = cq
	aE = bp
	f = w
	ab = cq
a2:
	cr = m.G5
	if aE == cr {
		g = cr
		goto E
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fg = m.G12
	if ff == fg {
		g = aE
		goto E
	}
	cs = 0
	fh = Fn1284(m, b+108)
	a = m.M
	if cs <= fh {
		goto a3
	}
	k = K
	j = b
	l = ab
	n = f
	s = Z
	o = e
	p = cs
	q = c
	i = t
	goto a
a4:
	k = h
	j = b
	l = g
	n = f
	s = 1038
	o = e
	p = O
	q = c
	i = t
	goto a
E:
	if ab == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cy == cv {
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto X
	}
	fj = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	u = fj
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	O = 0
	if u != 0 {
		goto a5
	}
	k = K
	j = b
	l = g
	n = f
	s = 1033
	o = e
	p = O
	q = c
	i = t
	goto a
a3:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = fi
	goto E
X:
	if cx == 0 {
		goto a6
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if fk != 0 {
		fl = Fn946(m, E, g)
		a = m.M
		u = fl
		goto Y
	}
a6:
	fm = Fn947(m, E, g)
	a = m.M
	u = fm
	goto Y
a5:
	fn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fo = m.G12
	if fn != fo {
		goto a7
	}
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if cA <= 1073741823 {
		goto a8
	}
	r = u
G:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	if K == cE {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto H
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	fq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fr = m.G12
	fs = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[247])))
	if fq != fr {
		goto a9
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cI&1 == 0 {
		goto ba
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		D = g
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
	D = g
Z:
	fB = m.G5
	if D != fB {
		goto bb
	}
	fC = m.G5
	if c != fC {
		goto I
	}
	P = 0
c:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if P == 0 {
		goto bc
	}
	d = r
n:
	fT = m.G5
	fU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[248])))
	if d == fT {
		goto ab
	}
	fV = m.G5
	if ac == fV {
		goto ab
	}
	if d != ac {
		goto bd
	}
	h = d
d:
	gh = m.G5
	if f == gh {
		goto be
	}
	gi = m.G5
	if h == gi {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dn) {
		goto bf
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	do = gj * (1 - dn&3)
	if do != 0 {
		goto bg
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		x = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dp + 1
	x = h
b:
	if x == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	bF = m.T0[bo].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF == 0 {
		A = h
		y = x
		B = g
		goto a0
	}
	K = h
	aE = bF
	f = x
	ab = g
	goto a2
ae:
	if 1073741823 < bq {
		r = aF
		goto G
	}
	cD = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		r = aF
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = aF
	goto G
a7:
	cC = m.Env.PyNumber_Long(m, u)
	a = m.M
	if cC != 0 {
		goto bh
	}
	k = K
	j = b
	l = g
	n = f
	s = 1033
	o = e
	p = O
	q = c
	i = t
	goto a
a8:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	bq = cB
	aF = u
	goto ae
bh:
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = fp
	aF = cC
	goto ae
o:
	if ap != 0 {
		D = ap
		goto Z
	}
	k = r
	j = b
	l = g
	n = f
	s = 1034
	o = e
	p = O
	q = c
	i = t
	goto a
bi:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fA = m.Env.PyLong_FromLong(m, fz&1)
	a = m.M
	ap = fA
	goto o
a9:
	fy = m.Env.PyNumber_Remainder(m, g, cH)
	a = m.M
	ap = fy
	goto o
ba:
	cK = int32(uint32(cI) >> 3)
	if cK == 1 {
		goto bi
	}
	if cK == 2 {
		g3 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
		ft = m.Env.PyLong_FromLongLong(m, g3&1)
		a = m.M
		ap = ft
		goto o
	}
	fu = m.G12
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+48))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	fx = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, g, cH)
	a = m.M
	ap = fx
	goto o
bj:
	fG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = base.B2i32(fG-fH != 0)
	goto c
I:
	P = 1
	goto c
bb:
	fD = m.G5
	if c == fD {
		goto I
	}
	if D == c {
		P = 0
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != br {
		goto bk
	}
	aq = int32(uint32(aG) >> 3)
bl:
	cQ = 0
	if aq == cQ {
		P = cQ
		goto c
	}
	if aq == 1 {
		goto bj
	}
	cR = aq << 2
	bs = c + 8 + cR
	bt = aq
	bu = D + cR + 8
bm:
	fE = *(*int32)(unsafe.Add(a, uint32(bu)))
	fF = *(*int32)(unsafe.Add(a, uint32(bs)))
	cS = fE - fF
	if uint32(bt) < 2 {
		goto bn
	}
	cT = -4
	if cS == 0 {
		bs = bs + cT
		bt = bt + -1
		bu = bu + cT
		goto bm
	}
bn:
	P = base.B2i32(cS != 0)
	goto c
bk:
	cL = 3
	cM = aG & cL
	if cM != br&cL {
		goto I
	}
	cN = 1
	cO = 3
	cP = int32(uint32(aG) >> (uint(cO) % 32))
	if base.B2i32(cP-int32(uint32(br)>>(uint(cO)%32)) != 0)&base.B2i32(cM != cN) != 0 {
		P = cN
		goto c
	}
	aq = cP
	goto bl
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = m.G12
	fJ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[247])))
	if cW != fI {
		goto bo
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bv&1 == 0 {
		goto bp
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if cY <= 1073741823 {
		goto bq
	}
	d = r
	goto n
af:
	if 1073741823 < bw {
		d = aH
		goto n
	}
	c2 = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		d = aH
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = aH
	goto n
p:
	if ar != 0 {
		goto br
	}
	k = r
	j = b
	l = g
	n = f
	s = 1035
	o = e
	p = O
	q = c
	i = t
	goto a
bo:
	fP = m.G34
	if cW != fP {
		goto bs
	}
	eq = *(*float64)(unsafe.Add(a, uint32(r)+8))
	fQ = m.Env.PyFloat_FromDouble(m, base.F64_add(eq, eq))
	a = m.M
	ar = fQ
	goto p
bp:
	if bv&-8 != 8 {
		goto bt
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bv&2 != 0 {
		goto bu
	}
	c1 = c0
bv:
	fK = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c1)<<1)
	a = m.M
	ar = fK
	goto p
bq:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	bw = cZ
	aH = r
	goto af
bt:
	fL = m.G12
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+48))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	fO = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, r, cX)
	a = m.M
	ar = fO
	goto p
bu:
	c1 = 0 - c0
	goto bv
bs:
	fR = m.Env.PyNumber_InPlaceMultiply(m, r, cX)
	a = m.M
	ar = fR
	goto p
br:
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	bw = fS
	aH = ar
	goto af
ag:
	if de != 0 {
		goto bw
	}
	h = d
	goto d
q:
	de = base.B2i32(0 < aI)
	goto ag
K:
	if au != 0 {
		goto bx
	}
	h = d
	goto d
by:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	au = f3 - f4
	goto K
ab:
	H = m.Env.PyObject_RichCompare(m, d, ac, int32(4))
	a = m.M
	if H != 0 {
		goto bz
	}
	k = d
	j = b
	l = g
	n = f
	s = 1036
	o = e
	p = O
	q = c
	i = t
	goto a
bd:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if as != bx {
		goto bA
	}
	at = int32(uint32(as) >> 3)
bB:
	if at != 0 {
		goto bC
	}
	h = d
	goto d
bA:
	c3 = 3
	by = as & c3
	c4 = bx & c3
	if !(uint32(by) <= uint32(c4)) {
		aI = -1
		goto q
	}
	if !(uint32(c4) <= uint32(by)) {
		aI = 1
		goto q
	}
	c5 = 3
	c6 = int32(uint32(as) >> (uint(c5) % 32))
	c7 = (c6 - int32(uint32(bx)>>(uint(c5)%32))) * (1 - by)
	if c7 != 0 {
		aI = c7
		goto q
	}
	at = c6
	goto bB
bC:
	if at == 1 {
		goto by
	}
	c8 = at << 2
	c9 = 8
	bz = d + c8 + c9
	bA = at
	bB = ac + c8 + c9
bD:
	fW = *(*int32)(unsafe.Add(a, uint32(bz)))
	fX = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = fW - fX
	if uint32(bA) < 2 {
		au = bC
		goto K
	}
	da = -4
	if bC == 0 {
		bz = bz + da
		bA = bA + -1
		bB = bB + da
		goto bD
	}
	au = bC
	goto K
bz:
	fY = m.G9
	if H == fY {
		goto ah
	}
	fZ = m.G10
	if H == fZ {
		goto ah
	}
	f0 = m.G5
	if H != f0 {
		goto bE
	}
ah:
	f1 = m.G9
	bD = base.B2i32(H == f1)
bF:
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	if 0 <= bD {
		de = bD
		goto ag
	}
	k = d
	j = b
	l = g
	n = f
	s = 1036
	o = e
	p = 0
	q = c
	i = t
	goto a
bE:
	f2 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bD = f2
	goto bF
bx:
	if as&2 != 0 {
		goto bG
	}
	dd = au
bH:
	aI = dd
	goto q
bG:
	dd = 0 - au
	goto bH
bw:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G12
	f6 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[248])))
	if df != f5 {
		goto bI
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE&1 == 0 {
		goto bJ
	}
	f7 = m.Env.PyLong_FromLong(m, int32(-9))
	a = m.M
	I = f7
h:
	if I != 0 {
		goto bK
	}
	k = d
	j = b
	l = g
	n = f
	s = 1037
	o = e
	p = O
	q = c
	i = t
	goto a
bL:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dh != 0 {
		goto bM
	}
	dk = dj
bN:
	gg = m.Env.PyLong_FromLong(m, dk+-9)
	a = m.M
	I = gg
	goto h
bI:
	gd = m.G34
	if df != gd {
		goto bO
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ge = m.Env.PyFloat_FromDouble(m, base.F64_add(g7, float64(-9)))
	a = m.M
	I = ge
	goto h
bJ:
	dh = bE & 2
	di = int32(uint32(bE) >> 3)
	if di == 1 {
		goto bL
	}
	if di != 2 {
		goto bP
	}
	g4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eo = g4<<30 | g5
	if dh != 0 {
		goto bQ
	}
	ep = eo
bR:
	f8 = m.Env.PyLong_FromLongLong(m, ep+-9)
	a = m.M
	I = f8
	goto h
bP:
	f9 = m.G12
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+48))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	gc = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, d, dg)
	a = m.M
	I = gc
	goto h
bQ:
	ep = 0 - eo
	goto bR
bO:
	gf = m.Env.PyNumber_InPlaceSubtract(m, d, dg)
	a = m.M
	I = gf
	goto h
bM:
	dk = 0 - dj
	goto bN
bK:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		h = I
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		h = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = I
	goto d
ac:
	goto a4
be:
	gD = m.G5
	gE = m.Env.PyNumber_InPlaceAdd(m, gD, h)
	a = m.M
	x = gE
	goto b
J:
	gq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gq)+48))
	if dw == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto r
	}
	gr = m.G35
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	if gr != dy {
		x = dy
		goto b
	}
	gs = m.G35
	dz = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < dz {
		goto r
	}
	gt = m.G35
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = dA
	if dA != 0 {
		goto r
	}
	gu = m.G35
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 15659
	gv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	gA = m.G15
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+99970, b)
	a = m.M
	goto ac
aj:
	gn = m.G12
	du = *(*int32)(unsafe.Add(a, uint32(gn)+48))
	if du == 0 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		goto J
	}
	gp = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	x = gp
	goto b
bf:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if gm&1 == 0 {
		goto aj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dt + 1
	x = f
	goto b
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dq) {
		goto aj
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dr = gk * (1 - dq&3)
	if dr != 0 {
		goto bS
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
	x = f
	goto b
bS:
	gl = m.Env.PyLong_FromSsize_t(m, dr+do)
	a = m.M
	x = gl
	goto b
W:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	dG = 1039
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[249])))
	ad = Fn1288(m, y, gJ, 10)
	a = m.M
	if ad != 0 {
		goto bT
	}
	k = A
	j = b
	l = B
	n = y
	s = dG
	o = e
	p = 0
	q = c
	i = 0
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bT:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[250])))
	v = Fn1289(m, ad, gL)
	a = m.M
	if v == 0 {
		k = A
		j = b
		l = B
		n = y
		s = dG
		o = e
		p = 0
		q = c
		i = ad
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dH {
		goto al
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dI
	if dI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	gM = m.G9
	if v == gM {
		goto am
	}
	gN = m.G10
	if v == gN {
		goto am
	}
	gO = m.G5
	if v != gO {
		goto bU
	}
am:
	gP = m.G9
	dL = base.B2i32(v == gP)
bV:
	if dL != 0 {
		goto bW
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[251])))
	L = Fn929(m, gR)
	a = m.M
	if L != 0 {
		goto bX
	}
	aR = A
	aS = b
	aT = y
	aU = B
	aV = 1041
	aW = e
	aX = v
	aY = c
	goto m
bU:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dJ <= dK {
		dL = dK
		goto bV
	}
	k = A
	j = b
	l = B
	n = y
	s = 1040
	o = e
	p = v
	q = c
	i = dJ
	goto a
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dS + 1
bY:
	a0 = A
	a1 = b
	a2 = B
	a3 = y
	a4 = E
	a5 = e
	a6 = v
	a7 = c
	goto av
bX:
	gS = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[252])))
	gT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dN == 0 {
		goto bZ
	}
	gU = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, L, dM)
	a = m.M
	ae = gU
b0:
	if ae != 0 {
		goto b1
	}
	aJ = A
	aK = L
	aL = y
	aM = B
	aN = 1041
	aO = e
	aP = v
	aQ = c
	goto O
bZ:
	gV = m.Env.PyObject_GetAttr(m, L, dM)
	a = m.M
	ae = gV
	goto b0
b1:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	av = 0
	Fn983(m, ae, av, av)
	a = m.M
	bG = 1041
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if !(dQ <= 1073741823) {
		k = A
		j = b
		l = B
		n = y
		s = bG
		o = e
		p = v
		q = c
		i = av
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		k = A
		j = b
		l = B
		n = y
		s = bG
		o = e
		p = v
		q = c
		i = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = A
	j = b
	l = B
	n = y
	s = bG
	o = e
	p = v
	q = c
	i = av
	goto a
}
func Fn3196(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, dm, b, dn, aW, do, dp, dq, aX, aY, V, ao, aZ, a0, a1, a2 int32
	var a3, a4, ap, dr, ds, dt, du, aq, a5, ar, a6, dv, a7, as, dw, a8 int32
	var dx, a9, ba, bb, bc, bd, be, bf, at, f, B, bg, bh, au, dy, dz int32
	var w, W, n, dA, dB, bi, bj, dC, bk, bl, av, C, dD, dE, aw, X int32
	var ax, ay, Y, Z, az, aA, aa, aB, dF, dG, bm, bn, ab, dH, ac, bo int32
	var bp, dI, bq, br, aC, ad, bs, dJ, bt, bu, aD, aE, bv, bw, bx, by int32
	var bz, aF, aG, dK, dL, dM, bA, g, dN, bB, dO, bC, o, dP, bD, dQ int32
	var bE, dR, bF, dS, bG, dT, bH, dU, bI, bJ, dV, D, E, bK, bL, bM int32
	var bN, bO, dW, bP, dX, dY, dZ, d0, bQ, F, bR, bS, bT, bU, d1, d2 int32
	var bV, d3, d4, d5, d6, aH, d7, d8, d9, ea, aI, eb, ec, bW, ed, ee int32
	var ef, eg, eh, ei, ej, ae, ek, el, em, en, p, e, bX, eo, ep, eq int32
	var bY, bZ, aJ, er, es, et, eu, aK, ev, ew, ex, ey, aL, ez, eA, eB int32
	var eC, aM, eD, eE, eF, eG, G, aN, eH, eI, b0, eJ, q, b1, b2, b3 int32
	var x, eK, eL, eM, b4, b5, y, eN, eO, eP, b6, b7, b8, b9, af, eQ int32
	var eR, eS, ag, ca, cb, eT, eU, eV, ah, eW, eX, eY, eZ, cc, e0, e1 int32
	var e2, e3, e4, cd, e5, e6, e7, e8, e9, H, fa, fb, fc, fd, r, ce int32
	var fe, cf, ff, fg, fh, cg, ch, I, fi, fj, fk, fl, s, ci, fm, cj int32
	var fn, fo, fp, ck, cl, J, fq, fr, fs, ft, h, cm, fu, fv, aO, cn int32
	var co, fw, fx, fy, cp, cq, K, fz, fA, fB, fC, i, cr, fD, fE, aP int32
	var cs, ct, fF, fG, fH, cu, cv, L, fI, fJ, fK, fL, j, cw, fM, fN int32
	var aQ, cx, cy, fO, fP, fQ, cz, cA, N, fR, fS, fT, fU, k, cB, fV int32
	var fW, aR, cC, cD, fX, fY, fZ, cE, cF, O, f0, f1, f2, f3, t, cG int32
	var f4, cH, f5, f6, f7, cI, cJ, P, f8, f9, ga, gb, u, cK, gc, cL int32
	var gd, ge, gf, cM, cN, Q, gg, gh, gi, gj, v, cO, gk, cP, gl, gm int32
	var gn, cQ, cR, gp, gq, z, cS, gr, gs, cT, cU, cV, cW, gt, gu, R int32
	var S, cX, cY, cZ, c0, c1, A, c2, gv, gw, gx, c3, c4, ai, gy, gz int32
	var gA, c5, aj, ak, c6, c7, c8, gB, gC, gD, aS, aT, c9, da, db, dc int32
	var c, d, al, dd, de, T, U, am, df, dg, gE, dh, gF, gG, aU, di int32
	var an, gH, dj, dk, gI, gJ, gK, gL, gM, gN, dl, aV int32
	_, _, _, _, _, _, _, _, _, _ = dv, fe, fm, fu, fD, fM, fV, f4, gc, gk
	l = 0
	dm = m.G0
	b = dm - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	dn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[253])))
	if aW == l {
		goto J
	}
	if aW == l0 {
		aV = l
		goto j
	}
	do = m.G1
	dp = m.G6
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+97724)
	a = m.M
	aV = -1
j:
	m.G0 = b + 272
	return aV
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
K:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[253]))) = l0
	V = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[254]))) = V
	ao = 0
	if V != 0 {
		goto L
	}
	c = ao
	d = 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		T = c
		U = d
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		T = c
		U = d
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		T = c
		U = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = c
	U = d
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am == 0 {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
g:
	gE = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[253])))
	if dh == 0 {
		goto M
	}
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[254])))
	if T^1|base.B2i32(gG == 0) != 0 {
		an = dh
		goto N
	}
	aU = m.G1
	Fn3208(m, aU+43141, U, aU+2168)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[253])))
	if di == 0 {
		goto c
	}
	an = di
N:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[253]))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
c:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[253])))
	if gN != 0 {
		goto O
	}
	dl = -1
P:
	aV = dl
	goto j
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + 1
Q:
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[255]))) = a1
	if a1 == 0 {
		c = ao
		d = 1
		goto a
	}
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[256]))) = a3
	if a3 == 0 {
		c = ao
		d = 1
		goto a
	}
	a4 = 0
	ap = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[253])))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[255])))
	dt = m.Env.PyObject_SetAttrString(m, dr, ap+80526, ds)
	a = m.M
	if !(a4 <= dt) {
		c = a4
		d = 1
		goto a
	}
	du = m.G7
	aq = *(*int32)(unsafe.Add(a, uint32(du)))
	if aq&-65536 == 51314688 {
		goto R
	}
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aq)>>(uint(a5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar + 43146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 43845
	a6 = b + 64
	dv = m.Env.PyOS_snprintf(m, a6, int32(200), ar+65154, b+a5)
	a = m.M
	a7 = 1
	as = 0
	dw = m.Env.PyErr_WarnEx(m, as, a6, a7)
	a = m.M
	if dw < as {
		c = as
		d = a7
		goto a
	}
R:
	a8 = 0
	dx = m.G1
	a9 = m.Env.PyTuple_New(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[257]))) = a9
	if a9 == 0 {
		c = a8
		d = 1
		goto a
	}
	ba = 0
	bb = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, bb+100125, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[258]))) = bc
	if bc == 0 {
		c = ba
		d = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+100125, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[259]))) = bf
	if bf == 0 {
		c = bd
		d = 1
		goto a
	}
	at = 0
	f = m.Env.PyBytes_FromStringAndSize(m, at, int32(2384))
	a = m.M
	if f == at {
		c = at
		d = 1
		goto a
	}
	B = f + 16
	bg = 0
	bh = bg
	au = bg
S:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+310704+au))))
	w = bh
	W = dz | 65280
	n = au + 1
T:
	if W&1 == 0 {
		goto U
	}
	dA = m.G1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+310704+n))))
	*(*uint8)(unsafe.Add(a, uint32(B+w))) = uint8(dB)
	bi = 1
	Y = w + bi
	Z = n + bi
V:
	if 2384 <= uint32(Y) {
		goto W
	}
	if W&512 == 0 {
		bh = Y
		au = Z
		goto S
	}
	w = Y
	W = int32(uint32(W) >> 1)
	n = Z
	goto T
W:
	if Z != 1912 {
		goto X
	}
	az = 0
	aA = az
	aa = az
	aB = az
Y:
	dF = m.G1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+310176+aa))))
	bm = dG & 63
	bn = 0
	ab = m.Env.PyUnicode_DecodeUTF8(m, B+aA, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if ab == bn {
		ac = ab
		goto k
	}
	if uint32(aB) < 17 {
		ac = ab
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ac = dH
k:
	if ac != 0 {
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	c = 0
	d = 1
	goto a
U:
	bj = n + 2
	dC = m.G1
	bk = dC + 310704 + n
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	av = bl & 255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto aa
	}
	aw = bj
	X = C
	ax = av
m:
	ay = X + 3
	if ay == 0 {
		goto ab
	}
	base.MemoryCopy(m, B+w, B+(w-(ax+X))+-3, ay)
ab:
	Y = ay + w
	Z = aw
	goto V
aa:
	if !(base.I32_extend8_s(C) < 0) {
		aw = bj
		X = C & 31
		ax = C<<2&384 + av
		goto m
	}
	dD = m.G1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+310704+n+2))))
	aw = n + 3
	X = dE
	ax = C<<7&16256 + av
	goto m
n:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = db
	d = dc
	goto a
X:
	gB = m.G1
	gC = m.G6
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+64376)
	a = m.M
	aS = 1
	aT = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		c = aT
		d = aS
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		c = aT
		d = aS
		goto a
	}
	db = aT
	dc = aS
	goto n
ac:
	aC = bq
	ad = -108
ad:
	bs = m.G1
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(bs+310592+ad+108))))
	bt = dJ & 511
	bu = m.Env.PyBytes_FromStringAndSize(m, B+aC, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs+864820+ad+684))) = bu
	if bu != 0 {
		goto ae
	}
	aD = 1
	aE = 0
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		c = aE
		d = aD
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw == 0 {
		db = aE
		dc = aD
		goto n
	}
	c = aE
	d = aD
	goto a
Z:
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(dI+864820+aa+160))) = ac
	bq = aA + bm
	br = aB + 1
	if br != 104 {
		aA = bq
		aa = aa + 4
		aB = br
		goto Y
	}
	goto ac
af:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aF = 160
ag:
	aG = 1
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK+864820+aF)))
	dM = m.Env.PyObject_Hash(m, dL)
	a = m.M
	if dM == -1 {
		goto ah
	}
	bA = aF + 4
	if bA != 684 {
		aF = bA
		goto ag
	}
	g = 0
	dN = m.G1
	bB = m.Env.PyLong_FromLong(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[260]))) = bB
	if bB == g {
		c = g
		d = aG
		goto a
	}
	dO = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[261]))) = bC
	if bC == 0 {
		c = g
		d = aG
		goto a
	}
	o = 1
	dP = m.G1
	bD = m.Env.PyLong_FromLong(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[262]))) = bD
	if bD == 0 {
		c = g
		d = o
		goto a
	}
	dQ = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[263]))) = bE
	if bE == 0 {
		c = g
		d = o
		goto a
	}
	dR = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[264]))) = bF
	if bF == 0 {
		c = g
		d = o
		goto a
	}
	dS = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[265]))) = bG
	if bG == 0 {
		c = g
		d = o
		goto a
	}
	dT = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[266]))) = bH
	if bH == 0 {
		c = g
		d = o
		goto a
	}
	dU = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[267]))) = bI
	if bI == 0 {
		c = g
		d = o
		goto a
	}
	bJ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bJ == 0 {
		goto e
	}
	dV = m.G1
	D = m.Env.PyUnicode_FromStringAndSize(m, dV+90092, int32(9))
	a = m.M
	if D == 0 {
		goto e
	}
	E = m.Env.PyObject_GetItem(m, bJ, D)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto e
	}
	bM = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if bM == -1 {
		goto e
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[268]))) = bM
ai:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto b
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bQ = 1
	F = m.Env.PyTuple_Pack(m, bQ, b)
	a = m.M
	if F == 0 {
		goto aj
	}
	bR = m.G1
	bS = Fn3197(m, 0, bR+700112, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[269]))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		bV = bS
		goto ak
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[269])))
	bV = d2
ak:
	if bV != 0 {
		goto r
	}
aj:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto r
	}
	c = bQ
	d = 1
	goto a
ae:
	bx = ad + 4
	if bx != 0 {
		aC = aC + bt
		ad = bx
		goto ad
	}
	goto af
ah:
	c = 0
	d = aG
	goto a
e:
	bP = 1
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[268]))) = bP
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ai
	}
	c = bP
	d = 1
	goto a
b:
	c8 = 1
	c = c8
	d = c8
	goto a
r:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		goto b
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[270])))
	if d6 == 0 {
		goto am
	}
	aH = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[253])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[271])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[272])))
	ea = m.Env.PyObject_SetAttr(m, d7, d8, d9)
	a = m.M
	if ea < 0 {
		goto b
	}
am:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto b
	}
	eb = m.G1
	ec = m.Env.PyDict_GetItemString(m, aI, eb+43146)
	a = m.M
	if ec != 0 {
		goto an
	}
	bW = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[253])))
	ee = m.Env.PyDict_SetItemString(m, aI, bW+43146, ed)
	a = m.M
	if ee < 0 {
		goto b
	}
an:
	ef = Fn3198(m)
	a = m.M
	if ef < 0 {
		goto b
	}
	eg = Fn3199(m)
	a = m.M
	if eg < 0 {
		goto b
	}
	eh = Fn3200(m)
	a = m.M
	if eh < 0 {
		goto b
	}
	ei = Fn3201(m)
	a = m.M
	if ei < 0 {
		goto b
	}
	ej = Fn3202(m)
	a = m.M
	if ej < 0 {
		goto b
	}
	ae = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	p = Fn3203(m, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	e = 1
	if p == 0 {
		c = e
		d = 5
		goto a
	}
	bX = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[254])))
	ep = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[277])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, p)
	a = m.M
	if 0 <= eq {
		goto ao
	}
	aj = 5
	ak = p
ap:
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		c = e
		d = aj
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		c = e
		d = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = e
	d = aj
	goto a
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aJ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[254])))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[278])))
	et = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[279])))
	eu = m.Env.PyDict_SetItem(m, er, es, et)
	a = m.M
	if !(0 <= eu) {
		c = e
		d = 7
		goto a
	}
	aK = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[254])))
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[280])))
	ex = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[267])))
	ey = m.Env.PyDict_SetItem(m, ev, ew, ex)
	a = m.M
	if !(0 <= ey) {
		c = e
		d = 8
		goto a
	}
	aL = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[254])))
	eA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[281])))
	eB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[282])))
	eC = m.Env.PyDict_SetItem(m, ez, eA, eB)
	a = m.M
	if !(0 <= eC) {
		c = e
		d = 9
		goto a
	}
	aM = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[254])))
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[283])))
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[284])))
	eG = m.Env.PyDict_SetItem(m, eD, eE, eF)
	a = m.M
	if !(0 <= eG) {
		c = e
		d = 10
		goto a
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3204(m, G, b+60, b+52, b+48)
	a = m.M
	aN = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	b0 = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[287])))
	q = Fn3205(m, eJ, b+64, 2)
	a = m.M
	if q == b0 {
		ca = b0
		goto t
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[286])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[285])))
	x = Fn3206(m, q, b3)
	a = m.M
	if x == 0 {
		goto u
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[254])))
	eM = m.Env.PyDict_SetItem(m, eL, b3, x)
	a = m.M
	if eM < 0 {
		ag = x
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	y = Fn3206(m, q, b2)
	a = m.M
	if y == 0 {
		goto u
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[254])))
	eP = m.Env.PyDict_SetItem(m, eO, b2, y)
	a = m.M
	if eP < 0 {
		ag = y
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3195(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3195(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	eS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3195(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
aq:
	H = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[288])))
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[289])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[254])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[290])))
	r = Fn3211(m, H+699968, fa, fb, fc, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	ce = 19
	if r == 0 {
		c = e
		d = ce
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	cf = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[254])))
	fg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[288])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, r)
	a = m.M
	if fh < 0 {
		c = e
		d = ce
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	I = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[291])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[289])))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[254])))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[292])))
	s = Fn3211(m, I+699984, fi, fj, fk, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	ci = 34
	if s == 0 {
		c = e
		d = ci
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cj = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[254])))
	fo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[291])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, s)
	a = m.M
	if fp < 0 {
		c = e
		d = ci
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	J = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[273])))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[289])))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[254])))
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[293])))
	h = Fn3211(m, J+700000, fq, fr, fs, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	cm = 42
	if h == 0 {
		c = e
		d = cm
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	fv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = aO
	cn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cn + 1
ar:
	co = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[254])))
	fx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[273])))
	fy = m.Env.PyDict_SetItem(m, fw, fx, h)
	a = m.M
	if fy < 0 {
		c = e
		d = cm
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	K = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[275])))
	fA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[289])))
	fB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[254])))
	fC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	i = Fn3211(m, K+700016, fz, fA, fB, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	cr = 101
	if i == 0 {
		c = e
		d = cr
		goto a
	}
	fD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	fE = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aP
	cs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cs + 1
as:
	ct = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[254])))
	fG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[275])))
	fH = m.Env.PyDict_SetItem(m, fF, fG, i)
	a = m.M
	if fH < 0 {
		c = e
		d = cr
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	L = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[289])))
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[297])))
	j = Fn3211(m, L+700032, fI, fJ, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	cw = 112
	if j == 0 {
		c = e
		d = cw
		goto a
	}
	fM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	fN = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aQ
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cx {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cx + 1
at:
	cy = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[254])))
	fP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[274])))
	fQ = m.Env.PyDict_SetItem(m, fO, fP, j)
	a = m.M
	if fQ < 0 {
		c = e
		d = cw
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	N = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[276])))
	fS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[289])))
	fT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[254])))
	fU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[298])))
	k = Fn3211(m, N+700048, fR, fS, fT, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	cB = 153
	if k == 0 {
		c = e
		d = cB
		goto a
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	fW = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aR
	cC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cC + 1
au:
	cD = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[254])))
	fY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[276])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, k)
	a = m.M
	if fZ < 0 {
		c = e
		d = cB
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	O = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[299])))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[289])))
	f2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[254])))
	f3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[300])))
	t = Fn3211(m, O+700064, f0, f1, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	cG = 165
	if t == 0 {
		c = e
		d = cG
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cH = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[254])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[299])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, t)
	a = m.M
	if f7 < 0 {
		c = e
		d = cG
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	P = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[301])))
	f9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[289])))
	ga = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[254])))
	gb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[302])))
	u = Fn3211(m, P+700080, f8, f9, ga, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cK = 170
	if u == 0 {
		c = e
		d = cK
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	cL = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[254])))
	ge = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[301])))
	gf = m.Env.PyDict_SetItem(m, gd, ge, u)
	a = m.M
	if gf < 0 {
		c = e
		d = cK
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	Q = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	gh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289])))
	gi = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[254])))
	gj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[304])))
	v = Fn3211(m, Q+700096, gg, gh, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	cO = 188
	if v == 0 {
		c = e
		d = cO
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cP = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[254])))
	gm = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[303])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, v)
	a = m.M
	if gn < 0 {
		c = e
		d = cO
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[271])))
	z = Fn3212(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	cS = 234
	if z == 0 {
		c = e
		d = cS
		goto a
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[272])))
	cT = Fn3213(m, z, gs)
	a = m.M
	if cT < 0 {
		c = e
		d = cS
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cW
	if cT == cW {
		goto f
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[303])))
	R = Fn3212(m, gu)
	a = m.M
	if R != 0 {
		goto av
	}
	T = 1
	U = 235
	goto d
i:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3210(m, G, gy, gz, gA)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c5 == 0 {
		c = e
		d = ai
		goto a
	}
	aj = ai
	ak = c5
	goto ap
t:
	Fn3195(m, q)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	Fn3195(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	eT = m.G3
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = Fn3207(m, G, eU)
	a = m.M
	if eV != 0 {
		goto aw
	}
	ai = 13
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	ca = ag
	goto t
u:
	ag = 0
	goto h
aw:
	ah = m.G1
	Fn3208(m, ah+43146, 13, ah+2168)
	a = m.M
	Fn3209(m, G, b+56, b+44, b+40)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[254])))
	eX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[285])))
	eY = m.G5
	eZ = m.Env.PyDict_SetItem(m, eW, eX, eY)
	a = m.M
	if !(0 <= eZ) {
		ai = 15
		goto i
	}
	cc = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[254])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[286])))
	e2 = m.G5
	e3 = m.Env.PyDict_SetItem(m, e0, e1, e2)
	a = m.M
	if !(0 <= e3) {
		ai = 16
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3195(m, e4)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3195(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3195(m, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3210(m, G, e7, e8, e9)
	a = m.M
	goto aq
f:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A == 0 {
		goto b
	}
	c2 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[254])))
	gw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[305])))
	gx = m.Env.PyDict_SetItem(m, gv, gw, A)
	a = m.M
	if gx < 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
av:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = Fn3214(m, R, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	cX = 0
	Fn3195(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	if S == 0 {
		c = 1
		d = 235
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
M:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		goto c
	}
	gJ = m.G1
	gK = m.G3
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetString(m, gL, gJ+43141)
	a = m.M
	goto c
O:
	dl = 0
	goto P
}
func Fn3312(m *base.Module) int32 {
	a := m.M
	var aQ, b, V, c, L, aR, aS, aT, aU, aV, W, F, aW, aX, aY, aZ int32
	var a0, a1, X, q, a2, a3, a4, a5, a6, a7, a8, a9, ba, Y, N, bb int32
	var bc, bd, be, bf, Z, n, bg, bh, bi, bj, bk, aa, bl, bm, bn, bo int32
	var ab, O, bp, bq, br, bs, bt, ac, G, bu, bv, bw, bx, by, bz, ad int32
	var P, bA, bB, bC, bD, bE, ae, y, bF, bG, bH, bI, bJ, bK, bL, af int32
	var s, bM, bN, bO, bP, bQ, bR, bS, bT, ag, k, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, ah, H, b6, b7, b8, b9, ca, cb, ai int32
	var j, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aj, z int32
	var cp, cq, cr, cs, ct, cu, cv, ak, I, cw, cx, cy, cz, cA, cB, al int32
	var r, cC, cD, cE, cF, cG, cH, cI, cJ, cK, am, e, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var an, i, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ao, dg, dh int32
	var di, dj, ap, A, dk, dl, dm, dn, do, dp, dq, aq, o, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, ar, p, dB, dC, dD, dE, dF, dG, dH int32
	var dI, as, l, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, at, B int32
	var dU, dV, dW, dX, dY, dZ, d0, au, J, d1, d2, d3, d4, d5, d6, av int32
	var g, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, aw, f, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, ax, t, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, ay, C, eP, eQ, eR, eS, eT, eU, eV, az, u, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, aA, d, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aB, Q int32
	var fs, ft, fu, fv, fw, aC, v, fx, fy, fz, fA, fB, fC, fD, fE, aD int32
	var K, fF, fG, fH, fI, fJ, fK, aE, D, fL, fM, fN, fO, fP, fQ, fR int32
	var aF, E, fS, fT, fU, fV, fW, fX, fY, aG, h, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, aH, R, gf, gg, gh int32
	var gi, gj, aI, w, gk, gl, gm, gn, gp, gq, gr, aJ, x, gs, gt, gu int32
	var gv, gw, gx, gy, gz, aK, aL, aM, T, aN, U, aO, aP, S int32
	var gA, gB, gC, gD, gE, gF int64
	aQ = m.G0
	b = aQ - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	L = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[308])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[309])))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[310])))
	W = Fn3335(m, b+156, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[311]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[308])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[314])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[315])))
	X = Fn3335(m, b+152, b+160, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[316]))) = X
	if X == 0 {
		goto a
	}
	q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[308])))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[321])))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[322])))
	Y = Fn3335(m, b+148, b+160, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323]))) = Y
	if Y == 0 {
		goto a
	}
	N = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[308])))
	be = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[325])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[326])))
	Z = Fn3335(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[327]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[332])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[333])))
	ab = Fn3335(m, b+140, b+160, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[334]))) = ab
	if ab == 0 {
		goto a
	}
	O = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[308])))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[336])))
	bt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[337])))
	ac = Fn3335(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[338]))) = ac
	if ac == 0 {
		goto a
	}
	G = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[308])))
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[340])))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[341])))
	ad = Fn3335(m, b+132, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[342]))) = ad
	if ad == 0 {
		goto a
	}
	P = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[308])))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[344])))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[345])))
	ae = Fn3335(m, b+128, b+160, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[346]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[308])))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[350])))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[351])))
	af = Fn3335(m, b+124, b+160, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[352]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308])))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[357])))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[358])))
	ag = Fn3335(m, b+120, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[359]))) = ag
	if ag == 0 {
		goto a
	}
	k = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[365])))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[366])))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	ah = Fn3335(m, b+116, b+160, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[368]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[308])))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[370])))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[371])))
	ai = Fn3335(m, b+112, b+160, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[372]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[381])))
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	aj = Fn3335(m, b+108, b+160, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[383]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[308])))
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[386])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[387])))
	ak = Fn3335(m, b+104, b+160, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[388]))) = ak
	if ak == 0 {
		goto a
	}
	I = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[308])))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[391])))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[392])))
	al = Fn3335(m, b+100, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[393]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[308])))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[398])))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[399])))
	am = Fn3335(m, b+96, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[400]))) = am
	if am == 0 {
		goto a
	}
	e = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cZ
	gA = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = gA
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[412])))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	an = Fn3335(m, b+92, b+160, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[415]))) = an
	if an == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = df
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[421])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[422])))
	ap = Fn3335(m, b+88, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[423]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[308])))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[425])))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[426])))
	aq = Fn3335(m, b+84, b+160, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[427]))) = aq
	if aq == 0 {
		goto a
	}
	o = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	dz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[433])))
	dA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[434])))
	ar = Fn3335(m, b+80, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[435]))) = ar
	if ar == 0 {
		goto a
	}
	p = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dE
	gB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308])))
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[441])))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[442])))
	as = Fn3335(m, b+76, b+160, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[443]))) = as
	if as == 0 {
		goto a
	}
	l = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[308])))
	dR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[446])))
	dS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[447])))
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dT
	at = Fn3335(m, b+72, b+160, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[449]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[308])))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[451])))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[452])))
	au = Fn3335(m, b+68, b+160, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[453]))) = au
	if au == 0 {
		goto a
	}
	J = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[308])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[456])))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[457])))
	av = Fn3335(m, b+64, b+160, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[458]))) = av
	if av == 0 {
		goto a
	}
	g = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[467])))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[468])))
	aw = Fn3335(m, b+60, b+160, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[469]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ev
	gD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = gD
	ew = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[478])))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[479])))
	ax = Fn3335(m, b+56, b+160, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[480]))) = ax
	if ax == 0 {
		goto a
	}
	t = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[308])))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[483])))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[484])))
	ay = Fn3335(m, b+52, b+160, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[485]))) = ay
	if ay == 0 {
		goto a
	}
	C = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[308])))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[487])))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[488])))
	az = Fn3335(m, b+48, b+160, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[489]))) = az
	if az == 0 {
		goto a
	}
	u = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[308])))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[491])))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[492])))
	aA = Fn3335(m, b+44, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[493]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[501])))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[502])))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
	aB = Fn3335(m, b+40, b+160, fq, fp, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[504]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[308])))
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[361])))
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[506])))
	aC = Fn3335(m, b+36, b+160, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[507]))) = aC
	if aC == 0 {
		goto a
	}
	v = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[308])))
	fD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[510])))
	fE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[511])))
	aD = Fn3335(m, b+32, b+160, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[512]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[308])))
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[514])))
	aE = Fn3335(m, b+28, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[515]))) = aE
	if aE == 0 {
		goto a
	}
	D = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[308])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[321])))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[519])))
	aF = Fn3335(m, b+24, b+160, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[520]))) = aF
	if aF == 0 {
		goto a
	}
	E = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[308])))
	fX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[522])))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[523])))
	aG = Fn3335(m, b+20, b+160, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[524]))) = aG
	if aG == 0 {
		goto a
	}
	h = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ga
	gE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gE
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[534])))
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[535])))
	aH = Fn3335(m, b+16, b+160, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[536]))) = aH
	if aH == 0 {
		goto a
	}
	R = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[308])))
	gi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[539])))
	gj = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[540])))
	aI = Fn3335(m, b+12, b+160, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[541]))) = aI
	if aI == 0 {
		goto a
	}
	w = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	gk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[308])))
	gq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[546])))
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[547])))
	aJ = Fn3335(m, b+8, b+160, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[548]))) = aJ
	if aJ == 0 {
		goto a
	}
	x = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[308])))
	gy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[552])))
	gz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[553])))
	aK = Fn3335(m, b+4, b+160, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[554]))) = aK
	if aK == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		S = 0
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	T = 0
	if aM == T {
		aP = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aP
	goto b
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		S = V
		goto b
	}
	U = -1
	aO = aN + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		S = U
		goto b
	}
	aP = U
	goto c
}
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, eN, b, bE, a6, a7, bF, a8, bG, a9, bH, eO, bI, eP, bJ, eQ int32
	var at, bK, ba, bL, eR, au, bM, bb, eS, av, eT, eU, eV, aw, bN, bO int32
	var ax, bP, bQ, ay, bR, bc, bd, be, bS, eW, az, bT, bf, eX, aA, bU int32
	var aB, aC, eY, bV, j, eZ, bW, e0, J, e1, bX, bY, bZ, e2, e3, e4 int32
	var aD, b0, b1, aE, b2, b3, b4, e5, c, e6, b5, e7, b6, e8, e9, V int32
	var bg, fa, b7, fb, b8, fc, fd, fe, ff, b9, ca, cb, fg, cc, fh, fi int32
	var W, X, cd, ce, bh, bi, cf, cg, C, t, aF, aG, ch, K, ci, cj int32
	var ck, cl, fj, cm, cn, fk, bj, fl, Y, co, cp, fm, fn, fo, fp, fq int32
	var cq, D, fr, cr, d, cs, ct, cu, cv, cw, cx, fs, bk, ft, Z, cy int32
	var cz, fu, fv, fw, fx, fy, cA, n, cB, fz, bl, fA, aa, cC, cD, fB int32
	var fC, fD, fE, fF, cE, k, cF, fG, fH, ab, ac, cG, cH, bm, bn, cI int32
	var cJ, E, u, aH, aI, cK, l, cL, cM, cN, cO, fI, bo, ad, cP, fJ int32
	var fK, fL, fM, bp, fN, fO, fP, fQ, cQ, fR, L, fS, cR, cS, fT, fU int32
	var bq, br, cT, cU, cV, cW, N, cX, cY, ae, o, cZ, c0, c1, c2, c3 int32
	var c4, fV, bs, fW, bt, fX, fY, fZ, f0, f1, f2, f3, F, f4, c5, c6 int32
	var f5, f6, bu, bv, c7, c8, c9, da, O, db, af, dc, e, dd, de, df int32
	var dg, dh, di, f7, dj, f8, bw, f9, ag, dk, dl, ga, gb, gc, gd, ge int32
	var dm, p, gf, gg, bx, by, dn, do, dp, dq, P, ah, dr, ds, G, dt int32
	var du, dv, dw, gh, aJ, dx, q, aK, dy, gi, dz, gj, dA, gk, dB, gl int32
	var bz, gm, ai, dC, dD, gn, gp, gq, dE, gr, dF, gs, gt, r, gu, gv int32
	var bA, bB, dG, dH, dI, dJ, aj, Q, dK, dL, R, dM, dN, dO, dP, dQ int32
	var H, dR, dS, gw, dT, gx, dU, gy, gz, dV, dW, dX, dY, s, v, w int32
	var S, dZ, aL, d0, d1, d2, d3, d4, d5, d6, d7, bC, d8, d9, ea, eb int32
	var ec, ak, al, am, an, ao, ed, bD, f, g, h, i, ee, ef, aM, eg int32
	var eh, ei, ej, ek, el, em, aN, aO, ap, aP, aQ, T, aR, aS, U, en int32
	var eo, ep, eq, er, es, aT, aU, aV, aW, aX, aY, et, eu, aZ, a0, a1 int32
	var I, a2, ev, ew, ex, x, y, z, A, ey, ez, eA, eB, eC, eD, eE int32
	var eF, B, a3, eG, eH, a4, eI, eJ, a5, eK, eL, aq int32
	var gA, gB int64
	var gC, eM, ar, gD, gE float64
	_, _, _ = eV, e1, e4
	as = 0
	eN = m.G0
	b = eN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = m.G1
	gA = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gB
	if l3 == as {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto k
	}
	if a6 == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 13572
	e1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	bX = J + 4790
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 1 {
		goto az
	}
	bY = 3
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	if l2 < 1 {
		goto aB
	}
	bZ = J + 20997
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, J+99579, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	b4 = m.G1
	Fn3334(m, b4+13558, 557, b4+2103)
	a = m.M
	aq = 0
e:
	m.G0 = b + 96
	return aq
I:
	if c == 0 {
		goto aD
	}
	e6 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[559])))
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b6 == 0 {
		goto aE
	}
	e8 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, j, b5)
	a = m.M
	V = e8
aF:
	if V != 0 {
		goto aG
	}
	bg = 0
	f = bg
	g = bg
	h = 585
	i = bg
a:
	ee = m.G1
	Fn3334(m, ee+13558, h, ee+2103)
	a = m.M
	x = f
	y = g
	z = 0
	A = i
f:
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto J
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if x == 0 {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eA {
		goto n
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eB
	if eB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eC {
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eD
	if eD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if y == 0 {
		B = z
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		B = z
		goto g
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eF
	if eF != 0 {
		B = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	B = z
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 == 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eG {
		goto p
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eH
	if eH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a4 == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		aq = B
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eK {
		aq = B
		goto e
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eL
	if eL != 0 {
		aq = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aq = B
	goto e
aH:
	e5 = m.Env.PyObject_GetAttr(m, j, bV)
	a = m.M
	c = e5
	goto I
h:
	eY = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[361])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if bW == 0 {
		goto aH
	}
	e0 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, j, bV)
	a = m.M
	c = e0
	goto I
E:
	switch l2 + -1 {
	case 0:
		bc = as
		bd = 0
		goto K
	case 1:
		bQ = as
		goto L
	case 2:
		goto aI
	default:
		goto aw
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bO
	if bO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
F:
	eO = m.G1
	bI = 0
	eP = Fn3419(m, l3, l1+l2<<2, b+64, b+80, l2, a6, eO+13572, bI)
	a = m.M
	if eP < bI {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bJ != 0 {
		ba = bJ
		goto aJ
	}
	eQ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[557])))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	ba = at
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bL != 0 {
		bb = bL
		goto aL
	}
	eR = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[558])))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bM + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	bb = au
aL:
	if l2 != 0 {
		aB = bb
		aC = ba
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eS != 0 {
		aB = bb
		aC = ba
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 13572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 100125
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, av+99579, b+32)
	a = m.M
	goto k
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bH + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	goto F
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	goto G
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bF + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	goto H
K:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	if bd != 0 {
		bf = bd
		goto aR
	}
	eW = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[557])))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	bf = az
aR:
	if bc != 0 {
		aB = bc
		aC = bf
		goto h
	}
	eX = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[558])))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = aA
	aC = bf
	goto h
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bR + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	bc = bQ
	bd = ay
	goto K
aI:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	bQ = ax
	goto L
ax:
	bX = J + 5543
	goto ay
az:
	bY = 1
	goto aA
aB:
	bZ = J + 100125
	goto aC
i:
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
	ex = m.G1
	Fn3334(m, ex+13558, a2, ex+2103)
	a = m.M
	x = aZ
	y = a0
	z = 0
	A = a1
	goto f
M:
	et = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < et {
		aZ = aT
		a0 = aU
		a1 = aV
		I = aW
		a2 = aX
		goto i
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eu
	if eu != 0 {
		aZ = aT
		a0 = aU
		a1 = aV
		I = aW
		a2 = aX
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aZ = aT
	a0 = aU
	a1 = aV
	I = aW
	a2 = aX
	goto i
s:
	en = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < en {
		goto N
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eo
	if eo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	if T == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < er {
		goto u
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = es
	if es != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if aS == 0 {
		aZ = aN
		a0 = aO
		a1 = aP
		I = aQ
		a2 = aR
		goto i
	}
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
	aY = aS
	goto M
O:
	em = 0
	aN = eg
	aO = em
	ap = K
	aP = em
	aQ = eh
	T = ei
	aR = ej
	aS = ek
	U = el
	goto s
P:
	aM = 0
	eg = ef
	eh = aM
	ei = aM
	ej = 588
	ek = aM
	el = aM
	goto O
v:
	f = bD
	g = 0
	h = 589
	i = d
	goto a
b:
	ed = 0
	aN = ak
	aO = ed
	ap = n
	aP = d
	aQ = al
	T = ed
	aR = am
	aS = an
	U = ao
	goto s
Q:
	ec = 0
	ak = d9
	al = ea
	am = eb
	an = ec
	ao = ec
	goto b
R:
	d9 = d8
	ea = 0
	eb = 589
	goto Q
S:
	bC = 0
	aN = d2
	aO = d3
	ap = d4
	aP = d5
	aQ = d6
	T = bC
	aR = d7
	aS = bC
	U = bC
	goto s
j:
	S = Fn3460(m, s, aB, 0)
	a = m.M
	if S != 0 {
		goto aW
	}
	f = s
	g = v
	h = 593
	i = w
	goto a
T:
	fS = m.G5
	if L == 0 {
		ak = fS
		al = l
		am = ad
		an = k
		ao = bo
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fU = m.G23
	if fT == fU {
		goto aX
	}
	N = 0
	cX = b + 68
	cY = -2147483647
	ae = k
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	o = Fn3320(m, ae, cX, cY)
	a = m.M
	if N == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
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
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	fV = m.G5
	bs = 0
	if o == bs {
		d9 = fV
		ea = bs
		eb = ad
		goto Q
	}
	fW = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[562])))
	fX = m.G5
	if bt == fX {
		goto aZ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fZ = m.G34
	if fY != fZ {
		goto a0
	}
	gD = *(*float64)(unsafe.Add(a, uint32(o)+8))
	gE = *(*float64)(unsafe.Add(a, uint32(bt)+8))
	f0 = m.Env.PyFloat_FromDouble(m, base.F64_mul(gD, gE))
	a = m.M
	F = f0
X:
	f4 = m.G5
	if F != 0 {
		goto a1
	}
	ak = f4
	al = bs
	am = ad
	an = 0
	ao = o
	goto b
c:
	fR = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), ar))
	a = m.M
	L = fR
	goto T
aD:
	cQ = m.G1
	Fn3334(m, cQ+13558, 584, cQ+2103)
	a = m.M
	B = 0
	goto g
aE:
	e9 = m.Env.PyObject_GetAttr(m, j, b5)
	a = m.M
	V = e9
	goto aF
aG:
	fa = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[559])))
	fb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fb)+76))
	if b8 == 0 {
		goto a2
	}
	fc = m.G5
	fd = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, j, b7, fc)
	a = m.M
	b9 = fd
a3:
	ca = 0
	if ca <= b9 {
		goto a4
	}
	f = V
	g = ca
	h = 586
	i = 0
	goto a
a2:
	fe = m.G5
	ff = m.Env.PyObject_SetAttr(m, j, b7, fe)
	a = m.M
	b9 = ff
	goto a3
a4:
	cb = 0
	fg = m.G5
	if V != fg {
		s = V
		v = cb
		w = cb
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G23
	if fh == fi {
		goto a6
	}
	C = c
	t = 0
	aF = -2147483648
	aG = b + 68
x:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	K = Fn3320(m, C, aG, aF)
	a = m.M
	if t == ch {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	fj = m.G5
	if K != 0 {
		goto a7
	}
	cm = 0
	f = fj
	g = cm
	h = 588
	i = cm
	goto a
a6:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cd + 1
a8:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ce + 1
a9:
	bh = 1
	bi = b + 64
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		C = W
		t = X
		aF = bh
		aG = bi
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		C = W
		t = X
		aF = bh
		aG = bi
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = W
	t = X
	aF = bh
	aG = bi
	goto x
a7:
	cn = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[560])))
	bj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[561])))
	fl = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bj, fl)
	a = m.M
	if Y == 0 {
		goto ba
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		D = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = co + 1
	D = Y
Z:
	fr = m.G5
	cr = 0
	d = Fn3460(m, K, D, cr)
	a = m.M
	if d != 0 {
		goto bb
	}
	cs = 0
	eg = fr
	eh = cr
	ei = D
	ej = 588
	ek = cs
	el = cs
	goto O
ba:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bc
	}
	fm = m.G18
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.G5
	fp = m.Env.PyErr_GivenExceptionMatches(m, cp, fn)
	a = m.M
	if fp == 0 {
		ef = fo
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	fq = m.G5
	cq = Fn3337(m, bj)
	a = m.M
	if cq == 0 {
		ef = fq
		goto P
	}
	D = cq
	goto Z
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	cx = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[560])))
	bk = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[563])))
	ft = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bk, ft)
	a = m.M
	if Z == 0 {
		goto bd
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		n = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy + 1
	n = Z
ac:
	cB = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[560])))
	bl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[564])))
	fA = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bl, fA)
	a = m.M
	if aa == 0 {
		goto be
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		k = aa
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cC + 1
	k = aa
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
bf:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = m.G23
	if fG == fH {
		goto bg
	}
	E = c
	u = 0
	aH = b + 68
	aI = -2147483648
z:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	l = Fn3320(m, E, aH, aI)
	a = m.M
	if u == cK {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	fI = m.G5
	bo = 0
	ad = 589
	if l != 0 {
		goto bh
	}
	ak = fI
	al = 0
	am = ad
	an = k
	ao = bo
	goto b
bd:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bi
	}
	fu = m.G18
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.G5
	fx = m.Env.PyErr_GivenExceptionMatches(m, cz, fv)
	a = m.M
	if fx == 0 {
		bD = fw
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	fy = m.G5
	cA = Fn3337(m, bk)
	a = m.M
	if cA == 0 {
		bD = fy
		goto v
	}
	n = cA
	goto ac
be:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bj
	}
	fB = m.G18
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.G5
	fE = m.Env.PyErr_GivenExceptionMatches(m, cD, fC)
	a = m.M
	if fE == 0 {
		d8 = fD
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	fF = m.G5
	cE = Fn3337(m, bl)
	a = m.M
	if cE == 0 {
		d8 = fF
		goto R
	}
	k = cE
	goto ad
bg:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
bk:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH + 1
bl:
	bm = 1
	bn = b + 64
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		E = ab
		u = ac
		aH = bn
		aI = bm
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		E = ab
		u = ac
		aH = bn
		aI = bm
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = ab
	u = ac
	aH = bn
	aI = bm
	goto z
bh:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fJ = m.G34
	fK = m.G1
	if cP == fJ {
		gC = *(*float64)(unsafe.Add(a, uint32(l)+8))
		ar = gC
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[558])))
	fM = m.G12
	if cP != fM {
		goto bm
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bp&1 != 0 {
		ar = float64(0)
		goto c
	}
	if 15 < uint32(bp) {
		goto bn
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ar = base.F64_convert_i32_s(fN * (1 - bp&2))
	goto c
bm:
	fQ = m.Env.PyNumber_Subtract(m, fL, l)
	a = m.M
	L = fQ
	goto T
bn:
	eM = m.Env.PyLong_AsDouble(m, l)
	a = m.M
	if base.F64_ne(eM, float64(-1)) != 0 {
		ar = eM
		goto c
	}
	fO = m.G5
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		ar = float64(-1)
		goto c
	}
	ak = fO
	al = l
	am = ad
	an = k
	ao = bo
	goto b
aX:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	br = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cT + 1
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cU + 1
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	N = br
	cX = b + 64
	cY = 2
	ae = bq
	goto aY
aZ:
	f2 = m.G5
	f3 = m.Env.PyNumber_Multiply(m, f2, o)
	a = m.M
	F = f3
	goto X
a0:
	f1 = Fn3462(m, bt, o, 0)
	a = m.M
	F = f1
	goto X
a1:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G23
	if f5 == f6 {
		goto bq
	}
	O = 0
	db = b + 68
	af = n
	dc = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	e = Fn3320(m, af, db, dc)
	a = m.M
	if O == 0 {
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dd {
		goto B
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = de
	if de != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dh {
		goto ai
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = di
	if di != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	f7 = m.G5
	if e == 0 {
		bD = f7
		goto v
	}
	dj = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[560])))
	bw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[565])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bw, f9)
	a = m.M
	if ag == 0 {
		goto bs
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		p = ag
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	p = ag
aj:
	gf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gg = m.G23
	if gf == gg {
		goto bt
	}
	P = 0
	ah = p
	dr = b + 68
	ds = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	G = Fn3320(m, ah, dr, ds)
	a = m.M
	if P == 0 {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto C
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	gh = m.G5
	aJ = 590
	if G == 0 {
		f = gh
		g = e
		h = aJ
		i = d
		goto a
	}
	dx = 0
	q = Fn3460(m, G, e, dx)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if q == dx {
		goto bv
	}
	if 1073741823 < aK {
		goto al
	}
	dy = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	gi = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < dz {
		goto am
	}
	gj = m.G5
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = dA
	if dA != 0 {
		goto am
	}
	gk = m.G5
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
am:
	dB = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[560])))
	bz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[566])))
	gm = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bz, gm)
	a = m.M
	if ai == 0 {
		goto bw
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		r = ai
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dC + 1
	r = ai
an:
	gu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gv = m.G23
	if gu == gv {
		goto bx
	}
	aj = r
	Q = 0
	dK = b + 68
	dL = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = Fn3320(m, aj, dK, dL)
	a = m.M
	if Q == 0 {
		goto D
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto D
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	dO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dO {
		goto ao
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	if R != 0 {
		goto bz
	}
	f = q
	g = e
	h = 591
	i = d
	goto a
bq:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c7 + 1
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c8 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c8 + 1
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	O = bv
	db = b + 64
	af = bu
	dc = 2
	goto br
bs:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto aq
	}
	ga = m.G18
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.G5
	gd = m.Env.PyErr_GivenExceptionMatches(m, dl, gb)
	a = m.M
	if gd != 0 {
		goto bC
	}
	f = gc
	g = e
	h = 590
	i = d
	goto a
aq:
	ge = m.G5
	dm = Fn3337(m, bw)
	a = m.M
	if dm != 0 {
		p = dm
		goto aj
	}
	f = ge
	g = e
	h = 590
	i = d
	goto a
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dn + 1
bD:
	do = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < do {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = do + 1
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto ar
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	P = by
	ah = bx
	dr = b + 64
	ds = 2
	goto bu
bv:
	gr = m.G5
	if 1073741823 < aK {
		f = gr
		g = e
		h = aJ
		i = d
		goto a
	}
	dF = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	gs = m.G5
	if dF != 0 {
		f = gs
		g = e
		h = aJ
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	gt = m.G5
	f = gt
	g = e
	h = aJ
	i = d
	goto a
bw:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto as
	}
	gn = m.G18
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, dD, gp)
	a = m.M
	if gq != 0 {
		goto bF
	}
	f = q
	g = e
	h = 591
	i = d
	goto a
as:
	dE = Fn3337(m, bz)
	a = m.M
	if dE != 0 {
		r = dE
		goto an
	}
	f = q
	g = e
	h = 591
	i = d
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bx:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dG {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dG + 1
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dH {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dH + 1
bH:
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	aj = bA
	Q = bB
	dK = b + 64
	dL = 2
	goto by
bz:
	dQ = 0
	H = Fn3460(m, R, e, dQ)
	a = m.M
	if H == 0 {
		aT = q
		aU = e
		aV = d
		aW = dQ
		aX = 591
		aY = R
		goto M
	}
	dR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	gw = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[559])))
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gx)+76))
	if dU == 0 {
		goto bI
	}
	gy = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, j, dT, H)
	a = m.M
	dV = gy
bJ:
	dW = 0
	if dW <= dV {
		goto bK
	}
	d2 = q
	d3 = e
	d4 = H
	d5 = d
	d6 = dW
	d7 = 591
	goto S
bI:
	gz = m.Env.PyObject_SetAttr(m, j, dT, H)
	a = m.M
	dV = gz
	goto bJ
bK:
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		s = q
		v = e
		w = d
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dY
	if dY != 0 {
		s = q
		v = e
		w = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	s = q
	v = e
	w = d
	goto j
aW:
	dZ = 0
	aL = Fn3431(m, aC, S, dZ)
	a = m.M
	if aL == 0 {
		d2 = s
		d3 = v
		d4 = S
		d5 = w
		d6 = dZ
		d7 = 593
		goto S
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		x = s
		y = v
		z = aL
		A = w
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		x = s
		y = v
		z = aL
		A = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = s
	y = v
	z = aL
	A = w
	goto f
}
func Fn4327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d5, b, au, av, aw, a4, ax, a5, ay, a6, d6, a7, d7, a8, d8 int32
	var a9, d9, ba, az, bb, ea, bc, eb, bd, aA, be, ec, bf, ed, bg, aB int32
	var bh, ee, bi, ef, bj, aC, eg, ab, eh, ei, ej, ac, bk, bl, ad, bm int32
	var bn, ae, bo, aD, aE, aF, bp, ek, bq, el, br, bs, em, bt, en, bu int32
	var bv, eo, bw, ep, eq, er, bx, es, by, et, c, h, aG, aH, bz, bA int32
	var eu, aI, ev, I, bB, u, ew, bC, bD, bE, ex, ey, ez, af, bF, bG int32
	var ag, bH, bI, ah, bJ, bK, ai, bL, bM, bN, bO, eA, eB, eC, bP, k int32
	var eD, bQ, eE, bR, eF, eG, l, aJ, bS, bT, eH, eI, aK, aL, bU, bV int32
	var bW, bX, bY, v, J, bZ, eJ, eK, b0, aj, b1, b2, b3, b4, b5, b6 int32
	var eL, eM, aM, eN, eO, b7, eP, eQ, K, L, b8, b9, ca, N, cb, cc int32
	var eR, eS, aN, cd, eT, eU, ak, eV, ce, eW, cf, eX, eY, eZ, cg, e0 int32
	var aO, e1, O, ch, ci, e2, e3, e4, cj, n, e5, e6, aP, aQ, ck, cl int32
	var cm, cn, w, P, co, cp, cq, aR, cr, cs, ct, cu, cv, cw, e7, e8 int32
	var x, cx, e9, fa, q, cy, cz, aS, fb, cA, fc, fd, cB, fe, ff, fg int32
	var fh, fi, cC, fj, fk, Q, cD, cE, fl, aT, cF, fm, cG, cH, cI, g int32
	var fn, fo, aU, cJ, fp, fq, al, fr, cK, fs, cL, ft, fu, fv, cM, fw int32
	var aV, fx, R, cN, cO, fy, fz, fA, cP, o, fB, fC, aW, aX, cQ, cR int32
	var cS, cT, cU, S, y, cV, cW, aY, cX, cY, cZ, c0, c1, c2, fD, fE int32
	var z, c3, fF, fG, r, c4, c5, aZ, fH, c6, fI, fJ, c7, fK, fL, fM int32
	var fN, fO, c8, fP, fQ, T, c9, da, fR, a0, db, fS, dc, dd, de, i int32
	var df, fT, a1, fU, U, dg, dh, fV, fW, fX, di, j, fY, dj, fZ, dk int32
	var f0, f1, p, am, dl, f2, f3, a2, a3, dm, dn, do, dp, A, s, dq int32
	var dr, f4, t, ds, an, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, ao, dH, dI, dJ, dK, dL, B, C, D, E, dM, dN, V int32
	var W, X, Y, dO, d, e, f, dP, F, G, H, dQ, dR, dS, dT, ap int32
	var dU, dV, aq, dW, dX, ar, dY, dZ, as, d0, d1, at, d2, d3, Z int32
	var d4, f5, f6, f7 int64
	_, _, _, _, _ = ej, ew, ez, fh, fN
	aa = 0
	d5 = m.G0
	b = d5 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	au = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f7
	if l3 == aa {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 35033
	ew = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bC = u + 4790
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if l2 < 1 {
		goto am
	}
	bD = 3
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	if l2 < 1 {
		goto ao
	}
	bE = u + 20997
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, u+99579, b)
	a = m.M
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	bN = m.G1
	Fn4056(m, bN+35026, 1467, bN+2134)
	a = m.M
	Z = 0
c:
	m.G0 = b + 160
	return Z
m:
	if G == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dW {
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX
	if dX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto r
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dY {
		goto r
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dZ
	if dZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto s
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		goto s
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d1
	if d1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		Z = F
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		Z = F
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		Z = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = F
	goto c
a:
	dP = m.G1
	Fn4056(m, dP+35026, f, dP+2134)
	a = m.M
	F = 0
	G = d
	H = e
	goto m
t:
	dO = 0
	d = dO
	e = dO
	f = 1480
	goto a
u:
	eD = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[572])))
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bR == 0 {
		goto aq
	}
	eF = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, k, bQ)
	a = m.M
	l = eF
ar:
	if l != 0 {
		goto as
	}
	aJ = 0
	dG = aJ
	ao = k
	dH = aJ
	dI = aJ
	dJ = 1480
at:
	dK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dK {
		goto F
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dL
	if dL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
F:
	B = dH
	C = dG
	D = dI
	E = dJ
G:
	if D == 0 {
		d = B
		e = C
		f = E
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		d = B
		e = C
		f = E
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		d = B
		e = C
		f = E
		goto a
	}
	V = B
	W = C
	X = D
	Y = E
d:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = V
	e = W
	f = Y
	goto a
au:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto av
	}
	eA = m.G18
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bO, eB)
	a = m.M
	if eC == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bP = Fn4080(m, aI)
	a = m.M
	if bP == 0 {
		goto t
	}
	k = bP
	goto u
v:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[570])))
	aI = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[571])))
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aI, ev)
	a = m.M
	if I == 0 {
		goto au
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		k = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
	k = I
	goto u
B:
	switch l2 + -1 {
	case 0:
		aD = aa
		aE = 0
		goto H
	case 1:
		bn = aa
		goto I
	case 2:
		goto aw
	default:
		goto aj
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto b
C:
	d6 = m.G1
	a7 = 0
	d7 = Fn4199(m, l3, l1+l2<<2, b+128, b+96, l2, av, d6+35033, a7)
	a = m.M
	if d7 < a7 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 != 0 {
		az = a8
		goto ax
	}
	d8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < a9 {
		goto ay
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = a9 + 1
ay:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	az = ba
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb != 0 {
		aA = bb
		goto az
	}
	ea = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bc {
		goto aA
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bc + 1
aA:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	aA = bd
az:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be != 0 {
		aB = be
		goto aB
	}
	ec = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bf {
		goto aC
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bf + 1
aC:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aB = bg
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh != 0 {
		aC = bh
		goto aD
	}
	ee = m.G9
	bi = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bi {
		goto aE
	}
	ef = m.G9
	*(*int32)(unsafe.Add(a, uint32(ef))) = bi + 1
aE:
	bj = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	aC = bj
aD:
	if l2 != 0 {
		c = aA
		h = az
		aG = aB
		aH = aC
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eg != 0 {
		c = aA
		h = az
		aG = aB
		aH = aC
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab + 35033
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab + 100125
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ab+99579, b+64)
	a = m.M
	goto h
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	goto C
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	goto D
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	goto E
H:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	if aE != 0 {
		bs = aE
		goto aJ
	}
	ek = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bq {
		goto aK
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bq + 1
aK:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = br
aJ:
	if aD != 0 {
		bv = aD
		goto aL
	}
	em = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bt {
		goto aM
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bt + 1
aM:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = bu
aL:
	eo = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bw {
		goto aN
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bw + 1
aN:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq
	er = m.G9
	bx = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bx {
		goto aO
	}
	es = m.G9
	*(*int32)(unsafe.Add(a, uint32(es))) = bx + 1
aO:
	by = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	et = m.G5
	c = bv
	h = bs
	aG = et
	aH = by
	goto v
I:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	aD = bn
	aE = ae
	goto H
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bn = ad
	goto I
ak:
	bC = u + 5543
	goto al
am:
	bD = 1
	goto an
ao:
	bE = u + 100125
	goto ap
aq:
	eG = m.Env.PyObject_GetAttr(m, k, bQ)
	a = m.M
	l = eG
	goto ar
e:
	d = g
	e = i
	f = 1504
	goto a
as:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	eH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eI = m.G23
	if eH == eI {
		goto aR
	}
	bY = b + 128 | 4
	v = 0
	J = l
	bZ = -2147483644
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bA
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eK
	b0 = 0
	aj = Fn4081(m, J, bY, bZ, b0)
	a = m.M
	if v == b0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto w
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if aj == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	eL = m.G5
	if h != eL {
		goto M
	}
	eM = m.G5
	if c != eM {
		goto M
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eO
	b7 = 1483
	eP = m.G26
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	K = Fn4081(m, eQ, b+132, -2147483647, aM)
	a = m.M
	if K != 0 {
		goto aT
	}
	d = aM
	e = 0
	f = b7
	goto a
aR:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bU + 1
aU:
	bV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bV + 1
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bY = b + 128
	v = aL
	J = aK
	bZ = 5
	goto aS
M:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cb + 1
aW:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
aX:
	eR = m.G5
	if h != eR {
		goto aY
	}
	eS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[575])))
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		ak = aN
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cd + 1
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[575])))
	ak = eU
aZ:
	eV = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ce {
		g = ak
		goto f
	}
	eW = m.G5
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = cf
	if cf != 0 {
		g = ak
		goto f
	}
	eX = m.G5
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	g = ak
f:
	fn = m.G5
	if c != fn {
		goto a0
	}
	fo = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[575])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cJ {
		al = aU
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cJ + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[575])))
	al = fq
a1:
	fr = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < cK {
		i = al
		goto g
	}
	fs = m.G5
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = cL
	if cL != 0 {
		i = al
		goto g
	}
	ft = m.G5
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	i = al
g:
	df = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[570])))
	a1 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[576])))
	fU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a1, fU)
	a = m.M
	if U == 0 {
		goto a2
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		j = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dg + 1
	j = U
O:
	fY = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[577])))
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if dk == 0 {
		goto a3
	}
	f0 = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, j, dj)
	a = m.M
	p = f0
a4:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if p == 0 {
		goto a5
	}
	if 1073741823 < am {
		goto P
	}
	dl = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f3 = m.G23
	if f2 == f3 {
		goto a6
	}
	A = p
	s = 0
	dq = b + 128 | 4
	dr = -2147483645
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	f4 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[578])))
	if t == 0 {
		goto a8
	}
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ds + 1
a9:
	an = m.Env.PyObject_Vectorcall(m, A, dq, dr, t)
	a = m.M
	if s == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if an == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC <= 1073741823 {
		goto ba
	}
	F = dB
	G = g
	H = i
	goto m
aT:
	L = 0
	Fn4110(m, K, L, L, L)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		d = L
		e = L
		f = b7
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	ca = 1483
	N = 0
	if b9 == N {
		V = N
		W = N
		X = K
		Y = ca
		goto d
	}
	d = N
	e = N
	f = ca
	goto a
aY:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+87)))
	if eZ&16 == 0 {
		g = h
		goto f
	}
	cg = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[570])))
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[579])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aO, e1)
	a = m.M
	if O == 0 {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		n = O
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ch + 1
	n = O
T:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G23
	if e5 == e6 {
		goto bc
	}
	w = 0
	P = n
	co = b + 132
	cp = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	cq = 0
	aR = Fn4081(m, P, co, cp, cq)
	a = m.M
	if w == cq {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if aR == 0 {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	e7 = m.G5
	if aR != e7 {
		g = aR
		goto f
	}
	e8 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[580])))
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cx + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	q = m.Env.PyObject_VectorcallMethod(m, fa, b+128, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	aS = 1495
	fb = m.G5
	if q == 0 {
		d = fb
		e = c
		f = aS
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G14
	if cA == fc {
		goto X
	}
	fd = m.G5
	if q == fd {
		goto X
	}
	cB = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, cB+20768, b+48)
	a = m.M
	fi = m.G5
	B = fi
	C = c
	D = q
	E = 1495
	goto G
z:
	d = h
	e = c
	f = 1493
	goto a
bb:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bf
	}
	e2 = m.G18
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, ci, e3)
	a = m.M
	if e4 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cj = Fn4080(m, aO)
	a = m.M
	if cj == 0 {
		goto z
	}
	n = cj
	goto T
bc:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cl + 1
bh:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	w = aQ
	P = aP
	co = b + 128
	cp = 2
	goto bd
X:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	fj = m.G68
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	Q = Fn4081(m, fk, b+132, -2147483647, cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	fl = m.G5
	if Q == 0 {
		d = fl
		e = c
		f = aS
		goto a
	}
	aT = 0
	Fn4110(m, Q, aT, aT, aT)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	fm = m.G5
	if 1073741823 < cF {
		d = fm
		e = c
		f = aS
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	cH = 1495
	cI = m.G5
	if cG == 0 {
		V = cI
		W = c
		X = Q
		Y = cH
		goto d
	}
	d = cI
	e = c
	f = cH
	goto a
a0:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+87)))
	if fv&1 != 0 {
		i = c
		goto g
	}
	cM = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[570])))
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[582])))
	fx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fw, aV, fx)
	a = m.M
	if R == 0 {
		goto bi
	}
	cN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cN {
		o = R
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cN + 1
	o = R
aa:
	fB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fC = m.G23
	if fB == fC {
		goto bj
	}
	cU = b + 132
	S = o
	y = 0
	cV = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	cW = 0
	aY = Fn4081(m, S, cU, cV, cW)
	a = m.M
	if y == cW {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if aY != 0 {
		goto bl
	}
	d = g
	e = c
	f = 1500
	goto a
bi:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ac
	}
	fy = m.G18
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cO, fz)
	a = m.M
	if fA != 0 {
		goto bm
	}
	d = g
	e = c
	f = 1500
	goto a
ac:
	cP = Fn4080(m, aV)
	a = m.M
	if cP != 0 {
		o = cP
		goto aa
	}
	d = g
	e = c
	f = 1500
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bj:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cQ + 1
bn:
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	cU = b + 128
	S = aW
	y = aX
	cV = 2
	goto bk
bl:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	fD = m.G5
	if aY != fD {
		i = aY
		goto g
	}
	fE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[583])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c3 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	r = m.Env.PyObject_VectorcallMethod(m, fG, b+128, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	aZ = 1502
	fH = m.G5
	if r == 0 {
		d = g
		e = fH
		f = aZ
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = m.G14
	if c6 == fI {
		goto bq
	}
	fJ = m.G5
	if r != fJ {
		c7 = m.G1
		fK = *(*int32)(unsafe.Add(a, uint32(c6)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7 + 21140
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = fK
		fL = m.G15
		fM = *(*int32)(unsafe.Add(a, uint32(fL)))
		fN = m.Env.PyErr_Format(m, fM, c7+20768, b+32)
		a = m.M
		fO = m.G5
		B = g
		C = fO
		D = r
		E = 1502
		goto G
	}
bq:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fP = m.G68
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	T = Fn4081(m, fQ, b+132, -2147483647, c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	fR = m.G5
	if T == 0 {
		d = g
		e = fR
		f = aZ
		goto a
	}
	a0 = 0
	Fn4110(m, T, a0, a0, a0)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	fS = m.G5
	if 1073741823 < db {
		d = g
		e = fS
		f = aZ
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	dd = 1502
	de = m.G5
	if dc == 0 {
		V = g
		W = de
		X = T
		Y = dd
		goto d
	}
	d = g
	e = de
	f = dd
	goto a
a2:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto br
	}
	fV = m.G18
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, dh, fW)
	a = m.M
	if fX == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	di = Fn4080(m, a1)
	a = m.M
	if di == 0 {
		goto e
	}
	j = di
	goto O
a3:
	f1 = m.Env.PyObject_GetAttr(m, j, dj)
	a = m.M
	p = f1
	goto a4
a8:
	dG = i
	ao = A
	dH = g
	dI = s
	dJ = 1504
	goto at
a5:
	if 1073741823 < am {
		goto e
	}
	dE = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	dF = 1504
	if dE == 0 {
		V = g
		W = i
		X = j
		Y = dF
		goto d
	}
	d = g
	e = i
	f = dF
	goto a
a6:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dm + 1
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dn + 1
bt:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	A = a2
	s = a3
	dq = b + 128
	dr = 4
	goto a7
ba:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	F = dD
	G = g
	H = i
	goto m
}
func Fn5472(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5473(m, b)
	a = m.M
	return c
}
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, ex, b, bt, az, bu, aR, bv, aS, bw, aT, bx, ey, ez, aU, by int32
	var aV, bz, aW, bA, aA, eA, eB, eC, eD, eE, bB, bC, aX, aY, eF, aZ int32
	var a0, L, N, eG, eH, eI, eJ, bD, bE, aB, z, aC, a1, bF, eK, bG int32
	var bH, ac, eL, eM, bI, bJ, bK, bL, bM, e, bN, bO, eN, aD, eO, bP int32
	var eP, bQ, eQ, eR, h, a2, v, bR, bS, aE, bT, eS, bU, bV, A, eT int32
	var eU, bW, bX, bY, bZ, r, b0, b1, b2, eV, ad, eW, eX, eY, eZ, e0 int32
	var g, b3, b4, b5, b6, b7, b8, e1, e2, a3, b9, e3, e4, e5, e6, ca int32
	var ae, cb, cc, cd, ce, a4, e7, e8, O, cf, cg, e9, fa, d, a5, ch int32
	var ci, c, cj, fb, a6, fc, af, ck, cl, fd, fe, ff, cm, s, fg, cn int32
	var fh, co, fi, fj, i, a7, cp, cq, fk, cr, a8, fl, cs, fm, fn, P int32
	var ct, fo, fp, a9, ba, cu, cv, cw, cx, cy, ag, Q, cz, R, cA, cB int32
	var cC, cD, cE, cF, fq, fr, fs, cG, cH, ft, cI, bb, fu, cJ, fv, fw int32
	var B, fx, fy, fz, cK, cL, cM, fA, bc, fB, ah, cN, cO, fC, fD, fE int32
	var cP, t, fF, cQ, fG, cR, fH, fI, j, cS, cT, fJ, cU, bd, fK, cV int32
	var fL, fM, S, ai, aj, ak, al, am, cW, cX, fN, fO, be, bf, cY, cZ int32
	var c0, c1, c2, an, T, c3, U, c4, c5, c6, c7, c8, c9, fP, fQ, fR int32
	var da, db, dc, fS, fT, fU, fV, fW, fX, dd, fY, de, df, dg, dh, bg int32
	var di, dj, bh, dk, dl, dm, dn, fZ, C, do, f0, f1, f2, dp, dq, f3 int32
	var dr, ds, dt, du, bi, dv, dw, bj, dx, dy, dz, dA, f4, D, f5, f6 int32
	var f7, dB, dC, dD, f8, bk, f9, ao, dE, dF, ga, gb, gc, dG, u, gd int32
	var dH, ge, dI, gf, gg, f, dJ, dK, dL, ap, k, gh, dM, gi, dN, gj int32
	var gk, dO, gl, gm, gn, gp, dP, aF, dQ, dR, dS, dT, V, W, X, Y int32
	var dU, bl, l, n, o, p, q, dV, dW, aq, ar, as, at, dX, dY, dZ int32
	var d0, Z, aa, ab, aG, aH, aI, aJ, d1, w, E, x, au, av, aw, d2 int32
	var d3, d4, d5, d6, d7, bm, bn, d8, d9, ea, bo, eb, F, G, H, ec int32
	var ed, I, J, ee, ef, bp, bq, eg, K, y, eh, ei, aK, ej, ek, aL int32
	var el, em, aM, en, eo, ax, aN, gq, gr, gs, aO, ep, eq, aP, er, es int32
	var aQ, et, eu, ev, ay int32
	var gt, gu, ew, br int64
	_, _, _, _, _ = eC, eL, eT, e8, gs
	bs = 0
	ex = m.G0
	b = ex - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bt = m.G1
	gt = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gu
	if l3 == bs {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto e
	}
	if az == 0 {
		goto A
	}
	bu = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 40874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 20997
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, aA+99579, b)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < er {
		goto m
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = es
	if es != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	ev = m.G1
	Fn6339(m, ev+40824, 199, ev+1169)
	a = m.M
	ay = 0
g:
	m.G0 = b + 96
	return ay
e:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO == 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 40874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 20997
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, aN+99579, b+32)
	a = m.M
	goto e
ar:
	ax = N + 2
	goto c
as:
	ax = N + 3
	goto c
at:
	ax = l2 + aY
	goto c
h:
	bE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[586])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[587])))
	if bF < 1 {
		goto D
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if eK != 16 {
		goto D
	}
	bG = m.G1
	bH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[587]))) = bH
	ac = *(*int32)(unsafe.Add(a, uint32(bG+890484+bH<<2)+972))
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(ac))) = ew
	eL = m.Env.PyObject_Init(m, ac, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	e = ac
au:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bO {
		aD = aC
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bO + 1
	eN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = eN
aw:
	eO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[588])))
	eP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bQ == 0 {
		goto ax
	}
	eQ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, aD, bP)
	a = m.M
	h = eQ
ay:
	if h != 0 {
		goto az
	}
	bp = 207
	bq = e
E:
	eg = m.G1
	Fn6339(m, eg+40824, bp, eg+1169)
	a = m.M
	K = bq
	y = 0
i:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto F
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aK == 0 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aL == 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == 0 {
		ay = y
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < en {
		ay = y
		goto g
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eo
	if eo != 0 {
		ay = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ay = y
	goto g
G:
	bB = 3
	bC = l2 & bB
	if bC == bB {
		a0 = l2
		goto aA
	}
	aX = b + 80 + l2<<2
	aY = 0
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eF == 0 {
		goto at
	}
	aZ = aY + 1
	if bC^aZ != 3 {
		aX = aX + 4
		aY = aZ
		goto aB
	}
	a0 = l2 + aZ
aA:
	if uint32(l2) < 3 {
		goto h
	}
	L = b + 80 + a0<<2
	N = a0
aC:
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if eG == 0 {
		ax = N
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if eH != 0 {
		goto aD
	}
	ax = N + 1
	goto c
ao:
	eD = m.G1
	eE = Fn6448(m, l3, bu, b+64, b+80, l2, az, eD+40874)
	a = m.M
	if eE < 0 {
		goto e
	}
	goto G
A:
	if l2 != 3 {
		goto aq
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = by + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	goto h
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bx + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	ey = m.G1
	ez = Fn6448(m, l3, bu, b+64, b+80, l2, az, ey+40874)
	a = m.M
	if ez < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto G
C:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bw + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	goto B
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	goto C
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if eI == 0 {
		goto ar
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if eJ == 0 {
		goto as
	}
	bD = N + 4
	if bD != 3 {
		L = L + 16
		N = bD
		goto aC
	}
	goto h
D:
	eM = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	bI = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if bI != 0 {
		e = bI
		goto au
	}
	bJ = 199
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		bp = bJ
		bq = bK
		goto E
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	bp = bJ
	bq = bM
	goto E
ax:
	eR = m.Env.PyObject_GetAttr(m, aD, bP)
	a = m.M
	h = eR
	goto ay
az:
	a2 = 0
	v = m.Env.PyList_New(m, a2)
	a = m.M
	if v != 0 {
		goto aK
	}
	bR = 0
	ai = bR
	aj = h
	ak = bR
	al = a2
	am = 207
H:
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		V = ai
		W = ak
		X = al
		Y = am
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		V = ai
		W = ak
		X = al
		Y = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	V = ai
	W = ak
	X = al
	Y = am
j:
	dU = 0
	if V != 0 {
		l = V
		n = dU
		o = W
		p = X
		q = Y
		goto a
	}
	aq = dU
	ar = W
	as = X
	at = Y
q:
	if as == 0 {
		bm = aq
		bn = ar
		d8 = at
		goto aL
	}
	dX = 0
	w = dX
	E = as
	x = dX
	au = aq
	av = ar
	aw = at
k:
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if w == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	bm = au
	bn = av
	d8 = aw
aL:
	d9 = m.G1
	Fn6339(m, d9+40824, d8, d9+1169)
	a = m.M
	ea = 0
	if bn != 0 {
		F = bm
		G = ea
		H = bn
		goto d
	}
	I = bm
	J = ea
t:
	if I == 0 {
		K = e
		y = J
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ee {
		K = e
		y = J
		goto i
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ef
	if ef != 0 {
		K = e
		y = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	K = e
	y = J
	goto i
d:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		I = F
		J = G
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ed
	if ed != 0 {
		I = F
		J = G
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = F
	J = G
	goto t
u:
	eb = m.G1
	Fn6339(m, eb+40824, bo, eb+1169)
	a = m.M
	F = c
	G = 0
	H = d
	goto d
l:
	d1 = 0
	w = d1
	E = aG
	x = d1
	au = aH
	av = aI
	aw = aJ
	goto k
b:
	aG = Z
	aH = 0
	aI = aa
	aJ = ab
	goto l
J:
	Z = c
	aa = d
	ab = 213
	goto b
K:
	d0 = 0
	w = dY
	E = c
	x = d0
	au = d0
	av = d
	aw = dZ
	goto k
a:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		aq = n
		ar = o
		as = p
		at = q
		goto q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		aq = n
		ar = o
		as = p
		at = q
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aq = n
	ar = o
	as = p
	at = q
	goto q
v:
	l = bl
	n = 0
	o = d
	p = c
	q = 213
	goto a
w:
	Z = c
	aa = d
	ab = 217
	goto b
aM:
	fN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fO = m.G23
	if fN == fO {
		goto aN
	}
	c2 = b + 68
	an = j
	T = 0
	c3 = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = Fn6366(m, an, c2, c3)
	a = m.M
	if T == 0 {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto L
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	if U == 0 {
		goto w
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[589])))
	fR = m.Env.PyDict_SetItem(m, c, fQ, U)
	a = m.M
	if fR < 0 {
		bl = U
		goto v
	}
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto N
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dc = 0
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[588])))
	fU = m.Env.PyDict_SetItem(m, c, fT, d)
	a = m.M
	if dc <= fU {
		goto aP
	}
	aG = c
	aH = dc
	aI = d
	aJ = 213
	goto l
aK:
	bS = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[590])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[591])))
	if bT < 1 {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if eS != 28 {
		goto O
	}
	bU = m.G1
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[591]))) = bV
	A = *(*int32)(unsafe.Add(a, uint32(bU+890484+bV<<2)+1008))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	br = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(A))) = br
	eT = m.Env.PyObject_Init(m, A, aE)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	r = A
aQ:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = v
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b2 + 1
aT:
	eV = m.G2
	ad = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[592])))
	eX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[593])))
	eY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[594])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[595])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[596])))
	g = Fn6455(m, eW, eV+3437, eX, r, eY, eZ, e0)
	a = m.M
	if g == 0 {
		ae = r
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(e2)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	if e1 == a3 {
		goto aU
	}
	b9 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[597])))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e5 = m.G26
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if e4 == e3 {
		goto aV
	}
	ca = 44080
aW:
	m.Env.PyErr_SetString(m, e6, b9+ca)
	a = m.M
	Z = g
	aa = a3
	ab = 200
	goto b
aU:
	a4 = 0
	e7 = m.G5
	e8 = Fn6357(m, g, e7, b+64, a4)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(a4)
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O != 0 {
		goto aX
	}
	Z = g
	aa = a4
	ab = 200
	goto b
y:
	cb = 201
	cc = m.G1
	Fn6339(m, cc+24337, cb, cc+1169)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	ai = v
	aj = h
	ak = 0
	al = a2
	am = cb
	goto H
O:
	eU = *(*int32)(unsafe.Add(a, uint32(aE)+152))
	bW = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, aE, 0)
	a = m.M
	if bW != 0 {
		r = bW
		goto aQ
	}
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		ae = bX
		goto y
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	ae = bZ
	goto y
aV:
	ca = 44108
	goto aW
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[598])))
	d = m.Env.PyUnicode_Join(m, fa, O)
	a = m.M
	if d == 0 {
		a5 = 0
		l = O
		n = a5
		o = a5
		p = a5
		q = 200
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bo = 213
		goto u
	}
	cj = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[599])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[600])))
	fc = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fb, a6, fc)
	a = m.M
	if af == 0 {
		goto aY
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		s = af
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ck + 1
	s = af
V:
	fg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[601])))
	fh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if co == 0 {
		goto aZ
	}
	fi = m.T0[co].(func(*base.Module, int32, int32) int32)(m, s, cn)
	a = m.M
	i = fi
a0:
	a7 = 213
	if i == 0 {
		dY = s
		dZ = a7
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	fk = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[602])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cs == 0 {
		goto a1
	}
	fm = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, a8, cr)
	a = m.M
	P = fm
a2:
	if P != 0 {
		goto a3
	}
	ct = 0
	w = ct
	E = c
	x = i
	au = ct
	av = d
	aw = a7
	goto k
aY:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a4
	}
	fd = m.G18
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cl, fe)
	a = m.M
	if ff == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cm = Fn6382(m, a6)
	a = m.M
	if cm == 0 {
		goto J
	}
	s = cm
	goto V
aZ:
	fj = m.Env.PyObject_GetAttr(m, s, cn)
	a = m.M
	i = fj
	goto a0
a1:
	fn = m.Env.PyObject_GetAttr(m, a8, cr)
	a = m.M
	P = fn
	goto a2
a3:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G23
	if fo == fp {
		goto a5
	}
	cy = b + 68
	ag = i
	Q = 0
	cz = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = Fn6366(m, ag, cy, cz)
	a = m.M
	if Q == 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	if R == 0 {
		Z = c
		aa = d
		ab = a7
		goto b
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[603])))
	fs = m.Env.PyDict_SetItem(m, c, fr, R)
	a = m.M
	if fs < 0 {
		bl = R
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	ft = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[604])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cJ == 0 {
		goto a7
	}
	fv = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, bb, cI)
	a = m.M
	B = fv
a8:
	if B != 0 {
		goto a9
	}
	Z = c
	aa = d
	ab = 214
	goto b
a5:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cu {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu + 1
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cv + 1
bb:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto aa
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	cy = b + 64
	ag = a9
	Q = ba
	cz = 2
	goto a6
a7:
	fw = m.Env.PyObject_GetAttr(m, bb, cI)
	a = m.M
	B = fw
	goto a8
a9:
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[605])))
	fz = m.Env.PyDict_SetItem(m, c, fy, B)
	a = m.M
	if fz < 0 {
		bl = B
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cM = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[599])))
	bc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[600])))
	fB = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fA, bc, fB)
	a = m.M
	if ah == 0 {
		goto bc
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		t = ah
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN + 1
	t = ah
ac:
	fF = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[601])))
	fG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cR == 0 {
		goto bd
	}
	fH = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, t, cQ)
	a = m.M
	j = fH
be:
	if j != 0 {
		goto bf
	}
	dY = t
	dZ = 217
	goto K
bc:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bg
	}
	fC = m.G18
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cO, fD)
	a = m.M
	if fE == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cP = Fn6382(m, bc)
	a = m.M
	if cP == 0 {
		goto w
	}
	t = cP
	goto ac
bd:
	fI = m.Env.PyObject_GetAttr(m, t, cQ)
	a = m.M
	j = fI
	goto be
bf:
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	fJ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[606])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cV == 0 {
		goto bh
	}
	fL = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, bd, cU)
	a = m.M
	S = fL
bi:
	if S != 0 {
		goto aM
	}
	ai = 0
	aj = j
	ak = d
	al = c
	am = 217
	goto H
bh:
	fM = m.Env.PyObject_GetAttr(m, bd, cU)
	a = m.M
	S = fM
	goto bi
aN:
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bj:
	cZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cZ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cZ + 1
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	c2 = b + 64
	an = be
	T = bf
	c3 = 2
	goto aO
aP:
	fV = m.G5
	fW = m.G10
	fX = m.G9
	dd = base.B2i32(z == fX) | (base.B2i32(z == fW) | base.B2i32(z == fV))
	if dd != 1 {
		goto bl
	}
	fY = m.G9
	dg = base.B2i32(z == fY)
bm:
	if dg == 0 {
		goto bn
	}
	dh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[607])))
	di = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= di {
		C = bg
		goto af
	}
	dl = bg
	dm = di
	dn = dh + 890996
bo:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	C = fZ
af:
	do = 213
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[607])))
	f2 = m.Env.PyDict_SetItem(m, c, f1, C)
	a = m.M
	if 0 <= f2 {
		goto bp
	}
	V = C
	W = d
	X = c
	Y = do
	goto j
bl:
	de = 0
	df = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if de <= df {
		dg = df
		goto bm
	}
	aG = c
	aH = de
	aI = d
	aJ = 219
	goto l
bn:
	dj = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[598])))
	dk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dk {
		C = bh
		goto af
	}
	dl = bh
	dm = dk
	dn = dj + 890672
	goto bo
bp:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	if dd == 0 {
		goto bq
	}
	f3 = m.G9
	dt = base.B2i32(z == f3)
br:
	if dt == 0 {
		goto bs
	}
	du = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[608])))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= dv {
		D = bi
		goto ah
	}
	dy = bi
	dz = dv
	dA = du + 890716
bt:
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = f4
ah:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[609])))
	f7 = m.Env.PyDict_SetItem(m, c, f6, D)
	a = m.M
	if 0 <= f7 {
		goto bu
	}
	V = D
	W = d
	X = c
	Y = do
	goto j
bq:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dr <= ds {
		dt = ds
		goto br
	}
	aG = c
	aH = dr
	aI = d
	aJ = 220
	goto l
bs:
	dw = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[610])))
	dx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dx {
		D = bj
		goto ah
	}
	dy = bj
	dz = dx
	dA = dw + 890708
	goto bt
bu:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	dD = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[599])))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[611])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bk, f9)
	a = m.M
	if ao == 0 {
		goto bv
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		u = ao
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE + 1
	u = ao
aj:
	gd = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[612])))
	ge = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if dI == 0 {
		goto bw
	}
	gf = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, u, dH)
	a = m.M
	f = gf
bx:
	if f != 0 {
		goto by
	}
	dJ = 0
	w = dJ
	E = u
	x = dJ
	au = c
	av = d
	aw = 222
	goto k
bv:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto ak
	}
	ga = m.G18
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dF, gb)
	a = m.M
	if gc != 0 {
		goto bz
	}
	bo = 222
	goto u
ak:
	dG = Fn6382(m, bk)
	a = m.M
	if dG != 0 {
		u = dG
		goto aj
	}
	bo = 222
	goto u
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bw:
	gg = m.Env.PyObject_GetAttr(m, u, dH)
	a = m.M
	f = gg
	goto bx
by:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ap = 222
	k = m.Env.PyDict_Copy(m, c)
	a = m.M
	if k == 0 {
		l = f
		n = c
		o = d
		p = 0
		q = ap
		goto a
	}
	gh = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[613])))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gi)+64))
	if dN == 0 {
		goto bA
	}
	gj = m.G1
	gk = m.Env.Py_EnterRecursiveCall(m, gj+10430)
	a = m.M
	if gk != 0 {
		l = f
		n = c
		o = d
		p = k
		q = ap
		goto a
	}
	dO = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, f, dM, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dO != 0 {
		aF = dO
		goto am
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		l = f
		n = c
		o = d
		p = k
		q = ap
		goto a
	}
	gm = m.G1
	gn = m.G19
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	m.Env.PyErr_SetString(m, gp, gm+41256)
	a = m.M
	l = f
	n = c
	o = d
	p = k
	q = ap
	goto a
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		F = c
		G = aF
		H = d
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		F = c
		G = aF
		H = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = c
	G = aF
	H = d
	goto d
bA:
	dP = m.Env.PyObject_Call(m, f, dM, k)
	a = m.M
	if dP == 0 {
		l = f
		n = c
		o = d
		p = k
		q = ap
		goto a
	}
	aF = dP
	goto am
}
func Fn8859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, d3, c, a5, d4, aB, d5, T, a6, a7, d6, d7, d8, a8, r, d9 int32
	var a9, ea, ba, eb, ec, l, bb, bc, bd, be, bf, ed, ee, b, bg, aC int32
	var bh, bi, bj, aD, bk, bl, ef, eg, eh, ei, bm, bn, ej, aE, bo, bp int32
	var ek, bq, el, aF, em, U, br, bs, en, eo, ep, bt, eq, aG, er, V int32
	var bu, bv, es, et, eu, bw, n, ev, ew, ex, ey, bx, by, bz, bA, bB int32
	var ez, bC, eA, aH, eB, W, bD, bE, eC, eD, eE, bF, eF, aI, eG, X int32
	var bG, bH, eH, eI, eJ, bI, I, P, eK, eL, bJ, bK, bL, bM, eM, aJ int32
	var eN, Y, bN, bO, eO, eP, eQ, bP, eR, aK, bQ, eS, eT, f, aL, eU int32
	var bR, bS, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, ao, e6, aM int32
	var ap, bT, i, bU, e7, aN, e8, Z, bV, bW, e9, fa, fb, bX, s, fc int32
	var bY, fd, bZ, fe, ff, g, b0, b1, b2, aO, fg, b3, b4, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, aq, fs, ar, aP, b5, p, ft, fu int32
	var b6, fv, fw, aQ, b7, b8, b9, ca, as, cb, cc, cd, ce, aa, cf, fx int32
	var aR, fy, ab, cg, ch, fz, fA, fB, ci, t, fC, cj, fD, ck, fE, fF int32
	var J, cl, cm, fG, fH, cn, co, cp, cq, fI, aS, fJ, ac, cr, cs, fK int32
	var fL, fM, ct, u, fN, cu, fO, cv, fP, fQ, v, cw, cx, fR, cy, fS int32
	var cz, fT, fU, h, cA, cB, cC, aT, fV, cD, cE, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, at, f7, au, aU, cF, D, f8, f9, Q, cG int32
	var cH, cI, cJ, cK, aV, cL, cM, cN, ga, aW, gb, ad, cO, cP, gc, gd int32
	var ge, cQ, w, gf, cR, gg, cS, gh, gi, j, cT, cU, cV, cW, cX, gj int32
	var aX, gk, ae, cY, cZ, gl, gm, gn, c0, x, gp, gq, aY, aZ, c1, c2 int32
	var c3, c4, af, c5, c6, R, gr, gs, ag, c7, c8, c9, da, gt, db, gu int32
	var gv, dc, dd, de, df, dg, dh, di, a0, dj, y, gw, dk, gx, dl, gy int32
	var gz, k, dm, dn, do, dp, gA, a1, gB, ah, dq, dr, gC, gD, gE, ds int32
	var S, dt, gF, gG, du, dv, dw, dx, dy, dz, dA, z, gH, dB, gI, dC int32
	var gJ, gK, o, dD, dE, dF, dG, dH, gL, gM, dI, dJ, a2, dK, dL, dM int32
	var dN, dO, dP, A, q, B, C, dQ, dR, a3, E, F, G, H, dS, dT int32
	var ai, aj, ak, av, aw, ax, ay, dU, dV, al, am, an, K, L, N, dW int32
	var dX, d, e, dY, O, az, aA, dZ, d0, d1, d2 int32
	a4 = 0
	d3 = m.G0
	c = d3 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a4
	a5 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[614])))
	aB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[615])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aB, d5)
	a = m.M
	if T == a4 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a6 {
		r = T
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a6 + 1
	r = T
u:
	d9 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[616])))
	ea = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if ba == 0 {
		goto ay
	}
	eb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, r, a9)
	a = m.M
	l = eb
az:
	if l != 0 {
		goto aA
	}
	bb = 0
	av = bb
	aw = r
	ax = 319
	ay = bb
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dU {
		al = av
		am = ax
		an = ay
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dV
	if dV != 0 {
		al = av
		am = ax
		an = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	al = av
	am = ax
	an = ay
f:
	if an == 0 {
		d = al
		e = am
		goto a
	}
	K = al
	L = am
	N = an
d:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		d = K
		e = L
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		d = K
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = K
	e = L
a:
	dY = m.G1
	Fn8768(m, dY+55307, e, dY+2674)
	a = m.M
	O = d
	az = 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dZ {
		goto h
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d0
	if d0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
h:
	if O == 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	m.G0 = c + 32
	return az
v:
	d = 0
	e = 319
	goto a
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aC
	}
	d6 = m.G18
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, a7, d7)
	a = m.M
	if d8 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a8 = Fn8770(m, aB)
	a = m.M
	if a8 == 0 {
		goto v
	}
	r = a8
	goto u
ay:
	ec = m.Env.PyObject_GetAttr(m, r, a9)
	a = m.M
	l = ec
	goto az
aA:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto w
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
aD:
	bf = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	b = m.Env.PyObject_VectorcallMethod(m, ee, c, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto j
	}
	aC = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		bi = aC
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh
aE:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if b == 0 {
		d = 0
		e = 319
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		bl = aD
		goto aF
	}
	bk = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = bk
aF:
	ef = m.G9
	if b == ef {
		goto x
	}
	eg = m.G10
	if b == eg {
		goto x
	}
	eh = m.G5
	if b != eh {
		goto aG
	}
x:
	ei = m.G9
	aE = bl
	bo = base.B2i32(b != ei)
aH:
	if 1073741823 < aE {
		goto y
	}
	bp = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	ek = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[614])))
	if bo != 0 {
		goto aI
	}
	el = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[615])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, bq, aF, em)
	a = m.M
	if U == 0 {
		goto aJ
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		z = U
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = br + 1
	z = U
z:
	gH = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[619])))
	gI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dC == 0 {
		goto aK
	}
	gJ = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, z, dB)
	a = m.M
	o = gJ
aL:
	if o != 0 {
		goto aM
	}
	dD = 0
	E = dD
	F = 320
	G = dD
	H = z
c:
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		ai = E
		aj = F
		ak = G
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		ai = E
		aj = F
		ak = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ai = E
	aj = F
	ak = G
k:
	if ai == 0 {
		al = b
		am = aj
		an = ak
		goto f
	}
	av = b
	aw = ai
	ax = aj
	ay = ak
	goto aB
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto A
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	a3 = 0
	if C == a3 {
		ai = A
		aj = B
		ak = a3
		goto k
	}
	E = A
	F = B
	G = a3
	H = C
	goto c
B:
	A = 0
	q = dN
	B = dO
	C = dP
	goto b
aG:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if !(bm <= bn) {
		dN = b
		dO = 319
		dP = bm
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = ej
	bo = base.B2i32(bn == 0)
	goto aH
aI:
	eq = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[620])))
	er = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bq, aG, er)
	a = m.M
	if V == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		n = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bu + 1
	n = V
C:
	ev = m.G9
	if n == ev {
		goto D
	}
	ew = m.G10
	if n == ew {
		goto D
	}
	ex = m.G5
	if n != ex {
		goto aO
	}
D:
	ey = m.G9
	bz = base.B2i32(n == ey)
aP:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	ez = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[614])))
	if bz == 0 {
		goto aQ
	}
	eA = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[615])))
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, bC, aH, eB)
	a = m.M
	if W == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		y = W
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bD + 1
	y = W
F:
	gw = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[619])))
	gx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dl == 0 {
		goto aS
	}
	gy = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, y, dk)
	a = m.M
	k = gy
aT:
	if k != 0 {
		goto aU
	}
	K = b
	L = 323
	N = y
	goto d
aJ:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto G
	}
	en = m.G18
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bs, eo)
	a = m.M
	if ep != 0 {
		goto aV
	}
	d = b
	e = 320
	goto a
G:
	bt = Fn8770(m, aF)
	a = m.M
	if bt != 0 {
		z = bt
		goto z
	}
	d = b
	e = 320
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto H
	}
	es = m.G18
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bv, et)
	a = m.M
	if eu != 0 {
		goto aW
	}
	d = b
	e = 322
	goto a
H:
	bw = Fn8770(m, aG)
	a = m.M
	if bw != 0 {
		n = bw
		goto C
	}
	d = b
	e = 322
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aO:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bx <= by {
		bz = by
		goto aP
	}
	dN = n
	dO = 322
	dP = bx
	goto B
aQ:
	eF = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[621])))
	eG = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, bC, aI, eG)
	a = m.M
	if X == 0 {
		goto aX
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		I = X
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bG + 1
	I = X
I:
	P = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[622])))
	bJ = m.Env.PyObject_HasAttrWithError(m, I, eL)
	a = m.M
	if bJ != -1 {
		goto aY
	}
	A = P
	q = I
	B = 325
	C = 0
	goto b
aR:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto J
	}
	eC = m.G18
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bE, eD)
	a = m.M
	if eE != 0 {
		goto aZ
	}
	d = b
	e = 323
	goto a
J:
	bF = Fn8770(m, aH)
	a = m.M
	if bF != 0 {
		y = bF
		goto F
	}
	d = b
	e = 323
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aX:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	eH = m.G18
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bH, eI)
	a = m.M
	if eJ != 0 {
		goto a0
	}
	d = b
	e = 325
	goto a
K:
	bI = Fn8770(m, aI)
	a = m.M
	if bI != 0 {
		I = bI
		goto I
	}
	d = b
	e = 325
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aY:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if bJ == 0 {
		goto a1
	}
	bM = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[614])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[623])))
	eN = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aJ, eN)
	a = m.M
	if Y == 0 {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		f = Y
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	f = Y
M:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eU = m.G14
	if aL != eU {
		goto a3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR <= 1073741823 {
		goto a4
	}
	i = f
l:
	bU = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[614])))
	aN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[621])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aN, e8)
	a = m.M
	if Z == 0 {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV + 1
	s = Z
N:
	fc = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[622])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bZ == 0 {
		goto a6
	}
	fe = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, s, bY)
	a = m.M
	g = fe
a7:
	b0 = 326
	if g == 0 {
		A = P
		q = s
		B = b0
		C = i
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fg = m.G14
	if aO != fg {
		goto a8
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 <= 1073741823 {
		goto a9
	}
	p = g
m:
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	fv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = 7
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b8 = 25
	b9 = 31
	ca = 2
	as = Fn8762(m, c+16, 3, fv+fw+aQ, b7<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b7)>>(uint(ca)%32))&aQ|(b6<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b6)>>(uint(ca)%32))&aQ))
	a = m.M
	if as == 0 {
		A = P
		q = p
		B = b0
		C = i
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto P
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		aa = as
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		aa = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aa = as
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	cf = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[614])))
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[621])))
	fy = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fx, aR, fy)
	a = m.M
	if ab == 0 {
		goto ba
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		t = ab
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	t = ab
Q:
	fC = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[625])))
	fD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if ck == 0 {
		goto bb
	}
	fE = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, t, cj)
	a = m.M
	J = fE
bc:
	if J != 0 {
		goto bd
	}
	K = b
	L = 330
	N = t
	goto d
R:
	dj = 0
	E = dj
	F = 326
	G = dj
	H = i
	goto c
a1:
	eR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[626])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bQ {
		aa = aK
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bQ + 1
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[626])))
	aa = eT
	goto e
a2:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto S
	}
	eO = m.G18
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bO, eP)
	a = m.M
	if eQ != 0 {
		goto be
	}
	d = b
	e = 326
	goto a
S:
	bP = Fn8770(m, aJ)
	a = m.M
	if bP != 0 {
		f = bP
		goto M
	}
	d = b
	e = 326
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
T:
	if 1073741823 < aM {
		i = ap
		goto l
	}
	bT = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		i = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = ap
	goto l
a3:
	eV = m.G12
	if aL != eV {
		goto bf
	}
	eW = m.G12
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+44))
	eY = m.T0[eX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ao = eY
U:
	if ao != 0 {
		goto bg
	}
	A = P
	q = f
	B = 326
	C = 0
	goto b
a4:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	aM = bS
	ap = f
	goto T
bf:
	eZ = m.G34
	if aL == eZ {
		e0 = m.G34
		e1 = *(*int32)(unsafe.Add(a, uint32(e0)+44))
		e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ao = e2
		goto U
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[627])))
	e5 = m.Env.PyObject_Format(m, f, e4)
	a = m.M
	ao = e5
	goto U
bg:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = e6
	ap = ao
	goto T
a5:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto bh
	}
	e9 = m.G18
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bW, fa)
	a = m.M
	if fb == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	bX = Fn8770(m, aN)
	a = m.M
	if bX == 0 {
		goto R
	}
	s = bX
	goto N
a6:
	ff = m.Env.PyObject_GetAttr(m, s, bY)
	a = m.M
	g = ff
	goto a7
V:
	if 1073741823 < aP {
		p = ar
		goto m
	}
	b5 = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		p = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = ar
	goto m
a8:
	fh = m.G12
	if aO != fh {
		goto bi
	}
	fi = m.G12
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aq = fk
W:
	if aq != 0 {
		goto bj
	}
	E = 0
	F = 326
	G = g
	H = i
	goto c
a9:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	ar = g
	aP = b4
	goto V
bi:
	fl = m.G34
	if aO == fl {
		fm = m.G34
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aq = fo
		goto W
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[627])))
	fr = m.Env.PyObject_Format(m, g, fq)
	a = m.M
	aq = fr
	goto W
bj:
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = aq
	aP = fs
	goto V
ba:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto X
	}
	fz = m.G18
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, ch, fA)
	a = m.M
	if fB != 0 {
		goto bk
	}
	d = b
	e = 330
	goto a
X:
	ci = Fn8770(m, aR)
	a = m.M
	if ci != 0 {
		t = ci
		goto Q
	}
	d = b
	e = 330
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bb:
	fF = m.Env.PyObject_GetAttr(m, t, cj)
	a = m.M
	J = fF
	goto bc
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[628])))
	cn = m.Env.PyObject_HasAttrWithError(m, J, fH)
	a = m.M
	if cn == -1 {
		A = P
		q = J
		B = 330
		C = 0
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if cn == 0 {
		goto n
	}
	cq = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[614])))
	aS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[621])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fI, aS, fJ)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		u = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr + 1
	u = ac
aa:
	fN = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[625])))
	fO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cv == 0 {
		goto bm
	}
	fP = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, u, cu)
	a = m.M
	v = fP
bn:
	if v == 0 {
		a0 = u
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	fR = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[628])))
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cz == 0 {
		goto bo
	}
	fT = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, v, cy)
	a = m.M
	h = fT
bp:
	cA = 331
	if h == 0 {
		K = b
		L = cA
		N = v
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto ac
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fV = m.G14
	if aT != fV {
		goto bq
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD <= 1073741823 {
		goto br
	}
	D = h
p:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[629])))
	Q = m.Env.PyUnicode_Concat(m, f9, D)
	a = m.M
	if Q == 0 {
		K = b
		L = cA
		N = D
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	cI = Fn8763(m, c+28, Q)
	a = m.M
	if cI == 0 {
		a0 = Q
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cI
	cL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
n:
	cN = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[614])))
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[615])))
	gb = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, ga, aW, gb)
	a = m.M
	if ad == 0 {
		goto bs
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		w = ad
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
	w = ad
af:
	gf = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[619])))
	gg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if cS == 0 {
		goto bt
	}
	gh = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, w, cR)
	a = m.M
	j = gh
bu:
	if j != 0 {
		goto bv
	}
	cT = 0
	E = cT
	F = 333
	G = cT
	H = w
	goto c
o:
	A = P
	q = a0
	B = 331
	C = 0
	goto b
bl:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ag
	}
	fK = m.G18
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cs, fL)
	a = m.M
	if fM != 0 {
		goto bw
	}
	d = b
	e = 331
	goto a
ag:
	ct = Fn8770(m, aS)
	a = m.M
	if ct != 0 {
		u = ct
		goto aa
	}
	d = b
	e = 331
	goto a
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bm:
	fQ = m.Env.PyObject_GetAttr(m, u, cu)
	a = m.M
	v = fQ
	goto bn
bo:
	fU = m.Env.PyObject_GetAttr(m, v, cy)
	a = m.M
	h = fU
	goto bp
ah:
	if 1073741823 < aU {
		D = au
		goto p
	}
	cF = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		D = au
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = au
	goto p
bq:
	fW = m.G12
	if aT != fW {
		goto bx
	}
	fX = m.G12
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	at = fZ
ai:
	if at == 0 {
		a0 = h
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	au = at
	aU = f7
	goto ah
br:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	au = h
	aU = cE
	goto ah
bx:
	f0 = m.G34
	if aT == f0 {
		f1 = m.G34
		f2 = *(*int32)(unsafe.Add(a, uint32(f1)+44))
		f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		at = f3
		goto ai
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[627])))
	f6 = m.Env.PyObject_Format(m, h, f5)
	a = m.M
	at = f6
	goto ai
q:
	A = j
	q = j
	B = 333
	C = 0
	goto b
r:
	d = b
	e = 333
	goto a
bs:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto by
	}
	gc = m.G18
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cP, gd)
	a = m.M
	if ge == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cQ = Fn8770(m, aW)
	a = m.M
	if cQ == 0 {
		goto r
	}
	w = cQ
	goto af
bt:
	gi = m.Env.PyObject_GetAttr(m, w, cR)
	a = m.M
	j = gi
	goto bu
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cW + 1
bz:
	cX = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[614])))
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[630])))
	gk = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gj, aX, gk)
	a = m.M
	if ae == 0 {
		goto bA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		x = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cY + 1
	x = ae
ak:
	gp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gq = m.G23
	if gp == gq {
		goto bB
	}
	af = x
	c5 = -2147483647
	c6 = c + 4
	R = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gs
	ag = Fn8760(m, af, c6, c5)
	a = m.M
	if R == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	if ag == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	gt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gt
	db = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	dc = m.Env.PyObject_VectorcallMethod(m, gv, c, int32(-2147483644), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if dc != 0 {
		O = b
		az = dc
		goto g
	}
	goto r
bA:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bD
	}
	gl = m.G18
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cZ, gm)
	a = m.M
	if gn == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c0 = Fn8770(m, aX)
	a = m.M
	if c0 == 0 {
		goto q
	}
	x = c0
	goto ak
bB:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c1 + 1
bE:
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2 + 1
bF:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto ap
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	af = aY
	c5 = 2
	c6 = c
	R = aZ
	goto bC
aS:
	gz = m.Env.PyObject_GetAttr(m, y, dk)
	a = m.M
	k = gz
	goto aT
aU:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < do {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = do + 1
bG:
	dp = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[614])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[634])))
	gB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gA, a1, gB)
	a = m.M
	if ah == 0 {
		goto bH
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		S = ah
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dq + 1
	S = ah
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	dt = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	du = m.Env.PyObject_VectorcallMethod(m, gG, c, int32(-2147483645), int32(0))
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if du != 0 {
		O = b
		az = du
		goto g
	}
	d = b
	e = 323
	goto a
av:
	E = k
	F = 323
	G = 0
	H = k
	goto c
bH:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bI
	}
	gC = m.G18
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dr, gD)
	a = m.M
	if gE == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	ds = Fn8770(m, a1)
	a = m.M
	if ds == 0 {
		goto av
	}
	S = ds
	goto ar
aK:
	gK = m.Env.PyObject_GetAttr(m, z, dB)
	a = m.M
	o = gK
	goto aL
aM:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	dH = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	dI = m.Env.PyObject_VectorcallMethod(m, gM, c, int32(-2147483645), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto t
	}
	a2 = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		dL = a2
		goto bK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK
bK:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if dI != 0 {
		O = b
		az = dI
		goto g
	}
	d = b
	e = 320
	goto a
}
func Fn9591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, dE, b, dF, an, ao, aV, ap, dG, dH, r, X, dI, dJ, dK, Y int32
	var aW, c, z, aX, dL, aq, dM, H, aY, Z, dN, dO, dP, aZ, a0, a1 int32
	var dQ, dR, dS, a2, ar, a3, a4, s, dT, a5, dU, a6, dV, dW, h, as int32
	var a7, a8, dX, dY, aa, at, a9, ba, bb, bc, I, t, bd, be, dZ, bf int32
	var d0, k, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, au, bq, br, bs int32
	var d1, bt, d2, bu, d3, d4, g, bv, bw, bx, d5, d6, J, by, av, bz int32
	var bA, bB, aw, bC, bD, ax, bE, d7, ay, d8, K, bF, bG, d9, ea, eb int32
	var bH, az, l, ec, ed, ab, ac, bI, bJ, bK, bL, L, A, bM, bN, bO int32
	var u, bP, bQ, bR, bS, bT, bU, bV, ee, bW, ef, bX, eg, eh, bY, bZ int32
	var b0, b1, aA, b2, ei, aB, ej, N, b3, b4, ek, el, em, b5, aC, n int32
	var en, b6, eo, b7, ep, eq, B, aD, er, es, ad, ae, b8, b9, ca, cb int32
	var O, C, cc, cd, v, ce, cf, cg, ch, ci, cj, aE, et, ck, eu, cl int32
	var ev, ew, cm, cn, co, cp, cq, ex, aF, ey, P, cr, cs, ez, eA, eB int32
	var aG, i, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, aH, eG, eH, Q int32
	var cz, cA, cB, cC, cD, eI, aI, eJ, R, cE, cF, eK, eL, eM, aJ, o int32
	var eN, cG, cH, w, eO, cI, cJ, eP, eQ, cK, f, eR, cL, cM, x, cN int32
	var cO, cP, af, eS, y, cQ, eT, ag, aK, cR, cS, cT, cU, S, D, cV int32
	var cW, cX, T, cY, cZ, c0, c1, c2, c3, c4, aL, c5, c6, ah, eU, eV int32
	var E, eW, c7, eX, c8, eY, eZ, p, e0, aM, aN, c9, aO, aP, aQ, U int32
	var j, da, db, dc, dd, e1, e2, e3, e4, de, df, dg, dh, ai, e5, e6 int32
	var e7, e8, e9, V, di, dj, fa, aR, dk, dl, fb, aS, fc, fd, fe, dm int32
	var dn, ff, fg, aT, do, dp, F, fh, fi, fj, dq, dr, ds, d, e, aj int32
	var dt, du, dv, dw, q, ak, dx, dy, al, dz, dA, dB, G, am, dC, dD int32
	var W int32
	var fk int64
	_, _ = dK, dP
	aU = 0
	dE = m.G0
	b = dE - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	dF = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	if l3 == aU {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 100125
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, Z+99579, b)
	a = m.M
c:
	a4 = m.G1
	Fn9343(m, a4+76269, 1530, a4+2269)
	a = m.M
	W = 0
e:
	m.G0 = b + 112
	return W
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		W = G
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		W = G
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		W = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	W = G
	goto e
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if al == 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	dB = m.G1
	Fn9343(m, dB+76269, q, dB+2269)
	a = m.M
	G = 0
	goto h
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if d == 0 {
		q = e
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		q = e
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = e
	goto b
v:
	dT = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[638])))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if a6 == 0 {
		goto ag
	}
	dV = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, s, a5)
	a = m.M
	h = dV
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	as = 1531
	if h == 0 {
		F = as
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = m.G23
	if dX == dY {
		goto ai
	}
	I = h
	t = 0
	bd = b + 64 | 4
	be = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	bf = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	k = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	if k == 0 {
		d = t
		e = as
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ak:
	bh = m.Env.PyObject_Vectorcall(m, I, bd, be, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if t == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if bh == bp {
		d = bm
		e = as
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	d1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[641])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bu == bs {
		goto al
	}
	d3 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	g = d3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bv = 1532
	if g == 0 {
		F = bv
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
an:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	J = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if by < 1073741824 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
m:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	if J == aw {
		d = aw
		e = bv
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto A
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	bE = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[636])))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[643])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, ay, d8)
	a = m.M
	if K == ax {
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	l = K
ar:
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ed = m.G23
	if ec == ed {
		goto as
	}
	L = l
	A = 0
	bM = b + 68
	bN = -2147483648
at:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	u = Fn9355(m, L, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if A == bO {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto n
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto B
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = 1533
	if u == bU {
		d = bR
		e = bV
		goto a
	}
	ee = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[644])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ef)+76))
	if bX == 0 {
		goto au
	}
	eg = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, u)
	a = m.M
	bY = eg
av:
	bZ = 0
	if bY < bZ {
		d = bZ
		e = bV
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto C
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	b2 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[636])))
	aB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[645])))
	ej = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aB, ej)
	a = m.M
	if N == aA {
		goto aw
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	n = N
ay:
	en = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[644])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if b7 == 0 {
		goto az
	}
	ep = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	B = ep
aA:
	aD = 1534
	if B == 0 {
		F = aD
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G23
	if er == es {
		goto aB
	}
	O = n
	C = 0
	cc = b + 68
	cd = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	v = Fn9355(m, O, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if C == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if v == aE {
		d = aE
		e = aD
		goto a
	}
	et = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[646])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if cl == 0 {
		goto aD
	}
	ev = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, v)
	a = m.M
	cm = ev
aE:
	cn = 0
	if cm < cn {
		d = cn
		e = aD
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cq = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[636])))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[647])))
	ey = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aF, ey)
	a = m.M
	if P == 0 {
		goto aF
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cr {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cr + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	i = P
aH:
	eC = m.G9
	if i == eC {
		goto G
	}
	eD = m.G10
	if i == eD {
		goto G
	}
	eE = m.G5
	if i != eE {
		goto aI
	}
G:
	eF = m.G9
	cv = base.B2i32(i == eF)
aJ:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if cv == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aK:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, eH, b+64, int32(-2147483647), aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto I
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Q != 0 {
		goto aL
	}
	d = aH
	e = 1536
	goto a
aM:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto J
	}
	dQ = m.G18
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, a1, dR)
	a = m.M
	if dS != 0 {
		goto aN
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = a2
aO:
	d = a3
	e = 1531
	goto a
aP:
	if r == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
p:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	aX = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[636])))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[637])))
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aq, dM)
	a = m.M
	if H == z {
		goto aM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	s = H
	goto v
t:
	if l2 != 1 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	c = Y
	goto p
u:
	ap = 0
	dG = m.G1
	dH = Fn9435(m, l3, l1+l2<<2, b+64, ap, b+60, l2, an, dG+76841, ap)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dH < ap {
		goto aP
	}
	if l2 != 0 {
		c = r
		goto p
	}
	if r != 0 {
		c = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 100125
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, X+99579, b+32)
	a = m.M
	goto c
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto u
J:
	ar = Fn9362(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar != 0 {
		s = ar
		goto v
	}
	a3 = 0
	goto aO
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ag:
	dW = m.Env.PyObject_GetAttr(m, s, a5)
	a = m.M
	h = dW
	goto ah
g:
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		G = dq
		goto h
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	G = ds
	goto h
aT:
	Fn9327(m, aO)
	a = m.M
	Fn9327(m, aP)
	a = m.M
	Fn9327(m, aQ)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9345(m, ah, fh, fi, fj)
	a = m.M
	goto g
d:
	d = 0
	e = F
	goto a
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a9 + 1
aU:
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	I = aa
	t = at
	bd = b + 64
	be = 2
	goto aj
al:
	d4 = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	g = d4
	goto am
ao:
	av = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bA = av
aX:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto m
aW:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz
	goto aX
ap:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	d9 = m.G18
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bG, ea)
	a = m.M
	if eb != 0 {
		goto aY
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	d = bH
	e = 1533
	goto a
L:
	az = Fn9362(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	if az != 0 {
		l = az
		goto ar
	}
	d = 0
	e = 1533
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
as:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bI + 1
aZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	L = ac
	A = ab
	bM = b + 64
	bN = 1
	goto at
au:
	eh = m.Env.PyObject_SetAttr(m, c, bW, u)
	a = m.M
	bY = eh
	goto av
aw:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto N
	}
	ek = m.G18
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, b4, el)
	a = m.M
	if em != 0 {
		goto a1
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	d = b5
	e = 1534
	goto a
N:
	aC = Fn9362(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	if aC != 0 {
		n = aC
		goto ay
	}
	d = 0
	e = 1534
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
az:
	eq = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	B = eq
	goto aA
aB:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b8 + 1
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	O = ae
	C = ad
	cc = b + 64
	cd = 2
	goto aC
aD:
	ew = m.Env.PyObject_SetAttr(m, c, ck, v)
	a = m.M
	cm = ew
	goto aE
aF:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto P
	}
	ez = m.G18
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, cs, eA)
	a = m.M
	if eB != 0 {
		goto a4
	}
	q = 1535
	goto b
P:
	aG = Fn9362(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	if aG != 0 {
		i = aG
		goto aH
	}
	q = 1535
	goto b
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aI:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ct <= cu {
		cv = cu
		goto aJ
	}
	d = ct
	e = 1535
	goto a
f:
	cD = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[636])))
	aI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[649])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aI, eJ)
	a = m.M
	if R == 0 {
		goto a5
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cE + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	o = R
a7:
	eN = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[650])))
	w = m.Env.X_PyType_Lookup(m, cG, cH)
	a = m.M
	if w == 0 {
		goto a8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eO)+136))
	if cI != 0 {
		goto a9
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		f = w
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
	f = w
Q:
	eR = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[651])))
	x = m.Env.X_PyType_Lookup(m, cL, cM)
	a = m.M
	if x == 0 {
		goto ba
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+136))
	if cO != 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cP + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	y = x
	cQ = cN
bd:
	eT = m.G23
	if cQ == eT {
		goto be
	}
	S = y
	D = 0
	cV = b + 68
	cW = -2147483648
bf:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	T = Fn9355(m, S, cV, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if D == cX {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto R
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	if T == c2 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto T
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9341(m, ah, b+96, b+92, b+88)
	a = m.M
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[652])))
	E = Fn9347(m, eV)
	a = m.M
	if E == 0 {
		aM = aL
		goto U
	}
	eW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[644])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if c8 == 0 {
		goto bg
	}
	eY = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	p = eY
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	if p == 0 {
		aM = aL
		goto U
	}
	e0 = m.Env.PyObject_SetItem(m, E, p, c)
	a = m.M
	if 0 <= e0 {
		goto bi
	}
	aM = p
U:
	Fn9327(m, E)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Fn9327(m, aM)
	a = m.M
	c9 = m.G1
	Fn9343(m, c9+76269, 1538, c9+2269)
	a = m.M
	Fn9344(m, ah, b+104, b+108, b+100)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == aN {
		goto s
	}
	j = Fn9356(m, f, U, 0)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto V
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	if j == 0 {
		goto s
	}
	e1 = m.G9
	if j == e1 {
		goto X
	}
	e2 = m.G10
	if j == e2 {
		goto X
	}
	e3 = m.G5
	if j != e3 {
		goto bj
	}
X:
	e4 = m.G9
	aR = base.B2i32(j == e4)
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if aR < 0 {
		goto s
	}
	if aR != 0 {
		goto aT
	}
	fb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, fb, aO, aP, aQ)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
s:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9345(m, ah, fc, fd, fe)
	a = m.M
	d = aN
	e = 1537
	goto a
aL:
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC
	if cC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto f
a5:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto Z
	}
	eK = m.G18
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cF, eL)
	a = m.M
	if eM != 0 {
		goto bl
	}
	q = 1537
	goto b
Z:
	aJ = Fn9362(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	if aJ != 0 {
		o = aJ
		goto a7
	}
	q = 1537
	goto b
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a9:
	cK = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, w, o, cG)
	a = m.M
	if cK != 0 {
		f = cK
		goto Q
	}
	d = 0
	e = 1537
	goto a
a8:
	eP = m.G4
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetObject(m, eQ, cH)
	a = m.M
	d = 0
	e = 1537
	goto a
r:
	aT = 1537
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		F = aT
		goto d
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		F = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	F = aT
	goto d
ba:
	ff = m.G4
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetObject(m, fg, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto r
bb:
	af = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, x, o, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	if af == 0 {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	y = af
	cQ = eS
	goto bd
be:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR + 1
bm:
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	S = ag
	D = aK
	cV = b + 64
	cW = 1
	goto bf
bo:
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dn
	if dn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto g
bj:
	fa = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aR = fa
	goto bk
bi:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto ab
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto ac
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9327(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9327(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9327(m, e7)
	a = m.M
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[653])))
	V = Fn9356(m, f, e9, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto ad
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if V != 0 {
		goto bo
	}
	d = 0
	e = 1537
	goto a
bg:
	eZ = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	p = eZ
	goto bh
}

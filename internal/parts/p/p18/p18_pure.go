//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p17"
	"unsafe"
)

func Fn359(m *base.Module, l0 int32) int32 {
	return l0 + 160
}
func Fn1082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dx, b, bw, dy, dz, dA, bV, dB, dC, v, dD, dE, bW, dF, bx, dG int32
	var dH, dI, bX, dJ, aU, by, dK, dL, bY, dM, bz, dN, dO, dP, bZ, dQ int32
	var aV, b0, dR, dS, b1, x, b2, bA, w, b3, bB, aY, dT, r, b4, ao int32
	var a1, bc, dU, dV, dW, dX, dY, bd, b5, dZ, b6, s, d0, d1, b7, b8 int32
	var bC, d2, be, d3, aW, bD, b9, d4, ca, bE, d5, d6, d7, d8, d9, cb int32
	var ea, cc, cd, eb, ec, ed, a2, ee, ef, eg, bf, eh, ei, ej, ek, el int32
	var em, ce, en, cf, t, eo, ep, aZ, bF, cg, eq, er, es, ch, ci, et int32
	var eu, ev, a3, ew, ex, ey, cj, bg, ez, ck, eA, eB, eC, cl, eD, cm int32
	var u, eE, eF, eG, a4, cn, ap, a5, bh, co, cp, cq, bi, cr, cs, eH int32
	var ct, a6, cu, cv, eI, cw, eJ, cx, cy, cz, cA, eK, eL, aX, bj, bG int32
	var bH, cB, cC, a0, cD, cE, bk, cF, cG, cH, eM, cI, cJ, cK, cL, cM int32
	var cN, cO, bl, eN, eO, cP, eP, cQ, cR, bI, cS, bJ, bK, bL, cT, bM int32
	var cU, cV, cW, cX, bN, cY, cZ, eQ, eR, c0, c1, eS, bO, c2, eT, c3 int32
	var c4, aq, ar, bP, c5, c6, bQ, bR, c7, eU, eV, eW, P, eX, c8, c9 int32
	var da, bm, eY, eZ, db, e0, dc, dd, bn, de, df, dg, dh, di int32
	var e1, e2, e3, e4, e5, e6, e7, a7, a8, c, d, e, f, g, h, i int64
	var Q, as, R, bo, dj, S, at, dk, T, au, y, U, bp, av, bq, dl int64
	var V, aw, dm, W, ax, z, ay, X, az, Y, aA, A, aB, Z, aC, aa int64
	var aD, B, aE, e8, e9, a9, ba, j, k, l, n, o, p, q, ab, aF int64
	var ac, br, dn, ad, aG, do, ae, aH, C, af, bs, aI, bt, dp, ag, aJ int64
	var dq, ah, aK, D, aL, ai, aM, aj, aN, E, aO, ak, aP, al, aQ, F int64
	var aR, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, bu, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, am, G, H, I, J, K, L, N, aS, O, an int64
	var aT, dr, ds, bS, dt, bb, fJ, bT, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, bU, fT, du, dv, bv, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, dw, f6, f7, f8 int64
	_ = eG
	dx = m.G0
	b = dx - 304
	m.G0 = b
	bw = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = e1
	dy = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 303
	if dy != 2 {
		goto t
	}
	bV = bw + 507780
u:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1090(m, b+256, dB, bV)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dC != 1 {
		goto v
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 304
	return
t:
	dz = m.G1
	dA = Fn272(m, dz+507776, b+192)
	a = m.M
	bV = dA
	goto u
w:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	v = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dD == 0 {
		goto x
	}
	dE = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[2])))
	if bW != 0 {
		bx = bW
		goto y
	}
	dF = Fn267(m)
	a = m.M
	bx = dF
y:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(bx)))
	bX = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[3])))
	if bX != 0 {
		aU = bX
		goto z
	}
	dJ = Fn268(m)
	a = m.M
	aU = dJ
z:
	by = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, dI)
	a = m.M
	e6 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	a7 = *(*int64)(unsafe.Add(a, uint32(aU+8)))
	a8 = a7 ^ base.I64_extend_i32_u(dL)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	Q = -6364136223846793006
	as = (a8<<(uint(c)%64) | a8&d<<(uint(e)%64) | (a8&f<<(uint(g)%64) | a8&h<<(uint(i)%64)) | (int64(uint64(a7)>>(uint(i)%64))&h | int64(uint64(a7)>>(uint(g)%64))&f | (int64(uint64(a7)>>(uint(e)%64))&d | int64(uint64(a7)>>(uint(c)%64))))) * Q
	R = 3278503208170049880
	bo = as<<(uint(c)%64) | as&d<<(uint(e)%64) | (as&f<<(uint(g)%64) | as&h<<(uint(i)%64)) | (int64(uint64(as)>>(uint(i)%64))&h | int64(uint64(as)>>(uint(g)%64))&f | (int64(uint64(as)>>(uint(e)%64))&d | int64(uint64(as)>>(uint(c)%64)))) ^ a8*R
	dj = *(*int64)(unsafe.Add(a, uint32(aU)+56))
	S = bo ^ dj
	at = (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) * Q
	dk = *(*int64)(unsafe.Add(a, uint32(aU)+32))
	T = S*R ^ (at<<(uint(c)%64) | at&d<<(uint(e)%64) | (at&f<<(uint(g)%64) | at&h<<(uint(i)%64)) | (int64(uint64(at)>>(uint(i)%64))&h | int64(uint64(at)>>(uint(g)%64))&f | (int64(uint64(at)>>(uint(e)%64))&d | int64(uint64(at)>>(uint(c)%64))))) ^ dk
	au = (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))) * Q
	y = au<<(uint(c)%64) | au&d<<(uint(e)%64) | (au&f<<(uint(g)%64) | au&h<<(uint(i)%64)) | (int64(uint64(au)>>(uint(i)%64))&h | int64(uint64(au)>>(uint(g)%64))&f | (int64(uint64(au)>>(uint(e)%64))&d | int64(uint64(au)>>(uint(c)%64)))) ^ T*R
	U = *(*int64)(unsafe.Add(a, uint32(aU)))
	bp = U ^ -1
	av = (y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))) * bp
	bq = U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(av<<(uint(c)%64)|av&d<<(uint(e)%64)|(av&f<<(uint(g)%64)|av&h<<(uint(i)%64))|(int64(uint64(av)>>(uint(i)%64))&h|int64(uint64(av)>>(uint(g)%64))&f|(int64(uint64(av)>>(uint(e)%64))&d|int64(uint64(av)>>(uint(c)%64))))^y*bq, y)
	dl = *(*int64)(unsafe.Add(a, uint32(aU)+48))
	V = bo ^ dl
	aw = (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) * Q
	dm = *(*int64)(unsafe.Add(a, uint32(aU)+40))
	W = V*R ^ (aw<<(uint(c)%64) | aw&d<<(uint(e)%64) | (aw&f<<(uint(g)%64) | aw&h<<(uint(i)%64)) | (int64(uint64(aw)>>(uint(i)%64))&h | int64(uint64(aw)>>(uint(g)%64))&f | (int64(uint64(aw)>>(uint(e)%64))&d | int64(uint64(aw)>>(uint(c)%64))))) ^ dm
	ax = (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))) * Q
	z = ax<<(uint(c)%64) | ax&d<<(uint(e)%64) | (ax&f<<(uint(g)%64) | ax&h<<(uint(i)%64)) | (int64(uint64(ax)>>(uint(i)%64))&h | int64(uint64(ax)>>(uint(g)%64))&f | (int64(uint64(ax)>>(uint(e)%64))&d | int64(uint64(ax)>>(uint(c)%64)))) ^ W*R
	ay = (z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))) * bp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(ay<<(uint(c)%64)|ay&d<<(uint(e)%64)|(ay&f<<(uint(g)%64)|ay&h<<(uint(i)%64))|(int64(uint64(ay)>>(uint(i)%64))&h|int64(uint64(ay)>>(uint(g)%64))&f|(int64(uint64(ay)>>(uint(e)%64))&d|int64(uint64(ay)>>(uint(c)%64))))^z*bq, z)
	X = bo ^ dm
	az = (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) * Q
	Y = dj ^ (X*R ^ (az<<(uint(c)%64) | az&d<<(uint(e)%64) | (az&f<<(uint(g)%64) | az&h<<(uint(i)%64)) | (int64(uint64(az)>>(uint(i)%64))&h | int64(uint64(az)>>(uint(g)%64))&f | (int64(uint64(az)>>(uint(e)%64))&d | int64(uint64(az)>>(uint(c)%64))))))
	aA = (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))) * Q
	A = aA<<(uint(c)%64) | aA&d<<(uint(e)%64) | (aA&f<<(uint(g)%64) | aA&h<<(uint(i)%64)) | (int64(uint64(aA)>>(uint(i)%64))&h | int64(uint64(aA)>>(uint(g)%64))&f | (int64(uint64(aA)>>(uint(e)%64))&d | int64(uint64(aA)>>(uint(c)%64)))) ^ Y*R
	aB = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * bp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(aB<<(uint(c)%64)|aB&d<<(uint(e)%64)|(aB&f<<(uint(g)%64)|aB&h<<(uint(i)%64))|(int64(uint64(aB)>>(uint(i)%64))&h|int64(uint64(aB)>>(uint(g)%64))&f|(int64(uint64(aB)>>(uint(e)%64))&d|int64(uint64(aB)>>(uint(c)%64))))^A*bq, A)
	Z = bo ^ dk
	aC = (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) * Q
	aa = dl ^ (Z*R ^ (aC<<(uint(c)%64) | aC&d<<(uint(e)%64) | (aC&f<<(uint(g)%64) | aC&h<<(uint(i)%64)) | (int64(uint64(aC)>>(uint(i)%64))&h | int64(uint64(aC)>>(uint(g)%64))&f | (int64(uint64(aC)>>(uint(e)%64))&d | int64(uint64(aC)>>(uint(c)%64))))))
	aD = (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) * Q
	B = aD<<(uint(c)%64) | aD&d<<(uint(e)%64) | (aD&f<<(uint(g)%64) | aD&h<<(uint(i)%64)) | (int64(uint64(aD)>>(uint(i)%64))&h | int64(uint64(aD)>>(uint(g)%64))&f | (int64(uint64(aD)>>(uint(e)%64))&d | int64(uint64(aD)>>(uint(c)%64)))) ^ aa*R
	aE = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * bp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(aE<<(uint(c)%64)|aE&d<<(uint(e)%64)|(aE&f<<(uint(g)%64)|aE&h<<(uint(i)%64))|(int64(uint64(aE)>>(uint(i)%64))&h|int64(uint64(aE)>>(uint(g)%64))&f|(int64(uint64(aE)>>(uint(e)%64))&d|int64(uint64(aE)>>(uint(c)%64))))^B*bq, B)
	bY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	if bY != 0 {
		bz = bY
		goto A
	}
	dM = Fn267(m)
	a = m.M
	bz = dM
A:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bz)))
	bZ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[3])))
	if bZ != 0 {
		aV = bZ
		goto B
	}
	dQ = Fn268(m)
	a = m.M
	aV = dQ
B:
	b0 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dS = m.T0[dR].(func(*base.Module, int32) int32)(m, dP)
	a = m.M
	e8 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e9
	a9 = *(*int64)(unsafe.Add(a, uint32(aV+8)))
	ba = a9 ^ base.I64_extend_i32_u(dS)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	ab = -6364136223846793006
	aF = (ba<<(uint(j)%64) | ba&k<<(uint(l)%64) | (ba&n<<(uint(o)%64) | ba&p<<(uint(q)%64)) | (int64(uint64(a9)>>(uint(q)%64))&p | int64(uint64(a9)>>(uint(o)%64))&n | (int64(uint64(a9)>>(uint(l)%64))&k | int64(uint64(a9)>>(uint(j)%64))))) * ab
	ac = 3278503208170049880
	br = aF<<(uint(j)%64) | aF&k<<(uint(l)%64) | (aF&n<<(uint(o)%64) | aF&p<<(uint(q)%64)) | (int64(uint64(aF)>>(uint(q)%64))&p | int64(uint64(aF)>>(uint(o)%64))&n | (int64(uint64(aF)>>(uint(l)%64))&k | int64(uint64(aF)>>(uint(j)%64)))) ^ ba*ac
	dn = *(*int64)(unsafe.Add(a, uint32(aV)+56))
	ad = br ^ dn
	aG = (ad<<(uint(j)%64) | ad&k<<(uint(l)%64) | (ad&n<<(uint(o)%64) | ad&p<<(uint(q)%64)) | (int64(uint64(ad)>>(uint(q)%64))&p | int64(uint64(ad)>>(uint(o)%64))&n | (int64(uint64(ad)>>(uint(l)%64))&k | int64(uint64(ad)>>(uint(j)%64))))) * ab
	do = *(*int64)(unsafe.Add(a, uint32(aV)+32))
	ae = ad*ac ^ (aG<<(uint(j)%64) | aG&k<<(uint(l)%64) | (aG&n<<(uint(o)%64) | aG&p<<(uint(q)%64)) | (int64(uint64(aG)>>(uint(q)%64))&p | int64(uint64(aG)>>(uint(o)%64))&n | (int64(uint64(aG)>>(uint(l)%64))&k | int64(uint64(aG)>>(uint(j)%64))))) ^ do
	aH = (ae<<(uint(j)%64) | ae&k<<(uint(l)%64) | (ae&n<<(uint(o)%64) | ae&p<<(uint(q)%64)) | (int64(uint64(ae)>>(uint(q)%64))&p | int64(uint64(ae)>>(uint(o)%64))&n | (int64(uint64(ae)>>(uint(l)%64))&k | int64(uint64(ae)>>(uint(j)%64))))) * ab
	C = aH<<(uint(j)%64) | aH&k<<(uint(l)%64) | (aH&n<<(uint(o)%64) | aH&p<<(uint(q)%64)) | (int64(uint64(aH)>>(uint(q)%64))&p | int64(uint64(aH)>>(uint(o)%64))&n | (int64(uint64(aH)>>(uint(l)%64))&k | int64(uint64(aH)>>(uint(j)%64)))) ^ ae*ac
	af = *(*int64)(unsafe.Add(a, uint32(aV)))
	bs = af ^ -1
	aI = (C<<(uint(j)%64) | C&k<<(uint(l)%64) | (C&n<<(uint(o)%64) | C&p<<(uint(q)%64)) | (int64(uint64(C)>>(uint(q)%64))&p | int64(uint64(C)>>(uint(o)%64))&n | (int64(uint64(C)>>(uint(l)%64))&k | int64(uint64(C)>>(uint(j)%64))))) * bs
	bt = af<<(uint(j)%64) | af&k<<(uint(l)%64) | (af&n<<(uint(o)%64) | af&p<<(uint(q)%64)) | (int64(uint64(af)>>(uint(q)%64))&p | int64(uint64(af)>>(uint(o)%64))&n | (int64(uint64(af)>>(uint(l)%64))&k | int64(uint64(af)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(aI<<(uint(j)%64)|aI&k<<(uint(l)%64)|(aI&n<<(uint(o)%64)|aI&p<<(uint(q)%64))|(int64(uint64(aI)>>(uint(q)%64))&p|int64(uint64(aI)>>(uint(o)%64))&n|(int64(uint64(aI)>>(uint(l)%64))&k|int64(uint64(aI)>>(uint(j)%64))))^C*bt, C)
	dp = *(*int64)(unsafe.Add(a, uint32(aV)+48))
	ag = br ^ dp
	aJ = (ag<<(uint(j)%64) | ag&k<<(uint(l)%64) | (ag&n<<(uint(o)%64) | ag&p<<(uint(q)%64)) | (int64(uint64(ag)>>(uint(q)%64))&p | int64(uint64(ag)>>(uint(o)%64))&n | (int64(uint64(ag)>>(uint(l)%64))&k | int64(uint64(ag)>>(uint(j)%64))))) * ab
	dq = *(*int64)(unsafe.Add(a, uint32(aV)+40))
	ah = ag*ac ^ (aJ<<(uint(j)%64) | aJ&k<<(uint(l)%64) | (aJ&n<<(uint(o)%64) | aJ&p<<(uint(q)%64)) | (int64(uint64(aJ)>>(uint(q)%64))&p | int64(uint64(aJ)>>(uint(o)%64))&n | (int64(uint64(aJ)>>(uint(l)%64))&k | int64(uint64(aJ)>>(uint(j)%64))))) ^ dq
	aK = (ah<<(uint(j)%64) | ah&k<<(uint(l)%64) | (ah&n<<(uint(o)%64) | ah&p<<(uint(q)%64)) | (int64(uint64(ah)>>(uint(q)%64))&p | int64(uint64(ah)>>(uint(o)%64))&n | (int64(uint64(ah)>>(uint(l)%64))&k | int64(uint64(ah)>>(uint(j)%64))))) * ab
	D = aK<<(uint(j)%64) | aK&k<<(uint(l)%64) | (aK&n<<(uint(o)%64) | aK&p<<(uint(q)%64)) | (int64(uint64(aK)>>(uint(q)%64))&p | int64(uint64(aK)>>(uint(o)%64))&n | (int64(uint64(aK)>>(uint(l)%64))&k | int64(uint64(aK)>>(uint(j)%64)))) ^ ah*ac
	aL = (D<<(uint(j)%64) | D&k<<(uint(l)%64) | (D&n<<(uint(o)%64) | D&p<<(uint(q)%64)) | (int64(uint64(D)>>(uint(q)%64))&p | int64(uint64(D)>>(uint(o)%64))&n | (int64(uint64(D)>>(uint(l)%64))&k | int64(uint64(D)>>(uint(j)%64))))) * bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_rotl(aL<<(uint(j)%64)|aL&k<<(uint(l)%64)|(aL&n<<(uint(o)%64)|aL&p<<(uint(q)%64))|(int64(uint64(aL)>>(uint(q)%64))&p|int64(uint64(aL)>>(uint(o)%64))&n|(int64(uint64(aL)>>(uint(l)%64))&k|int64(uint64(aL)>>(uint(j)%64))))^D*bt, D)
	ai = br ^ dq
	aM = (ai<<(uint(j)%64) | ai&k<<(uint(l)%64) | (ai&n<<(uint(o)%64) | ai&p<<(uint(q)%64)) | (int64(uint64(ai)>>(uint(q)%64))&p | int64(uint64(ai)>>(uint(o)%64))&n | (int64(uint64(ai)>>(uint(l)%64))&k | int64(uint64(ai)>>(uint(j)%64))))) * ab
	aj = dn ^ (ai*ac ^ (aM<<(uint(j)%64) | aM&k<<(uint(l)%64) | (aM&n<<(uint(o)%64) | aM&p<<(uint(q)%64)) | (int64(uint64(aM)>>(uint(q)%64))&p | int64(uint64(aM)>>(uint(o)%64))&n | (int64(uint64(aM)>>(uint(l)%64))&k | int64(uint64(aM)>>(uint(j)%64))))))
	aN = (aj<<(uint(j)%64) | aj&k<<(uint(l)%64) | (aj&n<<(uint(o)%64) | aj&p<<(uint(q)%64)) | (int64(uint64(aj)>>(uint(q)%64))&p | int64(uint64(aj)>>(uint(o)%64))&n | (int64(uint64(aj)>>(uint(l)%64))&k | int64(uint64(aj)>>(uint(j)%64))))) * ab
	E = aN<<(uint(j)%64) | aN&k<<(uint(l)%64) | (aN&n<<(uint(o)%64) | aN&p<<(uint(q)%64)) | (int64(uint64(aN)>>(uint(q)%64))&p | int64(uint64(aN)>>(uint(o)%64))&n | (int64(uint64(aN)>>(uint(l)%64))&k | int64(uint64(aN)>>(uint(j)%64)))) ^ aj*ac
	aO = (E<<(uint(j)%64) | E&k<<(uint(l)%64) | (E&n<<(uint(o)%64) | E&p<<(uint(q)%64)) | (int64(uint64(E)>>(uint(q)%64))&p | int64(uint64(E)>>(uint(o)%64))&n | (int64(uint64(E)>>(uint(l)%64))&k | int64(uint64(E)>>(uint(j)%64))))) * bs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(aO<<(uint(j)%64)|aO&k<<(uint(l)%64)|(aO&n<<(uint(o)%64)|aO&p<<(uint(q)%64))|(int64(uint64(aO)>>(uint(q)%64))&p|int64(uint64(aO)>>(uint(o)%64))&n|(int64(uint64(aO)>>(uint(l)%64))&k|int64(uint64(aO)>>(uint(j)%64))))^E*bt, E)
	ak = br ^ do
	aP = (ak<<(uint(j)%64) | ak&k<<(uint(l)%64) | (ak&n<<(uint(o)%64) | ak&p<<(uint(q)%64)) | (int64(uint64(ak)>>(uint(q)%64))&p | int64(uint64(ak)>>(uint(o)%64))&n | (int64(uint64(ak)>>(uint(l)%64))&k | int64(uint64(ak)>>(uint(j)%64))))) * ab
	al = dp ^ (ak*ac ^ (aP<<(uint(j)%64) | aP&k<<(uint(l)%64) | (aP&n<<(uint(o)%64) | aP&p<<(uint(q)%64)) | (int64(uint64(aP)>>(uint(q)%64))&p | int64(uint64(aP)>>(uint(o)%64))&n | (int64(uint64(aP)>>(uint(l)%64))&k | int64(uint64(aP)>>(uint(j)%64))))))
	aQ = (al<<(uint(j)%64) | al&k<<(uint(l)%64) | (al&n<<(uint(o)%64) | al&p<<(uint(q)%64)) | (int64(uint64(al)>>(uint(q)%64))&p | int64(uint64(al)>>(uint(o)%64))&n | (int64(uint64(al)>>(uint(l)%64))&k | int64(uint64(al)>>(uint(j)%64))))) * ab
	F = aQ<<(uint(j)%64) | aQ&k<<(uint(l)%64) | (aQ&n<<(uint(o)%64) | aQ&p<<(uint(q)%64)) | (int64(uint64(aQ)>>(uint(q)%64))&p | int64(uint64(aQ)>>(uint(o)%64))&n | (int64(uint64(aQ)>>(uint(l)%64))&k | int64(uint64(aQ)>>(uint(j)%64)))) ^ al*ac
	aR = (F<<(uint(j)%64) | F&k<<(uint(l)%64) | (F&n<<(uint(o)%64) | F&p<<(uint(q)%64)) | (int64(uint64(F)>>(uint(q)%64))&p | int64(uint64(F)>>(uint(o)%64))&n | (int64(uint64(F)>>(uint(l)%64))&k | int64(uint64(F)>>(uint(j)%64))))) * bs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(aR<<(uint(j)%64)|aR&k<<(uint(l)%64)|(aR&n<<(uint(o)%64)|aR&p<<(uint(q)%64))|(int64(uint64(aR)>>(uint(q)%64))&p|int64(uint64(aR)>>(uint(o)%64))&n|(int64(uint64(aR)>>(uint(l)%64))&k|int64(uint64(aR)>>(uint(j)%64))))^F*bt, F)
	b1 = 0
	x = m.Env.PyList_New(m, b1)
	a = m.M
	if x == b1 {
		goto C
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	bA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bA == b2 {
		goto j
	}
	w = b + 264
	b3 = b + 136 | 4
	bB = 0
	aY = 0
D:
	dT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	r = *(*int32)(unsafe.Add(a, uint32(dT+bB<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b4 + 1
E:
	ao = m.Env.PyObject_Repr(m, r)
	a = m.M
	if ao != 0 {
		goto F
	}
	a1 = b + 264
	bc = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bc == 0 {
		goto G
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[6])))
	if dW == 2 {
		goto H
	}
	Fn187(m, b+303)
	a = m.M
H:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[7])))
	if dV == dY {
		goto I
	}
	bd = b + 264
	b5 = 0
	dZ = m.G0
	b6 = 48
	s = dZ - b6
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(b5)
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+47)) = uint8(d0)
	Fn3039(m, s+36, s+47)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(bd))) = fd
	m.G0 = s + b6
J:
	fe = *(*int64)(unsafe.Add(a, uint32(a1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cN == 0 {
		goto K
	}
	cO = cN
	bl = cM
L:
	eN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if eN == 0 {
		goto M
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	m.Env.Free(m, eO)
	a = m.M
M:
	cP = cO + -1
	if cP != 0 {
		cO = cP
		bl = bl + 12
		goto L
	}
K:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eP == 0 {
		goto N
	}
	m.Env.Free(m, cM)
	a = m.M
N:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bI == 0 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cS == 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fS = *(*int64)(unsafe.Add(a, uint32(bJ)))
	bK = bJ + 8
	bL = bJ
	cT = cS
	bU = (fS ^ -1) & -9187201950435737472
P:
	if bU != 0 {
		cX = bK
		bN = bL
		bv = bU
		goto Q
	}
	bM = bK
	cU = bL
R:
	cV = bM + 8
	cW = cU + -96
	fT = *(*int64)(unsafe.Add(a, uint32(bM)))
	du = -9187201950435737472
	dv = fT & du
	if dv == du {
		bM = cV
		cU = cW
		goto R
	}
	cX = cV
	bN = cW
	bv = dv ^ -9187201950435737472
Q:
	cY = 0
	cZ = bN + (cY-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bv)))>>3))*12
	eQ = *(*int32)(unsafe.Add(a, uint32(cZ+-12)))
	if eQ == cY {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cZ+-8)))
	m.Env.Free(m, eR)
	a = m.M
S:
	c0 = cT + -1
	if c0 != 0 {
		bK = cX
		bL = bN
		cT = c0
		bU = (bv + -1) & bv
		goto P
	}
O:
	c1 = bI * 12 & -8
	if c1+bI == -25 {
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, eS-c1+-16)
	a = m.M
m:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bO == 0 {
		goto a
	}
	c2 = bO << 3
	if c2+bO == -17 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, eT-c2+-8)
	a = m.M
	goto a
x:
	bn = m.Env.Malloc(m, int32(8))
	a = m.M
	if bn == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 33
	de = m.G1
	*(*int32)(unsafe.Add(a, uint32(bn))) = de + 60488
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bn
	dg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dg
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = de + 493408
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	aq = m.Env.Malloc(m, int32(48))
	a = m.M
	if aq == 0 {
		goto T
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(aq))) = fZ
	ar = m.Env.Malloc(m, int32(48))
	a = m.M
	if ar == 0 {
		goto U
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(ar))) = f5
	bP = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c6 = b + 192
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn416(m, c6, bQ, bR, bP+75104, 1)
	a = m.M
	c7 = m.G2
	dw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(c7+33)<<(uint(dw)%64) | base.I64_extend_i32_u(c6)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = base.I64_extend_i32_u(c7+8)<<(uint(dw)%64) | base.I64_extend_i32_u(bP+515084)
	Fn214(m, b+124, bP+30406, b+256)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if eU == 0 {
		goto V
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.Env.Free(m, eV)
	a = m.M
V:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = f6
	eW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eW
	P = m.Env.Malloc(m, int32(112))
	a = m.M
	if P == 0 {
		goto W
	}
	eX = 40
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967297
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+177))
	*(*int64)(unsafe.Add(a, uint32(P)+9)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = f8
	if c5 != 0 {
		goto X
	}
	c8 = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = c8
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9
	if bR == c9 {
		goto Z
	}
	da = bR
	bm = bQ
aa:
	eY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eY == 0 {
		goto ab
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	m.Env.Free(m, eZ)
	a = m.M
ab:
	db = da + -1
	if db != 0 {
		da = db
		bm = bm + 12
		goto aa
	}
Z:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e0 == 0 {
		goto ac
	}
	m.Env.Free(m, bQ)
	a = m.M
ac:
	if c5 != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
C:
	eM = m.G1
	Fn167(m, eM+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = bB + 1
	cG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bA) < uint32(cG) {
		goto ad
	}
	cH = cG
ae:
	if uint32(cF) < uint32(cH) {
		bB = cF
		aY = bk
		goto D
	}
	goto j
e:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		bk = a0
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		bk = a0
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bk = a0
	goto d
g:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if 0 <= cj {
		bk = bH
		goto d
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
af:
	Fn189(m, b+224)
	a = m.M
	bH = aY
	goto g
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cA = m.Env.PyUnicode_AsUTF8AndSize(m, r, b+296)
	a = m.M
	if cA != 0 {
		goto ah
	}
	Fn239(m, b+264)
	a = m.M
	fL = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fN
	eK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eL
	goto c
I:
	Fn193(m, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn431(m, b+136, ao)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d1 != 1 {
		goto ai
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8
	if b8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto c
G:
	Fn189(m, a1)
	a = m.M
	goto J
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bC != d2 {
		goto p
	}
	be = b + 12
	d3 = m.G0
	aW = d3 - 16
	m.G0 = aW
	bD = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	d4 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ca = b9 << 1
	if uint32(bD) < uint32(ca) {
		goto aj
	}
	bE = bD
ak:
	Fn3691(m, aW+bD, b9, d4, bE, 4, 12)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if d5 != 1 {
		goto al
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, d6, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = d9 + bC*12
	ea = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = ea
	fm = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(cb))) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC + 1
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd
	if cd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ec = m.G18
	if eb == ec {
		goto am
	}
	ed = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a2 {
		goto h
	}
	ee = m.G18
	*(*int32)(unsafe.Add(a, uint32(ee))) = a2 + 1
	if a2 == 1073741823 {
		goto h
	}
	ef = m.G18
	*(*int32)(unsafe.Add(a, uint32(ef))) = a2
	if a2 != 0 {
		goto h
	}
	eg = m.G18
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
h:
	bu = m.Env.PyLong_AsLongLong(m, r)
	a = m.M
	if bu != -1 {
		goto r
	}
	bf = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bf == 0 {
		goto r
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[6])))
	if ej == 2 {
		goto an
	}
	Fn187(m, b+303)
	a = m.M
an:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[7])))
	if ei != el {
		goto ao
	}
	Fn193(m, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	goto p
aj:
	bE = ca
	goto ak
al:
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = bE
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = d8
	m.G0 = aW + 16
	goto ap
aq:
	Fn193(m, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	am = fI ^ bu
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	aS = (am<<(uint(G)%64) | am&H<<(uint(I)%64) | (am&J<<(uint(K)%64) | am&L<<(uint(N)%64)) | (int64(uint64(am)>>(uint(N)%64))&L | int64(uint64(am)>>(uint(K)%64))&J | (int64(uint64(am)>>(uint(I)%64))&H | int64(uint64(am)>>(uint(G)%64))))) * -6364136223846793006
	O = aS<<(uint(G)%64) | aS&H<<(uint(I)%64) | (aS&J<<(uint(K)%64) | aS&L<<(uint(N)%64)) | (int64(uint64(aS)>>(uint(N)%64))&L | int64(uint64(aS)>>(uint(K)%64))&J | (int64(uint64(aS)>>(uint(I)%64))&H | int64(uint64(aS)>>(uint(G)%64)))) ^ am*3278503208170049880
	an = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aT = (O<<(uint(G)%64) | O&H<<(uint(I)%64) | (O&J<<(uint(K)%64) | O&L<<(uint(N)%64)) | (int64(uint64(O)>>(uint(N)%64))&L | int64(uint64(O)>>(uint(K)%64))&J | (int64(uint64(O)>>(uint(I)%64))&H | int64(uint64(O)>>(uint(G)%64))))) * (an ^ -1)
	dr = base.I64_rotl(aT<<(uint(G)%64)|aT&H<<(uint(I)%64)|(aT&J<<(uint(K)%64)|aT&L<<(uint(N)%64))|(int64(uint64(aT)>>(uint(N)%64))&L|int64(uint64(aT)>>(uint(K)%64))&J|(int64(uint64(aT)>>(uint(I)%64))&H|int64(uint64(aT)>>(uint(G)%64))))^O*(an<<(uint(G)%64)|an&H<<(uint(I)%64)|(an&J<<(uint(K)%64)|an&L<<(uint(N)%64))|(int64(uint64(an)>>(uint(N)%64))&L|int64(uint64(an)>>(uint(K)%64))&J|(int64(uint64(an)>>(uint(I)%64))&H|int64(uint64(an)>>(uint(G)%64))))), O)
	eF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if eF != 0 {
		goto ar
	}
	eG = Fn1118(m, b+24, b+40)
	a = m.M
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ds = int64(uint64(dr) >> 25)
	cn = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = a4 & base.I32_wrap_i64(dr)
	bh = aY
	co = cn
	cp = cn
as:
	bS = *(*int64)(unsafe.Add(a, uint32(ap+a5)))
	dt = bS ^ ds&127*72340172838076673
	bb = (dt ^ -1) & (dt + -72340172838076673) & -9187201950435737472
at:
	if bb == 0 {
		goto au
	}
	cq = 3
	fJ = *(*int64)(unsafe.Add(a, uint32(ap-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bb)))>>(uint(cq)%32))+a5)&a4<<(uint(cq)%32)+-8)))
	if bu == fJ {
		a0 = bh
		goto e
	}
	bb = (bb + -1) & bb
	goto at
ao:
	ce = 0
	en = m.G0
	cf = 48
	t = en - cf
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(ce)
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+47)) = uint8(eo)
	Fn3039(m, t+36, t+47)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = fz
	m.G0 = t + cf
	ep = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ep == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bF == 0 {
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cg == 0 {
		goto aw
	}
	m.T0[cg].(func(*base.Module, int32))(m, bF)
	a = m.M
aw:
	eq = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if eq == 0 {
		goto b
	}
	m.Env.Free(m, bF)
	a = m.M
b:
	et = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+87)))
	if eu&16 != 0 {
		goto ag
	}
	ev = m.G6
	a3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741824 <= a3 {
		goto i
	}
	ew = m.G6
	*(*int32)(unsafe.Add(a, uint32(ew))) = a3 + 1
	if a3 == 1073741823 {
		goto i
	}
	ex = m.G6
	*(*int32)(unsafe.Add(a, uint32(ex))) = a3
	if a3 != 0 {
		goto i
	}
	ey = m.G6
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
i:
	cj = m.Env.PyList_Append(m, x, r)
	a = m.M
	if -1 < cj {
		bH = aY
		goto g
	}
	bg = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bg == 0 {
		goto af
	}
	ez = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[6])))
	if eA == 2 {
		goto ax
	}
	Fn187(m, b+303)
	a = m.M
ax:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[7])))
	if ck == eC {
		goto aq
	}
	cl = 0
	eD = m.G0
	cm = 48
	u = eD - cm
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(cl)
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+47)) = uint8(eE)
	Fn3039(m, u+36, u+47)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = fD
	m.G0 = u + cm
	fE = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fH
	bH = ck
	goto g
am:
	em = m.Env.PyList_Append(m, x, r)
	a = m.M
	if -1 < em {
		a0 = aY
		goto e
	}
	Fn286(m, b+256)
	a = m.M
	fn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if fn != 1 {
		goto ay
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fr
az:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
ay:
	Fn189(m, b+192)
	a = m.M
	goto az
av:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[8])))
	if !(0 < es) {
		Fn224(m, aZ)
		a = m.M
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ch {
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ci
	if ci != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto b
au:
	bT = bS & -9187201950435737472
	if co == 1 {
		bi = bh
		goto aA
	}
	if bT == 0 {
		goto aB
	}
	bi = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bT)))>>3) + a5) & a4
aA:
	if bT&(bS<<1) != 0 {
		goto aC
	}
	cx = bi
	cy = 1
aD:
	cz = cp + 8
	a5 = (cz + a5) & a4
	bh = cx
	co = cy
	cp = cz
	goto as
aB:
	cx = bh
	cy = 0
	goto aD
aC:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(ap+bi))))
	if cr < 0 {
		ct = cr
		a6 = bi
		goto aE
	}
	fK = *(*int64)(unsafe.Add(a, uint32(ap)))
	cs = int32(uint32(base.I32_wrap_i64(base.I64_ctz(fK&-9187201950435737472))) >> 3)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ap+cs))))
	ct = eH
	a6 = cs
aE:
	cu = base.I32_wrap_i64(ds) & 127
	*(*uint8)(unsafe.Add(a, uint32(ap+a6))) = uint8(cu)
	cv = -8
	*(*uint8)(unsafe.Add(a, uint32(ap+(a6+cv)&a4+8))) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(ap-a6<<3+cv))) = bu
	eI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eI + cw
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eJ - ct&cw
	a0 = a6
	goto e
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aX != 0 {
		goto aF
	}
	bG = 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn1119(m, b+72, b+192)
	a = m.M
	a0 = aY
	goto e
aG:
	Fn194(m, 1, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bj = m.Env.Malloc(m, aX)
	a = m.M
	if bj == 0 {
		goto aG
	}
	if aX == 0 {
		bG = bj
		goto s
	}
	base.MemoryCopy(m, bj, cA, aX)
	bG = bj
	goto s
ad:
	cH = bA
	goto ae
W:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2746(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2746(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	c8 = x
	goto Y
}
func Fn1511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var cE, a, c, aj, ak, al, n, cF, am, o, cG, cH, an, cI, ao, p int32
	var cJ, cK, ap, cL, cM, aq, cN, cO, ar, as, cP, cQ, at, cR, cS, au int32
	var cT, cU, av, cV, cW, aw, cX, ax, q, cY, ay, r, cZ, c0, az, c1 int32
	var aA, s, c2, aB, t, c3, aC, u, c4, c5, aD, c6, c7, aE, aF, c8 int32
	var aG, v, c9, aH, w, da, aI, aJ, x, db, aK, y, dc, aL, z, dd int32
	var de, aM, aN, df, h, e, aO, dg, i, f, aP, aQ, aR, dh, di, aS int32
	var aT, dj, aU, A, dk, dl, aV, dm, dn, aW, do, aX, B, dp, aY, C int32
	var dq, aZ, D, a0, dr, ds, a1, dt, a2, a3, E, du, dv, a4, dw, dx int32
	var a5, dy, dz, a6, dA, dB, a7, dC, a8, F, dD, dE, a9, dF, dG, ba int32
	var dH, dI, bb, dJ, dK, bc, bd, dL, dM, be, dN, dO, bf, dP, dQ, bg int32
	var dR, dS, bh, bi, dT, dU, bj, dV, dW, bk, dX, dY, bl, bm, dZ, d0 int32
	var bn, d1, d2, bo, bp, d3, d4, bq, d5, br, G, d6, bs, H, bt, d7 int32
	var I, j, d8, bu, J, d9, bv, K, ea, bw, L, k, eb, bx, N, by int32
	var ec, ed, bz, ee, ef, bA, eg, eh, bB, ei, bC, O, ej, bD, P, ek int32
	var el, bE, em, en, bF, eo, ep, bG, eq, er, bH, es, bI, Q, et, eu int32
	var bJ, bK, ev, bL, R, ew, bM, S, ex, bN, T, ey, ez, bO, bP, eA int32
	var eB, bQ, eC, eD, bR, eE, eF, bS, eG, bT, U, l, eH, eI, bU, eJ int32
	var bV, V, bW, eK, eL, bX, eM, bY, W, bZ, eN, b0, X, b1, eO, eP int32
	var b2, b3, eQ, Y, g, b4, b5, b6, eR, b7, Z, b8, eS, eT, b9, eU int32
	var eV, ca, eW, eX, cb, eY, eZ, cc, e0, e1, cd, e2, e3, ce, e4, e5 int32
	var cf, e6, e7, cg, ch, e8, ci, aa, e9, cj, ab, fa, ck, ac, cl, fb int32
	var cm, ad, cn, fc, fd, co, fe, cp, ae, ff, cq, af, fg, fh, cr, fi int32
	var fj, cs, fk, ct, ag, cu, fl, cv, ah, cw, fm, cx, ai, cy, fn, fo int32
	var cz, cA, fp, fq, cB, fr, fs, cC, ft, fu, cD, fv, d int32
	cE = m.G0
	a = cE - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	aj = *(*int32)(unsafe.Add(b, uint32(c)))
	if aj < 0 {
		ak = aj ^ -2147483648
	} else {
		ak = 87
	}
	switch ak {
	default:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		al = m.G2
		n = m.G1
		cF = Fn1515(m, l1, n+51506, 15, n+52415, 7, c+16, al+105, n+51281, 9, a+12, al+93)
		b = m.M
		d = cF
	case 1:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		am = m.G2
		o = m.G1
		cG = Fn1515(m, l1, o+51521, 11, o+52415, 7, c+16, am+105, o+461482, 5, a+12, am+93)
		b = m.M
		d = cG
	case 2:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cH = m.G2
		an = m.G1
		cI = Fn863(m, l1, an+65703, 8, an+52415, 7, a+12, cH+254)
		b = m.M
		d = cI
	case 3:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ao = m.G2
		p = m.G1
		cJ = Fn1515(m, l1, p+51532, 17, p+52415, 7, c+16, ao+105, p+51290, 11, a+12, ao+93)
		b = m.M
		d = cJ
	case 4:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cK = m.G2
		ap = m.G1
		cL = Fn863(m, l1, ap+65711, 13, ap+52415, 7, a+12, cK+254)
		b = m.M
		d = cL
	case 5:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cM = m.G2
		aq = m.G1
		cN = Fn863(m, l1, aq+65724, 22, aq+52415, 7, a+12, cM+254)
		b = m.M
		d = cN
	case 6:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cO = m.G2
		ar = m.G1
		as = 7
		cP = Fn863(m, l1, ar+65746, as, ar+52415, as, a+12, cO+254)
		b = m.M
		d = cP
	case 7:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cQ = m.G2
		at = m.G1
		cR = Fn863(m, l1, at+65753, 11, at+52415, 7, a+12, cQ+254)
		b = m.M
		d = cR
	case 8:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cS = m.G2
		au = m.G1
		cT = Fn863(m, l1, au+65764, 14, au+52415, 7, a+12, cS+254)
		b = m.M
		d = cT
	case 9:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cU = m.G2
		av = m.G1
		cV = Fn863(m, l1, av+65778, 14, av+52415, 7, a+12, cU+254)
		b = m.M
		d = cV
	case 10:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cW = m.G2
		aw = m.G1
		cX = Fn863(m, l1, aw+65792, 10, aw+52415, 7, a+12, cW+254)
		b = m.M
		d = cX
	case 11:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ax = m.G2
		q = m.G1
		cY = Fn1515(m, l1, q+51549, 17, q+52415, 7, c+16, ax+105, q+461482, 5, a+12, ax+93)
		b = m.M
		d = cY
	case 12:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ay = m.G2
		r = m.G1
		cZ = Fn1515(m, l1, r+51566, 9, r+52415, 7, c+16, ay+105, r+51301, 10, a+12, ay+93)
		b = m.M
		d = cZ
	case 13:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		c0 = m.G2
		az = m.G1
		c1 = Fn863(m, l1, az+65802, 19, az+52415, 7, a+12, c0+254)
		b = m.M
		d = c1
	case 14:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		aA = m.G2
		s = m.G1
		c2 = Fn1515(m, l1, s+51575, 13, s+52415, 7, c+16, aA+105, s+51301, 10, a+12, aA+93)
		b = m.M
		d = c2
	case 15:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		aB = m.G2
		t = m.G1
		c3 = Fn1515(m, l1, t+51588, 18, t+52415, 7, c+16, aB+105, t+51301, 10, a+12, aB+93)
		b = m.M
		d = c3
	case 16:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		aC = m.G2
		u = m.G1
		c4 = Fn1515(m, l1, u+51606, 14, u+52415, 7, c+16, aC+105, u+51301, 10, a+12, aC+93)
		b = m.M
		d = c4
	case 17:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		c5 = m.G2
		aD = m.G1
		c6 = Fn863(m, l1, aD+65821, 23, aD+52415, 7, a+12, c5+254)
		b = m.M
		d = c6
	case 18:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		c7 = m.G2
		aE = m.G1
		aF = 12
		c8 = Fn863(m, l1, aE+65844, aF, aE+52415, 7, a+aF, c7+254)
		b = m.M
		d = c8
	case 19:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		aG = m.G2
		v = m.G1
		c9 = Fn1515(m, l1, v+51620, 11, v+52415, 7, c+24, aG+105, v+42402, 2, a+12, aG+255)
		b = m.M
		d = c9
	case 20:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		aH = m.G2
		w = m.G1
		da = Fn1515(m, l1, w+51631, 16, w+52415, 7, c+24, aH+105, w+42400, 2, a+12, aH+255)
		b = m.M
		d = da
	case 21:
		aI = 8
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + aI
		aJ = m.G2
		x = m.G1
		db = Fn1515(m, l1, x+51647, aI, x+52415, 7, c+24, aJ+105, x+326518, 2, a+12, aJ+255)
		b = m.M
		d = db
	case 22:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		aK = m.G2
		y = m.G1
		dc = Fn1515(m, l1, y+51655, 13, y+52415, 7, c+24, aK+105, y+330745, 2, a+12, aK+255)
		b = m.M
		d = dc
	case 23:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		aL = m.G2
		z = m.G1
		dd = Fn1515(m, l1, z+51668, 10, z+52415, 7, c+24, aL+105, z+42389, 11, a+12, aL+255)
		b = m.M
		d = dd
	case 24:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		de = m.G2
		aM = m.G1
		aN = 12
		df = Fn863(m, l1, aM+65856, aN, aM+52415, 7, a+aN, de+254)
		b = m.M
		d = df
	case 25:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 24
		h = m.G2
		e = m.G1
		aO = 10
		dg = Fn898(m, l1, e+51678, 8, e+52415, 7, c+16, h+105, e+51311, aO, c+4, h+118, e+51321, aO, c+20, h+39, e+51331, 13, a+12, h+112)
		b = m.M
		d = dg
	case 26:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		i = m.G2
		f = m.G1
		aP = 7
		aQ = 10
		aR = 12
		dh = Fn898(m, l1, f+51686, aP, f+52415, aP, c+24, i+105, f+51311, aQ, c+aR, i+118, f+51344, aQ, c+28, i+39, f+51331, 13, a+aR, i+243)
		b = m.M
		d = dh
	case 27:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		di = m.G2
		aS = m.G1
		aT = 12
		dj = Fn863(m, l1, aS+65868, aT, aS+52415, 7, a+aT, di+254)
		b = m.M
		d = dj
	case 28:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		aU = m.G2
		A = m.G1
		dk = Fn1515(m, l1, A+51693, 14, A+52415, 7, c+16, aU+105, A+461482, 5, a+12, aU+93)
		b = m.M
		d = dk
	case 29:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dl = m.G2
		aV = m.G1
		dm = Fn863(m, l1, aV+65880, 10, aV+52415, 7, a+12, dl+254)
		b = m.M
		d = dm
	case 30:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dn = m.G2
		aW = m.G1
		do = Fn863(m, l1, aW+65890, 13, aW+52415, 7, a+12, dn+254)
		b = m.M
		d = do
	case 31:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		aX = m.G2
		B = m.G1
		dp = Fn1515(m, l1, B+51707, 14, B+52415, 7, c+4, aX+105, B+51321, 10, a+12, aX+112)
		b = m.M
		d = dp
	case 32:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		aY = m.G2
		C = m.G1
		dq = Fn1515(m, l1, C+51721, 13, C+52415, 7, c+4, aY+105, C+51344, 10, a+12, aY+112)
		b = m.M
		d = dq
	case 33:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		aZ = m.G2
		D = m.G1
		a0 = 7
		dr = Fn1515(m, l1, D+51734, 21, D+52415, a0, c+16, aZ+105, D+210584, a0, a+12, aZ+93)
		b = m.M
		d = dr
	case 34:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ds = m.G2
		a1 = m.G1
		dt = Fn863(m, l1, a1+65903, 14, a1+52415, 7, a+12, ds+254)
		b = m.M
		d = dt
	case 35:
		a2 = 4
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + a2
		a3 = m.G2
		E = m.G1
		du = Fn1515(m, l1, E+43658, a2, E+52415, 7, c+16, a3+105, E+51354, 8, a+12, a3+93)
		b = m.M
		d = du
	case 36:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dv = m.G2
		a4 = m.G1
		dw = Fn863(m, l1, a4+65917, 8, a4+52415, 7, a+12, dv+254)
		b = m.M
		d = dw
	case 37:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dx = m.G2
		a5 = m.G1
		dy = Fn863(m, l1, a5+65925, 14, a5+52415, 7, a+12, dx+254)
		b = m.M
		d = dy
	case 38:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dz = m.G2
		a6 = m.G1
		dA = Fn863(m, l1, a6+65939, 15, a6+52415, 7, a+12, dz+254)
		b = m.M
		d = dA
	case 39:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dB = m.G2
		a7 = m.G1
		dC = Fn863(m, l1, a7+65954, 11, a7+52415, 7, a+12, dB+254)
		b = m.M
		d = dC
	case 40:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		a8 = m.G2
		F = m.G1
		dD = Fn1515(m, l1, F+51755, 11, F+52415, 7, c+16, a8+105, F+461482, 5, a+12, a8+93)
		b = m.M
		d = dD
	case 41:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dE = m.G2
		a9 = m.G1
		dF = Fn863(m, l1, a9+65965, 8, a9+52415, 7, a+12, dE+254)
		b = m.M
		d = dF
	case 42:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dG = m.G2
		ba = m.G1
		dH = Fn863(m, l1, ba+65973, 9, ba+52415, 7, a+12, dG+254)
		b = m.M
		d = dH
	case 43:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dI = m.G2
		bb = m.G1
		dJ = Fn863(m, l1, bb+65982, 9, bb+52415, 7, a+12, dI+254)
		b = m.M
		d = dJ
	case 44:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dK = m.G2
		bc = m.G1
		bd = 7
		dL = Fn863(m, l1, bc+65991, bd, bc+52415, bd, a+12, dK+254)
		b = m.M
		d = dL
	case 45:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dM = m.G2
		be = m.G1
		dN = Fn863(m, l1, be+65998, 18, be+52415, 7, a+12, dM+254)
		b = m.M
		d = dN
	case 46:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dO = m.G2
		bf = m.G1
		dP = Fn863(m, l1, bf+66016, 8, bf+52415, 7, a+12, dO+254)
		b = m.M
		d = dP
	case 47:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dQ = m.G2
		bg = m.G1
		dR = Fn863(m, l1, bg+66024, 11, bg+52415, 7, a+12, dQ+254)
		b = m.M
		d = dR
	case 48:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dS = m.G2
		bh = m.G1
		bi = 7
		dT = Fn863(m, l1, bh+66035, bi, bh+52415, bi, a+12, dS+254)
		b = m.M
		d = dT
	case 49:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dU = m.G2
		bj = m.G1
		dV = Fn863(m, l1, bj+66042, 10, bj+52415, 7, a+12, dU+254)
		b = m.M
		d = dV
	case 50:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dW = m.G2
		bk = m.G1
		dX = Fn863(m, l1, bk+66052, 14, bk+52415, 7, a+12, dW+254)
		b = m.M
		d = dX
	case 51:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		dY = m.G2
		bl = m.G1
		bm = 12
		dZ = Fn863(m, l1, bl+66066, bm, bl+52415, 7, a+bm, dY+254)
		b = m.M
		d = dZ
	case 52:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		d0 = m.G2
		bn = m.G1
		d1 = Fn863(m, l1, bn+66078, 9, bn+52415, 7, a+12, d0+254)
		b = m.M
		d = d1
	case 53:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		d2 = m.G2
		bo = m.G1
		bp = 12
		d3 = Fn863(m, l1, bo+66087, bp, bo+52415, 7, a+bp, d2+254)
		b = m.M
		d = d3
	case 54:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		d4 = m.G2
		bq = m.G1
		d5 = Fn863(m, l1, bq+66099, 9, bq+52415, 7, a+12, d4+254)
		b = m.M
		d = d5
	case 55:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		br = m.G2
		G = m.G1
		d6 = Fn1515(m, l1, G+51766, 13, G+52415, 7, c+4, br+105, G+51321, 10, a+12, br+112)
		b = m.M
		d = d6
	case 56:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		bs = m.G2
		H = m.G1
		bt = 12
		d7 = Fn1515(m, l1, H+51779, bt, H+52415, 7, c+4, bs+105, H+51344, 10, a+bt, bs+112)
		b = m.M
		d = d7
	case 57:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 16
		I = m.G2
		j = m.G1
		d8 = Fn1517(m, l1, j+51791, 20, j+52415, 7, c+28, I+105, j+51362, 8, c+4, I+118, j+51370, 14, a+12, I+93)
		b = m.M
		d = d8
	case 58:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		bu = m.G2
		J = m.G1
		d9 = Fn1515(m, l1, J+51811, 10, J+52415, 7, c+4, bu+105, J+461482, 5, a+12, bu+120)
		b = m.M
		d = d9
	case 59:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		bv = m.G2
		K = m.G1
		ea = Fn1515(m, l1, K+51821, 14, K+52415, 7, c+4, bv+105, K+461482, 5, a+12, bv+120)
		b = m.M
		d = ea
	case 60:
		bw = 16
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + bw
		L = m.G2
		k = m.G1
		eb = Fn1517(m, l1, k+51835, 11, k+52415, 7, c+28, L+105, k+49693, 10, c+4, L+118, k+49703, bw, a+12, L+93)
		b = m.M
		d = eb
	case 61:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bx = m.G2
		N = m.G1
		by = 12
		ec = Fn1515(m, l1, N+51846, by, N+52415, 7, c+16, bx+105, N+51354, 8, a+by, bx+93)
		b = m.M
		d = ec
	case 62:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ed = m.G2
		bz = m.G1
		ee = Fn863(m, l1, bz+66108, 20, bz+52415, 7, a+12, ed+254)
		b = m.M
		d = ee
	case 63:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ef = m.G2
		bA = m.G1
		eg = Fn863(m, l1, bA+66128, 13, bA+52415, 7, a+12, ef+254)
		b = m.M
		d = eg
	case 64:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eh = m.G2
		bB = m.G1
		ei = Fn863(m, l1, bB+66141, 8, bB+52415, 7, a+12, eh+254)
		b = m.M
		d = ei
	case 65:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bC = m.G2
		O = m.G1
		ej = Fn1515(m, l1, O+51858, 11, O+52415, 7, c+16, bC+105, O+461482, 5, a+12, bC+93)
		b = m.M
		d = ej
	case 66:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bD = m.G2
		P = m.G1
		ek = Fn1515(m, l1, P+51869, 23, P+52415, 7, c+16, bD+105, P+461482, 5, a+12, bD+93)
		b = m.M
		d = ek
	case 67:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		el = m.G2
		bE = m.G1
		em = Fn863(m, l1, bE+66149, 23, bE+52415, 7, a+12, el+254)
		b = m.M
		d = em
	case 68:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		en = m.G2
		bF = m.G1
		eo = Fn863(m, l1, bF+66172, 8, bF+52415, 7, a+12, en+254)
		b = m.M
		d = eo
	case 69:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ep = m.G2
		bG = m.G1
		eq = Fn863(m, l1, bG+66180, 10, bG+52415, 7, a+12, ep+254)
		b = m.M
		d = eq
	case 70:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		er = m.G2
		bH = m.G1
		es = Fn863(m, l1, bH+66190, 8, bH+52415, 7, a+12, er+254)
		b = m.M
		d = es
	case 71:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bI = m.G2
		Q = m.G1
		et = Fn1515(m, l1, Q+51892, 11, Q+52415, 7, c+16, bI+105, Q+461482, 5, a+12, bI+93)
		b = m.M
		d = et
	case 72:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eu = m.G2
		bJ = m.G1
		bK = 12
		ev = Fn863(m, l1, bJ+66198, bK, bJ+52415, 7, a+bK, eu+254)
		b = m.M
		d = ev
	case 73:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bL = m.G2
		R = m.G1
		ew = Fn1515(m, l1, R+51903, 15, R+52415, 7, c+16, bL+105, R+461482, 5, a+12, bL+93)
		b = m.M
		d = ew
	case 74:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bM = m.G2
		S = m.G1
		ex = Fn1515(m, l1, S+51918, 21, S+52415, 7, c+16, bM+105, S+461482, 5, a+12, bM+93)
		b = m.M
		d = ex
	case 75:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bN = m.G2
		T = m.G1
		ey = Fn1515(m, l1, T+51939, 23, T+52415, 7, c+16, bN+105, T+461482, 5, a+12, bN+93)
		b = m.M
		d = ey
	case 76:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ez = m.G2
		bO = m.G1
		bP = 12
		eA = Fn863(m, l1, bO+66210, bP, bO+52415, 7, a+bP, ez+254)
		b = m.M
		d = eA
	case 77:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eB = m.G2
		bQ = m.G1
		eC = Fn863(m, l1, bQ+66222, 14, bQ+52415, 7, a+12, eB+254)
		b = m.M
		d = eC
	case 78:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eD = m.G2
		bR = m.G1
		eE = Fn863(m, l1, bR+66236, 13, bR+52415, 7, a+12, eD+254)
		b = m.M
		d = eE
	case 79:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eF = m.G2
		bS = m.G1
		eG = Fn863(m, l1, bS+66249, 13, bS+52415, 7, a+12, eF+254)
		b = m.M
		d = eG
	case 80:
		bT = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + bT
		U = m.G2
		l = m.G1
		eH = Fn1517(m, l1, l+51962, 14, l+52415, 7, c+4, U+105, l+51384, 11, c+8, U+256, l+51395, 9, a+bT, U+257)
		b = m.M
		d = eH
	case 81:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eI = m.G2
		bU = m.G1
		eJ = Fn863(m, l1, bU+66262, 13, bU+52415, 7, a+12, eI+254)
		b = m.M
		d = eJ
	case 82:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bV = m.G2
		V = m.G1
		bW = 16
		eK = Fn1515(m, l1, V+51976, bW, V+52415, 7, c+bW, bV+105, V+461482, 5, a+12, bV+93)
		b = m.M
		d = eK
	case 83:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eL = m.G2
		bX = m.G1
		eM = Fn863(m, l1, bX+66275, 13, bX+52415, 7, a+12, eL+254)
		b = m.M
		d = eM
	case 84:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		bY = m.G2
		W = m.G1
		bZ = 12
		eN = Fn1515(m, l1, W+51992, bZ, W+52415, 7, c+16, bY+105, W+51404, 5, a+bZ, bY+93)
		b = m.M
		d = eN
	case 85:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		b0 = m.G2
		X = m.G1
		b1 = 12
		eO = Fn1515(m, l1, X+52004, b1, X+52415, 7, c+16, b0+105, X+51404, 5, a+b1, b0+93)
		b = m.M
		d = eO
	case 86:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eP = m.G2
		b2 = m.G1
		b3 = 12
		eQ = Fn863(m, l1, b2+66288, b3, b2+52415, 7, a+b3, eP+254)
		b = m.M
		d = eQ
	case 87:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 24
		Y = m.G2
		g = m.G1
		b4 = 13
		b5 = Y + 118
		b6 = 12
		eR = Fn898(m, l1, g+52016, 15, g+52415, 7, c+36, Y+105, g+51409, b4, c, b5, g+51422, 3, c+b6, b5, g+51425, b4, a+b6, Y+93)
		b = m.M
		d = eR
	case 88:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		b7 = m.G2
		Z = m.G1
		b8 = 16
		eS = Fn1515(m, l1, Z+52031, b8, Z+52415, 7, c+b8, b7+105, Z+51409, 13, a+12, b7+93)
		b = m.M
		d = eS
	case 89:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eT = m.G2
		b9 = m.G1
		eU = Fn863(m, l1, b9+66300, 13, b9+52415, 7, a+12, eT+254)
		b = m.M
		d = eU
	case 90:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eV = m.G2
		ca = m.G1
		eW = Fn863(m, l1, ca+66313, 15, ca+52415, 7, a+12, eV+254)
		b = m.M
		d = eW
	case 91:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eX = m.G2
		cb = m.G1
		eY = Fn863(m, l1, cb+66328, 25, cb+52415, 7, a+12, eX+254)
		b = m.M
		d = eY
	case 92:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		eZ = m.G2
		cc = m.G1
		e0 = Fn863(m, l1, cc+66353, 26, cc+52415, 7, a+12, eZ+254)
		b = m.M
		d = e0
	case 93:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		e1 = m.G2
		cd = m.G1
		e2 = Fn863(m, l1, cd+66379, 28, cd+52415, 7, a+12, e1+254)
		b = m.M
		d = e2
	case 94:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		e3 = m.G2
		ce = m.G1
		e4 = Fn863(m, l1, ce+66407, 29, ce+52415, 7, a+12, e3+254)
		b = m.M
		d = e4
	case 95:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		e5 = m.G2
		cf = m.G1
		e6 = Fn863(m, l1, cf+66436, 22, cf+52415, 7, a+12, e5+254)
		b = m.M
		d = e6
	case 96:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		e7 = m.G2
		cg = m.G1
		ch = 7
		e8 = Fn863(m, l1, cg+66458, ch, cg+52415, ch, a+12, e7+254)
		b = m.M
		d = e8
	case 97:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		ci = m.G2
		aa = m.G1
		e9 = Fn1515(m, l1, aa+52047, 10, aa+52415, 7, c+16, ci+105, aa+461482, 5, a+12, ci+93)
		b = m.M
		d = e9
	case 98:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cj = m.G2
		ab = m.G1
		fa = Fn1515(m, l1, ab+52057, 18, ab+52415, 7, c+16, cj+105, ab+461482, 5, a+12, cj+93)
		b = m.M
		d = fa
	case 99:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		ck = m.G2
		ac = m.G1
		cl = 10
		fb = Fn1515(m, l1, ac+52075, cl, ac+52415, 7, c+4, ck+105, ac+51344, cl, a+12, ck+112)
		b = m.M
		d = fb
	case 100:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cm = m.G2
		ad = m.G1
		cn = 16
		fc = Fn1515(m, l1, ad+52085, 9, ad+52415, 7, c+cn, cm+105, ad+51438, cn, a+12, cm+93)
		b = m.M
		d = fc
	case 101:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		fd = m.G2
		co = m.G1
		fe = Fn863(m, l1, co+66465, 8, co+52415, 7, a+12, fd+254)
		b = m.M
		d = fe
	case 102:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		cp = m.G2
		ae = m.G1
		ff = Fn1515(m, l1, ae+52094, 11, ae+52415, 7, c+16, cp+105, ae+461482, 5, a+12, cp+93)
		b = m.M
		d = ff
	case 103:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		cq = m.G2
		af = m.G1
		fg = Fn1515(m, l1, af+52105, 11, af+52415, 7, c+4, cq+105, af+51454, 16, a+12, cq+112)
		b = m.M
		d = fg
	case 104:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		fh = m.G2
		cr = m.G1
		fi = Fn863(m, l1, cr+66473, 11, cr+52415, 7, a+12, fh+254)
		b = m.M
		d = fi
	case 105:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		fj = m.G2
		cs = m.G1
		fk = Fn863(m, l1, cs+66484, 14, cs+52415, 7, a+12, fj+254)
		b = m.M
		d = fk
	case 106:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		ct = m.G2
		ag = m.G1
		cu = 16
		fl = Fn1515(m, l1, ag+52116, cu, ag+52415, 7, c+cu, ct+105, ag+51470, 10, a+12, ct+258)
		b = m.M
		d = fl
	case 107:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		cv = m.G2
		ah = m.G1
		cw = 16
		fm = Fn1515(m, l1, ah+52132, cw, ah+52415, 7, c+cw, cv+105, ah+51480, 14, a+12, cv+258)
		b = m.M
		d = fm
	case 108:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
		cx = m.G2
		ai = m.G1
		cy = 12
		fn = Fn1515(m, l1, ai+52148, 18, ai+52415, 7, c+16, cx+105, ai+51494, cy, a+cy, cx+258)
		b = m.M
		d = fn
	case 109:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		fo = m.G2
		cz = m.G1
		cA = 12
		fp = Fn863(m, l1, cz+66498, cA, cz+52415, 7, a+cA, fo+254)
		b = m.M
		d = fp
	case 110:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		fq = m.G2
		cB = m.G1
		fr = Fn863(m, l1, cB+66510, 15, cB+52415, 7, a+12, fq+254)
		b = m.M
		d = fr
	case 111:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		fs = m.G2
		cC = m.G1
		ft = Fn863(m, l1, cC+66525, 11, cC+52415, 7, a+12, fs+254)
		b = m.M
		d = ft
	case 112:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 4
		fu = m.G2
		cD = m.G1
		fv = Fn863(m, l1, cD+66536, 17, cD+52415, 7, a+12, fu+254)
		b = m.M
		d = fv
	}
	m.G0 = a + 16
	return d
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bd, fc, b, b6, fd, fe, ff, cR, b7, fg, l, bA, b8, cS, fh, cT int32
	var cU, cV, fi, cW, fj, b9, fk, fl, fm, cX, fn, ap, fo, fp, ca, cY int32
	var cZ, cb, bB, cc, fq, fr, fs, ft, aw, cd, ce, bC, cf, be, bf, ax int32
	var bg, ay, c0, c1, c2, c3, c4, fu, o, c5, fv, fw, fx, c6, fy, fz int32
	var cg, fA, fB, fC, c7, fD, k, c8, r, fE, fF, c9, da, p, fG, fH int32
	var db, s, dc, dd, bD, de, df, dg, fI, fJ, dh, bh, di, T, bi, dj int32
	var ch, ci, dk, fK, fL, fM, bE, dl, dm, fN, dn, bF, do, dp, cj, fO int32
	var dq, fP, ck, fQ, fR, fS, dr, ds, fT, fU, bG, fV, dt, fW, du, fX int32
	var fY, dv, fZ, f0, f1, q, dw, j, cl, dx, dy, dz, dA, f2, f3, az int32
	var dB, dC, dD, cm, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bj, dE int32
	var dF, dG, aq, ar, ge, bH, gf, cn, gg, dH, dI, co, bk, bl, bm, bn int32
	var bo, as, bp, bq, cp, gh, gi, gj, dJ, gk, U, gl, dK, gm, gn, aA int32
	var cq, dL, gp, gq, gr, dM, dN, at, gs, gt, gu, dO, dP, dQ, cr, gv int32
	var gw, gx, dR, gy, gz, gA, gB, gC, gD, dS, cs, ct, cu, bI, bJ, cv int32
	var br, cw, cx, gE, gF, dT, dU, bs, dV, dW, dX, dY, dZ, d0, d1, cy int32
	var cz, cA, bK, bL, bM, bN, cB, gG, cC, gH, bO, gI, au, cD, d2, gJ int32
	var d3, cE, gK, gL, gM, gN, gO, n, gP, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, gQ, gR, gS, gT, gU, gV, ee, ef, eg, eh, ei, gW, bP int32
	var gX, ej, ek, el, em, en, gY, gZ, eo, ep, eq, er, es, et, eu, g0 int32
	var cF, ev, bQ, ew, ex, ey, ez, aB, eA, eB, g1, bR, g2, g3, g4, cG int32
	var cH, eC, eD, eE, cI, eF, g5, eG, eH, cJ, cK, g6, g7, g8, eI, g9 int32
	var ha, hb, eJ, eK, hc, cL, hd, he, hf, hg, eL, aC, eM, hh, cM, hi int32
	var hj, hk, cN, y, bS, hl, aD, hm, hn, eN, eO, ho, z, hp, hq, eP int32
	var hr, hs, ht, hu, hv, hw, hx, eQ, eR, V, eS, eT int32
	var hy, hz, hA, hB, hC, bt, bu, c, d, e, f, g, h, i, A, W int64
	var B, bT, eU, C, X, eV, D, Y, t, E, bU, Z, bV, eW, F, aa int64
	var eX, G, ab, u, ac, H, ad, I, ae, v, af, J, ag, K, ah, w int64
	var ai, hD, hE, hF, hG, hH, hI, eY, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, cO, eZ, e0, h0, h1, h2, h3 int64
	var bW, bX, bv, bw, aE, aF, aG, aH, aI, aJ, aK, bx, by, aj, h4, h5 int64
	var h6, L, aL, aM, aN, aO, aP, aQ, aR, h7, h8, N, ak, h9, e1, ia int64
	var O, aS, aT, aU, aV, aW, aX, aY, e2, ib, P, al, e3, e4, ic, Q int64
	var aZ, a0, a1, a2, a3, a4, a5, id, R, am, e5, av, bz, bY, bZ, b0 int64
	var b1, b2, b3, b4, an, S, a6, a7, a8, a9, ba, bb, bc, x, ao, e6 int64
	var e7, cP, e8, e9, b5, fa, cQ, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int64
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, fb, i8 int64
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int64
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK int64
	_ = fJ
	bd = 0
	fc = m.G0
	b = fc - 528
	m.G0 = b
	b6 = m.G1
	hy = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = hy
	fd = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 527
	if fd != 2 {
		goto J
	}
	cR = b6 + 507988
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1090(m, b+120, b7, cR)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fg != 1 {
		goto L
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	m.G0 = b + 528
	return
J:
	fe = m.G1
	ff = Fn272(m, fe+507984, b)
	a = m.M
	cR = ff
	goto K
L:
	l = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 28256364 <= uint32(bA) {
		goto M
	}
	b8 = bA * 76
	if b8 != 0 {
		goto N
	}
	cT = 0
	cU = 4
	cV = bA
O:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cT
	fi = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[2])))
	if cW != 0 {
		b9 = cW
		goto P
	}
	fj = Fn267(m)
	a = m.M
	b9 = fj
P:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	cX = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[3])))
	if cX != 0 {
		ap = cX
		goto Q
	}
	fn = Fn268(m)
	a = m.M
	ap = fn
Q:
	fo = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fp = m.T0[fo].(func(*base.Module, int32) int32)(m, fm)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(ap+8)))
	bu = bt ^ base.I64_extend_i32_u(fp)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	W = (bu<<(uint(c)%64) | bu&d<<(uint(e)%64) | (bu&f<<(uint(g)%64) | bu&h<<(uint(i)%64)) | (int64(uint64(bt)>>(uint(i)%64))&h | int64(uint64(bt)>>(uint(g)%64))&f | (int64(uint64(bt)>>(uint(e)%64))&d | int64(uint64(bt)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bT = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ bu*B
	eU = *(*int64)(unsafe.Add(a, uint32(ap)+56))
	C = bT ^ eU
	X = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	eV = *(*int64)(unsafe.Add(a, uint32(ap)+32))
	D = C*B ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) ^ eV
	Y = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	t = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ap)))
	bU = E ^ -1
	Z = (t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))) * bU
	bV = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^t*bV, t)
	eW = *(*int64)(unsafe.Add(a, uint32(ap)+48))
	F = bT ^ eW
	aa = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	eX = *(*int64)(unsafe.Add(a, uint32(ap)+40))
	G = F*B ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) ^ eX
	ab = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	u = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ G*B
	ac = (u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))) * bU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^u*bV, u)
	H = bT ^ eX
	ad = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = eU ^ (H*B ^ (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))))
	ae = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	v = ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64)))) ^ I*B
	af = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bU
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(af<<(uint(c)%64)|af&d<<(uint(e)%64)|(af&f<<(uint(g)%64)|af&h<<(uint(i)%64))|(int64(uint64(af)>>(uint(i)%64))&h|int64(uint64(af)>>(uint(g)%64))&f|(int64(uint64(af)>>(uint(e)%64))&d|int64(uint64(af)>>(uint(c)%64))))^v*bV, v)
	J = bT ^ eV
	ag = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = eW ^ (J*B ^ (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))))
	ah = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	w = ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64)))) ^ K*B
	ai = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(ai<<(uint(c)%64)|ai&d<<(uint(e)%64)|(ai&f<<(uint(g)%64)|ai&h<<(uint(i)%64))|(int64(uint64(ai)>>(uint(i)%64))&h|int64(uint64(ai)>>(uint(g)%64))&f|(int64(uint64(ai)>>(uint(e)%64))&d|int64(uint64(ai)>>(uint(c)%64))))^w*bV, w)
	Fn293(m, b+120, 12, cV)
	a = m.M
	hD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = hI
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		cZ = ca
		goto R
	}
	cY = ca + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	cZ = cY
R:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cb == 0 {
		cF = cZ
		goto o
	}
	bB = b + 252
	cc = b + 496
	fq = m.G2
	eY = base.I64_extend_i32_u(b + 72)
	fr = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aw = 0
	cd = aw
	ce = fr
	bC = fs
	cf = ft
	be = aw
	bf = aw
	ax = aw
	bg = aw
	ay = aw
	c0 = bd
	c1 = bd
	c2 = bd
	c3 = bd
	c4 = bd
S:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(fu+cd<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c5 + 1
T:
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+87)))
	if fw&32 != 0 {
		goto U
	}
	fx = m.G14
	c6 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < c6 {
		goto V
	}
	fy = m.G14
	*(*int32)(unsafe.Add(a, uint32(fy))) = c6 + 1
V:
	fz = m.G14
	Fn274(m, b+120, o, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hM
h:
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	Fn1749(m, b)
	a = m.M
	Fn1399(m, b+228)
	a = m.M
W:
	eS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eS {
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eT
	if eT != 0 {
		goto e
	}
r:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
o:
	if 1073741823 < cF {
		goto s
	}
	ev = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bQ != 0 {
		goto X
	}
	cJ = 0
t:
	cK = m.G1
	jv = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jv
	g6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if g6 != 2 {
		goto Y
	}
	eI = cK + 508052
Z:
	if l2 == 0 {
		goto u
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ha = *(*int32)(unsafe.Add(a, uint32(eI)))
	Fn971(m, b+280, g9, ha)
	a = m.M
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if hb == 0 {
		goto aa
	}
	V = b + 288
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jH = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jK
	Fn1399(m, b+228)
	a = m.M
	Fn1749(m, b)
	a = m.M
	goto W
ab:
	g0 = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = g0
	goto o
f:
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ep {
		goto h
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto h
M:
	eo = m.G1
	Fn217(m, eo+201954, 35, eo+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn194(m, 4, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cS = m.Env.Malloc(m, b8)
	a = m.M
	if cS == 0 {
		goto ac
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cT = bA
	cU = cS
	cV = fh
	goto O
ad:
	gY = m.G1
	gZ = m.G1
	Fn217(m, gZ+206009, 145, gY+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cg = m.G1
	hN = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = hN
	fA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if fA != 2 {
		goto ae
	}
	c7 = cg + 508100
af:
	Fn966(m, b+120, o, c7)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fD != 1 {
		goto ag
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
ae:
	fB = m.G1
	fC = Fn272(m, fB+508096, b+440)
	a = m.M
	c7 = fC
	goto af
ag:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c8 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	r = m.Env.PyUnicode_AsUTF8AndSize(m, k, b+120)
	a = m.M
	if r != 0 {
		goto ai
	}
	Fn239(m, b+488)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+492))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+488))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		goto v
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hS = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(cc)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hU
	goto f
ai:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[8])))
	if fH <= 0 {
		goto ad
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = db + 1
aj:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hY
	s = b + 120
	hZ = *(*int64)(unsafe.Add(a, uint32(s)+16))
	cO = (hZ + base.I64_extend_i32_u(p)) * 6364136223846793005
	if 8 < uint32(p) {
		goto ak
	}
	if 1 < uint32(p) {
		goto al
	}
	eZ = 0
	if p != 1 {
		bW = eZ
		bX = eZ
		goto k
	}
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	bW = e0
	bX = e0
k:
	bv = *(*int64)(unsafe.Add(a, uint32(s)))
	bw = bv ^ bW
	aE = 56
	aF = 65280
	aG = 40
	aH = 16711680
	aI = 24
	aJ = 4278190080
	aK = 8
	bx = *(*int64)(unsafe.Add(a, uint32(s)+8))
	by = bx ^ bX
	aj = (bw<<(uint(aE)%64) | bw&aF<<(uint(aG)%64) | (bw&aH<<(uint(aI)%64) | bw&aJ<<(uint(aK)%64)) | (int64(uint64(bv)>>(uint(aK)%64))&aJ | int64(uint64(bv)>>(uint(aI)%64))&aH | (int64(uint64(bv)>>(uint(aG)%64))&aF | int64(uint64(bv)>>(uint(aE)%64))))) * (by ^ -1)
	h4 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	av = base.I64_rotl(aj<<(uint(aE)%64)|aj&aF<<(uint(aG)%64)|(aj&aH<<(uint(aI)%64)|aj&aJ<<(uint(aK)%64))|(int64(uint64(aj)>>(uint(aK)%64))&aJ|int64(uint64(aj)>>(uint(aI)%64))&aH|(int64(uint64(aj)>>(uint(aG)%64))&aF|int64(uint64(aj)>>(uint(aE)%64))))^(h4+cO)^(by<<(uint(aE)%64)|by&aF<<(uint(aG)%64)|(by&aH<<(uint(aI)%64)|by&aJ<<(uint(aK)%64))|(int64(uint64(bx)>>(uint(aK)%64))&aJ|int64(uint64(bx)>>(uint(aI)%64))&aH|(int64(uint64(bx)>>(uint(aG)%64))&aF|int64(uint64(bx)>>(uint(aE)%64)))))*bw, int64(23))
w:
	bz = av ^ 255
	bY = 56
	bZ = 65280
	b0 = 40
	b1 = 16711680
	b2 = 24
	b3 = 4278190080
	b4 = 8
	an = (bz<<(uint(bY)%64) | bz&bZ<<(uint(b0)%64) | (bz&b1<<(uint(b2)%64) | bz&b3<<(uint(b4)%64)) | (int64(uint64(av)>>(uint(b4)%64))&b3 | int64(uint64(av)>>(uint(b2)%64))&b1 | (int64(uint64(av)>>(uint(b0)%64))&bZ | int64(uint64(av)>>(uint(bY)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = an<<(uint(bY)%64) | an&bZ<<(uint(b0)%64) | (an&b1<<(uint(b2)%64) | an&b3<<(uint(b4)%64)) | (int64(uint64(an)>>(uint(b4)%64))&b3 | int64(uint64(an)>>(uint(b2)%64))&b1 | (int64(uint64(an)>>(uint(b0)%64))&bZ | int64(uint64(an)>>(uint(bY)%64)))) ^ bz*3278503208170049880
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	x = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ao = (x<<(uint(a6)%64) | x&a7<<(uint(a8)%64) | (x&a9<<(uint(ba)%64) | x&bb<<(uint(bc)%64)) | (int64(uint64(x)>>(uint(bc)%64))&bb | int64(uint64(x)>>(uint(ba)%64))&a9 | (int64(uint64(x)>>(uint(a8)%64))&a7 | int64(uint64(x)>>(uint(a6)%64))))) * (S ^ -1)
	e6 = base.I64_rotl((S<<(uint(a6)%64)|S&a7<<(uint(a8)%64)|(S&a9<<(uint(ba)%64)|S&bb<<(uint(bc)%64))|(int64(uint64(S)>>(uint(bc)%64))&bb|int64(uint64(S)>>(uint(ba)%64))&a9|(int64(uint64(S)>>(uint(a8)%64))&a7|int64(uint64(S)>>(uint(a6)%64)))))*x^(ao<<(uint(a6)%64)|ao&a7<<(uint(a8)%64)|(ao&a9<<(uint(ba)%64)|ao&bb<<(uint(bc)%64))|(int64(uint64(ao)>>(uint(bc)%64))&bb|int64(uint64(ao)>>(uint(ba)%64))&a9|(int64(uint64(ao)>>(uint(a8)%64))&a7|int64(uint64(ao)>>(uint(a6)%64))))), x)
	fI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fI != 0 {
		goto am
	}
	fJ = Fn1748(m, b, b+16)
	a = m.M
am:
	dh = cd + 1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = int64(uint64(e6) >> 25)
	di = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = bh & base.I32_wrap_i64(e6)
	dj = di
	ch = di
	ci = c0
an:
	cP = *(*int64)(unsafe.Add(a, uint32(T+bi)))
	e8 = cP ^ e7&127*72340172838076673
	e9 = (e8 ^ -1) & (e8 + -72340172838076673) & -9187201950435737472
	if e9 == 0 {
		goto ao
	}
	b5 = e9
ap:
	dk = T + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(b5)))>>3)+bi)&bh)*12
	fK = *(*int32)(unsafe.Add(a, uint32(dk+-4)))
	if p != fK {
		goto aq
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dk+-8)))
	fM = m.Env.Memcmp(m, r, fL, p)
	a = m.M
	if fM == 0 {
		goto ar
	}
aq:
	fa = (b5 + -1) & b5
	if fa != 0 {
		b5 = fa
		goto ap
	}
ao:
	cQ = cP & -9187201950435737472
	if dj == 1 {
		bE = ci
		goto as
	}
	if cQ == 0 {
		goto at
	}
	bE = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cQ)))>>3) + bi) & bh
as:
	if cQ&(cP<<1) != 0 {
		goto au
	}
	el = 1
	em = bE
av:
	en = ch + 8
	bi = (en + bi) & bh
	dj = el
	ch = en
	ci = em
	goto an
ak:
	if 16 < uint32(p) {
		goto aw
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(s)))
	h6 = *(*int64)(unsafe.Add(a, uint32(r)))
	L = h5 ^ h6
	aL = 56
	aM = 65280
	aN = 40
	aO = 16711680
	aP = 24
	aQ = 4278190080
	aR = 8
	h7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	h8 = *(*int64)(unsafe.Add(a, uint32(r+p+-8)))
	N = h7 ^ h8
	ak = (L<<(uint(aL)%64) | L&aM<<(uint(aN)%64) | (L&aO<<(uint(aP)%64) | L&aQ<<(uint(aR)%64)) | (int64(uint64(L)>>(uint(aR)%64))&aQ | int64(uint64(L)>>(uint(aP)%64))&aO | (int64(uint64(L)>>(uint(aN)%64))&aM | int64(uint64(L)>>(uint(aL)%64))))) * (N ^ -1)
	h9 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	av = base.I64_rotl(ak<<(uint(aL)%64)|ak&aM<<(uint(aN)%64)|(ak&aO<<(uint(aP)%64)|ak&aQ<<(uint(aR)%64))|(int64(uint64(ak)>>(uint(aR)%64))&aQ|int64(uint64(ak)>>(uint(aP)%64))&aO|(int64(uint64(ak)>>(uint(aN)%64))&aM|int64(uint64(ak)>>(uint(aL)%64))))^(h9+cO)^(N<<(uint(aL)%64)|N&aM<<(uint(aN)%64)|(N&aO<<(uint(aP)%64)|N&aQ<<(uint(aR)%64))|(int64(uint64(N)>>(uint(aR)%64))&aQ|int64(uint64(N)>>(uint(aP)%64))&aO|(int64(uint64(N)>>(uint(aN)%64))&aM|int64(uint64(N)>>(uint(aL)%64)))))*L, int64(23))
	goto w
al:
	dc = r + p
	if !(3 < uint32(p)) {
		h0 = int64(*(*uint8)(unsafe.Add(a, uint32(dc+-1))))
		h1 = int64(*(*uint16)(unsafe.Add(a, uint32(r))))
		bW = h1
		bX = h0
		goto k
	}
	h2 = int64(*(*uint32)(unsafe.Add(a, uint32(dc+-4))))
	h3 = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bW = h3
	bX = h2
	goto k
aw:
	e1 = *(*int64)(unsafe.Add(a, uint32(s)))
	dd = r + p + -16
	ia = *(*int64)(unsafe.Add(a, uint32(dd)))
	O = e1 ^ ia
	aS = 56
	aT = 65280
	aU = 40
	aV = 16711680
	aW = 24
	aX = 4278190080
	aY = 8
	e2 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ib = *(*int64)(unsafe.Add(a, uint32(dd)+8))
	P = e2 ^ ib
	al = (O<<(uint(aS)%64) | O&aT<<(uint(aU)%64) | (O&aV<<(uint(aW)%64) | O&aX<<(uint(aY)%64)) | (int64(uint64(O)>>(uint(aY)%64))&aX | int64(uint64(O)>>(uint(aW)%64))&aV | (int64(uint64(O)>>(uint(aU)%64))&aT | int64(uint64(O)>>(uint(aS)%64))))) * (P ^ -1)
	e3 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	bD = r
	de = p
	e4 = base.I64_rotl(al<<(uint(aS)%64)|al&aT<<(uint(aU)%64)|(al&aV<<(uint(aW)%64)|al&aX<<(uint(aY)%64))|(int64(uint64(al)>>(uint(aY)%64))&aX|int64(uint64(al)>>(uint(aW)%64))&aV|(int64(uint64(al)>>(uint(aU)%64))&aT|int64(uint64(al)>>(uint(aS)%64))))^(e3+cO)^(P<<(uint(aS)%64)|P&aT<<(uint(aU)%64)|(P&aV<<(uint(aW)%64)|P&aX<<(uint(aY)%64))|(int64(uint64(P)>>(uint(aY)%64))&aX|int64(uint64(P)>>(uint(aW)%64))&aV|(int64(uint64(P)>>(uint(aU)%64))&aT|int64(uint64(P)>>(uint(aS)%64)))))*O, int64(23))
ax:
	ic = *(*int64)(unsafe.Add(a, uint32(bD)))
	Q = e1 ^ ic
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	id = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	R = e2 ^ id
	am = (Q<<(uint(aZ)%64) | Q&a0<<(uint(a1)%64) | (Q&a2<<(uint(a3)%64) | Q&a4<<(uint(a5)%64)) | (int64(uint64(Q)>>(uint(a5)%64))&a4 | int64(uint64(Q)>>(uint(a3)%64))&a2 | (int64(uint64(Q)>>(uint(a1)%64))&a0 | int64(uint64(Q)>>(uint(aZ)%64))))) * (R ^ -1)
	e5 = base.I64_rotl(am<<(uint(aZ)%64)|am&a0<<(uint(a1)%64)|(am&a2<<(uint(a3)%64)|am&a4<<(uint(a5)%64))|(int64(uint64(am)>>(uint(a5)%64))&a4|int64(uint64(am)>>(uint(a3)%64))&a2|(int64(uint64(am)>>(uint(a1)%64))&a0|int64(uint64(am)>>(uint(aZ)%64))))^(e4+e3)^(R<<(uint(aZ)%64)|R&a0<<(uint(a1)%64)|(R&a2<<(uint(a3)%64)|R&a4<<(uint(a5)%64))|(int64(uint64(R)>>(uint(a5)%64))&a4|int64(uint64(R)>>(uint(a3)%64))&a2|(int64(uint64(R)>>(uint(a1)%64))&a0|int64(uint64(R)>>(uint(aZ)%64)))))*Q, int64(23))
	df = 16
	dg = de + -16
	if uint32(df) < uint32(dg) {
		bD = bD + df
		de = dg
		e4 = e5
		goto ax
	}
	av = e5
	goto w
b:
	gW = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[8])))
	if 0 < gX {
		goto ay
	}
	Fn224(m, bP)
	a = m.M
	goto f
a:
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eh {
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ei
	if ei != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
c:
	ef = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ef {
		goto x
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eg
	if eg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if q == 0 {
		goto b
	}
	goto a
j:
	ee = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ee + -1
	if ee != 1 {
		goto c
	}
	Fn1372(m, b+68)
	a = m.M
	goto c
y:
	gU = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(gU+33)<<32 | base.I64_extend_i32_u(b+52)
	gV = m.G1
	Fn973(m, b+120, gV+4076, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	goto j
az:
	gS = m.G1
	gT = m.G1
	Fn217(m, gT+206009, 145, gS+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	gQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(gQ+33)<<32 | base.I64_extend_i32_u(b+52)
	gR = m.G1
	Fn973(m, b+120, gR+4413, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jq
	if q == 0 {
		goto b
	}
	goto a
g:
	cp = m.G1
	iZ = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = iZ
	gh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if gh != 2 {
		goto aB
	}
	dJ = cp + 508020
aC:
	Fn1112(m, b+120, o, dJ)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gk == 0 {
		goto aD
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if q == 0 {
		goto b
	}
	goto a
aE:
	dI = 1
	if (ay|(ax|bg))&dI != 0 {
		goto aA
	}
	co = 0
	bk = dE
	bl = dF
	bm = dG
	bn = 1
	bo = co
	as = co
	bp = co
	bq = dI
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(fq+8)<<32 | eY
	ge = m.G1
	Fn214(m, b+120, ge+30008, b+440)
	a = m.M
	bH = m.Env.Malloc(m, int32(12))
	a = m.M
	if bH != 0 {
		goto aF
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iV = *(*int64)(unsafe.Add(a, uint32(bj)))
	iW = *(*int64)(unsafe.Add(a, uint32(bj+8)))
	iX = *(*int64)(unsafe.Add(a, uint32(bj+13)))
	if iV^7957695015293251440|(iW^7308039765438196833)|(iX^7237970110066289503) == 0 {
		goto aE
	}
	aq = 21
	ar = bj
	goto d
aG:
	gc = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(gc+33)<<32 | base.I64_extend_i32_u(b+52)
	gd = m.G1
	Fn973(m, b+120, gd+27771, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	goto a
aH:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	el = 0
	em = ci
	goto av
A:
	fZ = *(*int32)(unsafe.Add(a, uint32(dv)))
	Fn961(m, b+120, o, fZ)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f0 == 0 {
		goto aI
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aJ:
	fX = m.G1
	fY = Fn272(m, fX+508000, b+440)
	a = m.M
	dv = fY
	goto A
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ce
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[8])))
	if 0 < fS {
		goto aK
	}
	Fn224(m, k)
	a = m.M
l:
	fT = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(fT+33)<<32 | base.I64_extend_i32_u(b+52)
	fU = m.G1
	Fn214(m, b+120, fU+33510, b+440)
	a = m.M
	bG = m.Env.Malloc(m, int32(12))
	a = m.M
	if bG == 0 {
		goto aH
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = fV
	ih = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bG))) = ih
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dt)
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fW + 493424
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bG
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = du
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dt)
	*(*int32)(unsafe.Add(a, uint32(l0))) = du
	goto b
au:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(T+bE))))
	if dl < 0 {
		dn = dl
		bF = bE
		goto aL
	}
	ie = *(*int64)(unsafe.Add(a, uint32(T)))
	dm = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ie&-9187201950435737472))) >> 3)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(T+dm))))
	dn = fN
	bF = dm
aL:
	do = base.I32_wrap_i64(e7) & 127
	*(*uint8)(unsafe.Add(a, uint32(T+bF))) = uint8(do)
	dp = -8
	*(*uint8)(unsafe.Add(a, uint32(T+(bF+dp)&bh+8))) = uint8(do)
	cj = T + (0-bF)*12
	*(*int32)(unsafe.Add(a, uint32(cj+-4))) = p
	*(*int32)(unsafe.Add(a, uint32(cj+dp))) = r
	*(*int32)(unsafe.Add(a, uint32(cj+-12))) = k
	fO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fO + dq
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fP - dn&dq
	ck = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = ig
	fQ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if fQ != 2 {
		goto aJ
	}
	dv = ck + 508004
	goto A
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dr {
		goto l
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ds
	if ds != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto l
aI:
	f1 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		bj = f1 + 59523
		dE = ce
		dF = bC
		dG = cf
		goto z
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	j = m.Env.PyUnicode_AsUTF8AndSize(m, q, b+120)
	a = m.M
	if j == dw {
		goto aM
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch cl + -8 {
	case 0:
		goto aN
	default:
		aq = cl
		ar = j
		goto d
	case 4:
		goto aO
	case 7:
		goto aP
	case 10:
		goto aQ
	case 13:
		bj = j
		dE = 0
		dF = cl
		dG = j
		goto z
	case 22:
		goto aR
	}
aS:
	ga = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(ga+33)<<32 | base.I64_extend_i32_u(b+52)
	gb = m.G1
	Fn973(m, b+120, gb+33536, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	goto a
aT:
	f8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(f8+33)<<32 | base.I64_extend_i32_u(b+52)
	f9 = m.G1
	Fn973(m, b+120, f9+28145, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iM
	goto a
aU:
	if ax&1 != 0 {
		goto aV
	}
	dD = 1
	if (bg|ay)&dD != 0 {
		goto aW
	}
	cm = 0
	bk = cm
	bl = 8
	bm = j
	bn = bf
	bo = dD
	as = cm
	bp = cm
	bq = 2
	goto g
aX:
	dB = 1
	if ay&dB != 0 {
		goto aT
	}
	dC = 0
	bk = dC
	bl = 12
	bm = j
	bn = bf
	bo = ax
	as = dB
	bp = dC
	bq = 3
	goto g
aY:
	if (ay|(bf|ax|bg))&1 != 0 {
		goto aG
	}
	az = 0
	bk = az
	bl = 15
	bm = j
	bn = az
	bo = az
	as = az
	bp = az
	bq = az
	goto g
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	Fn239(m, b+248)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iy = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iA
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f3
	goto a
B:
	if ay&1 != 0 {
		goto aS
	}
	bk = 0
	bl = dz
	bm = j
	bn = bf
	bo = ax
	as = bg
	bp = 1
	bq = dA
	goto g
aR:
	dy = 30
	iu = *(*int64)(unsafe.Add(a, uint32(j)))
	iv = *(*int64)(unsafe.Add(a, uint32(j+8)))
	iw = *(*int64)(unsafe.Add(a, uint32(j+16)))
	ix = *(*int64)(unsafe.Add(a, uint32(j+22)))
	if base.B2i32(iu^8242000096111255926|(iv^7161128502213702503)|(iw^7309475735945897323|(ix^8386662810912056688)) == 0) == 0 {
		aq = dy
		ar = j
		goto d
	}
	dz = dy
	dA = 5
	goto B
aQ:
	dx = 18
	ir = *(*int64)(unsafe.Add(a, uint32(j)))
	is = *(*int64)(unsafe.Add(a, uint32(j+8)))
	it = int64(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if base.B2i32(ir^8242000096111255926|(is^8027219308970996583)|(it^28018) == 0) == 0 {
		aq = dx
		ar = j
		goto d
	}
	dz = dx
	dA = 4
	goto B
aO:
	ip = *(*int64)(unsafe.Add(a, uint32(j)))
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(j+8))))
	if ip^6873744754345600363|(iq^2037149295) == 0 {
		goto aX
	}
	aq = 12
	ar = j
	goto d
aN:
	io = *(*int64)(unsafe.Add(a, uint32(j)))
	if io == 8315740999501635958 {
		goto aU
	}
	aq = 8
	ar = j
	goto d
aP:
	im = *(*int64)(unsafe.Add(a, uint32(j)))
	in = *(*int64)(unsafe.Add(a, uint32(j+7)))
	if im^7957695015293251440|(in^8749489600695394670) == 0 {
		goto aY
	}
	aq = 15
	ar = j
	goto d
aW:
	f6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(f6+33)<<32 | base.I64_extend_i32_u(b+52)
	f7 = m.G1
	Fn973(m, b+120, f7+4327, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
	goto a
aV:
	f4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(f4+33)<<32 | base.I64_extend_i32_u(b+52)
	f5 = m.G1
	Fn973(m, b+120, f5+33464, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	goto a
aF:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = gf
	iY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bH))) = iY
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cn)
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = gg + 493424
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bH
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dH
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dH
	if q == cn {
		goto b
	}
	goto a
aB:
	gi = m.G1
	gj = Fn272(m, gi+508016, b+440)
	a = m.M
	dJ = gj
	goto aC
aD:
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	Fn1426(m, b+120, b+64, l2, l3)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gl != 1 {
		goto aZ
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i7
	dK = m.G2
	fb = 32
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(dK+59)<<(uint(fb)%64) | eY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(dK+33)<<(uint(fb)%64) | base.I64_extend_i32_u(b+52)
	gm = m.G1
	Fn973(m, b+440, gm+3777, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	gn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if gn == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cq == 0 {
		goto a0
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dL == 0 {
		goto a1
	}
	m.T0[dL].(func(*base.Module, int32))(m, cq)
	a = m.M
a1:
	gp = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if gp == 0 {
		goto c
	}
	m.Env.Free(m, cq)
	a = m.M
	goto c
aZ:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	gs = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if gs != 55 {
		goto a2
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(at+42))))
	if gt == 1 {
		goto a3
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(at+24))))
	dO = 0
	dP = base.B2i32(gu != dO)
	if (dP|(be^-1)|as)&1 == dO {
		goto y
	}
	dQ = dP | be
a4:
	cr = m.G1
	jc = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jc
	gv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if gv != 2 {
		goto a5
	}
	dR = cr + 508036
a6:
	gy = *(*int32)(unsafe.Add(a, uint32(dR)))
	Fn1688(m, b+120, o, gy)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gz == 0 {
		goto a7
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	je = *(*int64)(unsafe.Add(a, uint32(b)+136))
	jf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	jg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jg
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jf
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = je
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto j
a0:
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[8])))
	if !(0 < gr) {
		Fn224(m, aA)
		a = m.M
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		goto c
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dN
	if dN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto c
a7:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[8])))
	if gD <= 0 {
		goto az
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx + 1
a8:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br != -1 {
		goto a9
	}
	dV = cx
	dW = 0
	dX = ch
	dY = c1
	dZ = c2
	d0 = c3
	d1 = c4
ba:
	cy = dV
	cz = dW
	cA = dX
	bK = dY
	bL = dZ
	bM = d0
	bN = d1
	cB = 0
C:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gG
	jl = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jl
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cC != gH {
		goto D
	}
	bO = b + 228
	gI = m.G0
	au = gI - 16
	m.G0 = au
	cD = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(bO)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	d3 = d2 << 1
	if uint32(cD) < uint32(d3) {
		goto bb
	}
	cE = cD
bc:
	Fn259(m, au+cD, d2, gJ, cE, 4, 76)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if gK != 1 {
		goto bd
	}
	gL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn257(m, gL, gM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	gA = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(gA+33)<<32 | base.I64_extend_i32_u(b+52)
	gB = m.G1
	Fn973(m, b+120, gB+4219, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jk
	goto j
a2:
	if (be^-1|as)&1 == 0 {
		goto y
	}
	dQ = be
	goto a4
a5:
	gw = m.G1
	gx = Fn272(m, gw+508032, b+440)
	a = m.M
	dR = gx
	goto a6
a9:
	dT = 1
	dU = 2
	if uint32(br) < uint32(dU) {
		goto be
	}
	bs = br + -2
bf:
	switch bs {
	default:
		cy = bs
		cz = dT
		cA = bI
		bK = 4
		bL = bJ
		bM = cv
		bN = bs
		cB = bs
		goto C
	case 1:
		goto bg
	case 2:
		goto bh
	}
be:
	bs = dU
	goto bf
bg:
	dV = bI
	dW = dT
	dX = cs
	dY = bJ
	dZ = ct
	d0 = cu
	d1 = cv
	goto ba
bh:
	if br != 2 {
		cy = bI
		cz = dS
		cA = cs
		bK = bJ
		bL = ct
		bM = cu
		bN = cv
		cB = br
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto j
D:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	n = gO + cC*76
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = gE
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = gF
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = cw
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cz
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	jm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = jm
	gP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = gP
	*(*uint8)(unsafe.Add(a, uint32(n)+72)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cC + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d4 {
		goto E
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d5
	if d5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	if q == 0 {
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		goto m
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d7
	if d7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	ec = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cb) < uint32(ec) {
		goto bi
	}
	ed = ec
bj:
	if uint32(ed) <= uint32(dh) {
		goto ab
	}
	cd = dh
	ce = bk
	bC = bl
	cf = bm
	be = dQ
	bf = bn
	ax = bo
	bg = as
	ay = bp
	c0 = U
	c1 = bK
	c2 = bL
	c3 = bM
	c4 = bN
	goto S
bb:
	cE = d3
	goto bc
bd:
	gN = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(bO))) = cE
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = gN
	m.G0 = au + 16
	goto D
bi:
	ed = cb
	goto bj
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ej {
		goto f
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ek
	if ek != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto f
X:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ex = bQ & 3
	ey = 0
	if uint32(bQ) < 4 {
		eC = ey
		eD = ey
		goto bk
	}
	ez = 0
	aB = ew + 300
	eA = ez
	eB = ez
bl:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+-228))))
	bR = 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+-152))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+-76))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cG = eA + base.B2i32(uint32(g1) < uint32(bR)) + base.B2i32(uint32(g2) < uint32(bR)) + base.B2i32(uint32(g3) < uint32(bR)) + base.B2i32(uint32(g4) < uint32(bR))
	cH = eB + 4
	if bQ&-4 != cH {
		aB = aB + 304
		eA = cG
		eB = cH
		goto bl
	}
	if ex == 0 {
		cJ = cG
		goto t
	}
	eC = cG
	eD = cH
bk:
	eE = ex
	cI = eD*76 + ew + 72
	eF = eC
bm:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	eG = eF + base.B2i32(uint32(g5) < 2)
	eH = eE + -1
	if eH != 0 {
		eE = eH
		cI = cI + 76
		eF = eG
		goto bm
	}
	cJ = eG
	goto t
Y:
	g7 = m.G1
	g8 = Fn272(m, g7+508048, b+440)
	a = m.M
	eI = g8
	goto Z
H:
	Fn1108(m, b+320, l1, l2, 1)
	a = m.M
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if hc == 0 {
		goto bn
	}
	V = b + 328
	goto i
u:
	eK = 1
	goto H
aa:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	if eJ != 2 {
		eK = eJ
		goto H
	}
	goto u
bn:
	cL = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	jw = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jw
	he = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 527
	if he != 2 {
		goto bo
	}
	eL = cL + 508068
bp:
	aC = b + 368
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	Fn971(m, b+440, b7, eM)
	a = m.M
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if hh != 1 {
		goto bq
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(aC))) = jA
	V = aC
	goto i
bo:
	hf = m.G1
	hg = Fn272(m, hf+508064, b+440)
	a = m.M
	eL = hg
	goto bp
bq:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	if cM != 2 {
		cN = cM
		goto I
	}
	if l2 == 0 {
		cN = cM
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+360, hi, eM)
	a = m.M
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if hj != 0 {
		V = aC
		goto i
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+361)))
	cN = hk
I:
	y = b + 400
	bS = m.G1
	hl = m.G0
	aD = hl - 16
	m.G0 = aD
	jB = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = jB
	hm = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aD + 15
	if hm != 2 {
		goto br
	}
	eN = bS + 508084
bs:
	m.G0 = aD + 16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	ho = m.G0
	z = ho - 48
	m.G0 = z
	Fn971(m, z+8, b7, eO)
	a = m.M
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if hp != 1 {
		goto bt
	}
	jC = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = jF
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hq)
n:
	m.G0 = z + 48
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if hu == 0 {
		goto bu
	}
	V = b + 408
	goto i
br:
	hn = Fn272(m, bS+508080, aD)
	a = m.M
	eN = hn
	goto bs
bt:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if eP != 2 {
		hr = 0
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(hr)
		*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(eP)
		goto n
	}
	if l2 != 0 {
		hs = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn971(m, y, hs, eO)
		a = m.M
		goto n
	}
	ht = 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ht)
	goto n
bu:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = jG
	hv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hv
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(hw)
	*(*uint8)(unsafe.Add(a, uint32(b)+142)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(b)+141)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(eK)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 54
	hx = Fn1052(m, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hx
	Fn1749(m, b)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eR
	if eR != 0 {
		goto e
	}
	goto r
	goto r
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var mu, b, k, ae, h, i, cw, aG, mv, eN, cx, eO, l, r, Q, cy int32
	var cz, aH, aI, aJ, eP, cA, eQ, aK, cB, cC, R, cD, mw, cE, cF, cG int32
	var cH, cI, eR, aL, mx, eS, aM, s, t, j, n, o, cJ, aN, aO, cK int32
	var aP, aQ, cL, aR, aS, aT, aU, aV, aW, aX, af, u, S, T, eT, aY int32
	var aZ, cM, a0, my, cN, cO, cP, cQ, cR, U, v, V, c, eU, eV, mz int32
	var cS, eW, eX, eY, w, eZ, e0, e1, e2, e3, e4, e5, e6, a1, e7, cT int32
	var mA, e8, ag, e9, fa, fb, a2, fc, cU, cV, cW, ah, ai, mB, mC, mD int32
	var mE, fd, p, mF, mG, aj, a3, a4, a5, fe, ff, mH, fg, ak, mI, mJ int32
	var a6, cX, a7, mK, fh, cY, fi, fj, fk, fl, fm, x, fn, fo, fp, fq int32
	var fr, fs, ft, fu, a8, fv, cZ, mL, fw, fx, fy, c0, a9, fz, ba, bb int32
	var c1, mM, mN, mO, fA, c2, fB, fC, fD, fE, fF, y, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, bc, fO, c3, mP, fP, fQ, fR, bd, c4, fS, be, bf int32
	var c5, mQ, mR, mS, mT, mU, mV, mW, fT, fU, fV, fW, fX, al, z, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, bg, f6, c6, mX, f7, am, f8, f9, ga int32
	var bh, c7, gb, c8, c9, an, ao, mY, mZ, ap, bi, bj, bk, da, gc, gd int32
	var m0, ge, gf, m1, m2, q, gg, W, db, gh, m3, dc, gi, gj, gk, A int32
	var gl, gm, gn, gp, gq, gr, gs, bl, gt, gu, dd, m4, gv, aq, gw, gx int32
	var gy, gz, bm, de, df, dg, ar, as, m5, m6, bn, bo, bp, bq, m7, m8 int32
	var d, B, X, br, gA, gB, gC, gD, gE, gF, gG, dh, C, gH, gI, gJ int32
	var gK, gL, gM, gN, bs, gO, gP, di, m9, gQ, at, gR, gS, gT, gU, bt int32
	var dj, dk, dl, au, av, na, nb, nc, dm, gV, gW, gX, D, gY, gZ, g0 int32
	var g1, g2, g3, g4, bu, g5, g6, dn, nd, g7, aw, g8, g9, ha, hb, bv int32
	var do, dp, dq, ax, ay, ne, nf, bw, az, bx, by, hc, hd, ng, he, E int32
	var nh, ni, bz, dr, bA, nj, hf, ds, hg, hh, hi, hj, hk, hl, bB, dt int32
	var bC, nk, hm, du, hn, ho, hp, hq, hr, F, hs, ht, hu, hv, hw, hx int32
	var hy, hz, bD, hA, dv, nl, hB, hC, hD, dw, bE, hE, bF, bG, dx, nm int32
	var nn, no, hF, dy, hG, hH, hI, hJ, hK, G, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, bH, hT, dz, np, hU, hV, hW, dA, bI, hX, bJ, bK, dB, nq int32
	var nr, ns, H, hY, hZ, h0, h1, h2, h3, h4, h5, bL, h6, dC, nt, h7 int32
	var h8, h9, dD, bM, ia, bN, bO, dE, nu, nv, nw, ib, dF, ic, id, ie int32
	var ig, ih, I, ii, ij, ik, il, im, in, io, ip, bP, iq, dG, nx, ir int32
	var is, it, bQ, dH, iu, bR, bS, dI, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, Y, nH, nI, e, f, dJ, dK, dL, nJ, nK, g, Z, iv, iw, ix int32
	var iy, iz, iA, nL, iB, iC, iD, nM, iE, aA, iF, J, K, aa, iG, iH int32
	var iI, iJ, iK, L, iL, iM, iN, iO, iP, iQ, iR, iS, bT, iT, iU, iV int32
	var iW, bU, iX, iY, dM, iZ, dN, i0, i1, nN, nO, ab, i2, i3, i4, i5 int32
	var i6, N, i7, i8, i9, ja, jb, jc, jd, je, bV, jf, jg, jh, ji, bW int32
	var jj, jk, dO, jl, dP, jm, jn, nP, nQ, nR, O, ac, jo, jp, jq, jr int32
	var js, P, jt, ju, jv, jw, jx, jy, jz, jA, bX, jB, jC, jD, jE, bY int32
	var jF, jG, dQ, jH, dR, jI, jJ, nS, nT, nU, nV, bZ, dS, dT, dU, jK int32
	var dV, jL, jM, jN, ad, jO, jP, jQ, jR, jS, jT, b0, nW, nX, nY, jU int32
	var dW, nZ, dX, dY, dZ, jV, jW, b1, n0, jX, d0, d1, jY, jZ, d2, j0 int32
	var j1, n1, n2, d3, d4, j2, j3, d5, j4, j5, b2, b3, n3, n4, j6, b4 int32
	var b5, d6, j7, d7, d8, aB, j8, b6, n5, j9, ka, kb, kc, kd, b7, aC int32
	var b8, b9, ke, kf, n6, kg, n7, n8 int32
	var kh, d9, ki, ea, kj, kk, eb, ca, kl, ec, km, kn, ed, ee, ko, ef int64
	var kp, n9, kq, kr, eg, ks, kt, ku, eh, kv, kw, aD, kx, oa, ky, ob int64
	var cb, kz, oc, kA, od, kB, ei, kC, kD, oe, kE, kF, ej, kG, of, kH int64
	var og, cc, kI, oh, cd, kJ, oi, kK, oj, kL, ek, kM, kN, ok, kO, kP int64
	var el, kQ, ol, ce, kR, om, cf, kS, on, kT, oo, kU, em, kV, kW, op int64
	var kX, kY, en, kZ, oq, cg, k0, or, ch, k1, os, k2, ot, k3, eo, k4 int64
	var k5, ou, k6, k7, ep, aE, k8, ov, k9, ow, ci, la, ox, lb, oy, lc int64
	var eq, ld, le, oz, lf, lg, er, lh, oA, cj, li, oB, ck, lj, oC, lk int64
	var oD, ll, es, lm, ln, oE, lo, lp, et, aF, lq, oF, lr, oG, cl, ls int64
	var oH, lt, oI, lu, eu, lv, lw, oJ, lx, ly, ev, oK, lz, oL, cm, lA int64
	var oM, cn, lB, oN, lC, oO, lD, ew, lE, lF, oP, lG, lH, ex, oQ, lI int64
	var oR, co, lJ, oS, cp, lK, oT, lL, oU, lM, ey, lN, lO, oV, lP, lQ int64
	var ez, lR, oW, cq, lS, oX, cr, lT, oY, lU, oZ, lV, eA, lW, lX, o0 int64
	var lY, lZ, eB, l4, o1, cs, l5, o2, ct, l6, o3, l7, o4, l8, eC, l9 int64
	var ma, o5, mb, mc, eD, eE, md, eF, me, cu, eG, mf, mg, mh, eH, mi int64
	var eI, eJ, cv, mj, mk, ml, mm, mn, mo, eK, mp, mq, mr, eL, eM, ms int64
	var mt int64
	_, _, _ = nL, n0, n5
	mu = m.G0
	b = mu - 1520
	m.G0 = b
	kh = *(*int64)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(d9) < 10000 {
		eb = kh
		ca = d9
		goto Q
	}
	ki = kh
	ea = d9
R:
	kj = ki + 4
	kk = base.I64_div_u_s(ea, int64(10000))
	if 99999999 < uint64(ea) {
		ki = kj
		ea = kk
		goto R
	}
	eb = kj
	ca = kk
Q:
	if uint64(ca) < 100 {
		ed = eb
		ee = ca
		goto S
	}
	kl = eb
	ec = ca
T:
	km = kl + 2
	kn = base.I64_div_u_s(ec, int64(100))
	if 9999 < uint64(ec) {
		kl = km
		ec = kn
		goto T
	}
	ed = km
	ee = kn
S:
	if uint64(ee) < 10 {
		kq = ed
		goto U
	}
	ko = ed
	ef = ee
V:
	kp = ko + 1
	n9 = base.I64_div_u_s(ef, int64(10))
	if 99 < uint64(ef) {
		ko = kp
		ef = n9
		goto V
	}
	kq = kp
U:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cw = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(cw)
	if k == cw {
		cx = cw
		goto A
	}
	aG = 0
W:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aG))))
	if mv != 48 {
		cx = aG
		goto A
	}
	eN = aG + 1
	if k != eN {
		aG = eN
		goto W
	}
	cx = k
A:
	eO = 0
	l = eO
	r = cx
	Q = eO
h:
	if 4294967287 < uint32(Q+-770) {
		goto i
	}
	if uint32(k-r) < 8 {
		goto i
	}
	kr = *(*int64)(unsafe.Add(a, uint32(ae+r)))
	eg = kr + -3472328296227680304
	if (kr+5063812098665367110|eg)&-9187201950435737472 != 0 {
		goto i
	}
	ks = eg*10 + int64(uint64(eg)>>8)
	kt = 1095216660735
	cy = 8
	cz = base.I32_wrap_i64(int64(uint64(int64(uint64(ks)>>16)&kt*42949672960001+ks&kt*4294967296000100) >> 32))
	aH = r + cy
	aI = cy
	aJ = Q + cy
X:
	if uint32(aJ) <= 768 {
		goto Y
	}
	d = cz
	B = aH
	X = aJ
	br = aI
B:
	if X != 769 {
		goto Z
	}
	if br == 0 {
		E = l
		goto j
	}
	gA = l & 65535
	if gA != 0 {
		goto aa
	}
	gB = 0
	if d == gB {
		E = gB
		goto j
	}
	hc = d
	hd = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b+1016+hd<<2))) = hc
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	he = ng + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(he)
	E = he
j:
	bz = 0 - B
	dr = ae + B
ac:
	if uint32(k+bz) <= 7 {
		goto ad
	}
	oK = *(*int64)(unsafe.Add(a, uint32(dr)))
	if oK != 3472328296227680304 {
		goto ae
	}
	bz = bz + -8
	dr = dr + 8
	goto ac
af:
	n7 = m.G1
	n8 = m.G1
	Fn296(m, n8+76155, 43, n7+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cz = 0
	aH = r
	aI = 0
	aJ = Q
	goto X
C:
	*(*int32)(unsafe.Add(a, uint32(b+1016+kf<<2))) = ke
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	kg = n6 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(kg)
	l = kg
	r = B
	Q = X
	goto h
e:
	if b8 == 0 {
		l = aC
		r = B
		Q = X
		goto h
	}
	if 124 < uint32(aC&65535) {
		goto af
	}
	ke = b7
	kf = b9
	goto C
a:
	base.MemoryCopy(m, b+8, b+1016, int32(504))
	Z = base.I32_wrap_i64(kq) - g + 1
	if -1 < Z {
		goto ag
	}
	base.MemoryCopy(m, b+512, b+8, int32(504))
	if -11 < l3 {
		goto ah
	}
	iv = 1 - l3
	iw = 64
	if iv < iw {
		goto ai
	}
	ix = iw
aj:
	if l3 < -62 {
		goto ak
	}
	eE = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(ix)) % 64))
al:
	eF = eE
	iA = base.B2i32(4503599627370495 < uint64(eE))
am:
	me = eF << 1 & 9007199254740990
	cu = base.I64_extend_i32_u(iA)<<52 | eF&9218868437227405312
	nL = base.B2i32(cu == 0)
	if cu == 0 {
		goto an
	}
	eG = me | 9007199254740992
ao:
	iB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = base.I32_wrap_i64(eG) | iB
	mf = int64(uint64(eG) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b)+1020)) = uint32(mf)
	if mf == 0 {
		goto ap
	}
	iC = 2
aq:
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(iC)
	iD = 0
	nM = Fn3833(m, b+1016, iD-Z)
	a = m.M
	if nM == iD {
		goto ar
	}
	if cu == 0 {
		goto as
	}
	iE = base.I32_wrap_i64(int64(uint64(cu)>>52)) + -1075
at:
	aA = iE + (Z ^ -1)
	if 0 < aA {
		goto au
	}
	if 0 <= aA {
		goto c
	}
	iF = 0 - aA
	J = iF & 31
	if J != 0 {
		goto av
	}
D:
	d3 = int32(uint32(iF) >> 5)
	if d3 == 0 {
		goto c
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	j2 = d3 + d4
	if 125 < uint32(j2) {
		goto E
	}
	if d4 == 0 {
		goto c
	}
	j3 = 2
	d5 = d3 << (uint(j3) % 32)
	j4 = d4 << (uint(j3) % 32)
	if j4 == 0 {
		goto aw
	}
	j5 = b + 512
	base.MemoryCopy(m, j5+d5, j5, j4)
aw:
	if d5 == 0 {
		goto ax
	}
	base.MemoryFill(m, b+512, int32(0), d5)
ax:
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(j2)
c:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if b2 == b3 {
		goto ay
	}
	aB = base.B2i32(uint32(b3) < uint32(b2)) - base.B2i32(uint32(b2) < uint32(b3))
k:
	if l3 < -10 {
		goto az
	}
	mo = int64(uint64(l2) >> 11)
	switch aB & 255 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	eK = 0
F:
	mp = eK + mo
	if uint64(mp) < 9007199254740992 {
		goto aC
	}
	j8 = 12
aD:
	b6 = j8 + l3
	n5 = base.B2i32(2046 < b6)
	if 2046 < b6 {
		goto aE
	}
	mq = mp & 4503599627370495
aF:
	if 2046 < b6 {
		goto aG
	}
	j9 = b6
aH:
	mt = mq
	kd = j9
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kd
	*(*int64)(unsafe.Add(a, uint32(l0))) = mt
aJ:
	m.G0 = b + 1520
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b+1016+dL<<2))) = dJ
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	nK = nJ + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(nK)
	g = dK
	goto a
b:
	dJ = 1
	dK = e
	dL = f
	goto l
aK:
	nH = m.G1
	nI = m.G1
	Fn296(m, nI+76155, 43, nH+594700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 770
	f = Y
	goto b
Y:
	eP = k - aH
	if uint32(k) < uint32(eP) {
		goto aL
	}
	cA = eP
aM:
	eQ = cA + aI
	aK = cz
	cB = aH
	cC = aI
	R = aJ
	cD = cA
aN:
	if cD == 0 {
		goto aO
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cB))))
	cE = aK*10 + (mw+-48)&255
	cF = 1
	cG = R + cF
	cH = cC + cF
	cI = cB + cF
	if 7 < uint32(cC) {
		d = cE
		B = cI
		X = cG
		br = cH
		goto B
	}
	if base.B2i32(uint32(R) < 768) == 0 {
		d = cE
		B = cI
		X = cG
		br = cH
		goto B
	}
	aK = cE
	cB = cI
	cC = cH
	R = cG
	cD = cD + -1
	goto aN
aL:
	cA = 0
	goto aM
aO:
	if i == 0 {
		q = aK
		gg = l
		W = R
		db = eQ
		goto aP
	}
	eR = 0
	if h == eR {
		aM = eR
		goto m
	}
	if R != 0 {
		aM = 0
		goto m
	}
	aL = 0
aQ:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(i+aL))))
	if mx != 48 {
		aM = aL
		goto m
	}
	eS = aL + 1
	if h != eS {
		aL = eS
		goto aQ
	}
	aM = h
m:
	s = aK
	t = l
	j = aM
	n = R
	o = eQ
n:
	if 4294967287 < uint32(o+-10) {
		aU = s
		aV = j
		aW = n
		aX = o
		goto f
	}
	if 4294967287 < uint32(n+-770) {
		aU = s
		aV = j
		aW = n
		aX = o
		goto f
	}
	if uint32(h-j) < 8 {
		aU = s
		aV = j
		aW = n
		aX = o
		goto f
	}
	cJ = s
	aN = j
	aO = n
	cK = h + -8 - j
	aP = o
aR:
	ku = *(*int64)(unsafe.Add(a, uint32(i+aN)))
	eh = ku + -3472328296227680304
	if (ku+5063812098665367110|eh)&-9187201950435737472 != 0 {
		aU = cJ
		aV = aN
		aW = aO
		aX = aP
		goto f
	}
	kv = eh*10 + int64(uint64(eh)>>8)
	kw = 1095216660735
	aQ = cJ*100000000 + base.I32_wrap_i64(int64(uint64(int64(uint64(kv)>>16)&kw*42949672960001+kv&kw*4294967296000100)>>32))
	cL = 8
	aR = aO + cL
	aS = aP + cL
	aT = aN + cL
	if 4294967287 < uint32(aP+-2) {
		af = aQ
		u = aT
		S = aS
		T = aR
		goto o
	}
	if 4294967287 < uint32(aO+-762) {
		af = aQ
		u = aT
		S = aS
		T = aR
		goto o
	}
	if 7 < uint32(cK) {
		cJ = aQ
		aN = aT
		aO = aR
		cK = cK + -8
		aP = aS
		goto aR
	}
	af = aQ
	u = aT
	S = aS
	T = aR
o:
	if 8 < uint32(S) {
		goto G
	}
	if 768 < uint32(T) {
		goto G
	}
	if uint32(h) < uint32(u) {
		goto aS
	}
	eT = h
aT:
	aY = u
	aZ = S
	cM = af
	a0 = T
aU:
	if eT != aY {
		goto aV
	}
	q = cM
	gg = t
	W = a0
	db = aZ
aP:
	if db == 0 {
		g = W
		goto a
	}
	gh = gg & 65535
	if gh != 0 {
		goto aW
	}
	if q == 0 {
		g = W
		goto a
	}
	dJ = q
	dK = W
	dL = 0
	goto l
aX:
	m1 = m.G1
	m2 = m.G1
	Fn296(m, m2+76155, 43, m1+594732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = aU
	u = aV
	S = aX
	T = aW
	goto o
p:
	if V != 769 {
		goto aY
	}
	if U == 0 {
		ak = t
		goto q
	}
	if 20 <= uint32(U) {
		goto aZ
	}
	eU = t & 65535
	if eU != 0 {
		goto a0
	}
	eV = 0
	if c == eV {
		ak = eV
		goto q
	}
	fe = 0
	ff = c
a1:
	*(*int32)(unsafe.Add(a, uint32(b+1016+fe<<2))) = ff
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	fg = mH + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(fg)
	ak = fg
q:
	a6 = 0 - v
	cX = i + v
a2:
	if uint32(h+a6) <= 7 {
		goto a3
	}
	of = *(*int64)(unsafe.Add(a, uint32(cX)))
	if of != 3472328296227680304 {
		goto a4
	}
	a6 = a6 + -8
	cX = cX + 8
	goto a2
G:
	U = S
	v = u
	V = T
	c = af
	goto p
aS:
	eT = u
	goto aT
aV:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(i+aY))))
	cN = cM*10 + (my+-48)&255
	cO = 1
	cP = a0 + cO
	cQ = aZ + cO
	cR = aY + cO
	if 7 < uint32(aZ) {
		U = cQ
		v = cR
		V = cP
		c = cN
		goto p
	}
	if uint32(a0) < 768 {
		aY = cR
		aZ = cQ
		cM = cN
		a0 = cP
		goto aU
	}
	U = cQ
	v = cR
	V = cP
	c = cN
	goto p
aY:
	fT = t & 65535
	if fT == 0 {
		goto a5
	}
	fU = (fT + -1) & 1073741823
	fV = fU + 1
	fW = 3
	fX = fV & fW
	if uint32(fW) <= uint32(fU) {
		goto a6
	}
	k4 = 0
	f4 = b + 1016
a7:
	f5 = fX
	k5 = k4
	bg = f4
a8:
	ou = int64(*(*uint32)(unsafe.Add(a, uint32(bg))))
	k6 = ou*1000000000 + k5
	*(*uint32)(unsafe.Add(a, uint32(bg))) = uint32(k6)
	k7 = int64(uint64(k6) >> 32)
	f6 = f5 + -1
	if f6 != 0 {
		f5 = f6
		k5 = k7
		bg = bg + 4
		goto a8
	}
	ep = k7
a9:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ep == 0 {
		am = c6
		goto ba
	}
	if 124 < uint32(c6) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+c6<<2))) = base.I32_wrap_i64(ep)
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	f7 = mX + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(f7)
	am = f7
ba:
	f8 = am & 65535
	f9 = 0
	ga = base.B2i32(c != f9)
	if c == f9 {
		ap = am
		bi = c
		bj = ga
		bk = f8
		goto r
	}
	if am&65535 == 0 {
		ap = am
		bi = c
		bj = ga
		bk = f8
		goto r
	}
	bh = b + 1016
	c7 = 1
	gb = c
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	c9 = c8 + gb
	*(*int32)(unsafe.Add(a, uint32(bh))) = c9
	an = base.B2i32(uint32(c9) < uint32(c8))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(c9) < uint32(c8) {
		goto bd
	}
	ap = ao
	bi = an
	bj = an
	bk = ao
r:
	da = 0
	if bj == da {
		s = da
		t = ap
		j = v
		n = V
		o = da
		goto n
	}
	if 124 < uint32(ap&65535) {
		goto be
	}
	gc = bk
	gd = bi
bf:
	*(*int32)(unsafe.Add(a, uint32(b+1016+gc<<2))) = gd
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	ge = m0 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(ge)
	gf = 0
	s = gf
	t = ge
	j = v
	n = V
	o = gf
	goto n
bg:
	mI = m.G1
	mJ = m.G1
	Fn296(m, mJ+76155, 43, mI+594748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if a3 == 0 {
		ak = aj
		goto q
	}
	if 124 < uint32(aj&65535) {
		goto bg
	}
	fe = a4
	ff = a5
	goto a1
aZ:
	mD = m.G1
	mE = m.G0
	fd = 32
	p = mE - fd
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 20
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	mF = m.G2
	kG = base.I64_extend_i32_u(mF+fd) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kG | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kG | base.I64_extend_i32_u(p+12)
	mG = m.G1
	Fn217(m, mG+1375, p+16, mD+594892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	mz = m.G1
	cS = 3
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(mz+463240+U<<(uint(cS)%32)))))
	eW = (eU + -1) & 1073741823
	eX = eW + 1
	eY = eX & cS
	if uint32(cS) <= uint32(eW) {
		goto bh
	}
	kC = 0
	e5 = b + 1016
bi:
	e6 = eY
	kD = kC
	a1 = e5
bj:
	oe = int64(*(*uint32)(unsafe.Add(a, uint32(a1))))
	kE = aD*oe + kD
	*(*uint32)(unsafe.Add(a, uint32(a1))) = uint32(kE)
	kF = int64(uint64(kE) >> 32)
	e7 = e6 + -1
	if e7 != 0 {
		e6 = e7
		kD = kF
		a1 = a1 + 4
		goto bj
	}
	ej = kF
bk:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ej == 0 {
		ag = cT
		goto bl
	}
	if 124 < uint32(cT) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+cT<<2))) = base.I32_wrap_i64(ej)
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	e8 = mA + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(e8)
	ag = e8
bl:
	e9 = ag & 65535
	fa = 0
	fb = base.B2i32(c != fa)
	if c == fa {
		aj = ag
		a3 = fb
		a4 = e9
		a5 = c
		goto g
	}
	if ag&65535 == 0 {
		aj = ag
		a3 = fb
		a4 = e9
		a5 = c
		goto g
	}
	a2 = b + 1016
	fc = c
	cU = 1
bn:
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = cV + fc
	*(*int32)(unsafe.Add(a, uint32(a2))) = cW
	ah = base.B2i32(uint32(cW) < uint32(cV))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(cW) < uint32(cV) {
		goto bo
	}
	aj = ai
	a3 = ah
	a4 = ai
	a5 = ah
	goto g
bh:
	kx = 0
	w = b + 1016
	eZ = eX & 2147483644
bp:
	oa = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	ky = aD*oa + kx
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(ky)
	e0 = w + 4
	ob = int64(*(*uint32)(unsafe.Add(a, uint32(e0))))
	cb = 32
	kz = aD*ob + int64(uint64(ky)>>(uint(cb)%64))
	*(*uint32)(unsafe.Add(a, uint32(e0))) = uint32(kz)
	e1 = w + 8
	oc = int64(*(*uint32)(unsafe.Add(a, uint32(e1))))
	kA = aD*oc + int64(uint64(kz)>>(uint(cb)%64))
	*(*uint32)(unsafe.Add(a, uint32(e1))) = uint32(kA)
	e2 = w + 12
	od = int64(*(*uint32)(unsafe.Add(a, uint32(e2))))
	kB = aD*od + int64(uint64(kA)>>(uint(cb)%64))
	*(*uint32)(unsafe.Add(a, uint32(e2))) = uint32(kB)
	ei = int64(uint64(kB) >> (uint(cb) % 64))
	e3 = w + 16
	e4 = eZ + -4
	if e4 != 0 {
		kx = ei
		w = e3
		eZ = e4
		goto bp
	}
	if eY == 0 {
		ej = ei
		goto bk
	}
	kC = ei
	e5 = e3
	goto bi
bm:
	mB = m.G1
	mC = m.G1
	Fn296(m, mC+76155, 43, mB+594748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if uint32(cU) < uint32(ai) {
		a2 = a2 + 4
		fc = ah
		cU = cU + 1
		goto bn
	}
	aj = ai
	a3 = ah
	a4 = ai
	a5 = ah
	goto g
H:
	if mM == 0 {
		goto bq
	}
	g = 770
	goto a
a4:
	fA = 770
	c2 = 0
	fB = ak & 65535
	if fB == c2 {
		e = fA
		f = c2
		goto b
	}
	fC = (fB + -1) & 1073741823
	fD = fC + 1
	fE = 3
	fF = fD & fE
	if uint32(fE) <= uint32(fC) {
		goto br
	}
	kV = 0
	fM = b + 1016
bs:
	fN = fF
	kW = kV
	bc = fM
bt:
	op = int64(*(*uint32)(unsafe.Add(a, uint32(bc))))
	kX = op*10 + kW
	*(*uint32)(unsafe.Add(a, uint32(bc))) = uint32(kX)
	kY = int64(uint64(kX) >> 32)
	fO = fN + -1
	if fO != 0 {
		fN = fO
		kW = kY
		bc = bc + 4
		goto bt
	}
	en = kY
bu:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if en == 0 {
		fQ = c3
		goto bv
	}
	if 124 < uint32(c3) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+c3<<2))) = base.I32_wrap_i64(en)
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	fP = mP + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(fP)
	fQ = fP
bv:
	if fQ&65535 == 0 {
		e = fA
		f = c2
		goto b
	}
	fR = 1
	bd = b + 1016
	c4 = fR
	fS = fR
bx:
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be + fS
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mQ = base.B2i32(uint32(be) <= uint32(bf))
	if uint32(be) <= uint32(bf) {
		goto by
	}
	if uint32(c4) < uint32(c5) {
		bd = bd + 4
		c4 = c4 + 1
		fS = base.B2i32(uint32(bf) < uint32(be))
		goto bx
	}
by:
	if mQ == 0 {
		goto bz
	}
	g = 770
	goto a
a3:
	a7 = 0 - a6
bA:
	if uint32(a7) < uint32(h) {
		goto bB
	}
	g = 769
	goto a
bC:
	fh = 770
	cY = 0
	fi = ak & 65535
	if fi == cY {
		e = fh
		f = cY
		goto b
	}
	fj = (fi + -1) & 1073741823
	fk = fj + 1
	fl = 3
	fm = fk & fl
	if uint32(fl) <= uint32(fj) {
		goto bD
	}
	kM = 0
	ft = b + 1016
bE:
	fu = fm
	kN = kM
	a8 = ft
bF:
	ok = int64(*(*uint32)(unsafe.Add(a, uint32(a8))))
	kO = ok*10 + kN
	*(*uint32)(unsafe.Add(a, uint32(a8))) = uint32(kO)
	kP = int64(uint64(kO) >> 32)
	fv = fu + -1
	if fv != 0 {
		fu = fv
		kN = kP
		a8 = a8 + 4
		goto bF
	}
	el = kP
bG:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if el == 0 {
		fx = cZ
		goto bH
	}
	if 124 < uint32(cZ) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+cZ<<2))) = base.I32_wrap_i64(el)
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	fw = mL + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(fw)
	fx = fw
bH:
	if fx&65535 == 0 {
		e = fh
		f = cY
		goto b
	}
	fy = 1
	c0 = fy
	a9 = b + 1016
	fz = fy
bJ:
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = ba + fz
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	mM = base.B2i32(uint32(ba) <= uint32(bb))
	if uint32(ba) <= uint32(bb) {
		goto H
	}
	if uint32(c0) < uint32(c1) {
		c0 = c0 + 1
		a9 = a9 + 4
		fz = base.B2i32(uint32(bb) < uint32(ba))
		goto bJ
	}
	goto H
bB:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(i+a7))))
	if mK == 48 {
		a7 = a7 + 1
		goto bA
	}
	goto bC
bD:
	kH = 0
	x = b + 1016
	fn = fk & 2147483644
bK:
	og = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	cc = 10
	kI = og*cc + kH
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(kI)
	fo = x + 4
	oh = int64(*(*uint32)(unsafe.Add(a, uint32(fo))))
	cd = 32
	kJ = oh*cc + int64(uint64(kI)>>(uint(cd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fo))) = uint32(kJ)
	fp = x + 8
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(fp))))
	kK = oi*cc + int64(uint64(kJ)>>(uint(cd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fp))) = uint32(kK)
	fq = x + 12
	oj = int64(*(*uint32)(unsafe.Add(a, uint32(fq))))
	kL = oj*cc + int64(uint64(kK)>>(uint(cd)%64))
	*(*uint32)(unsafe.Add(a, uint32(fq))) = uint32(kL)
	ek = int64(uint64(kL) >> (uint(cd) % 64))
	fr = x + 16
	fs = fn + -4
	if fs != 0 {
		kH = ek
		x = fr
		fn = fs
		goto bK
	}
	if fm == 0 {
		el = ek
		goto bG
	}
	kM = ek
	ft = fr
	goto bE
bI:
	mN = m.G1
	mO = m.G1
	Fn296(m, mO+76155, 43, mN+594764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	kQ = 0
	y = b + 1016
	fG = fD & 2147483644
bL:
	ol = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	ce = 10
	kR = ol*ce + kQ
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(kR)
	fH = y + 4
	om = int64(*(*uint32)(unsafe.Add(a, uint32(fH))))
	cf = 32
	kS = om*ce + int64(uint64(kR)>>(uint(cf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fH))) = uint32(kS)
	fI = y + 8
	on = int64(*(*uint32)(unsafe.Add(a, uint32(fI))))
	kT = on*ce + int64(uint64(kS)>>(uint(cf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fI))) = uint32(kT)
	fJ = y + 12
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(fJ))))
	kU = oo*ce + int64(uint64(kT)>>(uint(cf)%64))
	*(*uint32)(unsafe.Add(a, uint32(fJ))) = uint32(kU)
	em = int64(uint64(kU) >> (uint(cf) % 64))
	fK = y + 16
	fL = fG + -4
	if fL != 0 {
		kQ = em
		y = fK
		fG = fL
		goto bL
	}
	if fF == 0 {
		en = em
		goto bu
	}
	kV = em
	fM = fK
	goto bs
bw:
	mR = m.G1
	mS = m.G1
	Fn296(m, mS+76155, 43, mR+594764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if uint32(c5) < 125 {
		Y = c5
		goto d
	}
	mT = m.G1
	mU = m.G1
	Fn296(m, mU+76155, 43, mT+594764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	if uint32(c1) < 125 {
		Y = c1
		goto d
	}
	mV = m.G1
	mW = m.G1
	Fn296(m, mW+76155, 43, mV+594764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	goto aX
a6:
	kZ = 0
	z = b + 1016
	fY = fV & 2147483644
bM:
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cg = 1000000000
	k0 = oq*cg + kZ
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(k0)
	fZ = z + 4
	or = int64(*(*uint32)(unsafe.Add(a, uint32(fZ))))
	ch = 32
	k1 = or*cg + int64(uint64(k0)>>(uint(ch)%64))
	*(*uint32)(unsafe.Add(a, uint32(fZ))) = uint32(k1)
	f0 = z + 8
	os = int64(*(*uint32)(unsafe.Add(a, uint32(f0))))
	k2 = os*cg + int64(uint64(k1)>>(uint(ch)%64))
	*(*uint32)(unsafe.Add(a, uint32(f0))) = uint32(k2)
	f1 = z + 12
	ot = int64(*(*uint32)(unsafe.Add(a, uint32(f1))))
	k3 = ot*cg + int64(uint64(k2)>>(uint(ch)%64))
	*(*uint32)(unsafe.Add(a, uint32(f1))) = uint32(k3)
	eo = int64(uint64(k3) >> (uint(ch) % 64))
	f2 = z + 16
	f3 = fY + -4
	if f3 != 0 {
		kZ = eo
		z = f2
		fY = f3
		goto bM
	}
	if fX == 0 {
		ep = eo
		goto a9
	}
	k4 = eo
	f4 = f2
	goto a7
a5:
	al = 0
	if c == al {
		s = al
		t = al
		j = v
		n = V
		o = al
		goto n
	}
	gc = al
	gd = c
	goto bf
bb:
	mY = m.G1
	mZ = m.G1
	Fn296(m, mZ+76155, 43, mY+594732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if uint32(c7) < uint32(ao) {
		bh = bh + 4
		c7 = c7 + 1
		gb = an
		goto bc
	}
	ap = ao
	bi = an
	bj = an
	bk = ao
	goto r
aW:
	m3 = m.G1
	dc = 3
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(m3+463240+db<<(uint(dc)%32)))))
	gi = (gh + -1) & 1073741823
	gj = gi + 1
	gk = gj & dc
	if uint32(dc) <= uint32(gi) {
		goto bN
	}
	ld = 0
	gs = b + 1016
bO:
	le = ld
	bl = gs
	gt = gk
bP:
	oz = int64(*(*uint32)(unsafe.Add(a, uint32(bl))))
	lf = aE*oz + le
	*(*uint32)(unsafe.Add(a, uint32(bl))) = uint32(lf)
	lg = int64(uint64(lf) >> 32)
	gu = gt + -1
	if gu != 0 {
		le = lg
		bl = bl + 4
		gt = gu
		goto bP
	}
	er = lg
bQ:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if er == 0 {
		aq = dd
		goto bR
	}
	if 124 < uint32(dd) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dd<<2))) = base.I32_wrap_i64(er)
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	gv = m4 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(gv)
	aq = gv
bR:
	gw = aq & 65535
	gx = 0
	gy = base.B2i32(q != gx)
	if q == gx {
		bn = q
		bo = aq
		bp = gy
		bq = gw
		goto s
	}
	if aq&65535 == 0 {
		bn = q
		bo = aq
		bp = gy
		bq = gw
		goto s
	}
	gz = q
	bm = b + 1016
	de = 1
bT:
	df = *(*int32)(unsafe.Add(a, uint32(bm)))
	dg = df + gz
	*(*int32)(unsafe.Add(a, uint32(bm))) = dg
	ar = base.B2i32(uint32(dg) < uint32(df))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(dg) < uint32(df) {
		goto bU
	}
	bn = ar
	bo = as
	bp = ar
	bq = as
s:
	if bp == 0 {
		g = W
		goto a
	}
	if uint32(bo&65535) < 125 {
		dJ = bn
		dK = W
		dL = bq
		goto l
	}
	m7 = m.G1
	m8 = m.G1
	Fn296(m, m8+76155, 43, m7+594780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	k8 = 0
	A = b + 1016
	gl = gj & 2147483644
bV:
	ov = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	k9 = aE*ov + k8
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(k9)
	gm = A + 4
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(gm))))
	ci = 32
	la = aE*ow + int64(uint64(k9)>>(uint(ci)%64))
	*(*uint32)(unsafe.Add(a, uint32(gm))) = uint32(la)
	gn = A + 8
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(gn))))
	lb = aE*ox + int64(uint64(la)>>(uint(ci)%64))
	*(*uint32)(unsafe.Add(a, uint32(gn))) = uint32(lb)
	gp = A + 12
	oy = int64(*(*uint32)(unsafe.Add(a, uint32(gp))))
	lc = aE*oy + int64(uint64(lb)>>(uint(ci)%64))
	*(*uint32)(unsafe.Add(a, uint32(gp))) = uint32(lc)
	eq = int64(uint64(lc) >> (uint(ci) % 64))
	gq = A + 16
	gr = gl + -4
	if gr != 0 {
		k8 = eq
		A = gq
		gl = gr
		goto bV
	}
	if gk == 0 {
		er = eq
		goto bQ
	}
	ld = eq
	gs = gq
	goto bO
bS:
	m5 = m.G1
	m6 = m.G1
	Fn296(m, m6+76155, 43, m5+594780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	if uint32(de) < uint32(as) {
		gz = ar
		bm = bm + 4
		de = de + 1
		goto bT
	}
	bn = ar
	bo = as
	bp = ar
	bq = as
	goto s
bW:
	nh = m.G1
	ni = m.G1
	Fn296(m, ni+76155, 43, nh+594684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	nc = m.G1
	dm = 3
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(nc+463240+br<<(uint(dm)%32)))))
	gV = (gA + -1) & 1073741823
	gW = gV + 1
	gX = gW & dm
	if uint32(dm) <= uint32(gV) {
		goto bX
	}
	lv = 0
	g4 = b + 1016
bY:
	lw = lv
	bu = g4
	g5 = gX
bZ:
	oJ = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	lx = aF*oJ + lw
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(lx)
	ly = int64(uint64(lx) >> 32)
	g6 = g5 + -1
	if g6 != 0 {
		lw = ly
		bu = bu + 4
		g5 = g6
		goto bZ
	}
	ev = ly
b0:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ev == 0 {
		aw = dn
		goto b1
	}
	if 124 < uint32(dn) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dn<<2))) = base.I32_wrap_i64(ev)
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	g7 = nd + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(g7)
	aw = g7
b1:
	g8 = aw & 65535
	g9 = 0
	ha = base.B2i32(d != g9)
	if d == g9 {
		bw = d
		az = aw
		bx = ha
		by = g8
		goto t
	}
	if aw&65535 == 0 {
		bw = d
		az = aw
		bx = ha
		by = g8
		goto t
	}
	hb = d
	bv = b + 1016
	do = 1
b3:
	dp = *(*int32)(unsafe.Add(a, uint32(bv)))
	dq = dp + hb
	*(*int32)(unsafe.Add(a, uint32(bv))) = dq
	ax = base.B2i32(uint32(dq) < uint32(dp))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(dq) < uint32(dp) {
		goto b4
	}
	bw = ax
	az = ay
	bx = ax
	by = ay
t:
	if bx == 0 {
		E = az
		goto j
	}
	if 124 < uint32(az&65535) {
		goto bW
	}
	hc = bw
	hd = by
	goto ab
Z:
	gC = l & 65535
	if gC == 0 {
		goto b5
	}
	gD = (gC + -1) & 1073741823
	gE = gD + 1
	gF = 3
	gG = gE & gF
	if uint32(gF) <= uint32(gD) {
		goto b6
	}
	lm = 0
	gN = b + 1016
b7:
	ln = lm
	bs = gN
	gO = gG
b8:
	oE = int64(*(*uint32)(unsafe.Add(a, uint32(bs))))
	lo = oE*1000000000 + ln
	*(*uint32)(unsafe.Add(a, uint32(bs))) = uint32(lo)
	lp = int64(uint64(lo) >> 32)
	gP = gO + -1
	if gP != 0 {
		ln = lp
		bs = bs + 4
		gO = gP
		goto b8
	}
	et = lp
b9:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if et == 0 {
		at = di
		goto ca
	}
	if 124 < uint32(di) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+di<<2))) = base.I32_wrap_i64(et)
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	gQ = m9 + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(gQ)
	at = gQ
ca:
	gR = at & 65535
	gS = 0
	gT = base.B2i32(d != gS)
	if d == gS {
		b7 = d
		aC = at
		b8 = gT
		b9 = gR
		goto e
	}
	if at&65535 == 0 {
		b7 = d
		aC = at
		b8 = gT
		b9 = gR
		goto e
	}
	gU = d
	bt = b + 1016
	dj = 1
cc:
	dk = *(*int32)(unsafe.Add(a, uint32(bt)))
	dl = dk + gU
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl
	au = base.B2i32(uint32(dl) < uint32(dk))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if uint32(dl) < uint32(dk) {
		goto cd
	}
	b7 = au
	aC = av
	b8 = au
	b9 = av
	goto e
b6:
	lh = 0
	C = b + 1016
	gH = gE & 2147483644
ce:
	oA = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	cj = 1000000000
	li = oA*cj + lh
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(li)
	gI = C + 4
	oB = int64(*(*uint32)(unsafe.Add(a, uint32(gI))))
	ck = 32
	lj = oB*cj + int64(uint64(li)>>(uint(ck)%64))
	*(*uint32)(unsafe.Add(a, uint32(gI))) = uint32(lj)
	gJ = C + 8
	oC = int64(*(*uint32)(unsafe.Add(a, uint32(gJ))))
	lk = oC*cj + int64(uint64(lj)>>(uint(ck)%64))
	*(*uint32)(unsafe.Add(a, uint32(gJ))) = uint32(lk)
	gK = C + 12
	oD = int64(*(*uint32)(unsafe.Add(a, uint32(gK))))
	ll = oD*cj + int64(uint64(lk)>>(uint(ck)%64))
	*(*uint32)(unsafe.Add(a, uint32(gK))) = uint32(ll)
	es = int64(uint64(ll) >> (uint(ck) % 64))
	gL = C + 16
	gM = gH + -4
	if gM != 0 {
		lh = es
		C = gL
		gH = gM
		goto ce
	}
	if gG == 0 {
		et = es
		goto b9
	}
	lm = es
	gN = gL
	goto b7
b5:
	dh = 0
	if d == dh {
		l = dh
		r = B
		Q = X
		goto h
	}
	ke = d
	kf = dh
	goto C
cb:
	na = m.G1
	nb = m.G1
	Fn296(m, nb+76155, 43, na+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if uint32(dj) < uint32(av) {
		gU = au
		bt = bt + 4
		dj = dj + 1
		goto cc
	}
	b7 = au
	aC = av
	b8 = au
	b9 = av
	goto e
bX:
	lq = 0
	D = b + 1016
	gY = gW & 2147483644
cf:
	oF = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	lr = aF*oF + lq
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(lr)
	gZ = D + 4
	oG = int64(*(*uint32)(unsafe.Add(a, uint32(gZ))))
	cl = 32
	ls = aF*oG + int64(uint64(lr)>>(uint(cl)%64))
	*(*uint32)(unsafe.Add(a, uint32(gZ))) = uint32(ls)
	g0 = D + 8
	oH = int64(*(*uint32)(unsafe.Add(a, uint32(g0))))
	lt = aF*oH + int64(uint64(ls)>>(uint(cl)%64))
	*(*uint32)(unsafe.Add(a, uint32(g0))) = uint32(lt)
	g1 = D + 12
	oI = int64(*(*uint32)(unsafe.Add(a, uint32(g1))))
	lu = aF*oI + int64(uint64(lt)>>(uint(cl)%64))
	*(*uint32)(unsafe.Add(a, uint32(g1))) = uint32(lu)
	eu = int64(uint64(lu) >> (uint(cl) % 64))
	g2 = D + 16
	g3 = gY + -4
	if g3 != 0 {
		lq = eu
		D = g2
		gY = g3
		goto cf
	}
	if gX == 0 {
		ev = eu
		goto b0
	}
	lv = eu
	g4 = g2
	goto bY
b2:
	ne = m.G1
	nf = m.G1
	Fn296(m, nf+76155, 43, ne+594684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	if uint32(do) < uint32(ay) {
		hb = ax
		bv = bv + 4
		do = do + 1
		goto b3
	}
	bw = ax
	az = ay
	bx = ax
	by = ay
	goto t
I:
	if nm == 0 {
		goto cg
	}
	g = 770
	goto a
J:
	if nq == 0 {
		goto ch
	}
	g = 770
	goto a
K:
	if nu == 0 {
		goto ci
	}
	g = 770
	goto a
ae:
	ib = 770
	dF = 0
	ic = E & 65535
	if ic == dF {
		e = ib
		f = dF
		goto b
	}
	id = (ic + -1) & 1073741823
	ie = id + 1
	ig = 3
	ih = ie & ig
	if uint32(ig) <= uint32(id) {
		goto cj
	}
	l9 = 0
	io = b + 1016
ck:
	ip = ih
	ma = l9
	bP = io
cl:
	o5 = int64(*(*uint32)(unsafe.Add(a, uint32(bP))))
	mb = o5*10 + ma
	*(*uint32)(unsafe.Add(a, uint32(bP))) = uint32(mb)
	mc = int64(uint64(mb) >> 32)
	iq = ip + -1
	if iq != 0 {
		ip = iq
		ma = mc
		bP = bP + 4
		goto cl
	}
	eD = mc
cm:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if eD == 0 {
		is = dG
		goto cn
	}
	if 124 < uint32(dG) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dG<<2))) = base.I32_wrap_i64(eD)
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	ir = nx + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(ir)
	is = ir
cn:
	if is&65535 == 0 {
		e = ib
		f = dF
		goto b
	}
	it = 1
	bQ = b + 1016
	dH = it
	iu = it
cp:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = bR + iu
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	ny = base.B2i32(uint32(bR) <= uint32(bS))
	if uint32(bR) <= uint32(bS) {
		goto cq
	}
	if uint32(dH) < uint32(dI) {
		bQ = bQ + 4
		dH = dH + 1
		iu = base.B2i32(uint32(bS) < uint32(bR))
		goto cp
	}
cq:
	if ny == 0 {
		goto cr
	}
	g = 770
	goto a
ad:
	bA = 0 - bz
cs:
	if uint32(k) <= uint32(bA) {
		goto ct
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ae+bA))))
	if nj == 48 {
		bA = bA + 1
		goto cs
	}
	hf = 770
	ds = 0
	hg = E & 65535
	if hg == ds {
		e = hf
		f = ds
		goto b
	}
	hh = (hg + -1) & 1073741823
	hi = hh + 1
	hj = 3
	hk = hi & hj
	if uint32(hj) <= uint32(hh) {
		goto cu
	}
	lW = 0
	h4 = b + 1016
cv:
	h5 = hk
	lX = lW
	bL = h4
cw:
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	lY = o0*10 + lX
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(lY)
	lZ = int64(uint64(lY) >> 32)
	h6 = h5 + -1
	if h6 != 0 {
		h5 = h6
		lX = lZ
		bL = bL + 4
		goto cw
	}
	eB = lZ
cx:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if eB == 0 {
		h8 = dC
		goto cy
	}
	if 124 < uint32(dC) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dC<<2))) = base.I32_wrap_i64(eB)
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	h7 = nt + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(h7)
	h8 = h7
cy:
	if h8&65535 == 0 {
		e = hf
		f = ds
		goto b
	}
	h9 = 1
	dD = h9
	bM = b + 1016
	ia = h9
cA:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = bN + ia
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	nu = base.B2i32(uint32(bN) <= uint32(bO))
	if uint32(bN) <= uint32(bO) {
		goto K
	}
	if uint32(dD) < uint32(dE) {
		dD = dD + 1
		bM = bM + 4
		ia = base.B2i32(uint32(bO) < uint32(bN))
		goto cA
	}
	goto K
cu:
	lR = 0
	H = b + 1016
	hY = hi & 2147483644
cB:
	oW = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	cq = 10
	lS = oW*cq + lR
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(lS)
	hZ = H + 4
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(hZ))))
	cr = 32
	lT = oX*cq + int64(uint64(lS)>>(uint(cr)%64))
	*(*uint32)(unsafe.Add(a, uint32(hZ))) = uint32(lT)
	h0 = H + 8
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(h0))))
	lU = oY*cq + int64(uint64(lT)>>(uint(cr)%64))
	*(*uint32)(unsafe.Add(a, uint32(h0))) = uint32(lU)
	h1 = H + 12
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(h1))))
	lV = oZ*cq + int64(uint64(lU)>>(uint(cr)%64))
	*(*uint32)(unsafe.Add(a, uint32(h1))) = uint32(lV)
	eA = int64(uint64(lV) >> (uint(cr) % 64))
	h2 = H + 16
	h3 = hY + -4
	if h3 != 0 {
		lR = eA
		H = h2
		hY = h3
		goto cB
	}
	if hk == 0 {
		eB = eA
		goto cx
	}
	lW = eA
	h4 = h2
	goto cv
ct:
	hl = 769
	if i == 0 {
		g = hl
		goto a
	}
	bB = 0
	dt = i
cC:
	if 7 < uint32(h+bB) {
		goto cD
	}
	bC = 0 - bB
cE:
	if uint32(h) <= uint32(bC) {
		g = hl
		goto a
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(i+bC))))
	if nk == 48 {
		bC = bC + 1
		goto cE
	}
	hm = 770
	du = 0
	hn = E & 65535
	if hn == du {
		e = hm
		f = du
		goto b
	}
	ho = (hn + -1) & 1073741823
	hp = ho + 1
	hq = 3
	hr = hp & hq
	if uint32(hq) <= uint32(ho) {
		goto cF
	}
	lE = 0
	hy = b + 1016
cG:
	hz = hr
	lF = lE
	bD = hy
cH:
	oP = int64(*(*uint32)(unsafe.Add(a, uint32(bD))))
	lG = oP*10 + lF
	*(*uint32)(unsafe.Add(a, uint32(bD))) = uint32(lG)
	lH = int64(uint64(lG) >> 32)
	hA = hz + -1
	if hA != 0 {
		hz = hA
		lF = lH
		bD = bD + 4
		goto cH
	}
	ex = lH
cI:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ex == 0 {
		hC = dv
		goto cJ
	}
	if 124 < uint32(dv) {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dv<<2))) = base.I32_wrap_i64(ex)
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	hB = nl + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(hB)
	hC = hB
cJ:
	if hC&65535 == 0 {
		e = hm
		f = du
		goto b
	}
	hD = 1
	dw = hD
	bE = b + 1016
	hE = hD
cL:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = bF + hE
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	nm = base.B2i32(uint32(bF) <= uint32(bG))
	if uint32(bF) <= uint32(bG) {
		goto I
	}
	if uint32(dw) < uint32(dx) {
		dw = dw + 1
		bE = bE + 4
		hE = base.B2i32(uint32(bG) < uint32(bF))
		goto cL
	}
	goto I
cM:
	hF = 770
	dy = 0
	hG = E & 65535
	if hG == dy {
		e = hF
		f = dy
		goto b
	}
	hH = (hG + -1) & 1073741823
	hI = hH + 1
	hJ = 3
	hK = hI & hJ
	if uint32(hJ) <= uint32(hH) {
		goto cN
	}
	lN = 0
	hR = b + 1016
cO:
	hS = hK
	lO = lN
	bH = hR
cP:
	oV = int64(*(*uint32)(unsafe.Add(a, uint32(bH))))
	lP = oV*10 + lO
	*(*uint32)(unsafe.Add(a, uint32(bH))) = uint32(lP)
	lQ = int64(uint64(lP) >> 32)
	hT = hS + -1
	if hT != 0 {
		hS = hT
		lO = lQ
		bH = bH + 4
		goto cP
	}
	ez = lQ
cQ:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if ez == 0 {
		hV = dz
		goto cR
	}
	if 124 < uint32(dz) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+dz<<2))) = base.I32_wrap_i64(ez)
	np = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	hU = np + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(hU)
	hV = hU
cR:
	if hV&65535 == 0 {
		e = hF
		f = dy
		goto b
	}
	hW = 1
	dA = hW
	bI = b + 1016
	hX = hW
cT:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = bJ + hX
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	nq = base.B2i32(uint32(bJ) <= uint32(bK))
	if uint32(bJ) <= uint32(bK) {
		goto J
	}
	if uint32(dA) < uint32(dB) {
		dA = dA + 1
		bI = bI + 4
		hX = base.B2i32(uint32(bK) < uint32(bJ))
		goto cT
	}
	goto J
cD:
	oQ = *(*int64)(unsafe.Add(a, uint32(dt)))
	if oQ == 3472328296227680304 {
		bB = bB + -8
		dt = dt + 8
		goto cC
	}
	goto cM
cF:
	lz = 0
	F = b + 1016
	hs = hp & 2147483644
cU:
	oL = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	cm = 10
	lA = oL*cm + lz
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(lA)
	ht = F + 4
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(ht))))
	cn = 32
	lB = oM*cm + int64(uint64(lA)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(ht))) = uint32(lB)
	hu = F + 8
	oN = int64(*(*uint32)(unsafe.Add(a, uint32(hu))))
	lC = oN*cm + int64(uint64(lB)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(hu))) = uint32(lC)
	hv = F + 12
	oO = int64(*(*uint32)(unsafe.Add(a, uint32(hv))))
	lD = oO*cm + int64(uint64(lC)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(hv))) = uint32(lD)
	ew = int64(uint64(lD) >> (uint(cn) % 64))
	hw = F + 16
	hx = hs + -4
	if hx != 0 {
		lz = ew
		F = hw
		hs = hx
		goto cU
	}
	if hr == 0 {
		ex = ew
		goto cI
	}
	lE = ew
	hy = hw
	goto cG
cK:
	nn = m.G1
	no = m.G1
	Fn296(m, no+76155, 43, nn+594700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	lI = 0
	G = b + 1016
	hL = hI & 2147483644
cV:
	oR = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	co = 10
	lJ = oR*co + lI
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(lJ)
	hM = G + 4
	oS = int64(*(*uint32)(unsafe.Add(a, uint32(hM))))
	cp = 32
	lK = oS*co + int64(uint64(lJ)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(hM))) = uint32(lK)
	hN = G + 8
	oT = int64(*(*uint32)(unsafe.Add(a, uint32(hN))))
	lL = oT*co + int64(uint64(lK)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(hN))) = uint32(lL)
	hO = G + 12
	oU = int64(*(*uint32)(unsafe.Add(a, uint32(hO))))
	lM = oU*co + int64(uint64(lL)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(hO))) = uint32(lM)
	ey = int64(uint64(lM) >> (uint(cp) % 64))
	hP = G + 16
	hQ = hL + -4
	if hQ != 0 {
		lI = ey
		G = hP
		hL = hQ
		goto cV
	}
	if hK == 0 {
		ez = ey
		goto cQ
	}
	lN = ey
	hR = hP
	goto cO
cS:
	nr = m.G1
	ns = m.G1
	Fn296(m, ns+76155, 43, nr+594700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	nv = m.G1
	nw = m.G1
	Fn296(m, nw+76155, 43, nv+594716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	l4 = 0
	I = b + 1016
	ii = ie & 2147483644
cW:
	o1 = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	cs = 10
	l5 = o1*cs + l4
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(l5)
	ij = I + 4
	o2 = int64(*(*uint32)(unsafe.Add(a, uint32(ij))))
	ct = 32
	l6 = o2*cs + int64(uint64(l5)>>(uint(ct)%64))
	*(*uint32)(unsafe.Add(a, uint32(ij))) = uint32(l6)
	ik = I + 8
	o3 = int64(*(*uint32)(unsafe.Add(a, uint32(ik))))
	l7 = o3*cs + int64(uint64(l6)>>(uint(ct)%64))
	*(*uint32)(unsafe.Add(a, uint32(ik))) = uint32(l7)
	il = I + 12
	o4 = int64(*(*uint32)(unsafe.Add(a, uint32(il))))
	l8 = o4*cs + int64(uint64(l7)>>(uint(ct)%64))
	*(*uint32)(unsafe.Add(a, uint32(il))) = uint32(l8)
	eC = int64(uint64(l8) >> (uint(ct) % 64))
	im = I + 16
	in = ii + -4
	if in != 0 {
		l4 = eC
		I = im
		ii = in
		goto cW
	}
	if ih == 0 {
		eD = eC
		goto cm
	}
	l9 = eC
	io = im
	goto ck
co:
	nz = m.G1
	nA = m.G1
	Fn296(m, nA+76155, 43, nz+594716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if uint32(dI) < 125 {
		Y = dI
		goto d
	}
	nB = m.G1
	nC = m.G1
	Fn296(m, nC+76155, 43, nB+594716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	if uint32(dE) < 125 {
		Y = dE
		goto d
	}
	nD = m.G1
	nE = m.G1
	Fn296(m, nE+76155, 43, nD+594716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	if uint32(dB) < 125 {
		Y = dB
		goto d
	}
	nF = m.G1
	nG = m.G1
	Fn296(m, nG+76155, 43, nF+594700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	if 125 <= uint32(dx) {
		goto aK
	}
	Y = dx
	goto d
ay:
	j6 = 2
	b4 = b3 << (uint(j6) % 32)
	b5 = b2 << (uint(j6) % 32)
cX:
	d6 = 0
	if b5 == d6 {
		aB = d6
		goto k
	}
	if b4 == 0 {
		aB = d6
		goto k
	}
	j7 = -4
	d7 = *(*int32)(unsafe.Add(a, uint32(b+508+b5)))
	d8 = *(*int32)(unsafe.Add(a, uint32(b+1012+b4)))
	if d7 == d8 {
		b4 = b4 + j7
		b5 = b5 + j7
		goto cX
	}
	aB = base.B2i32(uint32(d8) < uint32(d7)) - base.B2i32(uint32(d7) < uint32(d8))
	goto k
E:
	n3 = m.G1
	n4 = m.G1
	Fn296(m, n4+76155, 43, n3+594812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	n1 = m.G1
	n2 = m.G1
	Fn296(m, n2+76155, 43, n1+594828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d0 = int32(uint32(aA) >> 5)
	if d0 == 0 {
		goto c
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	jY = d0 + d1
	if 125 < uint32(jY) {
		goto L
	}
	if d1 == 0 {
		goto c
	}
	jZ = 2
	d2 = d0 << (uint(jZ) % 32)
	j0 = d1 << (uint(jZ) % 32)
	if j0 == 0 {
		goto cY
	}
	j1 = b + 1016
	base.MemoryCopy(m, j1+d2, j1, j0)
cY:
	if d2 == 0 {
		goto cZ
	}
	base.MemoryFill(m, b+1016, int32(0), d2)
cZ:
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(jY)
	goto c
v:
	mj = int64(uint64(cv) >> 11)
	mk = cv & 2047
	ml = 1024
	jV = base.B2i32(mk == ml)
	mm = mj + base.I64_extend_i32_u(base.B2i32(uint64(ml) < uint64(mk))|jV&dZ|jV&base.I32_wrap_i64(mj))
	if uint64(mm) < 9007199254740992 {
		goto c0
	}
	jW = 1023
c1:
	b1 = jW + (dY - dX)
	n0 = base.B2i32(2046 < uint32(b1))
	if 2046 < uint32(b1) {
		goto c2
	}
	jX = b1
c3:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jX
	if 2046 < uint32(b1) {
		goto c4
	}
	mn = mm & 4503599627370495
c5:
	*(*int64)(unsafe.Add(a, uint32(l0))) = mn
	goto aJ
w:
	nZ = *(*int32)(unsafe.Add(a, uint32(b+8+ad<<2+-4)))
	dX = base.I32_clz(nZ)
	cv = eJ
	dY = ad << 5
	dZ = dW
	goto v
x:
	eJ = eI
	dW = 0
	goto w
c6:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eI = mi << (uint(base.I64_clz(mi)) % 64)
	goto x
c7:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eI = base.I64_extend_i32_u(jU) << (uint(base.I64_extend_i32_u(base.I32_clz(jU)^32)) % 64)
	goto x
y:
	nX = m.G1
	nY = m.G1
	Fn296(m, nY+76155, 43, nX+594844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	dS = int32(uint32(Z) >> 5)
	if dS != 0 {
		goto c8
	}
	jN = bZ
c9:
	ad = jN & 65535
	switch ad {
	case 0:
		dX = ad
		cv = 0
		dY = ad
		dZ = 0
		goto v
	case 1:
		goto c7
	case 2:
		goto c6
	default:
	}
	jO = ad << 2
	jP = b + 8 + jO
	jQ = *(*int32)(unsafe.Add(a, uint32(jP+-4)))
	jR = base.I32_clz(jQ)
	jS = 32
	mg = base.I64_extend_i32_u(jR ^ jS)
	mh = *(*int64)(unsafe.Add(a, uint32(jP+-12)))
	eH = base.I64_extend_i32_u(jQ)<<(uint(mg)%64) | int64(uint64(mh)>>(uint(base.I64_extend_i32_u(jS-jR))%64))
	jT = 1
	if mh<<(uint(mg)%64) != 0 {
		eJ = eH
		dW = jT
		goto w
	}
	b0 = jO
da:
	if b0 == 12 {
		eI = eH
		goto x
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b+-8+b0)))
	if nW == 0 {
		b0 = b0 + -4
		goto da
	}
	eJ = eH
	dW = jT
	goto w
ar:
	nU = m.G1
	nV = m.G1
	Fn296(m, nV+76155, 43, nU+594796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	nR = Fn3833(m, b+8, Z)
	a = m.M
	if nR == 0 {
		goto y
	}
	O = Z & 31
	if O == 0 {
		goto z
	}
	ac = 32 - O
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	if jo != 0 {
		goto db
	}
	dR = 0
M:
	jI = int32(uint32(dR) >> (uint(ac) % 32))
	if jI == 0 {
		goto z
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	if 124 < uint32(jJ) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+jJ<<2))) = jI
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+508)))
	nT = nS + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+508)) = uint16(nT)
	goto z
ah:
	if 2035 < l3 {
		goto dc
	}
	md = int64(uint64(l2)>>11) & 4503599627370495
dd:
	iy = 2036
	if l3 < iy {
		goto de
	}
	iz = iy
df:
	eF = md
	iA = iz + 11
	goto am
ai:
	ix = iv
	goto aj
ak:
	eE = 0
	goto al
dc:
	md = 0
	goto dd
de:
	iz = l3
	goto df
an:
	eG = me
	goto ao
ap:
	iC = iB
	goto aq
av:
	ab = 32 - J
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if i2 != 0 {
		goto dg
	}
	dP = 0
N:
	jm = int32(uint32(dP) >> (uint(ab) % 32))
	if jm == 0 {
		goto D
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if 124 < uint32(jn) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+512+jn<<2))) = jm
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	nQ = nP + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(nQ)
	goto D
au:
	K = aA & 31
	if K == 0 {
		goto u
	}
	aa = 32 - K
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if iG != 0 {
		goto dh
	}
	dN = 0
O:
	i0 = int32(uint32(dN) >> (uint(aa) % 32))
	if i0 == 0 {
		goto u
	}
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	if 124 < uint32(i1) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b+1016+i1<<2))) = i0
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1516)))
	nO = nN + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(nO)
	goto u
as:
	iE = -1074
	goto at
dh:
	iH = (iG + -1) & 1073741823
	iI = iH + 1
	iJ = 3
	iK = iI & iJ
	if uint32(iJ) <= uint32(iH) {
		goto di
	}
	iV = b + 1016
	iW = 0
dj:
	bU = iV
	iX = iW
	iY = iK
dk:
	dM = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = int32(int64(int32(uint32(iX)>>(uint(aa)%32))) | int64(dM<<(uint(K)%32)))
	iZ = iY + -1
	if iZ != 0 {
		bU = bU + 4
		iX = dM
		iY = iZ
		goto dk
	}
	dN = dM
	goto O
di:
	L = b + 1016
	iL = 0
	iM = iI & 2147483644
dl:
	iN = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(iN<<(uint(K)%32)) | int64(int32(uint32(iL)>>(uint(aa)%32))))
	iO = L + 4
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = int32(int64(iP<<(uint(K)%32)) | int64(int32(uint32(iN)>>(uint(aa)%32))))
	iQ = L + 8
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = int32(int64(iR<<(uint(K)%32)) | int64(int32(uint32(iP)>>(uint(aa)%32))))
	iS = L + 12
	bT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = int32(int64(bT<<(uint(K)%32)) | int64(int32(uint32(iR)>>(uint(aa)%32))))
	iT = L + 16
	iU = iM + -4
	if iU != 0 {
		L = iT
		iL = bT
		iM = iU
		goto dl
	}
	if iK == 0 {
		dN = bT
		goto O
	}
	iV = iT
	iW = bT
	goto dj
dg:
	i3 = (i2 + -1) & 1073741823
	i4 = i3 + 1
	i5 = 3
	i6 = i4 & i5
	if uint32(i5) <= uint32(i3) {
		goto dm
	}
	jh = b + 512
	ji = 0
dn:
	bW = jh
	jj = ji
	jk = i6
do:
	dO = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = int32(int64(int32(uint32(jj)>>(uint(ab)%32))) | int64(dO<<(uint(J)%32)))
	jl = jk + -1
	if jl != 0 {
		bW = bW + 4
		jj = dO
		jk = jl
		goto do
	}
	dP = dO
	goto N
dm:
	N = b + 512
	i7 = 0
	i8 = i4 & 2147483644
dp:
	i9 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(i9<<(uint(J)%32)) | int64(int32(uint32(i7)>>(uint(ab)%32))))
	ja = N + 4
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = int32(int64(jb<<(uint(J)%32)) | int64(int32(uint32(i9)>>(uint(ab)%32))))
	jc = N + 8
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = int32(int64(jd<<(uint(J)%32)) | int64(int32(uint32(jb)>>(uint(ab)%32))))
	je = N + 12
	bV = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(je))) = int32(int64(bV<<(uint(J)%32)) | int64(int32(uint32(jd)>>(uint(ab)%32))))
	jf = N + 16
	jg = i8 + -4
	if jg != 0 {
		N = jf
		i7 = bV
		i8 = jg
		goto dp
	}
	if i6 == 0 {
		dP = bV
		goto N
	}
	jh = jf
	ji = bV
	goto dn
db:
	jp = (jo + -1) & 1073741823
	jq = jp + 1
	jr = 3
	js = jq & jr
	if uint32(jr) <= uint32(jp) {
		goto dq
	}
	jD = b + 8
	jE = 0
dr:
	bY = jD
	jF = jE
	jG = js
ds:
	dQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = int32(int64(int32(uint32(jF)>>(uint(ac)%32))) | int64(dQ<<(uint(O)%32)))
	jH = jG + -1
	if jH != 0 {
		bY = bY + 4
		jF = dQ
		jG = jH
		goto ds
	}
	dR = dQ
	goto M
dq:
	P = b + 8
	jt = 0
	ju = jq & 2147483644
dt:
	jv = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = int32(int64(jv<<(uint(O)%32)) | int64(int32(uint32(jt)>>(uint(ac)%32))))
	jw = P + 4
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = int32(int64(jx<<(uint(O)%32)) | int64(int32(uint32(jv)>>(uint(ac)%32))))
	jy = P + 8
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = int32(int64(jz<<(uint(O)%32)) | int64(int32(uint32(jx)>>(uint(ac)%32))))
	jA = P + 12
	bX = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = int32(int64(bX<<(uint(O)%32)) | int64(int32(uint32(jz)>>(uint(ac)%32))))
	jB = P + 16
	jC = ju + -4
	if jC != 0 {
		P = jB
		jt = bX
		ju = jC
		goto dt
	}
	if js == 0 {
		dR = bX
		goto M
	}
	jD = jB
	jE = bX
	goto dr
c8:
	dT = dS + bZ
	if 125 < uint32(dT) {
		goto y
	}
	if bZ == 0 {
		dU = 0
		dX = dU
		cv = 0
		dY = dU
		dZ = dU
		goto v
	}
	jK = 2
	dV = dS << (uint(jK) % 32)
	jL = bZ << (uint(jK) % 32)
	if jL == 0 {
		goto du
	}
	jM = b + 8
	base.MemoryCopy(m, jM+dV, jM, jL)
du:
	if dV == 0 {
		goto dv
	}
	base.MemoryFill(m, b+8, int32(0), dV)
dv:
	*(*uint16)(unsafe.Add(a, uint32(b)+508)) = uint16(dT)
	jN = dT
	goto c9
c0:
	jW = 1022
	goto c1
c2:
	jX = 2047
	goto c3
c4:
	mn = 0
	goto c5
az:
	mr = 0
	ka = 1 - l3
	kb = 64
	if ka < kb {
		goto dw
	}
	kc = kb
dx:
	if l3 < -62 {
		goto dy
	}
	eL = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(kc)) % 64))
dz:
	switch aB & 255 {
	case 0:
		goto dA
	case 1:
		goto dB
	default:
		eM = mr
	}
P:
	ms = eM + eL
	mt = ms
	kd = base.B2i32(4503599627370495 < uint64(ms))
	goto aI
aB:
	eK = 1
	goto F
aA:
	eK = mo & 1
	goto F
aC:
	j8 = 11
	goto aD
aE:
	mq = 0
	goto aF
aG:
	j9 = 2047
	goto aH
dw:
	kc = ka
	goto dx
dy:
	eL = mr
	goto dz
dB:
	eM = 1
	goto P
dA:
	eM = eL & 1
	goto P
}
func Fn2979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, oX, dT, bl, bm, aE, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, oY, d int32
	var fd, f, c, n, h, e, b, o, D, k, fe, V, H, W, X, Y int32
	var Z, aa, I, ab, p, q, r, ac, L, ad, J, ae, af, ag, ah, ai int32
	var K, aj, s, t, u, ak, al, N, E, F, G, ff, ho, b1, am, an int32
	var ao, av, cw, S, aw, fg, oZ, o0, o1, hp, fh, hq, hr, jR, hs, fi int32
	var fj, c0, fk, ex, c1, o2, ey, fl, c2, ez, eA, cx, o3, fm, fn, c3 int32
	var fo, eB, c4, o4, o5, o6, o7, ht, hu, hv, o8, o9, pa, hw, hx, pb int32
	var eC, dU, jS, jT, hy, jU, jV, pc, hz, hA, pd, c5, jW, hB, aF, pe int32
	var O, jX, fp, fq, pf, dV, pg, jY, hC, jZ, j0, dW, dX, dY, j1, j2 int32
	var j3, ph, pi, pj, j4, pk, pl, cy, j5, hD, hE, hF, fr, hG, hH, pm int32
	var hI, eD, j6, hJ, j7, pn, eE, po, fs, j8, pp, hK, pq, j9, ka, pr int32
	var ps, hL, kb, kc, kd, pt, pu, pv, pw, hM, eF, ke, kf, ft, hN, kg int32
	var fu, fv, fw, fx, eG, eH, eI, px, py, pz, fy, kh, ki, pA, pB, pC int32
	var fz, kj, pD, fA, fB, kk, pE, hO, pF, kl, km, pG, pH, hP, kn, ko int32
	var kp, pI, kq, pJ, pK, pL, kr, ks, kt, ku, kv, kw, kx, cz, b2, cA int32
	var cB, cC, cD, b3, cE, P, pM, b4, hQ, dZ, ky, d0, kz, hR, cF, kA int32
	var hS, pN, pO, kB, hT, hU, kC, hV, kD, hW, hX, c6, kE, pP, hY, hZ int32
	var kF, h0, kG, h1, fC, h2, pQ, h3, pR, pS, c7, h4, kH, pT, kI, h5 int32
	var pU, pV, pW, pX, pY, fD, kJ, pZ, h6, p0, p1, c8, h7, kK, p2, kL int32
	var h8, p3, p4, p5, p6, p7, fE, h9, kM, p8, cG, p9, qa, kN, ia, kO int32
	var qb, ib, qc, ic, qd, kP, kQ, eJ, eK, id, ie, qe, ig, qf, ih, qg int32
	var ii, qh, kR, kS, d1, d2, ij, kT, qi, ik, qj, il, qk, kU, kV, eL int32
	var eM, eN, fF, fG, eO, eP, b5, c9, cH, d3, d4, d5, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, ql, qm, qn, lc int32
	var qo, cI, qp, da, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo int32
	var lp, fH, im, fI, lq, in, qq, lr, ls, lt, lu, io, b6, db, dc, dd int32
	var de, b7, df, dg, dh, di, fJ, az, lv, lw, lx, ip, ly, lz, lA, qr int32
	var qs, lB, cJ, qt, qu, fK, b8, ap, ax, aq, ar, cK, T, b9, ay, fL int32
	var qv, qw, qx, iq, fM, ir, is, lC, it, fN, fO, dj, fP, eQ, dk, qy int32
	var eR, fQ, dl, eS, eT, cL, qz, fR, fS, dm, fT, eU, dn, qA, qB, qC int32
	var qD, iu, iv, iw, qE, qF, qG, ix, iy, qH, eV, d6, lD, lE, iz, lF int32
	var lG, qI, iA, iB, qJ, do, lH, iC, aG, qK, Q, lI, fU, fV, qL, d7 int32
	var qM, lJ, iD, lK, lL, d8, d9, ea, lM, lN, lO, qN, qO, qP, lP, qQ int32
	var qR, cM, lQ, iE, iF, iG, fW, iH, fX, fY, lR, fZ, f0, f1, iI, iJ int32
	var qS, iK, eW, lS, iL, lT, qT, eX, qU, f2, lU, qV, iM, qW, lV, lW int32
	var qX, qY, iN, lX, lY, lZ, qZ, q0, q1, q2, eY, eZ, e0, q3, q4, q5 int32
	var f3, l7, iO, e1, l8, l9, ma, q6, q7, q8, f4, mb, q9, f5, f6, mc int32
	var ra, iP, rb, md, me, rc, rd, iQ, mf, mg, mh, re, mi, rf, rg, rh int32
	var mj, mk, ml, mm, mn, mo, mp, cN, ca, cO, cP, cQ, cR, cb, cS, mq int32
	var iR, eb, mr, ec, ms, iS, f7, mt, f8, f9, mu, iT, e2, e3, iU, mv int32
	var iV, ri, rj, dp, iW, mw, rk, mx, iX, rl, rm, rn, ro, rp, my, iY int32
	var iZ, rq, rr, dq, i0, mz, rs, mA, i1, rt, ru, rv, rw, rx, mB, mC int32
	var mD, mE, mF, mG, i2, mH, ry, i3, rz, i4, rA, mI, mJ, e4, e5, i5 int32
	var i6, rB, i7, rC, i8, rD, i9, rE, mK, mL, ed, ee, ja, mM, rF, jb int32
	var rG, jc, rH, mN, mO, e6, e7, e8, e9, ga, gb, fa, dr, cc, cT, ef int32
	var eg, eh, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, m5, rI, rJ, rK, m6, ds, m7, m8, m9, na, nb, nc, nd, ne int32
	var nf, ng, nh, ni, nj, gc, jd, gd, nk, je, rL, nl, jf, nm, nn, no int32
	var cd, dt, du, dv, dw, ce, dx, dy, dz, dA, dB, ge, aA, jg, np, jh int32
	var nq, nr, ns, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, v, cf, w, j, aB, as, l, g, aH, aC, U, cg, ch, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, ci, bc, g0, g1 int32
	var g2, ji, fb, rM, fc, rN, jj, nt, nu, nv, nw, rO, nx, rP, ny, rQ int32
	var dC, jk, rR, rS, dD, jl, nz, rT, nA, jm, rU, rV, rW, rX, jn, g3 int32
	var rY, ei, R, rZ, cj, jo, ej, nB, ek, nC, jp, cU, nD, jq, r0, r1 int32
	var nE, jr, js, nF, jt, r2, ju, nG, g4, r3, r4, nH, dE, jv, r5, r6 int32
	var dF, jw, nI, r7, nJ, jx, r8, r9, sa, sb, jy, nK, el, nL, jz, em int32
	var nM, en, nN, jA, g5, nO, g6, g7, nP, jB, nQ, jC, jD, dG, nR, sc int32
	var jE, jF, nS, jG, nT, jH, g8, jI, nU, nV, g9, sd, se, nW, sf, jJ int32
	var ha, nX, jK, nY, nZ, n0, n1, sg, sh, n2, cV, si, sj, eo, cW, n3 int32
	var sk, jL, hb, n4, jM, n5, n6, n7, n8, n9, ep, oa, ob, oc, od, sl int32
	var sm, oe, cX, sn, so, sp, sq, of, cY, sr, ss, og, oh, jN, oi, hc int32
	var st, su, oj, ok, ol, hd, sv, sw, om, on, dH, aD, eq, jO, oo, he int32
	var sx, sy, op, oq, or, os, hf, sz, sA, ot, sB, ou, sC, dI int32
	var cZ, ck, cl, cm, cn, co, cp, cq, cr, at, x, y, z, au, A, B int64
	var C, cs, jP, ov, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO int64
	var sP, sQ, sR, sS, sT, sU, sV, sW, sX, ct, sY, sZ, s0, s1, s2, s3 int64
	var s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ow, ox int64
	var oy, dJ, er, es, et, oz, oA, oB, oC, oD, oE, oF, oG, dK, dL, dM int64
	var dN, oH, cu, jQ, oI, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts int64
	var tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, cv, tD, tE, tF, tG, oJ int64
	var oK, oL, dO, eu, ev, ew, oM, oN, oO, oP, oQ, oR, oS, oT, dP, dQ int64
	var dR, dS, hg, hh, hi, hj, hk, hl, hm, hn, bd, be, bf, bg, bh, bi int64
	var bj, bk, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, oU, oV, oW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = o2, o3, o4, qd, qh, qk, qy, qz, qA, rA, rE, rH, rN
	i = 0
	cZ = 0
	oX = m.G0
	dT = oX - 224
	m.G0 = dT
	*(*int32)(unsafe.Add(a, uint32(dT))) = i
	*(*int32)(unsafe.Add(a, uint32(dT)+132)) = i
	bl = l0
	bm = l1
	aE = l2
	bn = l3
	bo = l4
	bp = l5
	bq = l6
	br = dT
	bs = dT + 208
	bt = dT + 4
	bu = l6 + 12
	ck = cZ
	bv = i
	bw = i
	bx = i
	by = i
	bz = i
	bA = i
	bB = i
	bC = i
	bD = i
	bE = i
	bF = i
	bG = i
	bH = i
	cl = cZ
	cm = cZ
	cn = cZ
	bI = i
	co = cZ
	bJ = i
	bK = i
	bL = i
	bM = i
	bN = i
	bO = i
	bP = i
	bQ = i
	bR = i
	bS = i
	bT = i
	bU = i
	bV = i
	bW = i
	cp = cZ
	cq = cZ
	cr = cZ
	bX = i
	bY = i
	bZ = i
	b0 = i
a:
	oY = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = bl
	fd = bm
	f = aE
	c = bn
	n = bo
	h = bp
	e = bq
	b = br
	o = bs
	D = bt
	k = bu
	fe = oY
	at = ck
	V = bv
	H = bw
	W = bx
	X = by
	Y = bz
	Z = bA
	aa = bB
	I = bC
	ab = bD
	p = bE
	q = bF
	r = bG
	ac = bH
	x = cl
	y = cm
	z = cn
	L = bI
	au = co
	ad = bJ
	J = bK
	ae = bL
	af = bM
	ag = bN
	ah = bO
	ai = bP
	K = bQ
	aj = bR
	s = bS
	t = bT
	u = bU
	ak = bV
	al = bW
	A = cp
	B = cq
	C = cr
	N = bX
	E = bY
	F = bZ
	G = b0
O:
	if fe == -2 {
		goto aV
	}
	ff = fd
	ho = fe
	cs = at
	b1 = V
	am = W
	an = X
	ao = Y
	av = Z
	cw = aa
	S = ab
	aw = ac
aW:
	fg = ff & 255
	switch fg + -91 {
	case 0:
		goto aX
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto aY
	case 11:
		goto aZ
	case 19:
		goto a0
	case 25:
		goto a1
	case 32:
		goto a2
	default:
	}
	if fg == 34 {
		goto a3
	}
aY:
	oZ = *(*int32)(unsafe.Add(a, uint32(c)))
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2890(m, b+192, oZ, o0, o1, ff, 1)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	jP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if hq != -3 {
		goto a4
	}
	hr = base.I32_wrap_i64(int64(uint64(jP) >> 32))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hs = base.I32_wrap_i64(jP)
	if 10 <= uint32((ff+-48)&255) {
		goto a5
	}
a6:
	eN = hp
	fF = fh
	fG = jR
	eO = hs
	eP = hr
C:
	dJ = base.I64_extend_i32_u(fG)<<32 | base.I64_extend_i32_u(eN)
	b5 = fF
	c9 = eO
	cH = eP
	d3 = eO
	d4 = eP
	d5 = eN
	er = x
	es = y
	et = z
p:
	if h&255 == 0 {
		goto P
	}
	if uint32(b5+-3) < 4 {
		goto a7
	}
	if 1 < uint32(b5+-8) {
		goto P
	}
a7:
	if ho == -2 {
		goto a8
	}
	kW = int32(uint32(cH) >> 8)
	kX = 1
	kY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if kY != 0 {
		da = kY
		ld = kX
		oD = dJ
		le = c9
		lf = cH
		lg = am
		lh = an
		li = ao
		lj = av
		lk = kW
		ll = S
		lm = d3
		ln = d4
		lo = d5
		oE = er
		oF = es
		oG = et
		lp = b5
		goto Q
	}
	kZ = kX
	oz = dJ
	k0 = c9
	k1 = cH
	k2 = am
	k3 = an
	k4 = ao
	k5 = av
	k6 = kW
	k7 = S
	k8 = d3
	k9 = d4
	la = d5
	oA = er
	oB = es
	oC = et
	lb = b5
a9:
	ql = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	qm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 34359738368
	lr = ql
	ls = kZ
	dK = oz
	lt = qn
	lu = qm
	io = k0
	b6 = k1
	db = k2
	dc = k3
	dd = k4
	de = k5
	b7 = k6
	df = k7
	dg = k8
	dh = k9
	di = la
	dL = oA
	dM = oB
	dN = oC
	fJ = lb
ba:
	az = m.Env.Malloc(m, int32(20))
	a = m.M
	if az == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = lr
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = lu
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = lt
	*(*int64)(unsafe.Add(a, uint32(az))) = 4294967297
	lv = 0
	lw = -2147483641
	if ls == lv {
		v = d
		cf = lw
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = az
		bd = dK
		ch = lv
		aI = b6
		aJ = H
		aK = db
		aL = dc
		aM = dd
		aN = de
		aO = b7
		aP = I
		aQ = df
		aR = dg
		aS = dh
		aT = di
		aU = aw
		be = dL
		bf = dM
		bg = dN
		aV = fJ
		bh = au
		aW = ad
		aX = J
		aY = ae
		aZ = af
		a0 = ag
		a1 = ah
		a2 = ai
		a3 = K
		a4 = aj
		a5 = s
		a6 = t
		a7 = u
		a8 = ak
		a9 = al
		bi = A
		bj = B
		bk = C
		ba = N
		bb = E
		ci = F
		bc = G
		goto b
	}
	lx = 1
	switch fJ + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		v = d
		cf = lw
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = az
		bd = dK
		ch = lx
		aI = b6
		aJ = H
		aK = db
		aL = dc
		aM = dd
		aN = de
		aO = b7
		aP = I
		aQ = df
		aR = dg
		aS = dh
		aT = di
		aU = aw
		be = dL
		bf = dM
		bg = dN
		aV = fJ
		bh = au
		aW = ad
		aX = J
		aY = ae
		aZ = af
		a0 = ag
		a1 = ah
		a2 = ai
		a3 = K
		a4 = aj
		a5 = s
		a6 = t
		a7 = u
		a8 = ak
		a9 = al
		bi = A
		bj = B
		bk = C
		ba = N
		bb = E
		ci = F
		bc = G
	}
b:
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g1 = cf
	g2 = cg
	ji = ch
	fb = ci
be:
	rM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+132))
	rN = base.B2i32(8 < uint32(fc))
	if 8 < uint32(fc) {
		goto bf
	}
	jj = fc
bg:
	if jj != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = g2
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	dH = w
	aD = g
	eq = ji
j:
	jO = *(*int32)(unsafe.Add(a, uint32(aD)+132))
	if 8 < uint32(jO) {
		goto bi
	}
	if jO == 0 {
		goto R
	}
	oo = jO
	he = aD + 8
bj:
	sx = *(*int32)(unsafe.Add(a, uint32(he+-4)))
	if sx < 1 {
		goto bk
	}
	sy = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.Free(m, sy)
	a = m.M
bk:
	op = oo + -1
	if op != 0 {
		oo = op
		he = he + 16
		goto bj
	}
R:
	sB = *(*int32)(unsafe.Add(a, uint32(dH)))
	ou = 0
	if eq&base.B2i32(ou < sB) == ou {
		dI = aD
		goto f
	}
	sC = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	m.Env.Free(m, sC)
	a = m.M
	dI = aD
f:
	m.G0 = dI + 224
	return
bl:
	d = v
	fd = g7
	f = w
	c = j
	n = aB
	h = as
	e = l
	b = g
	o = aH
	D = aC
	k = U
	fe = -2
	at = bd
	V = aI
	H = aJ
	W = aK
	X = aL
	Y = aM
	Z = aN
	aa = aO
	I = aP
	ab = aQ
	p = aR
	q = aS
	r = aT
	ac = aU
	x = be
	y = bf
	z = bg
	L = aV
	au = bh
	ad = aW
	J = aX
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	K = a3
	aj = a4
	s = a5
	t = a6
	u = a7
	ak = a8
	al = a9
	A = bi
	B = bj
	C = bk
	N = ba
	E = bb
	F = 1
	G = g7
	goto O
q:
	on = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = on
	dH = f
	aD = b
	eq = on
	goto j
S:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dO
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cc
	goto q
r:
	m.Env.Free(m, g0)
	a = m.M
	dI = g
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = eo
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	og = 255
	oh = 8
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bc&og<<(uint(oh)%32) | fb&og
	jN = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if uint32(oh) < uint32(jN) {
		goto bm
	}
	if jN == 0 {
		dI = g
		goto f
	}
	oi = jN
	hc = g + 8
bn:
	st = *(*int32)(unsafe.Add(a, uint32(hc+-4)))
	if st < 1 {
		goto bo
	}
	su = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.Free(m, su)
	a = m.M
bo:
	oj = oi + -1
	if oj != 0 {
		oi = oj
		hc = hc + 16
		goto bn
	}
	dI = g
	goto f
bp:
	sp = m.G1
	sq = m.G0
	of = 32
	cY = sq - of
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = ds
	sr = m.G2
	oW = base.I64_extend_i32_u(sr+of) << 32
	*(*int64)(unsafe.Add(a, uint32(cY)+24)) = oW | base.I64_extend_i32_u(cY+12)
	*(*int64)(unsafe.Add(a, uint32(cY)+16)) = oW | base.I64_extend_i32_u(cY+8)
	ss = m.G1
	Fn217(m, ss+33020, cY+16, sp+523588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn194(m, 8, gd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn2746(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.Env.Free(m, gs<<8|gt&255)
	a = m.M
	v = gf
	cf = gg
	w = gh
	j = gi
	aB = gj
	as = gk
	l = gl
	g = gm
	aH = gn
	aC = gp
	U = gq
	cg = gr
	bd = hg
	ch = 1
	aI = gu
	aJ = gv
	aK = gw
	aL = gx
	aM = gy
	aN = gz
	aO = gA
	aP = gB
	aQ = gC
	aR = gD
	aS = gE
	aT = gF
	aU = gG
	be = hh
	bf = hi
	bg = hj
	aV = gH
	bh = hk
	aW = gI
	aX = gJ
	aY = gK
	aZ = gL
	a0 = gM
	a1 = gN
	a2 = gO
	a3 = gP
	a4 = gQ
	a5 = gR
	a6 = gS
	a7 = gT
	a8 = gU
	a9 = gV
	bi = hl
	bj = hm
	bk = hn
	ba = gW
	bb = gX
	ci = gY
	bc = gZ
	goto b
T:
	aA = m.Env.Malloc(m, int32(20))
	a = m.M
	if aA == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = no
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = nn
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = nl
	*(*int64)(unsafe.Add(a, uint32(aA))) = 4294967297
	jg = 1
	np = -2147483642
	if nm == 0 {
		v = d
		cf = np
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = aA
		bd = at
		ch = jg
		aI = V
		aJ = H
		aK = W
		aL = X
		aM = Y
		aN = Z
		aO = aa
		aP = I
		aQ = ab
		aR = p
		aS = q
		aT = r
		aU = ac
		be = x
		bf = y
		bg = z
		aV = L
		bh = dP
		aW = cd
		aX = J
		aY = dt
		aZ = du
		a0 = dv
		a1 = dw
		a2 = ce
		a3 = K
		a4 = dx
		a5 = dy
		a6 = dz
		a7 = dA
		a8 = dB
		a9 = ay
		bi = dQ
		bj = dR
		bk = dS
		ba = ge
		bb = E
		ci = F
		bc = G
		goto b
	}
	switch ge + -1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		v = d
		cf = np
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = aA
		bd = at
		ch = jg
		aI = V
		aJ = H
		aK = W
		aL = X
		aM = Y
		aN = Z
		aO = aa
		aP = I
		aQ = ab
		aR = p
		aS = q
		aT = r
		aU = ac
		be = x
		bf = y
		bg = z
		aV = L
		bh = dP
		aW = cd
		aX = J
		aY = dt
		aZ = du
		a0 = dv
		a1 = dw
		a2 = ce
		a3 = K
		a4 = dx
		a5 = dy
		a6 = dz
		a7 = dA
		a8 = dB
		a9 = ay
		bi = dQ
		bj = dR
		bk = dS
		ba = ge
		bb = E
		ci = F
		bc = G
		goto b
	}
U:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(gc) < uint32(ds) {
		goto bp
	}
	jd = gc - ds
	gd = jd << 4
	if gc == ds {
		je = 8
		goto bu
	}
	nk = m.Env.Malloc(m, gd)
	a = m.M
	if nk == 0 {
		goto bq
	}
	je = nk
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ds
	if gd == 0 {
		goto bv
	}
	rL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, je, rL+ds<<4, gd)
bv:
	nl = jd
	jf = m6
	nm = m7
	nn = je
	no = jd
	dP = oQ
	cd = m8
	dt = m9
	du = na
	dv = nb
	dw = nc
	ce = nd
	dx = ne
	dy = nf
	dz = ng
	dA = nh
	dB = ni
	dQ = oR
	dR = oS
	dS = oT
	ge = nj
	goto T
V:
	rI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = 34359738368
	nl = rK
	jf = mS
	nm = mT
	nn = rJ
	no = rI
	dP = oM
	cd = mU
	dt = mV
	du = mW
	dv = mX
	dw = mY
	ce = mZ
	dx = m0
	dy = m1
	dz = m2
	dA = m3
	dB = m4
	dQ = oN
	dR = oO
	dS = oP
	ge = m5
	goto T
k:
	if h&255 == 0 {
		goto S
	}
	if uint32(cc+-3) < 4 {
		goto bw
	}
	if 1 < uint32(cc+-8) {
		goto S
	}
bw:
	mP = int32(uint32(cT) >> 8)
	mQ = 1
	mR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mR != 0 {
		m6 = dr
		ds = mR
		m7 = mQ
		oQ = dO
		m8 = cT
		m9 = ap
		na = ax
		nb = aq
		nc = ar
		nd = mP
		ne = T
		nf = ef
		ng = eg
		nh = eh
		ni = b9
		oR = eu
		oS = ev
		oT = ew
		nj = cc
		goto U
	}
	mS = dr
	mT = mQ
	oM = dO
	mU = cT
	mV = ap
	mW = ax
	mX = aq
	mY = ar
	mZ = mP
	m0 = T
	m1 = ef
	m2 = eg
	m3 = eh
	m4 = b9
	oN = eu
	oO = ev
	oP = ew
	m5 = cc
	goto V
t:
	dr = e8
	cc = ga
	dO = base.I64_extend_i32_u(gb)<<32 | base.I64_extend_i32_u(e9)
	cT = fa
	ef = e8
	eg = fa
	eh = e9
	eu = A
	ev = B
	ew = C
	goto k
W:
	e8 = it
	e9 = iq
	ga = fM
	gb = lC
	fa = is
	goto t
E:
	if uint32(dj) < uint32(dk) {
		goto bx
	}
	ja = dj
by:
	if uint32(dk) <= uint32(dj) {
		goto X
	}
	mM = 10
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(fP+dj))))
	if rF != 114 {
		e6 = dj
		e7 = mM
		goto u
	}
	jb = fN + 2
	if uint32(dk) <= uint32(jb) {
		goto X
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(fP+jb))))
	if rG != 117 {
		e6 = jb
		e7 = mM
		goto u
	}
	if uint32(dk) <= uint32(eQ) {
		e6 = ja
		e7 = 6
		goto u
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(fP+eQ))))
	rH = base.B2i32(jc == 101)
	if jc == 101 {
		goto bz
	}
	mN = 10
bA:
	if jc == 101 {
		goto bB
	}
	mO = eQ
bC:
	e6 = mO
	e7 = mN
u:
	oL = C&4294967295 | base.I64_extend_i32_u(e6)<<32
	dr = fO
	cc = e7
	dO = oL
	cT = b8
	ef = s
	eg = t
	eh = u
	eu = A
	ev = B
	ew = oL
	goto k
F:
	if uint32(dl) < uint32(cL) {
		goto bD
	}
	i5 = dl
bE:
	if uint32(cL) <= uint32(dl) {
		goto G
	}
	i6 = 10
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(eS+dl))))
	if rB != 97 {
		ed = dl
		ee = i6
		goto l
	}
	i7 = eR + 2
	if uint32(cL) <= uint32(i7) {
		goto G
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(eS+i7))))
	if rC != 108 {
		ed = i7
		ee = i6
		goto l
	}
	i8 = eR + 3
	if uint32(cL) <= uint32(i8) {
		goto G
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(eS+i8))))
	if rD != 115 {
		ed = i8
		ee = i6
		goto l
	}
	if uint32(cL) <= uint32(eT) {
		ed = i5
		ee = 6
		goto l
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(eS+eT))))
	rE = base.B2i32(i9 == 101)
	if i9 == 101 {
		goto bF
	}
	mK = 10
bG:
	if i9 == 101 {
		goto bH
	}
	mL = eT
bI:
	ed = mL
	ee = mK
l:
	oK = B&4294967295 | base.I64_extend_i32_u(ed)<<32
	dr = fQ
	cc = ee
	dO = oK
	cT = b8
	ef = s
	eg = t
	eh = u
	eu = A
	ev = oK
	ew = C
	goto k
H:
	if uint32(dm) < uint32(dn) {
		goto bJ
	}
	i2 = dm
bK:
	if uint32(dn) <= uint32(dm) {
		goto Y
	}
	mH = 10
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(fT+dm))))
	if ry != 117 {
		e4 = dm
		e5 = mH
		goto v
	}
	i3 = fR + 2
	if uint32(dn) <= uint32(i3) {
		goto Y
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(fT+i3))))
	if rz != 108 {
		e4 = i3
		e5 = mH
		goto v
	}
	if uint32(dn) <= uint32(eU) {
		e4 = i2
		e5 = 6
		goto v
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(fT+eU))))
	rA = base.B2i32(i4 == 108)
	if i4 == 108 {
		goto bL
	}
	mI = 10
bM:
	if i4 == 108 {
		goto bN
	}
	mJ = eU
bO:
	e4 = mJ
	e5 = mI
v:
	oJ = A&4294967295 | base.I64_extend_i32_u(e4)<<32
	dr = fS
	cc = e5
	dO = oJ
	cT = b8
	ef = s
	eg = t
	eh = u
	eu = oJ
	ev = B
	ew = C
	goto k
w:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dH = f
	aD = b
	eq = 1
	goto j
aV:
	fK = fd
	cu = au
	b8 = ad
	ap = ae
	ax = af
	aq = ag
	ar = ah
	cK = ai
	T = aj
	b9 = ak
	ay = al
bP:
	fL = fK & 255
	switch fL + -91 {
	case 0:
		goto bQ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto bR
	case 11:
		goto bS
	case 19:
		goto bT
	case 25:
		goto bU
	case 32:
		goto bV
	default:
	}
	if fL == 34 {
		goto bW
	}
bR:
	qv = *(*int32)(unsafe.Add(a, uint32(c)))
	qw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2890(m, b+192, qv, qw, qx, fK, 1)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ir != -3 {
		goto bX
	}
	is = base.I32_wrap_i64(int64(uint64(jQ) >> 32))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+212))
	it = base.I32_wrap_i64(jQ)
	if 10 <= uint32((fK+-48)&255) {
		goto bY
	}
	goto W
P:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b5
	goto q
bb:
	Fn2746(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn194(m, 8, fI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	qr = m.G1
	qs = m.G0
	lB = 32
	cJ = qs - lB
	m.G0 = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = fH
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = da
	qt = m.G2
	oH = base.I64_extend_i32_u(qt+lB) << 32
	*(*int64)(unsafe.Add(a, uint32(cJ)+24)) = oH | base.I64_extend_i32_u(cJ+12)
	*(*int64)(unsafe.Add(a, uint32(cJ)+16)) = oH | base.I64_extend_i32_u(cJ+8)
	qu = m.G1
	Fn217(m, qu+33020, cJ+16, qr+523588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(fH) < uint32(da) {
		goto b0
	}
	im = fH - da
	fI = im << 5
	if fH == da {
		in = 8
		goto b1
	}
	lq = m.Env.Malloc(m, fI)
	a = m.M
	if lq == 0 {
		goto bZ
	}
	in = lq
b1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = da
	if fI == 0 {
		goto b2
	}
	qq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, in, qq+da<<5, fI)
b2:
	lr = im
	ls = ld
	dK = oD
	lt = im
	lu = in
	io = le
	b6 = lf
	db = lg
	dc = lh
	dd = li
	de = lj
	b7 = lk
	df = ll
	dg = lm
	dh = ln
	di = lo
	dL = oE
	dM = oF
	dN = oG
	fJ = lp
	goto ba
a8:
	lc = m.G1
	qo = m.G0
	cI = qo - 32
	m.G0 = cI
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = lc + 202140
	qp = 1
	*(*uint16)(unsafe.Add(a, uint32(cI)+28)) = uint16(qp)
	*(*int32)(unsafe.Add(a, uint32(cI)+24)) = lc + 523620
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = cI + 12
	Fn2771(m, cI+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if uint32(c0) < uint32(c1) {
		goto b3
	}
	ij = c0
b4:
	if uint32(c1) <= uint32(c0) {
		goto Z
	}
	kT = 10
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(fk+c0))))
	if qi != 114 {
		eL = c0
		eM = kT
		goto x
	}
	ik = fi + 2
	if uint32(c1) <= uint32(ik) {
		goto Z
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(fk+ik))))
	if qj != 117 {
		eL = ik
		eM = kT
		goto x
	}
	if uint32(c1) <= uint32(ex) {
		eL = ij
		eM = 6
		goto x
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(fk+ex))))
	qk = base.B2i32(il == 101)
	if il == 101 {
		goto b5
	}
	kU = 10
b6:
	if il == 101 {
		goto b7
	}
	kV = ex
b8:
	eL = kV
	eM = kU
x:
	oy = z&4294967295 | base.I64_extend_i32_u(eL)<<32
	dJ = oy
	b5 = eM
	c9 = fj
	cH = b1
	d3 = p
	d4 = q
	d5 = r
	er = x
	es = y
	et = oy
	goto p
J:
	if uint32(c2) < uint32(cx) {
		goto b9
	}
	id = c2
ca:
	if uint32(cx) <= uint32(c2) {
		goto K
	}
	ie = 10
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(ez+c2))))
	if qe != 97 {
		d1 = c2
		d2 = ie
		goto m
	}
	ig = ey + 2
	if uint32(cx) <= uint32(ig) {
		goto K
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(ez+ig))))
	if qf != 108 {
		d1 = ig
		d2 = ie
		goto m
	}
	ih = ey + 3
	if uint32(cx) <= uint32(ih) {
		goto K
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ez+ih))))
	if qg != 115 {
		d1 = ih
		d2 = ie
		goto m
	}
	if uint32(cx) <= uint32(eA) {
		d1 = id
		d2 = 6
		goto m
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ez+eA))))
	qh = base.B2i32(ii == 101)
	if ii == 101 {
		goto cb
	}
	kR = 10
cc:
	if ii == 101 {
		goto cd
	}
	kS = eA
ce:
	d1 = kS
	d2 = kR
m:
	ox = y&4294967295 | base.I64_extend_i32_u(d1)<<32
	dJ = ox
	b5 = d2
	c9 = fl
	cH = b1
	d3 = p
	d4 = q
	d5 = r
	er = x
	es = ox
	et = z
	goto p
L:
	if uint32(c3) < uint32(c4) {
		goto cf
	}
	ia = c3
cg:
	if uint32(c4) <= uint32(c3) {
		goto aa
	}
	kO = 10
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(fo+c3))))
	if qb != 117 {
		eJ = c3
		eK = kO
		goto y
	}
	ib = fm + 2
	if uint32(c4) <= uint32(ib) {
		goto aa
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(fo+ib))))
	if qc != 108 {
		eJ = ib
		eK = kO
		goto y
	}
	if uint32(c4) <= uint32(eB) {
		eJ = ia
		eK = 6
		goto y
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(fo+eB))))
	qd = base.B2i32(ic == 108)
	if ic == 108 {
		goto ch
	}
	kP = 10
ci:
	if ic == 108 {
		goto cj
	}
	kQ = eB
ck:
	eJ = kQ
	eK = kP
y:
	ow = x&4294967295 | base.I64_extend_i32_u(eJ)<<32
	dJ = ow
	b5 = eK
	c9 = fn
	cH = b1
	d3 = p
	d4 = q
	d5 = r
	er = ow
	es = y
	et = z
	goto p
ab:
	kN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kN
	Fn2977(m, b+152)
	a = m.M
	dH = f
	aD = b
	eq = kN
	goto j
ac:
	qa = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = qa
	tg = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = th
	goto ab
cl:
	kM = m.G1
	p8 = m.G0
	cG = p8 - 32
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = kM + 202140
	p9 = 1
	*(*uint16)(unsafe.Add(a, uint32(cG)+28)) = uint16(p9)
	*(*int32)(unsafe.Add(a, uint32(cG)+24)) = kM + 523604
	*(*int32)(unsafe.Add(a, uint32(cG)+20)) = cG + 12
	Fn2771(m, cG+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn194(m, 1, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if ho == -2 {
		goto cl
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(o))) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ta
	pZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pZ
	tb = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tb
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h6 != p0 {
		goto ad
	}
	p1 = m.G0
	c8 = p1 - 16
	m.G0 = c8
	h7 = 4
	kK = *(*int32)(unsafe.Add(a, uint32(k)))
	p2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kL = kK << 1
	if uint32(h7) < uint32(kL) {
		goto cn
	}
	h8 = h7
co:
	Fn2967(m, c8+h7, kK, p2, h8, 8, 32)
	a = m.M
	p3 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if p3 != 1 {
		goto cp
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	Fn257(m, p4, p5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	if uint32(hV+-3) < 4 {
		goto z
	}
	if 1 < uint32(hV+-8) {
		goto ac
	}
	goto z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3<<8 | b2&255
	P = b + 172
	pM = m.G0
	b4 = pM - 32
	m.G0 = b4
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dZ) <= uint32(hQ) {
		kC = hQ
		goto ae
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = hQ
cr:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ky+d0))))
	switch kz + -9 {
	case 0, 1, 4, 23:
		goto cs
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto ct
	case 35:
		goto cu
	default:
	}
	if kz == 125 {
		goto cv
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(P))) = 9
d:
	m.G0 = b4 + 32
	hV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if hV == -1 {
		goto cw
	}
	if h&255 != 0 {
		goto cq
	}
	goto ac
af:
	ct = cs
	cz = kr
	b2 = ks
	cA = kt
	cB = ku
	cC = kv
	cD = kw
	b3 = kx
	cE = S
	goto g
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eC
	sS = *(*int64)(unsafe.Add(a, uint32(f)))
	pD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = pD
	*(*int32)(unsafe.Add(a, uint32(f))) = -2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sT
	fA = b + 192
	fB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(fB) < 9 {
		goto cy
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if kk != fB {
		hO = kk
		goto cz
	}
	Fn2985(m, b)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = pE
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hO + 1
	pF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kl = pF + hO<<4
	sU = *(*int64)(unsafe.Add(a, uint32(fA)))
	*(*int64)(unsafe.Add(a, uint32(kl))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(fA)+8))
	*(*int64)(unsafe.Add(a, uint32(kl)+8)) = sV
cA:
	kq = 1
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(pJ) < 9 {
		bl = d
		bm = dU
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = dU
		bx = kq
		by = an
		bz = ao
		bA = av
		bB = cw
		bC = I
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(pK) < 200 {
		bl = d
		bm = dU
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = dU
		bx = kq
		by = an
		bz = ao
		bA = av
		bB = cw
		bC = I
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	pL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = pL
	goto c
ag:
	pA = m.G1
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(pA)+uint32(_consts[25]))))
	if pB == 3 {
		goto cB
	}
	Fn2980(m)
	a = m.M
cB:
	pC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[26])))
	kj = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = kj + 1
	if kj <= -1 {
		goto w
	}
	kr = -2147483642
	ks = fz
	kt = ki
	ku = an
	kv = ao
	kw = av
	kx = int32(uint32(fz) >> 8)
	goto af
ah:
	if dU != 93 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eC + 1
	ki = 0
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = kg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fv
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fu
	goto q
n:
	px = m.G1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(px)+uint32(_consts[27]))))
	if py == 3 {
		goto cC
	}
	Fn2978(m)
	a = m.M
cC:
	pz = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[28])))
	kh = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = kh + 1
	if kh <= -1 {
		goto w
	}
	kr = -2147483641
	ks = fy
	kt = am
	ku = eG
	kv = eH
	kw = eI
	kx = int32(uint32(fy) >> 8)
	goto af
aj:
	if h&255 == 0 {
		goto ai
	}
	if uint32(fu+-3) < 4 {
		eG = fv
		eH = fw
		eI = fx
		goto n
	}
	if 1 < uint32(fu+-8) {
		goto ai
	}
	eG = fv
	eH = fw
	eI = fx
	goto n
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ft
	kg = ft
	fu = hN
	fv = an
	fw = ao
	fx = av
	goto aj
ak:
	if jW != 125 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c5 + 1
	eG = an
	eH = ao
	eI = 2
	goto n
cE:
	Fn194(m, 1, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	switch fg + -73 {
	case 0, 5:
		eN = hp
		fF = fh
		fG = jR
		eO = hs
		eP = hr
		goto C
	case 1, 2, 3, 4:
		goto cF
	default:
	}
	if fg == 45 {
		goto a6
	}
cF:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kf = 11
	switch fh + -1 {
	case 0, 1:
		goto cG
	default:
		eN = r
		fF = kf
		fG = ke
		eO = p
		eP = q
		goto C
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hp
	switch hq + 2 {
	case 0:
		hM = -2147483644
		eF = S
		goto al
	case 1:
		goto cH
	default:
	}
	hM = hq
	eF = fh
al:
	ct = jP
	cz = hM
	b2 = eF
	cA = am
	cB = an
	cC = ao
	cD = av
	b3 = int32(uint32(eF) >> 8)
	cE = eF
	goto g
cI:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(hH) <= uint32(hG) {
		j7 = hG
		goto cJ
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)))
	hI = hG
cK:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(pm+hI))))
	j6 = eD + -9
	if 23 < uint32(j6) {
		goto am
	}
	if int32(1)<<(uint(j6)%32)&8388627 == 0 {
		goto am
	}
	hJ = hI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hJ
	if hH != hJ {
		hI = hJ
		goto cK
	}
	j7 = hH
cJ:
	if h&255 != 0 {
		eG = dW
		eH = dX
		eI = dY
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j7
	*(*int64)(unsafe.Add(a, uint32(d))) = 25769803777
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I & 255
	goto c
an:
	if j5&1 == 0 {
		goto cL
	}
	hF = hD
	fr = -1
ao:
	ct = base.I64_extend_i32_u(cy)<<32 | base.I64_extend_i32_u(hF)
	cz = -2147483643
	b2 = fr
	cA = am
	cB = an
	cC = ao
	cD = av
	b3 = int32(uint32(fr) >> 8)
	cE = S
	goto g
cM:
	cy = base.I32_wrap_i64(ov)
	j5 = hu
	hD = ht
	goto an
cN:
	j4 = fo + c3
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(j4))))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(j4+2))))
	if pk|pl<<16 != 7105653 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fn
	ct = cs
	cz = -2147483648
	b2 = b1
	cA = am
	cB = an
	cC = ao
	cD = av
	b3 = cw
	cE = S
	goto g
cO:
	pj = *(*int32)(unsafe.Add(a, uint32(ez+c2)))
	if pj != 1702063201 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fl
	ct = cs
	cz = -2147483647
	b2 = 0
	cA = am
	cB = an
	cC = ao
	cD = av
	b3 = cw
	cE = S
	goto g
cP:
	j3 = fk + c0
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(j3))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(j3+2))))
	if ph|pi<<16 != 6649202 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fj
	ct = cs
	cz = -2147483647
	b2 = 1
	cA = am
	cB = an
	cC = ao
	cD = av
	b3 = cw
	cE = S
	goto g
a2:
	jV = 4
	pc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hz = pc + 1
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(hA) <= uint32(hz) {
		ft = hz
		hN = jV
		goto M
	}
	pd = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = hz
cQ:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(pd+c5))))
	hB = jW + -9
	if 25 < uint32(hB) {
		goto ak
	}
	if int32(1)<<(uint(hB)%32)&8388627 != 0 {
		goto cR
	}
	if hB != 25 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c5
	aF = b + 192
	pe = m.G0
	O = pe - 48
	m.G0 = O
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn2927(m, O+24, jX, fp, c5, n, 0)
	a = m.M
	sD = *(*int64)(unsafe.Add(a, uint32(O)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(O)+36))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = sE
	fq = *(*int32)(unsafe.Add(a, uint32(O)+44))
	pf = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if pf != 1 {
		goto cS
	}
	sF = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(aF))) = sG
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = fq
ap:
	m.G0 = O + 48
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if j1 != -1 {
		kg = j0
		fu = j1
		fv = dW
		fw = dX
		fx = dY
		goto aj
	}
	if dY != 2 {
		goto cI
	}
	eG = dW
	eH = dX
	eI = 2
	goto n
aX:
	pa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hw = pa + 1
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(hx) <= uint32(hw) {
		hy = hw
		goto cT
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = hw
cU:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(pb+eC))))
	jS = dU + -9
	if 23 < uint32(jS) {
		goto ah
	}
	if int32(1)<<(uint(jS)%32)&8388627 == 0 {
		goto ah
	}
	jT = eC + 1
	if hx != jT {
		eC = jT
		goto cU
	}
	hy = hx
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hy
	if h&255 != 0 {
		ki = am
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = hy
	*(*int64)(unsafe.Add(a, uint32(d))) = 12884901889
	jU = 255
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H&jU<<8 | am&jU
	goto c
a3:
	o5 = *(*int32)(unsafe.Add(a, uint32(c)))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, b+192, o5, o6, o7, n, base.B2i32(h&255 == 2))
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if o8 != 0 {
		goto cV
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o9
	cy = ht
	j5 = hv
	hD = hu
	goto an
a0:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fn = fm + 4
	c3 = fm + 1
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	eB = fm + 3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o4 = base.B2i32(uint32(c4) <= uint32(eB))
	if uint32(c4) <= uint32(eB) {
		goto L
	}
	if uint32(c3) <= uint32(fn) {
		goto cN
	}
	goto L
aZ:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fl = ey + 5
	c2 = ey + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	eA = ey + 4
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o3 = base.B2i32(uint32(cx) <= uint32(eA))
	if uint32(cx) <= uint32(eA) {
		goto J
	}
	if uint32(c2) <= uint32(fl) {
		goto cO
	}
	goto J
a1:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = fi + 4
	c0 = fi + 1
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	ex = fi + 3
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o2 = base.B2i32(uint32(c1) <= uint32(ex))
	if uint32(c1) <= uint32(ex) {
		goto I
	}
	if uint32(c0) <= uint32(fj) {
		goto cP
	}
	goto I
cV:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if hv == -1 {
		goto cM
	}
	dJ = ov
	b5 = hv
	c9 = hu
	cH = ht
	d3 = p
	d4 = q
	d5 = r
	er = x
	es = y
	et = z
	goto p
cW:
	ft = hA
	hN = jV
	goto M
cR:
	j2 = c5 + 1
	if hA != j2 {
		c5 = j2
		goto cQ
	}
	goto cW
cS:
	sH = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = sI
	if uint32(fp) <= uint32(fq) {
		hC = fq
		goto aq
	}
	dV = fq
cX:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(jX+dV))))
	switch pg + -9 {
	case 0, 1, 4, 23:
		goto cY
	default:
	case 49:
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(aF))) = 7
	jZ = dV
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jZ
	goto ap
cZ:
	sJ = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = sK
	*(*int32)(unsafe.Add(a, uint32(aF))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV + 1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = hC
	*(*int32)(unsafe.Add(a, uint32(aF))) = 4
	jZ = hC
	goto c0
c1:
	hC = fp
	goto aq
cY:
	jY = dV + 1
	if fp != jY {
		dV = jY
		goto cX
	}
	goto c1
cL:
	if cy == 0 {
		hF = 1
		fr = 0
		goto ao
	}
	hE = m.Env.Malloc(m, cy)
	a = m.M
	if hE == 0 {
		goto cE
	}
	if cy == 0 {
		goto c2
	}
	base.MemoryCopy(m, hE, hD, cy)
c2:
	hF = hE
	fr = cy
	goto ao
am:
	pn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dY
	eE = b + 192
	Fn2981(m, b+172, eE)
	a = m.M
	sL = *(*int64)(unsafe.Add(a, uint32(f)))
	sM = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(f))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	po = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = po
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sN
	fs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(fs) < 9 {
		goto c3
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j8 != fs {
		hK = j8
		goto c4
	}
	Fn2985(m, b)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hK = pp
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hK + 1
	pq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j9 = pq + hK<<4
	sO = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(j9))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	*(*int64)(unsafe.Add(a, uint32(j9)+8)) = sP
c5:
	pu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(pu) < 9 {
		bl = d
		bm = eD
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = H
		bx = am
		by = dW
		bz = dX
		bA = dY
		bB = cw
		bC = eD
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(pv) < 200 {
		bl = d
		bm = eD
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = H
		bx = am
		by = dW
		bz = dX
		bA = dY
		bB = cw
		bC = eD
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	pw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = pw
	goto c
c3:
	ka = b + 4
	if fs == 8 {
		goto c6
	}
	hL = b + 132
	kb = fs
	kc = ka
c7:
	kd = kc + kb<<4
	sQ = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	*(*int64)(unsafe.Add(a, uint32(kd)+8)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(kd))) = sR
	pt = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = pt + 1
	goto c5
c6:
	Fn2985(m, b)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hL = ka
	kb = pr
	kc = ps
	goto c7
cH:
	hM = -2147483646
	eF = S
	goto al
cG:
	if hs == 0 {
		goto c8
	}
	m.Env.Free(m, hr)
	a = m.M
c8:
	eN = r
	fF = kf
	fG = ke
	eO = p
	eP = q
	goto C
cD:
	ft = c5
	hN = 17
	goto M
cy:
	km = b + 4
	if fB == 8 {
		goto c9
	}
	hP = b + 132
	kn = fB
	ko = km
da:
	kp = ko + kn<<4
	sW = *(*int64)(unsafe.Add(a, uint32(fA)+8))
	*(*int64)(unsafe.Add(a, uint32(kp)+8)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(fA)))
	*(*int64)(unsafe.Add(a, uint32(kp))) = sX
	pI = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = pI + 1
	goto cA
c9:
	Fn2985(m, b)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hP = km
	kn = pG
	ko = pH
	goto da
ar:
	if kA == 125 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(P))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = kC
	*(*int32)(unsafe.Add(a, uint32(P))) = 4
	goto d
dc:
	kC = dZ
	goto ae
cs:
	hU = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hU
	if dZ != hU {
		d0 = hU
		goto cr
	}
	goto dc
cv:
	*(*int64)(unsafe.Add(a, uint32(P))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0 + 1
	goto d
cu:
	hR = d0 + 1
	if uint32(dZ) <= uint32(hR) {
		hT = hR
		goto as
	}
	cF = hR
dd:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(ky+cF))))
	hS = kA + -9
	if 25 < uint32(hS) {
		goto ar
	}
	if int32(1)<<(uint(hS)%32)&8388627 != 0 {
		goto de
	}
	if hS != 25 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	Fn2928(m, b4+12, c, n)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if pN != -1 {
		pO = *(*int32)(unsafe.Add(a, uint32(b4)+28))
		*(*int32)(unsafe.Add(a, uint32(P)+16)) = pO
		sY = *(*int64)(unsafe.Add(a, uint32(b4)+20))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = sY
		sZ = *(*int64)(unsafe.Add(a, uint32(b4)+12))
		*(*int64)(unsafe.Add(a, uint32(P))) = sZ
		goto d
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b4)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b4)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = s1
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = hT
	*(*int32)(unsafe.Add(a, uint32(P))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hT
	goto d
df:
	hT = dZ
	goto as
de:
	kB = cF + 1
	if uint32(kB) < uint32(dZ) {
		cF = kB
		goto dd
	}
	goto df
db:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(P))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	goto d
cw:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kD == 2 {
		goto z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(hX) <= uint32(hW) {
		kG = hW
		goto dg
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	pP = *(*int32)(unsafe.Add(a, uint32(c)))
	hY = hW
dh:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(pP+hY))))
	kF = hZ + -9
	if 23 < uint32(kF) {
		goto at
	}
	if int32(1)<<(uint(kF)%32)&8388627 == 0 {
		goto at
	}
	h0 = hY + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h0
	if hX != h0 {
		hY = h0
		goto dh
	}
	kG = hX
dg:
	if h&255 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = kG
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw & 255
	goto ab
at:
	if kD&1 == 0 {
		goto di
	}
	fC = -1
	h2 = kE
au:
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(o))) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = s3
	pQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c6
	s4 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(f))) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s4
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	pR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h3 != pR {
		goto av
	}
	pS = m.G0
	c7 = pS - 16
	m.G0 = c7
	h4 = 4
	kH = *(*int32)(unsafe.Add(a, uint32(k)))
	pT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kI = kH << 1
	if uint32(h4) < uint32(kI) {
		goto dj
	}
	h5 = h4
dk:
	Fn2967(m, c7+h4, kH, pT, h5, 8, 32)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if pU != 1 {
		goto dl
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	pW = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	Fn257(m, pV, pW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	if c6 == 0 {
		fC = 0
		h2 = 1
		goto au
	}
	h1 = m.Env.Malloc(m, c6)
	a = m.M
	if h1 == 0 {
		goto cm
	}
	if c6 == 0 {
		goto dm
	}
	base.MemoryCopy(m, h1, kE, c6)
dm:
	fC = c6
	h2 = h1
	goto au
av:
	pY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fD = pY + h3<<5
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(fD)+24)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(fD)+16)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(fD))) = s8
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h3 + 1
	ff = hZ
	ho = fC
	cs = ct
	b1 = b2
	am = cA
	an = cB
	ao = cC
	av = cD
	cw = b3
	S = cE
	aw = hZ
	goto aW
dj:
	h5 = kI
	goto dk
dl:
	pX = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = h5
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = pX
	m.G0 = c7 + 16
	goto av
ad:
	p7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fE = p7 + h6<<5
	tc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(fE)+24)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(fE)+16)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(fE)+8)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(fE))) = tf
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h6 + 1
	h9 = 0
	if kJ == h9 {
		kZ = h9
		oz = ct
		k0 = cz
		k1 = b2
		k2 = cA
		k3 = cB
		k4 = cC
		k5 = cD
		k6 = b3
		k7 = cE
		k8 = p
		k9 = q
		la = r
		oA = x
		oB = y
		oC = z
		lb = L
		goto a9
	}
	da = kJ
	ld = h9
	oD = ct
	le = cz
	lf = b2
	lg = cA
	lh = cB
	li = cC
	lj = cD
	lk = b3
	ll = cE
	lm = p
	ln = q
	lo = r
	oE = x
	oF = y
	oG = z
	lp = L
	goto Q
cn:
	h8 = kL
	goto co
cp:
	p6 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = h8
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p6
	m.G0 = c8 + 16
	goto ad
cf:
	ia = c4
	goto cg
aa:
	eJ = ia
	eK = 6
	goto y
ch:
	kP = 6
	goto ci
cj:
	kQ = fn
	goto ck
b9:
	id = cx
	goto ca
K:
	d1 = id
	d2 = 6
	goto m
cb:
	kR = 6
	goto cc
cd:
	kS = fl
	goto ce
b3:
	ij = c1
	goto b4
Z:
	eL = ij
	eM = 6
	goto x
b5:
	kU = 6
	goto b6
b7:
	kV = fj
	goto b8
bd:
	lz = -2147483641
	lA = 2
	if io != 0 {
		gf = d
		gg = lz
		gh = f
		gi = c
		gj = n
		gk = h
		gl = e
		gm = b
		gn = o
		gp = D
		gq = k
		gr = az
		hg = dK
		gs = b7
		gt = b6
		gu = b6
		gv = H
		gw = db
		gx = dc
		gy = dd
		gz = de
		gA = b7
		gB = I
		gC = df
		gD = dg
		gE = dh
		gF = di
		gG = aw
		hh = dL
		hi = dM
		hj = dN
		gH = lA
		hk = au
		gI = ad
		gJ = J
		gK = ae
		gL = af
		gM = ag
		gN = ah
		gO = ai
		gP = K
		gQ = aj
		gR = s
		gS = t
		gT = u
		gU = ak
		gV = al
		hl = A
		hm = B
		hn = C
		gW = N
		gX = E
		gY = F
		gZ = G
		goto s
	}
	v = d
	cf = lz
	w = f
	j = c
	aB = n
	as = h
	l = e
	g = b
	aH = o
	aC = D
	U = k
	cg = az
	bd = dK
	ch = lx
	aI = b6
	aJ = H
	aK = db
	aL = dc
	aM = dd
	aN = de
	aO = b7
	aP = I
	aQ = df
	aR = dg
	aS = dh
	aT = di
	aU = aw
	be = dL
	bf = dM
	bg = dN
	aV = lA
	bh = au
	aW = ad
	aX = J
	aY = ae
	aZ = af
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = K
	a4 = aj
	a5 = s
	a6 = t
	a7 = u
	a8 = ak
	a9 = al
	bi = A
	bj = B
	bk = C
	ba = N
	bb = E
	ci = F
	bc = G
	goto b
bc:
	ip = 1
	ly = -2147483641
	if io != 0 {
		gf = d
		gg = ly
		gh = f
		gi = c
		gj = n
		gk = h
		gl = e
		gm = b
		gn = o
		gp = D
		gq = k
		gr = az
		hg = dK
		gs = b7
		gt = b6
		gu = b6
		gv = H
		gw = db
		gx = dc
		gy = dd
		gz = de
		gA = b7
		gB = I
		gC = df
		gD = dg
		gE = dh
		gF = di
		gG = aw
		hh = dL
		hi = dM
		hj = dN
		gH = ip
		hk = au
		gI = ad
		gJ = J
		gK = ae
		gL = af
		gM = ag
		gN = ah
		gO = ai
		gP = K
		gQ = aj
		gR = s
		gS = t
		gT = u
		gU = ak
		gV = al
		hl = A
		hm = B
		hn = C
		gW = N
		gX = E
		gY = F
		gZ = G
		goto s
	}
	v = d
	cf = ly
	w = f
	j = c
	aB = n
	as = h
	l = e
	g = b
	aH = o
	aC = D
	U = k
	cg = az
	bd = dK
	ch = ip
	aI = b6
	aJ = H
	aK = db
	aL = dc
	aM = dd
	aN = de
	aO = b7
	aP = I
	aQ = df
	aR = dg
	aS = dh
	aT = di
	aU = aw
	be = dL
	bf = dM
	bg = dN
	aV = ip
	bh = au
	aW = ad
	aX = J
	aY = ae
	aZ = af
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = K
	a4 = aj
	a5 = s
	a6 = t
	a7 = u
	a8 = ak
	a9 = al
	bi = A
	bj = B
	bk = C
	ba = N
	bb = E
	ci = F
	bc = G
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = mE
	mF = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = mF
	mG = 255
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay&mG<<8 | b9&mG
	Fn2977(m, b+136)
	a = m.M
	dH = f
	aD = b
	eq = mF
	goto j
dn:
	mD = f8
	mE = 19
	goto aw
h:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb<<8 | ca&255
	mq = 3
	iR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eb) <= uint32(iR) {
		e2 = iR
		e3 = mq
		goto A
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c)))
	ec = iR
do:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(mr+ec))))
	switch ms + -9 {
	case 0, 1, 4, 23:
		goto dp
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto dq
	case 35:
		goto dr
	default:
	}
	if ms == 93 {
		goto ds
	}
dq:
	e2 = ec
	e3 = 8
A:
	if h&255 == 0 {
		mD = e2
		mE = e3
		goto aw
	}
	iU = b9
dt:
	mv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(e)))
	if iV != ri {
		goto ax
	}
	rj = m.G0
	dp = rj - 16
	m.G0 = dp
	iW = 4
	mw = *(*int32)(unsafe.Add(a, uint32(e)))
	rk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mx = mw << 1
	if uint32(iW) < uint32(mx) {
		goto du
	}
	iX = iW
dv:
	Fn2967(m, dp+iW, mw, rk, iX, 8, 16)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if rl != 1 {
		goto dw
	}
	rm = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	rn = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	Fn257(m, rm, rn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cN = mj
	cv = cu
	ca = mk
	cO = ml
	cP = mm
	cQ = mn
	cR = mo
	cb = mp
	cS = T
	goto h
dx:
	mj = -2147483642
	mk = f4
	ml = ma
	mm = ax
	mn = aq
	mo = ar
	mp = int32(uint32(f4) >> 8)
	goto ay
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eV
	tx = *(*int64)(unsafe.Add(a, uint32(f)))
	q9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q9
	*(*int32)(unsafe.Add(a, uint32(f))) = -2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ty
	f5 = b + 192
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(f6) < 9 {
		goto dz
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if mc != f6 {
		iP = mc
		goto dA
	}
	Fn2985(m, b)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = ra
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iP + 1
	rb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	md = rb + iP<<4
	tz = *(*int64)(unsafe.Add(a, uint32(f5)))
	*(*int64)(unsafe.Add(a, uint32(md))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(f5)+8))
	*(*int64)(unsafe.Add(a, uint32(md)+8)) = tA
dB:
	mi = 1
	rf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(rf) < 9 {
		bl = d
		bm = d6
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = d6
		bL = mi
		bM = ax
		bN = aq
		bO = ar
		bP = cK
		bQ = K
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(rg) < 200 {
		bl = d
		bm = d6
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = d6
		bL = mi
		bM = ax
		bN = aq
		bO = ar
		bP = cK
		bQ = K
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	rh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = rh
	goto c
az:
	q6 = m.G1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(q6)+uint32(_consts[25]))))
	if q7 == 3 {
		goto dC
	}
	Fn2980(m)
	a = m.M
dC:
	q8 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[26])))
	mb = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = mb + 1
	if -1 < mb {
		goto dx
	}
	goto w
aA:
	if d6 != 93 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eV + 1
	ma = 0
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = lR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fY
	goto q
dD:
	Fn194(m, 1, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	switch fL + -73 {
	case 0, 5:
		e8 = it
		e9 = iq
		ga = fM
		gb = lC
		fa = is
		goto t
	case 1, 2, 3, 4:
		goto dE
	default:
	}
	if fL == 45 {
		goto W
	}
dE:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l9 = 11
	switch fM + -1 {
	case 0, 1:
		goto dF
	default:
		e8 = s
		e9 = u
		ga = l9
		gb = l8
		fa = t
		goto t
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iq
	switch ir + 2 {
	case 0:
		iO = -2147483644
		e1 = T
		goto aC
	case 1:
		goto dG
	default:
	}
	iO = ir
	e1 = fM
aC:
	cN = iO
	cv = jQ
	ca = e1
	cO = ap
	cP = ax
	cQ = aq
	cR = ar
	cb = int32(uint32(e1) >> 8)
	cS = e1
	goto h
o:
	q3 = m.G1
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(q3)+uint32(_consts[27]))))
	if q4 == 3 {
		goto dH
	}
	Fn2978(m)
	a = m.M
dH:
	q5 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[28])))
	l7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = l7 + 1
	if l7 <= -1 {
		goto w
	}
	mj = -2147483641
	mk = f3
	ml = ap
	mm = eY
	mn = eZ
	mo = e0
	mp = int32(uint32(f3) >> 8)
	goto ay
dI:
	if uint32(fY+-3) < 4 {
		eY = fZ
		eZ = f0
		e0 = f1
		goto o
	}
	if 1 < uint32(fY+-8) {
		goto aB
	}
	eY = fZ
	eZ = f0
	e0 = f1
	goto o
dJ:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(iJ) <= uint32(iI) {
		lT = iI
		goto dK
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c)))
	iK = iI
dL:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(qS+iK))))
	lS = eW + -9
	if 23 < uint32(lS) {
		goto aD
	}
	if int32(1)<<(uint(lS)%32)&8388627 == 0 {
		goto aD
	}
	iL = iK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iL
	if iJ != iL {
		iK = iL
		goto dL
	}
	lT = iJ
dK:
	if h&255 != 0 {
		eY = ea
		eZ = d8
		e0 = d9
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = lT
	*(*int64)(unsafe.Add(a, uint32(d))) = 25769803777
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K & 255
	goto c
aE:
	if h&255 != 0 {
		goto dI
	}
	goto aB
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fX
	fY = iH
	lR = fX
	fZ = ax
	f0 = aq
	f1 = ar
	goto aE
dM:
	iH = 17
	fX = do
	goto N
aF:
	if lQ&1 == 0 {
		goto dN
	}
	iG = iE
	fW = -1
aG:
	cN = -2147483643
	cv = base.I64_extend_i32_u(cM)<<32 | base.I64_extend_i32_u(iG)
	ca = fW
	cO = ap
	cP = ax
	cQ = aq
	cR = ar
	cb = int32(uint32(fW) >> 8)
	cS = T
	goto h
dO:
	cM = base.I32_wrap_i64(oI)
	lQ = iv
	iE = iu
	goto aF
dP:
	lP = fT + dm
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(lP))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(lP+2))))
	if qQ|qR<<16 != 7105653 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fS
	cN = -2147483648
	cv = cu
	ca = b8
	cO = ap
	cP = ax
	cQ = aq
	cR = ar
	cb = cK
	cS = T
	goto h
dQ:
	qP = *(*int32)(unsafe.Add(a, uint32(eS+dl)))
	if qP != 1702063201 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fQ
	cN = -2147483647
	cv = cu
	ca = 0
	cO = ap
	cP = ax
	cQ = aq
	cR = ar
	cb = cK
	cS = T
	goto h
dR:
	lO = fP + dj
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(lO+2))))
	if qN|qO<<16 != 6649202 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fO
	cN = -2147483647
	cv = cu
	ca = 1
	cO = ap
	cP = ax
	cQ = aq
	cR = ar
	cb = cK
	cS = T
	goto h
bV:
	lG = 4
	qI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iA = qI + 1
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(iB) <= uint32(iA) {
		iH = lG
		fX = iA
		goto N
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(c)))
	do = iA
dS:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(qJ+do))))
	iC = lH + -9
	if 25 < uint32(iC) {
		goto dT
	}
	if int32(1)<<(uint(iC)%32)&8388627 != 0 {
		goto dU
	}
	if iC == 25 {
		goto dV
	}
dT:
	if lH != 125 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do + 1
	eY = 2
	eZ = aq
	e0 = ar
	goto o
bQ:
	qG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ix = qG + 1
	iy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(iy) <= uint32(ix) {
		iz = ix
		goto dW
	}
	qH = *(*int32)(unsafe.Add(a, uint32(c)))
	eV = ix
dX:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(qH+eV))))
	lD = d6 + -9
	if 23 < uint32(lD) {
		goto aA
	}
	if int32(1)<<(uint(lD)%32)&8388627 == 0 {
		goto aA
	}
	lE = eV + 1
	if iy != lE {
		eV = lE
		goto dX
	}
	iz = iy
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iz
	if h&255 != 0 {
		ma = ap
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = iz
	*(*int64)(unsafe.Add(a, uint32(d))) = 12884901889
	lF = 255
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J&lF<<8 | ap&lF
	goto c
bW:
	qB = *(*int32)(unsafe.Add(a, uint32(c)))
	qC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, b+192, qB, qC, qD, n, base.B2i32(h&255 == 2))
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if qE != 0 {
		goto dY
	}
	qF = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = qF
	cM = iu
	lQ = iw
	iE = iv
	goto aF
bT:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = fR + 4
	dm = fR + 1
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	eU = fR + 3
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qA = base.B2i32(uint32(dn) <= uint32(eU))
	if uint32(dn) <= uint32(eU) {
		goto H
	}
	if uint32(dm) <= uint32(fS) {
		goto dP
	}
	goto H
bS:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fQ = eR + 5
	dl = eR + 1
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = eR + 4
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qz = base.B2i32(uint32(cL) <= uint32(eT))
	if uint32(cL) <= uint32(eT) {
		goto F
	}
	if uint32(dl) <= uint32(fQ) {
		goto dQ
	}
	goto F
bU:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fO = fN + 4
	dj = fN + 1
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = fN + 3
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qy = base.B2i32(uint32(dk) <= uint32(eQ))
	if uint32(dk) <= uint32(eQ) {
		goto E
	}
	if uint32(dj) <= uint32(fO) {
		goto dR
	}
	goto E
dY:
	oI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if iw == -1 {
		goto dO
	}
	dr = iv
	cc = iw
	dO = oI
	cT = iu
	ef = s
	eg = t
	eh = u
	eu = A
	ev = B
	ew = C
	goto k
dZ:
	iH = lG
	fX = iB
	goto N
dU:
	lN = do + 1
	if iB != lN {
		do = lN
		goto dS
	}
	goto dZ
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do
	aG = b + 192
	qK = m.G0
	Q = qK - 48
	m.G0 = Q
	lI = *(*int32)(unsafe.Add(a, uint32(c)))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn2927(m, Q+24, lI, fU, do, n, 0)
	a = m.M
	ti = *(*int64)(unsafe.Add(a, uint32(Q)+28))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(Q)+36))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = tj
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	qL = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if qL != 1 {
		goto d0
	}
	tk = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(aG))) = tl
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = fV
aH:
	m.G0 = Q + 48
	lL = *(*int32)(unsafe.Add(a, uint32(b)+208))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if lM != -1 {
		fY = lM
		lR = lL
		fZ = ea
		f0 = d8
		f1 = d9
		goto aE
	}
	if ea != 2 {
		goto dJ
	}
	eY = 2
	eZ = d8
	e0 = d9
	goto o
d0:
	tm = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = tn
	if uint32(fU) <= uint32(fV) {
		iD = fV
		goto aI
	}
	d7 = fV
d1:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(lI+d7))))
	switch qM + -9 {
	case 0, 1, 4, 23:
		goto d2
	default:
	case 49:
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(aG))) = 7
	lK = d7
d4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lK
	goto aH
d3:
	to = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = tp
	*(*int32)(unsafe.Add(a, uint32(aG))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d7 + 1
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = iD
	*(*int32)(unsafe.Add(a, uint32(aG))) = 4
	lK = iD
	goto d4
d5:
	iD = fU
	goto aI
d2:
	lJ = d7 + 1
	if fU != lJ {
		d7 = lJ
		goto d1
	}
	goto d5
dN:
	if cM == 0 {
		iG = 1
		fW = 0
		goto aG
	}
	iF = m.Env.Malloc(m, cM)
	a = m.M
	if iF == 0 {
		goto dD
	}
	if cM == 0 {
		goto d6
	}
	base.MemoryCopy(m, iF, iE, cM)
d6:
	iG = iF
	fW = cM
	goto aG
aD:
	qT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	eX = b + 192
	Fn2981(m, b+172, eX)
	a = m.M
	tq = *(*int64)(unsafe.Add(a, uint32(f)))
	tr = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(f))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(f)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = qU
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ts
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(f2) < 9 {
		goto d7
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lU != f2 {
		iM = lU
		goto d8
	}
	Fn2985(m, b)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = qV
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iM + 1
	qW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lV = qW + iM<<4
	tt = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(lV))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(eX)+8))
	*(*int64)(unsafe.Add(a, uint32(lV)+8)) = tu
d9:
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(q0) < 9 {
		bl = d
		bm = eW
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = J
		bL = ap
		bM = ea
		bN = d8
		bO = d9
		bP = cK
		bQ = eW
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(q1) < 200 {
		bl = d
		bm = eW
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = J
		bL = ap
		bM = ea
		bN = d8
		bO = d9
		bP = cK
		bQ = eW
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q2
	goto c
d7:
	lW = b + 4
	if f2 == 8 {
		goto ea
	}
	iN = b + 132
	lX = f2
	lY = lW
eb:
	lZ = lY + lX<<4
	tv = *(*int64)(unsafe.Add(a, uint32(eX)+8))
	*(*int64)(unsafe.Add(a, uint32(lZ)+8)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(lZ))) = tw
	qZ = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = qZ + 1
	goto d9
ea:
	Fn2985(m, b)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iN = lW
	lX = qX
	lY = qY
	goto eb
dG:
	iO = -2147483646
	e1 = T
	goto aC
dF:
	if it == 0 {
		goto ec
	}
	m.Env.Free(m, is)
	a = m.M
ec:
	e8 = s
	e9 = u
	ga = l9
	gb = l8
	fa = t
	goto t
dz:
	me = b + 4
	if f6 == 8 {
		goto ed
	}
	iQ = b + 132
	mf = f6
	mg = me
ee:
	mh = mg + mf<<4
	tB = *(*int64)(unsafe.Add(a, uint32(f5)+8))
	*(*int64)(unsafe.Add(a, uint32(mh)+8)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(f5)))
	*(*int64)(unsafe.Add(a, uint32(mh))) = tC
	re = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = re + 1
	goto dB
ed:
	Fn2985(m, b)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iQ = me
	mf = rc
	mg = rd
	goto ee
aJ:
	if f9 == 93 {
		goto dn
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(e)))
	if iZ != rq {
		goto aK
	}
	rr = m.G0
	dq = rr - 16
	m.G0 = dq
	i0 = 4
	mz = *(*int32)(unsafe.Add(a, uint32(e)))
	rs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mA = mz << 1
	if uint32(i0) < uint32(mA) {
		goto ef
	}
	i1 = i0
eg:
	Fn2967(m, dq+i0, mz, rs, i1, 8, 16)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if rt != 1 {
		goto eh
	}
	ru = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	Fn257(m, ru, rv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ec + 1
	iU = 0
	goto dt
dr:
	f7 = ec + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f7
	mt = 6
	if uint32(eb) <= uint32(f7) {
		e2 = f7
		e3 = mt
		goto A
	}
	f8 = f7
ei:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(mr+f8))))
	mu = f9 + -9
	if 23 < uint32(mu) {
		goto aJ
	}
	if int32(1)<<(uint(mu)%32)&8388627 == 0 {
		goto aJ
	}
	iT = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iT
	if eb != iT {
		f8 = iT
		goto ei
	}
	e2 = eb
	e3 = mt
	goto A
ej:
	e2 = eb
	e3 = mq
	goto A
dp:
	iS = ec + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iS
	if eb != iS {
		ec = iS
		goto do
	}
	goto ej
ax:
	rp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	my = rp + iV<<4
	tD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(my)+8)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(my))) = tE
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iV + 1
	iY = 0
	if mv == iY {
		mS = cN
		mT = iY
		oM = cv
		mU = ca
		mV = cO
		mW = cP
		mX = cQ
		mY = cR
		mZ = cb
		m0 = cS
		m1 = s
		m2 = t
		m3 = u
		m4 = iU
		oN = A
		oO = B
		oP = C
		m5 = N
		goto V
	}
	m6 = cN
	ds = mv
	m7 = iY
	oQ = cv
	m8 = ca
	m9 = cO
	na = cP
	nb = cQ
	nc = cR
	nd = cb
	ne = cS
	nf = s
	ng = t
	nh = u
	ni = iU
	oR = A
	oS = B
	oT = C
	nj = N
	goto U
du:
	iX = mx
	goto dv
dw:
	ro = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ro
	m.G0 = dp + 16
	goto ax
aK:
	rx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mB = rx + iZ<<4
	tF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(mB)+8)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(mB))) = tG
	mC = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iZ + mC
	fK = f9
	cu = cv
	b8 = ca
	ap = cO
	ax = cP
	aq = cQ
	ar = cR
	cK = cb
	T = cS
	b9 = mC
	ay = f9
	goto bP
ef:
	i1 = mA
	goto eg
eh:
	rw = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = i1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = rw
	m.G0 = dq + 16
	goto aK
bJ:
	i2 = dn
	goto bK
Y:
	e4 = i2
	e5 = 6
	goto v
bL:
	mI = 6
	goto bM
bN:
	mJ = fS
	goto bO
bD:
	i5 = cL
	goto bE
G:
	ed = i5
	ee = 6
	goto l
bF:
	mK = 6
	goto bG
bH:
	mL = fQ
	goto bI
bx:
	ja = dk
	goto by
X:
	e6 = ja
	e7 = 6
	goto u
bz:
	mN = 6
	goto bA
bB:
	mO = fO
	goto bC
bt:
	nr = -2147483642
	ns = 2
	if jf == 0 {
		v = d
		cf = nr
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = aA
		bd = at
		ch = jg
		aI = V
		aJ = H
		aK = W
		aL = X
		aM = Y
		aN = Z
		aO = aa
		aP = I
		aQ = ab
		aR = p
		aS = q
		aT = r
		aU = ac
		be = x
		bf = y
		bg = z
		aV = L
		bh = dP
		aW = cd
		aX = J
		aY = dt
		aZ = du
		a0 = dv
		a1 = dw
		a2 = ce
		a3 = K
		a4 = dx
		a5 = dy
		a6 = dz
		a7 = dA
		a8 = dB
		a9 = ay
		bi = dQ
		bj = dR
		bk = dS
		ba = ns
		bb = E
		ci = F
		bc = G
		goto b
	}
	gf = d
	gg = nr
	gh = f
	gi = c
	gj = n
	gk = h
	gl = e
	gm = b
	gn = o
	gp = D
	gq = k
	gr = aA
	hg = at
	gs = ce
	gt = cd
	gu = V
	gv = H
	gw = W
	gx = X
	gy = Y
	gz = Z
	gA = aa
	gB = I
	gC = ab
	gD = p
	gE = q
	gF = r
	gG = ac
	hh = x
	hi = y
	hj = z
	gH = L
	hk = dP
	gI = cd
	gJ = J
	gK = dt
	gL = du
	gM = dv
	gN = dw
	gO = ce
	gP = K
	gQ = dx
	gR = dy
	gS = dz
	gT = dA
	gU = dB
	gV = ay
	hl = dQ
	hm = dR
	hn = dS
	gW = ns
	gX = E
	gY = F
	gZ = G
	goto s
bs:
	jh = 1
	nq = -2147483642
	if jf != 0 {
		gf = d
		gg = nq
		gh = f
		gi = c
		gj = n
		gk = h
		gl = e
		gm = b
		gn = o
		gp = D
		gq = k
		gr = aA
		hg = at
		gs = ce
		gt = cd
		gu = V
		gv = H
		gw = W
		gx = X
		gy = Y
		gz = Z
		gA = aa
		gB = I
		gC = ab
		gD = p
		gE = q
		gF = r
		gG = ac
		hh = x
		hi = y
		hj = z
		gH = L
		hk = dP
		gI = cd
		gJ = J
		gK = dt
		gL = du
		gM = dv
		gN = dw
		gO = ce
		gP = K
		gQ = dx
		gR = dy
		gS = dz
		gT = dA
		gU = dB
		gV = ay
		hl = dQ
		hm = dR
		hn = dS
		gW = jh
		gX = E
		gY = F
		gZ = G
		goto s
	}
	v = d
	cf = nq
	w = f
	j = c
	aB = n
	as = h
	l = e
	g = b
	aH = o
	aC = D
	U = k
	cg = aA
	bd = at
	ch = jh
	aI = V
	aJ = H
	aK = W
	aL = X
	aM = Y
	aN = Z
	aO = aa
	aP = I
	aQ = ab
	aR = p
	aS = q
	aT = r
	aU = ac
	be = x
	bf = y
	bg = z
	aV = L
	bh = dP
	aW = cd
	aX = J
	aY = dt
	aZ = du
	a0 = dv
	a1 = dw
	a2 = ce
	a3 = K
	a4 = dx
	a5 = dy
	a6 = dz
	a7 = dA
	a8 = dB
	a9 = ay
	bi = dQ
	bj = dR
	bk = dS
	ba = jh
	bb = E
	ci = F
	bc = G
	goto b
ek:
	Fn2746(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Fn194(m, 8, hb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	sl = m.G1
	sm = m.G0
	oe = 32
	cX = sm - oe
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = dE
	sn = m.G2
	oV = base.I64_extend_i32_u(sn+oe) << 32
	*(*int64)(unsafe.Add(a, uint32(cX)+24)) = oV | base.I64_extend_i32_u(cX+12)
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = oV | base.I64_extend_i32_u(cX+8)
	so = m.G1
	Fn217(m, so+33020, cX+16, sl+523588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if 8 < uint32(fc) {
		goto en
	}
	nt = 132
eo:
	nu = jj + -1
	*(*int32)(unsafe.Add(a, uint32(g+nt))) = nu
	if 8 < uint32(fc) {
		goto ep
	}
	nv = aC
eq:
	nw = nv + nu<<4
	tH = *(*int64)(unsafe.Add(a, uint32(nw)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(nw)))
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = tI
	rO = *(*int32)(unsafe.Add(a, uint32(w)))
	nx = 0
	if ji&base.B2i32(nx < rO) == nx {
		goto er
	}
	rP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.Env.Free(m, rP)
	a = m.M
er:
	tJ = *(*int64)(unsafe.Add(a, uint32(g)+200))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(g)+192))
	*(*int64)(unsafe.Add(a, uint32(w))) = tK
	ny = *(*int32)(unsafe.Add(a, uint32(w)))
	rQ = base.B2i32(ny == -2)
	if ny == -2 {
		goto es
	}
	dC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(l)+20))
	rR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if jk != rR {
		goto aL
	}
	rS = m.G0
	dD = rS - 16
	m.G0 = dD
	jl = 4
	nz = *(*int32)(unsafe.Add(a, uint32(U)))
	rT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nA = nz << 1
	if uint32(jl) < uint32(nA) {
		goto et
	}
	jm = jl
eu:
	Fn2967(m, dD+jl, nz, rT, jm, 8, 32)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if rU != 1 {
		goto ev
	}
	rV = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	rW = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	Fn257(m, rV, rW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	jj = rM
	goto bg
en:
	nt = 4
	goto eo
ep:
	nv = g0
	goto eq
aM:
	*(*int32)(unsafe.Add(a, uint32(ep)+16)) = oa
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = oc
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = ob
	*(*int64)(unsafe.Add(a, uint32(ep))) = 4294967297
	g1 = n9
	g2 = ep
	ji = rQ
	fb = od
	goto be
aN:
	if dE != 0 {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 8
	sk = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n5 = el
	n6 = sk
	n7 = jy
ex:
	n8 = m.Env.Malloc(m, int32(20))
	a = m.M
	if n8 == 0 {
		goto ek
	}
	n9 = -2147483642
	ep = n8
	oa = n5
	ob = n6
	oc = n7
	od = n3
	goto aM
i:
	if as&255 == 0 {
		goto D
	}
	if 8 < uint32(cW) {
		goto D
	}
	if int32(1)<<(uint(cW)%32)&328 == 0 {
		goto D
	}
	n3 = fb
	goto aN
aO:
	if g7 != 93 {
		goto bl
	}
	eo = g6
	cW = 19
	goto i
ey:
	Fn194(m, 8, ha)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	sg = m.G1
	sh = m.G0
	n2 = 32
	cV = sh - n2
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = dC
	si = m.G2
	oU = base.I64_extend_i32_u(si+n2) << 32
	*(*int64)(unsafe.Add(a, uint32(cV)+24)) = oU | base.I64_extend_i32_u(cV+12)
	*(*int64)(unsafe.Add(a, uint32(cV)+16)) = oU | base.I64_extend_i32_u(cV+8)
	sj = m.G1
	Fn217(m, sj+33020, cV+16, sg+523588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	Fn194(m, 1, dG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = en + 1
	n3 = 0
	goto aN
B:
	if dC != 0 {
		goto eC
	}
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 8
	sf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	nY = ei
	nZ = sf
	n0 = jn
eD:
	n1 = m.Env.Malloc(m, int32(20))
	a = m.M
	if n1 == 0 {
		goto eE
	}
	n9 = -2147483641
	ep = n1
	oa = nY
	ob = nZ
	oc = n0
	od = fb
	goto aM
eF:
	nU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if nU == 0 {
		goto r
	}
	nV = nU
	g9 = g0
eG:
	sd = *(*int32)(unsafe.Add(a, uint32(g9)))
	if sd < 1 {
		goto eH
	}
	se = *(*int32)(unsafe.Add(a, uint32(g9+4)))
	m.Env.Free(m, se)
	a = m.M
eH:
	nW = nV + -1
	if nW != 0 {
		nV = nW
		g9 = g9 + 16
		goto eG
	}
	goto r
eI:
	nQ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	if nQ == 2 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(jD) <= uint32(jC) {
		nT = jC
		goto eJ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)+204))
	nR = *(*int32)(unsafe.Add(a, uint32(g)+200))
	sc = *(*int32)(unsafe.Add(a, uint32(j)))
	jE = jC
eK:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(sc+jE))))
	nS = jF + -9
	if 23 < uint32(nS) {
		goto aP
	}
	if int32(1)<<(uint(nS)%32)&8388627 == 0 {
		goto aP
	}
	jG = jE + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jG
	if jD != jG {
		jE = jG
		goto eK
	}
	nT = jD
eJ:
	if as&255 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = nT
	*(*int64)(unsafe.Add(a, uint32(v))) = 25769803777
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bb & 255
	dH = w
	aD = g
	eq = 0
	goto j
es:
	dE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if jv != r5 {
		goto aQ
	}
	r6 = m.G0
	dF = r6 - 16
	m.G0 = dF
	jw = 4
	nI = *(*int32)(unsafe.Add(a, uint32(l)))
	r7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nJ = nI << 1
	if uint32(jw) < uint32(nJ) {
		goto eL
	}
	jx = jw
eM:
	Fn2967(m, dF+jw, nI, r7, jx, 8, 16)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if r8 != 1 {
		goto eN
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	sa = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	Fn257(m, r9, sa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	jn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	g3 = jn + jk<<5
	rY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(g3)+8)) = rY
	tL = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(g3))) = tL
	*(*int32)(unsafe.Add(a, uint32(g3)+20)) = g2
	*(*int32)(unsafe.Add(a, uint32(g3)+16)) = g1
	ei = jk + 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ei
	R = g + 192
	rZ = m.G0
	cj = rZ - 32
	m.G0 = cj
	jo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ej) <= uint32(jo) {
		nF = jo
		goto aR
	}
	nB = *(*int32)(unsafe.Add(a, uint32(j)))
	ek = jo
eO:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+ek))))
	switch nC + -9 {
	case 0, 1, 4, 23:
		goto eP
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto eQ
	case 35:
		goto eR
	default:
	}
	if nC == 125 {
		goto eS
	}
eQ:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(R))) = 9
e:
	m.G0 = cj + 32
	jt = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if jt == -1 {
		goto eI
	}
	if as&255 == 0 {
		goto eT
	}
	if uint32(jt+-3) < 4 {
		goto B
	}
	if uint32(jt+-8) <= 1 {
		goto B
	}
eT:
	r2 = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = r2
	tQ = *(*int64)(unsafe.Add(a, uint32(g)+200))
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(g)+192))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = tR
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	ju = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if 8 < uint32(ju) {
		goto eF
	}
	if ju == 0 {
		dI = g
		goto f
	}
	nG = ju
	g4 = g + 8
eU:
	r3 = *(*int32)(unsafe.Add(a, uint32(g4+-4)))
	if r3 < 1 {
		goto eV
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.Free(m, r4)
	a = m.M
eV:
	nH = nG + -1
	if nH != 0 {
		nG = nH
		g4 = g4 + 16
		goto eU
	}
	dI = g
	goto f
et:
	jm = nA
	goto eu
ev:
	rX = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = jm
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = rX
	m.G0 = dD + 16
	goto aL
aS:
	if nD == 125 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(R))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cU
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = nF
	*(*int32)(unsafe.Add(a, uint32(R))) = 4
	goto e
eX:
	nF = ej
	goto aR
eP:
	js = ek + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = js
	if ej != js {
		ek = js
		goto eO
	}
	goto eX
eS:
	*(*int64)(unsafe.Add(a, uint32(R))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ek + 1
	goto e
eR:
	jp = ek + 1
	if uint32(ej) <= uint32(jp) {
		jr = jp
		goto aT
	}
	cU = jp
eY:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nB+cU))))
	jq = nD + -9
	if 25 < uint32(jq) {
		goto aS
	}
	if int32(1)<<(uint(jq)%32)&8388627 != 0 {
		goto eZ
	}
	if jq != 25 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cU
	Fn2928(m, cj+12, j, aB)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if r0 != -1 {
		r1 = *(*int32)(unsafe.Add(a, uint32(cj)+28))
		*(*int32)(unsafe.Add(a, uint32(R)+16)) = r1
		tM = *(*int64)(unsafe.Add(a, uint32(cj)+20))
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = tM
		tN = *(*int64)(unsafe.Add(a, uint32(cj)+12))
		*(*int64)(unsafe.Add(a, uint32(R))) = tN
		goto e
	}
	tO = *(*int64)(unsafe.Add(a, uint32(cj)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = tP
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
	goto e
aT:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = jr
	*(*int32)(unsafe.Add(a, uint32(R))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jr
	goto e
e0:
	jr = ej
	goto aT
eZ:
	nE = cU + 1
	if uint32(nE) < uint32(ej) {
		cU = nE
		goto eY
	}
	goto e0
eW:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(R))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cU
	goto e
aQ:
	jy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nK = jy + jv<<4
	*(*int32)(unsafe.Add(a, uint32(nK)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(nK))) = g1
	el = jv + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = el
	nL = 3
	jz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	em = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(em) <= uint32(jz) {
		eo = jz
		cW = nL
		goto i
	}
	nM = *(*int32)(unsafe.Add(a, uint32(j)))
	en = jz
e1:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(nM+en))))
	switch nN + -9 {
	case 0, 1, 4, 23:
		goto e2
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto e3
	case 35:
		goto e4
	default:
	}
	if nN == 93 {
		goto eB
	}
e3:
	eo = en
	cW = 8
	goto i
eL:
	jx = nJ
	goto eM
eN:
	sb = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = jx
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = sb
	m.G0 = dF + 16
	goto aQ
e4:
	g5 = en + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g5
	nO = 6
	if uint32(em) <= uint32(g5) {
		eo = g5
		cW = nO
		goto i
	}
	g6 = g5
e5:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(nM+g6))))
	nP = g7 + -9
	if 23 < uint32(nP) {
		goto aO
	}
	if int32(1)<<(uint(nP)%32)&8388627 == 0 {
		goto aO
	}
	jB = g6 + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jB
	if em != jB {
		g6 = jB
		goto e5
	}
	eo = em
	cW = nO
	goto i
e6:
	eo = em
	cW = nL
	goto i
e2:
	jA = en + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jA
	if em != jA {
		en = jA
		goto e1
	}
	goto e6
aP:
	if nQ&1 == 0 {
		goto e7
	}
	g8 = -1
	jI = nR
aU:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = jI
	*(*int32)(unsafe.Add(a, uint32(w))) = g8
	d = v
	fd = jF
	f = w
	c = j
	n = aB
	h = as
	e = l
	b = g
	o = aH
	D = aC
	k = U
	fe = g8
	at = bd
	V = aI
	H = aJ
	W = aK
	X = aL
	Y = aM
	Z = aN
	aa = aO
	I = aP
	ab = aQ
	p = aR
	q = aS
	r = aT
	ac = aU
	x = be
	y = bf
	z = bg
	L = aV
	au = bh
	ad = aW
	J = aX
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	K = a3
	aj = a4
	s = a5
	t = a6
	u = a7
	ak = a8
	al = a9
	A = bi
	B = bj
	C = bk
	N = ba
	E = jF
	F = fb
	G = bc
	goto O
e7:
	if dG == 0 {
		g8 = 0
		jI = 1
		goto aU
	}
	jH = m.Env.Malloc(m, dG)
	a = m.M
	if jH == 0 {
		goto eA
	}
	if dG == 0 {
		goto e8
	}
	base.MemoryCopy(m, jH, nR, dG)
e8:
	g8 = dG
	jI = jH
	goto aU
eC:
	if uint32(ei) < uint32(dC) {
		goto ez
	}
	jJ = ei - dC
	ha = jJ << 5
	if ei == dC {
		jK = 8
		goto e9
	}
	nX = m.Env.Malloc(m, ha)
	a = m.M
	if nX == 0 {
		goto ey
	}
	jK = nX
e9:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dC
	if ha == 0 {
		goto fa
	}
	base.MemoryCopy(m, jK, jn+dC<<5, ha)
fa:
	nY = jJ
	nZ = jJ
	n0 = jK
	goto eD
eE:
	Fn2746(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	if uint32(el) < uint32(dE) {
		goto em
	}
	jL = el - dE
	hb = jL << 4
	if el == dE {
		jM = 8
		goto fb
	}
	n4 = m.Env.Malloc(m, hb)
	a = m.M
	if n4 == 0 {
		goto el
	}
	jM = n4
fb:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dE
	if hb == 0 {
		goto fc
	}
	base.MemoryCopy(m, jM, jy+dE<<4, hb)
fc:
	n5 = jL
	n6 = jL
	n7 = jM
	goto ex
bm:
	ok = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ok == 0 {
		goto r
	}
	ol = ok
	hd = g0
fd:
	sv = *(*int32)(unsafe.Add(a, uint32(hd)))
	if sv < 1 {
		goto fe
	}
	sw = *(*int32)(unsafe.Add(a, uint32(hd+4)))
	m.Env.Free(m, sw)
	a = m.M
fe:
	om = ol + -1
	if om != 0 {
		ol = om
		hd = hd + 16
		goto fd
	}
	goto r
bi:
	oq = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	or = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if or == 0 {
		goto ff
	}
	os = or
	hf = oq
fg:
	sz = *(*int32)(unsafe.Add(a, uint32(hf)))
	if sz < 1 {
		goto fh
	}
	sA = *(*int32)(unsafe.Add(a, uint32(hf+4)))
	m.Env.Free(m, sA)
	a = m.M
fh:
	ot = os + -1
	if ot != 0 {
		os = ot
		hf = hf + 16
		goto fg
	}
ff:
	m.Env.Free(m, oq)
	a = m.M
	goto R
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bP, fm, fn, bQ, fo, aO, bR, fp, aP, fq, bS, fr, fs, ft, fu int64
	var fv, b, e, bT, K, aQ, g, fw, ab, L, h, fx, s, fy, fz, aR int32
	var bU, ac, bV, fA, bW, A, fB, fC, fD, bX, aS, bY, bZ, b0, b1, aT int32
	var b2, fE, b3, b4, b5, j, t, b6, F, ad, fF, b7, fG, fH, fI, b8 int32
	var b9, ca, ae, cb, fJ, fK, cc, fL, B, f, fM, aU, cd, fN, fO, fP int32
	var ce, N, O, af, cf, cg, aV, aW, fQ, ch, fR, ci, cj, ck, cl, cm int32
	var cn, co, ag, cp, fS, fT, cq, cr, fU, cs, ct, cu, fV, fW, fX, cv int32
	var P, Q, ah, cw, cx, aX, aY, fY, cy, fZ, cz, cA, cB, cC, cD, cE int32
	var cF, ai, cG, f0, f1, cH, f2, cI, cJ, cK, f3, f4, aZ, f5, cL, f6 int32
	var cM, cN, cO, aj, cP, f7, f8, cQ, cR, ak, G, f9, cS, cT, al, a0 int32
	var cU, ga, gb, cV, cW, cX, cY, a1, a2, a3, am, cZ, c0, i, u, an int32
	var ao, a4, c1, gc, c2, c3, gd, ge, gf, ap, gg, gh, aq, a5, c4, c5 int32
	var a6, a7, gi, gj, gk, gl, ar, gm, C, a8, c6, gn, c7, a9, gp, gq int32
	var gr, gs, gt, as, at, c8, c9, R, S, T, da, ba, bb, gu, k, db int32
	var dc, gv, au, bc, bd, dd, av, aw, gw, U, be, de, bf, gx, df, gy int32
	var gz, bg, bh, gA, dg, gB, dh, di, dj, ax, dk, gC, gD, dl, V, bi int32
	var dm, dn, gE, bj, gF, gG, bk, bl, gH, do, gI, dp, dq, dr, ay, ds int32
	var gJ, gK, dt, du, W, c, gL, gM, l, dv, dw, az, dx, bm, dy, dz int32
	var v, bn, dA, bo, dB, bp, dC, bq, dD, dE, dF, dG, aA, dH, gN, dI int32
	var dJ, dK, dL, n, dM, gO, dN, dO, gP, dP, dQ, gQ, dR, dS, gR, dT int32
	var dU, gS, br, dV, dW, dX, dY, dZ, aB, d0, gT, gU, d1, d2, d3, o int32
	var d4, gV, gW, d5, gX, gY, d6, gZ, g0, d7, g1, g2, d8, g3, d9, ea int32
	var aC, bs, eb, ec, ed, ee, ef, eg, eh, bt, bu, bv, aD, ei, ej, X int32
	var D, bw, bx, aE, ek, by, g4, g5, g6, g7, aF, g8, E, bz, el, g9 int32
	var em, bA, ha, hb, hc, hd, he, aG, aH, aI, en, eo, bB, bC, bD, bE int32
	var ep, eq, er, hf, hg, es, Y, d, hh, hi, p, et, eu, aJ, ev, bF int32
	var ew, ex, w, bG, ey, bH, ez, bI, eA, bJ, eB, eC, eD, eE, aK, eF int32
	var hj, eG, eH, eI, eJ, q, eK, hk, eL, eM, hl, eN, eO, hm, eP, eQ int32
	var hn, eR, eS, ho, bK, eT, eU, eV, eW, eX, aL, eY, hp, hq, eZ, e0 int32
	var e1, r, e2, hr, hs, e3, ht, hu, e4, hv, hw, e5, hx, hy, e6, hz int32
	var Z, aa, aM, e7, bL, e8, e9, bM, hA, fa, H, I, J, fb, bN, fc int32
	var fd, bO, hB, fe, ff, fg, x, y, z, fh, fi, fj, aN, fk, hC, hD int32
	var fl int32
	bP = 0
	fv = m.G0
	b = fv - 64
	m.G0 = b
	e = l2
H:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if bT == 5 {
		goto I
	}
	switch bT {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	}
	K = m.Env.Malloc(m, int32(16))
	a = m.M
	if K == 0 {
		goto P
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
a:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	fh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fh == -1 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fj == 0 {
		goto Q
	}
	aN = fi
	fk = fj
R:
	hC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if hC == 0 {
		goto S
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	m.Env.Free(m, hD)
	a = m.M
S:
	fl = fk + -1
	if fl != 0 {
		aN = aN + 16
		fk = fl
		goto R
	}
Q:
	if fh == 0 {
		goto a
	}
	m.Env.Free(m, fi)
	a = m.M
	goto a
l:
	x = ff
	y = 0
	z = fg
	goto d
m:
	bO = bN
T:
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+12))) = uint8(hB)
	fe = bO + 16
	if fe != fb {
		bO = fe
		goto T
	}
	x = bN
	y = fc
	z = fd
	goto d
n:
	if uint32(A) <= uint32(B) {
		x = H
		y = I
		z = J
		goto d
	}
	if J == -1 {
		x = H
		y = I
		z = J
		goto d
	}
	if I == 0 {
		ff = H
		fg = J
		goto l
	}
	fb = H + I<<4
	bN = H
	fc = I
	fd = J
	goto m
o:
	bM = bL
U:
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+12))) = uint8(hA)
	fa = bM + 16
	if fa != e7 {
		bM = fa
		goto U
	}
	x = bL
	y = e8
	z = e9
	goto d
p:
	if aM != -1 {
		goto V
	}
	x = Z
	y = aa
	z = -1
	goto d
W:
	if ak == 0 {
		goto X
	}
	d9 = ak << 1
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = G
	bs = 0
	eb = d9
Y:
	if uint32(ea) < uint32(bs) {
		goto q
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aC+1))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32(ec) < uint32(ed) {
		goto Z
	}
	ee = bs + (ec-ed)&255 + 1
	ef = eb + -2
	if ef != 0 {
		aC = aC + 2
		bs = ee
		eb = ef
		goto Y
	}
	if uint32(ea) < uint32(ee) {
		goto q
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	eh = 4
	bt = eg
	bu = eh
	bv = eh
	aD = G
aa:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if uint32(ej) < uint32(ei) {
		bE = bt
		ep = bu
		eq = bv
		goto r
	}
	X = ei
	D = bt
	bw = bu
	bx = bv
ab:
	aE = m.Env.Malloc(m, int32(1))
	a = m.M
	if aE == 0 {
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(X)
	ek = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ek == -1 {
		goto s
	}
	if D == 0 {
		goto g
	}
	by = bw + D<<4
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(by+-4))))
	if g4 == 0 {
		goto g
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(by+-8)))
	if g5 != 1 {
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(by+-12)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if g7 == X&255 {
		goto s
	}
g:
	if D != ek {
		aG = bx
		goto t
	}
	aF = b + 32
	g8 = m.G0
	E = g8 - 16
	m.G0 = E
	bz = 4
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	g9 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	em = el << 1
	if uint32(bz) < uint32(em) {
		goto ad
	}
	bA = bz
ae:
	Fn3691(m, E+bz, el, g9, bA, 4, 16)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ha != 1 {
		goto af
	}
	hb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, hb, hc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gL != 1 {
		goto ag
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gM == -1 {
		goto b
	}
	if W == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dv = W << 4
	dw = l + dv
	az = dv + -16
	if c == 0 {
		goto ah
	}
	if az&16 != 0 {
		dz = l
		goto ai
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(dx) <= uint32(c) {
		goto aj
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bm)
	if c == bm {
		goto ak
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, dy, dy+(dx-c), c)
ak:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
aj:
	if az == 0 {
		goto b
	}
	dz = l + 16
ai:
	v = dz
al:
	bn = v + 8
	dA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(dA) <= uint32(c) {
		goto am
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*uint8)(unsafe.Add(a, uint32(v+12))) = uint8(bo)
	if c == bo {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v+4)))
	base.MemoryCopy(m, dB, dB+(dA-c), c)
an:
	*(*int32)(unsafe.Add(a, uint32(bn))) = c
am:
	bp = v + 24
	dC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(dC) <= uint32(c) {
		goto ao
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	*(*uint8)(unsafe.Add(a, uint32(v+28))) = uint8(bq)
	if c == bq {
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v+20)))
	base.MemoryCopy(m, dD, dD+(dC-c), c)
ap:
	*(*int32)(unsafe.Add(a, uint32(bp))) = c
ao:
	dE = v + 32
	if dE != dw {
		v = dE
		goto al
	}
b:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g3
	ft = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
	goto a
aq:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17179869184
	W = du
	goto u
N:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gw != 0 {
		goto ar
	}
	U = m.Env.Malloc(m, int32(16))
	a = m.M
	if U == 0 {
		goto as
	}
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+12)) = uint8(be)
	de = 0
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(U))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = be
	if av == de {
		goto a
	}
	bf = aw
at:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gx == -1 {
		goto a
	}
	df = bf + 28
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = gy << 4
	bh = gz
au:
	if bg == 0 {
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bh+12))))
	if gA != 1 {
		bg = bg + -16
		bh = bh + 16
		goto au
	}
	dg = b + 32
	Fn3233(m, dg, l1, bf)
	a = m.M
	Fn3694(m, b+48, l1, l0, dg)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gB
	fr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	dh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dh == -1 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dj == 0 {
		goto av
	}
	ax = di
	dk = dj
aw:
	gC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gC == 0 {
		goto ax
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	m.Env.Free(m, gD)
	a = m.M
ax:
	dl = dk + -1
	if dl != 0 {
		ax = ax + 16
		dk = dl
		goto aw
	}
av:
	if dh == 0 {
		goto v
	}
	m.Env.Free(m, di)
	a = m.M
v:
	if df == aw+av*28 {
		goto a
	}
	bf = df
	goto at
P:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f9 != 0 {
		goto W
	}
	if ak == 0 {
		goto aq
	}
	cS = ak << 3
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = G
	a0 = 0
	cU = cS
aD:
	if uint32(cT) < uint32(a0) {
		goto w
	}
	ga = *(*int32)(unsafe.Add(a, uint32(al+4)))
	gb = *(*int32)(unsafe.Add(a, uint32(al)))
	cV = a0 + ga - gb + 1
	cW = cU + -8
	if cW != 0 {
		al = al + 8
		a0 = cV
		cU = cW
		goto aD
	}
	if uint32(cT) < uint32(cV) {
		goto w
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17179869184
	cY = 4
	a1 = cX
	a2 = cY
	a3 = cY
	am = G
aE:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if uint32(c0) < uint32(cZ) {
		au = a1
		bc = a2
		bd = a3
		goto h
	}
	i = cZ
	u = a1
	an = a2
	ao = a3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if uint32(i) < 128 {
		goto aG
	}
	a4 = i&63 | -128
	c1 = int32(uint32(i) >> 6)
	if 2048 <= uint32(i) {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(a4)
	gc = c1 | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gc)
	ap = 2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gg + 594436
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	gh = Fn436(m, b+32, b+8, ap)
	a = m.M
	if gh != 0 {
		goto aI
	}
	if i == 55295 {
		goto aJ
	}
	aq = i + 1
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c5 == -1 {
		goto aL
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto e
	}
	a7 = ao + u<<4
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(a7+-4))))
	if gi == 0 {
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a7+-8)))
	if gj != a6 {
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a7+-12)))
	gl = m.Env.Memcmp(m, gk, a5, a6)
	a = m.M
	if gl != 0 {
		goto e
	}
aL:
	if c4 == 0 {
		R = u
		S = an
		T = ao
		goto x
	}
	m.Env.Free(m, a5)
	a = m.M
	R = u
	S = an
	T = ao
x:
	if 1114111 < uint32(aq) {
		au = R
		bc = S
		bd = T
		goto h
	}
	da = 1114111
	if uint32(aq) < uint32(da) {
		goto aM
	}
	ba = da
aN:
	if uint32(c0) < uint32(ba) {
		au = R
		bc = S
		bd = T
		goto h
	}
	i = ba
	u = R
	an = S
	ao = T
	goto aF
O:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cJ == cI {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = cK
aO:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f5 == -1 {
		goto a
	}
	cL = b + 32
	Fn3233(m, cL, l1, aZ)
	a = m.M
	Fn3692(m, b+48, f4, f3, l0, cL)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f6
	fq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fq
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cM == -1 {
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cO == 0 {
		goto aP
	}
	aj = cN
	cP = cO
aQ:
	f7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if f7 == 0 {
		goto aR
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	m.Env.Free(m, f8)
	a = m.M
aR:
	cQ = cP + -1
	if cQ != 0 {
		aj = aj + 16
		cP = cQ
		goto aQ
	}
aP:
	if cM == 0 {
		goto y
	}
	m.Env.Free(m, cN)
	a = m.M
y:
	cR = aZ + 28
	if cR != cK+cJ*28 {
		aZ = cR
		goto aO
	}
	goto a
I:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e = f2
	goto H
L:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn3233(m, b+8, l1, fA)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 0 {
		goto aS
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if bW == 0 {
		goto aT
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fC == 1 {
		goto f
	}
aT:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fD == -1 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bX == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = 4
	bZ = bX << (uint(bY) % 32)
	b0 = bZ + -16
	b1 = (int32(uint32(b0)>>(uint(bY)%32)) + 1) & 7
	if b1 == 0 {
		b5 = aS
		goto aU
	}
	aT = aS
	b2 = b1 << 4
aV:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+12))) = uint8(fE)
	b3 = aT + 16
	b4 = b2 + -16
	if b4 != 0 {
		aT = b3
		b2 = b4
		goto aV
	}
	b5 = b3
aU:
	if uint32(b0) < 112 {
		goto f
	}
	j = b5
aW:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(j+124))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+108))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+92))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+76))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+60))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+44))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+28))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+12))) = uint8(t)
	b6 = j + 128
	if b6 != aS+bZ {
		j = b6
		goto aW
	}
f:
	F = m.Env.Malloc(m, int32(16))
	a = m.M
	if F == 0 {
		goto aA
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	if fB&ad != 0 {
		goto aX
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	fm = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = fm
aX:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fG
	fn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	Fn3692(m, l0, fH, fI, b+32, b+48)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b8 == -1 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ca == 0 {
		goto aY
	}
	ae = b9
	cb = ca
aZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fJ == 0 {
		goto a0
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	m.Env.Free(m, fK)
	a = m.M
a0:
	cc = cb + -1
	if cc != 0 {
		ae = ae + 16
		cb = cc
		goto aZ
	}
aY:
	if b8 == 0 {
		goto a
	}
	m.Env.Free(m, b9)
	a = m.M
	goto a
J:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto a1
	}
	L = 1
z:
	h = m.Env.Malloc(m, int32(16))
	a = m.M
	if h == 0 {
		goto az
	}
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if fy != 0 {
		goto a2
	}
	if uint32(g) <= uint32(s) {
		goto j
	}
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(fz)
	ac = s
k:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
j:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV
	goto a
M:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	fw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = m.Env.Malloc(m, g)
	a = m.M
	if ab == 0 {
		goto ay
	}
	if g == 0 {
		L = ab
		goto z
	}
	base.MemoryCopy(m, ab, fw, g)
	L = ab
	goto z
a2:
	if s == 0 {
		goto a3
	}
	if uint32(g) <= uint32(s) {
		goto j
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(aR)
	if s == aR {
		ac = s
		goto k
	}
	base.MemoryCopy(m, L, L+(g-s), s)
	ac = s
	goto k
a3:
	if g == 0 {
		goto j
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bU)
	ac = bU
	goto k
aS:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = m.Env.Malloc(m, int32(16))
	a = m.M
	if bW == 0 {
		goto A
	}
	if A != fL {
		goto A
	}
	if f == 0 {
		goto aB
	}
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(fM)
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	if B == aU {
		goto a4
	}
	if uint32(A) < uint32(B) {
		goto a5
	}
	cd = B
a6:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = 1
	N = f
	O = ce
	af = ce
	bQ = bP
	cf = aU
a7:
	if af != -1 {
		goto a8
	}
	x = N
	y = O
	z = -1
	goto d
A:
	if f == 0 {
		goto aC
	}
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(fU)
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	if B != 0 {
		goto a9
	}
	ct = 1
	e7 = f + 16
	bL = f
	e8 = ct
	e9 = ct
	goto o
a4:
	cr = 1
	fb = f + 16
	bN = f
	fc = cr
	fd = cr
	goto m
a5:
	cd = A
	goto a6
a8:
	cg = cf + 1
	aV = O << 4
	aW = N
ba:
	if aV == 0 {
		H = N
		I = O
		J = af
		goto n
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aW+12))))
	if fQ != 1 {
		aV = aV + -16
		aW = aW + 16
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ch = -1
	if fP == ch {
		ci = ch
		aO = bQ
		goto bb
	}
	Fn3693(m, b+32, fO, fN)
	a = m.M
	fo = *(*int64)(unsafe.Add(a, uint32(b)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ci = fR
	aO = fo
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	Fn3694(m, b+20, l1, b+48, b+32)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cm == -1 {
		goto B
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if co == 0 {
		goto bc
	}
	ag = cn
	cp = co
bd:
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fS == 0 {
		goto be
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	m.Env.Free(m, fT)
	a = m.M
be:
	cq = cp + -1
	if cq != 0 {
		ag = ag + 16
		cp = cq
		goto bd
	}
bc:
	if cm == 0 {
		goto B
	}
	m.Env.Free(m, cn)
	a = m.M
B:
	if cg != cd {
		N = ck
		O = cl
		af = cj
		bQ = aO
		cf = cg
		goto a7
	}
	H = ck
	I = cl
	J = cj
	goto n
a9:
	if uint32(A) < uint32(B) {
		goto bf
	}
	cu = B
bg:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cv = 1
	P = f
	Q = cv
	ah = cv
	bR = bP
	cw = cs
bh:
	if ah != -1 {
		goto bi
	}
	x = P
	y = Q
	z = -1
	goto d
bf:
	cu = A
	goto bg
bi:
	cx = cw + 1
	aX = Q << 4
	aY = P
bj:
	if aX == 0 {
		Z = P
		aa = Q
		aM = ah
		goto p
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aY+12))))
	if fY != 1 {
		aX = aX + -16
		aY = aY + 16
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	cy = -1
	if fX == cy {
		cz = cy
		aP = bR
		goto bk
	}
	Fn3693(m, b+32, fW, fV)
	a = m.M
	fp = *(*int64)(unsafe.Add(a, uint32(b)+36))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cz = fZ
	aP = fp
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	Fn3694(m, b+20, l1, b+48, b+32)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cD == -1 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cF == 0 {
		goto bl
	}
	ai = cE
	cG = cF
bm:
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f0 == 0 {
		goto bn
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	m.Env.Free(m, f1)
	a = m.M
bn:
	cH = cG + -1
	if cH != 0 {
		ai = ai + 16
		cG = cH
		goto bm
	}
bl:
	if cD == 0 {
		goto C
	}
	m.Env.Free(m, cE)
	a = m.M
C:
	if cx != cu {
		P = cB
		Q = cC
		ah = cA
		bR = aP
		cw = cx
		goto bh
	}
	Z = cB
	aa = cC
	aM = cA
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
h:
	dd = am + 8
	if dd == G+cS {
		W = au
		goto u
	}
	a1 = au
	a2 = bc
	a3 = bd
	am = dd
	goto aE
aI:
	bb = m.G1
	gu = m.G0
	k = gu - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bb + 594460
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 63
	db = m.G2
	bS = 32
	dc = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(db+28)<<(uint(bS)%64) | base.I64_extend_i32_u(k+dc)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(db+dc)<<(uint(bS)%64) | base.I64_extend_i32_u(k)
	gv = m.G1
	Fn217(m, gv+3518, k+16, bb+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	ap = 1
	goto i
aH:
	c2 = int32(uint32(i) >> 12)
	c3 = c1&63 | -128
	if !(65535 < uint32(i)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(a4)
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(c3)
		gd = c2 | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gd)
		ap = 3
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(c3)
	ge = c2&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ge)
	gf = int32(uint32(i)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gf)
	ap = 4
	goto i
aJ:
	aq = 57344
	goto aK
e:
	if u != c5 {
		as = an
		goto D
	}
	ar = b + 20
	gm = m.G0
	C = gm - 16
	m.G0 = C
	a8 = 4
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	gn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c7 = c6 << 1
	if uint32(a8) < uint32(c7) {
		goto bo
	}
	a9 = a8
bp:
	Fn3691(m, C+a8, c6, gn, a9, 4, 16)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if gp != 1 {
		goto bq
	}
	gq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, gq, gr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	at = as + u<<4
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+12)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	c9 = u + c8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c9
	R = c9
	S = as
	T = as
	goto x
br:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = gt
	goto D
bo:
	a9 = c7
	goto bp
bq:
	gs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = gs
	m.G0 = C + 16
	goto br
aM:
	ba = aq
	goto aN
ar:
	V = m.Env.Malloc(m, int32(16))
	a = m.M
	if V == 0 {
		goto bs
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+12)) = uint8(bi)
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(V))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi
	if av == dm {
		goto a
	}
	dn = aw + av*28
bt:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gE == -1 {
		goto a
	}
	bj = dn + -28
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = gF << 4
	bl = gG
bu:
	if bk == 0 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bl+12))))
	if gH != 1 {
		bk = bk + -16
		bl = bl + 16
		goto bu
	}
	do = b + 32
	Fn3233(m, do, l1, bj)
	a = m.M
	Fn3694(m, b+48, l1, l0, do)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gI
	fs = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fs
	dp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dp == -1 {
		goto E
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr == 0 {
		goto bv
	}
	ay = dq
	ds = dr
bw:
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gJ == 0 {
		goto bx
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	m.Env.Free(m, gK)
	a = m.M
bx:
	dt = ds + -1
	if dt != 0 {
		ay = ay + 16
		ds = dt
		goto bw
	}
bv:
	if dp == 0 {
		goto E
	}
	m.Env.Free(m, dq)
	a = m.M
E:
	if aw == bj {
		goto a
	}
	dn = bj
	goto bt
as:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gS == -1 {
		goto b
	}
	if W == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dV = 4
	dW = W << (uint(dV) % 32)
	dX = dW + -16
	dY = (int32(uint32(dX)>>(uint(dV)%32)) + 1) & 3
	if dY == 0 {
		d3 = br
		goto by
	}
	dZ = dY << 4
	aB = br
bz:
	d0 = aB + 8
	gT = *(*int32)(unsafe.Add(a, uint32(d0)))
	if uint32(gT) <= uint32(c) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = c
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+12))) = uint8(gU)
bA:
	d1 = aB + 16
	d2 = dZ + -16
	if d2 != 0 {
		dZ = d2
		aB = d1
		goto bz
	}
	d3 = d1
by:
	if uint32(dX) < 48 {
		goto b
	}
	o = d3
bB:
	d4 = o + 8
	gV = *(*int32)(unsafe.Add(a, uint32(d4)))
	if uint32(gV) <= uint32(c) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = c
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(o+12))) = uint8(gW)
bC:
	d5 = o + 24
	gX = *(*int32)(unsafe.Add(a, uint32(d5)))
	if uint32(gX) <= uint32(c) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = c
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(o+28))) = uint8(gY)
bD:
	d6 = o + 40
	gZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if uint32(gZ) <= uint32(c) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = c
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+44))) = uint8(g0)
bE:
	d7 = o + 56
	g1 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if uint32(g1) <= uint32(c) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = c
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+60))) = uint8(g2)
bF:
	d8 = o + 64
	if d8 != br+dW {
		o = d8
		goto bB
	}
	goto b
ah:
	dF = (int32(uint32(az)>>4) + 1) & 3
	if dF == 0 {
		dL = l
		goto bG
	}
	dG = dF << 4
	aA = l
bH:
	dH = aA + 8
	gN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if gN == 0 {
		goto bI
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	*(*uint8)(unsafe.Add(a, uint32(aA+12))) = uint8(dI)
bI:
	dJ = aA + 16
	dK = dG + -16
	if dK != 0 {
		dG = dK
		aA = dJ
		goto bH
	}
	dL = dJ
bG:
	if uint32(az) < 48 {
		goto b
	}
	n = dL
bJ:
	dM = n + 8
	gO = *(*int32)(unsafe.Add(a, uint32(dM)))
	if gO == 0 {
		goto bK
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	*(*uint8)(unsafe.Add(a, uint32(n+12))) = uint8(dN)
bK:
	dO = n + 24
	gP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if gP == 0 {
		goto bL
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	*(*uint8)(unsafe.Add(a, uint32(n+28))) = uint8(dP)
bL:
	dQ = n + 40
	gQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if gQ == 0 {
		goto bM
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	*(*uint8)(unsafe.Add(a, uint32(n+44))) = uint8(dR)
bM:
	dS = n + 56
	gR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if gR == 0 {
		goto bN
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	*(*uint8)(unsafe.Add(a, uint32(n+60))) = uint8(dT)
bN:
	dU = n + 64
	if dU != dw {
		n = dU
		goto bJ
	}
	goto b
F:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if hh != 1 {
		goto bO
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if hi == -1 {
		goto c
	}
	if Y == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = Y << 4
	eu = p + et
	aJ = et + -16
	if d == 0 {
		goto bP
	}
	if aJ&16 != 0 {
		ex = p
		goto bQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ev) <= uint32(d) {
		goto bR
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bF
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(bF)
	if d == bF {
		goto bS
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p)+4))
	base.MemoryCopy(m, ew, ew+(ev-d), d)
bS:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
bR:
	if aJ == 0 {
		goto c
	}
	ex = p + 16
bQ:
	w = ex
bT:
	bG = w + 8
	ey = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(ey) <= uint32(d) {
		goto bU
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*uint8)(unsafe.Add(a, uint32(w+12))) = uint8(bH)
	if d == bH {
		goto bV
	}
	ez = *(*int32)(unsafe.Add(a, uint32(w+4)))
	base.MemoryCopy(m, ez, ez+(ey-d), d)
bV:
	*(*int32)(unsafe.Add(a, uint32(bG))) = d
bU:
	bI = w + 24
	eA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(eA) <= uint32(d) {
		goto bW
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	*(*uint8)(unsafe.Add(a, uint32(w+28))) = uint8(bJ)
	if d == bJ {
		goto bX
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w+20)))
	base.MemoryCopy(m, eB, eB+(eA-d), d)
bX:
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
bW:
	eC = w + 32
	if eC != eu {
		w = eC
		goto bT
	}
c:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hz
	fu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fu
	goto a
X:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	Y = es
	goto F
Z:
	hf = m.G1
	hg = m.G1
	Fn296(m, hg+76155, 43, hf+571780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
r:
	er = aD + 2
	if er == G+d9 {
		Y = bE
		goto F
	}
	bt = bE
	bu = ep
	bv = eq
	aD = er
	goto aa
bY:
	bE = bB
	ep = bC
	eq = bD
	goto r
G:
	if uint32(X&255) < uint32(ej) {
		X = X + 1
		D = bB
		bw = bC
		bx = bD
		goto ab
	}
	goto bY
s:
	m.Env.Free(m, aE)
	a = m.M
	bB = D
	bC = bw
	bD = bx
	goto G
ac:
	eo = 1
	Fn2746(m, eo, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aH = aG + D<<4
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+12)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	en = D + aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = en
	bB = en
	bC = aG
	bD = aG
	goto G
bZ:
	he = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aG = he
	goto t
ad:
	bA = em
	goto ae
af:
	hd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = hd
	m.G0 = E + 16
	goto bZ
bO:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ho == -1 {
		goto c
	}
	if Y == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eT = 4
	eU = Y << (uint(eT) % 32)
	eV = eU + -16
	eW = (int32(uint32(eV)>>(uint(eT)%32)) + 1) & 3
	if eW == 0 {
		e1 = bK
		goto b0
	}
	eX = eW << 4
	aL = bK
b1:
	eY = aL + 8
	hp = *(*int32)(unsafe.Add(a, uint32(eY)))
	if uint32(hp) <= uint32(d) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = d
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+12))) = uint8(hq)
b2:
	eZ = aL + 16
	e0 = eX + -16
	if e0 != 0 {
		eX = e0
		aL = eZ
		goto b1
	}
	e1 = eZ
b0:
	if uint32(eV) < 48 {
		goto c
	}
	r = e1
b3:
	e2 = r + 8
	hr = *(*int32)(unsafe.Add(a, uint32(e2)))
	if uint32(hr) <= uint32(d) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = d
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(r+12))) = uint8(hs)
b4:
	e3 = r + 24
	ht = *(*int32)(unsafe.Add(a, uint32(e3)))
	if uint32(ht) <= uint32(d) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = d
	hu = 0
	*(*uint8)(unsafe.Add(a, uint32(r+28))) = uint8(hu)
b5:
	e4 = r + 40
	hv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if uint32(hv) <= uint32(d) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = d
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(r+44))) = uint8(hw)
b6:
	e5 = r + 56
	hx = *(*int32)(unsafe.Add(a, uint32(e5)))
	if uint32(hx) <= uint32(d) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = d
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(r+60))) = uint8(hy)
b7:
	e6 = r + 64
	if e6 != bK+eU {
		r = e6
		goto b3
	}
	goto c
bP:
	eD = (int32(uint32(aJ)>>4) + 1) & 3
	if eD == 0 {
		eJ = p
		goto b8
	}
	eE = eD << 4
	aK = p
b9:
	eF = aK + 8
	hj = *(*int32)(unsafe.Add(a, uint32(eF)))
	if hj == 0 {
		goto ca
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	*(*uint8)(unsafe.Add(a, uint32(aK+12))) = uint8(eG)
ca:
	eH = aK + 16
	eI = eE + -16
	if eI != 0 {
		eE = eI
		aK = eH
		goto b9
	}
	eJ = eH
b8:
	if uint32(aJ) < 48 {
		goto c
	}
	q = eJ
cb:
	eK = q + 8
	hk = *(*int32)(unsafe.Add(a, uint32(eK)))
	if hk == 0 {
		goto cc
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL
	*(*uint8)(unsafe.Add(a, uint32(q+12))) = uint8(eL)
cc:
	eM = q + 24
	hl = *(*int32)(unsafe.Add(a, uint32(eM)))
	if hl == 0 {
		goto cd
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	*(*uint8)(unsafe.Add(a, uint32(q+28))) = uint8(eN)
cd:
	eO = q + 40
	hm = *(*int32)(unsafe.Add(a, uint32(eO)))
	if hm == 0 {
		goto ce
	}
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	*(*uint8)(unsafe.Add(a, uint32(q+44))) = uint8(eP)
ce:
	eQ = q + 56
	hn = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if hn == 0 {
		goto cf
	}
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	*(*uint8)(unsafe.Add(a, uint32(q+60))) = uint8(eR)
cf:
	eS = q + 64
	if eS != eu {
		q = eS
		goto cb
	}
	goto c
V:
	if aa == 0 {
		ff = Z
		fg = aM
		goto l
	}
	e7 = Z + aa<<4
	bL = Z
	e8 = aa
	e9 = aM
	goto o
}
func Fn3344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bL, kD, b6, cX, eO, eP, kE, eQ, kF, kG, eR, kH, kI, kJ, eS, eT int32
	var eU, cY, eV, eW, kK, kL, kM, B, b, eX, Z, e, b7, cZ, c, b8 int32
	var b9, bM, ca, cb, l, c0, f, eY, eZ, c1, kN, kO, aW, c2, e0, kP int32
	var e1, c3, kQ, kR, kS, kT, kU, e2, e3, c4, H, e4, C, aX, e5, e6 int32
	var kV, e7, bN, kW, e8, I, cc, kX, e9, cd, bO, kY, kZ, k0, fa, k1 int32
	var k2, fb, k3, aa, k4, k5, k6, fc, ab, k7, k8, bA, k9, bB, c5, aY int32
	var la, lb, fd, ac, lc, ld, j, le, lf, lg, lh, fe, ad, li, lj, lk int32
	var ll, lm, ln, ff, ae, lo, lp, lq, lr, ls, fg, lt, lu, lv, lw, lx int32
	var ly, lz, lA, fh, af, lB, lC, lD, lE, fi, lF, lG, lH, lI, lJ, lK int32
	var lL, lM, fj, ag, lN, lO, lP, lQ, lR, lS, fk, lT, lU, lV, lW, fl int32
	var lX, lY, lZ, l5, l6, l7, l8, l9, fm, ma, mb, mc, md, me, mf, mg int32
	var mh, mi, mj, D, c6, R, bP, ce, c7, fn, fo, mk, ml, mm, c8, fp int32
	var fq, mn, fr, mo, mp, mq, fs, mr, ms, aZ, mt, mu, mv, mw, ft, ah int32
	var mx, my, mz, mA, mB, mC, fu, ai, mD, mE, mF, fv, c9, fw, fx, cf int32
	var da, mG, db, mH, a0, dc, fy, dd, fz, mI, fA, de, df, mJ, mK, mL int32
	var mM, mN, bQ, fB, fC, fD, dg, fE, fF, cg, fG, dh, mO, fH, fI, ch int32
	var bR, J, fJ, fK, mP, ci, mQ, mR, di, mS, fL, fM, mT, mU, dj, mV int32
	var mW, a1, dk, fN, mX, fO, dl, mY, mZ, m0, m1, m2, fP, fQ, m3, m4 int32
	var fR, aj, m5, m6, fS, fT, fU, m7, ak, m8, m9, cj, na, p, nb, nc int32
	var nd, ne, nf, ng, nh, ni, nj, fV, al, nk, nl, nm, nn, fW, am, no int32
	var np, nq, nr, fX, an, ns, nt, nu, nv, fY, ao, nw, nx, h, fZ, f0 int32
	var f1, ny, nz, f2, ap, nA, nB, nC, nD, f3, aq, nE, nF, nG, nH, f4 int32
	var ar, bC, d, f5, f6, f7, y, bD, x, ck, bE, f8, cl, nI, S, nJ int32
	var nK, nL, f9, as, nM, nN, ga, dm, nO, gb, bF, nP, a2, a3, a4, nQ int32
	var cm, nR, q, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, dn, bS, n2 int32
	var gc, n3, bG, n4, a5, a6, a7, n5, n6, do, n7, n8, a8, dp, gd, n9 int32
	var ge, dq, oa, ob, oc, od, oe, gf, gg, dr, gh, ds, gi, gj, gk, of int32
	var dt, a9, og, oh, gl, K, cn, oi, gm, co, bT, oj, ok, ol, gn, om int32
	var on, gp, oo, T, op, oq, or, gq, at, os, ot, bH, ou, ba, du, bb int32
	var ov, k, ow, ox, oy, oz, oA, oB, oC, oD, gr, au, oE, oF, oG, oH int32
	var oI, gs, oJ, oK, oL, oM, oN, gt, oO, oP, oQ, oR, oS, oT, oU, oV int32
	var oW, oX, gu, oY, oZ, o0, o1, gv, o2, o3, o4, o5, o6, o7, o8, o9 int32
	var gw, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, E, dv, U, bU, cp int32
	var dw, gx, gy, pk, pl, pm, dx, gz, gA, pn, gB, po, pp, pq, gC, pr int32
	var ps, bc, pt, pu, pv, pw, gD, av, px, py, gE, dy, gF, pz, dz, pA int32
	var pB, bd, dA, gG, pC, gH, dB, pD, pE, pF, pG, pH, dC, gI, gJ, dD int32
	var gK, gL, cq, dE, pI, dF, pJ, be, dG, gM, dH, gN, pK, gO, dI, dJ int32
	var pL, pM, pN, pO, pP, bV, gP, gQ, gR, dK, gS, gT, cr, gU, dL, pQ int32
	var gV, gW, cs, bW, L, gX, gY, pR, ct, pS, pT, dM, pU, gZ, g0, pV int32
	var pW, dN, pX, pY, bf, dO, g1, pZ, g2, dP, p0, p1, p2, p3, p4, g3 int32
	var p5, p6, p7, p8, g4, aw, p9, qa, g5, g6, g7, qb, ax, qc, qd, cu int32
	var qe, r, qf, qg, qh, qi, qj, qk, ql, qm, qn, g8, ay, qo, qp, qq int32
	var qr, qs, qt, qu, g9, az, qv, qw, g, ha, hb, hc, qx, qy, hd, aA int32
	var qz, qA, qB, qC, he, aB, qD, qE, hf, qF, cv, qG, s, qH, qI, qJ int32
	var qK, qL, qM, qN, qO, qP, hg, aC, qQ, qR, hh, qS, qT, qU, hi, qV int32
	var hj, qW, qX, dQ, qY, qZ, bg, dR, hk, q0, hl, dS, q1, q2, q3, q4 int32
	var q5, hm, hn, dT, ho, dU, hp, hq, hr, q6, dV, bh, q7, q8, hs, N int32
	var cw, q9, ht, cx, bX, ra, rb, rc, hu, rd, re, hv, rf, V, rg, rh int32
	var ri, hw, aD, rj, rk, bI, rl, bi, dW, bj, rm, z, rn, ro, rp, rq int32
	var rr, rs, hx, aE, rt, ru, rv, rw, rx, hy, ry, rz, rA, rB, rC, hz int32
	var rD, rE, rF, rG, rH, rI, hA, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int32
	var rS, hB, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, F, dX, W, bY int32
	var cy, dY, hC, hD, r3, r4, r5, dZ, hE, hF, r6, hG, r7, r8, r9, hH int32
	var sa, sb, bk, sc, sd, se, sf, sg, sh, hI, aF, si, sj, hJ, d0, hK int32
	var sk, d1, sl, sm, bl, d2, hL, sn, hM, d3, so, sp, sq, sr, ss, d4 int32
	var hN, hO, d5, hP, hQ, cz, d6, st, d7, su, bm, d8, hR, d9, hS, sv int32
	var hT, ea, eb, sw, sx, sy, sz, sA, bZ, hU, hV, hW, ec, hX, hY, cA int32
	var hZ, ed, sB, h0, h1, cB, b0, O, h2, h3, sC, cC, sD, sE, ee, sF int32
	var h4, h5, sG, sH, ef, sI, sJ, bn, eg, h6, sK, h7, eh, sL, sM, sN int32
	var sO, sP, h8, sQ, sR, sS, sT, h9, aG, sU, sV, ia, ib, ic, sW, aH int32
	var sX, sY, cD, sZ, t, s0, s1, s2, s3, s4, s5, s6, s7, s8, id, aI int32
	var s9, ta, tb, tc, ie, aJ, td, te, n, ig, ih, ii, tf, tg, ij, aK int32
	var th, ti, tj, tk, ik, aL, tl, tm, il, tn, im, to, bJ, tp, bo, bp int32
	var bq, tq, tr, ei, ts, tt, br, ej, in, tu, io, ek, tv, tw, tx, ty int32
	var tz, ip, iq, el, ir, em, is, it, iu, tA, en, bs, tB, tC, iv, P int32
	var cE, tD, iw, cF, b1, tE, tF, tG, ix, tH, tI, iy, tJ, X, tK, tL int32
	var tM, iz, aM, tN, tO, bK, tP, bt, eo, bu, tQ, A, tR, tS, tT, tU int32
	var tV, tW, iA, aN, tX, tY, tZ, t0, t1, iB, t2, t3, t4, t5, t6, iC int32
	var t7, t8, t9, ua, ub, uc, iD, ud, ue, uf, ug, uh, ui, uj, uk, ul int32
	var um, iE, un, uo, up, uq, ur, us, ut, uu, uv, uw, G, ep, Y, b2 int32
	var cG, eq, iF, iG, ux, uy, uz, er, iH, iI, uA, iJ, uB, uC, uD, iK int32
	var uE, uF, bv, uG, uH, uI, uJ, uK, uL, iL, aO, uM, uN, iM, es, iN int32
	var uO, et, uP, uQ, bw, eu, iO, uR, iP, ev, uS, uT, uU, uV, uW, ew int32
	var iQ, iR, ex, iS, iT, cH, ey, uX, ez, uY, bx, eA, iU, eB, iV, uZ int32
	var iW, eC, eD, u0, u1, u2, u3, u4, b3, iX, iY, iZ, eE, i0, i1, cI int32
	var i2, eF, u5, i3, i4, cJ, b4, Q, i5, i6, u6, cK, u7, u8, eG, u9 int32
	var i7, i8, va, vb, eH, vc, vd, by, eI, i9, ve, ja, eJ, vf, vg, vh int32
	var vi, vj, jb, vk, vl, vm, vn, jc, aP, vo, vp, jd, je, jf, vq, aQ int32
	var vr, vs, cL, vt, u, vu, vv, vw, vx, vy, vz, vA, vB, vC, jg, aR int32
	var vD, vE, vF, vG, jh, aS, vH, vI, o, ji, jj, jk, vJ, vK, jl, aT int32
	var vL, vM, vN, vO, jm, aU, vP, vQ, jn, vR, jo, i, eK, b5, jp, eL int32
	var jq, jr, js, jt, ju, eM, jv, eN, jw, vS, jx, vT, vU, vV, vW, vX int32
	var vY, vZ, v0, v1, v2, jy, bz, v3, cM, v4, v, v5, v6, v7, v8, v9 int32
	var wa, wb, cN, wc, cO, wd, w, we, wf, wg, wh, wi, wj, wk, jz, wl int32
	var aV, wm int32
	var jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, cP, jL, jM, jN, jO int64
	var jP, jQ, jR, jS, jT, cQ, jU, jV, jW, jX, jY, jZ, j0, j1, cR, j2 int64
	var j3, j4, j5, j6, j7, cS, j8, j9, ka, kb, kc, kd, ke, kf, kg, cT int64
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, cU, kt, ku, kv int64
	var kw, kx, ky, wn, wo, wp, wq, wr, ws, cV, kz, kA, cW, kB, kC int64
	bL = 0
	kD = m.G0
	b6 = kD - 272
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bL
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(eO) < uint32(cX) {
		bz = b6
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if eP == -1 {
		goto af
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch kE {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	eT = eQ
	eU = base.B2i32(eQ == kF)
ai:
	cY = 1
	eV = 0
	eW = base.B2i32(l1&255 != 2) & base.B2i32(l1&cY == eV)
	kK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	B = l0
	b = l2
	eX = eV
	Z = l4
	e = b6
	b7 = cX
	cZ = eO
	c = eP
	b8 = eT
	b9 = eU
	bM = eW
	ca = eW ^ cY
	cb = kK
	l = kL
	c0 = kM & cY
	f = cX
aj:
	if eX == 0 {
		goto ak
	}
	eY = 0
	if bM|base.B2i32(cb == eY) == eY {
		goto s
	}
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(b)))
	if c1 != kN {
		goto u
	}
	kO = m.G0
	aW = kO - 16
	m.G0 = aW
	c2 = 4
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = e0 << 1
	if uint32(c2) < uint32(e1) {
		goto al
	}
	c3 = c2
am:
	Fn3157(m, aW+c2, e0, kP, c3, 4, 12)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if kQ != 1 {
		goto an
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, kR, kS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	jz = m.G1
	wl = m.G0
	aV = wl - 32
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = jz + 207579
	wm = 1
	*(*uint16)(unsafe.Add(a, uint32(aV)+28)) = uint16(wm)
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = jz + 530280
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = aV + 12
	Fn2771(m, aV+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cN = 0
	wc = m.G1
	cO = wc + 531272
	wd = m.G0
	w = wd - 32
	m.G0 = w
	if uint32(bC) < uint32(cN) {
		goto ap
	}
	if uint32(bC) < uint32(ar) {
		goto aq
	}
	we = m.G2
	cW = base.I64_extend_i32_u(we+32) << 32
	if uint32(cN) <= uint32(ar) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cW | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cW | base.I64_extend_i32_u(w+8)
	wf = m.G1
	Fn217(m, wf+1206, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	v3 = m.G1
	cM = v3 + 531192
	v4 = m.G0
	v = v4 - 32
	m.G0 = v
	if uint32(bJ) < uint32(bo) {
		goto as
	}
	if uint32(bJ) < uint32(bq) {
		goto at
	}
	v5 = m.G2
	cV = base.I64_extend_i32_u(v5+32) << 32
	if uint32(bo) <= uint32(bq) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bq
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cV | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cV | base.I64_extend_i32_u(v+8)
	v6 = m.G1
	Fn217(m, v6+1206, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = bz + 272
	return
w:
	eT = eS
	eU = 1
	goto ai
ah:
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(kH) <= uint32(eR) {
		bz = b6
		goto j
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI+eR<<2)))
	eS = kJ
	goto w
ag:
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	eS = kG
	goto w
av:
	bz = b5
	goto j
s:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+354)))
	if nG != 1 {
		f4 = 0
		goto aw
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+355)))
	f4 = nH
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bC) < uint32(ar) {
		goto ao
	}
	d = f + 1
	if ar == 0 {
		jo = B
		i = b
		eK = Z
		b5 = e
		jp = b7
		eL = cZ
		jq = c
		jr = b8
		js = b9
		jt = bM
		ju = ca
		eM = cb
		jv = l
		eN = c0
		jw = d
		goto ax
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f6 = 2
	f7 = f5 + ar<<(uint(f6)%32)
	y = l + d
	bD = f + f6
	x = l + f
	ck = f5
x:
	bE = *(*int32)(unsafe.Add(a, uint32(ck)))
	f8 = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(f8) <= uint32(bE) {
		goto ay
	}
	cl = ck + 4
	nI = *(*int32)(unsafe.Add(a, uint32(B)+332))
	S = nI + bE*20
	nJ = *(*int32)(unsafe.Add(a, uint32(S)))
	switch nJ {
	default:
	case 1:
		goto az
	case 2:
		goto aA
	case 3, 4, 5, 6, 7:
		goto i
	case 8:
		goto aB
	}
	if uint32(f) < uint32(c) {
		goto aC
	}
i:
	if cl != f7 {
		ck = cl
		goto x
	}
aD:
	vR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jo = B
	i = b
	eK = Z
	b5 = e
	jp = b7
	eL = cZ
	jq = c
	jr = b8
	js = b9
	jt = bM
	ju = ca
	eM = vR
	jv = l
	eN = c0
	jw = d
ax:
	vS = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eM == vS {
		bz = b5
		goto j
	}
	if eN != 0 {
		bz = b5
		goto j
	}
	wn = *(*int64)(unsafe.Add(a, uint32(i)+12))
	wo = *(*int64)(unsafe.Add(a, uint32(i)+60))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = wo
	*(*int64)(unsafe.Add(a, uint32(i)+60)) = wn
	wp = *(*int64)(unsafe.Add(a, uint32(i)+20))
	wq = *(*int64)(unsafe.Add(a, uint32(i)+68))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = wq
	*(*int64)(unsafe.Add(a, uint32(i)+68)) = wp
	wr = *(*int64)(unsafe.Add(a, uint32(i)+28))
	ws = *(*int64)(unsafe.Add(a, uint32(i)+76))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = ws
	*(*int64)(unsafe.Add(a, uint32(i)+76)) = wr
	jx = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = jx
	vT = *(*int32)(unsafe.Add(a, uint32(i)+88))
	vU = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = vU
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = vT
	vV = *(*int32)(unsafe.Add(a, uint32(i)+92))
	vW = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = vW
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = vV
	vX = *(*int32)(unsafe.Add(a, uint32(i)+96))
	vY = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = vY
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = vX
	vZ = *(*int32)(unsafe.Add(a, uint32(i)+100))
	v0 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = v0
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = vZ
	v1 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	v2 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = v2
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v1
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = jy
	if base.B2i32(f == eL) == jy {
		B = jo
		b = i
		eX = jx
		Z = eK
		e = b5
		b7 = jp
		cZ = eL
		c = jq
		b8 = jr
		b9 = js
		bM = jt
		ca = ju
		cb = eM
		l = jv
		c0 = eN
		f = jw
		goto aj
	}
	goto av
ak:
	eZ = b9 & base.B2i32(uint32(b7) < uint32(f))
	if cb == 0 {
		goto aE
	}
	if (ca|eZ)&1 == 0 {
		goto t
	}
	bz = e
	goto j
aE:
	if eZ != 0 {
		bz = e
		goto j
	}
	goto t
u:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e2 = kU + c1*12
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = b8
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	c4 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	if c4 == e3 {
		goto s
	}
	H = l + f
	e4 = -1
	C = f + e4
	aX = l + C
	e5 = c4
aF:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = kV + e6*12
	bN = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(e7)))
	if kW == 1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bN
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(e8) <= uint32(bN) {
		f0 = e8
		f1 = bN
		goto y
	}
	I = bN
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e9 = I << 2
	cd = *(*int32)(unsafe.Add(a, uint32(kX+e9)))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bO) <= uint32(cd) {
		goto aI
	}
	if uint32(cc) <= uint32(cd) {
		goto aJ
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+cd<<2)))
	if kZ == I {
		goto c
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO
	if uint32(cc) <= uint32(bO) {
		goto aK
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k0+bO<<2))) = I
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(fa) <= uint32(I) {
		goto aL
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(k1+e9))) = bO
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k2 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(fb) <= uint32(I) {
		goto aM
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(B)+332))
	aa = k3 + I*20
	k4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch k4 {
	default:
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bB = k9 * I
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = bB + c5
	if uint32(aY) < uint32(bB) {
		goto z
	}
	if uint32(bA) < uint32(aY) {
		goto z
	}
	if c5 == 0 {
		goto c
	}
	la = m.G1
	lb = m.G0
	fd = 32
	ac = lb - fd
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c5
	lc = m.G2
	jB = base.I64_extend_i32_u(lc+fd) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = jB | base.I64_extend_i32_u(ac+12)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = jB | base.I64_extend_i32_u(ac+8)
	ld = m.G1
	Fn217(m, ld+32925, ac+16, la+530312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	goto u
al:
	c3 = e1
	goto am
an:
	kT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kT
	m.G0 = aW + 16
	goto aR
aG:
	nC = m.G1
	nD = m.G0
	f3 = 32
	aq = nD - f3
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bN
	nE = m.G2
	jS = base.I64_extend_i32_u(nE+f3) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = jS | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = jS | base.I64_extend_i32_u(aq+12)
	nF = m.G1
	Fn217(m, nF+1375, aq+16, nC+530264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ny = m.G1
	nz = m.G0
	f2 = 32
	ap = nz - f2
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = f0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = f1
	nA = m.G2
	jR = base.I64_extend_i32_u(nA+f2) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = jR | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = jR | base.I64_extend_i32_u(ap+12)
	nB = m.G1
	Fn217(m, nB+1375, ap+16, ny+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto aS
aT:
	f0 = fZ
	f1 = h
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(h) < uint32(fZ) {
		I = h
		goto aH
	}
	goto aT
aL:
	nu = m.G1
	nv = m.G0
	fY = 32
	ao = nv - fY
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = fa
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	nw = m.G2
	jQ = base.I64_extend_i32_u(nw+fY) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = jQ | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = jQ | base.I64_extend_i32_u(ao+12)
	nx = m.G1
	Fn217(m, nx+1375, ao+16, nu+531304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	nq = m.G1
	nr = m.G0
	fX = 32
	an = nr - fX
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = C
	ns = m.G2
	jP = base.I64_extend_i32_u(ns+fX) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = jP | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = jP | base.I64_extend_i32_u(an+12)
	nt = m.G1
	Fn217(m, nt+1375, an+16, nq+529144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	nm = m.G1
	nn = m.G0
	fW = 32
	am = nn - fW
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = C
	no = m.G2
	jO = base.I64_extend_i32_u(no+fW) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = jO | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = jO | base.I64_extend_i32_u(am+12)
	np = m.G1
	Fn217(m, np+1375, am+16, nm+529096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ni = m.G1
	nj = m.G0
	fV = 32
	al = nj - fV
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = C
	nk = m.G2
	jN = base.I64_extend_i32_u(nk+fV) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = jN | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = jN | base.I64_extend_i32_u(al+12)
	nl = m.G1
	Fn217(m, nl+1375, al+16, ni+529112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m9 = m.G1
	cj = m9 + 531192
	na = m.G0
	p = na - 32
	m.G0 = p
	if uint32(bA) < uint32(bB) {
		goto aX
	}
	if uint32(bA) < uint32(aY) {
		goto aY
	}
	nb = m.G2
	cP = base.I64_extend_i32_u(nb+32) << 32
	if uint32(bB) <= uint32(aY) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aY
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cP | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cP | base.I64_extend_i32_u(p+8)
	nc = m.G1
	Fn217(m, nc+1206, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cc
	fS = m.G2
	jJ = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(fS+359)<<(uint(jJ)%64) | base.I64_extend_i32_u(e+4)
	jK = base.I64_extend_i32_u(fS+39) << (uint(jJ) % 64)
	fT = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = jK | base.I64_extend_i32_u(e+fT)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = jK | base.I64_extend_i32_u(e+8)
	fU = m.G1
	m7 = m.G0
	ak = m7 - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = fU + 1936
	m8 = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(m8)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = fU + 531288
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + fT
	Fn2771(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m3 = m.G1
	m4 = m.G0
	fR = 32
	aj = m4 - fR
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cd
	m5 = m.G2
	jI = base.I64_extend_i32_u(m5+fR) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = jI | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = jI | base.I64_extend_i32_u(aj+12)
	m6 = m.G1
	Fn217(m, m6+1375, aj+16, m3+531352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fQ != 0 {
		e5 = fQ
		goto aF
	}
	goto s
a0:
	if f == 0 {
		h = j
		goto b
	}
	goto c
aP:
	mT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(b)))
	if dj != mV {
		goto A
	}
	mW = m.G0
	a1 = mW - 16
	m.G0 = a1
	dk = 4
	fN = *(*int32)(unsafe.Add(a, uint32(b)))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fO = fN << 1
	if uint32(dk) < uint32(fO) {
		goto a1
	}
	dl = dk
a2:
	Fn3157(m, a1+dk, fN, mX, dl, 4, 12)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if mY != 1 {
		goto a3
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, mZ, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fv = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if fv == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(c9)))
	fx = 2
	cf = fv << (uint(fx) % 32)
	da = int32(uint32(cf+-4) >> (uint(fx) % 32))
	mG = *(*int32)(unsafe.Add(a, uint32(b)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(da) <= uint32(mG-db) {
		bQ = db
		goto B
	}
	mH = m.G0
	a0 = mH - 16
	m.G0 = a0
	dc = da + db
	if uint32(da) <= uint32(dc) {
		goto a4
	}
	fy = 0
	Fn257(m, fy, fy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	mF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	h = mF
	goto b
aN:
	j = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	le = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	switch base.I32_ctz(le) {
	default:
		goto a0
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	case 6:
		goto ba
	case 7:
		goto bb
	case 8:
		goto bc
	case 9:
		goto bd
	case 10:
		goto be
	case 11:
		goto bf
	case 12:
		goto bg
	case 13:
		goto bh
	case 14:
		goto bi
	case 15:
		goto bj
	case 16:
		goto bk
	case 17:
		goto bl
	}
aM:
	k5 = m.G1
	k6 = m.G0
	fc = 32
	ab = k6 - fc
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	k7 = m.G2
	jA = base.I64_extend_i32_u(k7+fc) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = jA | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = jA | base.I64_extend_i32_u(ab+12)
	k8 = m.G1
	Fn217(m, k8+1375, ab+16, k5+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if fg&1 == 0 {
		goto c
	}
	h = j
	goto b
a7:
	if f == c {
		h = j
		goto b
	}
	if uint32(c) <= uint32(f) {
		goto bn
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if mz == mA {
		h = j
		goto b
	}
	goto c
a6:
	if f == 0 {
		h = j
		goto b
	}
	if uint32(c) <= uint32(C) {
		goto bo
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if mt == mu {
		h = j
		goto b
	}
	goto c
bl:
	mj = m.G0
	D = mj - 32
	m.G0 = D
	if uint32(c) <= uint32(f) {
		goto o
	}
	c6 = l + f
	R = int32(*(*int8)(unsafe.Add(a, uint32(c6))))
	if R <= -1 {
		goto bp
	}
	fs = R & 255
bq:
	mr = Fn3155(m, fs)
	a = m.M
	aZ = mr&255 ^ 1
k:
	m.G0 = D + 32
	if aZ&255 != 0 {
		h = j
		goto b
	}
	goto c
bk:
	mi = Fn3151(m, l, c, f)
	a = m.M
	if mi&255 != 0 {
		h = j
		goto b
	}
	goto c
bj:
	if uint32(c) <= uint32(f) {
		h = j
		goto b
	}
	mf = m.G1
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(mf+206968+mg))))
	if mh == 0 {
		h = j
		goto b
	}
	goto c
bi:
	if f == 0 {
		h = j
		goto b
	}
	if uint32(c) <= uint32(C) {
		goto aU
	}
	mc = m.G1
	md = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(mc+206968+md))))
	if me == 0 {
		h = j
		goto b
	}
	goto c
bh:
	mb = Fn3150(m, l, c, f)
	a = m.M
	if mb&255 != 0 {
		h = j
		goto b
	}
	goto c
bg:
	ma = Fn3149(m, l, c, f)
	a = m.M
	if ma&255 != 0 {
		h = j
		goto b
	}
	goto c
bf:
	if f == 0 {
		goto c
	}
	if uint32(c) <= uint32(C) {
		goto aV
	}
	lZ = m.G1
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(lZ+206968+l5))))
	if uint32(c) <= uint32(f) {
		fm = 1
		goto br
	}
	l7 = m.G1
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l7+206968+l8))))
	fm = l9 ^ 1
br:
	if l6&1 == 0 {
		goto c
	}
	if fm&1 != 0 {
		h = j
		goto b
	}
	goto c
be:
	if f != 0 {
		goto bs
	}
	if c == 0 {
		goto c
	}
	lR = m.G1
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	fk = e + 16
	base.MemoryCopy(m, fk, lR+206968, int32(256))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS+fk))))
	if lT != 0 {
		h = j
		goto b
	}
	goto c
bd:
	lQ = Fn3148(m, l, c, f)
	a = m.M
	if lQ&255 != 0 {
		h = j
		goto b
	}
	goto c
bc:
	lP = Fn3147(m, l, c, f)
	a = m.M
	if lP&255 != 0 {
		h = j
		goto b
	}
	goto c
bb:
	if f == 0 {
		goto bt
	}
	if uint32(c) <= uint32(C) {
		goto bu
	}
	lD = m.G1
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(lD+206968+lE))))
	if uint32(c) <= uint32(f) {
		goto bv
	}
	lF = m.G1
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lF+206968+lG))))
	if fi&255 == lH {
		h = j
		goto b
	}
	goto c
ba:
	if f == 0 {
		goto bw
	}
	if uint32(c) <= uint32(C) {
		goto bx
	}
	lr = m.G1
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(lr+206968+ls))))
	if uint32(c) <= uint32(f) {
		goto bm
	}
	lt = m.G1
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lt+206968+lu))))
	if fg&255 != lv {
		h = j
		goto b
	}
	goto c
a9:
	if f == c {
		h = j
		goto b
	}
	if uint32(c) <= uint32(f) {
		goto by
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch ll + -10 {
	case 0:
		goto bz
	default:
		goto c
	case 3:
		h = j
		goto b
	}
a8:
	if f == 0 {
		h = j
		goto b
	}
	if uint32(c) <= uint32(C) {
		goto bA
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch lf + -10 {
	case 0:
		h = j
		goto b
	default:
		goto c
	case 3:
		goto bB
	}
a5:
	if f == c {
		h = j
		goto b
	}
	goto c
bB:
	if uint32(c) <= uint32(f) {
		h = j
		goto b
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if lk != 10 {
		h = j
		goto b
	}
	goto c
bA:
	lg = m.G1
	lh = m.G0
	fe = 32
	ad = lh - fe
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = C
	li = m.G2
	jC = base.I64_extend_i32_u(li+fe) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = jC | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = jC | base.I64_extend_i32_u(ad+12)
	lj = m.G1
	Fn217(m, lj+1375, ad+16, lg+529016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if f == 0 {
		h = j
		goto b
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(H+e4))))
	if lq != 13 {
		h = j
		goto b
	}
	goto c
by:
	lm = m.G1
	ln = m.G0
	ff = 32
	ae = ln - ff
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = f
	lo = m.G2
	jD = base.I64_extend_i32_u(lo+ff) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = jD | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = jD | base.I64_extend_i32_u(ae+12)
	lp = m.G1
	Fn217(m, lp+1375, ae+16, lm+529000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	lz = m.G1
	lA = m.G0
	fh = 32
	af = lA - fh
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	lB = m.G2
	jE = base.I64_extend_i32_u(lB+fh) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = jE | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = jE | base.I64_extend_i32_u(af+12)
	lC = m.G1
	Fn217(m, lC+1375, af+16, lz+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	if uint32(c) <= uint32(f) {
		goto c
	}
	lw = m.G1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lw+206968+lx))))
	if ly != 0 {
		h = j
		goto b
	}
	goto c
bv:
	if fi&1 == 0 {
		h = j
		goto b
	}
	goto c
bu:
	lL = m.G1
	lM = m.G0
	fj = 32
	ag = lM - fj
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = C
	lN = m.G2
	jF = base.I64_extend_i32_u(lN+fj) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = jF | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = jF | base.I64_extend_i32_u(ag+12)
	lO = m.G1
	Fn217(m, lO+1375, ag+16, lL+529032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if uint32(c) <= uint32(f) {
		h = j
		goto b
	}
	lI = m.G1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lI+206968+lJ))))
	if lK == 0 {
		h = j
		goto b
	}
	goto c
bs:
	if uint32(c) <= uint32(C) {
		goto aW
	}
	if uint32(c) <= uint32(f) {
		goto c
	}
	lU = m.G1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fl = lU + 206968
	base.MemoryCopy(m, e+16, fl, int32(256))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(fl+lW))))
	if lX != 0 {
		goto c
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(e+16+lV))))
	if lY&1 != 0 {
		h = j
		goto b
	}
	goto c
o:
	aZ = 1
	goto k
bC:
	ms = m.G1
	Fn247(m, ms+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	bP = 0
	if uint32(R) < 4294967232 {
		aZ = bP
		goto k
	}
	ce = c - f
	if 4294967264 <= uint32(R) {
		goto bD
	}
	c7 = 2
bE:
	if uint32(c7) <= uint32(ce) {
		fo = c7
		goto C
	}
	aZ = bP
	goto k
C:
	Fn459(m, D+12, c6, fo)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if mk != 0 {
		aZ = bP
		goto k
	}
	ml = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ml == 0 {
		goto bF
	}
	if 4294967264 <= uint32(R) {
		goto bG
	}
	c8 = 2
bH:
	if uint32(c8) <= uint32(ce) {
		fq = c8
		goto D
	}
	goto o
bI:
	if 4294967287 < uint32(R) {
		aZ = bP
		goto k
	}
	fn = 4
	if uint32(ce) < uint32(fn) {
		aZ = bP
		goto k
	}
	fo = fn
	goto C
bD:
	if 4294967280 <= uint32(R) {
		goto bI
	}
	c7 = 3
	goto bE
D:
	Fn459(m, D+12, c6, fq)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if mn != 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	mo = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = fr + mo
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = fr
	Fn3156(m, D, D+24)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(D)))
	if mp != 1 {
		goto bC
	}
	mq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fs = mq
	goto bq
bJ:
	if 4294967287 < uint32(R) {
		goto o
	}
	fp = 4
	if uint32(ce) < uint32(fp) {
		goto o
	}
	fq = fp
	goto D
bG:
	if 4294967280 <= uint32(R) {
		goto bJ
	}
	c8 = 3
	goto bH
bF:
	mm = m.G1
	Fn247(m, mm+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	mv = m.G1
	mw = m.G0
	ft = 32
	ah = mw - ft
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	mx = m.G2
	jG = base.I64_extend_i32_u(mx+ft) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = jG | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = jG | base.I64_extend_i32_u(ah+12)
	my = m.G1
	Fn217(m, my+1375, ah+16, mv+529064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	mB = m.G1
	mC = m.G0
	fu = 32
	ai = mC - fu
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = f
	mD = m.G2
	jH = base.I64_extend_i32_u(mD+fu) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = jH | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = jH | base.I64_extend_i32_u(ai+12)
	mE = m.G1
	Fn217(m, mE+1375, ai+16, mB+529080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if cf != 4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	h = fw
	goto b
bL:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = mN
	goto B
a4:
	dd = 4
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fA = fz << 1
	if uint32(dc) < uint32(fA) {
		goto bM
	}
	de = dc
bN:
	if uint32(de) < uint32(dd) {
		goto bO
	}
	df = de
bP:
	Fn3157(m, a0+dd, fz, mI, df, 4, 12)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if mJ != 1 {
		goto bQ
	}
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, mK, mL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	de = fA
	goto bN
bO:
	df = dd
	goto bP
bQ:
	mM = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mM
	m.G0 = a0 + 16
	goto bL
bK:
	fB = c9 + cf
	fC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fD = cf + -8
	dg = (int32(uint32(fD)>>2) + 1) & 3
	if dg != 0 {
		goto bR
	}
	fI = fB
	ch = bQ
bS:
	if uint32(fD) < 12 {
		fM = ch
		goto bT
	}
	bR = fI
	J = fC + ch*12
	fJ = ch
bU:
	fK = 4
	mP = *(*int32)(unsafe.Add(a, uint32(bR+-4)))
	*(*int32)(unsafe.Add(a, uint32(J+fK))) = mP
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	mQ = *(*int32)(unsafe.Add(a, uint32(bR+-8)))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = mQ
	*(*int32)(unsafe.Add(a, uint32(J+12))) = ci
	mR = *(*int32)(unsafe.Add(a, uint32(bR+-12)))
	*(*int32)(unsafe.Add(a, uint32(J+28))) = mR
	*(*int32)(unsafe.Add(a, uint32(J+24))) = ci
	di = bR + -16
	mS = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(J+40))) = mS
	*(*int32)(unsafe.Add(a, uint32(J+36))) = ci
	fL = fJ + fK
	if di != c9+4 {
		bR = di
		J = J + 48
		fJ = fL
		goto bU
	}
	fM = fL
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM
	h = fw
	goto b
bR:
	fE = 12
	fF = fB
	cg = fC + bQ*fE
	fG = dg * fE
bV:
	dh = fF + -4
	mO = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = mO
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	fH = fG + -12
	if fH != 0 {
		fF = dh
		cg = cg + 12
		fG = fH
		goto bV
	}
	fI = dh
	ch = bQ + dg
	goto bS
A:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fP = m2 + dj*12
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = mT
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj + 1
	h = mU
	goto b
a1:
	dl = fO
	goto a2
a3:
	m1 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m1
	m.G0 = a1 + 16
	goto A
aZ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bA
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cP | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cP | base.I64_extend_i32_u(p+8)
	nh = m.G1
	Fn217(m, nh+1881, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bA
	nf = m.G2
	jM = base.I64_extend_i32_u(nf+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jM | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jM | base.I64_extend_i32_u(p+8)
	ng = m.G1
	Fn217(m, ng+1881, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bA
	nd = m.G2
	jL = base.I64_extend_i32_u(nd+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jL | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jL | base.I64_extend_i32_u(p+8)
	ne = m.G1
	Fn217(m, ne+1824, p+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(im) < uint32(tn) {
		goto i
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if uint32(to) < uint32(im) {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	tp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bo = tp * bE
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = bo + bp
	if uint32(bq) < uint32(bo) {
		goto v
	}
	if uint32(bJ) < uint32(bq) {
		goto v
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ts = *(*int32)(unsafe.Add(a, uint32(b)))
	if ei != ts {
		goto E
	}
	tt = m.G0
	br = tt - 16
	m.G0 = br
	ej = 4
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	tu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	io = in << 1
	if uint32(ej) < uint32(io) {
		goto bW
	}
	ek = ej
bX:
	Fn3157(m, br+ej, in, tu, ek, 4, 12)
	a = m.M
	tv = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if tv != 1 {
		goto bY
	}
	tw = *(*int32)(unsafe.Add(a, uint32(br)+8))
	tx = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn257(m, tw, tx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(b)))
	if dQ != qY {
		goto F
	}
	qZ = m.G0
	bg = qZ - 16
	m.G0 = bg
	dR = 4
	hk = *(*int32)(unsafe.Add(a, uint32(b)))
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hl = hk << 1
	if uint32(dR) < uint32(hl) {
		goto b0
	}
	dS = dR
b1:
	Fn3157(m, bg+dR, hk, q0, dS, 4, 12)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if q1 != 1 {
		goto b2
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn257(m, q2, q3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	hh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if f4&1 == 0 {
		goto G
	}
	if uint32(c) <= uint32(f) {
		goto b3
	}
	qS = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if qS <= -65 {
		goto i
	}
G:
	qT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(qT) <= uint32(hh) {
		goto H
	}
	qU = *(*int32)(unsafe.Add(a, uint32(Z)))
	hi = qU + hh
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if qV != 0 {
		goto H
	}
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(hj)
	qW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = qW + hj
H:
	if bM&base.B2i32(cl != f7) != 0 {
		ck = cl
		goto x
	}
	goto aD
b4:
	qO = m.G1
	qP = m.G0
	hg = 32
	aC = qP - hg
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dm
	qQ = m.G2
	ka = base.I64_extend_i32_u(qQ+hg) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = ka | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = ka | base.I64_extend_i32_u(aC+12)
	qR = m.G1
	Fn217(m, qR+1375, aC+16, qO+530712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if uint32(c) <= uint32(f) {
		goto i
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dn = n0 << 3
	bS = nZ + 5
b5:
	if dn == 0 {
		goto i
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(bS+-1))))
	gc = n1 & 255
	if uint32(gc) < uint32(n2) {
		goto i
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if uint32(n3) < uint32(gc) {
		dn = dn + -8
		bS = bS + 8
		goto b5
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = n4 * bE
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = a5 + a6
	if uint32(a7) < uint32(a5) {
		goto I
	}
	if uint32(bG) < uint32(a7) {
		goto I
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(bS+-5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	do = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if do != n7 {
		goto J
	}
	n8 = m.G0
	a8 = n8 - 16
	m.G0 = a8
	dp = 4
	gd = *(*int32)(unsafe.Add(a, uint32(b)))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = gd << 1
	if uint32(dp) < uint32(ge) {
		goto b6
	}
	dq = dp
b7:
	Fn3157(m, a8+dp, gd, n9, dq, 4, 12)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if oa != 1 {
		goto b8
	}
	ob = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, ob, oc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if uint32(c) <= uint32(f) {
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(S+8)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(ga) <= uint32(dm) {
		goto b4
	}
	nO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(nO+dm<<2)))
	if gb == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2 = nP * bE
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = a2 + a3
	if uint32(a4) < uint32(a2) {
		goto b9
	}
	if uint32(a4) <= uint32(bF) {
		goto bZ
	}
b9:
	nQ = m.G1
	cm = nQ + 531192
	nR = m.G0
	q = nR - 32
	m.G0 = q
	if uint32(bF) < uint32(a2) {
		goto ca
	}
	if uint32(bF) < uint32(a4) {
		goto cb
	}
	nS = m.G2
	cQ = base.I64_extend_i32_u(nS+32) << 32
	if uint32(a2) <= uint32(a4) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cQ | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cQ | base.I64_extend_i32_u(q+8)
	nT = m.G1
	Fn217(m, nT+1206, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	nK = m.G1
	nL = m.G0
	f9 = 32
	as = nL - f9
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bE
	nM = m.G2
	jT = base.I64_extend_i32_u(nM+f9) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = jT | base.I64_extend_i32_u(as+8)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = jT | base.I64_extend_i32_u(as+12)
	nN = m.G1
	Fn217(m, nN+1375, as+16, nK+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cQ | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cQ | base.I64_extend_i32_u(q+8)
	nY = m.G1
	Fn217(m, nY+1881, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bF
	nW = m.G2
	jV = base.I64_extend_i32_u(nW+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jV | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jV | base.I64_extend_i32_u(q+8)
	nX = m.G1
	Fn217(m, nX+1881, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bF
	nU = m.G2
	jU = base.I64_extend_i32_u(nU+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jU | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jU | base.I64_extend_i32_u(q+8)
	nV = m.G1
	Fn217(m, nV+1824, q+16, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qF = m.G1
	cv = qF + 531192
	qG = m.G0
	s = qG - 32
	m.G0 = s
	if uint32(bG) < uint32(a5) {
		goto cd
	}
	if uint32(bG) < uint32(a7) {
		goto ce
	}
	qH = m.G2
	cS = base.I64_extend_i32_u(qH+32) << 32
	if uint32(a5) <= uint32(a7) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a7
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cS | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cS | base.I64_extend_i32_u(s+8)
	qI = m.G1
	Fn217(m, qI+1206, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = oe + do*12
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = n5
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	dr = do + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dr
	if dr == gg {
		goto i
	}
	gh = 2
	ds = n6 + a5<<(uint(gh)%32)
	gi = a6 << (uint(gh) % 32)
	gj = dr
cg:
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gk
	of = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = of + gk*12
	a9 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	og = *(*int32)(unsafe.Add(a, uint32(dt)))
	if og != 1 {
		goto ch
	}
	if uint32(a6) <= uint32(a9) {
		goto ci
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	*(*int32)(unsafe.Add(a, uint32(ds+a9<<2))) = oh
d:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hf != 0 {
		gj = hf
		goto cg
	}
	goto i
b6:
	dq = ge
	goto b7
b8:
	od = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = od
	m.G0 = a8 + 16
	goto J
ci:
	qB = m.G1
	qC = m.G0
	he = 32
	aB = qC - he
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = a9
	qD = m.G2
	j7 = base.I64_extend_i32_u(qD+he) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = j7 | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = j7 | base.I64_extend_i32_u(aB+12)
	qE = m.G1
	Fn217(m, qE+1375, aB+16, qB+530264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	gl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(gl) <= uint32(a9) {
		hb = gl
		hc = a9
		goto K
	}
	K = a9
cj:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gm = K << 2
	co = *(*int32)(unsafe.Add(a, uint32(oi+gm)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(bT) <= uint32(co) {
		goto ck
	}
	if uint32(cn) <= uint32(co) {
		goto cl
	}
	oj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ok = *(*int32)(unsafe.Add(a, uint32(oj+co<<2)))
	if ok == K {
		goto d
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bT
	if uint32(cn) <= uint32(bT) {
		goto cm
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ol+bT<<2))) = K
	gn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(gn) <= uint32(K) {
		goto cn
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(om+gm))) = bT
	on = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = on + 1
	gp = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(gp) <= uint32(K) {
		goto co
	}
	oo = *(*int32)(unsafe.Add(a, uint32(B)+332))
	T = oo + K*20
	op = *(*int32)(unsafe.Add(a, uint32(T)))
	switch op {
	default:
	case 3:
		goto cp
	case 4:
		goto cq
	case 5:
		goto cr
	case 6:
		goto cs
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = ou * K
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = ba + du
	if uint32(bb) < uint32(ba) {
		goto L
	}
	if uint32(bH) < uint32(bb) {
		goto L
	}
	if du != a6 {
		goto ct
	}
	if gi == 0 {
		goto d
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, ov+ba<<2, ds, gi)
	goto d
K:
	qx = m.G1
	qy = m.G0
	hd = 32
	aA = qy - hd
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = hb
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = hc
	qz = m.G2
	j6 = base.I64_extend_i32_u(qz+hd) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = j6 | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = j6 | base.I64_extend_i32_u(aA+12)
	qA = m.G1
	Fn217(m, qA+1375, aA+16, qx+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	hb = ha
	hc = g
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	ha = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(g) < uint32(ha) {
		K = g
		goto cj
	}
	goto cu
cn:
	qt = m.G1
	qu = m.G0
	g9 = 32
	az = qu - g9
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = gn
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = K
	qv = m.G2
	j5 = base.I64_extend_i32_u(qv+g9) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = j5 | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = j5 | base.I64_extend_i32_u(az+12)
	qw = m.G1
	Fn217(m, qw+1375, az+16, qt+531304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	qq = m.G1
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(qq+206968+qr))))
	if qs != 0 {
		g = k
		goto a
	}
	goto d
ct:
	qm = m.G1
	qn = m.G0
	g8 = 32
	ay = qn - g8
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = du
	qo = m.G2
	j4 = base.I64_extend_i32_u(qo+g8) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = j4 | base.I64_extend_i32_u(ay+12)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = j4 | base.I64_extend_i32_u(ay+8)
	qp = m.G1
	Fn217(m, qp+32925, ay+16, qm+530312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	qd = m.G1
	cu = qd + 531192
	qe = m.G0
	r = qe - 32
	m.G0 = r
	if uint32(bH) < uint32(ba) {
		goto cw
	}
	if uint32(bH) < uint32(bb) {
		goto cx
	}
	qf = m.G2
	cR = base.I64_extend_i32_u(qf+32) << 32
	if uint32(ba) <= uint32(bb) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bb
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cR | base.I64_extend_i32_u(r+8)
	qg = m.G1
	Fn217(m, qg+1206, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cn
	g5 = m.G2
	j0 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(g5+359)<<(uint(j0)%64) | base.I64_extend_i32_u(e+4)
	j1 = base.I64_extend_i32_u(g5+39) << (uint(j0) % 64)
	g6 = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j1 | base.I64_extend_i32_u(e+g6)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j1 | base.I64_extend_i32_u(e+8)
	g7 = m.G1
	qb = m.G0
	ax = qb - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = g7 + 1936
	qc = 1
	*(*uint16)(unsafe.Add(a, uint32(ax)+28)) = uint16(qc)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = g7 + 531288
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ax + g6
	Fn2771(m, ax+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	p7 = m.G1
	p8 = m.G0
	g4 = 32
	aw = p8 - g4
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = co
	p9 = m.G2
	jZ = base.I64_extend_i32_u(p9+g4) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = jZ | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = jZ | base.I64_extend_i32_u(aw+12)
	qa = m.G1
	Fn217(m, qa+1375, aw+16, p7+531352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	if d == 0 {
		g = k
		goto a
	}
	goto d
cA:
	p5 = m.G1
	p6 = m.G1
	Fn296(m, p6+76155, 43, p5+530296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	pV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	pW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(b)))
	if dN != pX {
		goto M
	}
	pY = m.G0
	bf = pY - 16
	m.G0 = bf
	dO = 4
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = g1 << 1
	if uint32(dO) < uint32(g2) {
		goto cB
	}
	dP = dO
cC:
	Fn3157(m, bf+dO, g1, pZ, dP, 4, 12)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if p0 != 1 {
		goto cD
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	p2 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn257(m, p1, p2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	gJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if gJ == 0 {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(dD)))
	gL = 2
	cq = gJ << (uint(gL) % 32)
	dE = int32(uint32(cq+-4) >> (uint(gL) % 32))
	pI = *(*int32)(unsafe.Add(a, uint32(b)))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(dE) <= uint32(pI-dF) {
		bV = dF
		goto N
	}
	pJ = m.G0
	be = pJ - 16
	m.G0 = be
	dG = dE + dF
	if uint32(dE) <= uint32(dG) {
		goto cE
	}
	gM = 0
	Fn257(m, gM, gM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	gE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if uint32(a6) <= uint32(dy) {
		g = gE
		goto a
	}
	gF = ds + dy<<2
	pz = *(*int32)(unsafe.Add(a, uint32(gF)))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(b)))
	if dz != pA {
		goto O
	}
	pB = m.G0
	bd = pB - 16
	m.G0 = bd
	dA = 4
	gG = *(*int32)(unsafe.Add(a, uint32(b)))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gH = gG << 1
	if uint32(dA) < uint32(gH) {
		goto cF
	}
	dB = dA
cG:
	Fn3157(m, bd+dA, gG, pC, dB, 4, 12)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if pD != 1 {
		goto cH
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn257(m, pE, pF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	k = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(T)+8))
	switch base.I32_ctz(ow) {
	default:
		goto cz
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	case 16:
		goto cX
	case 17:
		goto cY
	}
co:
	oq = m.G1
	or = m.G0
	gq = 32
	at = or - gq
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = K
	os = m.G2
	jW = base.I64_extend_i32_u(os+gq) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = jW | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = jW | base.I64_extend_i32_u(at+12)
	ot = m.G1
	Fn217(m, ot+1375, at+16, oq+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	if gs&1 == 0 {
		goto d
	}
	g = k
	goto a
cK:
	if d == c {
		g = k
		goto a
	}
	if uint32(c) <= uint32(d) {
		goto c0
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if pt == pu {
		g = k
		goto a
	}
	goto d
cY:
	pj = m.G0
	E = pj - 32
	m.G0 = E
	if uint32(c) <= uint32(d) {
		goto p
	}
	dv = l + d
	U = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	if U <= -1 {
		goto c1
	}
	gC = U & 255
c2:
	pr = Fn3155(m, gC)
	a = m.M
	bc = pr&255 ^ 1
l:
	m.G0 = E + 32
	if bc&255 != 0 {
		g = k
		goto a
	}
	goto d
cX:
	pi = Fn3151(m, l, c, d)
	a = m.M
	if pi&255 != 0 {
		g = k
		goto a
	}
	goto d
cW:
	if uint32(c) <= uint32(d) {
		g = k
		goto a
	}
	pf = m.G1
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(pf+206968+pg))))
	if ph == 0 {
		g = k
		goto a
	}
	goto d
cV:
	if d == 0 {
		g = k
		goto a
	}
	pc = m.G1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(pc+206968+pd))))
	if pe == 0 {
		g = k
		goto a
	}
	goto d
cU:
	pb = Fn3150(m, l, c, d)
	a = m.M
	if pb&255 != 0 {
		g = k
		goto a
	}
	goto d
cT:
	pa = Fn3149(m, l, c, d)
	a = m.M
	if pa&255 != 0 {
		g = k
		goto a
	}
	goto d
cS:
	if d == 0 {
		goto d
	}
	o4 = m.G1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o4+206968+o5))))
	if uint32(c) <= uint32(d) {
		gw = 1
		goto c3
	}
	o7 = m.G1
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(o7+206968+o8))))
	gw = o9 ^ 1
c3:
	if o6&1 == 0 {
		goto d
	}
	if gw&1 != 0 {
		g = k
		goto a
	}
	goto d
cR:
	if d != 0 {
		goto c4
	}
	oW = m.G1
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	gu = e + 16
	base.MemoryCopy(m, gu, oW+206968, int32(256))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(oX+gu))))
	if oY != 0 {
		g = k
		goto a
	}
	goto d
cQ:
	oV = Fn3148(m, l, c, d)
	a = m.M
	if oV&255 != 0 {
		g = k
		goto a
	}
	goto d
cP:
	oU = Fn3147(m, l, c, d)
	a = m.M
	if oU&255 != 0 {
		g = k
		goto a
	}
	goto d
cO:
	if d == 0 {
		goto c5
	}
	oM = m.G1
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(oM+206968+oN))))
	if uint32(c) <= uint32(d) {
		goto c6
	}
	oO = m.G1
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oO+206968+oP))))
	if gt&255 == oQ {
		g = k
		goto a
	}
	goto d
cN:
	if d == 0 {
		goto cv
	}
	oH = m.G1
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(oH+206968+oI))))
	if uint32(c) <= uint32(d) {
		goto cZ
	}
	oJ = m.G1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(oJ+206968+oK))))
	if gs&255 != oL {
		g = k
		goto a
	}
	goto d
cM:
	if d == c {
		g = k
		goto a
	}
	if uint32(c) <= uint32(d) {
		goto c7
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch oB + -10 {
	case 0:
		goto c8
	default:
		goto d
	case 3:
		g = k
		goto a
	}
cL:
	if d == 0 {
		g = k
		goto a
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch oz + -10 {
	case 0:
		g = k
		goto a
	default:
		goto d
	case 3:
		goto c9
	}
cJ:
	if d == 0 {
		g = k
		goto a
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if ox == oy {
		g = k
		goto a
	}
	goto d
cI:
	if d == c {
		g = k
		goto a
	}
	goto d
c9:
	if uint32(c) <= uint32(d) {
		g = k
		goto a
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if oA != 10 {
		g = k
		goto a
	}
	goto d
c8:
	if d == 0 {
		g = k
		goto a
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if oG != 13 {
		g = k
		goto a
	}
	goto d
c7:
	oC = m.G1
	oD = m.G0
	gr = 32
	au = oD - gr
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = d
	oE = m.G2
	jX = base.I64_extend_i32_u(oE+gr) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = jX | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = jX | base.I64_extend_i32_u(au+12)
	oF = m.G1
	Fn217(m, oF+1375, au+16, oC+529000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	if gt&1 == 0 {
		g = k
		goto a
	}
	goto d
c5:
	if uint32(c) <= uint32(d) {
		g = k
		goto a
	}
	oR = m.G1
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oR+206968+oS))))
	if oT == 0 {
		g = k
		goto a
	}
	goto d
c4:
	if uint32(c) <= uint32(d) {
		goto d
	}
	oZ = m.G1
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	gv = oZ + 206968
	base.MemoryCopy(m, e+16, gv, int32(256))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(gv+o1))))
	if o2 != 0 {
		goto d
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16+o0))))
	if o3&1 != 0 {
		g = k
		goto a
	}
	goto d
p:
	bc = 1
	goto l
da:
	ps = m.G1
	Fn247(m, ps+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	bU = 0
	if uint32(U) < 4294967232 {
		bc = bU
		goto l
	}
	cp = c - d
	if 4294967264 <= uint32(U) {
		goto db
	}
	dw = 2
dc:
	if uint32(dw) <= uint32(cp) {
		gy = dw
		goto P
	}
	bc = bU
	goto l
P:
	Fn459(m, E+12, dv, gy)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if pk != 0 {
		bc = bU
		goto l
	}
	pl = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if pl == 0 {
		goto dd
	}
	if 4294967264 <= uint32(U) {
		goto de
	}
	dx = 2
df:
	if uint32(dx) <= uint32(cp) {
		gA = dx
		goto Q
	}
	goto p
dg:
	if 4294967287 < uint32(U) {
		bc = bU
		goto l
	}
	gx = 4
	if uint32(cp) < uint32(gx) {
		bc = bU
		goto l
	}
	gy = gx
	goto P
db:
	if 4294967280 <= uint32(U) {
		goto dg
	}
	dw = 3
	goto dc
Q:
	Fn459(m, E+12, dv, gA)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if pn != 0 {
		goto p
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E)+16))
	po = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = gB + po
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = gB
	Fn3156(m, E, E+24)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(E)))
	if pp != 1 {
		goto da
	}
	pq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gC = pq
	goto c2
dh:
	if 4294967287 < uint32(U) {
		goto p
	}
	gz = 4
	if uint32(cp) < uint32(gz) {
		goto p
	}
	gA = gz
	goto Q
de:
	if 4294967280 <= uint32(U) {
		goto dh
	}
	dx = 3
	goto df
dd:
	pm = m.G1
	Fn247(m, pm+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	pv = m.G1
	pw = m.G0
	gD = 32
	av = pw - gD
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = d
	px = m.G2
	jY = base.I64_extend_i32_u(px+gD) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = jY | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = jY | base.I64_extend_i32_u(av+12)
	py = m.G1
	Fn217(m, py+1375, av+16, pv+529080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	pH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = pH + dz*12
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = pz
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dy
	gI = 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz + gI
	if bD == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = bD
	g = gE
	goto a
cF:
	dB = gH
	goto cG
cH:
	pG = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pG
	m.G0 = bd + 16
	goto O
N:
	if cq != 4 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	g = gK
	goto a
dj:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = pP
	goto N
cE:
	dH = 4
	gN = *(*int32)(unsafe.Add(a, uint32(b)))
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gO = gN << 1
	if uint32(dG) < uint32(gO) {
		goto dk
	}
	dI = dG
dl:
	if uint32(dI) < uint32(dH) {
		goto dm
	}
	dJ = dI
dn:
	Fn3157(m, be+dH, gN, pK, dJ, 4, 12)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if pL != 1 {
		goto do
	}
	pM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	pN = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn257(m, pM, pN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	dI = gO
	goto dl
dm:
	dJ = dH
	goto dn
do:
	pO = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pO
	m.G0 = be + 16
	goto dj
di:
	gP = dD + cq
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gR = cq + -8
	dK = (int32(uint32(gR)>>2) + 1) & 3
	if dK != 0 {
		goto dp
	}
	gW = gP
	cs = bV
dq:
	if uint32(gR) < 12 {
		g0 = cs
		goto dr
	}
	bW = gW
	L = gQ + cs*12
	gX = cs
ds:
	gY = 4
	pR = *(*int32)(unsafe.Add(a, uint32(bW+-4)))
	*(*int32)(unsafe.Add(a, uint32(L+gY))) = pR
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	pS = *(*int32)(unsafe.Add(a, uint32(bW+-8)))
	*(*int32)(unsafe.Add(a, uint32(L+16))) = pS
	*(*int32)(unsafe.Add(a, uint32(L+12))) = ct
	pT = *(*int32)(unsafe.Add(a, uint32(bW+-12)))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = pT
	*(*int32)(unsafe.Add(a, uint32(L+24))) = ct
	dM = bW + -16
	pU = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(L+40))) = pU
	*(*int32)(unsafe.Add(a, uint32(L+36))) = ct
	gZ = gX + gY
	if dM != dD+4 {
		bW = dM
		L = L + 48
		gX = gZ
		goto ds
	}
	g0 = gZ
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g0
	g = gK
	goto a
dp:
	gS = 12
	gT = gP
	cr = gQ + bV*gS
	gU = dK * gS
dt:
	dL = gT + -4
	pQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = pQ
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	gV = gU + -12
	if gV != 0 {
		gT = dL
		cr = cr + 12
		gU = gV
		goto dt
	}
	gW = dL
	cs = bV + dK
	goto dq
M:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g3 = p4 + dN*12
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dN + 1
	g = pW
	goto a
cB:
	dP = g2
	goto cC
cD:
	p3 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p3
	m.G0 = bf + 16
	goto M
cy:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bH
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cR | base.I64_extend_i32_u(r+8)
	ql = m.G1
	Fn217(m, ql+1881, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bH
	qj = m.G2
	j3 = base.I64_extend_i32_u(qj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = j3 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = j3 | base.I64_extend_i32_u(r+8)
	qk = m.G1
	Fn217(m, qk+1881, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bH
	qh = m.G2
	j2 = base.I64_extend_i32_u(qh+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = j2 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = j2 | base.I64_extend_i32_u(r+8)
	qi = m.G1
	Fn217(m, qi+1824, r+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cS | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cS | base.I64_extend_i32_u(s+8)
	qN = m.G1
	Fn217(m, qN+1881, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	qL = m.G2
	j9 = base.I64_extend_i32_u(qL+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = j9 | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = j9 | base.I64_extend_i32_u(s+8)
	qM = m.G1
	Fn217(m, qM+1881, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	qJ = m.G2
	j8 = base.I64_extend_i32_u(qJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = j8 | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = j8 | base.I64_extend_i32_u(s+8)
	qK = m.G1
	Fn217(m, qK+1824, s+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	if f != c {
		goto i
	}
	goto G
F:
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = q5 + dQ*12
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = gb
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn
	dT = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dT
	if dT == hn {
		goto i
	}
	ho = 2
	dU = qX + a2<<(uint(ho)%32)
	hp = a3 << (uint(ho) % 32)
	hq = dT
du:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hr
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dV = q6 + hr*12
	bh = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if q7 != 1 {
		goto dv
	}
	if uint32(a3) <= uint32(bh) {
		goto dw
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	*(*int32)(unsafe.Add(a, uint32(dU+bh<<2))) = q8
g:
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if il != 0 {
		hq = il
		goto du
	}
	goto i
b0:
	dS = hl
	goto b1
b2:
	q4 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q4
	m.G0 = bg + 16
	goto F
dw:
	tj = m.G1
	tk = m.G0
	ik = 32
	aL = tk - ik
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bh
	tl = m.G2
	km = base.I64_extend_i32_u(tl+ik) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = km | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = km | base.I64_extend_i32_u(aL+12)
	tm = m.G1
	Fn217(m, tm+1375, aL+16, tj+530264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	hs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hs) <= uint32(bh) {
		ih = hs
		ii = bh
		goto R
	}
	N = bh
dx:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ht = N << 2
	cx = *(*int32)(unsafe.Add(a, uint32(q9+ht)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(bX) <= uint32(cx) {
		goto dy
	}
	if uint32(cw) <= uint32(cx) {
		goto dz
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+64))
	rb = *(*int32)(unsafe.Add(a, uint32(ra+cx<<2)))
	if rb == N {
		goto g
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bX
	if uint32(cw) <= uint32(bX) {
		goto dA
	}
	rc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(rc+bX<<2))) = N
	hu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hu) <= uint32(N) {
		goto dB
	}
	rd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(rd+ht))) = bX
	re = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = re + 1
	hv = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(hv) <= uint32(N) {
		goto dC
	}
	rf = *(*int32)(unsafe.Add(a, uint32(B)+332))
	V = rf + N*20
	rg = *(*int32)(unsafe.Add(a, uint32(V)))
	switch rg {
	default:
	case 3:
		goto dD
	case 4:
		goto dE
	case 5:
		goto dF
	case 6:
		goto dG
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	rl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bi = rl * N
	dW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bj = bi + dW
	if uint32(bj) < uint32(bi) {
		goto S
	}
	if uint32(bI) < uint32(bj) {
		goto S
	}
	if dW != a3 {
		goto dH
	}
	if hp == 0 {
		goto g
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, rm+bi<<2, dU, hp)
	goto g
R:
	tf = m.G1
	tg = m.G0
	ij = 32
	aK = tg - ij
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ih
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ii
	th = m.G2
	kl = base.I64_extend_i32_u(th+ij) << 32
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = kl | base.I64_extend_i32_u(aK+8)
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = kl | base.I64_extend_i32_u(aK+12)
	ti = m.G1
	Fn217(m, ti+1375, aK+16, tf+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	ih = ig
	ii = n
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	ig = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(n) < uint32(ig) {
		N = n
		goto dx
	}
	goto dI
dB:
	tb = m.G1
	tc = m.G0
	ie = 32
	aJ = tc - ie
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = hu
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = N
	td = m.G2
	kk = base.I64_extend_i32_u(td+ie) << 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = kk | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = kk | base.I64_extend_i32_u(aJ+12)
	te = m.G1
	Fn217(m, te+1375, aJ+16, tb+531304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	s7 = m.G1
	s8 = m.G0
	id = 32
	aI = s8 - id
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dW
	s9 = m.G2
	kj = base.I64_extend_i32_u(s9+id) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = kj | base.I64_extend_i32_u(aI+12)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = kj | base.I64_extend_i32_u(aI+8)
	ta = m.G1
	Fn217(m, ta+32925, aI+16, s7+530312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	sY = m.G1
	cD = sY + 531192
	sZ = m.G0
	t = sZ - 32
	m.G0 = t
	if uint32(bI) < uint32(bi) {
		goto dJ
	}
	if uint32(bI) < uint32(bj) {
		goto dK
	}
	s0 = m.G2
	cT = base.I64_extend_i32_u(s0+32) << 32
	if uint32(bi) <= uint32(bj) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bj
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cT | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cT | base.I64_extend_i32_u(t+8)
	s1 = m.G1
	Fn217(m, s1+1206, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cw
	ia = m.G2
	kf = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(ia+359)<<(uint(kf)%64) | base.I64_extend_i32_u(e+4)
	kg = base.I64_extend_i32_u(ia+39) << (uint(kf) % 64)
	ib = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = kg | base.I64_extend_i32_u(e+ib)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = kg | base.I64_extend_i32_u(e+8)
	ic = m.G1
	sW = m.G0
	aH = sW - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ic + 1936
	sX = 1
	*(*uint16)(unsafe.Add(a, uint32(aH)+28)) = uint16(sX)
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = ic + 531288
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = aH + ib
	Fn2771(m, aH+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	sS = m.G1
	sT = m.G0
	h9 = 32
	aG = sT - h9
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cx
	sU = m.G2
	ke = base.I64_extend_i32_u(sU+h9) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = ke | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = ke | base.I64_extend_i32_u(aG+12)
	sV = m.G1
	Fn217(m, sV+1375, aG+16, sS+531352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	if d == c {
		n = z
		goto e
	}
	goto g
dN:
	sQ = m.G1
	sR = m.G1
	Fn296(m, sR+76155, 43, sQ+530296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	sG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sI = *(*int32)(unsafe.Add(a, uint32(b)))
	if ef != sI {
		goto T
	}
	sJ = m.G0
	bn = sJ - 16
	m.G0 = bn
	eg = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(b)))
	sK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h7 = h6 << 1
	if uint32(eg) < uint32(h7) {
		goto dO
	}
	eh = eg
dP:
	Fn3157(m, bn+eg, h6, sK, eh, 4, 12)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if sL != 1 {
		goto dQ
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	sN = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn257(m, sM, sN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	hO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if hO == 0 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(d5)))
	hQ = 2
	cz = hO << (uint(hQ) % 32)
	d6 = int32(uint32(cz+-4) >> (uint(hQ) % 32))
	st = *(*int32)(unsafe.Add(a, uint32(b)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(d6) <= uint32(st-d7) {
		bZ = d7
		goto U
	}
	su = m.G0
	bm = su - 16
	m.G0 = bm
	d8 = d6 + d7
	if uint32(d6) <= uint32(d8) {
		goto dR
	}
	hR = 0
	Fn257(m, hR, hR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	hJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if uint32(a3) <= uint32(d0) {
		n = hJ
		goto e
	}
	hK = dU + d0<<2
	sk = *(*int32)(unsafe.Add(a, uint32(hK)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sl = *(*int32)(unsafe.Add(a, uint32(b)))
	if d1 != sl {
		goto V
	}
	sm = m.G0
	bl = sm - 16
	m.G0 = bl
	d2 = 4
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	sn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hM = hL << 1
	if uint32(d2) < uint32(hM) {
		goto dS
	}
	d3 = d2
dT:
	Fn3157(m, bl+d2, hL, sn, d3, 4, 12)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if so != 1 {
		goto dU
	}
	sp = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	sq = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn257(m, sp, sq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	z = *(*int32)(unsafe.Add(a, uint32(V)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	switch base.I32_ctz(rn) {
	default:
		goto g
	case 1:
		goto dM
	case 2:
		goto dV
	case 3:
		goto dW
	case 4:
		goto dX
	case 5:
		goto dY
	case 6:
		goto dZ
	case 7:
		goto d0
	case 8:
		goto d1
	case 9:
		goto d2
	case 10:
		goto d3
	case 11:
		goto d4
	case 12:
		goto d5
	case 13:
		goto d6
	case 14:
		goto d7
	case 15:
		goto d8
	case 16:
		goto d9
	case 17:
		goto ea
	}
dC:
	rh = m.G1
	ri = m.G0
	hw = 32
	aD = ri - hw
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = hv
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = N
	rj = m.G2
	kb = base.I64_extend_i32_u(rj+hw) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = kb | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = kb | base.I64_extend_i32_u(aD+12)
	rk = m.G1
	Fn217(m, rk+1375, aD+16, rh+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	if hy&1 == 0 {
		goto g
	}
	n = z
	goto e
dW:
	if d == c {
		n = z
		goto e
	}
	if uint32(c) <= uint32(d) {
		goto ec
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if se == sf {
		n = z
		goto e
	}
	goto g
dV:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if sc == sd {
		n = z
		goto e
	}
	goto g
ea:
	r2 = m.G0
	F = r2 - 32
	m.G0 = F
	if uint32(c) <= uint32(d) {
		goto q
	}
	dX = l + d
	W = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	if W <= -1 {
		goto ed
	}
	hH = W & 255
ee:
	sa = Fn3155(m, hH)
	a = m.M
	bk = sa&255 ^ 1
m:
	m.G0 = F + 32
	if bk&255 != 0 {
		n = z
		goto e
	}
	goto g
d9:
	r1 = Fn3151(m, l, c, d)
	a = m.M
	if r1&255 != 0 {
		n = z
		goto e
	}
	goto g
d8:
	if uint32(c) <= uint32(d) {
		n = z
		goto e
	}
	rY = m.G1
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(rY+206968+rZ))))
	if r0 == 0 {
		n = z
		goto e
	}
	goto g
d7:
	rV = m.G1
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(rV+206968+rW))))
	if rX == 0 {
		n = z
		goto e
	}
	goto g
d6:
	rU = Fn3150(m, l, c, d)
	a = m.M
	if rU&255 != 0 {
		n = z
		goto e
	}
	goto g
d5:
	rT = Fn3149(m, l, c, d)
	a = m.M
	if rT&255 != 0 {
		n = z
		goto e
	}
	goto g
d4:
	rN = m.G1
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(rN+206968+rO))))
	if uint32(c) <= uint32(d) {
		hB = 1
		goto ef
	}
	rQ = m.G1
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(rQ+206968+rR))))
	hB = rS ^ 1
ef:
	if rP&1 == 0 {
		goto g
	}
	if hB&1 != 0 {
		n = z
		goto e
	}
	goto g
d3:
	if uint32(c) <= uint32(d) {
		goto g
	}
	rI = m.G1
	hA = rI + 206968
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(hA+rJ))))
	if rK != 0 {
		goto g
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(hA+rL))))
	if rM&1 != 0 {
		n = z
		goto e
	}
	goto g
d2:
	rH = Fn3148(m, l, c, d)
	a = m.M
	if rH&255 != 0 {
		n = z
		goto e
	}
	goto g
d1:
	rG = Fn3147(m, l, c, d)
	a = m.M
	if rG&255 != 0 {
		n = z
		goto e
	}
	goto g
d0:
	rB = m.G1
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(rB+206968+rC))))
	if uint32(c) <= uint32(d) {
		goto eg
	}
	rD = m.G1
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(rD+206968+rE))))
	if hz&255 == rF {
		n = z
		goto e
	}
	goto g
dZ:
	rw = m.G1
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(rw+206968+rx))))
	if uint32(c) <= uint32(d) {
		goto eb
	}
	ry = m.G1
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(ry+206968+rz))))
	if hy&255 != rA {
		n = z
		goto e
	}
	goto g
dY:
	if d == c {
		n = z
		goto e
	}
	if uint32(c) <= uint32(d) {
		goto eh
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch rq + -10 {
	case 0:
		goto ei
	default:
		goto g
	case 3:
		n = z
		goto e
	}
dX:
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch ro + -10 {
	case 0:
		n = z
		goto e
	default:
		goto g
	case 3:
	}
	if uint32(c) <= uint32(d) {
		n = z
		goto e
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if rp != 10 {
		n = z
		goto e
	}
	goto g
ei:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if rv != 13 {
		n = z
		goto e
	}
	goto g
eh:
	rr = m.G1
	rs = m.G0
	hx = 32
	aE = rs - hx
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = d
	rt = m.G2
	kc = base.I64_extend_i32_u(rt+hx) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = kc | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = kc | base.I64_extend_i32_u(aE+12)
	ru = m.G1
	Fn217(m, ru+1375, aE+16, rr+529000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	if hz&1 == 0 {
		n = z
		goto e
	}
	goto g
q:
	bk = 1
	goto m
ej:
	sb = m.G1
	Fn247(m, sb+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	bY = 0
	if uint32(W) < 4294967232 {
		bk = bY
		goto m
	}
	cy = c - d
	if 4294967264 <= uint32(W) {
		goto ek
	}
	dY = 2
el:
	if uint32(dY) <= uint32(cy) {
		hD = dY
		goto W
	}
	bk = bY
	goto m
W:
	Fn459(m, F+12, dX, hD)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if r3 != 0 {
		bk = bY
		goto m
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if r4 == 0 {
		goto em
	}
	if 4294967264 <= uint32(W) {
		goto en
	}
	dZ = 2
eo:
	if uint32(dZ) <= uint32(cy) {
		hF = dZ
		goto X
	}
	goto q
ep:
	if 4294967287 < uint32(W) {
		bk = bY
		goto m
	}
	hC = 4
	if uint32(cy) < uint32(hC) {
		bk = bY
		goto m
	}
	hD = hC
	goto W
ek:
	if 4294967280 <= uint32(W) {
		goto ep
	}
	dY = 3
	goto el
X:
	Fn459(m, F+12, dX, hF)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if r6 != 0 {
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(F)+16))
	r7 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = hG + r7
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = hG
	Fn3156(m, F, F+24)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if r8 != 1 {
		goto ej
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hH = r9
	goto ee
eq:
	if 4294967287 < uint32(W) {
		goto q
	}
	hE = 4
	if uint32(cy) < uint32(hE) {
		goto q
	}
	hF = hE
	goto X
en:
	if 4294967280 <= uint32(W) {
		goto eq
	}
	dZ = 3
	goto eo
em:
	r5 = m.G1
	Fn247(m, r5+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	sg = m.G1
	sh = m.G0
	hI = 32
	aF = sh - hI
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = d
	si = m.G2
	kd = base.I64_extend_i32_u(si+hI) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = kd | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = kd | base.I64_extend_i32_u(aF+12)
	sj = m.G1
	Fn217(m, sj+1375, aF+16, sg+529080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = ss + d1*12
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = sk
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = d0
	hN = 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1 + hN
	if bD == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = bD
	n = hJ
	goto e
dS:
	d3 = hM
	goto dT
dU:
	sr = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sr
	m.G0 = bl + 16
	goto V
U:
	if cz != 4 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	n = hP
	goto e
es:
	sA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = sA
	goto U
dR:
	d9 = 4
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	sv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hT = hS << 1
	if uint32(d8) < uint32(hT) {
		goto et
	}
	ea = d8
eu:
	if uint32(ea) < uint32(d9) {
		goto ev
	}
	eb = ea
ew:
	Fn3157(m, bm+d9, hS, sv, eb, 4, 12)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if sw != 1 {
		goto ex
	}
	sx = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	sy = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn257(m, sx, sy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	ea = hT
	goto eu
ev:
	eb = d9
	goto ew
ex:
	sz = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sz
	m.G0 = bm + 16
	goto es
er:
	hU = d5 + cz
	hV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hW = cz + -8
	ec = (int32(uint32(hW)>>2) + 1) & 3
	if ec != 0 {
		goto ey
	}
	h1 = hU
	cB = bZ
ez:
	if uint32(hW) < 12 {
		h5 = cB
		goto eA
	}
	b0 = h1
	O = hV + cB*12
	h2 = cB
eB:
	h3 = 4
	sC = *(*int32)(unsafe.Add(a, uint32(b0+-4)))
	*(*int32)(unsafe.Add(a, uint32(O+h3))) = sC
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = cC
	sD = *(*int32)(unsafe.Add(a, uint32(b0+-8)))
	*(*int32)(unsafe.Add(a, uint32(O+16))) = sD
	*(*int32)(unsafe.Add(a, uint32(O+12))) = cC
	sE = *(*int32)(unsafe.Add(a, uint32(b0+-12)))
	*(*int32)(unsafe.Add(a, uint32(O+28))) = sE
	*(*int32)(unsafe.Add(a, uint32(O+24))) = cC
	ee = b0 + -16
	sF = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(O+40))) = sF
	*(*int32)(unsafe.Add(a, uint32(O+36))) = cC
	h4 = h2 + h3
	if ee != d5+4 {
		b0 = ee
		O = O + 48
		h2 = h4
		goto eB
	}
	h5 = h4
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h5
	n = hP
	goto e
ey:
	hX = 12
	hY = hU
	cA = hV + bZ*hX
	hZ = ec * hX
eC:
	ed = hY + -4
	sB = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = sB
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	h0 = hZ + -12
	if h0 != 0 {
		hY = ed
		cA = cA + 12
		hZ = h0
		goto eC
	}
	h1 = ed
	cB = bZ + ec
	goto ez
T:
	sP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h8 = sP + ef*12
	*(*int32)(unsafe.Add(a, uint32(h8)+4)) = sG
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef + 1
	n = sH
	goto e
dO:
	eh = h7
	goto dP
dQ:
	sO = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sO
	m.G0 = bn + 16
	goto T
dL:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cT | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cT | base.I64_extend_i32_u(t+8)
	s6 = m.G1
	Fn217(m, s6+1881, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	s4 = m.G2
	ki = base.I64_extend_i32_u(s4+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ki | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ki | base.I64_extend_i32_u(t+8)
	s5 = m.G1
	Fn217(m, s5+1881, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	s2 = m.G2
	kh = base.I64_extend_i32_u(s2+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kh | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kh | base.I64_extend_i32_u(t+8)
	s3 = m.G1
	Fn217(m, s3+1824, t+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ip = tz + ei*12
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = tr
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	el = ei + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	if el == iq {
		goto i
	}
	ir = 2
	em = tq + bo<<(uint(ir)%32)
	is = bp << (uint(ir) % 32)
	it = el
eD:
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	tA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = tA + iu*12
	bs = *(*int32)(unsafe.Add(a, uint32(en)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(en)))
	if tB != 1 {
		goto eE
	}
	if uint32(bp) <= uint32(bs) {
		goto eF
	}
	tC = *(*int32)(unsafe.Add(a, uint32(en)+8))
	*(*int32)(unsafe.Add(a, uint32(em+bs<<2))) = tC
h:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jn != 0 {
		it = jn
		goto eD
	}
	goto i
bW:
	ek = io
	goto bX
bY:
	ty = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ty
	m.G0 = br + 16
	goto E
eF:
	vN = m.G1
	vO = m.G0
	jm = 32
	aU = vO - jm
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bs
	vP = m.G2
	ky = base.I64_extend_i32_u(vP+jm) << 32
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = ky | base.I64_extend_i32_u(aU+8)
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ky | base.I64_extend_i32_u(aU+12)
	vQ = m.G1
	Fn217(m, vQ+1375, aU+16, vN+530264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs
	iv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(iv) <= uint32(bs) {
		jj = iv
		jk = bs
		goto Y
	}
	P = bs
eG:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iw = P << 2
	cF = *(*int32)(unsafe.Add(a, uint32(tD+iw)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(b1) <= uint32(cF) {
		goto eH
	}
	if uint32(cE) <= uint32(cF) {
		goto eI
	}
	tE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	tF = *(*int32)(unsafe.Add(a, uint32(tE+cF<<2)))
	if tF == P {
		goto h
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b1
	if uint32(cE) <= uint32(b1) {
		goto eJ
	}
	tG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(tG+b1<<2))) = P
	ix = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(ix) <= uint32(P) {
		goto eK
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(tH+iw))) = b1
	tI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tI + 1
	iy = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if uint32(iy) <= uint32(P) {
		goto eL
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(B)+332))
	X = tJ + P*20
	tK = *(*int32)(unsafe.Add(a, uint32(X)))
	switch tK {
	default:
	case 3:
		goto eM
	case 4:
		goto eN
	case 5:
		goto eO
	case 6:
		goto eP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	tP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bt = tP * P
	eo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = bt + eo
	if uint32(bu) < uint32(bt) {
		goto Z
	}
	if uint32(bK) < uint32(bu) {
		goto Z
	}
	if eo != bp {
		goto eQ
	}
	if is == 0 {
		goto h
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, tQ+bt<<2, em, is)
	goto h
Y:
	vJ = m.G1
	vK = m.G0
	jl = 32
	aT = vK - jl
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = jj
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = jk
	vL = m.G2
	kx = base.I64_extend_i32_u(vL+jl) << 32
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = kx | base.I64_extend_i32_u(aT+8)
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = kx | base.I64_extend_i32_u(aT+12)
	vM = m.G1
	Fn217(m, vM+1375, aT+16, vJ+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	jj = ji
	jk = o
	goto Y
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	ji = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(o) < uint32(ji) {
		P = o
		goto eG
	}
	goto eR
eK:
	vF = m.G1
	vG = m.G0
	jh = 32
	aS = vG - jh
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ix
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = P
	vH = m.G2
	kw = base.I64_extend_i32_u(vH+jh) << 32
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = kw | base.I64_extend_i32_u(aS+8)
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = kw | base.I64_extend_i32_u(aS+12)
	vI = m.G1
	Fn217(m, vI+1375, aS+16, vF+531304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	vB = m.G1
	vC = m.G0
	jg = 32
	aR = vC - jg
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eo
	vD = m.G2
	kv = base.I64_extend_i32_u(vD+jg) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = kv | base.I64_extend_i32_u(aR+12)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = kv | base.I64_extend_i32_u(aR+8)
	vE = m.G1
	Fn217(m, vE+32925, aR+16, vB+530312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	vs = m.G1
	cL = vs + 531192
	vt = m.G0
	u = vt - 32
	m.G0 = u
	if uint32(bK) < uint32(bt) {
		goto eS
	}
	if uint32(bK) < uint32(bu) {
		goto eT
	}
	vu = m.G2
	cU = base.I64_extend_i32_u(vu+32) << 32
	if uint32(bt) <= uint32(bu) {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bu
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cU | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cU | base.I64_extend_i32_u(u+8)
	vv = m.G1
	Fn217(m, vv+1206, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cE
	jd = m.G2
	kr = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(jd+359)<<(uint(kr)%64) | base.I64_extend_i32_u(e+4)
	ks = base.I64_extend_i32_u(jd+39) << (uint(kr) % 64)
	je = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ks | base.I64_extend_i32_u(e+je)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ks | base.I64_extend_i32_u(e+8)
	jf = m.G1
	vq = m.G0
	aQ = vq - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = jf + 1936
	vr = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ)+28)) = uint16(vr)
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = jf + 531288
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = aQ + je
	Fn2771(m, aQ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	vm = m.G1
	vn = m.G0
	jc = 32
	aP = vn - jc
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cF
	vo = m.G2
	kq = base.I64_extend_i32_u(vo+jc) << 32
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = kq | base.I64_extend_i32_u(aP+8)
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = kq | base.I64_extend_i32_u(aP+12)
	vp = m.G1
	Fn217(m, vp+1375, aP+16, vm+531352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	if d == c {
		o = A
		goto f
	}
	goto h
eW:
	vk = m.G1
	vl = m.G1
	Fn296(m, vl+76155, 43, vk+530296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	va = *(*int32)(unsafe.Add(a, uint32(X)+8))
	vb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vc = *(*int32)(unsafe.Add(a, uint32(b)))
	if eH != vc {
		goto aa
	}
	vd = m.G0
	by = vd - 16
	m.G0 = by
	eI = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ja = i9 << 1
	if uint32(eI) < uint32(ja) {
		goto eX
	}
	eJ = eI
eY:
	Fn3157(m, by+eI, i9, ve, eJ, 4, 12)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if vf != 1 {
		goto eZ
	}
	vg = *(*int32)(unsafe.Add(a, uint32(by)+8))
	vh = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Fn257(m, vg, vh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	iR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if iR == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(ex)))
	iT = 2
	cH = iR << (uint(iT) % 32)
	ey = int32(uint32(cH+-4) >> (uint(iT) % 32))
	uX = *(*int32)(unsafe.Add(a, uint32(b)))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ey) <= uint32(uX-ez) {
		b3 = ez
		goto ab
	}
	uY = m.G0
	bx = uY - 16
	m.G0 = bx
	eA = ey + ez
	if uint32(ey) <= uint32(eA) {
		goto e0
	}
	iU = 0
	Fn257(m, iU, iU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	iM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	es = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if uint32(bp) <= uint32(es) {
		o = iM
		goto f
	}
	iN = em + es<<2
	uO = *(*int32)(unsafe.Add(a, uint32(iN)))
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(b)))
	if et != uP {
		goto ac
	}
	uQ = m.G0
	bw = uQ - 16
	m.G0 = bw
	eu = 4
	iO = *(*int32)(unsafe.Add(a, uint32(b)))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = iO << 1
	if uint32(eu) < uint32(iP) {
		goto e1
	}
	ev = eu
e2:
	Fn3157(m, bw+eu, iO, uR, ev, 4, 12)
	a = m.M
	uS = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if uS != 1 {
		goto e3
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	uU = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	Fn257(m, uT, uU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	A = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	switch base.I32_ctz(tR) {
	default:
		goto h
	case 1:
		goto eV
	case 2:
		goto e4
	case 3:
		goto e5
	case 4:
		goto e6
	case 5:
		goto e7
	case 6:
		goto e8
	case 7:
		goto e9
	case 8:
		goto fa
	case 9:
		goto fb
	case 10:
		goto fc
	case 11:
		goto fd
	case 12:
		goto fe
	case 13:
		goto ff
	case 14:
		goto fg
	case 15:
		goto fh
	case 16:
		goto fi
	case 17:
		goto fj
	}
eL:
	tL = m.G1
	tM = m.G0
	iz = 32
	aM = tM - iz
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = iy
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = P
	tN = m.G2
	kn = base.I64_extend_i32_u(tN+iz) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = kn | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = kn | base.I64_extend_i32_u(aM+12)
	tO = m.G1
	Fn217(m, tO+1375, aM+16, tL+528584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	if iB&1 == 0 {
		goto h
	}
	o = A
	goto f
e5:
	if d == c {
		o = A
		goto f
	}
	if uint32(c) <= uint32(d) {
		goto fl
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if uI == uJ {
		o = A
		goto f
	}
	goto h
e4:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+352)))
	if uG == uH {
		o = A
		goto f
	}
	goto h
fj:
	uw = m.G0
	G = uw - 32
	m.G0 = G
	if uint32(c) <= uint32(d) {
		goto r
	}
	ep = l + d
	Y = int32(*(*int8)(unsafe.Add(a, uint32(ep))))
	if Y <= -1 {
		goto fm
	}
	iK = Y & 255
fn:
	uE = Fn3155(m, iK)
	a = m.M
	bv = uE&255 ^ 1
n:
	m.G0 = G + 32
	if bv&255 != 0 {
		o = A
		goto f
	}
	goto h
fi:
	uv = Fn3151(m, l, c, d)
	a = m.M
	if uv&255 != 0 {
		o = A
		goto f
	}
	goto h
fh:
	if uint32(c) <= uint32(d) {
		o = A
		goto f
	}
	us = m.G1
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(us+206968+ut))))
	if uu == 0 {
		o = A
		goto f
	}
	goto h
fg:
	up = m.G1
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(up+206968+uq))))
	if ur == 0 {
		o = A
		goto f
	}
	goto h
ff:
	uo = Fn3150(m, l, c, d)
	a = m.M
	if uo&255 != 0 {
		o = A
		goto f
	}
	goto h
fe:
	un = Fn3149(m, l, c, d)
	a = m.M
	if un&255 != 0 {
		o = A
		goto f
	}
	goto h
fd:
	uh = m.G1
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(uh+206968+ui))))
	if uint32(c) <= uint32(d) {
		iE = 1
		goto fo
	}
	uk = m.G1
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(uk+206968+ul))))
	iE = um ^ 1
fo:
	if uj&1 == 0 {
		goto h
	}
	if iE&1 != 0 {
		o = A
		goto f
	}
	goto h
fc:
	if uint32(c) <= uint32(d) {
		goto h
	}
	uc = m.G1
	iD = uc + 206968
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(iD+ud))))
	if ue != 0 {
		goto h
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(iD+uf))))
	if ug&1 != 0 {
		o = A
		goto f
	}
	goto h
fb:
	ub = Fn3148(m, l, c, d)
	a = m.M
	if ub&255 != 0 {
		o = A
		goto f
	}
	goto h
fa:
	ua = Fn3147(m, l, c, d)
	a = m.M
	if ua&255 != 0 {
		o = A
		goto f
	}
	goto h
e9:
	t5 = m.G1
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(t5+206968+t6))))
	if uint32(c) <= uint32(d) {
		goto fp
	}
	t7 = m.G1
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(t7+206968+t8))))
	if iC&255 == t9 {
		o = A
		goto f
	}
	goto h
e8:
	t0 = m.G1
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(t0+206968+t1))))
	if uint32(c) <= uint32(d) {
		goto fk
	}
	t2 = m.G1
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(t2+206968+t3))))
	if iB&255 != t4 {
		o = A
		goto f
	}
	goto h
e7:
	if d == c {
		o = A
		goto f
	}
	if uint32(c) <= uint32(d) {
		goto fq
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch tU + -10 {
	case 0:
		goto fr
	default:
		goto h
	case 3:
		o = A
		goto f
	}
e6:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch tS + -10 {
	case 0:
		o = A
		goto f
	default:
		goto h
	case 3:
	}
	if uint32(c) <= uint32(d) {
		o = A
		goto f
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if tT != 10 {
		o = A
		goto f
	}
	goto h
fr:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if tZ != 13 {
		o = A
		goto f
	}
	goto h
fq:
	tV = m.G1
	tW = m.G0
	iA = 32
	aN = tW - iA
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = d
	tX = m.G2
	ko = base.I64_extend_i32_u(tX+iA) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = ko | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = ko | base.I64_extend_i32_u(aN+12)
	tY = m.G1
	Fn217(m, tY+1375, aN+16, tV+529000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	if iC&1 == 0 {
		o = A
		goto f
	}
	goto h
r:
	bv = 1
	goto n
fs:
	uF = m.G1
	Fn247(m, uF+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	b2 = 0
	if uint32(Y) < 4294967232 {
		bv = b2
		goto n
	}
	cG = c - d
	if 4294967264 <= uint32(Y) {
		goto ft
	}
	eq = 2
fu:
	if uint32(eq) <= uint32(cG) {
		iG = eq
		goto ad
	}
	bv = b2
	goto n
ad:
	Fn459(m, G+12, ep, iG)
	a = m.M
	ux = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ux != 0 {
		bv = b2
		goto n
	}
	uy = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if uy == 0 {
		goto fv
	}
	if 4294967264 <= uint32(Y) {
		goto fw
	}
	er = 2
fx:
	if uint32(er) <= uint32(cG) {
		iI = er
		goto ae
	}
	goto r
fy:
	if 4294967287 < uint32(Y) {
		bv = b2
		goto n
	}
	iF = 4
	if uint32(cG) < uint32(iF) {
		bv = b2
		goto n
	}
	iG = iF
	goto ad
ft:
	if 4294967280 <= uint32(Y) {
		goto fy
	}
	eq = 3
	goto fu
ae:
	Fn459(m, G+12, ep, iI)
	a = m.M
	uA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uA != 0 {
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	uB = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = iJ + uB
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = iJ
	Fn3156(m, G, G+24)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uC != 1 {
		goto fs
	}
	uD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iK = uD
	goto fn
fz:
	if 4294967287 < uint32(Y) {
		goto r
	}
	iH = 4
	if uint32(cG) < uint32(iH) {
		goto r
	}
	iI = iH
	goto ae
fw:
	if 4294967280 <= uint32(Y) {
		goto fz
	}
	er = 3
	goto fx
fv:
	uz = m.G1
	Fn247(m, uz+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	uK = m.G1
	uL = m.G0
	iL = 32
	aO = uL - iL
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = d
	uM = m.G2
	kp = base.I64_extend_i32_u(uM+iL) << 32
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = kp | base.I64_extend_i32_u(aO+8)
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = kp | base.I64_extend_i32_u(aO+12)
	uN = m.G1
	Fn217(m, uN+1375, aO+16, uK+529080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	uW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = uW + et*12
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = uO
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = es
	iQ = 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et + iQ
	if bD == 0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = bD
	o = iM
	goto f
e1:
	ev = iP
	goto e2
e3:
	uV = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uV
	m.G0 = bw + 16
	goto ac
ab:
	if cH != 4 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	o = iS
	goto f
fB:
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b3 = u4
	goto ab
e0:
	eB = 4
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = iV << 1
	if uint32(eA) < uint32(iW) {
		goto fC
	}
	eC = eA
fD:
	if uint32(eC) < uint32(eB) {
		goto fE
	}
	eD = eC
fF:
	Fn3157(m, bx+eB, iV, uZ, eD, 4, 12)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if u0 != 1 {
		goto fG
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	u2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Fn257(m, u1, u2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	eC = iW
	goto fD
fE:
	eD = eB
	goto fF
fG:
	u3 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u3
	m.G0 = bx + 16
	goto fB
fA:
	iX = ex + cH
	iY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iZ = cH + -8
	eE = (int32(uint32(iZ)>>2) + 1) & 3
	if eE != 0 {
		goto fH
	}
	i4 = iX
	cJ = b3
fI:
	if uint32(iZ) < 12 {
		i8 = cJ
		goto fJ
	}
	b4 = i4
	Q = iY + cJ*12
	i5 = cJ
fK:
	i6 = 4
	u6 = *(*int32)(unsafe.Add(a, uint32(b4+-4)))
	*(*int32)(unsafe.Add(a, uint32(Q+i6))) = u6
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	u7 = *(*int32)(unsafe.Add(a, uint32(b4+-8)))
	*(*int32)(unsafe.Add(a, uint32(Q+16))) = u7
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = cK
	u8 = *(*int32)(unsafe.Add(a, uint32(b4+-12)))
	*(*int32)(unsafe.Add(a, uint32(Q+28))) = u8
	*(*int32)(unsafe.Add(a, uint32(Q+24))) = cK
	eG = b4 + -16
	u9 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(Q+40))) = u9
	*(*int32)(unsafe.Add(a, uint32(Q+36))) = cK
	i7 = i5 + i6
	if eG != ex+4 {
		b4 = eG
		Q = Q + 48
		i5 = i7
		goto fK
	}
	i8 = i7
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i8
	o = iS
	goto f
fH:
	i0 = 12
	i1 = iX
	cI = iY + b3*i0
	i2 = eE * i0
fL:
	eF = i1 + -4
	u5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(cI+4))) = u5
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	i3 = i2 + -12
	if i3 != 0 {
		i1 = eF
		cI = cI + 12
		i2 = i3
		goto fL
	}
	i4 = eF
	cJ = b3 + eE
	goto fI
aa:
	vj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jb = vj + eH*12
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = va
	*(*int32)(unsafe.Add(a, uint32(jb))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH + 1
	o = vb
	goto f
eX:
	eJ = ja
	goto eY
eZ:
	vi = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = vi
	m.G0 = by + 16
	goto aa
eU:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bK
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cU | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cU | base.I64_extend_i32_u(u+8)
	vA = m.G1
	Fn217(m, vA+1881, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bK
	vy = m.G2
	ku = base.I64_extend_i32_u(vy+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ku | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ku | base.I64_extend_i32_u(u+8)
	vz = m.G1
	Fn217(m, vz+1881, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bK
	vw = m.G2
	kt = base.I64_extend_i32_u(vw+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kt | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kt | base.I64_extend_i32_u(u+8)
	vx = m.G1
	Fn217(m, vx+1824, u+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cV | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cV | base.I64_extend_i32_u(v+8)
	wb = m.G1
	Fn217(m, wb+1881, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bJ
	v9 = m.G2
	kA = base.I64_extend_i32_u(v9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kA | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kA | base.I64_extend_i32_u(v+8)
	wa = m.G1
	Fn217(m, wa+1881, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bJ
	v7 = m.G2
	kz = base.I64_extend_i32_u(v7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kz | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kz | base.I64_extend_i32_u(v+8)
	v8 = m.G1
	Fn217(m, v8+1824, v+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cW | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cW | base.I64_extend_i32_u(w+8)
	wk = m.G1
	Fn217(m, wk+1881, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bC
	wi = m.G2
	kC = base.I64_extend_i32_u(wi+32) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = kC | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = kC | base.I64_extend_i32_u(w+8)
	wj = m.G1
	Fn217(m, wj+1881, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bC
	wg = m.G2
	kB = base.I64_extend_i32_u(wg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = kB | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = kB | base.I64_extend_i32_u(w+8)
	wh = m.G1
	Fn217(m, wh+1824, w+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}

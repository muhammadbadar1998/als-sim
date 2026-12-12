package bio

// solveCrankNicolson integrates du/dt = D * d^2u/dx^2 - decay * u over one
// timestep dt on a uniform grid of spacing dx with zero-flux Neumann boundary
// conditions, using the Thomas tridiagonal algorithm in float64 with
// preallocated scratch buffers (zero heap allocations in the hot path).
func (m *Module) solveCrankNicolson(u []float32, D, decay, dx, dt float64) {
	n := len(u)
	if n == 0 || dt <= 0 || dx <= 0 {
		return
	}
	if D <= 0 && decay <= 0 {
		return
	}
	if D < 0 {
		D = 0
	}
	if decay < 0 {
		decay = 0
	}

	gamma := 0.5 * decay * dt
	if n == 1 {
		v := float64(u[0]) * (1 - gamma) / (1 + gamma)
		if v < 0 {
			v = 0
		}
		u[0] = float32(v)
		return
	}

	if len(m.pdeCPrime) < n {
		m.pdeCPrime = make([]float64, n)
	}
	if len(m.pdeDPrime) < n {
		m.pdeDPrime = make([]float64, n)
	}
	cPrime := m.pdeCPrime
	dPrime := m.pdeDPrime

	r := 0.5 * D * dt / (dx * dx)
	bBound := 1 + gamma + r
	bInt := 1 + gamma + 2*r

	// Row 0 (Neumann zero-flux left boundary: u[-1] = u[0]).
	d0 := (1-gamma-r)*float64(u[0]) + r*float64(u[1])
	cPrime[0] = -r / bBound
	dPrime[0] = d0 / bBound

	// Interior rows 1 .. n-2.
	for i := 1; i < n-1; i++ {
		di := r*float64(u[i-1]) + (1-gamma-2*r)*float64(u[i]) + r*float64(u[i+1])
		denom := bInt + r*cPrime[i-1]
		cPrime[i] = -r / denom
		dPrime[i] = (di + r*dPrime[i-1]) / denom
	}

	// Row n-1 (Neumann zero-flux right boundary: u[n] = u[n-1]).
	dn := r*float64(u[n-2]) + (1-gamma-r)*float64(u[n-1])
	denomLast := bBound + r*cPrime[n-2]
	xNext := (dn + r*dPrime[n-2]) / denomLast
	if xNext < 0 {
		u[n-1] = 0
	} else {
		u[n-1] = float32(xNext)
	}

	// Back-substitution keeping exact float64 xNext while clamping stored state >= 0.
	for i := n - 2; i >= 0; i-- {
		xi := dPrime[i] - cPrime[i]*xNext
		xNext = xi
		if xi < 0 {
			u[i] = 0
		} else {
			u[i] = float32(xi)
		}
	}
}

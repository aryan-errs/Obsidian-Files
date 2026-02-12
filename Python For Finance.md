### Monte Carlo valuation prodecure
1. Draw I pseudo-random numbers z(i), i ∈ {1, 2, ..., I }, from the standard normal distribution. 
2. Calculate all resulting index levels at maturity ST (i) for given z(i) and the below equation ![[Pasted image 20260203025230.png]]
3. Calculate all inner values of the option at maturity as hT(i) = max(ST(i) – K, 0). 
4. Estimate the option present value via the Monte Carlo estimator as given in the below equation. ![[Pasted image 20260203025349.png]]
### Python Infrastructure
1. 
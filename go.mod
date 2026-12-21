module go.helvionics.tech/demo

go 1.24

require go.helvionics.tech/board v0.0.0

require go.helvionics.tech/soc v0.0.0 // indirect

replace (
	go.helvionics.tech/board => ../board
	go.helvionics.tech/soc => ../soc
)

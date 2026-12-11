# Regenerates tests/vectors/codec.tsv (Go x/net/icmp) and tests/vectors/pnet.tsv (Rust pnet_packet).
# Needs go on PATH and, for the Rust part, cargo (set RUSTUP_HOME / CARGO_HOME and put MinGW on PATH).
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
Push-Location $here
go run gen.go 2>$null | Out-File -Encoding ascii ..\vectors\codec.tsv
if (Get-Command cargo -ErrorAction SilentlyContinue) {
    Push-Location rust; cargo run --quiet 2>$null | Out-File -Encoding ascii ..\..\vectors\pnet.tsv; Pop-Location
}
Pop-Location

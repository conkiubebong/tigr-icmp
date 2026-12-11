# Runs tests/test_netns.tg (ping and traceroute over real raw and datagram ICMP sockets) inside
# three Linux network namespaces in WSL Debian, as root. Nothing leaves the machine.
#   powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_netns.ps1 [-Daomai PATH] [-Distro Debian] [-NetPath DIR]
# -NetPath is a checkout of tigr-net 0.2.1 or newer (default: the installed module found by --path of the
# parent folder E:\github\tigr-net when it exists).
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [string]$Distro = 'Debian', [string]$NetPath = '')
$ErrorActionPreference = 'Continue'
$root = Split-Path -Parent $PSScriptRoot
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('tigr-icmp-ns-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $tmp | Out-Null
Set-Location $root
function ToWsl([string]$p) { '/mnt/' + $p.Substring(0, 1).ToLower() + $p.Substring(2).Replace('\', '/') }
$paths = @('--path', "$root\tests\select_linux", '--path', $root)
if ($NetPath -ne '') { $paths += @('--path', $NetPath) }
& $Daomai build tests/test_netns.tg --target=linux @paths -o "$tmp\tn_linux"
if ($LASTEXITCODE -ne 0) { exit 1 }
$bin = ToWsl "$tmp\tn_linux"
$cmds = @(
  'ip netns del tn-a 2>/dev/null || true', 'ip netns del tn-r 2>/dev/null || true', 'ip netns del tn-b 2>/dev/null || true',
  'ip netns add tn-a', 'ip netns add tn-r', 'ip netns add tn-b',
  'ip link add a0 type veth peer name r0', 'ip link set a0 netns tn-a', 'ip link set r0 netns tn-r',
  'ip link add r1 type veth peer name b0', 'ip link set r1 netns tn-r', 'ip link set b0 netns tn-b',
  'ip netns exec tn-a sysctl -qw net.ipv6.conf.default.accept_dad=0 net.ipv6.conf.all.accept_ra=0',
  'ip netns exec tn-r sysctl -qw net.ipv6.conf.default.accept_dad=0 net.ipv6.conf.all.accept_ra=0',
  'ip netns exec tn-b sysctl -qw net.ipv6.conf.default.accept_dad=0 net.ipv6.conf.all.accept_ra=0',
  'ip -n tn-a link set lo up', 'ip -n tn-r link set lo up', 'ip -n tn-b link set lo up',
  'ip -n tn-a link set a0 up', 'ip -n tn-r link set r0 up', 'ip -n tn-r link set r1 up mtu 1280', 'ip -n tn-b link set b0 up mtu 1280',
  'ip -n tn-a addr add 10.51.1.1/24 dev a0', 'ip -n tn-r addr add 10.51.1.2/24 dev r0', 'ip -n tn-r addr add 10.51.2.2/24 dev r1', 'ip -n tn-b addr add 10.51.2.1/24 dev b0',
  'ip -n tn-a -6 addr add fd51:1::1/64 dev a0 nodad', 'ip -n tn-r -6 addr add fd51:1::2/64 dev r0 nodad', 'ip -n tn-r -6 addr add fd51:2::2/64 dev r1 nodad', 'ip -n tn-b -6 addr add fd51:2::1/64 dev b0 nodad',
  'ip -n tn-a route add default via 10.51.1.2', 'ip -n tn-b route add default via 10.51.2.2',
  'ip -n tn-a -6 route add default via fd51:1::2', 'ip -n tn-b -6 route add default via fd51:2::2',
  'ip netns exec tn-r sysctl -qw net.ipv4.ip_forward=1 net.ipv6.conf.all.forwarding=1 net.ipv4.icmp_ratelimit=0 net.ipv6.icmp.ratelimit=0',
  'ip netns exec tn-a sysctl -qw net.ipv4.ping_group_range=\"0 2147483647\"', 'sleep 1')
$setup = $cmds -join ' && '
wsl -d $Distro -u root -- bash -c "$setup"
if ($LASTEXITCODE -ne 0) { Write-Host 'namespace setup failed'; exit 1 }
wsl -d $Distro -u root -- bash -c "timeout 180 ip netns exec tn-a $bin"
$rc = $LASTEXITCODE
wsl -d $Distro -u root -- bash -c "ip netns del tn-a; ip netns del tn-r; ip netns del tn-b"
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
if ($rc -ne 0) { Write-Host 'NAMESPACE TESTS FAILED'; exit 1 }
Write-Host 'NAMESPACE TESTS PASSED'

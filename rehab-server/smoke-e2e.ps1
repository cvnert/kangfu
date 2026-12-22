$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:8100'
$health = Invoke-RestMethod "$base/health"
if ($health.data.status -ne 'ok') { throw 'health check failed' }

$studentLogin = Invoke-RestMethod -Method Post -Uri "$base/v1/auth/login" -ContentType 'application/json' -Body (@{ username = '20260001'; password = '123456' } | ConvertTo-Json)
$studentHeaders = @{ Authorization = "Bearer $($studentLogin.data.access_token)" }
$cases = Invoke-RestMethod -Headers $studentHeaders -Uri "$base/v1/student/cases"
if (-not $cases.data.Count) { throw 'student cases endpoint returned no published case' }
$message = Invoke-RestMethod -Method Post -Headers $studentHeaders -Uri "$base/v1/student/inquiry/messages" -ContentType 'application/json' -Body (@{ case_id = $cases.data[0].id; message = '请问您什么时候开始出现功能障碍？' } | ConvertTo-Json)
if ([string]::IsNullOrWhiteSpace($message.data.message.text)) { throw 'inquiry response is empty' }

$teacherLogin = Invoke-RestMethod -Method Post -Uri "$base/v1/teacher/auth/login" -ContentType 'application/json' -Body (@{ username = 'teacher'; password = '123456' } | ConvertTo-Json)
$teacherHeaders = @{ Authorization = "Bearer $($teacherLogin.data.access_token)" }
$snapshot = Invoke-RestMethod -Headers $teacherHeaders -Uri "$base/v1/teacher/bootstrap"
if (-not $snapshot.data.classes.Count -or -not $snapshot.data.students.Count) { throw 'teacher bootstrap did not return persisted data' }
$loggedInStudent = $snapshot.data.students | Where-Object { $_.sid -eq '20260001' }
if (-not $loggedInStudent.last_login_at) { throw 'student login timestamp was not persisted' }
$loginTime = [DateTimeOffset]$loggedInStudent.last_login_at
if ($loginTime -lt [DateTimeOffset]::UtcNow.AddMinutes(-5)) { throw 'student login timestamp was not updated' }

[pscustomobject]@{ health = $health.data.status; cases = $cases.data.Count; inquiryProvider = $message.data.provider; classes = $snapshot.data.classes.Count; students = $snapshot.data.students.Count } | ConvertTo-Json -Compress

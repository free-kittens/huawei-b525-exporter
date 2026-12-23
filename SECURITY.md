# Security

## Reporting a problem

Please don't report security problems in public issues.

Use GitHub's private reporting instead: go to the
[Security tab](https://github.com/free-kittens/huawei-b525-exporter/security)
and choose **Report a vulnerability**. Only the maintainer sees the report.

Say what the problem is, how to reproduce it and which versions are affected.
You'll get an answer within a week. Once a fix is released, the advisory is
published and you're credited unless you'd rather not be.

## Supported versions

Only the latest release gets security fixes.

## Running the exporter

`/metrics` has no login, and it shows details about your router and mobile
connection. Keep the exporter on your own network, and don't publish its port
to the internet.

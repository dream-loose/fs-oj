@echo off
rem 走远端 go-judge 沙箱判题（默认 http://127.0.0.1:5050）
rem 需要先自己起 go-judge 或 docker 版；没有的话用 start-oj.cmd
call "%~dp0_run.cmd" gojudge

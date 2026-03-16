# Mail Reader
Bare-bones mail reader

## Description
Mail reader can be used to do the following

1. list Emails from your MailBox dir
2. Parse out a message from a MailBox Mail file

Note, that Mail-Reader requires exact path (`<MAILBOX_DIR>/cur` or such).

## Usage

## List Mails
To list all mails in your mail directory you'd have to provide the full path to
the directory (say `$HOME/.local/mail/gmail/Inbox/cur`). The command line
parameter `-l` or `--list` can be used.

```shell
mail-reader --list $HOME/.local/mail/gmail/Inbox/cur
```

This would result in sections containing `Subject`, `From`, `Date`, and `To`
like below. Each subsequent section would be separated by an empty line.

Example output
```shell
Filepath: /home/user/.local/mail/gmail/Inbox/cur/1771228502.28134_1.devstation,U=2945:2,S
Subject : Test Subject
From    : Test Sender<sender@mail-reader.dev>
Date    : Sun, 15 Feb 2026 17:13:58 +0000
To      : Test Receiver<receiver@mail-reader.dev>
```

## Read Mail
To read a mail you have to provide the full path to the MailBox mail file. The
command line parameter `-m` or `--mail` can be used.

```
mail-reader --mail $HOME/.local/mail/gmail/Inbox/cur/1771228502.28134_1.devstation,U=2945:2,S
```

This would result in a similar output like the List command but this time but
only a single section, and the body of the mail would be attached below.

Example output
```shell
Filepath: /home/user/.local/mail/gmail/Inbox/cur/1771228502.28134_1.devstation,U=2945:2,S
Subject : Test Subject
From    : Test Sender<sender@mail-reader.dev>
Date    : Sun, 15 Feb 2026 17:13:58 +0000
To      : Test Receiver<receiver@mail-reader.dev>

Content-Type: text/plain; charset=UTF-8
Content-Transfer-Encoding: quoted-printable

Test Body of the email
```

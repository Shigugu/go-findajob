# Go-findajob

This small Go tool helps me sort job offers matching my criteria among multiple job boards. This is made with an AI and a bit of my oversight.

## Usage

Copy the .env.example file into .env, and fill env variables with your data:
- your mail provider IMAP host & port
- your email address
- an application password for accessing your mailbox
- the folder where you store job offers (IMAP_BOX)

IMAP_* variables match the mailbox where you get job offers that you want sorted.
SMTP_* variables match the email address from which you will receive your top 5.

Adapt FREEWORK_* variables to your preferences.

### Locally

Run the following commands:

    $> make build run

The first run may take several seconds, as it will browse FreeWork's sitemap. It will depend on the criteria you set in .env
After the first run, a `seen.json` file is created containing all "seen" offers. Those won't be treated anymore.
So if you change your criteria, you may want to remove the file to see how it affects the results.


## TODO

- add more job boards
- add flags in .env to enable/disable job boards
- retrieve only recent mails

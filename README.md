# gator_blog_aggregator

This is a RSS feed aggregator project that I carried out as part of Boot.dev's Backend Engineering in Go path. It allows you to parse RSS feed posts and and store articles in a postgres database.

# Background

I've been learning Backend on Bootdev for a while and got to do this as a guided project. I was in no way ready for how tasking it was gonna be. The goal was to build a command line RSS feed aggregator - I don't even think I'm saying that right, lol. Anywho, using a list of commands defined in main.go, you can follow or unfollow a feed; gte, parse and store an article in postgres, and get a list of feeds followed by a particular user.

It simulates a multiple user setup, albeit with no auth yet. I got to to write a lot of SQL, thanfully, SQLC converted it all to appropriate Go functions. I also got to sharpen my skills when it comes to using pointers. I also got to code middleware for all functions that required the current user ID be known so that was fun to do.

I sat on this for a whole day. Started learning at 10am ish and wrote this doc by 7pm. I took breaks in between of course, but by the time I got to the last two exercises, my fingers and head started to hurt, so I just decided to submit. Thankfully, those lessons weren't checked against.

On to more coding I guess.

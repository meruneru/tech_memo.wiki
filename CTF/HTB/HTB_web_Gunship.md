# Web - Gunship

```unflatten()``` ```injection``` という単語で調べると、下記ページが見つかる。

https://blog.p6.is/AST-Injection/#Exploit

```__proto__``` は

```
router.post('/api/submit', (req, res) => {
    const { artist } = unflatten(req.body);

	if (artist.name.includes('Haigh') || artist.name.includes('Westaway') || artist.name.includes('Gingell')) {
		return res.json({
			'response': pug.compile('span Hello #{user}, thank you for letting us know!')({ user: 'guest' })
		});
	} else {
		return res.json({
			'response': 'Please provide us with the full name of an existing member.'
		});
	}
});

```


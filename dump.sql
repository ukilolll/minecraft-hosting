-- add test service data
INSERT INTO public.services(
	id, name, cpu, memory, storage, price, created_at, updated_at)
	VALUES (1, 'amdEx-1', 1, 2, 30, 3.33, now(), now()),
	(2, 'amdEx-2', 2, 4, 30, 6.66, now(), now()),
	(3, 'amdEx-3', 4, 8, 50, 10, now(), now());

INSERT INTO public.hosters(
	id, name, max_cpu , max_memory , max_server , created_at , updated_at)
	VALUES (1 , 'pi' , 2 , 4, 2, now(), now());
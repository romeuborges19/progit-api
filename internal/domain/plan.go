package domain

import (
	"context"
	"errors"
	"slices"

	"main/internal/db"

	"github.com/jackc/pgx/v5"
)

type ProgramCreate struct {
	Name string `json:"name"`
}

type Program struct {
	ID       int32  `json:"id"`
	Name     string `json:"name"`
	AuthorID int32  `json:"author_id"`
}

type TrainingBlockCreate struct {
	Name string `json:"name"`
}

type TrainingBlock struct {
	ID      int32   `json:"id"`
	Name    string  `json:"name"`
	Program Program `json:"program"`
}

type TrainingWeekCreate struct {
	Name string `json:"name"`
}

type TrainingWeek struct {
	ID            int32         `json:"id"`
	Name          string        `json:"name"`
	TrainingBlock TrainingBlock `json:"training_block"`
}

type WorkoutCreate struct {
	Name  string `json:"name"`
	Focus string `json:"focus"`
}

type Workout struct {
	ID           int32        `json:"id"`
	Name         string       `json:"name"`
	Focus        string       `json:"focus"`
	TrainingWeek TrainingWeek `json:"training_week"`
}

type WorkoutExerciseCreate struct {
	ExerciseID    int32    `json:"exercise_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	Sets          int32    `json:"sets"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

type WorkoutExercise struct {
	ID            int32    `json:"id"`
	WorkoutID     int32    `json:"workout_id"`
	ExerciseID    int32    `json:"exercise_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	Sets          int32    `json:"sets"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

func (s *Service) ListPrograms(ctx context.Context, userID int32) ([]Program, error) {
	rows, err := s.queries.ListPrograms(ctx, userID)
	if err != nil {
		return nil, s.translate(err)
	}
	programs := make([]Program, 0, len(rows))
	for _, row := range rows {
		programs = append(programs, Program(row))
	}
	return programs, nil
}

func (s *Service) CreateProgram(ctx context.Context, userID int32, in ProgramCreate) (Program, error) {
	if err := s.requireName(in.Name); err != nil {
		return Program{}, err
	}
	row, err := s.queries.CreateProgram(ctx, db.CreateProgramParams{Name: in.Name, AuthorID: userID})
	if err != nil {
		return Program{}, s.translate(err)
	}
	return Program(row), nil
}

func (s *Service) CreateTrainingBlock(ctx context.Context, userID, programID int32, in TrainingBlockCreate) (TrainingBlock, error) {
	program, err := s.queries.GetProgram(ctx, db.GetProgramParams{ID: programID, AuthorID: userID})
	if err != nil {
		return TrainingBlock{}, s.translate(err)
	}
	if err := s.requireName(in.Name); err != nil {
		return TrainingBlock{}, err
	}

	block, err := s.queries.CreateTrainingBlock(ctx, db.CreateTrainingBlockParams{
		Name:      in.Name,
		ProgramID: program.ID,
	})
	if err != nil {
		return TrainingBlock{}, s.translate(err)
	}
	return TrainingBlock{ID: block.ID, Name: block.Name, Program: Program(program)}, nil
}

func (s *Service) CreateTrainingWeek(ctx context.Context, userID, programID, blockID int32, in TrainingWeekCreate) (TrainingWeek, error) {
	parent, err := s.queries.GetTrainingBlockInProgram(ctx, db.GetTrainingBlockInProgramParams{
		BlockID:   blockID,
		ProgramID: programID,
		AuthorID:  userID,
	})
	if err != nil {
		return TrainingWeek{}, s.translate(err)
	}
	if err := s.requireName(in.Name); err != nil {
		return TrainingWeek{}, err
	}

	week, err := s.queries.CreateTrainingWeek(ctx, db.CreateTrainingWeekParams{
		Name:            in.Name,
		TrainingBlockID: parent.ID,
	})
	if err != nil {
		return TrainingWeek{}, s.translate(err)
	}
	return TrainingWeek{
		ID:   week.ID,
		Name: week.Name,
		TrainingBlock: TrainingBlock{
			ID:      parent.ID,
			Name:    parent.Name,
			Program: Program{ID: parent.ProgramID, Name: parent.ProgramName, AuthorID: parent.ProgramAuthorID},
		},
	}, nil
}

func (s *Service) CreateWorkout(ctx context.Context, userID, programID, blockID, weekID int32, in WorkoutCreate) (Workout, error) {
	parent, err := s.queries.GetTrainingWeekInBlock(ctx, db.GetTrainingWeekInBlockParams{
		WeekID:    weekID,
		BlockID:   blockID,
		ProgramID: programID,
		AuthorID:  userID,
	})
	if err != nil {
		return Workout{}, s.translate(err)
	}
	if err := s.requireName(in.Name); err != nil {
		return Workout{}, err
	}

	workout, err := s.queries.CreateWorkout(ctx, db.CreateWorkoutParams{
		Name:           in.Name,
		Focus:          in.Focus,
		TrainingWeekID: parent.ID,
	})
	if err != nil {
		return Workout{}, s.translate(err)
	}
	return Workout{
		ID:    workout.ID,
		Name:  workout.Name,
		Focus: workout.Focus,
		TrainingWeek: TrainingWeek{
			ID:   parent.ID,
			Name: parent.Name,
			TrainingBlock: TrainingBlock{
				ID:      parent.BlockID,
				Name:    parent.BlockName,
				Program: Program{ID: parent.ProgramID, Name: parent.ProgramName, AuthorID: parent.ProgramAuthorID},
			},
		},
	}, nil
}

func (s *Service) AddWorkoutExercise(ctx context.Context, userID, workoutID int32, in WorkoutExerciseCreate) (WorkoutExercise, error) {
	if _, err := s.queries.GetWorkout(ctx, db.GetWorkoutParams{ID: workoutID, AuthorID: userID}); err != nil {
		return WorkoutExercise{}, s.translate(err)
	}

	row, err := s.queries.CreateWorkoutExercise(ctx, db.CreateWorkoutExerciseParams{
		WorkoutID:     workoutID,
		ExerciseID:    in.ExerciseID,
		ExerciseOrder: in.ExerciseOrder,
		Sets:          in.Sets,
		Reps:          in.Reps,
		Weight:        in.Weight,
		RPE:           in.RPE,
		RIR:           in.RIR,
	})
	if err != nil {
		return WorkoutExercise{}, s.translate(err)
	}
	return WorkoutExercise(row), nil
}

type ProgramDetail struct {
	Program
	TrainingBlocks []TrainingBlockDetail `json:"training_blocks"`
}

type TrainingBlockDetail struct {
	ID            int32                `json:"id"`
	Name          string               `json:"name"`
	TrainingWeeks []TrainingWeekDetail `json:"training_weeks"`
}

type TrainingWeekDetail struct {
	ID       int32           `json:"id"`
	Name     string          `json:"name"`
	Workouts []WorkoutDetail `json:"workouts"`
}

type WorkoutDetail struct {
	ID        int32                   `json:"id"`
	Name      string                  `json:"name"`
	Focus     string                  `json:"focus"`
	Exercises []WorkoutExerciseDetail `json:"exercises"`
}

type WorkoutExerciseDetail struct {
	ID            int32    `json:"id"`
	Exercise      Exercise `json:"exercise"`
	ExerciseOrder int32    `json:"exercise_order"`
	Sets          int32    `json:"sets"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

func (s *Service) GetProgramDetail(ctx context.Context, userID, programID int32) (ProgramDetail, error) {
	var detail ProgramDetail
	err := s.inReadSnapshot(ctx, func(q *db.Queries) error {
		program, err := q.GetProgram(ctx, db.GetProgramParams{ID: programID, AuthorID: userID})
		if err != nil {
			return err
		}
		detail, err = s.loadProgramDetail(ctx, q, program)
		return err
	})
	if err != nil {
		return ProgramDetail{}, s.translate(err)
	}
	return detail, nil
}

func (s *Service) loadProgramDetail(ctx context.Context, q *db.Queries, program db.Program) (ProgramDetail, error) {
	blocks, err := q.ListProgramBlocks(ctx, program.ID)
	if err != nil {
		return ProgramDetail{}, err
	}
	weeks, err := q.ListProgramWeeks(ctx, program.ID)
	if err != nil {
		return ProgramDetail{}, err
	}
	workouts, err := q.ListProgramWorkouts(ctx, program.ID)
	if err != nil {
		return ProgramDetail{}, err
	}
	exercises, err := q.ListProgramWorkoutExercises(ctx, program.ID)
	if err != nil {
		return ProgramDetail{}, err
	}
	return s.assembleProgram(program, blocks, weeks, workouts, exercises), nil
}

func (s *Service) assembleProgram(
	program db.Program,
	blocks []db.TrainingBlock,
	weeks []db.TrainingWeek,
	workouts []db.Workout,
	exercises []db.ListProgramWorkoutExercisesRow,
) ProgramDetail {
	exercisesByWorkout := make(map[int32][]WorkoutExerciseDetail, len(workouts))
	for _, workout := range workouts {
		exercisesByWorkout[workout.ID] = []WorkoutExerciseDetail{}
	}
	for _, planned := range exercises {
		exercisesByWorkout[planned.WorkoutID] = append(exercisesByWorkout[planned.WorkoutID], s.toWorkoutExerciseDetail(planned))
	}

	workoutsByWeek := make(map[int32][]WorkoutDetail, len(weeks))
	for _, week := range weeks {
		workoutsByWeek[week.ID] = []WorkoutDetail{}
	}
	for _, workout := range workouts {
		workoutsByWeek[workout.TrainingWeekID] = append(workoutsByWeek[workout.TrainingWeekID], WorkoutDetail{
			ID:        workout.ID,
			Name:      workout.Name,
			Focus:     workout.Focus,
			Exercises: exercisesByWorkout[workout.ID],
		})
	}

	weeksByBlock := make(map[int32][]TrainingWeekDetail, len(blocks))
	for _, block := range blocks {
		weeksByBlock[block.ID] = []TrainingWeekDetail{}
	}
	for _, week := range weeks {
		weeksByBlock[week.TrainingBlockID] = append(weeksByBlock[week.TrainingBlockID], TrainingWeekDetail{
			ID:       week.ID,
			Name:     week.Name,
			Workouts: workoutsByWeek[week.ID],
		})
	}

	detail := ProgramDetail{Program: Program(program), TrainingBlocks: make([]TrainingBlockDetail, 0, len(blocks))}
	for _, block := range blocks {
		detail.TrainingBlocks = append(detail.TrainingBlocks, TrainingBlockDetail{
			ID:            block.ID,
			Name:          block.Name,
			TrainingWeeks: weeksByBlock[block.ID],
		})
	}
	return detail
}

type WorkoutUpdate struct {
	Name      string                  `json:"name"`
	Focus     string                  `json:"focus"`
	Exercises []WorkoutExerciseUpdate `json:"exercises"`
}

type WorkoutExerciseUpdate struct {
	ID *int32 `json:"id"`
	WorkoutExerciseCreate
}

type TrainingWeekCopy struct {
	Name             string               `json:"name"`
	TrainingBlockID  *int32               `json:"training_block_id"`
	NewTrainingBlock *TrainingBlockCreate `json:"new_training_block"`
}

func (s *Service) UpdateWorkout(ctx context.Context, userID, workoutID int32, in WorkoutUpdate) (WorkoutDetail, error) {
	var detail WorkoutDetail
	err := s.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.GetWorkout(ctx, db.GetWorkoutParams{ID: workoutID, AuthorID: userID}); err != nil {
			return err
		}
		if err := s.requireName(in.Name); err != nil {
			return err
		}

		workout, err := q.UpdateWorkout(ctx, db.UpdateWorkoutParams{ID: workoutID, Name: in.Name, Focus: in.Focus})
		if err != nil {
			return err
		}
		if in.Exercises != nil {
			if err := s.replaceWorkoutExercises(ctx, q, workoutID, in.Exercises); err != nil {
				return err
			}
		}
		detail, err = s.loadWorkoutDetail(ctx, q, workout)
		return err
	})
	if err != nil {
		return WorkoutDetail{}, s.translate(err)
	}
	return detail, nil
}

func (s *Service) DeleteWorkout(ctx context.Context, userID, workoutID int32) error {
	deleted, err := s.queries.DeleteWorkout(ctx, db.DeleteWorkoutParams{ID: workoutID, AuthorID: userID})
	if err != nil {
		return s.translate(err)
	}
	if deleted == 0 {
		return s.notFound()
	}
	return nil
}

func (s *Service) CopyTrainingWeek(ctx context.Context, userID, programID, blockID, weekID int32, in TrainingWeekCopy) (TrainingBlockDetail, error) {
	var copied TrainingBlockDetail
	err := s.inTx(ctx, func(q *db.Queries) error {
		source, err := q.GetTrainingWeekInBlock(ctx, db.GetTrainingWeekInBlockParams{
			WeekID:    weekID,
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return err
		}
		if err := s.requireName(in.Name); err != nil {
			return err
		}

		targetBlockID, err := s.copyTarget(ctx, q, userID, source.ProgramID, source.BlockID, in)
		if err != nil {
			return err
		}
		week, err := q.CreateTrainingWeek(ctx, db.CreateTrainingWeekParams{Name: in.Name, TrainingBlockID: targetBlockID})
		if err != nil {
			return err
		}
		if err := s.copyWorkouts(ctx, q, source.ID, week.ID); err != nil {
			return err
		}

		program, err := q.GetProgram(ctx, db.GetProgramParams{ID: source.ProgramID, AuthorID: userID})
		if err != nil {
			return err
		}
		detail, err := s.loadProgramDetail(ctx, q, program)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(detail.TrainingBlocks, func(b TrainingBlockDetail) bool { return b.ID == targetBlockID })
		copied = detail.TrainingBlocks[index]
		return nil
	})
	if err != nil {
		return TrainingBlockDetail{}, s.translate(err)
	}
	return copied, nil
}

func (s *Service) copyTarget(ctx context.Context, q *db.Queries, userID, programID, sourceBlockID int32, in TrainingWeekCopy) (int32, error) {
	switch {
	case in.TrainingBlockID != nil && in.NewTrainingBlock != nil:
		return 0, ErrInvalidInput.New("ambiguous_target", "send either training_block_id or new_training_block, not both")
	case in.NewTrainingBlock != nil:
		if err := s.requireName(in.NewTrainingBlock.Name); err != nil {
			return 0, err
		}
		block, err := q.CreateTrainingBlock(ctx, db.CreateTrainingBlockParams{Name: in.NewTrainingBlock.Name, ProgramID: programID})
		return block.ID, err
	case in.TrainingBlockID != nil:
		target, err := q.GetTrainingBlockInProgram(ctx, db.GetTrainingBlockInProgramParams{
			BlockID:   *in.TrainingBlockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrInvalidInput.New("training_block_not_found", "training block %d not found in program %d", *in.TrainingBlockID, programID)
		}
		return target.ID, err
	}
	return sourceBlockID, nil
}

func (s *Service) copyWorkouts(ctx context.Context, q *db.Queries, sourceWeekID, targetWeekID int32) error {
	workouts, err := q.ListWeekWorkouts(ctx, sourceWeekID)
	if err != nil {
		return err
	}
	for _, workout := range workouts {
		created, err := q.CreateWorkout(ctx, db.CreateWorkoutParams{
			Name:           workout.Name,
			Focus:          workout.Focus,
			TrainingWeekID: targetWeekID,
		})
		if err != nil {
			return err
		}
		err = q.CopyWorkoutExercises(ctx, db.CopyWorkoutExercisesParams{
			TargetWorkoutID: created.ID,
			SourceWorkoutID: workout.ID,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) replaceWorkoutExercises(ctx context.Context, q *db.Queries, workoutID int32, items []WorkoutExerciseUpdate) error {
	existing, err := q.ListWorkoutExerciseIDs(ctx, workoutID)
	if err != nil {
		return err
	}
	keep := make([]int32, 0, len(items))
	for _, item := range items {
		if item.ID == nil {
			continue
		}
		if !slices.Contains(existing, *item.ID) {
			return s.workoutExerciseMismatch(*item.ID)
		}
		if slices.Contains(keep, *item.ID) {
			return ErrInvalidInput.New("duplicate_workout_exercise", "workout exercise %d appears more than once", *item.ID)
		}
		keep = append(keep, *item.ID)
	}

	err = q.DeleteWorkoutExercisesExcept(ctx, db.DeleteWorkoutExercisesExceptParams{WorkoutID: workoutID, KeepIds: keep})
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ID == nil {
			_, err = q.CreateWorkoutExercise(ctx, db.CreateWorkoutExerciseParams{
				WorkoutID:     workoutID,
				ExerciseID:    item.ExerciseID,
				ExerciseOrder: item.ExerciseOrder,
				Sets:          item.Sets,
				Reps:          item.Reps,
				Weight:        item.Weight,
				RPE:           item.RPE,
				RIR:           item.RIR,
			})
		} else {
			err = q.UpdateWorkoutExercise(ctx, db.UpdateWorkoutExerciseParams{
				ID:            *item.ID,
				WorkoutID:     workoutID,
				ExerciseID:    item.ExerciseID,
				ExerciseOrder: item.ExerciseOrder,
				Sets:          item.Sets,
				Reps:          item.Reps,
				Weight:        item.Weight,
				RPE:           item.RPE,
				RIR:           item.RIR,
			})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) loadWorkoutDetail(ctx context.Context, q *db.Queries, workout db.Workout) (WorkoutDetail, error) {
	rows, err := q.ListWorkoutExerciseDetails(ctx, workout.ID)
	if err != nil {
		return WorkoutDetail{}, err
	}
	exercises := make([]WorkoutExerciseDetail, 0, len(rows))
	for _, row := range rows {
		exercises = append(exercises, s.toWorkoutExerciseDetail(db.ListProgramWorkoutExercisesRow(row)))
	}
	return WorkoutDetail{ID: workout.ID, Name: workout.Name, Focus: workout.Focus, Exercises: exercises}, nil
}

func (s *Service) toWorkoutExerciseDetail(row db.ListProgramWorkoutExercisesRow) WorkoutExerciseDetail {
	return WorkoutExerciseDetail{
		ID:            row.ID,
		Exercise:      Exercise{ID: row.ExerciseID, Name: row.ExerciseName},
		ExerciseOrder: row.ExerciseOrder,
		Sets:          row.Sets,
		Reps:          row.Reps,
		Weight:        row.Weight,
		RPE:           row.RPE,
		RIR:           row.RIR,
	}
}
